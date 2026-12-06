package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

const (
	ssoStatePrefix  = "pdm:sso:state:"
	ssoCodePrefix   = "pdm:sso:code:"
	ssoTicketPrefix = "pdm:sso:ticket:"
	ssoStateTTL     = 5 * time.Minute
	ssoCodeTTL      = 2 * time.Minute
	ssoTicketTTL    = 60 * time.Second
)

type ssoStatePayload struct {
	Nonce    string `json:"nonce"`
	Redirect string `json:"redirect"`
}

type ssoCodePayload struct {
	Subject     string   `json:"sub"`
	Username    string   `json:"username"`
	DisplayName string   `json:"displayName"`
	Nonce       string   `json:"nonce"`
	Roles       []string `json:"roles"`
	OrgExternal string   `json:"orgExternal"`
}

type ssoTicketPayload struct {
	UserID uint64 `json:"userId"`
	Nonce  string `json:"nonce"`
}

func randomHexString(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func (s *Service) MockEndpointsAllowed() bool {
	if s.Cfg.Env == "prod" {
		return s.Cfg.MockAllow
	}
	return true
}

// SSOAuthorize stores a one-time state+nonce pair and returns the provider
// URL. The nonce is never derived from predictable input.
func (s *Service) SSOAuthorize(ctx context.Context, redirect string) (model.SsoAuthorizeResponse, *model.AppError) {
	if !s.SSO.Available() {
		return model.SsoAuthorizeResponse{}, model.NewError(503, model.CodeSSOUnavailable, "SSO 未配置或 IdP 不可用")
	}
	state, err := randomHexString(16)
	if err != nil {
		return model.SsoAuthorizeResponse{}, model.NewError(500, model.CodeInternal, "生成 state 失败")
	}
	nonce, err := randomHexString(16)
	if err != nil {
		return model.SsoAuthorizeResponse{}, model.NewError(500, model.CodeInternal, "生成 nonce 失败")
	}
	payload, _ := json.Marshal(ssoStatePayload{Nonce: nonce, Redirect: redirect})
	if err := s.Store.Cache.Set(ctx, ssoStatePrefix+state, string(payload), ssoStateTTL); err != nil {
		return model.SsoAuthorizeResponse{}, model.DependencyUnavailable("SSO 状态存储不可用")
	}
	authURL, err := s.SSO.AuthorizeURL(state, nonce, redirect)
	if err != nil {
		return model.SsoAuthorizeResponse{}, model.NewError(503, model.CodeSSOUnavailable, "IdP 不可用")
	}
	resp := model.SsoAuthorizeResponse{
		Mode: s.SSO.Mode(), AuthorizeURL: authURL, State: state, Nonce: nonce,
		ExpiresAt: time.Now().UTC().Add(ssoStateTTL).Format(time.RFC3339),
		Mock:      s.SSO.Mock(),
	}
	if s.SSO.Mock() {
		resp.MockVersion = "mock-sso-v1"
	}
	return resp, nil
}

// SSOMockAuthorize is the local IdP. It only exists in mock mode and only
// when mock endpoints are allowed; it validates state/nonce before issuing a
// code, so a forged state cannot start a session.
func (s *Service) SSOMockAuthorize(ctx context.Context, state, nonce, redirect, uid string) (string, *model.AppError) {
	if !s.MockEndpointsAllowed() || !s.SSO.Mock() {
		return "", model.NotFound("mock 端点未启用")
	}
	if strings.TrimSpace(state) == "" || strings.TrimSpace(nonce) == "" {
		return "", model.FieldError("state", "REQUIRED", "state 和 nonce 不能为空")
	}
	raw, err := s.Store.Cache.Get(ctx, ssoStatePrefix+state)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", model.NewError(401, model.CodeSSOStateInvalid, "state 无效或已过期")
		}
		return "", model.DependencyUnavailable("SSO 状态存储不可用")
	}
	var st ssoStatePayload
	if json.Unmarshal([]byte(raw), &st) != nil || st.Nonce != nonce {
		return "", model.NewError(401, model.CodeSSOStateInvalid, "state/nonce 不匹配")
	}
	if uid == "" {
		uid = "platform-uid-0001"
	}
	code, err := randomHexString(16)
	if err != nil {
		return "", model.NewError(500, model.CodeInternal, "生成授权码失败")
	}
	payload, _ := json.Marshal(ssoCodePayload{Subject: uid, Nonce: nonce})
	if err := s.Store.Cache.Set(ctx, ssoCodePrefix+code, string(payload), ssoCodeTTL); err != nil {
		return "", model.DependencyUnavailable("SSO 授权码存储不可用")
	}
	u := "/api/v1/auth/sso/callback?code=" + url.QueryEscape(code) + "&state=" + url.QueryEscape(state)
	return u, nil
}

