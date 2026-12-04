package service

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
	"github.com/jiageli/pdm-platform/backend/internal/service/health"
)

type AlarmFilter struct {
	DeviceID string
	PointID  string
	Level    string
	Type     string
	Status   string
	From     string
	To       string
	Page     int
	Size     int
}

func (s *Service) ListAlarms(ctx context.Context, p *auth.Principal, f AlarmFilter) (model.Page[model.Alarm], *model.AppError) {
	page, size, aerr := pagination(f.Page, f.Size)
	if aerr != nil {
		return model.Page[model.Alarm]{}, aerr
	}
	if f.Level != "" && !validEnum(f.Level, []string{model.LevelWarning, model.LevelAlarm, model.LevelCritical, model.LevelStop}) {
		return model.Page[model.Alarm]{}, model.FieldError("level", "ENUM", "告警等级不合法")
	}
	if f.Type != "" && !validEnum(f.Type, []string{model.AlarmTypeThreshold, model.AlarmTypeOffline, model.AlarmTypeFlatValues}) {
		return model.Page[model.Alarm]{}, model.FieldError("type", "ENUM", "告警类型不合法")
	}
	if f.Status != "" && !validEnum(f.Status, []string{model.AlarmStatusOpen, model.AlarmStatusHandled}) {
		return model.Page[model.Alarm]{}, model.FieldError("status", "ENUM", "告警状态不合法")
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.Page[model.Alarm]{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	q := s.Store.DB.WithContext(ctx).Model(&model.Alarm{})
	if !sc.All {
		q = q.Where("equipment_id IN (SELECT id FROM equipments WHERE deleted_at IS NULL AND org_id IN ?)", sc.OrgIDs)
	}
	if f.DeviceID != "" {
		eq, aerr := s.loadEquipmentInScope(ctx, p, f.DeviceID)
		if aerr != nil {
			return model.Page[model.Alarm]{}, aerr
		}
		q = q.Where("equipment_id = ?", eq.ID)
	}
	if f.PointID != "" {
		pid, err := model.ParseID(f.PointID)
		if err != nil {
			return model.Page[model.Alarm]{}, model.FieldError("pointId", "INVALID", "pointId 不合法")
		}
		q = q.Where("point_id = ?", pid)
	}
	if f.Level != "" {
		q = q.Where("level = ?", f.Level)
	}
	if f.Type != "" {
		q = q.Where("alarm_type = ?", f.Type)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	from, aerr := parseOptionalTime(f.From, "from")
	if aerr != nil {
		return model.Page[model.Alarm]{}, aerr
	}
	to, aerr := parseOptionalTime(f.To, "to")
	if aerr != nil {
		return model.Page[model.Alarm]{}, aerr
	}
	if from != nil {
		q = q.Where("last_ts >= ?", *from)
	}
	if to != nil {
		q = q.Where("last_ts <= ?", *to)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return model.Page[model.Alarm]{}, model.NewError(500, model.CodeInternal, "查询告警失败")
	}
	var items []model.Alarm
	if err := q.Order("last_ts desc, id desc").Offset((page - 1) * size).Limit(size).Find(&items).Error; err != nil {
		return model.Page[model.Alarm]{}, model.NewError(500, model.CodeInternal, "查询告警失败")
	}
	if items == nil {
		items = []model.Alarm{}
	}
	return model.Page[model.Alarm]{Items: items, Total: total, Page: page, Size: size}, nil
}

func (s *Service) GetAlarm(ctx context.Context, p *auth.Principal, rawID string) (model.Alarm, *model.AppError) {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return model.Alarm{}, aerr
	}
	var a model.Alarm
	if err := s.Store.DB.WithContext(ctx).Where("id = ?", id).First(&a).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.Alarm{}, model.NotFound("告警不存在")
		}
		return model.Alarm{}, model.NewError(500, model.CodeInternal, "查询告警失败")
	}
	if _, aerr := s.loadEquipmentInScope(ctx, p, a.EquipmentID.String()); aerr != nil {
		return model.Alarm{}, aerr
	}
	return a, nil
}

