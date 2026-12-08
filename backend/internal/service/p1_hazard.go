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

type HazardFilter struct {
	EquipmentID string
	Status      string
	From        string
	To          string
	Page        int
	Size        int
}

func (s *Service) ListHazards(ctx context.Context, p *auth.Principal, f HazardFilter) (model.Page[model.Hazard], *model.AppError) {
	page, size, aerr := pagination(f.Page, f.Size)
	if aerr != nil {
		return model.Page[model.Hazard]{}, aerr
	}
	if f.Status != "" && !validEnum(f.Status, []string{model.HazardStatusOpen, model.HazardStatusHandling, model.HazardStatusClosed, model.HazardStatusIgnored}) {
		return model.Page[model.Hazard]{}, model.FieldError("status", "ENUM", "隐患状态不合法")
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.Page[model.Hazard]{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	q := s.applyEquipmentScope(s.Store.DB.WithContext(ctx).Model(&model.Hazard{}), sc, "org_id")
	if f.EquipmentID != "" {
		eq, aerr := s.loadEquipmentInScope(ctx, p, f.EquipmentID)
		if aerr != nil {
			return model.Page[model.Hazard]{}, aerr
		}
		q = q.Where("equipment_id = ?", eq.ID)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	from, aerr := parseOptionalTime(f.From, "from")
	if aerr != nil {
		return model.Page[model.Hazard]{}, aerr
	}
	to, aerr := parseOptionalTime(f.To, "to")
	if aerr != nil {
		return model.Page[model.Hazard]{}, aerr
	}
	if from != nil {
		q = q.Where("discovered_at >= ?", *from)
	}
	if to != nil {
		q = q.Where("discovered_at <= ?", *to)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return model.Page[model.Hazard]{}, model.NewError(500, model.CodeInternal, "查询隐患失败")
	}
	var items []model.Hazard
	if err := q.Order("discovered_at desc, id desc").Offset((page - 1) * size).Limit(size).Find(&items).Error; err != nil {
		return model.Page[model.Hazard]{}, model.NewError(500, model.CodeInternal, "查询隐患失败")
	}
	if items == nil {
		items = []model.Hazard{}
	}
	return model.Page[model.Hazard]{Items: items, Total: total, Page: page, Size: size}, nil
}

func (s *Service) GetHazard(ctx context.Context, p *auth.Principal, rawID string) (model.Hazard, *model.AppError) {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return model.Hazard{}, aerr
	}
	var row model.Hazard
	if err := s.Store.DB.WithContext(ctx).Where("id = ?", id).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.Hazard{}, model.NotFound("隐患不存在")
		}
		return model.Hazard{}, model.NewError(500, model.CodeInternal, "查询隐患失败")
	}
	if _, aerr := s.loadEquipmentInScope(ctx, p, row.EquipmentID.String()); aerr != nil {
		return model.Hazard{}, aerr
	}
	return row, nil
}

