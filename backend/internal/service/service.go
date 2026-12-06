package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"

	"github.com/jiageli/pdm-platform/backend/internal/ai"
	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/config"
	"github.com/jiageli/pdm-platform/backend/internal/integration"
	"github.com/jiageli/pdm-platform/backend/internal/model"
	"github.com/jiageli/pdm-platform/backend/internal/observability"
	"github.com/jiageli/pdm-platform/backend/internal/store"
	"github.com/jiageli/pdm-platform/backend/internal/telemetry"
	"github.com/jiageli/pdm-platform/backend/internal/timeseries"
)

type Service struct {
	Store     *store.Store
	Cfg       *config.Config
	Auth      *auth.Manager
	Log       *slog.Logger
	TS        timeseries.TimeSeriesStore
	Ingest    *telemetry.Ingestor
	Metrics   *observability.Metrics
	AI        *ai.Client
	Mechanism ai.MechanismAdapter

	// P2 adapters. Every one exposes Mode/Mock so responses can label a mock
	// integration instead of presenting it as a real system.
	SSO      integration.SSOProvider
	Platform integration.PlatformClient
	Model    integration.ModelClient

	modelMu    sync.Mutex
	modelState modelState
	streamN    atomic.Int64
	auditFails atomic.Int64
}

func New(st *store.Store, cfg *config.Config, am *auth.Manager, log *slog.Logger) *Service {
	ts := timeseries.NewSQLTimeSeriesStore(st.DB, cfg.TSRetentionDays, cfg.TSRollupDays)
	return &Service{
		Store: st, Cfg: cfg, Auth: am, Log: log, TS: ts,
		Ingest: telemetry.New(st.DB, ts, cfg, log),
		AI:     ai.NewClient(cfg.AIBaseURL, cfg.AIAPIToken, cfg.AITimeout),
		Mechanism: ai.MechanismAdapter{
			Mode: cfg.MechanismMode, RemoteURL: cfg.ModelServiceURL,
			Timeout: cfg.MechanismTimeout,
		},
		SSO:      integration.NewSSOProvider(cfg),
		Platform: integration.NewPlatformClient(cfg),
		Model:    integration.NewModelClient(cfg),
	}
}

func (s *Service) OfflineAfter() time.Duration {
	d := s.Cfg.OfflineSeconds
	if d <= 0 {
		d = 60
	}
	return time.Duration(d) * time.Second
}

func (s *Service) AlarmMinPoints() int {
	n := s.Cfg.AlarmMinPoints
	if n < 3 {
		n = 3
	}
	return n
}

func (s *Service) TelemetryRetentionDays() int {
	d := s.Cfg.TSRetentionDays
	if d <= 0 {
		d = 90
	}
	return d
}

// Meta carries request-scoped values needed by audit rows and logs.
type Meta struct {
	RequestID string
	IP        string
	UserAgent string
	Actor     *auth.Principal
}

type Scope struct {
	All    bool
	OrgIDs []model.ID
}

func (s Scope) Contains(id model.ID) bool {
	if s.All {
		return true
	}
	for _, x := range s.OrgIDs {
		if x == id {
			return true
		}
	}
	return false
}

func (s *Service) scopeFor(ctx context.Context, p *auth.Principal) (Scope, error) {
	if p == nil {
		return Scope{}, errors.New("missing principal")
	}
	if p.ScopeAll() {
		return Scope{All: true}, nil
	}
	if p.IsViewerOnly() {
		return Scope{OrgIDs: []model.ID{p.OrgID}}, nil
	}
	ids, err := s.Store.OrgDescendantIDs(ctx, p.OrgID)
	if err != nil {
		return Scope{}, err
	}
	return Scope{OrgIDs: ids}, nil
}

// auditOrgFor chooses the audit row's organization. Non-admin operations are
// always attributed to the operator's organization; an ADMIN batch spanning
// multiple organizations is global (NULL) and therefore ADMIN-only visible.
func auditOrgFor(p *auth.Principal, orgIDs []model.ID) *model.ID {
	if p == nil {
		return nil
	}
	if !p.IsAdmin() {
		id := p.OrgID
		return &id
	}
	var first model.ID
	seen := map[model.ID]bool{}
	for _, id := range orgIDs {
		seen[id] = true
		if first == 0 {
			first = id
		}
	}
	if len(seen) == 1 {
		return &first
	}
	return nil
}

