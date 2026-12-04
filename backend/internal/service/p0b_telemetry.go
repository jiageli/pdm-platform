package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
	"github.com/jiageli/pdm-platform/backend/internal/monitor"
	"github.com/jiageli/pdm-platform/backend/internal/timeseries"
)

var intervalPattern = regexp.MustCompile(`^([1-9][0-9]*)(s|m|h)$`)

func (s *Service) loadEquipmentInScope(ctx context.Context, p *auth.Principal, rawID string) (model.Equipment, *model.AppError) {
	id, err := model.ParseID(rawID)
	if err != nil {
		return model.Equipment{}, model.FieldError("deviceId", "INVALID", "deviceId 不合法")
	}
	var eq model.Equipment
	if err := s.Store.DB.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&eq).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.Equipment{}, model.NotFound("设备不存在")
		}
		return model.Equipment{}, model.NewError(500, model.CodeInternal, "读取设备失败")
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.Equipment{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	if !sc.Contains(eq.OrgID) {
		return model.Equipment{}, model.Forbidden("无权访问该组织的数据")
	}
	return eq, nil
}

func (s *Service) IngestTelemetry(ctx context.Context, p *auth.Principal, in model.TelemetryBatchRequest, m Meta) (model.TelemetryIngestResult, *model.AppError) {
	if p == nil {
		return model.TelemetryIngestResult{}, model.NewError(401, model.CodeUnauthorized, "未登录或登录已过期")
	}
	if p.IsDevice() {
		if in.DeviceID != p.DeviceID.String() {
			return model.TelemetryIngestResult{}, model.DeviceScope("设备 Token 只能上报绑定设备的数据")
		}
	} else {
		if !p.Has(auth.PermTelemetryWrite) {
			return model.TelemetryIngestResult{}, model.Forbidden("无权限执行该操作")
		}
		if _, aerr := s.loadEquipmentInScope(ctx, p, in.DeviceID); aerr != nil {
			return model.TelemetryIngestResult{}, aerr
		}
	}
	return s.Ingest.Ingest(ctx, in, m.RequestID)
}

func (s *Service) Heartbeat(ctx context.Context, p *auth.Principal, in model.CollectorHeartbeatRequest, m Meta) (model.CollectorHeartbeatResponse, *model.AppError) {
	if p == nil {
		return model.CollectorHeartbeatResponse{}, model.NewError(401, model.CodeUnauthorized, "未登录或登录已过期")
	}
	if p.IsDevice() {
		if in.DeviceID != p.DeviceID.String() {
			return model.CollectorHeartbeatResponse{}, model.DeviceScope("设备 Token 只能为绑定设备发送心跳")
		}
	} else if _, aerr := s.loadEquipmentInScope(ctx, p, in.DeviceID); aerr != nil {
		return model.CollectorHeartbeatResponse{}, aerr
	}
	deviceID, err := model.ParseID(in.DeviceID)
	if err != nil {
		return model.CollectorHeartbeatResponse{}, model.FieldError("deviceId", "INVALID", "deviceId 不合法")
	}
	if strings.TrimSpace(in.AgentVersion) == "" || len(in.AgentVersion) > 64 {
		return model.CollectorHeartbeatResponse{}, model.FieldError("agentVersion", "LENGTH", "agentVersion 必须为 1-64 字符")
	}
	sentAt, err := time.Parse(time.RFC3339Nano, in.SentAt)
	if err != nil {
		return model.CollectorHeartbeatResponse{}, model.FieldError("sentAt", "DATE_TIME", "sentAt 必须是 RFC3339 时间")
	}
	var lastTS *time.Time
	if in.LastTS != nil && *in.LastTS != "" {
		v, err := time.Parse(time.RFC3339Nano, *in.LastTS)
		if err != nil {
			return model.CollectorHeartbeatResponse{}, model.FieldError("lastTs", "DATE_TIME", "lastTs 必须是 RFC3339 时间")
		}
		v = v.UTC()
		lastTS = &v
	}
	now := time.Now().UTC()
	row := model.CollectorHeartbeat{
		DeviceID: deviceID, AgentVersion: in.AgentVersion, Buffered: in.Buffered,
		LastTS: lastTS, SentAt: sentAt.UTC(), RequestID: m.RequestID, CreatedAt: now,
	}
	if err := s.Store.DB.WithContext(ctx).Create(&row).Error; err != nil {
		return model.CollectorHeartbeatResponse{}, model.DependencyUnavailable("心跳写入失败")
	}
	offline, lastSeen := s.deviceOffline(ctx, deviceID, now)
	resp := model.CollectorHeartbeatResponse{
		DeviceID: in.DeviceID, Accepted: true, ServerTime: now.Format(time.RFC3339Nano),
		Offline: offline, TraceID: m.RequestID,
	}
	if lastSeen != nil {
		v := lastSeen.Format(time.RFC3339Nano)
		resp.LastSeenAt = &v
	}
	return resp, nil
}

