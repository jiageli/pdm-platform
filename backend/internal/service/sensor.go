package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

type SensorFilter struct {
	EquipmentID string
	Type        string
	Keyword     string
	Page        int
	Size        int
}

func (s *Service) ListSensors(ctx context.Context, p *auth.Principal, f SensorFilter) (model.Page[model.Sensor], *model.AppError) {
	page, size, aerr := pagination(f.Page, f.Size)
	if aerr != nil {
		return model.Page[model.Sensor]{}, aerr
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.Page[model.Sensor]{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	q := s.Store.DB.WithContext(ctx).Model(&model.Sensor{}).Where("deleted_at IS NULL")
	q = applySensorScope(q, sc)
	if f.EquipmentID != "" {
		eid, err := model.ParseID(f.EquipmentID)
		if err != nil {
			return model.Page[model.Sensor]{}, model.FieldError("equipmentId", "INVALID", "equipmentId 不合法")
		}
		q = q.Where("equipment_id = ?", eid)
	}
	if f.Type != "" {
		q = q.Where("type = ?", f.Type)
	}
	if f.Keyword != "" {
		kw := "%" + f.Keyword + "%"
		q = q.Where("(sensor_sn LIKE ? OR model LIKE ? OR manufacturer LIKE ?)", kw, kw, kw)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return model.Page[model.Sensor]{}, model.NewError(500, model.CodeInternal, "查询传感器失败")
	}
	var items []model.Sensor
	if err := q.Order("created_at desc").Offset((page - 1) * size).Limit(size).Find(&items).Error; err != nil {
		return model.Page[model.Sensor]{}, model.NewError(500, model.CodeInternal, "查询传感器失败")
	}
	if err := s.hydrateSensors(ctx, items); err != nil {
		return model.Page[model.Sensor]{}, model.NewError(500, model.CodeInternal, "读取传感器关联失败")
	}
	return model.Page[model.Sensor]{Items: items, Total: total, Page: page, Size: size}, nil
}

// applySensorScope always constrains sensor queries with the org ownership
// column. Unbound sensors are not a shared global pool: they belong to the
// creator's organization (NULL only for ADMIN-created global rows), so the
// previous "equipment_id IS NULL means visible to everyone" bypass is gone.
func applySensorScope(q *gorm.DB, sc Scope) *gorm.DB {
	if sc.All {
		return q
	}
	if len(sc.OrgIDs) == 0 {
		return q.Where("1 = 0")
	}
	return q.Where("org_id IN ?", sc.OrgIDs)
}

func (s *Service) sensorExists(ctx context.Context, id model.ID) (bool, error) {
	var count int64
	err := s.Store.DB.WithContext(ctx).Model(&model.Sensor{}).
		Where("id = ? AND deleted_at IS NULL", id).Count(&count).Error
	return count > 0, err
}

// sensorScopeMiss converts a scope-filtered miss into 403 when the row exists
// but is outside the caller's data range, and 404 when it truly does not exist.
func (s *Service) sensorScopeMiss(ctx context.Context, id model.ID) *model.AppError {
	exists, err := s.sensorExists(ctx, id)
	if err != nil {
		return model.NewError(500, model.CodeInternal, "查询传感器失败")
	}
	if exists {
		return model.Forbidden("无权访问该组织的数据")
	}
	return model.NotFound("传感器不存在")
}

func (s *Service) hydrateSensors(ctx context.Context, items []model.Sensor) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]model.ID, 0, len(items))
	eqIDs := make([]model.ID, 0, len(items))
	for _, sn := range items {
		ids = append(ids, sn.ID)
		if sn.EquipmentID != nil {
			eqIDs = append(eqIDs, *sn.EquipmentID)
		}
	}
	var params []model.SensorParam
	if err := s.Store.DB.WithContext(ctx).Where("sensor_id IN ?", ids).Order("param_code asc").Find(&params).Error; err != nil {
		return err
	}
	bySensor := map[model.ID][]string{}
	for _, sp := range params {
		bySensor[sp.SensorID] = append(bySensor[sp.SensorID], sp.ParamCode)
	}
	names := map[model.ID]string{}
	if len(eqIDs) > 0 {
		var eqs []model.Equipment
		if err := s.Store.DB.WithContext(ctx).Where("id IN ?", eqIDs).Find(&eqs).Error; err != nil {
			return err
		}
		for _, e := range eqs {
			names[e.ID] = e.Name
		}
	}
	for i := range items {
		items[i].ParamCodes = bySensor[items[i].ID]
		if items[i].ParamCodes == nil {
			items[i].ParamCodes = []string{}
		}
		if items[i].EquipmentID != nil {
			items[i].EquipmentCount = 1
			items[i].EquipmentName = names[*items[i].EquipmentID]
		} else {
			items[i].EquipmentCount = 0
		}
	}
	return nil
}

