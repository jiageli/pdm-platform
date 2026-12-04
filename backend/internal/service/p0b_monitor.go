package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
	"github.com/jiageli/pdm-platform/backend/internal/monitor"
	"github.com/jiageli/pdm-platform/backend/internal/service/health"
)

type MonitorFilter struct {
	Keyword    string
	Online     *bool
	AlarmLevel string
	OrgID      string
	Page       int
	Size       int
}

func (s *Service) MonitorOverview(ctx context.Context, p *auth.Principal) (model.MonitorOverview, *model.AppError) {
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.MonitorOverview{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	now := time.Now().UTC()
	cutoff := now.Add(-s.OfflineAfter())
	base := s.Store.DB.WithContext(ctx).Model(&model.Equipment{}).Where("deleted_at IS NULL")
	if !sc.All {
		base = base.Where("org_id IN ?", sc.OrgIDs)
	}
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return model.MonitorOverview{}, model.NewError(500, model.CodeInternal, "统计设备失败")
	}
	onlineQ := s.Store.DB.WithContext(ctx).Model(&model.Equipment{}).Where("deleted_at IS NULL").
		Where("EXISTS (SELECT 1 FROM telemetry_latest l WHERE l.equipment_id = equipments.id AND l.last_seen_at >= ?)", cutoff)
	if !sc.All {
		onlineQ = onlineQ.Where("org_id IN ?", sc.OrgIDs)
	}
	var online int64
	if err := onlineQ.Count(&online).Error; err != nil {
		return model.MonitorOverview{}, model.NewError(500, model.CodeInternal, "统计在线设备失败")
	}
	pointQ := s.Store.DB.WithContext(ctx).Model(&model.Point{}).Where("deleted_at IS NULL").
		Where("equipment_id IN (SELECT id FROM equipments WHERE deleted_at IS NULL" + orgFilter(sc) + ")")
	var points int64
	if err := pointQ.Count(&points).Error; err != nil {
		return model.MonitorOverview{}, model.NewError(500, model.CodeInternal, "统计测点失败")
	}
	alarmBase := s.Store.DB.WithContext(ctx).Model(&model.Alarm{}).Where("status = ?", model.AlarmStatusOpen).
		Where("equipment_id IN (SELECT id FROM equipments WHERE deleted_at IS NULL" + orgFilter(sc) + ")")
	var openAlarms int64
	if err := alarmBase.Count(&openAlarms).Error; err != nil {
		return model.MonitorOverview{}, model.NewError(500, model.CodeInternal, "统计告警失败")
	}
	criticalQ := s.Store.DB.WithContext(ctx).Model(&model.Alarm{}).Where("status = ? AND level IN ?", model.AlarmStatusOpen, []string{model.LevelCritical, model.LevelStop}).
		Where("equipment_id IN (SELECT id FROM equipments WHERE deleted_at IS NULL" + orgFilter(sc) + ")")
	var critical int64
	if err := criticalQ.Count(&critical).Error; err != nil {
		return model.MonitorOverview{}, model.NewError(500, model.CodeInternal, "统计严重告警失败")
	}
	healthAvg := s.healthAverage(ctx, sc)
	return model.MonitorOverview{
		GeneratedAt: now.Format(time.RFC3339Nano), DeviceTotal: total, OnlineCount: online,
		OfflineCount: total - online, OpenAlarmCount: openAlarms, CriticalAlarmCount: critical,
		HealthAvg: healthAvg, PointsTotal: points,
	}, nil
}

func orgFilter(sc Scope) string {
	if sc.All {
		return ""
	}
	ids := make([]string, 0, len(sc.OrgIDs))
	for _, id := range sc.OrgIDs {
		ids = append(ids, id.String())
	}
	if len(ids) == 0 {
		return " AND 1=0"
	}
	return " AND org_id IN (" + strings.Join(ids, ",") + ")"
}