func (s *Service) deviceOffline(ctx context.Context, deviceID model.ID, now time.Time) (bool, *time.Time) {
	var last model.TelemetryLatest
	err := s.Store.DB.WithContext(ctx).Where("equipment_id = ?", deviceID).Order("last_seen_at desc").First(&last).Error
	if err != nil {
		return false, nil
	}
	seen := last.LastSeenAt.UTC()
	return now.Sub(seen) > s.OfflineAfter(), &seen
}

func (s *Service) LatestTelemetry(ctx context.Context, p *auth.Principal, rawDevice, rawPoint string) (model.TelemetryLatestResponse, *model.AppError) {
	if strings.TrimSpace(rawDevice) == "" {
		return model.TelemetryLatestResponse{}, model.FieldError("deviceId", "REQUIRED", "deviceId 不能为空")
	}
	eq, aerr := s.loadEquipmentInScope(ctx, p, rawDevice)
	if aerr != nil {
		return model.TelemetryLatestResponse{}, aerr
	}
	q := s.Store.DB.WithContext(ctx).Model(&model.TelemetryLatest{}).Where("equipment_id = ?", eq.ID)
	if rawPoint != "" {
		pid, err := model.ParseID(rawPoint)
		if err != nil {
			return model.TelemetryLatestResponse{}, model.FieldError("pointId", "INVALID", "pointId 不合法")
		}
		q = q.Where("point_id = ?", pid)
	}
	var rows []model.TelemetryLatest
	if err := q.Order("point_id asc").Find(&rows).Error; err != nil {
		return model.TelemetryLatestResponse{}, model.NewError(500, model.CodeInternal, "查询最新值失败")
	}
	pointIDs := make([]model.ID, 0, len(rows))
	for _, r := range rows {
		pointIDs = append(pointIDs, r.PointID)
	}
	points := map[model.ID]model.Point{}
	if len(pointIDs) > 0 {
		var pts []model.Point
		if err := s.Store.DB.WithContext(ctx).Where("id IN ? AND deleted_at IS NULL", pointIDs).Find(&pts).Error; err == nil {
			for _, pt := range pts {
				points[pt.ID] = pt
			}
		}
	}
	now := time.Now().UTC()
	items := make([]model.TelemetryLatestItem, 0, len(rows))
	for _, r := range rows {
		pt := points[r.PointID]
		lastSeen := r.LastSeenAt.UTC()
		seen := lastSeen.Format(time.RFC3339Nano)
		items = append(items, model.TelemetryLatestItem{
			DeviceID: r.EquipmentID.String(), PointID: r.PointID.String(), ParamCode: pt.ParamCode, Unit: pt.Unit,
			Value: r.Value, TS: r.TS.UTC().Format(time.RFC3339Nano), Quality: r.Quality,
			Online: now.Sub(lastSeen) <= s.OfflineAfter(), LastSeenAt: &seen,
			UpdatedAt: r.UpdatedAt.UTC().Format(time.RFC3339Nano),
		})
	}
	return model.TelemetryLatestResponse{Items: items}, nil
}

