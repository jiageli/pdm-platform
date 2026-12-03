package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

type PointFilter struct {
	EquipmentID string
	ParamCode   string
	Page        int
	Size        int
}

func (s *Service) ListPoints(ctx context.Context, p *auth.Principal, f PointFilter) (model.Page[model.Point], *model.AppError) {
	page, size, aerr := pagination(f.Page, f.Size)
	if aerr != nil {
		return model.Page[model.Point]{}, aerr
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.Page[model.Point]{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	q := s.Store.DB.WithContext(ctx).Model(&model.Point{}).Where("deleted_at IS NULL")
	if !sc.All {
		q = q.Where("equipment_id IN (SELECT id FROM equipments WHERE deleted_at IS NULL AND org_id IN ?)", sc.OrgIDs)
	}
	if f.EquipmentID != "" {
		eid, err := model.ParseID(f.EquipmentID)
		if err != nil {
			return model.Page[model.Point]{}, model.FieldError("equipmentId", "INVALID", "equipmentId 不合法")
		}
		q = q.Where("equipment_id = ?", eid)
	}
	if f.ParamCode != "" {
		q = q.Where("param_code = ?", f.ParamCode)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return model.Page[model.Point]{}, model.NewError(500, model.CodeInternal, "查询测点失败")
	}
	var items []model.Point
	if err := q.Order("created_at desc").Offset((page - 1) * size).Limit(size).Find(&items).Error; err != nil {
		return model.Page[model.Point]{}, model.NewError(500, model.CodeInternal, "查询测点失败")
	}
	if err := s.hydratePoints(ctx, items); err != nil {
		return model.Page[model.Point]{}, model.NewError(500, model.CodeInternal, "读取测点关联失败")
	}
	return model.Page[model.Point]{Items: items, Total: total, Page: page, Size: size}, nil
}

func (s *Service) hydratePoints(ctx context.Context, items []model.Point) error {
	if len(items) == 0 {
		return nil
	}
	eqIDs := make([]model.ID, 0, len(items))
	snIDs := make([]model.ID, 0, len(items))
	for _, pt := range items {
		eqIDs = append(eqIDs, pt.EquipmentID)
		snIDs = append(snIDs, pt.SensorID)
	}
	eqCodes := map[model.ID]string{}
	var eqs []model.Equipment
	if err := s.Store.DB.WithContext(ctx).Where("id IN ?", eqIDs).Find(&eqs).Error; err != nil {
		return err
	}
	for _, e := range eqs {
		eqCodes[e.ID] = e.Code
	}
	snCodes := map[model.ID]string{}
	var sensors []model.Sensor
	if err := s.Store.DB.WithContext(ctx).Where("id IN ?", snIDs).Find(&sensors).Error; err != nil {
		return err
	}
	for _, sn := range sensors {
		snCodes[sn.ID] = sn.SensorSN
	}
	for i := range items {
		items[i].EquipmentCode = eqCodes[items[i].EquipmentID]
		items[i].SensorSN = snCodes[items[i].SensorID]
		items[i].DiagnosisEligible = items[i].SpeedHz != nil
	}
	return nil
}

func (s *Service) GetPoint(ctx context.Context, p *auth.Principal, rawID string) (model.Point, *model.AppError) {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return model.Point{}, aerr
	}
	var pt model.Point
	err := s.Store.DB.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&pt).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Point{}, model.NotFound("测点不存在")
	}
	if err != nil {
		return model.Point{}, model.NewError(500, model.CodeInternal, "查询测点失败")
	}
	if aerr := s.checkPointScope(ctx, p, pt); aerr != nil {
		return model.Point{}, aerr
	}
	list := []model.Point{pt}
	if err := s.hydratePoints(ctx, list); err != nil {
		return model.Point{}, model.NewError(500, model.CodeInternal, "读取测点关联失败")
	}
	return list[0], nil
}