func (s *Service) CreateHazard(ctx context.Context, p *auth.Principal, in model.HazardCreateRequest, m Meta) (model.Hazard, *model.AppError) {
	if strings.TrimSpace(in.EquipmentID) == "" {
		return model.Hazard{}, model.FieldError("equipmentId", "REQUIRED", "equipmentId 不能为空")
	}
	eq, aerr := s.loadEquipmentInScope(ctx, p, in.EquipmentID)
	if aerr != nil {
		return model.Hazard{}, aerr
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return model.Hazard{}, model.FieldError("title", "REQUIRED", "title 不能为空")
	}
	if len([]rune(title)) > 128 {
		return model.Hazard{}, model.FieldError("title", "MAX_LENGTH", "title 最多 128 字符")
	}
	if len([]rune(in.Description)) > 1024 {
		return model.Hazard{}, model.FieldError("description", "MAX_LENGTH", "description 最多 1024 字符")
	}
	if in.Severity != "" && !severityValid(in.Severity) {
		return model.Hazard{}, model.FieldError("severity", "ENUM", "severity 不合法")
	}
	sourceType := in.SourceType
	if sourceType == "" {
		sourceType = model.HazardSourceManual
	}
	if !validEnum(sourceType, []string{model.HazardSourceFault, model.HazardSourceInspection, model.HazardSourceManual}) {
		return model.Hazard{}, model.FieldError("sourceType", "ENUM", "sourceType 不合法")
	}
	sourceID := strings.TrimSpace(in.SourceID)
	if sourceID == "" {
		sourceID = strings.TrimSpace(in.ClientRequestID)
	}
	if sourceID == "" {
		sourceID = nextBusinessNo("REQ")
	}
	due, aerr := parseOptionalTime(in.DueAt, "dueAt")
	if aerr != nil {
		return model.Hazard{}, aerr
	}
	sev := in.Severity
	if sev == "" {
		sev = model.SeverityMedium
	}
	now := time.Now().UTC()
	out := model.Hazard{
		HazardNo: nextBusinessNo("H"), OrgID: eq.OrgID, EquipmentID: eq.ID,
		SourceType: sourceType, SourceID: sourceID, Title: title, Description: in.Description,
		Severity: sev, Status: model.HazardStatusOpen, DiscoveredAt: now, DueAt: due,
		Version: 1, CreatedBy: p.UserID, CreatedAt: now, UpdatedAt: now,
	}
	m.Actor = p
	err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		// Idempotency is scoped to the operator's target organization so a
		// guessed sourceId can never return another organization's hazard.
		var existing model.Hazard
		if err := tx.Where("source_type = ? AND source_id = ? AND org_id = ?", sourceType, sourceID, eq.OrgID).First(&existing).Error; err == nil {
			out = existing
			return nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := tx.Create(&out).Error; err != nil {
			if isDuplicate(err) {
				var own model.Hazard
				if err := tx.Where("source_type = ? AND source_id = ? AND org_id = ?", sourceType, sourceID, eq.OrgID).First(&own).Error; err == nil {
					out = own
					return nil
				}
				return model.Duplicated("sourceId", "幂等键已被其他组织占用")
			}
			return err
		}
		if _, err := s.applyHealthDelta(tx, eq, -15, "HIDDEN", out.ID.String(), "HAZARD:"+out.ID.String()+":DEDUCT", "隐患扣分", now); err != nil {
			return err
		}
		if err := s.writeEquipmentEvent(tx, eq, model.ArchiveHazard, "HAZARD", out.ID.String(), "隐患上报："+out.Title, out.Description, now); err != nil {
			return err
		}
		return writeAudit(tx, m, "HAZARD_CREATE", "hazard", out.ID.String(), &eq.OrgID,
			nil, map[string]any{"hazardNo": out.HazardNo, "status": out.Status, "severity": out.Severity, "sourceType": out.SourceType})
	})
	if err != nil {
		var ae *model.AppError
		if errors.As(err, &ae) {
			return model.Hazard{}, ae
		}
		return model.Hazard{}, model.NewError(500, model.CodeInternal, "创建隐患失败")
	}
	return out, nil
}