func (s *Service) QualityEvents(ctx context.Context, p *auth.Principal, deviceID, pointID, typ, fromRaw, toRaw string, page, size int) (model.QualityEventPage, *model.AppError) {
	page, size, aerr := pagination(page, size)
	if aerr != nil {
		return model.QualityEventPage{}, aerr
	}
	q := s.Store.DB.WithContext(ctx).Model(&model.QualityEvent{})
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.QualityEventPage{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	if !sc.All {
		q = q.Where("equipment_id IN (SELECT id FROM equipments WHERE deleted_at IS NULL AND org_id IN ?)", sc.OrgIDs)
	}
	if deviceID != "" {
		eq, aerr := s.loadEquipmentInScope(ctx, p, deviceID)
		if aerr != nil {
			return model.QualityEventPage{}, aerr
		}
		q = q.Where("equipment_id = ?", eq.ID)
	}
	if pointID != "" {
		pid, err := model.ParseID(pointID)
		if err != nil {
			return model.QualityEventPage{}, model.FieldError("pointId", "INVALID", "pointId 不合法")
		}
		q = q.Where("point_id = ?", pid)
	}
	if typ != "" {
		if !validEnum(typ, qualityTypes()) {
			return model.QualityEventPage{}, model.FieldError("type", "ENUM", "质量事件类型不合法")
		}
		q = q.Where("type = ?", typ)
	}
	from, aerr := parseOptionalTime(fromRaw, "from")
	if aerr != nil {
		return model.QualityEventPage{}, aerr
	}
	to, aerr := parseOptionalTime(toRaw, "to")
	if aerr != nil {
		return model.QualityEventPage{}, aerr
	}
	if from != nil {
		q = q.Where("ts >= ?", *from)
	}
	if to != nil {
		q = q.Where("ts <= ?", *to)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return model.QualityEventPage{}, model.NewError(500, model.CodeInternal, "查询质量事件失败")
	}
	var rows []model.QualityEvent
	if err := q.Order("ts desc").Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return model.QualityEventPage{}, model.NewError(500, model.CodeInternal, "查询质量事件失败")
	}
	items := make([]model.QualityEventOut, 0, len(rows))
	for _, r := range rows {
		var detail map[string]any
		if r.DetailJSON != "" {
			_ = json.Unmarshal([]byte(r.DetailJSON), &detail)
		}
		var pid *string
		if r.PointID != nil {
			v := r.PointID.String()
			pid = &v
		}
		items = append(items, model.QualityEventOut{
			ID: r.ID.String(), DeviceID: r.EquipmentID.String(), PointID: pid, Type: r.Type,
			TS: r.TS.UTC().Format(time.RFC3339Nano), Detail: detail, RequestID: r.RequestID,
			CreatedAt: r.CreatedAt.UTC().Format(time.RFC3339Nano),
		})
	}
	return model.QualityEventPage{Items: items, Total: total, Page: page, Size: size}, nil
}

func qualityTypes() []string {
	return []string{model.QualityTypeOutOfOrder, model.QualityTypeOutOfRange, model.QualityTypeBadQuality,
		model.QualityTypeFlatValues, model.QualityTypeWindowSkipped, model.QualityTypeOffline}
}

func parseOptionalTime(raw, field string) (*time.Time, *model.AppError) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	v, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return nil, model.FieldError(field, "DATE_TIME", field+" 必须是 RFC3339 时间")
	}
	v = v.UTC()
	return &v, nil
}

