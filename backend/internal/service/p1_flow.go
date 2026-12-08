package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

type FaultFilter struct {
	EquipmentID     string
	Status          string
	Source          string
	ConfidenceLabel string
	From            string
	To              string
	Page            int
	Size            int
}

func (s *Service) ListFaults(ctx context.Context, p *auth.Principal, f FaultFilter) (model.Page[model.FaultEvent], *model.AppError) {
	page, size, aerr := pagination(f.Page, f.Size)
	if aerr != nil {
		return model.Page[model.FaultEvent]{}, aerr
	}
	if f.Status != "" && !validEnum(f.Status, []string{model.FaultStatusRecorded, model.FaultStatusObserving, model.FaultStatusConfirmed, model.FaultStatusHandling, model.FaultStatusClosed, model.FaultStatusIgnored}) {
		return model.Page[model.FaultEvent]{}, model.FieldError("status", "ENUM", "故障状态不合法")
	}
	if f.Source != "" && !validEnum(f.Source, []string{model.FaultSourceAlarm, model.FaultSourceMechanism, model.FaultSourceManual}) {
		return model.Page[model.FaultEvent]{}, model.FieldError("source", "ENUM", "故障来源不合法")
	}
	if f.ConfidenceLabel != "" && !validEnum(f.ConfidenceLabel, []string{model.ConfidenceConfirmed, model.ConfidenceSuspected, model.ConfidenceRecorded}) {
		return model.Page[model.FaultEvent]{}, model.FieldError("confidenceLabel", "ENUM", "置信度标签不合法")
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.Page[model.FaultEvent]{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	q := s.Store.DB.WithContext(ctx).Model(&model.FaultEvent{})
	q = s.applyEquipmentScope(q, sc, "org_id")
	if f.EquipmentID != "" {
		eq, aerr := s.loadEquipmentInScope(ctx, p, f.EquipmentID)
		if aerr != nil {
			return model.Page[model.FaultEvent]{}, aerr
		}
		q = q.Where("equipment_id = ?", eq.ID)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.Source != "" {
		q = q.Where("source = ?", f.Source)
	}
	if f.ConfidenceLabel != "" {
		q = q.Where("confidence_label = ?", f.ConfidenceLabel)
	}
	from, aerr := parseOptionalTime(f.From, "from")
	if aerr != nil {
		return model.Page[model.FaultEvent]{}, aerr
	}
	to, aerr := parseOptionalTime(f.To, "to")
	if aerr != nil {
		return model.Page[model.FaultEvent]{}, aerr
	}
	if from != nil {
		q = q.Where("occurred_at >= ?", *from)
	}
	if to != nil {
		q = q.Where("occurred_at <= ?", *to)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return model.Page[model.FaultEvent]{}, model.NewError(500, model.CodeInternal, "查询故障失败")
	}
	var items []model.FaultEvent
	if err := q.Order("occurred_at desc, id desc").Offset((page - 1) * size).Limit(size).Find(&items).Error; err != nil {
		return model.Page[model.FaultEvent]{}, model.NewError(500, model.CodeInternal, "查询故障失败")
	}
	if items == nil {
		items = []model.FaultEvent{}
	}
	s.fillFaultEquipmentCode(ctx, items)
	return model.Page[model.FaultEvent]{Items: items, Total: total, Page: page, Size: size}, nil
}

func (s *Service) fillFaultEquipmentCode(ctx context.Context, items []model.FaultEvent) {
	if len(items) == 0 {
		return
	}
	ids := make([]model.ID, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.EquipmentID)
	}
	var eqs []model.Equipment
	if err := s.Store.DB.WithContext(ctx).Select("id, code").Where("id IN ?", ids).Find(&eqs).Error; err != nil {
		return
	}
	byID := make(map[model.ID]string, len(eqs))
	for _, e := range eqs {
		byID[e.ID] = e.Code
	}
	for i := range items {
		items[i].EquipmentCode = byID[items[i].EquipmentID]
	}
}

func (s *Service) GetFault(ctx context.Context, p *auth.Principal, rawID string) (model.FaultEvent, *model.AppError) {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return model.FaultEvent{}, aerr
	}
	var row model.FaultEvent
	if err := s.Store.DB.WithContext(ctx).Where("id = ?", id).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.FaultEvent{}, model.NotFound("故障不存在")
		}
		return model.FaultEvent{}, model.NewError(500, model.CodeInternal, "查询故障失败")
	}
	if _, aerr := s.loadEquipmentInScope(ctx, p, row.EquipmentID.String()); aerr != nil {
		return model.FaultEvent{}, aerr
	}
	items := []model.FaultEvent{row}
	s.fillFaultEquipmentCode(ctx, items)
	return items[0], nil
}

