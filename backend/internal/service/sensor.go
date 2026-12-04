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

func normalizeParamCodes(codes []string) ([]string, *model.AppError) {
	seen := map[string]bool{}
	uniq := make([]string, 0, len(codes))
	for _, c := range codes {
		if strings.TrimSpace(c) == "" {
			return nil, model.FieldError("paramCodes", "REQUIRED", "参数编码不能为空")
		}
		if seen[c] {
			return nil, model.FieldError("paramCodes", "DUPLICATED", "参数编码重复")
		}
		seen[c] = true
		uniq = append(uniq, c)
	}
	if len(uniq) < 1 || len(uniq) > 20 {
		return nil, model.FieldError("paramCodes", "RANGE", "参数必须选择 1-20 个")
	}
	return uniq, nil
}

func (s *Service) CreateSensor(ctx context.Context, p *auth.Principal, in model.SensorCreate, m Meta) (model.Sensor, *model.AppError) {
	if aerr := validateSensor(&in); aerr != nil {
		return model.Sensor{}, aerr
	}
	codes, aerr := normalizeParamCodes(in.ParamCodes)
	if aerr != nil {
		return model.Sensor{}, aerr
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.Sensor{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	var requestedEq *model.ID
	if in.EquipmentID != nil && *in.EquipmentID != "" {
		id, aerr := pathID(*in.EquipmentID)
		if aerr != nil {
			return model.Sensor{}, model.FieldError("equipmentId", "INVALID", "设备 ID 不合法")
		}
		requestedEq = &id
	}
	status := in.Status
	if status == "" {
		status = model.StatusEnabled
	}
	var created model.Sensor
	err = s.Store.Tx(ctx, func(tx *gorm.DB) error {
		// Fixed lock order: equipments -> parameters -> sensors. Only rows
		// that still exist (deleted_at IS NULL) count as effective parents.
		var orgID *model.ID
		if requestedEq != nil {
			eqRows, err := s.lockEquipments(tx, []model.ID{*requestedEq})
			if err != nil {
				return err
			}
			if len(eqRows) != 1 {
				return model.FieldError("equipmentId", "NOT_FOUND", "设备不存在")
			}
			if !sc.Contains(eqRows[0].OrgID) {
				return model.Forbidden("无权操作该组织的数据")
			}
			org := eqRows[0].OrgID
			orgID = &org
		} else if !p.IsAdmin() {
			// An unbound sensor created by a non-admin belongs to that user's
			// organization. Only ADMIN may create rows without an owner.
			ownOrg := p.OrgID
			orgID = &ownOrg
		}
		paramRows, err := s.lockParameters(tx, codes)
		if err != nil {
			return err
		}
		if len(paramRows) != len(codes) {
			return model.FieldError("paramCodes", "NOT_FOUND", "包含不存在的参数编码")
		}
		var exists int64
		if err := tx.Model(&model.Sensor{}).Where("sensor_sn = ?", in.SensorSN).Count(&exists).Error; err != nil {
			return err
		}
		if exists > 0 {
			return model.Duplicated("sensorSn", "传感器编号已存在")
		}
		created = model.Sensor{
			SensorSN: in.SensorSN, Type: in.Type, Manufacturer: in.Manufacturer, Model: in.Model,
			EquipmentID: requestedEq, OrgID: orgID, InstallPosition: in.InstallPosition, Status: status, Version: 1,
			CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
		}
		if err := tx.Create(&created).Error; err != nil {
			return err
		}
		for _, code := range codes {
			if err := tx.Create(&model.SensorParam{SensorID: created.ID, ParamCode: code}).Error; err != nil {
				return err
			}
		}
		m.Actor = p
		after := sensorSnapshot(created, codes)
		return writeAudit(tx, m, "SENSOR_CREATE", "sensor", created.ID.String(), created.OrgID, nil, after)
	})
	if err != nil {
		var ae *model.AppError
		if errors.As(err, &ae) {
			return model.Sensor{}, ae
		}
		if isDuplicate(err) {
			return model.Sensor{}, model.Duplicated("sensorSn", "传感器编号已存在")
		}
		return model.Sensor{}, model.NewError(500, model.CodeInternal, "创建传感器失败")
	}
	list := []model.Sensor{created}
	_ = s.hydrateSensors(ctx, list)
	return list[0], nil
}

func sensorSnapshot(sn model.Sensor, codes []string) map[string]any {
	return map[string]any{
		"id": sn.ID, "sensorSn": sn.SensorSN, "type": sn.Type, "manufacturer": sn.Manufacturer,
		"model": sn.Model, "equipmentId": sn.EquipmentID, "orgId": sn.OrgID,
		"installPosition": sn.InstallPosition, "status": sn.Status, "version": sn.Version, "paramCodes": codes,
	}
}

func sensorParamCodesTx(tx *gorm.DB, sensorID model.ID) ([]string, error) {
	var codes []string
	err := tx.Model(&model.SensorParam{}).
		Where("sensor_id = ?", sensorID).Order("param_code asc").Pluck("param_code", &codes).Error
	if codes == nil {
		codes = []string{}
	}
	return codes, err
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
	var requestedEq *model.ID
	if in.EquipmentID != nil && *in.EquipmentID != "" {
		v, aerr := pathID(*in.EquipmentID)
		if aerr != nil {
			return model.Sensor{}, model.FieldError("equipmentId", "INVALID", "设备 ID 不合法")
		}
		requestedEq = &v
	}
	var nextCodes []string
	if in.ParamCodes != nil {
		normalized, aerr := normalizeParamCodes(*in.ParamCodes)
		if aerr != nil {
			return model.Sensor{}, aerr
		}
		nextCodes = normalized
	}
	var updated model.Sensor
	err = s.Store.Tx(ctx, func(tx *gorm.DB) error {
		// Read the current row without locking only to learn which parent rows
		// must be locked; the authoritative row is re-read FOR UPDATE below.
		var snapshot model.Sensor
		if err := tx.Where("id = ? AND deleted_at IS NULL", id).First(&snapshot).Error; err != nil {
			return err
		}
		if !sensorInScope(snapshot, sc) {
			return model.Forbidden("无权访问该组织的数据")
		}
		eqIDs := make([]model.ID, 0, 2)
		if snapshot.EquipmentID != nil {
			eqIDs = append(eqIDs, *snapshot.EquipmentID)
		}
		if requestedEq != nil {
			eqIDs = append(eqIDs, *requestedEq)
		}
		eqRows, err := s.lockEquipments(tx, eqIDs)
		if err != nil {
			return err
		}
		eqByID := make(map[model.ID]model.Equipment, len(eqRows))
		for _, row := range eqRows {
			eqByID[row.ID] = row
		}
		if requestedEq != nil {
			eq, ok := eqByID[*requestedEq]
			if !ok {
				return model.FieldError("equipmentId", "NOT_FOUND", "设备不存在")
			}
			if !sc.Contains(eq.OrgID) {
				return model.Forbidden("无权操作该组织的数据")
			}
		}
		if len(nextCodes) > 0 {
			params, err := s.lockParameters(tx, nextCodes)
			if err != nil {
				return err
			}
			if len(params) != len(nextCodes) {
				return model.FieldError("paramCodes", "NOT_FOUND", "包含不存在的参数编码")
			}
		}
		// Lock order: equipments -> parameters -> sensors. The lock predicate
		// filters deleted_at IS NULL, so a soft-deleted sensor is never updated.
		sensorRows, err := s.lockSensors(tx, []model.ID{id})
		if err != nil {
			return err
		}
		if len(sensorRows) != 1 {
			return gorm.ErrRecordNotFound
		}
		current := sensorRows[0]
		if !sensorInScope(current, sc) {
			return model.Forbidden("无权访问该组织的数据")
		}
		if current.Version != in.Version {
			return &sensorVersionConflict{current: current.Version}
		}
		currentCodes, err := sensorParamCodesTx(tx, id)
		if err != nil {
			return err
		}
		equipmentChanged := false
		if in.EquipmentID != nil {
			if requestedEq == nil {
				equipmentChanged = current.EquipmentID != nil
			} else {
				equipmentChanged = current.EquipmentID == nil || *current.EquipmentID != *requestedEq
			}
		}
		if equipmentChanged {
			// A sensor bound to an active point cannot be re-parented: the
			// point would then point at a sensor of another device.
			var bound []model.Point
			if err := tx.Where("sensor_id = ? AND deleted_at IS NULL", id).Find(&bound).Error; err != nil {
				return err
			}
			if len(bound) > 0 {
				refs := make([]model.Reference, 0, len(bound))
				for _, pt := range bound {
					refs = append(refs, model.Reference{Type: "point", ID: pt.ID.String(), Code: pt.PointCode})
				}
				return model.Referenced("传感器仍被测点绑定，不能变更所属设备", refs)
			}
		}
		updates := map[string]any{"version": gorm.Expr("version + 1"), "updated_at": time.Now().UTC()}
		if in.Type != nil {
			if strings.TrimSpace(*in.Type) == "" {
				return model.FieldError("type", "REQUIRED", "传感器类型不能为空")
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
			if requestedEq == nil {
				// Unbinding keeps the existing owner, so the sensor does not
				// fall back into a globally visible pool.
				updates["equipment_id"] = nil
			} else {
				updates["equipment_id"] = *requestedEq
				updates["org_id"] = eqByID[*requestedEq].OrgID
			}
		}
		if in.InstallPosition != nil {
			updates["install_position"] = *in.InstallPosition
		}
		if in.Status != nil {
			if !validEnum(*in.Status, []string{model.StatusEnabled, model.StatusDisabled}) {
				return model.FieldError("status", "ENUM", "传感器状态不合法")
			}
			updates["status"] = *in.Status
		}
		res := tx.Model(&model.Sensor{}).Where("id = ? AND version = ? AND deleted_at IS NULL", id, in.Version).Updates(updates)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return &sensorVersionConflict{current: current.Version}
		}
		if in.ParamCodes != nil {
			if err := tx.Where("sensor_id = ?", id).Delete(&model.SensorParam{}).Error; err != nil {
				return err
			}
			for _, code := range nextCodes {
				if err := tx.Create(&model.SensorParam{SensorID: id, ParamCode: code}).Error; err != nil {
					return err
				}
			}
		}
		if err := tx.Where("id = ?", id).First(&updated).Error; err != nil {
			return err
		}
		afterCodes := nextCodes
		if afterCodes == nil {
			rows, err := sensorParamCodesTx(tx, id)
			if err != nil {
				return err
			}
			afterCodes = rows
		}
		m.Actor = p
		return writeAudit(tx, m, "SENSOR_UPDATE", "sensor", id.String(), updated.OrgID,
			sensorSnapshot(current, currentCodes), sensorSnapshot(updated, afterCodes))
	})
	if err != nil {
		var ae *model.AppError
		if errors.As(err, &ae) {
			return model.Sensor{}, ae
		}
		var conflict *sensorVersionConflict
		if errors.As(err, &conflict) {
			return model.Sensor{}, model.VersionConflict(conflict.current, in.Version)
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.Sensor{}, model.NotFound("传感器不存在")
		}
		return model.Sensor{}, model.NewError(500, model.CodeInternal, "更新传感器失败")
	}
	list := []model.Sensor{updated}
	_ = s.hydrateSensors(ctx, list)
	return list[0], nil
}

type sensorVersionConflict struct{ current int }

func (e *sensorVersionConflict) Error() string { return "sensor version conflict" }

func (s *Service) DeleteSensor(ctx context.Context, p *auth.Principal, rawID string, m Meta) *model.AppError {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return aerr
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	var current model.Sensor
	err = s.Store.Tx(ctx, func(tx *gorm.DB) error {
		// Lock the sensor row first (deleted_at IS NULL). A concurrent point
		// creation locks the same row, so the reference check and soft delete
		// cannot race with a new binding.
		rows, err := s.lockSensors(tx, []model.ID{id})
		if err != nil {
			return err
		}
		if len(rows) != 1 {
			return gorm.ErrRecordNotFound
		}
		current = rows[0]
		if !sensorInScope(current, sc) {
			return model.Forbidden("无权访问该组织的数据")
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
		codes, err := sensorParamCodesTx(tx, id)
		if err != nil {
			return err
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