func (s *Service) HandleAlarm(ctx context.Context, p *auth.Principal, rawID string, in model.AlarmHandleRequest, m Meta) (model.AlarmHandleResult, *model.AppError) {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return model.AlarmHandleResult{}, aerr
	}
	if in.Status != "" && in.Status != model.AlarmStatusHandled {
		return model.AlarmHandleResult{}, model.FieldError("status", "ENUM", "status 只能是 HANDLED")
	}
	note := strings.TrimSpace(in.Note)
	if note == "" || len([]rune(note)) > 512 {
		return model.AlarmHandleResult{}, model.FieldError("note", "LENGTH", "note 必须为 1-512 字符")
	}
	var alarmRow model.Alarm
	if err := s.Store.DB.WithContext(ctx).Where("id = ?", id).First(&alarmRow).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.AlarmHandleResult{}, model.NotFound("告警不存在")
		}
		return model.AlarmHandleResult{}, model.NewError(500, model.CodeInternal, "查询告警失败")
	}
	eq, aerr := s.loadEquipmentInScope(ctx, p, alarmRow.EquipmentID.String())
	if aerr != nil {
		return model.AlarmHandleResult{}, aerr
	}
	m.Actor = p
	out := model.AlarmHandleResult{ID: id.String(), Status: model.AlarmStatusHandled}
	err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		var cur model.Alarm
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&cur).Error; err != nil {
			return err
		}
		var hs model.HealthScore
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("equipment_id = ?", cur.EquipmentID).First(&hs).Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if cur.Status == model.AlarmStatusHandled {
			out.Idempotent = true
			out.ScoreRestored = 0
			out.HealthScore = effectiveScore(hs)
			out.HandledAt = formatTimePtr(cur.HandledAt)
			return nil
		}
		now := time.Now().UTC()
		before := map[string]any{"status": cur.Status, "healthScore": effectiveScore(hs), "restored": cur.Restored}
		if err := tx.Model(&model.Alarm{}).Where("id = ?", cur.ID).Updates(map[string]any{
			"status": model.AlarmStatusHandled, "handled_by": p.UserID, "handled_at": now,
			"handle_note": note, "restored": true, "version": gorm.Expr("version + 1"), "updated_at": now,
		}).Error; err != nil {
			return err
		}
		var deductions []model.HealthDeduction
		if err := tx.Where("alarm_id = ? AND restored = ?", cur.ID, false).Find(&deductions).Error; err != nil {
			return err
		}
		restored := 0
		for _, d := range deductions {
			restored += -d.Delta
			if err := tx.Model(&model.HealthDeduction{}).Where("id = ?", d.ID).Update("restored", true).Error; err != nil {
				return err
			}
		}
		if restored > 0 {
			exists := hs.EquipmentID != 0
			if !exists {
				hs = model.HealthScore{EquipmentID: cur.EquipmentID, Score: health.ScoreInitial, Level: health.LevelForScore(health.ScoreInitial), Version: 1}
			}
			hs.Score = health.Apply(hs.Score, restored)
			hs.Level = health.LevelForScore(hs.Score)
			hs.UpdatedAt = now
			hs.Version++
			if !exists {
				if err := tx.Create(&hs).Error; err != nil {
					return err
				}
			} else if err := tx.Save(&hs).Error; err != nil {
				return err
			}
		}
		if err := tx.Create(&model.AlarmChange{AlarmID: cur.ID, ChangeType: model.ChangeHandled, CreatedAt: now}).Error; err != nil {
			return err
		}
		after := map[string]any{"status": model.AlarmStatusHandled, "healthScore": hs.Score, "restored": true, "scoreRestored": restored, "alarmId": cur.ID.String()}
		if err := writeAudit(tx, m, "ALARM_HANDLE", "alarm", cur.ID.String(), &eq.OrgID, before, after); err != nil {
			return err
		}
		out.Idempotent = false
		out.ScoreRestored = restored
		out.HealthScore = effectiveScore(hs)
		out.HandledAt = now.Format(time.RFC3339Nano)
		return nil
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.AlarmHandleResult{}, model.NotFound("告警不存在")
		}
		var ae *model.AppError
		if errors.As(err, &ae) {
			return model.AlarmHandleResult{}, ae
		}
		return model.AlarmHandleResult{}, model.NewError(500, model.CodeInternal, "处理告警失败")
	}
	return out, nil
}

