package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jiageli/pdm-platform/backend/internal/config"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

// MenuDef is one node of the platform menu tree. Code is the stable PDM menu
// code; PlatformCode is the external identifier used for idempotent mapping.
type MenuDef struct {
	Code               string `json:"code"`
	PlatformCode       string `json:"platformCode"`
	ParentCode         string `json:"parentCode,omitempty"`
	ParentPlatformCode string `json:"parentPlatformCode,omitempty"`
	Title              string `json:"title"`
	Path               string `json:"path,omitempty"`
	Icon               string `json:"icon,omitempty"`
	Sort               int    `json:"sort"`
	Permission         string `json:"permission,omitempty"`
	Visible            bool   `json:"visible"`
}

type MenuFetch struct {
	Items       []MenuDef
	Source      string
	Mock        bool
	MockVersion string
}

type OutboundAlarm struct {
	EventID       string
	BatchKey      string
	AlarmID       model.ID
	EquipmentCode string
	Severity      string
	Status        string
	OccurredAt    time.Time
	Version       int
}

type PlatformClient interface {
	Mode() string
	Mock() bool
	MockVersion() string
	FetchMenus(ctx context.Context) (MenuFetch, error)
	SendAlarm(ctx context.Context, alarm OutboundAlarm) (map[string]any, error)
}

func NewPlatformClient(cfg *config.Config) PlatformClient {
	if cfg.PlatformMode == "real" {
		return &realPlatformClient{cfg: cfg, http: &http.Client{Timeout: 10 * time.Second}}
	}
	return &mockPlatformClient{cfg: cfg, sink: &MockAlarmSink{}}
}

// MockMenus is the deterministic platform fixture. Every platformCode maps to
// a catalog code so the menu tree topology is asserted by D-04.
func MockMenus() []MenuDef {
	return []MenuDef{
		{Code: "pdm", PlatformCode: "pdm", Title: "预测性维护", Icon: "pdm", Sort: 0, Visible: true},
		{Code: "group-monitor", PlatformCode: "pdm.monitor-group", ParentCode: "pdm", ParentPlatformCode: "pdm", Title: "运行监控", Icon: "monitor", Sort: 10, Visible: true},
		{Code: "dashboard", PlatformCode: "pdm.dashboard", ParentCode: "group-monitor", ParentPlatformCode: "pdm.monitor-group", Title: "总览", Path: "/dashboard", Icon: "dashboard", Sort: 11, Permission: "stats:read", Visible: true},
		{Code: "monitor", PlatformCode: "pdm.monitor", ParentCode: "group-monitor", ParentPlatformCode: "pdm.monitor-group", Title: "在线监测", Path: "/monitor", Icon: "monitor", Sort: 12, Permission: "monitor:read", Visible: true},
		{Code: "alarms", PlatformCode: "pdm.alarms", ParentCode: "group-monitor", ParentPlatformCode: "pdm.monitor-group", Title: "告警中心", Path: "/alarms", Icon: "alarm", Sort: 13, Permission: "alarm:read", Visible: true},
		{Code: "group-master", PlatformCode: "pdm.master-group", ParentCode: "pdm", ParentPlatformCode: "pdm", Title: "主数据", Icon: "equipment", Sort: 20, Visible: true},
		{Code: "equipments", PlatformCode: "pdm.equipments", ParentCode: "group-master", ParentPlatformCode: "pdm.master-group", Title: "设备管理", Path: "/equipments", Icon: "equipment", Sort: 21, Permission: "equipment:read", Visible: true},
		{Code: "parameters", PlatformCode: "pdm.parameters", ParentCode: "group-master", ParentPlatformCode: "pdm.master-group", Title: "参数库", Path: "/parameters", Icon: "parameter", Sort: 22, Permission: "parameter:read", Visible: true},
		{Code: "sensors", PlatformCode: "pdm.sensors", ParentCode: "group-master", ParentPlatformCode: "pdm.master-group", Title: "传感器", Path: "/sensors", Icon: "sensor", Sort: 23, Permission: "sensor:read", Visible: true},
		{Code: "points", PlatformCode: "pdm.points", ParentCode: "group-master", ParentPlatformCode: "pdm.master-group", Title: "测点", Path: "/points", Icon: "point", Sort: 24, Permission: "point:read", Visible: true},
		{Code: "import", PlatformCode: "pdm.import", ParentCode: "group-master", ParentPlatformCode: "pdm.master-group", Title: "导入导出", Path: "/import", Icon: "import", Sort: 25, Permission: "equipment:import", Visible: true},
		{Code: "group-maintenance", PlatformCode: "pdm.maintenance-group", ParentCode: "pdm", ParentPlatformCode: "pdm", Title: "运维闭环", Icon: "workorder", Sort: 30, Visible: true},
		{Code: "faults", PlatformCode: "pdm.faults", ParentCode: "group-maintenance", ParentPlatformCode: "pdm.maintenance-group", Title: "故障清单", Path: "/faults", Icon: "fault", Sort: 31, Permission: "fault:read", Visible: true},
		{Code: "hazards", PlatformCode: "pdm.hazards", ParentCode: "group-maintenance", ParentPlatformCode: "pdm.maintenance-group", Title: "隐患清单", Path: "/hazards", Icon: "hazard", Sort: 32, Permission: "hazard:read", Visible: true},
		{Code: "workorders", PlatformCode: "pdm.workorders", ParentCode: "group-maintenance", ParentPlatformCode: "pdm.maintenance-group", Title: "工单", Path: "/workorders", Icon: "workorder", Sort: 33, Permission: "workorder:read", Visible: true},
		{Code: "group-ai", PlatformCode: "pdm.ai-group", ParentCode: "pdm", ParentPlatformCode: "pdm", Title: "智能诊断", Icon: "ai", Sort: 40, Visible: true},
		{Code: "qa", PlatformCode: "pdm.qa", ParentCode: "group-ai", ParentPlatformCode: "pdm.ai-group", Title: "智能问答", Path: "/ai/qa", Icon: "ai", Sort: 41, Permission: "ai:ask", Visible: true},
		{Code: "knowledge", PlatformCode: "pdm.knowledge", ParentCode: "group-ai", ParentPlatformCode: "pdm.ai-group", Title: "知识库", Path: "/knowledge", Icon: "knowledge", Sort: 42, Permission: "knowledge:read", Visible: true},
		{Code: "group-governance", PlatformCode: "pdm.governance-group", ParentCode: "pdm", ParentPlatformCode: "pdm", Title: "系统治理", Icon: "audit", Sort: 50, Visible: true},
		{Code: "audits", PlatformCode: "pdm.audits", ParentCode: "group-governance", ParentPlatformCode: "pdm.governance-group", Title: "审计日志", Path: "/audits", Icon: "audit", Sort: 51, Permission: "audit:read", Visible: true},
	}
}