func (s *Service) checkPointScope(ctx context.Context, p *auth.Principal, pt model.Point) *model.AppError {
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	var e model.Equipment
	if err := s.Store.DB.WithContext(ctx).Select("org_id").Where("id = ?", pt.EquipmentID).First(&e).Error; err != nil {
		return model.NewError(500, model.CodeInternal, "读取设备失败")
	}
	if !sc.Contains(e.OrgID) {
		return model.Forbidden("无权访问该组织的数据")
	}
	return nil
}

func validateSpeedHz(v *float64) *model.AppError {
	if v == nil {
		return nil
	}
	if *v < 0.1 || *v > 1000 {
		return model.FieldError("speedHz", "RANGE", "采样频率必须在 0.1-1000 Hz 之间")
	}
	return nil
}

func (s *Service) validatePointRefs(ctx context.Context, sc Scope, equipmentID, sensorID model.ID, paramCode string, excludePointID model.ID) (model.ID, *model.AppError) {
	var eq model.Equipment
	if err := s.Store.DB.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", equipmentID).First(&eq).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, model.FieldError("equipmentId", "NOT_FOUND", "设备不存在")
		}
		return 0, model.NewError(500, model.CodeInternal, "查询设备失败")
	}
	if !sc.Contains(eq.OrgID) {
		return 0, model.Forbidden("无权操作该组织的数据")
	}
	var sn model.Sensor
	if err := s.Store.DB.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", sensorID).First(&sn).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, model.FieldError("sensorId", "NOT_FOUND", "传感器不存在")
		}
		return 0, model.NewError(500, model.CodeInternal, "查询传感器失败")
	}
	if sn.EquipmentID == nil || *sn.EquipmentID != equipmentID {
		return 0, model.FieldError("sensorId", "EQUIPMENT_MISMATCH", "传感器与测点必须属于同一设备")
	}
	var bound int64
	q := s.Store.DB.WithContext(ctx).Model(&model.Point{}).
		Where("sensor_id = ? AND deleted_at IS NULL", sensorID)
	if excludePointID > 0 {
		q = q.Where("id <> ?", excludePointID)
	}
	if err := q.Count(&bound).Error; err != nil {
		return 0, model.NewError(500, model.CodeInternal, "校验传感器绑定失败")
	}
	if bound > 0 {
		return 0, &model.AppError{Status: 409, Code: model.CodeDuplicated, Message: "传感器已绑定其他有效测点", Details: map[string]any{"field": "sensorId"}}
	}
	var pv model.Parameter
	if err := s.Store.DB.WithContext(ctx).Where("param_code = ? AND deleted_at IS NULL", paramCode).First(&pv).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, model.FieldError("paramCode", "NOT_FOUND", "参数不存在")
		}
		return 0, model.NewError(500, model.CodeInternal, "查询参数失败")
	}
	return eq.OrgID, nil
}