func effectiveScore(hs model.HealthScore) int {
	if hs.EquipmentID == 0 {
		return health.ScoreInitial
	}
	score, _ := health.Normalize(hs.Score, hs.Level)
	return score
}

func formatTimePtr(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.UTC().Format(time.RFC3339Nano)
}

type AlarmChangeEvent struct {
	Seq   uint64
	Alarm model.Alarm
}

// AlarmChangeEvents is the shared cursor implementation behind both
// GET /alarms/changes and the SSE stream (same seq/dedupKey semantics).
func (s *Service) AlarmChangeEvents(ctx context.Context, p *auth.Principal, sinceRaw string, limit int) ([]AlarmChangeEvent, string, bool, *model.AppError) {
	since := uint64(0)
	if strings.TrimSpace(sinceRaw) != "" {
		v, err := strconv.ParseUint(sinceRaw, 10, 64)
		if err != nil {
			return nil, "", false, model.FieldError("since", "INVALID", "since 必须为非负整数")
		}
		since = v
	}
	if limit == 0 {
		limit = 200
	}
	if limit < 1 || limit > 500 {
		return nil, "", false, model.FieldError("limit", "RANGE", "limit 必须在 1-500 之间")
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return nil, "", false, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	// P1-3: push the organization scope down to SQL and fetch alarms in one
	// batch instead of N+1 per change.
	q := s.Store.DB.WithContext(ctx).Model(&model.AlarmChange{}).
		Select("alarm_changes.*").
		Joins("JOIN alarms a ON a.id = alarm_changes.alarm_id").
		Joins("JOIN equipments e ON e.id = a.equipment_id AND e.deleted_at IS NULL").
		Where("alarm_changes.seq > ?", since)
	if !sc.All {
		q = q.Where("e.org_id IN ?", sc.OrgIDs)
	}
	var changes []model.AlarmChange
	if err := q.Order("alarm_changes.seq asc").Limit(limit + 1).Find(&changes).Error; err != nil {
		return nil, "", false, model.NewError(500, model.CodeInternal, "查询告警变更失败")
	}
	hasMore := len(changes) > limit
	if hasMore {
		changes = changes[:limit]
	}
	next := strconv.FormatUint(since, 10)
	if len(changes) == 0 {
		return []AlarmChangeEvent{}, next, hasMore, nil
	}
	ids := make([]model.ID, 0, len(changes))
	for _, ch := range changes {
		ids = append(ids, ch.AlarmID)
	}
	var alarms []model.Alarm
	if err := s.Store.DB.WithContext(ctx).Where("id IN ?", ids).Find(&alarms).Error; err != nil {
		return nil, "", false, model.NewError(500, model.CodeInternal, "查询告警失败")
	}
	byID := make(map[model.ID]model.Alarm, len(alarms))
	for _, a := range alarms {
		byID[a.ID] = a
	}
	events := make([]AlarmChangeEvent, 0, len(changes))
	for _, ch := range changes {
		next = strconv.FormatUint(ch.Seq, 10)
		a, ok := byID[ch.AlarmID]
		if !ok {
			continue
		}
		events = append(events, AlarmChangeEvent{Seq: ch.Seq, Alarm: a})
	}
	return events, next, hasMore, nil
}

func (s *Service) AlarmChanges(ctx context.Context, p *auth.Principal, sinceRaw string, limit int) (model.AlarmChangePage, *model.AppError) {
	events, next, hasMore, aerr := s.AlarmChangeEvents(ctx, p, sinceRaw, limit)
	if aerr != nil {
		return model.AlarmChangePage{}, aerr
	}
	out := model.AlarmChangePage{Items: make([]model.Alarm, 0, len(events)), NextCursor: next, ServerTime: time.Now().UTC().Format(time.RFC3339Nano), HasMore: hasMore}
	for _, e := range events {
		out.Items = append(out.Items, e.Alarm)
	}
	return out, nil
}
