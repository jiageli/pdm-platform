package service

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

type EquipmentFilter struct {
	Keyword        string
	OrgID          string
	Type           string
	Status         string
	HealthStatus   string
	IncludeDeleted bool
	Sort           string
	Order          string
	Page           int
	Size           int
}

func (s *Service) ListEquipments(ctx context.Context, p *auth.Principal, f EquipmentFilter) (model.Page[model.Equipment], *model.AppError) {
	page, size, aerr := pagination(f.Page, f.Size)
	if aerr != nil {
		return model.Page[model.Equipment]{}, aerr
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.Page[model.Equipment]{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	if f.IncludeDeleted && !p.IsAdmin() {
		return model.Page[model.Equipment]{}, model.Forbidden("仅管理员可查看已删除设备")
	}
	q := s.Store.DB.WithContext(ctx).Model(&model.Equipment{})
	if !f.IncludeDeleted {
		q = q.Where("deleted_at IS NULL")
	}
	q = s.applyEquipmentScope(q, sc, "org_id")
	if f.OrgID != "" {
		orgID, err := model.ParseID(f.OrgID)
		if err != nil {
			return model.Page[model.Equipment]{}, model.FieldError("orgId", "INVALID", "orgId 不合法")
		}
		if !sc.Contains(orgID) {
			return model.Page[model.Equipment]{}, model.Forbidden("无权访问该组织的数据")
		}
		q = q.Where("org_id = ?", orgID)
	}
	if f.Keyword != "" {
		kw := "%" + f.Keyword + "%"
		q = q.Where("(code LIKE ? OR name LIKE ?)", kw, kw)
	}
	if f.Type != "" {
		q = q.Where("type = ?", f.Type)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.HealthStatus != "" {
		q = q.Where("health_status = ?", f.HealthStatus)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return model.Page[model.Equipment]{}, model.NewError(500, model.CodeInternal, "查询设备失败")
	}
	sortCol := map[string]string{"createdAt": "created_at", "updatedAt": "updated_at", "code": "code", "name": "name"}[f.Sort]
	if sortCol == "" {
		sortCol = "created_at"
	}
	order := "desc"
	if strings.EqualFold(f.Order, "asc") {
		order = "asc"
	}
	var items []model.Equipment
	if err := q.Order(sortCol + " " + order).Offset((page - 1) * size).Limit(size).Find(&items).Error; err != nil {
		return model.Page[model.Equipment]{}, model.NewError(500, model.CodeInternal, "查询设备失败")
	}
	s.fillOrgNames(ctx, items)
	if items == nil {
		items = []model.Equipment{}
	}
	return model.Page[model.Equipment]{Items: items, Total: total, Page: page, Size: size}, nil
}

func (s *Service) fillOrgNames(ctx context.Context, items []model.Equipment) {
	if len(items) == 0 {
		return
	}
	ids := make([]model.ID, 0, len(items))
	seen := map[model.ID]bool{}
	for _, e := range items {
		if !seen[e.OrgID] {
			seen[e.OrgID] = true
			ids = append(ids, e.OrgID)
		}
	}
	var orgs []model.OrgNode
	if err := s.Store.DB.WithContext(ctx).Where("id IN ?", ids).Find(&orgs).Error; err != nil {
		return
	}
	names := map[model.ID]string{}
	for _, o := range orgs {
		names[o.ID] = o.Name
	}
	for i := range items {
		items[i].OrgName = names[items[i].OrgID]
	}
}

func (s *Service) GetEquipment(ctx context.Context, p *auth.Principal, rawID string) (model.Equipment, *model.AppError) {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return model.Equipment{}, aerr
	}
	var e model.Equipment
	err := s.Store.DB.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&e).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Equipment{}, model.NotFound("设备不存在")
	}
	if err != nil {
		return model.Equipment{}, model.NewError(500, model.CodeInternal, "查询设备失败")
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.Equipment{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	if !sc.Contains(e.OrgID) {
		return model.Equipment{}, model.Forbidden("无权访问该组织的数据")
	}
	e.OrgName = s.orgName(ctx, e.OrgID)
	return e, nil
}

func (s *Service) CreateEquipment(ctx context.Context, p *auth.Principal, in model.EquipmentCreate, m Meta) (model.Equipment, *model.AppError) {
	if aerr := validateEquipmentInput(&in); aerr != nil {
		return model.Equipment{}, aerr
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.Equipment{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	orgID, aerr := s.resolveOrg(ctx, sc, in.OrgID)
	if aerr != nil {
		return model.Equipment{}, aerr
	}
	var exists int64
	if err := s.Store.DB.WithContext(ctx).Model(&model.Equipment{}).Where("code = ?", in.Code).Count(&exists).Error; err != nil {
		return model.Equipment{}, model.NewError(500, model.CodeInternal, "校验设备编号失败")
	}
	if exists > 0 {
		return model.Equipment{}, model.Duplicated("code", "设备编号已存在")
	}
	e := equipmentFromCreate(in, orgID)
	if err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		if err := tx.Create(&e).Error; err != nil {
			return err
		}
		m.Actor = p
		return writeAudit(tx, m, "EQUIPMENT_CREATE", "equipment", e.ID.String(), &e.OrgID, nil, e)
	}); err != nil {
		if isDuplicate(err) {
			return model.Equipment{}, model.Duplicated("code", "设备编号已存在")
		}
		s.Log.Error("create equipment failed", "error", err.Error(), "requestId", m.RequestID)
		return model.Equipment{}, model.NewError(500, model.CodeInternal, "创建设备失败")
	}
	e.OrgName = s.orgName(ctx, e.OrgID)
	return e, nil
}

func (s *Service) CreateEquipmentBatch(ctx context.Context, p *auth.Principal, in model.EquipmentBatchCreate, m Meta) (model.EquipmentBatchResult, *model.AppError) {
	if len(in.Items) == 0 {
		return model.EquipmentBatchResult{}, model.FieldError("items", "MIN_ITEMS", "批量新增至少 1 条")
	}
	if len(in.Items) > 200 {
		return model.EquipmentBatchResult{}, &model.AppError{Status: 400, Code: model.CodeBatchTooLarge, Message: "单次批量最多 200 条", Details: map[string]any{"maxItems": 200}}
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.EquipmentBatchResult{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	orgIDs := make([]model.ID, len(in.Items))
	for i := range in.Items {
		if aerr := validateEquipmentInput(&in.Items[i]); aerr != nil {
			if aerr.Details == nil {
				aerr.Details = map[string]any{}
			}
			aerr.Details["index"] = i
			return model.EquipmentBatchResult{}, aerr
		}
		orgID, aerr := s.resolveOrg(ctx, sc, in.Items[i].OrgID)
		if aerr != nil {
			return model.EquipmentBatchResult{}, aerr
		}
		orgIDs[i] = orgID
	}
	seen := map[string]int{}
	codes := make([]string, 0, len(in.Items))
	for i, it := range in.Items {
		if prev, ok := seen[it.Code]; ok {
			return model.EquipmentBatchResult{}, &model.AppError{Status: 409, Code: model.CodeDuplicated, Message: fmt.Sprintf("第 %d 行与第 %d 行设备编号重复", i+1, prev+1), Details: map[string]any{"field": "code", "value": it.Code, "index": i}}
		}
		seen[it.Code] = i
		codes = append(codes, it.Code)
	}
	var existing []string
	if err := s.Store.DB.WithContext(ctx).Model(&model.Equipment{}).Where("code IN ?", codes).Pluck("code", &existing).Error; err != nil {
		return model.EquipmentBatchResult{}, model.NewError(500, model.CodeInternal, "校验设备编号失败")
	}
	if len(existing) > 0 {
		return model.EquipmentBatchResult{}, &model.AppError{Status: 409, Code: model.CodeDuplicated, Message: "设备编号已存在", Details: map[string]any{"field": "code", "value": existing[0]}}
	}
	created := make([]model.Equipment, 0, len(in.Items))
	err = s.Store.Tx(ctx, func(tx *gorm.DB) error {
		for i, it := range in.Items {
			e := equipmentFromCreate(it, orgIDs[i])
			if err := tx.Create(&e).Error; err != nil {
				return err
			}
			created = append(created, e)
		}
		m.Actor = p
		after := map[string]any{"created": len(created), "codes": codes}
		return writeAudit(tx, m, "EQUIPMENT_BATCH_CREATE", "equipment", "batch", auditOrgFor(p, orgIDs), nil, after)
	})
	if err != nil {
		if isDuplicate(err) {
			return model.EquipmentBatchResult{}, model.Duplicated("code", "设备编号已存在")
		}
		s.Log.Error("batch create failed", "error", err.Error(), "requestId", m.RequestID)
		return model.EquipmentBatchResult{}, model.NewError(500, model.CodeInternal, "批量创建设备失败")
	}
	s.fillOrgNames(ctx, created)
	return model.EquipmentBatchResult{Created: len(created), Items: created}, nil
}

func (s *Service) UpdateEquipment(ctx context.Context, p *auth.Principal, rawID string, in model.EquipmentUpdate, m Meta) (model.Equipment, *model.AppError) {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return model.Equipment{}, aerr
	}
	if in.HealthStatus.Present {
		return model.Equipment{}, &model.AppError{Status: 400, Code: model.CodeReadOnlyField, Message: "healthStatus 为只读字段", Details: map[string]any{"field": "healthStatus"}}
	}
	if in.Version < 1 {
		return model.Equipment{}, model.FieldError("version", "MIN", "version 必须大于等于 1")
	}
	var current model.Equipment
	err := s.Store.DB.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&current).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Equipment{}, model.NotFound("设备不存在")
	}
	if err != nil {
		return model.Equipment{}, model.NewError(500, model.CodeInternal, "查询设备失败")
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.Equipment{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	if !sc.Contains(current.OrgID) {
		return model.Equipment{}, model.Forbidden("无权访问该组织的数据")
	}
	if in.Code != nil && *in.Code != current.Code {
		return model.Equipment{}, &model.AppError{Status: 400, Code: model.CodeCodeImmutable, Message: "设备编号创建后不可修改", Details: map[string]any{"field": "code"}}
	}
	if aerr := validateEquipmentUpdate(&in); aerr != nil {
		return model.Equipment{}, aerr
	}
	updates := map[string]any{"version": gorm.Expr("version + 1"), "updated_at": time.Now().UTC()}
	if in.Name != nil {
		updates["name"] = *in.Name
	}
	if in.Type != nil {
		updates["type"] = *in.Type
	}
	if in.Model != nil {
		updates["model"] = *in.Model
	}
	if in.Manufacturer != nil {
		updates["manufacturer"] = *in.Manufacturer
	}
	if in.CommissionDate != nil {
		if *in.CommissionDate == "" {
			updates["commission_date"] = nil
		} else {
			updates["commission_date"] = *in.CommissionDate
		}
	}
	if in.Location != nil {
		updates["location"] = *in.Location
	}
	if in.Line != nil {
		updates["line"] = *in.Line
	}
	if in.RatedPowerKw != nil {
		updates["rated_power_kw"] = *in.RatedPowerKw
	}
	if in.RatedSpeedRpm != nil {
		updates["rated_speed_rpm"] = *in.RatedSpeedRpm
	}
	if in.RatedVoltageV != nil {
		updates["rated_voltage_v"] = *in.RatedVoltageV
	}
	if in.RatedCurrentA != nil {
		updates["rated_current_a"] = *in.RatedCurrentA
	}
	if in.Status != nil {
		updates["status"] = *in.Status
	}
	if in.Tags != nil {
		updates["tags"] = model.StringList(*in.Tags)
	}
	if in.Remark != nil {
		updates["remark"] = *in.Remark
	}
	var updated model.Equipment
	if err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		res := tx.Model(&model.Equipment{}).Where("id = ? AND version = ? AND deleted_at IS NULL", id, in.Version).Updates(updates)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return errVersionConflict
		}
		if err := tx.Where("id = ?", id).First(&updated).Error; err != nil {
			return err
		}
		m.Actor = p
		return writeAudit(tx, m, "EQUIPMENT_UPDATE", "equipment", id.String(), &updated.OrgID, current, updated)
	}); err != nil {
		if errors.Is(err, errVersionConflict) {
			cur, ok, _ := currentVersion(s.Store.DB.WithContext(ctx), &model.Equipment{}, id, false)
			submitted := in.Version
			if !ok {
				return model.Equipment{}, model.NotFound("设备不存在")
			}
			return model.Equipment{}, model.VersionConflict(cur, submitted)
		}
		s.Log.Error("update equipment failed", "error", err.Error(), "requestId", m.RequestID)
		return model.Equipment{}, model.NewError(500, model.CodeInternal, "更新设备失败")
	}
	updated.OrgName = s.orgName(ctx, updated.OrgID)
	return updated, nil
}

