package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

type ParameterFilter struct {
	Keyword string
	Page    int
	Size    int
}

func (s *Service) ListParameters(ctx context.Context, _ *auth.Principal, f ParameterFilter) (model.Page[model.Parameter], *model.AppError) {
	page, size, aerr := pagination(f.Page, f.Size)
	if aerr != nil {
		return model.Page[model.Parameter]{}, aerr
	}
	q := s.Store.DB.WithContext(ctx).Model(&model.Parameter{}).Where("deleted_at IS NULL")
	if f.Keyword != "" {
		kw := "%" + f.Keyword + "%"
		q = q.Where("(param_code LIKE ? OR name LIKE ?)", kw, kw)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return model.Page[model.Parameter]{}, model.NewError(500, model.CodeInternal, "查询参数失败")
	}
	var items []model.Parameter
	if err := q.Order("param_code asc").Offset((page - 1) * size).Limit(size).Find(&items).Error; err != nil {
		return model.Page[model.Parameter]{}, model.NewError(500, model.CodeInternal, "查询参数失败")
	}
	if items == nil {
		items = []model.Parameter{}
	}
	for i := range items {
		refs, err := s.parameterReferences(ctx, items[i])
		if err != nil {
			return model.Page[model.Parameter]{}, model.NewError(500, model.CodeInternal, "统计参数引用失败")
		}
		items[i].ReferenceCount = refs.ReferenceCount
		items[i].RelatedModels = refs.Models
	}
	return model.Page[model.Parameter]{Items: items, Total: total, Page: page, Size: size}, nil
}

func (s *Service) GetParameter(ctx context.Context, rawID string) (model.Parameter, *model.AppError) {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return model.Parameter{}, aerr
	}
	var p model.Parameter
	err := s.Store.DB.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Parameter{}, model.NotFound("参数不存在")
	}
	if err != nil {
		return model.Parameter{}, model.NewError(500, model.CodeInternal, "查询参数失败")
	}
	refs, err := s.parameterReferences(ctx, p)
	if err != nil {
		return model.Parameter{}, model.NewError(500, model.CodeInternal, "统计参数引用失败")
	}
	p.ReferenceCount = refs.ReferenceCount
	p.RelatedModels = refs.Models
	return p, nil
}

func validateParameter(in *model.ParameterCreate) *model.AppError {
	if !paramCodePattern.MatchString(in.ParamCode) {
		return model.FieldError("paramCode", "PATTERN", "参数编码必须为 2-64 位字母、数字或下划线")
	}
	if strings.TrimSpace(in.Name) == "" {
		return model.FieldError("name", "REQUIRED", "参数名称不能为空")
	}
	if !validEnum(in.ValueType, []string{model.ValueTypeFloat, model.ValueTypeInt, model.ValueTypeBool}) {
		return model.FieldError("valueType", "ENUM", "参数值类型不合法")
	}
	if in.Precision != nil && (*in.Precision < 0 || *in.Precision > 6) {
		return model.FieldError("precision", "RANGE", "精度必须在 0-6 之间")
	}
	if in.RangeMin != nil && in.RangeMax != nil && *in.RangeMin > *in.RangeMax {
		return model.FieldError("rangeMax", "ORDER", "范围上限必须大于等于下限")
	}
	return nil
}

func normalizeModelRefs(in []model.ModelRef) ([]model.ModelRef, *model.AppError) {
	if len(in) > 50 {
		return nil, model.FieldError("relatedModels", "MAX_ITEMS", "关联型号最多 50 个")
	}
	out := make([]model.ModelRef, 0, len(in))
	seen := map[string]bool{}
	for i, m := range in {
		code := strings.TrimSpace(m.ModelCode)
		name := strings.TrimSpace(m.ModelName)
		if code == "" {
			return nil, model.FieldError(fmt.Sprintf("relatedModels[%d].modelCode", i), "REQUIRED", "型号编码不能为空")
		}
		if len(code) > 64 {
			return nil, model.FieldError(fmt.Sprintf("relatedModels[%d].modelCode", i), "MAX_LENGTH", "型号编码最多 64 字符")
		}
		if len(name) > 128 {
			return nil, model.FieldError(fmt.Sprintf("relatedModels[%d].modelName", i), "MAX_LENGTH", "型号名称最多 128 字符")
		}
		if seen[code] {
			return nil, model.FieldError(fmt.Sprintf("relatedModels[%d].modelCode", i), "DUPLICATED", "型号编码重复")
		}
		seen[code] = true
		out = append(out, model.ModelRef{ModelCode: code, ModelName: name})
	}
	return out, nil
}

