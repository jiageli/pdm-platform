package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

type AuditFilter struct {
	Actor      string
	Action     string
	TargetType string
	TargetID   string
	From       string
	To         string
	Page       int
	Size       int
}

// AuditTargetTypes is the exhaustive targetType dictionary (P0 six + P1
// eleven = 17). It mirrors openapi.yaml and is deliberately a fixed list so
// arbitrary client strings cannot become a de-facto audit schema.
var AuditTargetTypes = []string{
	"equipment", "parameter", "sensor", "point", "threshold", "import",
	"fault", "hazard", "workorder", "ai_diagnosis", "ai_advice", "qa_session",
	"qa_message", "knowledge_base", "knowledge_document", "alarm", "device_token",
}

func (s *Service) ListAudits(ctx context.Context, p *auth.Principal, f AuditFilter) (model.Page[model.AuditLog], *model.AppError) {
	page, size, aerr := pagination(f.Page, f.Size)
	if aerr != nil {
		return model.Page[model.AuditLog]{}, aerr
	}
	if f.TargetType != "" && !validEnum(f.TargetType, AuditTargetTypes) {
		return model.Page[model.AuditLog]{}, model.FieldError("targetType", "ENUM", "targetType 不合法")
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.Page[model.AuditLog]{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	q := s.Store.DB.WithContext(ctx).Model(&model.AuditLog{})
	if !sc.All {
		// Non-admin audit scope is strictly the organization closure and never
		// includes global rows (org_id IS NULL). Parameter events are a global
		// dictionary maintained by ADMIN only, so they stay ADMIN-visible.
		q = q.Where("org_id IS NOT NULL AND org_id IN ?", sc.OrgIDs)
		q = q.Where("target_type <> ?", "parameter")
	}
	if f.Actor != "" {
		kw := "%" + f.Actor + "%"
		q = q.Where("actor_name LIKE ?", kw)
	}
	if f.Action != "" {
		q = q.Where("action = ?", f.Action)
	}
	if f.TargetType != "" {
		q = q.Where("target_type = ?", f.TargetType)
	}
	if f.TargetID != "" {
		q = q.Where("target_id = ?", f.TargetID)
	}
	if f.From != "" {
		t, err := time.Parse(time.RFC3339, f.From)
		if err != nil {
			return model.Page[model.AuditLog]{}, model.FieldError("from", "DATE", "from 必须为 RFC3339 时间")
		}
		q = q.Where("created_at >= ?", t.UTC())
	}
	if f.To != "" {
		t, err := time.Parse(time.RFC3339, f.To)
		if err != nil {
			return model.Page[model.AuditLog]{}, model.FieldError("to", "DATE", "to 必须为 RFC3339 时间")
		}
		q = q.Where("created_at <= ?", t.UTC())
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return model.Page[model.AuditLog]{}, model.NewError(500, model.CodeInternal, "查询审计失败")
	}
	var rows []model.AuditLog
	if err := q.Order("id desc").Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return model.Page[model.AuditLog]{}, model.NewError(500, model.CodeInternal, "查询审计失败")
	}
	for i := range rows {
		rows[i].Before = decodeJSON(rows[i].BeforeJSON)
		rows[i].After = decodeJSON(rows[i].AfterJSON)
	}
	if rows == nil {
		rows = []model.AuditLog{}
	}
	return model.Page[model.AuditLog]{Items: rows, Total: total, Page: page, Size: size}, nil
}

func (s *Service) GetAudit(ctx context.Context, p *auth.Principal, rawID string) (model.AuditLog, *model.AppError) {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return model.AuditLog{}, aerr
	}
	var row model.AuditLog
	err := s.Store.DB.WithContext(ctx).Where("id = ?", id).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.AuditLog{}, model.NotFound("审计记录不存在")
	}
	if err != nil {
		return model.AuditLog{}, model.NewError(500, model.CodeInternal, "查询审计失败")
	}
	if !p.ScopeAll() {
		if row.OrgID == nil || row.TargetType == "parameter" {
			return model.AuditLog{}, model.Forbidden("无权访问该审计记录")
		}
		sc, err := s.scopeFor(ctx, p)
		if err != nil {
			return model.AuditLog{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
		}
		if !sc.Contains(*row.OrgID) {
			return model.AuditLog{}, model.Forbidden("无权访问该审计记录")
		}
	}
	row.Before = decodeJSON(row.BeforeJSON)
	row.After = decodeJSON(row.AfterJSON)
	return row, nil
}

func decodeJSON(raw string) any {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return nil
	}
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return raw
	}
	return v
}
