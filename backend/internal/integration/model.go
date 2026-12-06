package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/jiageli/pdm-platform/backend/internal/config"
)

// ModelClient talks to the P1 mechanism/model service. It never trains a
// model and never invents a diagnosis when the circuit is open.
type ModelClient interface {
	Mode() string
	Mock() bool
	MockVersion() string
	ModelVersion() string
	Probe(ctx context.Context) error
	Compensate(ctx context.Context, requestID string, adviceID uint64) (map[string]any, error)
	InjectFailures(count int)
	Recover()
}

func NewModelClient(cfg *config.Config) ModelClient {
	if cfg.ModelMode == "remote" {
		return &remoteModelClient{cfg: cfg, http: &http.Client{Timeout: cfg.MechanismTimeout}}
	}
	return &stubModelClient{}
}

type stubModelClient struct {
	failures atomic.Int64
}

func (c *stubModelClient) Mode() string         { return "stub" }
func (c *stubModelClient) Mock() bool           { return true }
func (c *stubModelClient) MockVersion() string  { return "mock-model-v1" }
func (c *stubModelClient) ModelVersion() string { return "stub-model-v1" }

func (c *stubModelClient) Probe(context.Context) error {
	if c.failures.Load() > 0 {
		c.failures.Add(-1)
		return errors.New("injected model probe failure")
	}
	return nil
}

func (c *stubModelClient) Compensate(_ context.Context, requestID string, adviceID uint64) (map[string]any, error) {
	return map[string]any{
		"mock": true, "mockVersion": c.MockVersion(), "requestId": requestID,
		"adviceId": adviceID, "accepted": true, "receivedAt": time.Now().UTC().Format(time.RFC3339),
	}, nil
}

func (c *stubModelClient) InjectFailures(count int) { c.failures.Store(int64(count)) }
func (c *stubModelClient) Recover()                 { c.failures.Store(0) }

type remoteModelClient struct {
	cfg  *config.Config
	http *http.Client
}

func (c *remoteModelClient) Mode() string         { return "remote" }
func (c *remoteModelClient) Mock() bool           { return false }
func (c *remoteModelClient) MockVersion() string  { return "" }
func (c *remoteModelClient) ModelVersion() string { return "remote" }

func (c *remoteModelClient) Probe(ctx context.Context) error {
	if strings.TrimSpace(c.cfg.ModelServiceURL) == "" {
		return errors.New("PDM_MODEL_SERVICE_URL is empty")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(c.cfg.ModelServiceURL, "/")+"/health", nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("model health status %d", resp.StatusCode)
	}
	return nil
}

func (c *remoteModelClient) Compensate(ctx context.Context, requestID string, adviceID uint64) (map[string]any, error) {
	body, _ := json.Marshal(map[string]any{"requestId": requestID, "adviceId": adviceID})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.cfg.ModelServiceURL, "/")+"/compensate", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", requestID)
	if c.cfg.PlatformToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.cfg.PlatformToken)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("model compensate status %d", resp.StatusCode)
	}
	out := map[string]any{}
	_ = json.Unmarshal(raw, &out)
	return out, nil
}

func (c *remoteModelClient) InjectFailures(int) {}
func (c *remoteModelClient) Recover()           {}
