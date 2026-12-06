package integration

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/jiageli/pdm-platform/backend/internal/config"
)

// Identity is the normalized platform user returned by an SSO provider. The
// service maps Subject (externalId) to a PDM user; nothing here grants a
// local permission.
type Identity struct {
	Subject     string
	Username    string
	DisplayName string
	Email       string
	Nonce       string
	Roles       []string
	OrgExternal string
}

type SSOProvider interface {
	Mode() string
	Mock() bool
	Available() bool
	AuthorizeURL(state, nonce, redirect string) (string, error)
	Exchange(ctx context.Context, code string) (*Identity, error)
}

func NewSSOProvider(cfg *config.Config) SSOProvider {
	if cfg.SSOMode == "oidc" {
		return &oidcProvider{cfg: cfg, http: &http.Client{Timeout: 10 * time.Second}}
	}
	return &mockSSOProvider{cfg: cfg}
}

type mockSSOProvider struct{ cfg *config.Config }

func (p *mockSSOProvider) Mode() string    { return "mock" }
func (p *mockSSOProvider) Mock() bool      { return true }
func (p *mockSSOProvider) Available() bool { return true }

func (p *mockSSOProvider) AuthorizeURL(state, nonce, redirect string) (string, error) {
	base := strings.TrimRight(p.cfg.PublicBaseURL, "/") + "/api/v1/_mock/sso/authorize"
	u, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set("state", state)
	q.Set("nonce", nonce)
	if redirect != "" {
		q.Set("redirect_uri", redirect)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func (p *mockSSOProvider) Exchange(context.Context, string) (*Identity, error) {
	return nil, errors.New("mock provider exchange is handled by the local authorize endpoint")
}

type oidcProvider struct {
	cfg  *config.Config
	http *http.Client

	mu        sync.Mutex
	jwks      map[string]*rsa.PublicKey
	jwksUntil time.Time
}

func (p *oidcProvider) Mode() string { return "oidc" }
func (p *oidcProvider) Mock() bool   { return false }

func (p *oidcProvider) Available() bool {
	return p.cfg.SSOClientID != "" && p.cfg.SSOClientSecret != "" &&
		p.cfg.SSOOIDCAuthorizeURL != "" && p.cfg.SSOOIDCTokenURL != "" &&
		p.cfg.SSOOIDCUserinfoURL != "" && p.cfg.SSOOIDCJWKSURL != ""
}

func (p *oidcProvider) AuthorizeURL(state, nonce, redirect string) (string, error) {
	if !p.Available() {
		return "", errors.New("oidc configuration incomplete")
	}
	u, err := url.Parse(p.cfg.SSOOIDCAuthorizeURL)
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set("response_type", "code")
	q.Set("client_id", p.cfg.SSOClientID)
	q.Set("redirect_uri", p.cfg.SSORedirectURI)
	q.Set("scope", p.cfg.SSOScopes)
	q.Set("state", state)
	q.Set("nonce", nonce)
	if redirect != "" {
		q.Set("relay", redirect)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func (p *oidcProvider) Exchange(ctx context.Context, code string) (*Identity, error) {
	if !p.Available() {
		return nil, errors.New("oidc configuration incomplete")
	}
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", p.cfg.SSORedirectURI)
	form.Set("client_id", p.cfg.SSOClientID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.cfg.SSOOIDCTokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(p.cfg.SSOClientID, p.cfg.SSOClientSecret)
	resp, err := p.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("oidc token endpoint status %d", resp.StatusCode)
	}
	var tok struct {
		IDToken     string `json:"id_token"`
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(raw, &tok); err != nil {
		return nil, err
	}
	if tok.IDToken == "" {
		return nil, errors.New("oidc token response has no id_token")
	}
	claims, err := p.verifyIDToken(ctx, tok.IDToken)
	if err != nil {
		return nil, err
	}
	id := &Identity{
		Subject:     stringClaim(claims, "sub"),
		Username:    firstNonEmpty(stringClaim(claims, "preferred_username"), stringClaim(claims, "email")),
		DisplayName: firstNonEmpty(stringClaim(claims, "name"), stringClaim(claims, "preferred_username")),
		Email:       stringClaim(claims, "email"),
		Nonce:       stringClaim(claims, "nonce"),
		Roles:       stringSliceClaim(claims, "roles"),
		OrgExternal: firstNonEmpty(stringClaim(claims, "org_id"), stringClaim(claims, "org")),
	}
	if id.Subject == "" {
		return nil, errors.New("oidc id_token has no sub")
	}
	if id.Username == "" {
		id.Username = id.Subject
	}
	if id.DisplayName == "" {
		id.DisplayName = id.Username
	}
	return id, nil
}

func (p *oidcProvider) verifyIDToken(ctx context.Context, raw string) (map[string]any, error) {
	claims := jwt.MapClaims{}
	parser := jwt.NewParser(jwt.WithValidMethods([]string{"RS256"}), jwt.WithExpirationRequired())
	tok, err := parser.ParseWithClaims(raw, claims, func(t *jwt.Token) (any, error) {
		kid, _ := t.Header["kid"].(string)
		keys, err := p.keys(ctx)
		if err != nil {
			return nil, err
		}
		key := keys[kid]
		if key == nil && len(keys) == 1 {
			for _, k := range keys {
				key = k
			}
		}
		if key == nil {
			return nil, fmt.Errorf("unknown jwks kid %q", kid)
		}
		return key, nil
	})
	if err != nil || !tok.Valid {
		return nil, fmt.Errorf("id_token invalid: %w", err)
	}
	if p.cfg.SSOOIDCIssuer != "" && stringClaim(claims, "iss") != p.cfg.SSOOIDCIssuer {
		return nil, errors.New("id_token issuer mismatch")
	}
	aud := claims["aud"]
	audOK := false
	switch v := aud.(type) {
	case string:
		audOK = v == p.cfg.SSOClientID
	case []any:
		for _, a := range v {
			if s, _ := a.(string); s == p.cfg.SSOClientID {
				audOK = true
			}
		}
	}
	if !audOK {
		return nil, errors.New("id_token audience mismatch")
	}
	return claims, nil
}

func (p *oidcProvider) keys(ctx context.Context) (map[string]*rsa.PublicKey, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.jwks != nil && time.Now().Before(p.jwksUntil) {
		return p.jwks, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.cfg.SSOOIDCJWKSURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := p.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("jwks status %d", resp.StatusCode)
	}
	var doc struct {
		Keys []struct {
			Kid string `json:"kid"`
			Kty string `json:"kty"`
			N   string `json:"n"`
			E   string `json:"e"`
		} `json:"keys"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&doc); err != nil {
		return nil, err
	}
	out := map[string]*rsa.PublicKey{}
	for _, k := range doc.Keys {
		if k.Kty != "RSA" || k.N == "" || k.E == "" {
			continue
		}
		nb, err := base64.RawURLEncoding.DecodeString(k.N)
		if err != nil {
			continue
		}
		eb, err := base64.RawURLEncoding.DecodeString(k.E)
		if err != nil {
			continue
		}
		e := 0
		for _, b := range eb {
			e = e<<8 | int(b)
		}
		if e == 0 {
			continue
		}
		out[k.Kid] = &rsa.PublicKey{N: new(big.Int).SetBytes(nb), E: e}
	}
	if len(out) == 0 {
		return nil, errors.New("jwks contains no usable RSA key")
	}
	p.jwks, p.jwksUntil = out, time.Now().Add(5*time.Minute)
	return out, nil
}

func stringClaim(m map[string]any, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func stringSliceClaim(m map[string]any, key string) []string {
	var out []string
	switch v := m[key].(type) {
	case []any:
		for _, x := range v {
			if s, ok := x.(string); ok && s != "" {
				out = append(out, s)
			}
		}
	case []string:
		out = append(out, v...)
	case string:
		if v != "" {
			out = []string{v}
		}
	}
	return out
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}