func (s *Service) GetSensor(ctx context.Context, p *auth.Principal, rawID string) (model.Sensor, *model.AppError) {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return model.Sensor{}, aerr
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.Sensor{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	var sn model.Sensor
	q := s.Store.DB.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id)
	q = applySensorScope(q, sc)
	err = q.First(&sn).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Sensor{}, s.sensorScopeMiss(ctx, id)
	}
	if err != nil {
		return model.Sensor{}, model.NewError(500, model.CodeInternal, "查询传感器失败")
	}
	list := []model.Sensor{sn}
	if err := s.hydrateSensors(ctx, list); err != nil {
		return model.Sensor{}, model.NewError(500, model.CodeInternal, "读取传感器关联失败")
	}
	return list[0], nil
}

func validateSensor(in *model.SensorCreate) *model.AppError {
	if strings.TrimSpace(in.SensorSN) == "" {
		return model.FieldError("sensorSn", "REQUIRED", "传感器编号不能为空")
	}
	if len(in.ParamCodes) < 1 || len(in.ParamCodes) > 20 {
		return model.FieldError("paramCodes", "RANGE", "参数必须选择 1-20 个")
	}
	if strings.TrimSpace(in.Type) == "" {
		return model.FieldError("type", "REQUIRED", "传感器类型不能为空")
	}
	if in.Status != "" && !validEnum(in.Status, []string{model.StatusEnabled, model.StatusDisabled}) {
		return model.FieldError("status", "ENUM", "传感器状态不合法")
	}
	return nil
}

func (s *Service) validateSensorParams(ctx context.Context, codes []string) ([]string, *model.AppError) {
	seen := map[string]bool{}
	uniq := make([]string, 0, len(codes))
	for _, c := range codes {
		if c == "" {
			return nil, model.FieldError("paramCodes", "REQUIRED", "参数编码不能为空")
		}
		if seen[c] {
			return nil, model.FieldError("paramCodes", "DUPLICATED", "参数编码重复")
		}
		seen[c] = true
		uniq = append(uniq, c)
	}
	var count int64
	if err := s.Store.DB.WithContext(ctx).Model(&model.Parameter{}).Where("param_code IN ? AND deleted_at IS NULL", uniq).Count(&count).Error; err != nil {
		return nil, model.NewError(500, model.CodeInternal, "校验参数失败")
	}
	if int(count) != len(uniq) {
		return nil, model.FieldError("paramCodes", "NOT_FOUND", "包含不存在的参数编码")
	}
	return uniq, nil
}

func (s *Service) resolveEquipment(ctx context.Context, sc Scope, raw string) (model.ID, model.ID, *model.AppError) {
	id, err := model.ParseID(raw)
	if err != nil {
		return 0, 0, model.FieldError("equipmentId", "INVALID", "设备 ID 不合法")
	}
	var e model.Equipment
	if err := s.Store.DB.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&e).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, 0, model.FieldError("equipmentId", "NOT_FOUND", "设备不存在")
		}
		return 0, 0, model.NewError(500, model.CodeInternal, "查询设备失败")
	}
	if !sc.Contains(e.OrgID) {
		return 0, 0, model.Forbidden("无权操作该组织的数据")
	}
	return id, e.OrgID, nil
}