func (s *Service) CreateFault(ctx context.Context, p *auth.Principal, in model.FaultCreateRequest, m Meta) (model.FaultEvent, *model.AppError) {
	if strings.TrimSpace(in.EquipmentID) == "" {
		return model.FaultEvent{}, model.FieldError("equipmentId", "REQUIRED", "equipmentId 不能为空")
	}
	eq, aerr := s.loadEquipmentInScope(ctx, p, in.EquipmentID)
	if aerr != nil {
		return model.FaultEvent{}, aerr
	}
	if strings.TrimSpace(in.FaultCode) == "" {
		return model.FaultEvent{}, model.FieldError("faultCode", "REQUIRED", "faultCode 不能为空")
	}
	if !severityValid(in.Severity) && in.Severity != "" {
		return model.FaultEvent{}, model.FieldError("severity", "ENUM", "severity 不合法")
	}
	if len([]rune(in.Description)) > 1024 {
		return model.FaultEvent{}, model.FieldError("description", "MAX_LENGTH", "description 最多 1024 字符")
	}
	sev := in.Severity
	if sev == "" {
		sev = model.SeverityMedium
	}
	names := in.FaultName
	if strings.TrimSpace(names) == "" {
		names = in.FaultCode
	}
	sourceID := strings.TrimSpace(in.ClientRequestID)
	if sourceID == "" {
		sourceID = nextBusinessNo("REQ")
	} else if _, aerr := s.findFaultBySource(ctx, p, model.FaultSourceManual, sourceID); aerr != nil {
		return model.FaultEvent{}, aerr
	}
	now := time.Now().UTC()
	out := model.FaultEvent{
		FaultNo: nextBusinessNo("F"), OrgID: eq.OrgID, EquipmentID: eq.ID,
		Source: model.FaultSourceManual, SourceID: sourceID, FaultCode: in.FaultCode,
		FaultName: names, Confidence: 0, ConfidenceLabel: model.ConfidenceRecorded,
		Severity: sev, Status: model.FaultStatusRecorded, Description: in.Description,
		Evidence: model.StringList(in.Evidence), MechanismMode: model.MechanismModeManual,
		ModelVersion: "manual-v1", OccurredAt: now, Version: 1, CreatedBy: p.UserID, CreatedAt: now, UpdatedAt: now,
	}
	m.Actor = p
	err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		if in.ClientRequestID != "" {
			var existing model.FaultEvent
			if err := tx.Where("source = ? AND source_id = ? AND org_id = ?", model.FaultSourceManual, sourceID, eq.OrgID).First(&existing).Error; err == nil {
				out = existing
				return nil
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
		}
		if err := tx.Create(&out).Error; err != nil {
			if isDuplicate(err) && in.ClientRequestID != "" {
				// Never return a row from another organization: the idempotency
				// lookup is scoped by org_id. A global source-id collision is a
				// 409 rather than a cross-org data disclosure.
				var existing model.FaultEvent
				if err := tx.Where("source = ? AND source_id = ? AND org_id = ?", model.FaultSourceManual, sourceID, eq.OrgID).First(&existing).Error; err == nil {
					out = existing
					return nil
				}
				return model.Duplicated("clientRequestId", "幂等键已被其他组织占用")
			}
			return err
		}
		if _, err := s.applyHealthChainDelta(tx, eq, -30, "FAULT", out.ID.String(), "FAULT", out.FaultCode, "故障扣分", now); err != nil {
			return err
		}
		if err := s.writeEquipmentEvent(tx, eq, model.ArchiveFault, "FAULT", out.ID.String(), "故障上报："+out.FaultName, out.Description, now); err != nil {
			return err
		}
		return writeAudit(tx, m, "FAULT_CREATE", "fault", out.ID.String(), &eq.OrgID,
			nil, map[string]any{"faultNo": out.FaultNo, "status": out.Status, "source": out.Source, "confidenceLabel": out.ConfidenceLabel, "severity": out.Severity})
	})
	if err != nil {
		var ae *model.AppError
		if errors.As(err, &ae) {
			return model.FaultEvent{}, ae
		}
		return model.FaultEvent{}, model.NewError(500, model.CodeInternal, "创建故障失败")
	}
	return out, nil
}