func (s *Service) applyEquipmentScope(q *gorm.DB, sc Scope, column string) *gorm.DB {
	if sc.All {
		return q
	}
	if len(sc.OrgIDs) == 0 {
		return q.Where("1 = 0")
	}
	return q.Where(column+" IN ?", sc.OrgIDs)
}

func (s *Service) orgName(ctx context.Context, id model.ID) string {
	var n model.OrgNode
	if err := s.Store.DB.WithContext(ctx).Select("name").Where("id = ?", id).First(&n).Error; err != nil {
		return ""
	}
	return n.Name
}

func (s *Service) orgExists(ctx context.Context, id model.ID) bool {
	var count int64
	_ = s.Store.DB.WithContext(ctx).Model(&model.OrgNode{}).Where("id = ?", id).Count(&count).Error
	return count > 0
}

func (s *Service) resolveOrg(ctx context.Context, sc Scope, raw string) (model.ID, *model.AppError) {
	id, err := model.ParseID(raw)
	if err != nil {
		return 0, model.FieldError("orgId", "INVALID", "所属组织不合法")
	}
	if !s.orgExists(ctx, id) {
		return 0, model.FieldError("orgId", "NOT_FOUND", "所属组织不存在")
	}
	if !sc.Contains(id) {
		return 0, model.Forbidden("无权操作该组织的数据")
	}
	return id, nil
}

func writeAudit(tx *gorm.DB, m Meta, action, targetType, targetID string, orgID *model.ID, before, after any) error {
	if m.Actor == nil {
		return errors.New("audit requires actor")
	}
	beforeJSON, err := marshalNullable(before)
	if err != nil {
		return err
	}
	afterJSON, err := marshalNullable(after)
	if err != nil {
		return err
	}
	row := model.AuditLog{
		ActorID: m.Actor.UserID, ActorName: m.Actor.DisplayName,
		Action: action, TargetType: targetType, TargetID: targetID,
		BeforeJSON: beforeJSON, AfterJSON: afterJSON,
		IP: m.IP, RequestID: m.RequestID, UserAgent: m.UserAgent,
		OrgID: orgID, CreatedAt: time.Now().UTC(),
	}
	return tx.Create(&row).Error
}

func marshalNullable(v any) (string, error) {
	if v == nil {
		return "null", nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

var codePattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9-]{2,63}$`)
var paramCodePattern = regexp.MustCompile(`^[A-Za-z0-9_]{2,64}$`)
var pointCodePattern = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,64}$`)

func validateEquipmentInput(in *model.EquipmentCreate) *model.AppError {
	if in.HealthStatus.Present {
		return &model.AppError{Status: 400, Code: model.CodeReadOnlyField, Message: "healthStatus 为只读字段", Details: map[string]any{"field": "healthStatus"}}
	}
	if strings.TrimSpace(in.Code) == "" {
		return model.FieldError("code", "REQUIRED", "设备编号不能为空")
	}
	if !codePattern.MatchString(in.Code) {
		return model.FieldError("code", "PATTERN", "设备编号必须为 3-64 位大写字母、数字或短横线")
	}
	if strings.TrimSpace(in.Name) == "" {
		return model.FieldError("name", "REQUIRED", "设备名称不能为空")
	}
	if utf8.RuneCountInString(in.Name) > 128 {
		return model.FieldError("name", "MAX_LENGTH", "设备名称最多 128 字符")
	}
	if !validEnum(in.Type, []string{model.EquipmentTypePUMP, model.EquipmentTypeMOTOR, model.EquipmentTypeCOMPRESSOR, model.EquipmentTypeFAN, model.EquipmentTypeOTHER}) {
		return model.FieldError("type", "ENUM", "设备类型不合法")
	}
	if in.Status != "" && !validEnum(in.Status, []string{model.EquipmentStatusRunning, model.EquipmentStatusStopped, model.EquipmentStatusMaintenance, model.EquipmentStatusRetired}) {
		return model.FieldError("status", "ENUM", "设备状态不合法")
	}
	if strings.TrimSpace(in.OrgID) == "" {
		return model.FieldError("orgId", "REQUIRED", "所属组织不能为空")
	}
	if in.CommissionDate != nil && *in.CommissionDate != "" {
		if _, err := time.Parse("2006-01-02", *in.CommissionDate); err != nil {
			return model.FieldError("commissionDate", "DATE", "投运日期格式应为 YYYY-MM-DD")
		}
	}
	if len(in.Tags) > 20 {
		return model.FieldError("tags", "MAX_ITEMS", "标签最多 20 个")
	}
	for i, t := range in.Tags {
		if utf8.RuneCountInString(t) > 32 {
			return model.FieldError(fmt.Sprintf("tags[%d]", i), "MAX_LENGTH", "标签最多 32 字符")
		}
	}
	if in.RatedPowerKw != nil && *in.RatedPowerKw < 0 {
		return model.FieldError("ratedPowerKw", "MIN", "额定功率不能为负数")
	}
	if in.RatedSpeedRpm != nil && *in.RatedSpeedRpm < 0 {
		return model.FieldError("ratedSpeedRpm", "MIN", "额定转速不能为负数")
	}
	if in.RatedVoltageV != nil && *in.RatedVoltageV < 0 {
		return model.FieldError("ratedVoltageV", "MIN", "额定电压不能为负数")
	}
	if in.RatedCurrentA != nil && *in.RatedCurrentA < 0 {
		return model.FieldError("ratedCurrentA", "MIN", "额定电流不能为负数")
	}
	if utf8.RuneCountInString(in.Model) > 64 {
		return model.FieldError("model", "MAX_LENGTH", "型号最多 64 字符")
	}
	if utf8.RuneCountInString(in.Manufacturer) > 128 {
		return model.FieldError("manufacturer", "MAX_LENGTH", "制造商最多 128 字符")
	}
	if utf8.RuneCountInString(in.Location) > 255 {
		return model.FieldError("location", "MAX_LENGTH", "位置最多 255 字符")
	}
	if utf8.RuneCountInString(in.Line) > 128 {
		return model.FieldError("line", "MAX_LENGTH", "产线最多 128 字符")
	}
	if utf8.RuneCountInString(in.Remark) > 512 {
		return model.FieldError("remark", "MAX_LENGTH", "备注最多 512 字符")
	}
	return nil
}

