package service

import (
	"context"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

func (s *Service) StatsOverview(ctx context.Context, p *auth.Principal) (model.StatsOverview, *model.AppError) {
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.StatsOverview{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	db := s.Store.DB.WithContext(ctx)
	var out model.StatsOverview
	if err := db.Model(&model.Parameter{}).Where("deleted_at IS NULL").Count(&out.ParameterTotal).Error; err != nil {
		return out, model.NewError(500, model.CodeInternal, "统计参数失败")
	}
	eqQ := db.Model(&model.Equipment{}).Where("deleted_at IS NULL")
	eqQ = s.applyEquipmentScope(eqQ, sc, "org_id")
	if err := eqQ.Count(&out.EquipmentTotal).Error; err != nil {
		return out, model.NewError(500, model.CodeInternal, "统计设备失败")
	}
	modelQ := db.Model(&model.Equipment{}).Where("deleted_at IS NULL AND model <> ''")
	modelQ = s.applyEquipmentScope(modelQ, sc, "org_id")
	if err := modelQ.Distinct("model").Count(&out.ModelTotal).Error; err != nil {
		return out, model.NewError(500, model.CodeInternal, "统计型号失败")
	}
	sensorQ := db.Model(&model.Sensor{}).
		Where("deleted_at IS NULL AND id IN (?)", db.Model(&model.Point{}).Select("sensor_id").Where("deleted_at IS NULL"))
	if !sc.All {
		sensorQ = sensorQ.Where("equipment_id IN (?)", db.Model(&model.Equipment{}).Select("id").Where("deleted_at IS NULL AND org_id IN ?", sc.OrgIDs))
	}
	var configured int64
	if err := sensorQ.Distinct("id").Count(&configured).Error; err != nil {
		return out, model.NewError(500, model.CodeInternal, "统计传感器失败")
	}
	out.ConfiguredSensors = int(configured)
	return out, nil
}