type mockPlatformClient struct {
	cfg  *config.Config
	sink *MockAlarmSink
}

func (p *mockPlatformClient) Mode() string        { return "mock" }
func (p *mockPlatformClient) Mock() bool          { return true }
func (p *mockPlatformClient) MockVersion() string { return "mock-platform-v1" }
func (p *mockPlatformClient) FetchMenus(context.Context) (MenuFetch, error) {
	return MenuFetch{Items: MockMenus(), Source: "mock", Mock: true, MockVersion: p.MockVersion()}, nil
}
func (p *mockPlatformClient) SendAlarm(_ context.Context, a OutboundAlarm) (map[string]any, error) {
	if a.EventID == "" {
		return nil, errors.New("eventId required")
	}
	dup := p.sink.Add(a)
	return map[string]any{
		"mock": true, "mockVersion": p.MockVersion(), "eventId": a.EventID,
		"duplicate": dup, "receivedAt": time.Now().UTC().Format(time.RFC3339),
	}, nil
}
func (p *mockPlatformClient) Sink() *MockAlarmSink { return p.sink }

// MockAlarmSink is the in-process platform inbox used by D-05. It dedupes by
// eventId exactly like the real platform idempotency key.
type MockAlarmSink struct {
	mu    sync.Mutex
	items []model.MockAlarmItem
	seen  map[string]bool
}

func (s *MockAlarmSink) Add(a OutboundAlarm) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.seen == nil {
		s.seen = map[string]bool{}
	}
	dup := s.seen[a.EventID]
	if !dup {
		s.seen[a.EventID] = true
		s.items = append(s.items, model.MockAlarmItem{
			BatchKey: a.BatchKey, EventID: a.EventID, AlarmID: a.AlarmID.String(),
			IdempotencyKey: a.EventID, ReceivedAt: time.Now().UTC().Format(time.RFC3339),
		})
	}
	return dup
}

func (s *MockAlarmSink) List() []model.MockAlarmItem {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]model.MockAlarmItem, len(s.items))
	copy(out, s.items)
	sort.Slice(out, func(i, j int) bool { return out[i].ReceivedAt < out[j].ReceivedAt })
	return out
}

func (s *MockAlarmSink) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items = nil
	s.seen = map[string]bool{}
}

type realPlatformClient struct {
	cfg  *config.Config
	http *http.Client
}

func (p *realPlatformClient) Mode() string        { return "real" }
func (p *realPlatformClient) Mock() bool          { return false }
func (p *realPlatformClient) MockVersion() string { return "" }

func (p *realPlatformClient) FetchMenus(ctx context.Context) (MenuFetch, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(p.cfg.PlatformBaseURL, "/")+"/menus", nil)
	if err != nil {
		return MenuFetch{}, err
	}
	req.Header.Set("X-Platform-Token", p.cfg.PlatformToken)
	resp, err := p.http.Do(req)
	if err != nil {
		return MenuFetch{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return MenuFetch{}, fmt.Errorf("platform menus status %d", resp.StatusCode)
	}
	var out struct {
		Items []MenuDef `json:"items"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&out); err != nil {
		return MenuFetch{}, err
	}
	return MenuFetch{Items: out.Items, Source: "platform", Mock: false}, nil
}

func (p *realPlatformClient) SendAlarm(ctx context.Context, a OutboundAlarm) (map[string]any, error) {
	payload := map[string]any{
		"eventId": a.EventID, "batchKey": a.BatchKey, "alarmId": a.AlarmID.String(),
		"equipmentCode": a.EquipmentCode, "severity": a.Severity, "status": a.Status,
		"occurredAt": a.OccurredAt.UTC().Format(time.RFC3339), "version": a.Version,
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(p.cfg.PlatformBaseURL, "/")+"/alarms", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", a.EventID)
	req.Header.Set("X-Platform-Token", p.cfg.PlatformToken)
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	req.Header.Set("X-Platform-Timestamp", ts)
	req.Header.Set("X-Platform-Signature", SignBody(p.cfg.PlatformSigningSecret, ts, body))
	resp, err := p.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("platform alarm status %d", resp.StatusCode)
	}
	out := map[string]any{}
	_ = json.Unmarshal(raw, &out)
	return out, nil
}