func (s *Service) Series(ctx context.Context, p *auth.Principal, rawEqID, pointRef, rangeRaw, fromRaw, toRaw, intervalRaw string, maxPoints int) (model.SeriesResponse, *model.AppError) {
	eq, aerr := s.loadEquipmentInScope(ctx, p, rawEqID)
	if aerr != nil {
		return model.SeriesResponse{}, aerr
	}
	if strings.TrimSpace(pointRef) == "" {
		return model.SeriesResponse{}, model.FieldError("point", "REQUIRED", "point 不能为空")
	}
	var pt model.Point
	q := s.Store.DB.WithContext(ctx).Where("equipment_id = ? AND deleted_at IS NULL", eq.ID)
	if id, err := model.ParseID(pointRef); err == nil {
		q = q.Where("id = ? OR point_code = ?", id, pointRef)
	} else {
		q = q.Where("point_code = ?", pointRef)
	}
	if err := q.First(&pt).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.SeriesResponse{}, model.NotFound("测点不存在")
		}
		return model.SeriesResponse{}, model.NewError(500, model.CodeInternal, "读取测点失败")
	}
	now := time.Now().UTC()
	var from, to time.Time
	rangeName := rangeRaw
	if strings.TrimSpace(rangeName) == "" && fromRaw == "" && toRaw == "" {
		rangeName = "24h"
	}
	if rangeName != "" {
		if !validEnum(rangeName, []string{"1h", "24h", "7d"}) {
			return model.SeriesResponse{}, model.FieldError("range", "ENUM", "range 只能是 1h/24h/7d")
		}
		d := map[string]time.Duration{"1h": time.Hour, "24h": 24 * time.Hour, "7d": 7 * 24 * time.Hour}[rangeName]
		to = now
		from = now.Add(-d)
	}
	if fromRaw != "" || toRaw != "" {
		f, aerr := parseOptionalTime(fromRaw, "from")
		if aerr != nil {
			return model.SeriesResponse{}, aerr
		}
		t, aerr := parseOptionalTime(toRaw, "to")
		if aerr != nil {
			return model.SeriesResponse{}, aerr
		}
		if f == nil || t == nil {
			return model.SeriesResponse{}, model.FieldError("from", "REQUIRED", "from 与 to 必须同时提供")
		}
		from, to = *f, *t
		if !to.After(from) {
			return model.SeriesResponse{}, model.FieldError("to", "RANGE", "to 必须晚于 from")
		}
	}
	if rangeName == "" {
		rangeName = inferRange(to.Sub(from))
	}
	interval, aerr := parseInterval(intervalRaw, rangeName)
	if aerr != nil {
		return model.SeriesResponse{}, aerr
	}
	if maxPoints == 0 {
		maxPoints = 1200
	}
	if maxPoints < 1 || maxPoints > 5000 {
		return model.SeriesResponse{}, model.FieldError("maxPoints", "RANGE", "maxPoints 必须在 1-5000 之间")
	}
	queryStart := time.Now()
	var down timeseries.Series
	var err error
	if agg, ok := s.TS.(timeseries.RangeAggregator); ok && interval >= time.Minute {
		// 24 h/7 d: aggregate in SQL, never read 86k/604k raw rows per point
		// into the Go heap (P0-2 capacity guard).
		down, err = agg.QueryRangeAggregated(ctx, eq.ID.String(), pt.ID.String(), from, to, interval)
	} else {
		var series timeseries.Series
		series, err = s.TS.QueryRange(ctx, eq.ID.String(), pt.ID.String(), from, to)
		if err == nil {
			down, err = s.TS.Downsample(series, interval)
		}
	}
	if s.Metrics != nil {
		s.Metrics.TSQueryLatency.WithLabelValues(rangeName).Observe(float64(time.Since(queryStart).Milliseconds()))
	}
	if err != nil {
		return model.SeriesResponse{}, model.DependencyUnavailable("查询时序数据失败")
	}
	down = timeseries.CapSamples(down, maxPoints)
	cond, eligible := monitor.MatchCondition(pt.SpeedHz)
	samples := make([]model.SeriesSampleOut, 0, len(down.Samples))
	for _, smp := range down.Samples {
		samples = append(samples, model.SeriesSampleOut{
			TS: smp.TS.UTC().Format(time.RFC3339Nano), Value: smp.Value, Min: smp.Min, Max: smp.Max, Count: smp.Count,
		})
	}
	intervalText := formatInterval(interval)
	return model.SeriesResponse{
		DeviceID: eq.ID.String(), PointID: pt.ID.String(), ParamCode: pt.ParamCode, Unit: pt.Unit,
		From: from.UTC().Format(time.RFC3339Nano), To: to.UTC().Format(time.RFC3339Nano),
		Interval: intervalText, Samples: samples, Truncated: down.Truncated,
		Condition: cond, DiagnosisEligible: eligible,
	}, nil
}

func inferRange(d time.Duration) string {
	switch {
	case d <= time.Hour:
		return "1h"
	case d <= 24*time.Hour:
		return "24h"
	default:
		return "7d"
	}
}

func parseInterval(raw, rangeName string) (time.Duration, *model.AppError) {
	if raw == "" {
		switch rangeName {
		case "1h":
			return 10 * time.Second, nil
		case "7d":
			return 5 * time.Minute, nil
		default:
			return time.Minute, nil
		}
	}
	m := intervalPattern.FindStringSubmatch(raw)
	if m == nil {
		return 0, model.FieldError("interval", "PATTERN", "interval 必须形如 10s/1m/5m")
	}
	n := 0
	for _, c := range m[1] {
		n = n*10 + int(c-'0')
	}
	switch m[2] {
	case "s":
		return time.Duration(n) * time.Second, nil
	case "m":
		return time.Duration(n) * time.Minute, nil
	default:
		return time.Duration(n) * time.Hour, nil
	}
}

func formatInterval(d time.Duration) string {
	switch {
	case d%time.Hour == 0:
		return fmt.Sprintf("%dh", int(d/time.Hour))
	case d%time.Minute == 0:
		return fmt.Sprintf("%dm", int(d/time.Minute))
	default:
		return fmt.Sprintf("%ds", int(d/time.Second))
	}
}
