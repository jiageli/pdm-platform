// Package ai contains P0-A adapter placeholders only. Real SSO/org integration
// is P2 and real LLM/mechanism calls are P1; P0-A must start with all PDM_LLM_*
// variables empty and never call a model.
package ai

import (
	"context"
	"net/url"
)

// SSOProvider is the seam used by /auth/sso/authorize. P2 replaces MockSSO
// without changing the HTTP handler.
type SSOProvider interface {
	AuthorizeURL(redirect, state string) (string, error)
}

type MockSSO struct{ BaseURL string }

func (m MockSSO) AuthorizeURL(redirect, state string) (string, error) {
	base := m.BaseURL
	if base == "" {
		base = "https://mock-sso.local/authorize"
	}
	u, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set("mode", "mock")
	if redirect != "" {
		q.Set("redirect", redirect)
	}
	if state != "" {
		q.Set("state", state)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// TSDB is intentionally empty in P0-A; P0-B provides the MySQL partition
// implementation and P2 may replace it with ClickHouse.
type TSDB interface {
	Write(ctx context.Context, samples []Sample) error
	Query(ctx context.Context, query Query) (Series, error)
}

type Sample struct {
	EquipmentID string
	PointID     string
	Timestamp   int64
	Value       float64
	Quality     string
}

type Query struct {
	PointIDs []string
	From     int64
	To       int64
}

type Series struct {
	PointID string
	Values  []Sample
}

// LLMConfig is read from the environment and is allowed to be entirely empty.
type LLMConfig struct {
	BaseURL string
	APIKey  string
	Model   string
}

func (c LLMConfig) Enabled() bool { return c.BaseURL != "" && c.APIKey != "" && c.Model != "" }