func (s *Service) findFaultBySource(ctx context.Context, p *auth.Principal, source, sourceID string) (*model.FaultEvent, *model.AppError) {
	var row model.FaultEvent
	err := s.Store.DB.WithContext(ctx).Where("source = ? AND source_id = ?", source, sourceID).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, model.NewError(500, model.CodeInternal, "查询故障幂等键失败")
	}
	if _, aerr := s.loadEquipmentInScope(ctx, p, row.EquipmentID.String()); aerr != nil {
		return nil, aerr
	}
	return &row, nil
}

func (s *Service) UpdateFault(ctx context.Context, p *auth.Principal, rawID string, in model.FaultUpdateRequest, m Meta) (model.FaultEvent, *model.AppError) {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return model.FaultEvent{}, aerr
	}
	if in.Version < 1 {
		return model.FaultEvent{}, model.FieldError("version", "REQUIRED", "version 必须提供")
	}
	if in.Status != "" && !validEnum(in.Status, []string{model.FaultStatusConfirmed, model.FaultStatusHandling, model.FaultStatusIgnored}) {
		return model.FaultEvent{}, model.FieldError("status", "ENUM", "状态仅支持「已确认」「处理中」「已忽略」")
	}
	if in.Severity != "" && !severityValid(in.Severity) {
		return model.FaultEvent{}, model.FieldError("severity", "ENUM", "severity 不合法")
	}
	if in.Description != nil && len([]rune(*in.Description)) > 1024 {
		return model.FaultEvent{}, model.FieldError("description", "MAX_LENGTH", "description 最多 1024 字符")
	}
	sc, serr := s.scopeFor(ctx, p)
	if serr != nil {
		return model.FaultEvent{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	var out model.FaultEvent
	m.Actor = p
	err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		var cur model.FaultEvent
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&cur).Error; err != nil {
			return err
		}
		// Data-scope check happens under the row lock and before any write.
		if !sc.Contains(cur.OrgID) {
			return model.Forbidden("无权访问该组织的数据")
		}
		if cur.Version != in.Version {
			return model.VersionConflict(cur.Version, in.Version)
		}
		next := cur
		if in.Status != "" && in.Status != cur.Status {
			if !validFaultTransition(cur.Status, in.Status) {
				return model.InvalidTransition(fmt.Sprintf("故障状态不能从「%s」迁移到「%s」", statusLabel(cur.Status), statusLabel(in.Status)))
			}
			next.Status = in.Status
		}
		if in.Severity != "" {
			next.Severity = in.Severity
		}
		if in.Description != nil {
			next.Description = *in.Description
		}
		next.Version = cur.Version + 1
		next.UpdatedAt = time.Now().UTC()
		if err := tx.Save(&next).Error; err != nil {
			return err
		}
		if err := writeAudit(tx, m, "FAULT_UPDATE", "fault", cur.ID.String(), &cur.OrgID,
			map[string]any{"status": cur.Status, "severity": cur.Severity, "version": cur.Version},
			map[string]any{"status": next.Status, "severity": next.Severity, "version": next.Version}); err != nil {
			return err
		}
		out = next
		return nil
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.FaultEvent{}, model.NotFound("故障不存在")
		}
		var ae *model.AppError
		if errors.As(err, &ae) {
			return model.FaultEvent{}, ae
		}
		return model.FaultEvent{}, model.NewError(500, model.CodeInternal, "更新故障失败")
	}
	return out, nil
}