// SSOCallback validates the one-time state and code, maps the platform user
// and issues a 60s ticket. Any failure returns 401 and creates no ticket.
func (s *Service) SSOCallback(ctx context.Context, code, state, requestID, ip, ua string) (string, *model.AppError) {
	if strings.TrimSpace(code) == "" || strings.TrimSpace(state) == "" {
		return "", model.NewError(401, model.CodeSSOStateInvalid, "state 或 code 缺失")
	}
	rawState, err := s.Store.Cache.GetDelete(ctx, ssoStatePrefix+state)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			s.ssoResult("state_invalid")
			return "", model.NewError(401, model.CodeSSOStateInvalid, "state 无效、已过期或已使用")
		}
		return "", model.DependencyUnavailable("SSO 状态存储不可用")
	}
	var st ssoStatePayload
	if json.Unmarshal([]byte(rawState), &st) != nil {
		s.ssoResult("state_invalid")
		return "", model.NewError(401, model.CodeSSOStateInvalid, "state 数据损坏")
	}

	var id *integrationIdentity
	if s.SSO.Mock() {
		rawCode, err := s.Store.Cache.GetDelete(ctx, ssoCodePrefix+code)
		if err != nil {
			if errors.Is(err, redis.Nil) {
				s.ssoResult("code_invalid")
				return "", model.NewError(401, model.CodeSSOCodeInvalid, "授权码无效、已过期或已使用")
			}
			return "", model.DependencyUnavailable("SSO 授权码存储不可用")
		}
		var cp ssoCodePayload
		if json.Unmarshal([]byte(rawCode), &cp) != nil || cp.Nonce != st.Nonce {
			s.ssoResult("nonce_invalid")
			return "", model.NewError(401, model.CodeSSOCodeInvalid, "授权码 nonce 不匹配")
		}
		id = &integrationIdentity{Subject: cp.Subject, Username: cp.Username, DisplayName: cp.DisplayName, Nonce: cp.Nonce}
	} else {
		identity, err := s.SSO.Exchange(ctx, code)
		if err != nil {
			s.ssoResult("code_invalid")
			return "", model.NewError(401, model.CodeSSOCodeInvalid, "授权码校验失败")
		}
		if identity.Nonce != st.Nonce {
			s.ssoResult("nonce_invalid")
			return "", model.NewError(401, model.CodeSSOCodeInvalid, "nonce 不匹配")
		}
		id = &integrationIdentity{Subject: identity.Subject, Username: identity.Username, DisplayName: identity.DisplayName, Nonce: identity.Nonce, Roles: identity.Roles, OrgExternal: identity.OrgExternal}
	}

	user, roles, aerr := s.mapSSOUser(ctx, id, requestID, ip, ua)
	if aerr != nil {
		s.ssoResult("unmapped")
		return "", aerr
	}
	ticket, err := randomHexString(32)
	if err != nil {
		return "", model.NewError(500, model.CodeInternal, "生成票据失败")
	}
	payload, _ := json.Marshal(ssoTicketPayload{UserID: uint64(user.ID), Nonce: st.Nonce})
	if err := s.Store.Cache.Set(ctx, ssoTicketPrefix+ticket, string(payload), ssoTicketTTL); err != nil {
		return "", model.DependencyUnavailable("SSO 票据存储不可用")
	}
	// Success audit is fail-closed: if it cannot be written we must not leave a
	// usable ticket behind.
	m := Meta{RequestID: requestID, IP: ip, UserAgent: ua, Actor: &auth.Principal{
		UserID: user.ID, Username: user.Username, DisplayName: user.DisplayName,
		OrgID: user.OrgID, Roles: roles, Permissions: auth.PermissionsFor(roles),
	}}
	if aerr := s.auditSecure(ctx, m, "SSO_LOGIN", "user", user.ID.String(), &user.OrgID, nil, map[string]any{
		"provider": s.SSO.Mode(), "mock": s.SSO.Mock(), "externalId": id.Subject,
	}); aerr != nil {
		_ = s.Store.Cache.Delete(ctx, ssoTicketPrefix+ticket)
		s.ssoResult("audit_failed")
		return "", aerr
	}
	s.ssoResult("success")
	base := strings.TrimRight(s.Cfg.FrontendURL, "/") + "/sso/callback?ticket=" + url.QueryEscape(ticket)
	return base, nil
}

// integrationIdentity avoids importing the adapter type into every helper.
type integrationIdentity struct {
	Subject     string
	Username    string
	DisplayName string
	Nonce       string
	Roles       []string
	OrgExternal string
}

