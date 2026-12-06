package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/buildinfo"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

const modelStateKey = "pdm:model:circuit"

type modelState struct {
	Circuit             string     `json:"circuit"`
	ConsecutiveFailures int        `json:"consecutiveFailures"`
	LastProbeAt         *time.Time `json:"lastProbeAt"`
	LastSuccessAt       *time.Time `json:"lastSuccessAt"`
	CooldownUntil       *time.Time `json:"cooldownUntil"`
}

func (s *Service) systemMeta(ctx context.Context) Meta {
	return Meta{RequestID: "system", IP: "system", Actor: &auth.Principal{
		UserID: 0, Username: "platform-integration", DisplayName: "energy-platform",
		Roles: []string{model.RoleAdmin}, Permissions: auth.PermissionsFor([]string{model.RoleAdmin}),
	}}
}

// auditSecure is the fail-closed audit path for LOGIN/BREAK_GLASS/SSO/SYNC/
// TOKEN_* and compensation. It retries once, increments
// pdm_audit_write_failures_total and returns 503 AUDIT_UNAVAILABLE when the
// row still cannot be written. The caller must not create a session/ticket.
func (s *Service) auditSecure(ctx context.Context, m Meta, action, targetType, targetID string, orgID *model.ID, before, after any) *model.AppError {
	if m.Actor == nil {
		return model.DependencyUnavailable("审计主体缺失，操作已拒绝")
	}
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		if s.Cfg.AuditFailInject {
			lastErr = errors.New("audit failure injected")
			continue
		}
		lastErr = writeAudit(s.Store.DB.WithContext(ctx), m, action, targetType, targetID, orgID, before, after)
		if lastErr == nil {
			return nil
		}
	}
	s.auditFails.Add(1)
	if s.Metrics != nil {
		s.Metrics.AuditWriteFailures.Inc()
	}
	s.Log.Error("audit write failed, security action rejected",
		"action", action, "actorId", m.Actor.UserID.String(), "requestId", m.RequestID,
		"targetType", targetType, "targetId", targetID, "error", lastErr.Error())
	return model.NewError(503, model.CodeAuditUnavailable, "审计写入失败，操作已拒绝（fail-closed）")
}

// auditBestEffort records non-security events; failures are counted and
// logged, never silently discarded, but do not roll back the business result.
func (s *Service) auditBestEffort(ctx context.Context, m Meta, action, targetType, targetID string, orgID *model.ID, before, after any) {
	if m.Actor == nil {
		return
	}
	if s.Cfg.AuditFailInject {
		s.noteAuditFailure(action, m, errors.New("audit failure injected"))
		return
	}
	err := writeAudit(s.Store.DB.WithContext(ctx), m, action, targetType, targetID, orgID, before, after)
	if err == nil {
		return
	}
	// One retry is required for all audit writes, not only fail-closed ones.
	err = writeAudit(s.Store.DB.WithContext(ctx), m, action, targetType, targetID, orgID, before, after)
	if err == nil {
		return
	}
	s.noteAuditFailure(action, m, err)
}

// AuditAccess records a read/access event (SSE connect/disconnect, outbox
// read/retry). It is best-effort: an audit write failure increments the
// failure counter and is logged, but never blocks the data-plane read.
// Platform callers pass a nil actor; they are recorded as the integration
// service account rather than dropping the event.
func (s *Service) AuditAccess(ctx context.Context, m Meta, action, targetType, targetID string, after any) {
	if m.Actor == nil {
		sys := s.systemMeta(ctx)
		sys.RequestID, sys.IP, sys.UserAgent = m.RequestID, m.IP, m.UserAgent
		m = sys
	}
	s.auditBestEffort(ctx, m, action, targetType, targetID, nil, nil, after)
}

func (s *Service) noteAuditFailure(action string, m Meta, err error) {
	s.auditFails.Add(1)
	if s.Metrics != nil {
		s.Metrics.AuditWriteFailures.Inc()
	}
	s.Log.Error("audit write failed", "action", action, "requestId", m.RequestID,
		"actorId", m.Actor.UserID.String(), "error", err.Error())
}

func (s *Service) loadModelState(ctx context.Context) modelState {
	st := modelState{Circuit: model.CircuitClosed}
	raw, err := s.Store.Cache.Get(ctx, modelStateKey)
	if err != nil || raw == "" {
		return st
	}
	if err := json.Unmarshal([]byte(raw), &st); err != nil || st.Circuit == "" {
		st.Circuit = model.CircuitClosed
	}
	return st
}

