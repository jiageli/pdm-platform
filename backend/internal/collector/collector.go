// Package collector defines the FR-22 collector adapter contract and a small
// HTTP-only reference implementation. It deliberately has no database/Redis
// dependency: collectors must never connect directly to the PDM storage.
package collector

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	ModeRealtime = "REALTIME"
	ModeBackfill = "BACKFILL"
)

type Point struct {
	PointID string    `json:"pointId"`
	TS      time.Time `json:"ts"`
	Value   float64   `json:"value"`
	Quality string    `json:"quality,omitempty"`
}

type Window struct {
	DeviceID string
	From     time.Time
	To       time.Time
	Points   []Point
}

type Batch struct {
	BatchID  string  `json:"batchId"`
	Mode     string  `json:"mode"`
	DeviceID string  `json:"deviceId"`
	Points   []Point `json:"points"`
}

type FlushResult struct {
	Accepted   int    `json:"accepted"`
	Rejected   int    `json:"rejected"`
	Duplicates int    `json:"duplicates"`
	OutOfOrder int    `json:"outOfOrder"`
	TraceID    string `json:"traceId"`
}

type HeartbeatResult struct {
	DeviceID string `json:"deviceId"`
	Accepted bool   `json:"accepted"`
	Offline  bool   `json:"offline"`
	TraceID  string `json:"traceId"`
}

// Adapter is the contract required by the P0-A review: Collect/Flush/Heartbeat
// only. Implementations must not hold DB credentials or use direct SQL.
type Adapter interface {
	Collect(ctx context.Context, window Window) (Batch, error)
	Flush(ctx context.Context, batch Batch) error
	Heartbeat(ctx context.Context) error
}

// HTTPAdapter is an example collector that speaks only to the public
// :30030/api/ edge. It retries with exponential backoff and reuses the exact
// batchId, ts and trace id on every attempt.
type HTTPAdapter struct {
	BaseURL      string
	DeviceID     string
	DeviceToken  string
	AgentVersion string
	Client       *http.Client
	Sleep        func(context.Context, time.Duration) error
	MaxAttempts  int
}

func NewHTTPAdapter(baseURL, deviceID, token, agentVersion string) *HTTPAdapter {
	return &HTTPAdapter{
		BaseURL:      strings.TrimRight(baseURL, "/"),
		DeviceID:     deviceID,
		DeviceToken:  token,
		AgentVersion: agentVersion,
		Client:       &http.Client{Timeout: 15 * time.Second},
		Sleep:        sleepContext,
		MaxAttempts:  3,
	}
}

func sleepContext(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func (a *HTTPAdapter) Collect(_ context.Context, window Window) (Batch, error) {
	points := make([]Point, 0, len(window.Points))
	for _, p := range window.Points {
		if p.TS.Before(window.From) || p.TS.After(window.To) {
			continue
		}
		if p.Quality == "" {
			p.Quality = "GOOD"
		}
		points = append(points, p)
	}
	batchID := fmt.Sprintf("%s-%d", window.DeviceID, window.From.UTC().UnixMilli())
	if len(batchID) < 8 {
		batchID = "batch-" + batchID
	}
	if len(batchID) > 64 {
		batchID = batchID[:64]
	}
	return Batch{BatchID: batchID, Mode: ModeRealtime, DeviceID: window.DeviceID, Points: points}, nil
}

func (a *HTTPAdapter) Flush(ctx context.Context, batch Batch) error {
	if len(batch.Points) == 0 {
		return nil
	}
	traceID := fmt.Sprintf("collector-%s-%d", batch.BatchID, batch.Points[0].TS.UTC().UnixNano())
	body, err := json.Marshal(batch)
	if err != nil {
		return err
	}
	attempts := a.MaxAttempts
	if attempts < 1 {
		attempts = 1
	}
	var lastErr error
	for attempt := 1; attempt <= attempts; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.BaseURL+"/api/v1/telemetry/points", bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Device-Token", a.DeviceToken)
		req.Header.Set("X-Request-ID", traceID)
		resp, err := a.Client.Do(req)
		if err != nil {
			lastErr = err
		} else {
			raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
			_ = resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				return nil
			}
			lastErr = fmt.Errorf("flush status %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
			if resp.StatusCode < 500 && resp.StatusCode != http.StatusTooManyRequests {
				return lastErr
			}
		}
		if attempt < attempts {
			backoff := time.Duration(1<<uint(attempt-1)) * time.Second
			if err := a.Sleep(ctx, backoff); err != nil {
				return err
			}
		}
	}
	return lastErr
}

func (a *HTTPAdapter) Heartbeat(ctx context.Context) error {
	payload := map[string]any{
		"deviceId":     a.DeviceID,
		"agentVersion": a.AgentVersion,
		"buffered":     0,
		"sentAt":       time.Now().UTC().Format(time.RFC3339Nano),
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.BaseURL+"/api/v1/telemetry/heartbeat", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Device-Token", a.DeviceToken)
	req.Header.Set("X-Request-ID", fmt.Sprintf("collector-heartbeat-%d", time.Now().UTC().UnixNano()))
	resp, err := a.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		return fmt.Errorf("heartbeat status %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	return nil
}