func (s *Service) mapSSOUser(ctx context.Context, id *integrationIdentity, requestID, ip, ua string) (model.User, []string, *model.AppError) {
	var user model.User
	err := s.Store.DB.WithContext(ctx).Where("external_id = ?", id.Subject).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return user, nil, model.NewError(403, model.CodeSSOUserUnmapped, "平台用户未同步到 PDM")
	}
	if err != nil {
		return user, nil, model.NewError(500, model.CodeInternal, "读取用户失败")
	}
	if user.Status != "" && user.Status != model.UserStatusActive {
		return user, nil, model.NewError(401, model.CodeUnauthorized, "用户已禁用")
	}
	var org model.OrgNode
	if err := s.Store.DB.WithContext(ctx).Select("id").Where("id = ?", user.OrgID).First(&org).Error; err != nil {
		return user, nil, model.NewError(403, model.CodeForbidden, "平台用户所属组织未知")
	}
	roles, err := s.rolesForUser(ctx, user.ID)
	if err != nil {
		return user, nil, model.NewError(500, model.CodeInternal, "读取用户角色失败")
	}
	if len(roles) == 0 {
		// Unknown platform roles never escalate: the fallback is VIEWER and an
		// explicit audit event records why.
		var role model.Role
		if err := s.Store.DB.WithContext(ctx).Where("code = ?", model.RoleViewer).First(&role).Error; err == nil {
			_ = s.Store.DB.WithContext(ctx).Create(&model.UserRole{UserID: user.ID, RoleID: role.ID}).Error
			roles = []string{model.RoleViewer}
			m := Meta{RequestID: requestID, IP: ip, UserAgent: ua, Actor: &auth.Principal{UserID: user.ID, Username: user.Username, DisplayName: user.DisplayName, OrgID: user.OrgID}}
			s.auditBestEffort(ctx, m, "SSO_ROLE_FALLBACK", "user", user.ID.String(), &user.OrgID, nil, map[string]any{"roles": id.Roles, "fallback": model.RoleViewer})
		}
	}
	return user, roles, nil
}

// SSOExchange consumes the ticket atomically and creates the PDM JWT session.
func (s *Service) SSOExchange(ctx context.Context, ticket, requestID, ip, ua string) (model.Session, *model.AppError) {
	if strings.TrimSpace(ticket) == "" {
		return model.Session{}, model.FieldError("ticket", "REQUIRED", "ticket 不能为空")
	}
	raw, err := s.Store.Cache.GetDelete(ctx, ssoTicketPrefix+ticket)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			s.ssoResult("ticket_invalid")
			return model.Session{}, model.NewError(401, model.CodeSSOTicketInvalid, "票据无效、已过期或已使用")
		}
		return model.Session{}, model.DependencyUnavailable("SSO 票据存储不可用")
	}
	var tp ssoTicketPayload
	if json.Unmarshal([]byte(raw), &tp) != nil {
		return model.Session{}, model.NewError(401, model.CodeSSOTicketInvalid, "票据数据损坏")
	}
	user, roles, err := s.loadUser(ctx, model.ID(tp.UserID))
	if err != nil || (user.Status != "" && user.Status != model.UserStatusActive) {
		return model.Session{}, model.NewError(401, model.CodeSSOTicketInvalid, "用户不可用")
	}
	token, exp, _, err := s.Auth.Issue(user, roles)
	if err != nil {
		return model.Session{}, model.NewError(500, model.CodeInternal, "签发令牌失败")
	}
	perms := auth.PermissionsFor(roles)
	return model.Session{
		Token: token, ExpiresAt: exp.UTC().Format(time.RFC3339),
		User: s.userOut(ctx, user, roles), Permissions: perms, Menus: s.menuSnapshot(ctx, &auth.Principal{Permissions: perms}),
	}, nil
}

// auditBreakGlassFailure records a rejected break-glass attempt. Auditing is
// best-effort (failure counted, never silently dropped) because a rejected
// attempt has no session to protect; successful break-glass stays fail-closed
// through auditSecure.
func (s *Service) auditBreakGlassFailure(ctx context.Context, requestID, ip, ua, username, reason string, user *model.User) {
	actor := &auth.Principal{Kind: "USER", Username: "anonymous", DisplayName: "anonymous"}
	targetID := "0"
	var orgID *model.ID
	if user != nil {
		actor.UserID = user.ID
		actor.Username = user.Username
		actor.DisplayName = user.DisplayName
		actor.OrgID = user.OrgID
		targetID = user.ID.String()
		orgID = &user.OrgID
	}
	s.auditBestEffort(ctx, Meta{RequestID: requestID, IP: ip, UserAgent: ua, Actor: actor},
		"BREAK_GLASS_FAILURE", "user", targetID, orgID, nil,
		map[string]any{"username": username, "reason": clampText(reason, 200)})
}