func dateFromString(v *string) *model.Date {
	if v == nil || *v == "" {
		return nil
	}
	d := model.Date(*v)
	return &d
}

func equipmentFromCreate(in model.EquipmentCreate, orgID model.ID) model.Equipment {
	status := in.Status
	if status == "" {
		status = model.EquipmentStatusStopped
	}
	e := model.Equipment{
		OrgID: orgID, Code: in.Code, Name: in.Name, Type: in.Type,
		Model: in.Model, Manufacturer: in.Manufacturer, CommissionDate: dateFromString(in.CommissionDate),
		Location: in.Location, Line: in.Line,
		RatedPowerKw: in.RatedPowerKw, RatedSpeedRpm: in.RatedSpeedRpm,
		RatedVoltageV: in.RatedVoltageV, RatedCurrentA: in.RatedCurrentA,
		Status: status, HealthStatus: model.HealthHealthy,
		Tags: model.StringList(in.Tags), Remark: in.Remark, Version: 1,
		CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	if e.Tags == nil {
		e.Tags = model.StringList{}
	}
	return e
}

func validEnum(v string, allowed []string) bool {
	for _, a := range allowed {
		if v == a {
			return true
		}
	}
	return false
}

func isDuplicate(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate entry") || strings.Contains(msg, "unique constraint failed") || strings.Contains(msg, "duplicated key")
}

func pagination(page, size int) (int, int, *model.AppError) {
	if page == 0 {
		page = 1
	}
	if size == 0 {
		size = 20
	}
	if page < 1 {
		return 0, 0, model.FieldError("page", "MIN", "page 必须大于等于 1")
	}
	if size < 1 || size > 200 {
		return 0, 0, model.FieldError("size", "RANGE", "size 必须在 1-200 之间")
	}
	return page, size, nil
}

func queryInt(raw string, fallback int) (int, *model.AppError) {
	if raw == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, model.BadRequest("参数不合法", map[string]any{"value": raw})
	}
	return n, nil
}

func pathID(raw string) (model.ID, *model.AppError) {
	id, err := model.ParseID(raw)
	if err != nil {
		return 0, model.BadRequest("资源 ID 不合法", map[string]any{"field": "id"})
	}
	return id, nil
}

func currentVersion(tx *gorm.DB, entity any, id model.ID, deleted bool) (int, bool, error) {
	q := tx.Model(entity).Where("id = ?", id)
	if !deleted {
		q = q.Where("deleted_at IS NULL")
	}
	var rows []struct {
		Version int
	}
	if err := q.Select("version").Find(&rows).Error; err != nil {
		return 0, false, err
	}
	if len(rows) == 0 {
		return 0, false, nil
	}
	return rows[0].Version, true, nil
}