func (s *Service) CreateSensor(ctx context.Context, p *auth.Principal, in model.SensorCreate, m Meta) (model.Sensor, *model.AppError) {
	if aerr := validateSensor(&in); aerr != nil {
		return model.Sensor{}, aerr
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.Sensor{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	codes, aerr := s.validateSensorParams(ctx, in.ParamCodes)
	if aerr != nil {
		return model.Sensor{}, aerr
	}
	var eqID *model.ID
	var orgID *model.ID
	if in.EquipmentID != nil && *in.EquipmentID != "" {
		id, eqOrg, aerr := s.resolveEquipment(ctx, sc, *in.EquipmentID)
		if aerr != nil {
			return model.Sensor{}, aerr
		}
		eqID = &id
		orgID = &eqOrg
	} else if !p.IsAdmin() {
		// An unbound sensor created by a non-admin belongs to that user's
		// organization. Only ADMIN may create rows without an owner, which form
		// the ADMIN-only global pool.
		ownOrg := p.OrgID
		orgID = &ownOrg
	}
	var exists int64
	if err := s.Store.DB.WithContext(ctx).Model(&model.Sensor{}).Where("sensor_sn = ?", in.SensorSN).Count(&exists).Error; err != nil {
		return model.Sensor{}, model.NewError(500, model.CodeInternal, "校验传感器编号失败")
	}
	if exists > 0 {
		return model.Sensor{}, model.Duplicated("sensorSn", "传感器编号已存在")
	}
	status := in.Status
	if status == "" {
		status = model.StatusEnabled
	}
	sn := model.Sensor{
		SensorSN: in.SensorSN, Type: in.Type, Manufacturer: in.Manufacturer, Model: in.Model,
		EquipmentID: eqID, OrgID: orgID, InstallPosition: in.InstallPosition, Status: status, Version: 1,
		CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	if err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		if err := tx.Create(&sn).Error; err != nil {
			return err
		}
		for _, code := range codes {
			if err := tx.Create(&model.SensorParam{SensorID: sn.ID, ParamCode: code}).Error; err != nil {
				return err
			}
		}
		m.Actor = p
		after := sensorSnapshot(sn, codes)
		return writeAudit(tx, m, "SENSOR_CREATE", "sensor", sn.ID.String(), sn.OrgID, nil, after)
	}); err != nil {
		if isDuplicate(err) {
			return model.Sensor{}, model.Duplicated("sensorSn", "传感器编号已存在")
		}
		return model.Sensor{}, model.NewError(500, model.CodeInternal, "创建传感器失败")
	}
	list := []model.Sensor{sn}
	_ = s.hydrateSensors(ctx, list)
	return list[0], nil
}

func (s *Service) sensorParamCodes(ctx context.Context, sensorID model.ID) ([]string, error) {
	var codes []string
	err := s.Store.DB.WithContext(ctx).Model(&model.SensorParam{}).
		Where("sensor_id = ?", sensorID).Order("param_code asc").Pluck("param_code", &codes).Error
	if codes == nil {
		codes = []string{}
	}
	return codes, err
}

func sensorSnapshot(sn model.Sensor, codes []string) map[string]any {
	return map[string]any{
		"id": sn.ID, "sensorSn": sn.SensorSN, "type": sn.Type, "manufacturer": sn.Manufacturer,
		"model": sn.Model, "equipmentId": sn.EquipmentID, "orgId": sn.OrgID,
		"installPosition": sn.InstallPosition, "status": sn.Status, "version": sn.Version, "paramCodes": codes,
	}
}

func (s *Service) UpdateSensor(ctx context.Context, p *auth.Principal, rawID string, in model.SensorUpdate, m Meta) (model.Sensor, *model.AppError) {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return model.Sensor{}, aerr
	}
	if in.Version < 1 {
		return model.Sensor{}, model.FieldError("version", "MIN", "version 必须大于等于 1")
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.Sensor{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	var current model.Sensor
	q := s.Store.DB.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id)
	q = applySensorScope(q, sc)
	err = q.First(&current).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Sensor{}, s.sensorScopeMiss(ctx, id)
	}
	if err != nil {
		return model.Sensor{}, model.NewError(500, model.CodeInternal, "查询传感器失败")
	}
	updates := map[string]any{"version": gorm.Expr("version + 1"), "updated_at": time.Now().UTC()}
	if in.Type != nil {
		if strings.TrimSpace(*in.Type) == "" {
			return model.Sensor{}, model.FieldError("type", "REQUIRED", "传感器类型不能为空")
		}
		updates["type"] = *in.Type
	}
	if in.Manufacturer != nil {
		updates["manufacturer"] = *in.Manufacturer
	}
	if in.Model != nil {
		updates["model"] = *in.Model
	}
	if in.EquipmentID != nil {
		if *in.EquipmentID == "" {
			// Unbinding keeps the existing owner, so the sensor does not fall
			// back into a globally visible pool.
			updates["equipment_id"] = nil
		} else {
			eqID, eqOrg, aerr := s.resolveEquipment(ctx, sc, *in.EquipmentID)
			if aerr != nil {
				return model.Sensor{}, aerr
			}
			updates["equipment_id"] = eqID
			updates["org_id"] = eqOrg
		}
	}
	if in.InstallPosition != nil {
		updates["install_position"] = *in.InstallPosition
	}
	if in.Status != nil {
		if !validEnum(*in.Status, []string{model.StatusEnabled, model.StatusDisabled}) {
			return model.Sensor{}, model.FieldError("status", "ENUM", "传感器状态不合法")
		}
		updates["status"] = *in.Status
	}
	currentCodes, err := s.sensorParamCodes(ctx, id)
	if err != nil {
		return model.Sensor{}, model.NewError(500, model.CodeInternal, "读取传感器参数失败")
	}
	var codes []string
	if in.ParamCodes != nil {
		if len(*in.ParamCodes) < 1 || len(*in.ParamCodes) > 20 {
			return model.Sensor{}, model.FieldError("paramCodes", "RANGE", "参数必须选择 1-20 个")
		}
		validated, aerr := s.validateSensorParams(ctx, *in.ParamCodes)
		if aerr != nil {
			return model.Sensor{}, aerr
		}
		codes = validated
	}
	var updated model.Sensor
	err = s.Store.Tx(ctx, func(tx *gorm.DB) error {
		uq := tx.Model(&model.Sensor{}).Where("id = ? AND version = ? AND deleted_at IS NULL", id, in.Version)
		uq = applySensorScope(uq, sc)
		res := uq.Updates(updates)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return errVersionConflict
		}
		if in.ParamCodes != nil {
			if err := tx.Where("sensor_id = ?", id).Delete(&model.SensorParam{}).Error; err != nil {
				return err
			}
			for _, code := range codes {
				if err := tx.Create(&model.SensorParam{SensorID: id, ParamCode: code}).Error; err != nil {
					return err
				}
			}
		}
		if err := tx.Where("id = ?", id).First(&updated).Error; err != nil {
			return err
		}
		if codes == nil {
			var rows []model.SensorParam
			if err := tx.Where("sensor_id = ?", id).Find(&rows).Error; err != nil {
				return err
			}
			for _, r := range rows {
				codes = append(codes, r.ParamCode)
			}
		}
		m.Actor = p
		return writeAudit(tx, m, "SENSOR_UPDATE", "sensor", id.String(), updated.OrgID, sensorSnapshot(current, currentCodes), sensorSnapshot(updated, codes))
	})
	if err != nil {
		if errors.Is(err, errVersionConflict) {
			return model.Sensor{}, model.VersionConflict(current.Version, in.Version)
		}
		return model.Sensor{}, model.NewError(500, model.CodeInternal, "更新传感器失败")
	}
	list := []model.Sensor{updated}
	_ = s.hydrateSensors(ctx, list)
	return list[0], nil
}