func (s *Service) BreakGlass(ctx context.Context, req model.BreakGlassRequest, requestID, ip, ua string) (model.Session, *model.AppError) {
	if !s.Cfg.BreakGlassEnabled {
		s.auditBreakGlassFailure(ctx, requestID, ip, ua, req.Username, req.Reason, nil)
		return model.Session{}, model.NewError(403, model.CodeBreakGlassDisabled, "break-glass 未启用")
	}
	if n, err := s.Store.Cache.Incr(ctx, "pdm:breakglass:"+ip, time.Minute); err == nil && int(n) > 5 {
		s.auditBreakGlassFailure(ctx, requestID, ip, ua, req.Username, req.Reason, nil)
		return model.Session{}, model.NewError(429, model.CodeTooManyRequests, "尝试过于频繁")
	}
	req.Username = strings.TrimSpace(req.Username)
	if req.Username == "" || req.Password == "" {
		s.auditBreakGlassFailure(ctx, requestID, ip, ua, req.Username, req.Reason, nil)
		return model.Session{}, model.FieldError("username", "REQUIRED", "用户名和密码不能为空")
	}
	if len(req.Password) < 12 || len(req.Password) > 128 {
		s.auditBreakGlassFailure(ctx, requestID, ip, ua, req.Username, req.Reason, nil)
		return model.Session{}, model.FieldError("password", "LENGTH", "密码长度必须为 12-128")
	}
	if len([]rune(strings.TrimSpace(req.Reason))) < 8 || len([]rune(req.Reason)) > 500 {
		s.auditBreakGlassFailure(ctx, requestID, ip, ua, req.Username, req.Reason, nil)
		return model.Session{}, model.FieldError("reason", "LENGTH", "reason 必须为 8-500 字符")
	}
	var user model.User
	if err := s.Store.DB.WithContext(ctx).Where("username = ?", req.Username).First(&user).Error; err != nil {
		s.auditBreakGlassFailure(ctx, requestID, ip, ua, req.Username, req.Reason, nil)
		return model.Session{}, model.NewError(401, model.CodeInvalidCredentials, "用户名或密码错误")
	}
	if user.Status != "" && user.Status != model.UserStatusActive {
		s.auditBreakGlassFailure(ctx, requestID, ip, ua, req.Username, req.Reason, &user)
		return model.Session{}, model.NewError(401, model.CodeInvalidCredentials, "用户名或密码错误")
	}
	if !auth.CheckPassword(user.PasswordHash, req.Password) {
		s.auditBreakGlassFailure(ctx, requestID, ip, ua, req.Username, req.Reason, &user)
		return model.Session{}, model.NewError(401, model.CodeInvalidCredentials, "用户名或密码错误")
	}
	roles, err := s.rolesForUser(ctx, user.ID)
	if err != nil || !containsString(roles, model.RoleAdmin) {
		s.auditBreakGlassFailure(ctx, requestID, ip, ua, req.Username, req.Reason, &user)
		return model.Session{}, model.NewError(403, model.CodeForbidden, "break-glass 仅限 ADMIN")
	}
	m := Meta{RequestID: requestID, IP: ip, UserAgent: ua, Actor: &auth.Principal{
		UserID: user.ID, Username: user.Username, DisplayName: user.DisplayName, OrgID: user.OrgID, Roles: roles,
	}}
	if aerr := s.auditSecure(ctx, m, "BREAK_GLASS", "user", user.ID.String(), &user.OrgID, nil, map[string]any{
		"reason": req.Reason, "ip": ip,
	}); aerr != nil {
		return model.Session{}, aerr
	}
	token, exp, _, err := s.Auth.Issue(user, roles)
	if err != nil {
		return model.Session{}, model.NewError(500, model.CodeInternal, "签发令牌失败")
	}
	perms := auth.PermissionsFor(roles)
	return model.Session{
		Token: token, ExpiresAt: exp.UTC().Format(time.RFC3339),
		User: s.userOut(ctx, user, roles), Permissions: perms, Menus: s.menuSnapshot(ctx, &auth.Principal{Permissions: perms}),
	}, nil
}

func (s *Service) ssoResult(result string) {
	if s.Metrics != nil {
		s.Metrics.SSOLoginTotal.WithLabelValues(result).Inc()
	}
}

func containsString(v []string, want string) bool {
	for _, x := range v {
		if x == want {
			return true
		}
	}
	return false
}

// SSOAuthorizeDirect is used by tests to keep the provider URL construction
// observable without another exported type.
func (s *Service) SSOAuthorizeDirect(ctx context.Context, redirect string) (model.SsoAuthorizeResponse, *model.AppError) {
	return s.SSOAuthorize(ctx, redirect)
}