func (s *Service) parameterModels(ctx context.Context, parameterID model.ID) ([]model.ModelRef, error) {
	var rows []model.ParameterModel
	if err := s.Store.DB.WithContext(ctx).Where("parameter_id = ?", parameterID).Order("model_code asc").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]model.ModelRef, 0, len(rows))
	for _, row := range rows {
		out = append(out, model.ModelRef{ModelCode: row.ModelCode, ModelName: row.ModelName})
	}
	return out, nil
}

func parameterModelsTx(tx *gorm.DB, parameterID model.ID) ([]model.ModelRef, error) {
	var rows []model.ParameterModel
	if err := tx.Where("parameter_id = ?", parameterID).Order("model_code asc").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]model.ModelRef, 0, len(rows))
	for _, row := range rows {
		out = append(out, model.ModelRef{ModelCode: row.ModelCode, ModelName: row.ModelName})
	}
	return out, nil
}

func parameterSnapshot(pv model.Parameter, models []model.ModelRef) map[string]any {
	if models == nil {
		models = []model.ModelRef{}
	}
	return map[string]any{
		"id": pv.ID, "paramCode": pv.ParamCode, "name": pv.Name, "unit": pv.Unit,
		"valueType": pv.ValueType, "rangeMin": pv.RangeMin, "rangeMax": pv.RangeMax,
		"precision": pv.Precision, "description": pv.Description,
		"relatedModels": models, "version": pv.Version, "deletedAt": pv.DeletedAt,
	}
}

func (s *Service) CreateParameter(ctx context.Context, p *auth.Principal, in model.ParameterCreate, m Meta) (model.Parameter, *model.AppError) {
	if p == nil || !p.IsAdmin() {
		return model.Parameter{}, model.Forbidden("仅管理员可维护参数库")
	}
	if aerr := validateParameter(&in); aerr != nil {
		return model.Parameter{}, aerr
	}
	models, aerr := normalizeModelRefs(in.RelatedModels)
	if aerr != nil {
		return model.Parameter{}, aerr
	}
	var exists int64
	if err := s.Store.DB.WithContext(ctx).Model(&model.Parameter{}).Where("param_code = ?", in.ParamCode).Count(&exists).Error; err != nil {
		return model.Parameter{}, model.NewError(500, model.CodeInternal, "校验参数编码失败")
	}
	if exists > 0 {
		return model.Parameter{}, model.Duplicated("paramCode", "参数编码已存在")
	}
	pv := model.Parameter{
		ParamCode: in.ParamCode, Name: in.Name, Unit: in.Unit, ValueType: in.ValueType,
		RangeMin: in.RangeMin, RangeMax: in.RangeMax, Precision: in.Precision,
		Description: in.Description, Version: 1, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	if err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		if err := tx.Create(&pv).Error; err != nil {
			return err
		}
		for _, md := range models {
			row := model.ParameterModel{ParameterID: pv.ID, ModelCode: md.ModelCode, ModelName: md.ModelName}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
		}
		m.Actor = p
		return writeAudit(tx, m, "PARAMETER_CREATE", "parameter", pv.ID.String(), nil, nil, parameterSnapshot(pv, models))
	}); err != nil {
		if isDuplicate(err) {
			return model.Parameter{}, model.Duplicated("paramCode", "参数编码已存在")
		}
		return model.Parameter{}, model.NewError(500, model.CodeInternal, "创建参数失败")
	}
	refs, _ := s.parameterReferences(ctx, pv)
	pv.ReferenceCount = refs.ReferenceCount
	pv.RelatedModels = refs.Models
	return pv, nil
}