func (s *Service) healthAverage(ctx context.Context, sc Scope) float64 {
	q := `SELECT COALESCE(AVG(COALESCE(h.score, 100)), 100)
FROM equipments e LEFT JOIN health_scores h ON h.equipment_id = e.id
WHERE e.deleted_at IS NULL`
	if !sc.All {
		ids := make([]string, 0, len(sc.OrgIDs))
		for _, id := range sc.OrgIDs {
			ids = append(ids, id.String())
		}
		if len(ids) == 0 {
			return 100
		}
		q += " AND e.org_id IN (" + strings.Join(ids, ",") + ")"
	}
	var avg float64
	if err := s.Store.DB.WithContext(ctx).Raw(q).Scan(&avg).Error; err != nil {
		return 100
	}
	return avg
}

func (s *Service) ListMonitorDevices(ctx context.Context, p *auth.Principal, f MonitorFilter) (model.MonitorDevicePage, *model.AppError) {
	page, size, aerr := pagination(f.Page, f.Size)
	if aerr != nil {
		return model.MonitorDevicePage{}, aerr
	}
	if f.AlarmLevel != "" && !validEnum(f.AlarmLevel, []string{model.LevelWarning, model.LevelAlarm, model.LevelCritical, model.LevelStop}) {
		return model.MonitorDevicePage{}, model.FieldError("alarmLevel", "ENUM", "alarmLevel 不合法")
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.MonitorDevicePage{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	now := time.Now().UTC()
	cutoff := now.Add(-s.OfflineAfter())
	q := s.Store.DB.WithContext(ctx).Model(&model.Equipment{}).Where("deleted_at IS NULL")
	if !sc.All {
		q = q.Where("org_id IN ?", sc.OrgIDs)
	}
	if f.OrgID != "" {
		orgID, aerr := s.resolveOrg(ctx, sc, f.OrgID)
		if aerr != nil {
			return model.MonitorDevicePage{}, aerr
		}
		q = q.Where("org_id = ?", orgID)
	}
	if f.Keyword != "" {
		kw := "%" + f.Keyword + "%"
		q = q.Where("(code LIKE ? OR name LIKE ?)", kw, kw)
	}
	if f.Online != nil {
		if *f.Online {
			q = q.Where("EXISTS (SELECT 1 FROM telemetry_latest l WHERE l.equipment_id = equipments.id AND l.last_seen_at >= ?)", cutoff)
		} else {
			q = q.Where("NOT EXISTS (SELECT 1 FROM telemetry_latest l WHERE l.equipment_id = equipments.id AND l.last_seen_at >= ?)", cutoff)
		}
	}
	if f.AlarmLevel != "" {
		q = q.Where("EXISTS (SELECT 1 FROM alarms a WHERE a.equipment_id = equipments.id AND a.status = ? AND a.level = ?)", model.AlarmStatusOpen, f.AlarmLevel)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return model.MonitorDevicePage{}, model.NewError(500, model.CodeInternal, "查询监测设备失败")
	}
	var equipments []model.Equipment
	if err := q.Order("code asc").Offset((page - 1) * size).Limit(size).Find(&equipments).Error; err != nil {
		return model.MonitorDevicePage{}, model.NewError(500, model.CodeInternal, "查询监测设备失败")
	}
	items := make([]model.MonitorDevice, 0, len(equipments))
	for _, eq := range equipments {
		d, aerr := s.monitorDevice(ctx, eq, false)
		if aerr != nil {
			return model.MonitorDevicePage{}, aerr
		}
		items = append(items, d)
	}
	return model.MonitorDevicePage{Items: items, Total: total, Page: page, Size: size}, nil
}

func (s *Service) GetMonitorDevice(ctx context.Context, p *auth.Principal, rawID string) (model.MonitorDevice, *model.AppError) {
	eq, aerr := s.loadEquipmentInScope(ctx, p, rawID)
	if aerr != nil {
		return model.MonitorDevice{}, aerr
	}
	return s.monitorDevice(ctx, eq, true)
}

func (s *Service) monitorDevice(ctx context.Context, eq model.Equipment, withPoints bool) (model.MonitorDevice, *model.AppError) {
	now := time.Now().UTC()
	var latest model.TelemetryLatest
	hasLatest := true
	if err := s.Store.DB.WithContext(ctx).Where("equipment_id = ?", eq.ID).Order("last_seen_at desc").First(&latest).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			hasLatest = false
		} else {
			return model.MonitorDevice{}, model.NewError(500, model.CodeInternal, "读取最新值失败")
		}
	}
	online := false
	var lastSeen *string
	if hasLatest {
		v := latest.LastSeenAt.UTC().Format(time.RFC3339Nano)
		lastSeen = &v
		online = now.Sub(latest.LastSeenAt.UTC()) <= s.OfflineAfter()
	}
	var hs model.HealthScore
	score := health.ScoreInitial
	level := health.LevelForScore(score)
	if err := s.Store.DB.WithContext(ctx).Where("equipment_id = ?", eq.ID).First(&hs).Error; err == nil {
		score, level = health.Normalize(hs.Score, hs.Level)
	}
	var open []model.Alarm
	if err := s.Store.DB.WithContext(ctx).Where("equipment_id = ? AND status = ?", eq.ID, model.AlarmStatusOpen).Find(&open).Error; err != nil {
		return model.MonitorDevice{}, model.NewError(500, model.CodeInternal, "读取告警失败")
	}
	highest := ""
	for _, a := range open {
		if alarmRank(a.Level) > alarmRank(highest) {
			highest = a.Level
		}
	}
	var highestPtr *string
	if highest != "" {
		highestPtr = &highest
	}
	var points []model.Point
	if err := s.Store.DB.WithContext(ctx).Where("equipment_id = ? AND deleted_at IS NULL", eq.ID).Order("point_code asc").Find(&points).Error; err != nil {
		return model.MonitorDevice{}, model.NewError(500, model.CodeInternal, "读取测点失败")
	}
	condition := monitor.ConditionUnknown
	var speed *float64
	for _, pt := range points {
		if pt.SpeedHz != nil {
			condition, _ = monitor.MatchCondition(pt.SpeedHz)
			speed = pt.SpeedHz
			break
		}
	}
	updated := eq.UpdatedAt.UTC()
	if hasLatest && latest.UpdatedAt.After(updated) {
		updated = latest.UpdatedAt.UTC()
	}
	if updated.IsZero() {
		updated = now
	}
	out := model.MonitorDevice{
		ID: eq.ID.String(), Code: eq.Code, Name: eq.Name, OrgID: eq.OrgID.String(), Status: eq.Status,
		HealthScore: score, HealthStatus: level, Online: online, LastSeenAt: lastSeen,
		AlarmFlag: len(open) > 0, HighestAlarmLevel: highestPtr, OpenAlarmCount: len(open),
		Condition: condition, SpeedHz: speed, DiagnosisEligible: condition != monitor.ConditionUnknown,
		UpdatedAt: updated.Format(time.RFC3339Nano),
	}
	if !withPoints {
		return out, nil
	}
	latestMap := map[model.ID]model.TelemetryLatest{}
	if hasLatest {
		var rows []model.TelemetryLatest
		if err := s.Store.DB.WithContext(ctx).Where("equipment_id = ?", eq.ID).Find(&rows).Error; err == nil {
			for _, r := range rows {
				latestMap[r.PointID] = r
			}
		}
	}
	pointAlarm := map[string]bool{}
	for _, a := range open {
		if a.PointID != nil {
			pointAlarm[a.PointID.String()] = true
		}
	}
	mps := make([]model.MonitorPoint, 0, len(points))
	for _, pt := range points {
		mp := model.MonitorPoint{PointID: pt.ID.String(), PointCode: pt.PointCode, ParamCode: pt.ParamCode, Unit: pt.Unit,
			AlarmFlag: pointAlarm[pt.ID.String()]}
		if latest, ok := latestMap[pt.ID]; ok {
			v := latest.Value
			t := latest.TS.UTC().Format(time.RFC3339Nano)
			seen := latest.LastSeenAt.UTC().Format(time.RFC3339Nano)
			mp.Value, mp.TS, mp.LastSeenAt = &v, &t, &seen
			mp.Online = now.Sub(latest.LastSeenAt.UTC()) <= s.OfflineAfter()
		}
		mps = append(mps, mp)
	}
	out.Points = mps
	return out, nil
}

func alarmRank(level string) int {
	switch level {
	case model.LevelWarning:
		return 1
	case model.LevelAlarm:
		return 2
	case model.LevelCritical:
		return 3
	case model.LevelStop:
		return 4
	default:
		return 0
	}
}