var errVersionConflict = errors.New("version conflict")

// validateEquipmentUpdate mirrors validateEquipmentInput for every mutable
// field. Update-only skipping is handled by the caller: nil pointers mean the
// field was not submitted.
func validateEquipmentUpdate(in *model.EquipmentUpdate) *model.AppError {
	if in.Name != nil {
		if strings.TrimSpace(*in.Name) == "" {
			return model.FieldError("name", "REQUIRED", "设备名称不能为空")
		}
		if utf8.RuneCountInString(*in.Name) > 128 {
			return model.FieldError("name", "MAX_LENGTH", "设备名称最多 128 字符")
		}
	}
	if in.Type != nil && !validEnum(*in.Type, []string{model.EquipmentTypePUMP, model.EquipmentTypeMOTOR, model.EquipmentTypeCOMPRESSOR, model.EquipmentTypeFAN, model.EquipmentTypeOTHER}) {
		return model.FieldError("type", "ENUM", "设备类型不合法")
	}
	if in.Status != nil && !validEnum(*in.Status, []string{model.EquipmentStatusRunning, model.EquipmentStatusStopped, model.EquipmentStatusMaintenance, model.EquipmentStatusRetired}) {
		return model.FieldError("status", "ENUM", "设备状态不合法")
	}
	if in.CommissionDate != nil && *in.CommissionDate != "" {
		if _, err := time.Parse("2006-01-02", *in.CommissionDate); err != nil {
			return model.FieldError("commissionDate", "DATE", "投运日期格式应为 YYYY-MM-DD")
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
	if in.Model != nil && utf8.RuneCountInString(*in.Model) > 64 {
		return model.FieldError("model", "MAX_LENGTH", "型号最多 64 字符")
	}
	if in.Manufacturer != nil && utf8.RuneCountInString(*in.Manufacturer) > 128 {
		return model.FieldError("manufacturer", "MAX_LENGTH", "制造商最多 128 字符")
	}
	if in.Location != nil && utf8.RuneCountInString(*in.Location) > 255 {
		return model.FieldError("location", "MAX_LENGTH", "位置最多 255 字符")
	}
	if in.Line != nil && utf8.RuneCountInString(*in.Line) > 128 {
		return model.FieldError("line", "MAX_LENGTH", "产线最多 128 字符")
	}
	if in.Tags != nil {
		if len(*in.Tags) > 20 {
			return model.FieldError("tags", "MAX_ITEMS", "标签最多 20 个")
		}
		for i, t := range *in.Tags {
			if utf8.RuneCountInString(t) > 32 {
				return model.FieldError(fmt.Sprintf("tags[%d]", i), "MAX_LENGTH", "标签最多 32 字符")
			}
		}
	}
	if in.Remark != nil && utf8.RuneCountInString(*in.Remark) > 512 {
		return model.FieldError("remark", "MAX_LENGTH", "备注最多 512 字符")
	}
	return nil
}

func (s *Service) DeleteEquipment(ctx context.Context, p *auth.Principal, rawID string, m Meta) *model.AppError {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return aerr
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	var e model.Equipment
	err = s.Store.Tx(ctx, func(tx *gorm.DB) error {
		// Lock the equipment row first: a concurrent point/sensor insert can no
		// longer slip in between the reference check and the soft delete.
		q := tx.Where("id = ? AND deleted_at IS NULL", id)
		if s.Store.IsMySQL() {
			q = q.Clauses(clause.Locking{Strength: "UPDATE"})
		}
		if err := q.First(&e).Error; err != nil {
			return err
		}
		if !sc.Contains(e.OrgID) {
			return model.Forbidden("无权访问该组织的数据")
		}
		var refs []model.Reference
		var points []model.Point
		if err := tx.Where("equipment_id = ? AND deleted_at IS NULL", id).Limit(20).Find(&points).Error; err != nil {
			return err
		}
		for _, pt := range points {
			refs = append(refs, model.Reference{Type: "point", ID: pt.ID.String(), Code: pt.PointCode})
		}
		var sensors []model.Sensor
		if err := tx.Where("equipment_id = ? AND deleted_at IS NULL", id).Limit(20).Find(&sensors).Error; err != nil {
			return err
		}
		for _, sn := range sensors {
			refs = append(refs, model.Reference{Type: "sensor", ID: sn.ID.String(), Code: sn.SensorSN})
		}
		if len(refs) > 0 {
			msg := "设备仍被测点或传感器引用，禁止删除"
			if len(points) > 0 && len(sensors) == 0 {
				msg = "设备仍被测点引用，禁止删除"
			}
			return model.Referenced(msg, refs)
		}
		now := time.Now().UTC()
		before := e
		res := tx.Model(&model.Equipment{}).Where("id = ? AND deleted_at IS NULL", id).
			Updates(map[string]any{"deleted_at": now, "updated_at": now})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		e.DeletedAt = &now
		m.Actor = p
		return writeAudit(tx, m, "EQUIPMENT_DELETE", "equipment", id.String(), &e.OrgID, before, e)
	})
	if err != nil {
		var ae *model.AppError
		if errors.As(err, &ae) {
			return ae
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.NotFound("设备不存在")
		}
		return model.NewError(500, model.CodeInternal, "删除设备失败")
	}
	return nil
}

func (s *Service) RestoreEquipment(ctx context.Context, p *auth.Principal, rawID string, in model.VersionRequest, m Meta) (model.Equipment, *model.AppError) {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return model.Equipment{}, aerr
	}
	if in.Version < 1 {
		return model.Equipment{}, model.FieldError("version", "MIN", "version 必须大于等于 1")
	}
	var e model.Equipment
	err := s.Store.DB.WithContext(ctx).Where("id = ?", id).First(&e).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Equipment{}, model.NotFound("设备不存在或已超过保留期")
	}
	if err != nil {
		return model.Equipment{}, model.NewError(500, model.CodeInternal, "查询设备失败")
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.Equipment{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	if !sc.Contains(e.OrgID) {
		return model.Equipment{}, model.Forbidden("无权访问该组织的数据")
	}
	if e.DeletedAt == nil {
		return model.Equipment{}, model.BadRequest("设备未被删除，无需恢复", map[string]any{"field": "deletedAt"})
	}
	if time.Since(*e.DeletedAt) > model.SoftDeleteRetentionDays*24*time.Hour {
		return model.Equipment{}, model.BadRequest("设备已超过 180 天保留期", map[string]any{"field": "deletedAt"})
	}
	var restored model.Equipment
	err = s.Store.Tx(ctx, func(tx *gorm.DB) error {
		res := tx.Model(&model.Equipment{}).Where("id = ? AND version = ? AND deleted_at IS NOT NULL", id, in.Version).
			Updates(map[string]any{"deleted_at": nil, "version": gorm.Expr("version + 1"), "updated_at": time.Now().UTC()})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return errVersionConflict
		}
		if err := tx.Where("id = ?", id).First(&restored).Error; err != nil {
			return err
		}
		m.Actor = p
		return writeAudit(tx, m, "EQUIPMENT_RESTORE", "equipment", id.String(), &e.OrgID, e, restored)
	})
	if err != nil {
		if errors.Is(err, errVersionConflict) {
			return model.Equipment{}, model.VersionConflict(e.Version, in.Version)
		}
		return model.Equipment{}, model.NewError(500, model.CodeInternal, "恢复设备失败")
	}
	restored.OrgName = s.orgName(ctx, restored.OrgID)
	return restored, nil
}

func (s *Service) ExportEquipments(ctx context.Context, p *auth.Principal, f EquipmentFilter) ([]byte, string, *model.AppError) {
	f.Page = 1
	f.Size = 200
	f.IncludeDeleted = false
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return nil, "", model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	q := s.Store.DB.WithContext(ctx).Model(&model.Equipment{}).Where("deleted_at IS NULL")
	q = s.applyEquipmentScope(q, sc, "org_id")
	if f.OrgID != "" {
		orgID, err := model.ParseID(f.OrgID)
		if err != nil {
			return nil, "", model.FieldError("orgId", "INVALID", "orgId 不合法")
		}
		if !sc.Contains(orgID) {
			return nil, "", model.Forbidden("无权访问该组织的数据")
		}
		q = q.Where("org_id = ?", orgID)
	}
	if f.Keyword != "" {
		kw := "%" + f.Keyword + "%"
		q = q.Where("(code LIKE ? OR name LIKE ?)", kw, kw)
	}
	if f.Type != "" {
		q = q.Where("type = ?", f.Type)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, "", model.NewError(500, model.CodeInternal, "查询导出数据失败")
	}
	if total > int64(s.Cfg.MaxExportRows) {
		return nil, "", &model.AppError{Status: 400, Code: model.CodeExportLimitExceeded, Message: fmt.Sprintf("导出最多 %d 行，请缩小筛选范围", s.Cfg.MaxExportRows), Details: map[string]any{"maxRows": s.Cfg.MaxExportRows}}
	}
	var items []model.Equipment
	if err := q.Order("code asc").Limit(s.Cfg.MaxExportRows).Find(&items).Error; err != nil {
		return nil, "", model.NewError(500, model.CodeInternal, "查询导出数据失败")
	}
	s.fillOrgNames(ctx, items)
	var buf bytes.Buffer
	buf.Write([]byte{0xEF, 0xBB, 0xBF})
	w := csv.NewWriter(&buf)
	header := []string{"设备编号", "设备名称", "设备类型", "型号", "制造商", "所属组织", "位置", "状态", "健康状态", "投运日期"}
	if err := w.Write(header); err != nil {
		return nil, "", model.NewError(500, model.CodeInternal, "生成 CSV 失败")
	}
	for _, e := range items {
		date := ""
		if e.CommissionDate != nil {
			date = string(*e.CommissionDate)
		}
		row := []string{e.Code, e.Name, e.Type, e.Model, e.Manufacturer, e.OrgName, e.Location, e.Status, e.HealthStatus, date}
		if err := w.Write(row); err != nil {
			return nil, "", model.NewError(500, model.CodeInternal, "生成 CSV 失败")
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, "", model.NewError(500, model.CodeInternal, "生成 CSV 失败")
	}
	filename := fmt.Sprintf("equipments-%s.csv", time.Now().UTC().Format("20060102T150405Z"))
	return buf.Bytes(), filename, nil
}

// PurgeExpiredEquipments physically removes soft-deleted equipment older than
// 180 days (OPEN-06) and writes an append-only system audit row per record.
func (s *Service) PurgeExpiredEquipments(ctx context.Context, now time.Time) (int, error) {
	cutoff := now.Add(-model.SoftDeleteRetentionDays * 24 * time.Hour)
	var expired []model.Equipment
	if err := s.Store.DB.WithContext(ctx).Where("deleted_at IS NOT NULL AND deleted_at < ?", cutoff).Find(&expired).Error; err != nil {
		return 0, err
	}
	if len(expired) == 0 {
		return 0, nil
	}
	m := Meta{RequestID: "purge-" + now.UTC().Format("20060102T030000"), IP: "system", Actor: &auth.Principal{UserID: 0, DisplayName: "system"}}
	if err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		for _, e := range expired {
			// Only purge records with no remaining references at all.
			var refs int64
			if err := tx.Model(&model.Point{}).Where("equipment_id = ?", e.ID).Count(&refs).Error; err != nil {
				return err
			}
			var sensorRefs int64
			if err := tx.Model(&model.Sensor{}).Where("equipment_id = ?", e.ID).Count(&sensorRefs).Error; err != nil {
				return err
			}
			if refs > 0 || sensorRefs > 0 {
				continue
			}
			before := e
			if err := tx.Delete(&model.Equipment{}, e.ID).Error; err != nil {
				return err
			}
			if err := writeAudit(tx, m, "EQUIPMENT_PURGE", "equipment", e.ID.String(), &e.OrgID, before, nil); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return 0, err
	}
	return len(expired), nil
}