func validFaultTransition(from, to string) bool {
	if from == model.FaultStatusClosed {
		return false
	}
	switch to {
	case model.FaultStatusConfirmed:
		return from == model.FaultStatusRecorded || from == model.FaultStatusObserving
	case model.FaultStatusHandling:
		return from == model.FaultStatusConfirmed
	case model.FaultStatusIgnored:
		return from != model.FaultStatusClosed
	default:
		return false
	}
}

func (s *Service) CloseFault(ctx context.Context, p *auth.Principal, rawID string, in model.FaultCloseRequest, m Meta) (model.FaultEvent, *model.AppError) {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return model.FaultEvent{}, aerr
	}
	if in.Version < 1 {
		return model.FaultEvent{}, model.FieldError("version", "REQUIRED", "version 必须提供")
	}
	if len([]rune(in.CloseNote)) > 512 {
		return model.FaultEvent{}, model.FieldError("closeNote", "MAX_LENGTH", "closeNote 最多 512 字符")
	}
	sc, serr := s.scopeFor(ctx, p)
	if serr != nil {
		return model.FaultEvent{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	var out model.FaultEvent
	m.Actor = p
	err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		var cur model.FaultEvent
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&cur).Error; err != nil {
			return err
		}
		// Validate scope under the lock before the idempotent early return or
		// any mutation of fault/health/archive/audit rows.
		if !sc.Contains(cur.OrgID) {
			return model.Forbidden("无权访问该组织的数据")
		}
		var eq model.Equipment
		if err := tx.Where("id = ? AND deleted_at IS NULL", cur.EquipmentID).First(&eq).Error; err != nil {
			return err
		}
		if !sc.Contains(eq.OrgID) {
			return model.Forbidden("无权访问该组织的数据")
		}
		if cur.Status == model.FaultStatusClosed {
			out = cur
			return nil
		}
		if cur.Status != model.FaultStatusHandling {
			return model.InvalidTransition(fmt.Sprintf("故障状态「%s」不能直接关闭，必须先进入「处理中」", statusLabel(cur.Status)))
		}
		if cur.Version != in.Version {
			return model.VersionConflict(cur.Version, in.Version)
		}
		now := time.Now().UTC()
		auditBeforeStatus := cur.Status
		cur.Status = model.FaultStatusClosed
		cur.ClosedAt = &now
		cur.Version++
		cur.UpdatedAt = now
		if err := tx.Save(&cur).Error; err != nil {
			return err
		}
		if _, err := s.restoreHealthChainDelta(tx, eq, 30, "FAULT_RESTORE", cur.ID.String(), "FAULT", s.faultChainParam(tx, cur), "故障关闭回补", cur.CreatedAt, now); err != nil {
			return err
		}
		if err := s.writeEquipmentEvent(tx, eq, model.ArchiveFault, "FAULT", cur.ID.String()+":CLOSE", "故障关闭："+cur.FaultName, in.CloseNote, now); err != nil {
			return err
		}
		if err := writeAudit(tx, m, "FAULT_CLOSE", "fault", cur.ID.String(), &cur.OrgID,
			map[string]any{"status": auditBeforeStatus, "version": in.Version},
			map[string]any{"status": model.FaultStatusClosed, "closeNoteLength": len([]rune(in.CloseNote))}); err != nil {
			return err
		}
		out = cur
		return nil
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.FaultEvent{}, model.NotFound("故障不存在")
		}
		var ae *model.AppError
		if errors.As(err, &ae) {
			return model.FaultEvent{}, ae
		}
		return model.FaultEvent{}, model.NewError(500, model.CodeInternal, "关闭故障失败")
	}
	return out, nil
}