func (s *Service) UpdateHazard(ctx context.Context, p *auth.Principal, rawID string, in model.HazardUpdateRequest, m Meta) (model.Hazard, *model.AppError) {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return model.Hazard{}, aerr
	}
	if in.Version < 1 {
		return model.Hazard{}, model.FieldError("version", "REQUIRED", "version 必须提供")
	}
	if in.Status != "" && !validEnum(in.Status, []string{model.HazardStatusHandling, model.HazardStatusIgnored}) {
		return model.Hazard{}, model.FieldError("status", "ENUM", "状态仅支持「处理中」「已忽略」")
	}
	if in.Severity != nil && !severityValid(*in.Severity) {
		return model.Hazard{}, model.FieldError("severity", "ENUM", "severity 不合法")
	}
	due, aerr := parseOptionalTime(derefString(in.DueAt), "dueAt")
	if aerr != nil {
		return model.Hazard{}, aerr
	}
	sc, serr := s.scopeFor(ctx, p)
	if serr != nil {
		return model.Hazard{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	var out model.Hazard
	m.Actor = p
	err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		var cur model.Hazard
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&cur).Error; err != nil {
			return err
		}
		// The org scope is checked under the lock and before tx.Save/audit.
		if !sc.Contains(cur.OrgID) {
			return model.Forbidden("无权访问该组织的数据")
		}
		if cur.Version != in.Version {
			return model.VersionConflict(cur.Version, in.Version)
		}
		next := cur
		if in.Status != "" && in.Status != cur.Status {
			if cur.Status == model.HazardStatusClosed || cur.Status == model.HazardStatusIgnored {
				return model.InvalidTransition(fmt.Sprintf("隐患状态不能从「%s」迁移到「%s」", statusLabel(cur.Status), statusLabel(in.Status)))
			}
			if in.Status == model.HazardStatusHandling && cur.Status != model.HazardStatusOpen {
				return model.InvalidTransition("只有「待处理」隐患可以进入处理中")
			}
			next.Status = in.Status
		}
		if in.Title != nil {
			if strings.TrimSpace(*in.Title) == "" || len([]rune(*in.Title)) > 128 {
				return model.FieldError("title", "LENGTH", "title 必须为 1-128 字符")
			}
			next.Title = *in.Title
		}
		if in.Description != nil {
			next.Description = *in.Description
		}
		if in.Severity != nil {
			next.Severity = *in.Severity
		}
		if in.DueAt != nil {
			next.DueAt = due
		}
		next.Version++
		next.UpdatedAt = time.Now().UTC()
		if err := tx.Save(&next).Error; err != nil {
			return err
		}
		if err := writeAudit(tx, m, "HAZARD_UPDATE", "hazard", cur.ID.String(), &cur.OrgID,
			map[string]any{"status": cur.Status, "severity": cur.Severity, "version": cur.Version},
			map[string]any{"status": next.Status, "severity": next.Severity, "version": next.Version}); err != nil {
			return err
		}
		out = next
		return nil
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.Hazard{}, model.NotFound("隐患不存在")
		}
		var ae *model.AppError
		if errors.As(err, &ae) {
			return model.Hazard{}, ae
		}
		return model.Hazard{}, model.NewError(500, model.CodeInternal, "更新隐患失败")
	}
	return out, nil
}

func (s *Service) CloseHazard(ctx context.Context, p *auth.Principal, rawID string, in model.HazardCloseRequest, m Meta) (model.Hazard, *model.AppError) {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return model.Hazard{}, aerr
	}
	if in.Version < 1 {
		return model.Hazard{}, model.FieldError("version", "REQUIRED", "version 必须提供")
	}
	sc, serr := s.scopeFor(ctx, p)
	if serr != nil {
		return model.Hazard{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	var out model.Hazard
	m.Actor = p
	err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		var cur model.Hazard
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&cur).Error; err != nil {
			return err
		}
		// Scope is validated before the idempotent return or any health/audit
		// mutation. Cross-org close must leave zero side effects.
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
		if cur.Status == model.HazardStatusClosed {
			out = cur
			return nil
		}
		if cur.Status != model.HazardStatusHandling {
			return model.InvalidTransition(fmt.Sprintf("隐患状态「%s」不能直接关闭，必须先进入「处理中」", statusLabel(cur.Status)))
		}
		if cur.Version != in.Version {
			return model.VersionConflict(cur.Version, in.Version)
		}
		now := time.Now().UTC()
		auditBeforeStatus := cur.Status
		cur.Status = model.HazardStatusClosed
		cur.ClosedAt = &now
		cur.CloseNote = in.CloseNote
		cur.Version++
		cur.UpdatedAt = now
		if err := tx.Save(&cur).Error; err != nil {
			return err
		}
		if _, err := s.applyHealthDelta(tx, eq, 15, "HIDDEN_RESTORE", cur.ID.String(), "HAZARD:"+cur.ID.String()+":RESTORE", "隐患关闭回补", now); err != nil {
			return err
		}
		if err := s.writeEquipmentEvent(tx, eq, model.ArchiveHazard, "HAZARD", cur.ID.String()+":CLOSE", "隐患关闭："+cur.Title, in.CloseNote, now); err != nil {
			return err
		}
		if err := writeAudit(tx, m, "HAZARD_CLOSE", "hazard", cur.ID.String(), &cur.OrgID,
			map[string]any{"status": auditBeforeStatus, "version": in.Version},
			map[string]any{"status": model.HazardStatusClosed, "closeNoteLength": len([]rune(in.CloseNote))}); err != nil {
			return err
		}
		out = cur
		return nil
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.Hazard{}, model.NotFound("隐患不存在")
		}
		var ae *model.AppError
		if errors.As(err, &ae) {
			return model.Hazard{}, ae
		}
		return model.Hazard{}, model.NewError(500, model.CodeInternal, "关闭隐患失败")
	}
	return out, nil
}