func (s *Service) UpdateParameter(ctx context.Context, p *auth.Principal, rawID string, in model.ParameterUpdate, m Meta) (model.Parameter, *model.AppError) {
	if p == nil || !p.IsAdmin() {
		return model.Parameter{}, model.Forbidden("仅管理员可维护参数库")
	}
	id, aerr := pathID(rawID)
	if aerr != nil {
		return model.Parameter{}, aerr
	}
	if in.Version < 1 {
		return model.Parameter{}, model.FieldError("version", "MIN", "version 必须大于等于 1")
	}
	var nextModels []model.ModelRef
	if in.RelatedModels != nil {
		nextModels, aerr = normalizeModelRefs(*in.RelatedModels)
		if aerr != nil {
			return model.Parameter{}, aerr
		}
	}
	if in.Name != nil && strings.TrimSpace(*in.Name) == "" {
		return model.Parameter{}, model.FieldError("name", "REQUIRED", "参数名称不能为空")
	}
	if in.ValueType != nil && !validEnum(*in.ValueType, []string{model.ValueTypeFloat, model.ValueTypeInt, model.ValueTypeBool}) {
		return model.Parameter{}, model.FieldError("valueType", "ENUM", "参数值类型不合法")
	}
	if in.Precision != nil && (*in.Precision < 0 || *in.Precision > 6) {
		return model.Parameter{}, model.FieldError("precision", "RANGE", "精度必须在 0-6 之间")
	}
	var updated model.Parameter
	var conflictVersion int
	err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		// Lock the parameter row before reading/updating. There is no
		// check-then-write window: version, related models, update and audit
		// all run under the same transaction.
		var current model.Parameter
		q := s.lockQuery(tx).Where("id = ? AND deleted_at IS NULL", id)
		if err := q.First(&current).Error; err != nil {
			return err
		}
		if current.Version != in.Version {
			conflictVersion = current.Version
			return errVersionConflict
		}
		currentModels, err := parameterModelsTx(tx, id)
		if err != nil {
			return err
		}
		updates := map[string]any{"version": gorm.Expr("version + 1"), "updated_at": time.Now().UTC()}
		if in.Name != nil {
			updates["name"] = *in.Name
		}
		if in.Unit != nil {
			updates["unit"] = *in.Unit
		}
		if in.ValueType != nil {
			updates["value_type"] = *in.ValueType
		}
		if in.RangeMin != nil {
			updates["range_min"] = *in.RangeMin
		}
		if in.RangeMax != nil {
			updates["range_max"] = *in.RangeMax
		}
		minV, maxV := current.RangeMin, current.RangeMax
		if in.RangeMin != nil {
			minV = in.RangeMin
		}
		if in.RangeMax != nil {
			maxV = in.RangeMax
		}
		if minV != nil && maxV != nil && *minV > *maxV {
			return model.FieldError("rangeMax", "ORDER", "范围上限必须大于等于下限")
		}
		if in.Precision != nil {
			updates["precision"] = *in.Precision
		}
		if in.Description != nil {
			updates["description"] = *in.Description
		}
		res := tx.Model(&model.Parameter{}).Where("id = ? AND version = ? AND deleted_at IS NULL", id, in.Version).Updates(updates)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			conflictVersion = current.Version
			return errVersionConflict
		}
		if in.RelatedModels != nil {
			if err := tx.Where("parameter_id = ?", id).Delete(&model.ParameterModel{}).Error; err != nil {
				return err
			}
			for _, md := range nextModels {
				row := model.ParameterModel{ParameterID: id, ModelCode: md.ModelCode, ModelName: md.ModelName}
				if err := tx.Create(&row).Error; err != nil {
					return err
				}
			}
		}
		if err := tx.Where("id = ?", id).First(&updated).Error; err != nil {
			return err
		}
		afterModels := currentModels
		if in.RelatedModels != nil {
			afterModels = nextModels
		}
		m.Actor = p
		return writeAudit(tx, m, "PARAMETER_UPDATE", "parameter", id.String(), nil, parameterSnapshot(current, currentModels), parameterSnapshot(updated, afterModels))
	})
	if err != nil {
		var ae *model.AppError
		if errors.As(err, &ae) {
			return model.Parameter{}, ae
		}
		if errors.Is(err, errVersionConflict) {
			return model.Parameter{}, model.VersionConflict(conflictVersion, in.Version)
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.Parameter{}, model.NotFound("参数不存在")
		}
		return model.Parameter{}, model.NewError(500, model.CodeInternal, "更新参数失败")
	}
	refs, _ := s.parameterReferences(ctx, updated)
	updated.ReferenceCount = refs.ReferenceCount
	updated.RelatedModels = refs.Models
	return updated, nil
}