func (s *Service) CreateFaultFromAlarm(ctx context.Context, p *auth.Principal, rawAlarmID string, in model.AlarmToFaultRequest, m Meta) (model.FaultEvent, *model.AppError) {
	alarmID, aerr := pathID(rawAlarmID)
	if aerr != nil {
		return model.FaultEvent{}, aerr
	}
	var alarm model.Alarm
	if err := s.Store.DB.WithContext(ctx).Where("id = ?", alarmID).First(&alarm).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.FaultEvent{}, model.NotFound("告警不存在")
		}
		return model.FaultEvent{}, model.NewError(500, model.CodeInternal, "查询告警失败")
	}
	eq, aerr := s.loadEquipmentInScope(ctx, p, alarm.EquipmentID.String())
	if aerr != nil {
		return model.FaultEvent{}, aerr
	}
	if alarm.Status != model.AlarmStatusOpen {
		return model.FaultEvent{}, model.InvalidTransition("只有「待处理」告警可以转故障")
	}
	if in.Severity != "" && !severityValid(in.Severity) {
		return model.FaultEvent{}, model.FieldError("severity", "ENUM", "severity 不合法")
	}
	sev := in.Severity
	if sev == "" {
		sev = model.SeverityForAlarm(alarm.Level)
	}
	code := strings.TrimSpace(in.FaultCode)
	if code == "" {
		code = "ALARM_" + alarm.AlarmType
	}
	name := strings.TrimSpace(in.FaultName)
	if name == "" {
		name = fmt.Sprintf("%s告警（%s）", levelLabel(alarm.Level), alarm.ParamCode)
	}
	now := time.Now().UTC()
	out := model.FaultEvent{
		FaultNo: nextBusinessNo("F"), OrgID: eq.OrgID, EquipmentID: eq.ID,
		Source: model.FaultSourceAlarm, SourceID: alarm.ID.String(), AlarmID: &alarm.ID,
		FaultCode: code, FaultName: name, Confidence: 1, ConfidenceLabel: model.ConfidenceConfirmed,
		Severity: sev, Status: model.FaultStatusConfirmed, Description: in.Description,
		Evidence:      model.StringList{fmt.Sprintf("告警 #%s %s %s", alarm.ID.String(), levelLabel(alarm.Level), alarm.ParamCode)},
		MechanismMode: model.MechanismModeModel, ModelVersion: "alarm-rule-v1",
		OccurredAt: alarm.FirstTS, Version: 1, CreatedBy: p.UserID, CreatedAt: now, UpdatedAt: now,
	}
	m.Actor = p
	err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		var existing model.FaultEvent
		if err := tx.Where("alarm_id = ? AND source = ?", alarm.ID, model.FaultSourceAlarm).First(&existing).Error; err == nil {
			out = existing
			return nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := tx.Create(&out).Error; err != nil {
			if isDuplicate(err) {
				return tx.Where("alarm_id = ? AND source = ?", alarm.ID, model.FaultSourceAlarm).First(&out).Error
			}
			return err
		}
		if _, err := s.applyHealthChainDelta(tx, eq, -30, "FAULT", out.ID.String(), "FAULT", s.faultChainParam(tx, out), "故障扣分", now); err != nil {
			return err
		}
		if err := s.writeEquipmentEvent(tx, eq, model.ArchiveFault, "FAULT", out.ID.String(), "告警转故障："+out.FaultName, out.Description, now); err != nil {
			return err
		}
		if alarm.Level == model.LevelCritical || alarm.Level == model.LevelStop {
			task := model.AIAdviceTask{AlarmID: alarm.ID, EquipmentID: alarm.EquipmentID, Status: model.AdviceTaskPending, NextRunAt: now}
			if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&task).Error; err != nil {
				return err
			}
		}
		return writeAudit(tx, m, "ALARM_TO_FAULT", "fault", out.ID.String(), &eq.OrgID,
			map[string]any{"alarmId": alarm.ID.String()},
			map[string]any{"faultNo": out.FaultNo, "status": out.Status, "severity": out.Severity})
	})
	if err != nil {
		return model.FaultEvent{}, model.NewError(500, model.CodeInternal, "告警转故障失败")
	}
	return out, nil
}