func (s *Service) DeleteSensor(ctx context.Context, p *auth.Principal, rawID string, m Meta) *model.AppError {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return aerr
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	codes, err := s.sensorParamCodes(ctx, id)
	if err != nil {
		return model.NewError(500, model.CodeInternal, "读取传感器参数失败")
	}
	var current model.Sensor
	err = s.Store.Tx(ctx, func(tx *gorm.DB) error {
		q := tx.Where("id = ? AND deleted_at IS NULL", id)
		q = applySensorScope(q, sc)
		if s.Store.IsMySQL() {
			q = q.Clauses(clause.Locking{Strength: "UPDATE"})
		}
		if err := q.First(&current).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				var count int64
				if cerr := tx.Model(&model.Sensor{}).Where("id = ? AND deleted_at IS NULL", id).Count(&count).Error; cerr != nil {
					return cerr
				}
				if count > 0 {
					return model.Forbidden("无权访问该组织的数据")
				}
			}
			return err
		}
		var points []model.Point
		if err := tx.Where("sensor_id = ? AND deleted_at IS NULL", id).Limit(20).Find(&points).Error; err != nil {
			return err
		}
		if len(points) > 0 {
			refs := make([]model.Reference, 0, len(points))
			for _, pt := range points {
				refs = append(refs, model.Reference{Type: "point", ID: pt.ID.String(), Code: pt.PointCode})
			}
			return model.Referenced("传感器仍被测点绑定，禁止删除", refs)
		}
		now := time.Now().UTC()
		before := current
		res := tx.Model(&model.Sensor{}).Where("id = ? AND deleted_at IS NULL", id).
			Updates(map[string]any{"deleted_at": now, "updated_at": now})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		current.DeletedAt = &now
		m.Actor = p
		return writeAudit(tx, m, "SENSOR_DELETE", "sensor", id.String(), current.OrgID, sensorSnapshot(before, codes), sensorSnapshot(current, codes))
	})
	if err != nil {
		var ae *model.AppError
		if errors.As(err, &ae) {
			return ae
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.NotFound("传感器不存在")
		}
		return model.NewError(500, model.CodeInternal, "删除传感器失败")
	}
	return nil
}
