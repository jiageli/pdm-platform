package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

var levelOrder = []string{model.LevelWarning, model.LevelAlarm, model.LevelCritical, model.LevelStop}

var levelChinese = map[string]string{
	model.LevelWarning: "预警", model.LevelAlarm: "告警", model.LevelCritical: "严重", model.LevelStop: "停机",
}

func (s *Service) GetThresholds(ctx context.Context, p *auth.Principal, rawPointID string) (model.ThresholdSet, *model.AppError) {
	id, aerr := pathID(rawPointID)
	if aerr != nil {
		return model.ThresholdSet{}, aerr
	}
	var pt model.Point
	err := s.Store.DB.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&pt).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.ThresholdSet{}, model.NotFound("测点不存在")
	}
	if err != nil {
		return model.ThresholdSet{}, model.NewError(500, model.CodeInternal, "查询测点失败")
	}
	if aerr := s.checkPointScope(ctx, p, pt); aerr != nil {
		return model.ThresholdSet{}, aerr
	}
	var rows []model.Threshold
	if err := s.Store.DB.WithContext(ctx).Where("point_id = ?", id).Find(&rows).Error; err != nil {
		return model.ThresholdSet{}, model.NewError(500, model.CodeInternal, "查询阈值失败")
	}
	return thresholdSet(id, rows), nil
}

func thresholdSet(pointID model.ID, rows []model.Threshold) model.ThresholdSet {
	byLevel := map[string]model.Threshold{}
	version := 1
	var latest *time.Time
	for _, r := range rows {
		byLevel[r.Level] = r
		if r.Version > version {
			version = r.Version
		}
		t := r.UpdatedAt
		if latest == nil || t.After(*latest) {
			latest = &t
		}
	}
	levels := make([]model.Threshold, 0, 4)
	for _, l := range levelOrder {
		if r, ok := byLevel[l]; ok {
			levels = append(levels, r)
		}
	}
	out := model.ThresholdSet{PointID: pointID.String(), Version: version, Levels: levels}
	if latest != nil {
		s := latest.UTC().Format(time.RFC3339)
		out.UpdatedAt = &s
	}
	return out
}

func validateThresholdRequest(req *model.ThresholdUpdateRequest) *model.AppError {
	if req.Version < 1 {
		return model.FieldError("version", "MIN", "version 必须大于等于 1")
	}
	if len(req.Levels) != 4 {
		return &model.AppError{Status: 400, Code: model.CodeValidationFailed, Message: "每个测点必须恰好提交 4 级阈值", Details: map[string]any{"field": "levels", "rule": "EXACTLY_FOUR", "count": len(req.Levels)}}
	}
	byLevel := map[string]model.ThresholdInput{}
	direction := ""
	for i := range req.Levels {
		in := &req.Levels[i]
		if !validEnum(in.Level, levelOrder) {
			return &model.AppError{Status: 400, Code: model.CodeValidationFailed, Message: "阈值级别不合法", Details: map[string]any{"field": fmt.Sprintf("levels[%d].level", i), "rule": "ENUM"}}
		}
		if _, ok := byLevel[in.Level]; ok {
			return &model.AppError{Status: 400, Code: model.CodeValidationFailed, Message: "阈值级别重复", Details: map[string]any{"field": fmt.Sprintf("levels[%d].level", i), "rule": "DUPLICATED"}}
		}
		byLevel[in.Level] = *in
		if !validEnum(in.Direction, []string{model.DirectionHigh, model.DirectionLow, model.DirectionBoth}) {
			return &model.AppError{Status: 400, Code: model.CodeValidationFailed, Message: "阈值方向不合法", Details: map[string]any{"field": fmt.Sprintf("levels[%d].direction", i), "rule": "ENUM"}}
		}
		if direction == "" {
			direction = in.Direction
		} else if direction != in.Direction {
			return &model.AppError{Status: 400, Code: model.CodeValidationFailed, Message: "四级阈值方向必须一致", Details: map[string]any{"field": fmt.Sprintf("levels[%d].direction", i), "rule": "THRESHOLD_DIRECTION"}}
		}
		if !validEnum(in.Op, []string{model.OpGT, model.OpGE, model.OpLT, model.OpLE, model.OpOutside, model.OpInside}) {
			return &model.AppError{Status: 400, Code: model.CodeValidationFailed, Message: "比较符不合法", Details: map[string]any{"field": fmt.Sprintf("levels[%d].op", i), "rule": "ENUM"}}
		}
		if in.Value == nil {
			return &model.AppError{Status: 400, Code: model.CodeValidationFailed, Message: "阈值必须填写", Details: map[string]any{"field": fmt.Sprintf("levels[%d].value", i), "rule": "REQUIRED"}}
		}
		if in.DurationPoints == nil {
			defaultPoints := 3
			in.DurationPoints = &defaultPoints
		}
		if *in.DurationPoints < 1 || *in.DurationPoints > 60 {
			return &model.AppError{Status: 400, Code: model.CodeValidationFailed, Message: "持续点数必须在 1-60 之间", Details: map[string]any{"field": fmt.Sprintf("levels[%d].durationPoints", i), "rule": "RANGE"}}
		}
		if in.Direction == model.DirectionBoth {
			if in.ValueHigh == nil {
				return &model.AppError{Status: 400, Code: model.CodeValidationFailed, Message: "BOTH 方向必须填写 valueHigh", Details: map[string]any{"field": fmt.Sprintf("levels[%d].valueHigh", i), "rule": "REQUIRED"}}
			}
			if *in.Value >= *in.ValueHigh {
				return &model.AppError{Status: 400, Code: model.CodeValidationFailed, Message: "BOTH 方向下限必须小于上限", Details: map[string]any{"field": fmt.Sprintf("levels[%d].valueHigh", i), "rule": "THRESHOLD_RANGE"}}
			}
		}
	}
	for _, l := range levelOrder {
		if _, ok := byLevel[l]; !ok {
			return &model.AppError{Status: 400, Code: model.CodeValidationFailed, Message: "缺少阈值级别 " + l, Details: map[string]any{"field": "levels", "rule": "MISSING_LEVEL", "level": l}}
		}
	}
	// HIGH: warning < alarm < critical < stop. LOW: the inverse.
	for i := 1; i < len(levelOrder); i++ {
		prev := byLevel[levelOrder[i-1]]
		cur := byLevel[levelOrder[i]]
		switch direction {
		case model.DirectionHigh:
			if !(*prev.Value < *cur.Value) {
				return &model.AppError{Status: 400, Code: model.CodeValidationFailed,
					Message: fmt.Sprintf("%s阈值必须小于%s阈值", levelChinese[prev.Level], levelChinese[cur.Level]),
					Details: map[string]any{"field": fmt.Sprintf("levels[%d].value", i), "rule": "THRESHOLD_ORDER"}}
			}
		case model.DirectionLow:
			if !(*prev.Value > *cur.Value) {
				return &model.AppError{Status: 400, Code: model.CodeValidationFailed,
					Message: fmt.Sprintf("%s阈值必须大于%s阈值", levelChinese[prev.Level], levelChinese[cur.Level]),
					Details: map[string]any{"field": fmt.Sprintf("levels[%d].value", i), "rule": "THRESHOLD_ORDER"}}
			}
		case model.DirectionBoth:
			if !(*prev.Value > *cur.Value) {
				return &model.AppError{Status: 400, Code: model.CodeValidationFailed,
					Message: fmt.Sprintf("%s下限必须大于%s下限", levelChinese[prev.Level], levelChinese[cur.Level]),
					Details: map[string]any{"field": fmt.Sprintf("levels[%d].value", i), "rule": "THRESHOLD_ORDER"}}
			}
			if !(*prev.ValueHigh < *cur.ValueHigh) {
				return &model.AppError{Status: 400, Code: model.CodeValidationFailed,
					Message: fmt.Sprintf("%s上限必须小于%s上限", levelChinese[prev.Level], levelChinese[cur.Level]),
					Details: map[string]any{"field": fmt.Sprintf("levels[%d].valueHigh", i), "rule": "THRESHOLD_ORDER"}}
			}
		}
	}
	return nil
}

