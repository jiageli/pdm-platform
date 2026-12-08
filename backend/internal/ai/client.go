package ai

import (
	"io"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/jiageli/pdm-platform/backend/internal/model"
)

var ErrUnavailable = errors.New("ai service unavailable")

type Client struct {
	BaseURL string
	Token   string
	HTTP    *http.Client

	mu       sync.Mutex
	failures int
	openedAt time.Time
}

func NewClient(baseURL, token string, timeout time.Duration) *Client {
	if timeout <= 0 {
		timeout = 13 * time.Second
	}
	return &Client{
		BaseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		Token:   token,
		HTTP:    &http.Client{Timeout: timeout},
	}
}

func (c *Client) Enabled() bool { return c != nil && c.BaseURL != "" && c.Token != "" }

func (c *Client) allow() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.failures < 3 {
		return true
	}
	if time.Since(c.openedAt) >= 60*time.Second {
		c.failures = 0
		c.openedAt = time.Time{}
		return true
	}
	return false
}

func (c *Client) record(ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if ok {
		c.failures = 0
		c.openedAt = time.Time{}
		return
	}
	c.failures++
	if c.failures >= 3 {
		c.openedAt = time.Now()
	}
}

type QADocument struct {
	SourceID        string `json:"sourceId"`
	Title           string `json:"title"`
	Text            string `json:"text"`
	KnowledgeBaseID string `json:"knowledgeBaseId"`
}

type QARequest struct {
	RequestID        string       `json:"requestId,omitempty"`
	Question         string       `json:"question"`
	KnowledgeBaseIDs []string     `json:"knowledgeBaseIds"`
	WebEnabled       bool         `json:"webEnabled"`
	TopK             int          `json:"topK"`
	Documents        []QADocument `json:"documents"`
}

type AIResponseCitation struct {
	SourceID        string  `json:"sourceId"`
	Title           string  `json:"title"`
	Snippet         string  `json:"snippet"`
	Score           float64 `json:"score"`
	KnowledgeBaseID string  `json:"knowledgeBaseId"`
	ChunkID         string  `json:"chunkId"`
}

type QAResponse struct {
	Status             string               `json:"status"`
	Answer             string               `json:"answer"`
	Citations          []AIResponseCitation `json:"citations"`
	CitationMode       string               `json:"citationMode"`
	NoHit              bool                 `json:"noHit"`
	Blocked            bool                 `json:"blocked"`
	Source             string               `json:"source"`
	SafetyNotice       string               `json:"safetyNotice"`
	Degraded           bool                 `json:"degraded"`
	DegradedReason     string               `json:"degradedReason"`
	DegradedReasonCode string               `json:"degradedReasonCode"`
	ModelVersion       string               `json:"modelVersion"`
	LlmCalled          bool                 `json:"llmCalled"`
}

type DiagnosisAIRequest struct {
	RequestID        string                `json:"requestId,omitempty"`
	EquipmentID      string                `json:"equipmentId"`
	EquipmentName    string                `json:"equipmentName"`
	EquipmentType    string                `json:"equipmentType"`
	Condition        string                `json:"condition"`
	SpeedHz          *float64              `json:"speedHz,omitempty"`
	Telemetry        []Observation         `json:"telemetry"`
	Alarms           []AlarmObservation    `json:"alarms"`
	Mechanism        model.MechanismResult `json:"mechanism"`
	KnowledgeBaseIDs []string              `json:"knowledgeBaseIds"`
	WebEnabled       bool                  `json:"webEnabled"`
	TopK             int                   `json:"topK"`
}

type ActionResponse struct {
	Index     int    `json:"index"`
	Action    string `json:"action"`
	Object    string `json:"object"`
	Frequency string `json:"frequency"`
	Deadline  string `json:"deadline"`
	Text      string `json:"text"`
}

type DiagnosisAIResponse struct {
	Status             string               `json:"status"`
	Analysis           string               `json:"analysis"`
	Suggestions        []string             `json:"suggestions"`
	Actions            []ActionResponse     `json:"actions"`
	SafetyNotice       string               `json:"safetyNotice"`
	Citations          []AIResponseCitation `json:"citations"`
	CitationMode       string               `json:"citationMode"`
	Source             string               `json:"source"`
	Degraded           bool                 `json:"degraded"`
	DegradedReason     string               `json:"degradedReason"`
	DegradedReasonCode string               `json:"degradedReasonCode"`
	SafetyRetries      int                  `json:"safetyRetries"`
	ModelVersion       string               `json:"modelVersion"`
	LlmCalled          bool                 `json:"llmCalled"`
}

func (c *Client) post(ctx context.Context, path string, in any, out any) error {
	if !c.Enabled() {
		return ErrUnavailable
	}
	if !c.allow() {
		return fmt.Errorf("%w: circuit open", ErrUnavailable)
	}
	raw, err := json.Marshal(in)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+path, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.Token)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		c.record(false)
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		c.record(false)
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("ai service status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		c.record(false)
		return fmt.Errorf("ai response invalid: %w", err)
	}
	c.record(true)
	return nil
}

func (c *Client) QA(ctx context.Context, in QARequest) (QAResponse, error) {
	var out QAResponse
	err := c.post(ctx, "/v1/qa", in, &out)
	return out, err
}

func (c *Client) Diagnose(ctx context.Context, in DiagnosisAIRequest) (DiagnosisAIResponse, error) {
	var out DiagnosisAIResponse
	err := c.post(ctx, "/v1/diagnose", in, &out)
	return out, err
}