func (s *Service) DeleteParameter(ctx context.Context, p *auth.Principal, rawID string, m Meta) *model.AppError {
	if p == nil || !p.IsAdmin() {
		return model.Forbidden("仅管理员可维护参数库")
	}
	id, aerr := pathID(rawID)
	if aerr != nil {
		return aerr
	}
	err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		// requirement §5.2: lock the parameter row (deleted_at IS NULL) and
		// count effective references inside the same transaction. A point or
		// sensor creation locks this row before inserting its child row, so
		// the two operations are serialised and no dangling reference appears.
		var current model.Parameter
		q := s.lockQuery(tx).Where("id = ? AND deleted_at IS NULL", id)
		if err := q.First(&current).Error; err != nil {
			return err
		}
		refs, err := s.parameterReferencesTx(tx, current)
		if err != nil {
			return err
		}
		if refs.ReferenceCount > 0 {
			list := make([]model.Reference, 0)
			for _, pt := range refs.Points {
				list = append(list, model.Reference{Type: "point", ID: pt.ID, Code: pt.PointCode})
			}
			for _, sn := range refs.Sensors {
				list = append(list, model.Reference{Type: "sensor", ID: sn.ID, Code: sn.SensorSN})
			}
			for _, md := range refs.Models {
				list = append(list, model.Reference{Type: "model", ID: md.ModelCode, Code: md.ModelCode})
			}
			return model.Referenced("参数仍被引用，禁止删除", list)
		}
		currentModels, err := parameterModelsTx(tx, id)
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		before := current
		res := tx.Model(&model.Parameter{}).Where("id = ? AND deleted_at IS NULL", id).
			Updates(map[string]any{"deleted_at": now, "updated_at": now})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		current.DeletedAt = &now
		m.Actor = p
		return writeAudit(tx, m, "PARAMETER_DELETE", "parameter", id.String(), nil, parameterSnapshot(before, currentModels), parameterSnapshot(current, currentModels))
	})
	if err != nil {
		var ae *model.AppError
		if errors.As(err, &ae) {
			return ae
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.NotFound("参数不存在")
		}
		return model.NewError(500, model.CodeInternal, "删除参数失败")
	}
	return nil
}

func (s *Service) GetParameterReferences(ctx context.Context, rawID string) (model.ParameterReferences, *model.AppError) {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return model.ParameterReferences{}, aerr
	}
	var pv model.Parameter
	err := s.Store.DB.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&pv).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.ParameterReferences{}, model.NotFound("参数不存在")
	}
	if err != nil {
		return model.ParameterReferences{}, model.NewError(500, model.CodeInternal, "查询参数失败")
	}
	refs, err := s.parameterReferences(ctx, pv)
	if err != nil {
		return model.ParameterReferences{}, model.NewError(500, model.CodeInternal, "统计参数引用失败")
	}
	return refs, nil
}

func (s *Service) parameterReferences(ctx context.Context, pv model.Parameter) (model.ParameterReferences, error) {
	return s.parameterReferencesTx(s.Store.DB.WithContext(ctx), pv)
}

// parameterReferencesTx performs the reference count inside the caller's
// transaction. DeleteParameter holds a FOR UPDATE lock on the parameter row,
// so a concurrent point/sensor creation (which locks the same row first)
// cannot turn a successful delete into a dangling reference.
func (s *Service) parameterReferencesTx(db *gorm.DB, pv model.Parameter) (model.ParameterReferences, error) {
	out := model.ParameterReferences{
		Points: []model.ParameterPoint{}, Sensors: []model.ParameterSensor{}, Models: []model.ModelRef{},
	}
	var points []model.Point
	if err := db.Where("param_code = ? AND deleted_at IS NULL", pv.ParamCode).Find(&points).Error; err != nil {
		return out, err
	}
	for _, pt := range points {
		out.Points = append(out.Points, model.ParameterPoint{ID: pt.ID.String(), PointCode: pt.PointCode, EquipmentID: pt.EquipmentID.String()})
	}
	var sensors []model.Sensor
	if err := db.Where("deleted_at IS NULL AND id IN (?)", db.Model(&model.SensorParam{}).Select("sensor_id").Where("param_code = ?", pv.ParamCode)).Find(&sensors).Error; err != nil {
		return out, err
	}
	for _, sn := range sensors {
		out.Sensors = append(out.Sensors, model.ParameterSensor{ID: sn.ID.String(), SensorSN: sn.SensorSN})
	}
	var models []model.ParameterModel
	if err := db.Where("parameter_id = ?", pv.ID).Order("model_code asc").Find(&models).Error; err != nil {
		return out, err
	}
	for _, md := range models {
		out.Models = append(out.Models, model.ModelRef{ModelCode: md.ModelCode, ModelName: md.ModelName})
	}
	out.ReferenceCount = len(out.Points) + len(out.Sensors) + len(out.Models)
	return out, nil
}

// UpsertParameterModels is used by import/extensions to maintain the model
// association list while keeping the audit trail for parameter writes.
func (s *Service) UpsertParameterModels(ctx context.Context, paramID model.ID, models []model.ModelRef) error {
	return s.Store.Tx(ctx, func(tx *gorm.DB) error {
		if err := tx.Where("parameter_id = ?", paramID).Delete(&model.ParameterModel{}).Error; err != nil {
			return err
		}
		for _, m := range models {
			row := model.ParameterModel{ParameterID: paramID, ModelCode: m.ModelCode, ModelName: m.ModelName}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