func (s *Service) UpdateThresholds(ctx context.Context, p *auth.Principal, rawPointID string, req model.ThresholdUpdateRequest, m Meta) (model.ThresholdSet, *model.AppError) {
	if aerr := validateThresholdRequest(&req); aerr != nil {
		return model.ThresholdSet{}, aerr
	}
	id, aerr := pathID(rawPointID)
	if aerr != nil {
		return model.ThresholdSet{}, aerr
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.ThresholdSet{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	var rows []model.Threshold
	err = s.Store.Tx(ctx, func(tx *gorm.DB) error {
		// Mandatory: the row lock used by threshold writes must filter
		// deleted_at IS NULL. A soft-deleted point can therefore never have
		// thresholds written back (requirement §5.5, A-30).
		pt, err := s.lockPoint(tx, id)
		if err != nil {
			return err
		}
		var eq model.Equipment
		if err := tx.Select("org_id").Where("id = ? AND deleted_at IS NULL", pt.EquipmentID).First(&eq).Error; err != nil {
			return err
		}
		if !sc.Contains(eq.OrgID) {
			return model.Forbidden("无权访问该组织的数据")
		}
		// Lock order: points -> thresholds. The point lock already serialises
		// every threshold writer/point deleter for this point.
		var existing []model.Threshold
		q := s.lockQuery(tx).Where("point_id = ?", id).Order("level asc")
		if err := q.Find(&existing).Error; err != nil {
			return err
		}
		before := thresholdSet(id, existing)
		if req.Version != before.Version {
			return &thresholdConflict{current: before.Version}
		}
		newVersion := before.Version + 1
		batch := make([]model.Threshold, 0, 4)
		for _, in := range req.Levels {
			enabled := true
			if in.Enabled != nil {
				enabled = *in.Enabled
			}
			batch = append(batch, model.Threshold{
				PointID: id, Level: in.Level, Direction: in.Direction, Op: in.Op,
				Value: *in.Value, ValueHigh: in.ValueHigh, DurationPoints: *in.DurationPoints,
				Enabled: enabled, Version: newVersion, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
			})
		}
		if err := tx.Where("point_id = ?", id).Delete(&model.Threshold{}).Error; err != nil {
			return err
		}
		if err := tx.Create(&batch).Error; err != nil {
			return err
		}
		rows = batch
		m.Actor = p
		after := thresholdSet(id, rows)
		return writeAudit(tx, m, "THRESHOLD_UPDATE", "threshold", id.String(), &eq.OrgID, before, after)
	})
	if err != nil {
		var conflict *thresholdConflict
		if errors.As(err, &conflict) {
			return model.ThresholdSet{}, model.VersionConflict(conflict.current, req.Version)
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.ThresholdSet{}, model.NotFound("测点不存在")
		}
		var ae *model.AppError
		if errors.As(err, &ae) {
			return model.ThresholdSet{}, ae
		}
		return model.ThresholdSet{}, model.NewError(500, model.CodeInternal, "更新阈值失败")
	}
	return thresholdSet(id, rows), nil
}

type thresholdConflict struct{ current int }

func (e *thresholdConflict) Error() string { return "threshold version conflict" }