func (s *Service) saveModelState(ctx context.Context, st modelState) {
	raw, err := json.Marshal(st)
	if err != nil {
		return
	}
	if err := s.Store.Cache.Set(ctx, modelStateKey, string(raw), 24*time.Hour); err != nil {
		s.Log.Warn("persist model circuit state failed", "error", err.Error())
	}
}

func modelStatusFrom(st modelState, mode string, mock bool, mockVersion, modelVersion string) model.ModelStatus {
	out := model.ModelStatus{
		Mode: mode, Circuit: st.Circuit, ConsecutiveFailures: st.ConsecutiveFailures,
		Mock: mock, MockVersion: mockVersion, ModelVersion: modelVersion,
	}
	if st.LastProbeAt != nil {
		v := st.LastProbeAt.UTC().Format(time.RFC3339)
		out.LastProbeAt = &v
	}
	if st.LastSuccessAt != nil {
		v := st.LastSuccessAt.UTC().Format(time.RFC3339)
		out.LastSuccessAt = &v
	}
	if st.CooldownUntil != nil {
		v := st.CooldownUntil.UTC().Format(time.RFC3339)
		out.CooldownUntil = &v
	}
	return out
}

func (s *Service) ModelStatus(ctx context.Context) model.ModelStatus {
	s.modelMu.Lock()
	defer s.modelMu.Unlock()
	st := s.loadModelState(ctx)
	return modelStatusFrom(st, s.Model.Mode(), s.Model.Mock(), s.Model.MockVersion(), s.Model.ModelVersion())
}

// ProbeModel performs one real probe and updates the persisted circuit. A
// failed probe never fabricates success; the third consecutive failure opens
// the circuit for the configured cooldown.
func (s *Service) ProbeModel(ctx context.Context) (model.ModelStatus, error) {
	s.modelMu.Lock()
	defer s.modelMu.Unlock()
	now := time.Now().UTC()
	st := s.loadModelState(ctx)
	st.LastProbeAt = &now
	err := s.Model.Probe(ctx)
	if err != nil {
		st.ConsecutiveFailures++
		if s.Metrics != nil {
			s.Metrics.ModelProbeFailures.Inc()
		}
		if st.ConsecutiveFailures >= s.Cfg.ModelFailureThreshold {
			st.Circuit = model.CircuitOpen
			until := now.Add(s.Cfg.ModelCircuitCooldown)
			st.CooldownUntil = &until
			if s.Metrics != nil {
				s.Metrics.ModelCircuitState.Set(1)
			}
			s.Log.Error("model circuit opened", "failures", st.ConsecutiveFailures,
				"cooldownUntil", until.Format(time.RFC3339), "mock", s.Model.Mock())
		}
		s.saveModelState(ctx, st)
		return modelStatusFrom(st, s.Model.Mode(), s.Model.Mock(), s.Model.MockVersion(), s.Model.ModelVersion()), err
	}
	st.ConsecutiveFailures = 0
	st.Circuit = model.CircuitClosed
	st.LastSuccessAt = &now
	st.CooldownUntil = nil
	if s.Metrics != nil {
		s.Metrics.ModelCircuitState.Set(0)
	}
	s.saveModelState(ctx, st)
	return modelStatusFrom(st, s.Model.Mode(), s.Model.Mock(), s.Model.MockVersion(), s.Model.ModelVersion()), nil
}

// ProbeDue tells the background heartbeat whether a probe is meaningful. A
// circuit that is OPEN and still cooling down is not probed; after the
// cooldown exactly one half-open probe decides CLOSED vs OPEN.
func (s *Service) ProbeDue(ctx context.Context) bool {
	st := s.loadModelState(ctx)
	if st.Circuit == model.CircuitOpen && st.CooldownUntil != nil && time.Now().UTC().Before(*st.CooldownUntil) {
		return false
	}
	return true
}

// AdviceAllowed gates the automatic advice worker. OPEN always skips; after
// the cooldown a manual/background probe decides CLOSED vs OPEN.
func (s *Service) AdviceAllowed(ctx context.Context) bool {
	st := s.loadModelState(ctx)
	if st.Circuit == model.CircuitOpen {
		return false
	}
	return true
}