func (s *Service) CreatePoint(ctx context.Context, p *auth.Principal, in model.PointCreate, m Meta) (model.Point, *model.AppError) {
	if strings.TrimSpace(in.PointCode) == "" {
		return model.Point{}, model.FieldError("pointCode", "REQUIRED", "测点编码不能为空")
	}
	if !pointCodePattern.MatchString(in.PointCode) {
		return model.Point{}, model.FieldError("pointCode", "PATTERN", "测点编码必须为 1-64 位字母、数字、下划线、点或短横线")
	}
	if strings.TrimSpace(in.Name) == "" {
		return model.Point{}, model.FieldError("name", "REQUIRED", "测点名称不能为空")
	}
	if in.Status != "" && !validEnum(in.Status, []string{model.StatusEnabled, model.StatusDisabled}) {
		return model.Point{}, model.FieldError("status", "ENUM", "测点状态不合法")
	}
	if aerr := validateSpeedHz(in.SpeedHz); aerr != nil {
		return model.Point{}, aerr
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.Point{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	eqID, aerr := pathID(in.EquipmentID)
	if aerr != nil {
		return model.Point{}, model.FieldError("equipmentId", "INVALID", "设备 ID 不合法")
	}
	snID, aerr := pathID(in.SensorID)
	if aerr != nil {
		return model.Point{}, model.FieldError("sensorId", "INVALID", "传感器 ID 不合法")
	}
	orgID, aerr := s.validatePointRefs(ctx, sc, eqID, snID, in.ParamCode, 0)
	if aerr != nil {
		return model.Point{}, aerr
	}
	var exists int64
	if err := s.Store.DB.WithContext(ctx).Model(&model.Point{}).
		Where("equipment_id = ? AND point_code = ? AND deleted_at IS NULL", eqID, in.PointCode).Count(&exists).Error; err != nil {
		return model.Point{}, model.NewError(500, model.CodeInternal, "校验测点编码失败")
	}
	if exists > 0 {
		return model.Point{}, model.Duplicated("pointCode", "同一设备下测点编码已存在")
	}
	status := in.Status
	if status == "" {
		status = model.StatusEnabled
	}
	pt := model.Point{
		EquipmentID: eqID, PointCode: in.PointCode, Name: in.Name, SensorID: snID,
		ParamCode: in.ParamCode, Unit: in.Unit, SpeedHz: in.SpeedHz, Status: status,
		Version: 1, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	if err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		if err := tx.Create(&pt).Error; err != nil {
			return err
		}
		m.Actor = p
		after := pointSnapshot(pt, nil)
		return writeAudit(tx, m, "POINT_CREATE", "point", pt.ID.String(), &orgID, nil, after)
	}); err != nil {
		if isDuplicate(err) {
			return model.Point{}, model.Duplicated("pointCode", "测点编码或传感器绑定已存在")
		}
		return model.Point{}, model.NewError(500, model.CodeInternal, "创建测点失败")
	}
	list := []model.Point{pt}
	_ = s.hydratePoints(ctx, list)
	return list[0], nil
}

func pointSnapshot(pt model.Point, thresholds []model.Threshold) map[string]any {
	out := map[string]any{
		"id": pt.ID, "equipmentId": pt.EquipmentID, "pointCode": pt.PointCode, "name": pt.Name,
		"sensorId": pt.SensorID, "paramCode": pt.ParamCode, "unit": pt.Unit, "speedHz": pt.SpeedHz,
		"status": pt.Status, "version": pt.Version, "deletedAt": pt.DeletedAt,
	}
	if thresholds != nil {
		out["thresholds"] = thresholds
	}
	return out
}

func (s *Service) UpdatePoint(ctx context.Context, p *auth.Principal, rawID string, in model.PointUpdate, m Meta) (model.Point, *model.AppError) {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return model.Point{}, aerr
	}
	if in.Version < 1 {
		return model.Point{}, model.FieldError("version", "MIN", "version 必须大于等于 1")
	}
	if aerr := validateSpeedHz(in.SpeedHz); aerr != nil {
		return model.Point{}, aerr
	}
	var current model.Point
	err := s.Store.DB.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&current).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Point{}, model.NotFound("测点不存在")
	}
	if err != nil {
		return model.Point{}, model.NewError(500, model.CodeInternal, "查询测点失败")
	}
	if aerr := s.checkPointScope(ctx, p, current); aerr != nil {
		return model.Point{}, aerr
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.Point{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	eqID := current.EquipmentID
	snID := current.SensorID
	code := current.PointCode
	paramCode := current.ParamCode
	if in.EquipmentID != nil {
		v, aerr := pathID(*in.EquipmentID)
		if aerr != nil {
			return model.Point{}, aerr
		}
		eqID = v
	}
	if in.SensorID != nil {
		v, aerr := pathID(*in.SensorID)
		if aerr != nil {
			return model.Point{}, aerr
		}
		snID = v
	}
	if in.PointCode != nil {
		if strings.TrimSpace(*in.PointCode) == "" || !pointCodePattern.MatchString(*in.PointCode) {
			return model.Point{}, model.FieldError("pointCode", "PATTERN", "测点编码必须为 1-64 位字母、数字、下划线、点或短横线")
		}
		code = *in.PointCode
	}
	if in.ParamCode != nil {
		paramCode = *in.ParamCode
	}
	orgID, aerr := s.validatePointRefs(ctx, sc, eqID, snID, paramCode, id)
	if aerr != nil {
		return model.Point{}, aerr
	}
	var dup int64
	if err := s.Store.DB.WithContext(ctx).Model(&model.Point{}).
		Where("equipment_id = ? AND point_code = ? AND deleted_at IS NULL AND id <> ?", eqID, code, id).
		Count(&dup).Error; err != nil {
		return model.Point{}, model.NewError(500, model.CodeInternal, "校验测点编码失败")
	}
	if dup > 0 {
		return model.Point{}, model.Duplicated("pointCode", "同一设备下测点编码已存在")
	}
	updates := map[string]any{
		"equipment_id": eqID, "sensor_id": snID, "point_code": code, "param_code": paramCode,
		"version": gorm.Expr("version + 1"), "updated_at": time.Now().UTC(),
	}
	if in.Name != nil {
		if strings.TrimSpace(*in.Name) == "" {
			return model.Point{}, model.FieldError("name", "REQUIRED", "测点名称不能为空")
		}
		updates["name"] = *in.Name
	}
	if in.Unit != nil {
		updates["unit"] = *in.Unit
	}
	if in.SpeedHz != nil {
		updates["speed_hz"] = *in.SpeedHz
	}
	if in.Status != nil {
		if !validEnum(*in.Status, []string{model.StatusEnabled, model.StatusDisabled}) {
			return model.Point{}, model.FieldError("status", "ENUM", "测点状态不合法")
		}
		updates["status"] = *in.Status
	}
	var updated model.Point
	err = s.Store.Tx(ctx, func(tx *gorm.DB) error {
		res := tx.Model(&model.Point{}).Where("id = ? AND version = ? AND deleted_at IS NULL", id, in.Version).Updates(updates)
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
		return writeAudit(tx, m, "POINT_UPDATE", "point", id.String(), &orgID, pointSnapshot(current, nil), pointSnapshot(updated, nil))
	})
	if err != nil {
		if errors.Is(err, errVersionConflict) {
			return model.Point{}, model.VersionConflict(current.Version, in.Version)
		}
		if isDuplicate(err) {
			return model.Point{}, model.Duplicated("pointCode", "测点编码或传感器绑定已存在")
		}
		return model.Point{}, model.NewError(500, model.CodeInternal, "更新测点失败")
	}
	list := []model.Point{updated}
	_ = s.hydratePoints(ctx, list)
	return list[0], nil
}

func (s *Service) DeletePoint(ctx context.Context, p *auth.Principal, rawID string, m Meta) *model.AppError {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return aerr
	}
	var current model.Point
	err := s.Store.DB.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&current).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.NotFound("测点不存在")
	}
	if err != nil {
		return model.NewError(500, model.CodeInternal, "查询测点失败")
	}
	if aerr := s.checkPointScope(ctx, p, current); aerr != nil {
		return aerr
	}
	var thresholds []model.Threshold
	if err := s.Store.DB.WithContext(ctx).Where("point_id = ?", id).Order("level asc").Find(&thresholds).Error; err != nil {
		return model.NewError(500, model.CodeInternal, "查询阈值失败")
	}
	now := time.Now().UTC()
	beforeRow := current
	if err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		if err := tx.Model(&model.Point{}).Where("id = ? AND deleted_at IS NULL", id).
			Updates(map[string]any{"deleted_at": now, "updated_at": now}).Error; err != nil {
			return err
		}
		if err := tx.Where("point_id = ?", id).Delete(&model.Threshold{}).Error; err != nil {
			return err
		}
		current.DeletedAt = &now
		before := pointSnapshot(beforeRow, thresholds)
		before["thresholds"] = thresholds
		after := pointSnapshot(current, thresholds)
		var orgID model.ID
		var eq model.Equipment
		if err := tx.Select("org_id").Where("id = ?", current.EquipmentID).First(&eq).Error; err == nil {
			orgID = eq.OrgID
		}
		m.Actor = p
		return writeAudit(tx, m, "POINT_DELETE", "point", id.String(), &orgID, before, after)
	}); err != nil {
		return model.NewError(500, model.CodeInternal, "删除测点失败")
	}
	return nil
}