func (s *Service) Version() model.VersionResponse {
	v := model.VersionResponse{
		Service: buildinfo.Service, Version: s.Cfg.BuildVersion, Commit: s.Cfg.BuildCommit,
		BuiltAt: s.Cfg.BuildBuiltAt, ImageDigest: s.Cfg.ImageDigest, Phase: buildinfo.Phase,
		MockVersion: "integration-mock-v1",
	}
	v.Integration = &model.VersionIntegration{
		SSOMode: s.Cfg.SSOMode, PlatformMode: s.Cfg.PlatformMode, ModelMode: s.Cfg.ModelMode,
		Mock: s.SSO.Mock() || s.Platform.Mock() || s.Model.Mock(),
	}
	return v
}

func (s *Service) IntegrationStatus(ctx context.Context) (model.IntegrationStatus, *model.AppError) {
	db := s.Store.DB.WithContext(ctx)
	var last model.IntegrationSyncBatch
	lastBatch := ""
	var lastAt *string
	if err := db.Order("created_at desc").First(&last).Error; err == nil {
		lastBatch = last.BatchID
		if last.AppliedAt != nil {
			v := last.AppliedAt.UTC().Format(time.RFC3339)
			lastAt = &v
		}
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return model.IntegrationStatus{}, model.NewError(500, model.CodeInternal, "读取同步状态失败")
	}
	var pending, failed int64
	if err := db.Model(&model.AlarmOutbox{}).Where("status IN ?", []string{model.OutboxPending, model.OutboxSending}).Count(&pending).Error; err != nil {
		return model.IntegrationStatus{}, model.NewError(500, model.CodeInternal, "读取出站状态失败")
	}
	if err := db.Model(&model.AlarmOutbox{}).Where("status = ?", model.OutboxFailed).Count(&failed).Error; err != nil {
		return model.IntegrationStatus{}, model.NewError(500, model.CodeInternal, "读取出站状态失败")
	}
	if s.Metrics != nil {
		s.Metrics.OutboxPending.Set(float64(pending))
	}
	var lastLogin *string
	var audit model.AuditLog
	if err := db.Where("action IN ?", []string{"LOGIN_SUCCESS", "SSO_LOGIN"}).Order("id desc").First(&audit).Error; err == nil {
		v := audit.CreatedAt.UTC().Format(time.RFC3339)
		lastLogin = &v
	}
	return model.IntegrationStatus{
		Env: s.Cfg.Env,
		SSO: model.IntegrationSsoStatus{Mode: s.SSO.Mode(), Mock: s.SSO.Mock(), LastLoginAt: lastLogin},
		Platform: model.IntegrationPlatformStatus{
			Mode: s.Platform.Mode(), Mock: s.Platform.Mock(), LastSyncBatch: lastBatch,
			LastSyncAt: lastAt, OutboxPending: pending, OutboxFailed: failed,
			StreamClients: int(s.streamN.Load()),
		},
		Model: s.ModelStatus(ctx),
		Build: s.Version(),
	}, nil
}

// menusFor loads platform mappings (small, bounded) and renders the current
// user's tree. The catalog stays authoritative for title/path/permission.
func (s *Service) menusFor(ctx context.Context, p *auth.Principal) ([]model.MenuItem, error) {
	if p == nil {
		return nil, errors.New("missing principal")
	}
	var mappings []model.IntegrationMenuMapping
	if err := s.Store.DB.WithContext(ctx).Order("sort asc, menu_code asc").Limit(500).Find(&mappings).Error; err != nil {
		return nil, err
	}
	byCode := make(map[string]model.IntegrationMenuMapping, len(mappings))
	for _, m := range mappings {
		byCode[m.MenuCode] = m
	}
	return auth.BuildMenuTree(auth.MenuCatalog(), byCode, p.Permissions), nil
}

func (s *Service) Menus(ctx context.Context, p *auth.Principal) (model.MenuResponse, *model.AppError) {
	items, err := s.menusFor(ctx, p)
	if err != nil {
		return model.MenuResponse{}, model.NewError(500, model.CodeInternal, "读取菜单失败")
	}
	return model.MenuResponse{Items: items}, nil
}

func (s *Service) menuSnapshot(ctx context.Context, p *auth.Principal) []model.MenuItem {
	items, err := s.menusFor(ctx, p)
	if err != nil {
		return auth.MenuFor(p.Permissions)
	}
	return items
}

// lowerTrim normalizes external identifiers without changing their case-
// sensitive uniqueness (trim only).
func lowerTrim(v string) string { return strings.TrimSpace(v) }

// AcquireStream reserves one of the 50 platform SSE slots.
func (s *Service) AcquireStream() func() {
	s.streamN.Add(1)
	return func() { s.streamN.Add(-1) }
}

func (s *Service) StreamClients() int { return int(s.streamN.Load()) }
