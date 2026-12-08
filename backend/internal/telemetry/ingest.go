package telemetry

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"regexp"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jiageli/pdm-platform/backend/internal/alarm"
	"github.com/jiageli/pdm-platform/backend/internal/config"
	"github.com/jiageli/pdm-platform/backend/internal/model"
	"github.com/jiageli/pdm-platform/backend/internal/observability"
	"github.com/jiageli/pdm-platform/backend/internal/service/health"
	"github.com/jiageli/pdm-platform/backend/internal/timeseries"
)

var batchIDPattern = regexp.MustCompile(`^[A-Za-z0-9._-]{8,64}$`)

const outOfOrderTolerance = 5 * time.Second

// Ingestor executes the FR-21/BR-01 ingestion and detection pipeline. It is
// the only writer of telemetry_raw / telemetry_latest / alarms for P0-B.
type Ingestor struct {
	DB                   *gorm.DB
	TS                   timeseries.TimeSeriesStore
	Log                  *slog.Logger
	MaxBatch             int
	RetentionDays        int
	RollupWindow         time.Duration
	QualityRetentionDays int
	ArchiveDir           string
	MinPoints            int
	OfflineAfter         time.Duration
	Now                  func() time.Time
	Metrics              *observability.Metrics
}

func New(db *gorm.DB, ts timeseries.TimeSeriesStore, cfg *config.Config, log *slog.Logger) *Ingestor {
	ing := &Ingestor{DB: db, TS: ts, Log: log, Now: func() time.Time { return time.Now().UTC() }}
	if cfg != nil {
		ing.MaxBatch = cfg.TelemetryMaxBatch
		ing.RetentionDays = cfg.TSRetentionDays
		ing.MinPoints = cfg.AlarmMinPoints
		ing.OfflineAfter = time.Duration(cfg.OfflineSeconds) * time.Second
		if cfg.RollupWindowMinutes > 0 {
			ing.RollupWindow = time.Duration(cfg.RollupWindowMinutes) * time.Minute
		}
		ing.QualityRetentionDays = cfg.QualityRetentionDays
		ing.ArchiveDir = cfg.TSArchiveDir
	}
	if ing.MaxBatch <= 0 {
		ing.MaxBatch = 1000
	}
	if ing.RetentionDays <= 0 {
		ing.RetentionDays = 90
	}
	if ing.MinPoints < 1 {
		ing.MinPoints = 3
	}
	if ing.OfflineAfter <= 0 {
		ing.OfflineAfter = 60 * time.Second
	}
	if ing.RollupWindow <= 0 {
		ing.RollupWindow = 10 * time.Minute
	}
	if ing.QualityRetentionDays <= 0 {
		ing.QualityRetentionDays = 30
	}
	return ing
}

type candidate struct {
	index      int
	point      model.Point
	param      *model.Parameter
	ts         time.Time
	value      float64
	quality    string
	outOfOrder bool
	latest     *model.TelemetryLatest
}

// Ingest implements POST /telemetry/points. It is intentionally synchronous:
// the third consecutive threshold point must be queryable within 3 s (B-06).
func (i *Ingestor) Ingest(ctx context.Context, in model.TelemetryBatchRequest, requestID string) (model.TelemetryIngestResult, *model.AppError) {
	started := time.Now()
	// P1 acceptance exercises the same endpoint without an explicit mode;
	// REALTIME is the documented default and keeps that call compatible.
	if in.Mode == "" {
		in.Mode = model.TelemetryModeRealtime
	}
	result := model.TelemetryIngestResult{BatchID: in.BatchID, TraceID: requestID, Rejections: []model.TelemetryRejection{}}
	if i.Metrics != nil {
		defer func() {
			resLabel := "ok"
			if result.Rejected > 0 && result.Accepted == 0 {
				resLabel = "rejected"
			} else if result.Rejected > 0 {
				resLabel = "partial"
			}
			i.Metrics.TelemetryBatches.WithLabelValues(in.Mode, resLabel).Inc()
			i.Metrics.TelemetryPoints.WithLabelValues("accepted").Add(float64(result.Accepted))
			i.Metrics.TelemetryPoints.WithLabelValues("rejected").Add(float64(result.Rejected))
			i.Metrics.TelemetryPoints.WithLabelValues("duplicate").Add(float64(result.Duplicates))
			i.Metrics.TelemetryPoints.WithLabelValues("out_of_order").Add(float64(result.OutOfOrder))
			i.Metrics.BatchLatency.WithLabelValues(in.Mode).Observe(float64(time.Since(started).Milliseconds()))
		}()
	}
	if !batchIDPattern.MatchString(in.BatchID) {
		return result, model.FieldError("batchId", "PATTERN", "batchId 必须为 8-64 位字母、数字、点、下划线或短横线")
	}
	if in.Mode != model.TelemetryModeRealtime && in.Mode != model.TelemetryModeBackfill {
		return result, model.FieldError("mode", "ENUM", "mode 只能是 REALTIME 或 BACKFILL")
	}
	deviceID, err := model.ParseID(in.DeviceID)
	if err != nil {
		return result, model.FieldError("deviceId", "INVALID", "deviceId 不合法")
	}
	if len(in.Points) == 0 {
		return result, model.FieldError("points", "MIN_ITEMS", "points 至少 1 条")
	}
	if len(in.Points) > i.MaxBatch {
		return result, &model.AppError{Status: 400, Code: model.CodeBatchTooLarge,
			Message: fmt.Sprintf("单批最多 %d 点", i.MaxBatch),
			Details: map[string]any{"limit": i.MaxBatch, "received": len(in.Points)}}
	}

	requestHash := hashRequest(in)
	var batch model.TelemetryIngestBatch
	err = i.DB.WithContext(ctx).Where("batch_id = ?", in.BatchID).First(&batch).Error
	if err == nil {
		if batch.RequestSHA256 != requestHash {
			return result, model.BatchConflict("同一 batchId 的请求体不一致")
		}
		first := model.TelemetryIngestResult{}
		if batch.ResultJSON != "" {
			_ = json.Unmarshal([]byte(batch.ResultJSON), &first)
		}
		first.BatchID = in.BatchID
		first.Idempotent = true
		first.TraceID = requestID
		if first.Rejections == nil {
			first.Rejections = []model.TelemetryRejection{}
		}
		return first, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return result, model.DependencyUnavailable("读取批次幂等记录失败")
	}

	var eq model.Equipment
	if err := i.DB.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", deviceID).First(&eq).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return result, model.NotFound("设备不存在")
		}
		return result, model.DependencyUnavailable("读取设备失败")
	}

	pointIDs := make([]model.ID, 0, len(in.Points))
	rawPointIDs := make([]string, 0, len(in.Points))
	for _, p := range in.Points {
		if id, err := model.ParseID(p.PointID); err == nil {
			pointIDs = append(pointIDs, id)
		}
		rawPointIDs = append(rawPointIDs, p.PointID)
	}
	points := map[model.ID]model.Point{}
	if len(pointIDs) > 0 {
		var rows []model.Point
		if err := i.DB.WithContext(ctx).Where("equipment_id = ? AND deleted_at IS NULL AND id IN ?", deviceID, pointIDs).Find(&rows).Error; err != nil {
			return result, model.DependencyUnavailable("读取测点失败")
		}
		for _, p := range rows {
			points[p.ID] = p
		}
	}
	paramCodes := make([]string, 0)
	for _, pt := range points {
		paramCodes = append(paramCodes, pt.ParamCode)
	}
	params := map[string]model.Parameter{}
	if len(paramCodes) > 0 {
		var rows []model.Parameter
		if err := i.DB.WithContext(ctx).Where("param_code IN ? AND deleted_at IS NULL", uniqueStrings(paramCodes)).Find(&rows).Error; err != nil {
			return result, model.DependencyUnavailable("读取参数失败")
		}
		for _, p := range rows {
			params[p.ParamCode] = p
		}
	}
	latestMap := map[model.ID]model.TelemetryLatest{}
	if in.Mode == model.TelemetryModeRealtime && len(pointIDs) > 0 {
		var rows []model.TelemetryLatest
		if err := i.DB.WithContext(ctx).Where("equipment_id = ? AND point_id IN ?", deviceID, pointIDs).Find(&rows).Error; err != nil {
			return result, model.DependencyUnavailable("读取最新值失败")
		}
		for _, r := range rows {
			latestMap[r.PointID] = r
		}
	}

	now := i.Now().UTC()
	seen := map[string]bool{}
	candidates := make([]candidate, 0, len(in.Points))
	for idx, raw := range in.Points {
		rej := model.TelemetryRejection{Index: idx, PointID: raw.PointID, TS: raw.TS}
		ptID, idErr := model.ParseID(raw.PointID)
		if idErr != nil {
			rej.Reason, rej.Message = model.RejectUnknownPoint, "测点 ID 不合法"
			result.Rejected++
			result.Rejections = append(result.Rejections, rej)
			continue
		}
		pt, ok := points[ptID]
		if !ok {
			rej.Reason, rej.Message = model.RejectUnknownPoint, "测点不存在或不属于该设备"
			result.Rejected++
			result.Rejections = append(result.Rejections, rej)
			continue
		}
		ts, tsErr := time.Parse(time.RFC3339Nano, raw.TS)
		if tsErr != nil {
			rej.Reason, rej.Message = model.RejectTSInvalid, "ts 必须是 RFC3339 UTC 时间"
			result.Rejected++
			result.Rejections = append(result.Rejections, rej)
			continue
		}
		ts = ts.UTC().Truncate(time.Millisecond)
		rej.TS = ts.Format(time.RFC3339Nano)
		if ts.After(now.Add(5*time.Minute)) || ts.Before(now.AddDate(0, 0, -i.RetentionDays)) {
			rej.Reason, rej.Message = model.RejectTSInvalid, "ts 超出允许时间窗（未来 5 分钟 / 原始保留期）"
			result.Rejected++
			result.Rejections = append(result.Rejections, rej)
			continue
		}
		if raw.Value == nil {
			rej.Reason, rej.Message = model.RejectValueInvalid, "value 必须为有限数值"
			result.Rejected++
			result.Rejections = append(result.Rejections, rej)
			continue
		}
		value := *raw.Value
		if math.IsNaN(value) || math.IsInf(value, 0) {
			rej.Reason, rej.Message = model.RejectValueInvalid, "value 不能为 NaN/Inf"
			result.Rejected++
			result.Rejections = append(result.Rejections, rej)
			continue
		}
		quality := raw.Quality
		if quality == "" {
			quality = model.TelemetryQualityGood
		}
		if quality != model.TelemetryQualityGood && quality != model.TelemetryQualityBad {
			rej.Reason, rej.Message = model.RejectBadQuality, "quality 只能是 GOOD 或 BAD"
			result.Rejected++
			result.Rejections = append(result.Rejections, rej)
			_, _ = i.createQualityEvent(ctx, deviceID, &ptID, model.QualityTypeBadQuality, ts, map[string]any{"quality": raw.Quality}, requestID)
			continue
		}
		if quality == model.TelemetryQualityBad {
			rej.Reason, rej.Message = model.RejectBadQuality, "坏质量位数据不入库"
			result.Rejected++
			result.Rejections = append(result.Rejections, rej)
			_, _ = i.createQualityEvent(ctx, deviceID, &ptID, model.QualityTypeBadQuality, ts, map[string]any{"value": value}, requestID)
			continue
		}
		param, ok := params[pt.ParamCode]
		if !ok {
			rej.Reason, rej.Message = model.RejectParamMissing, "测点引用的参数不存在"
			result.Rejected++
			result.Rejections = append(result.Rejections, rej)
			continue
		}
		if param.RangeMin != nil && value < *param.RangeMin || param.RangeMax != nil && value > *param.RangeMax {
			rej.Reason, rej.Message = model.RejectOutOfRange, "value 超出参数库量程"
			result.Rejected++
			result.Rejections = append(result.Rejections, rej)
			_, _ = i.createQualityEvent(ctx, deviceID, &ptID, model.QualityTypeOutOfRange, ts, map[string]any{
				"value": value, "rangeMin": param.RangeMin, "rangeMax": param.RangeMax,
			}, requestID)
			continue
		}
		key := fmt.Sprintf("%s|%d", raw.PointID, ts.UnixNano())
		if seen[key] {
			result.Duplicates++
			result.Rejected++
			rej.Reason, rej.Message = model.RejectDuplicate, "同批内 (pointId,ts) 重复"
			result.Rejections = append(result.Rejections, rej)
			continue
		}
		seen[key] = true
		c := candidate{index: idx, point: pt, param: &param, ts: ts, value: value, quality: quality}
		if in.Mode == model.TelemetryModeRealtime {
			if latest, ok := latestMap[ptID]; ok && ts.Before(latest.TS.Add(-outOfOrderTolerance)) {
				c.outOfOrder = true
				result.OutOfOrder++
				_, _ = i.createQualityEvent(ctx, deviceID, &ptID, model.QualityTypeOutOfOrder, ts, map[string]any{
					"latestTs": latest.TS.Format(time.RFC3339Nano), "latestValue": latest.Value,
				}, requestID)
			}
		}
		candidates = append(candidates, c)
	}

	// Persist accepted points through the stable TimeSeriesStore interface.
	tsPoints := make([]timeseries.Point, 0, len(candidates))
	for _, c := range candidates {
		flag := model.QualityFlagOK
		if c.outOfOrder {
			flag = model.QualityFlagOutOfOrder
		}
		tsPoints = append(tsPoints, timeseries.Point{
			DeviceID: deviceID.String(), PointID: c.point.ID.String(), TS: c.ts, Value: c.value,
			Quality: c.quality, Flag: flag, Mode: in.Mode, BatchID: in.BatchID,
			ReqIndex: c.index, HasReqIndex: true,
		})
	}
	wr := timeseries.WriteResult{Reasons: []timeseries.Reject{}}
	// P1-1: raw rows, telemetry_latest and the idempotency record are one
	// transaction. A failure leaves no half-batch behind and a retry with the
	// same batchId observes the first result.
	txErr := i.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var writeErr error
		if tw, ok := i.TS.(interface {
			WriteBatchTx(context.Context, *gorm.DB, []timeseries.Point) (timeseries.WriteResult, error)
		}); ok {
			wr, writeErr = tw.WriteBatchTx(ctx, tx, tsPoints)
		} else {
			wr, writeErr = i.TS.WriteBatch(ctx, tsPoints)
		}
		if writeErr != nil {
			return writeErr
		}
		result.Accepted = wr.Accepted
		result.Rejected += wr.Rejected
		result.Duplicates += wr.Duplicates
		result.OutOfOrder = wr.OutOfOrder
		result.BatchID = in.BatchID
		result.TraceID = requestID
		payload, _ := json.Marshal(result)
		record := model.TelemetryIngestBatch{
			BatchID: in.BatchID, RequestSHA256: requestHash, DeviceID: deviceID, Mode: in.Mode,
			Accepted: result.Accepted, Rejected: result.Rejected, Duplicates: result.Duplicates,
			OutOfOrder: result.OutOfOrder, ResultJSON: string(payload), CreatedAt: i.Now().UTC(),
		}
		return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&record).Error
	})
	if txErr != nil {
		i.Log.Error("telemetry write failed", "batchId", in.BatchID, "deviceId", in.DeviceID, "traceId", requestID, "error", txErr.Error())
		return result, model.DependencyUnavailable("时序写入失败")
	}

	dupIndex := map[int]bool{}
	for _, r := range wr.Reasons {
		dupIndex[r.Index] = true
		result.Rejections = append(result.Rejections, model.TelemetryRejection{
			Index: r.Index, PointID: r.PointID, Reason: r.Reason, Message: r.Message,
		})
	}

	// Threshold detection is synchronous and only runs for REALTIME,
	// in-order, actually-inserted points. BACKFILL never creates alarms (B-04).
	if in.Mode == model.TelemetryModeRealtime {
		thresholds := map[model.ID][]model.Threshold{}
		ids := make([]model.ID, 0, len(candidates))
		for _, c := range candidates {
			if !dupIndex[c.index] {
				ids = append(ids, c.point.ID)
			}
		}
		if len(ids) > 0 {
			var rows []model.Threshold
			if err := i.DB.WithContext(ctx).Where("point_id IN ? AND enabled = ?", uniqueIDs(ids), true).Find(&rows).Error; err == nil {
				for _, r := range rows {
					thresholds[r.PointID] = append(thresholds[r.PointID], r)
				}
			}
		}
		sort.SliceStable(candidates, func(a, b int) bool { return candidates[a].ts.Before(candidates[b].ts) })
		for _, c := range candidates {
			if c.outOfOrder || dupIndex[c.index] {
				continue
			}
			ths := thresholds[c.point.ID]
			if len(ths) == 0 {
				continue
			}
			if _, _, hit := highestLevel(ths, c.value); !hit {
				continue
			}
			if err := i.evaluateAlarm(ctx, deviceID, c, ths, requestID); err != nil {
				i.Log.Error("alarm evaluation failed", "batchId", in.BatchID, "deviceId", in.DeviceID, "pointId", c.point.ID.String(), "traceId", requestID, "error", err.Error())
			}
		}
	}

	i.Log.Debug("telemetry_batch",
		"traceId", requestID, "batchId", in.BatchID, "deviceId", in.DeviceID, "mode", in.Mode,
		"accepted", result.Accepted, "rejected", result.Rejected, "duplicates", result.Duplicates, "outOfOrder", result.OutOfOrder)
	return result, nil
}

func hashRequest(in model.TelemetryBatchRequest) string {
	b, _ := json.Marshal(in)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func uniqueStrings(values []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, v := range values {
		if v == "" || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}

func uniqueIDs(values []model.ID) []model.ID {
	seen := map[model.ID]bool{}
	out := make([]model.ID, 0, len(values))
	for _, v := range values {
		if v == 0 || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}

// highestLevel returns the highest four-level threshold hit by value.
func highestLevel(thresholds []model.Threshold, value float64) (string, *model.Threshold, bool) {
	best := ""
	var bestRow *model.Threshold
	for idx := range thresholds {
		th := &thresholds[idx]
		if !th.Enabled || !thresholdHit(*th, value) {
			continue
		}
		if alarm.LevelRank(th.Level) > alarm.LevelRank(best) {
			best = th.Level
			bestRow = th
		}
	}
	return best, bestRow, best != ""
}

func thresholdHit(th model.Threshold, value float64) bool {
	switch th.Op {
	case model.OpGT:
		return value > th.Value
	case model.OpGE:
		return value >= th.Value
	case model.OpLT:
		return value < th.Value
	case model.OpLE:
		return value <= th.Value
	case model.OpOutside:
		high := th.Value
		if th.ValueHigh != nil {
			high = *th.ValueHigh
		}
		return value < th.Value || value > high
	case model.OpInside:
		high := th.Value
		if th.ValueHigh != nil {
			high = *th.ValueHigh
		}
		return value >= th.Value && value <= high
	default:
		return false
	}
}

func thresholdRef(th *model.Threshold, value float64) *float64 {
	if th == nil {
		return nil
	}
	if th.Op == model.OpOutside && th.ValueHigh != nil && value > *th.ValueHigh {
		v := *th.ValueHigh
		return &v
	}
	v := th.Value
	return &v
}

func (i *Ingestor) evaluateAlarm(ctx context.Context, deviceID model.ID, c candidate, thresholds []model.Threshold, requestID string) error {
	level, th, hit := highestLevel(thresholds, c.value)
	if !hit {
		return nil
	}
	n := th.DurationPoints
	if n < i.MinPoints {
		n = i.MinPoints
	}
	if n < 3 {
		n = 3
	}
	if n > 60 {
		n = 60
	}
	var rows []model.TelemetryRaw
	if err := i.DB.WithContext(ctx).
		Where("equipment_id = ? AND point_id = ? AND ts <= ? AND quality = ? AND quality_flag = ? AND mode = ?",
			deviceID, c.point.ID, c.ts, model.TelemetryQualityGood, model.QualityFlagOK, model.TelemetryModeRealtime).
		Order("ts desc").Limit(n).Find(&rows).Error; err != nil {
		return err
	}
	if len(rows) < n {
		return nil
	}
	for _, r := range rows {
		lvl, _, ok := highestLevel(thresholds, r.Value)
		if !ok || lvl != level {
			return nil
		}
	}
	firstTS := rows[len(rows)-1].TS
	dedup := alarm.DedupKey(deviceID.String(), c.point.ID.String(), c.point.ParamCode, model.AlarmTypeThreshold, level, c.ts)
	delta := health.DeltaForLevel(level)
	return i.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing model.Alarm
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("dedup_key = ?", dedup).First(&existing).Error
		if err == nil {
			return tx.Model(&model.Alarm{}).Where("id = ?", existing.ID).Updates(map[string]any{
				"occurrence_count": gorm.Expr("occurrence_count + 1"),
				"last_ts":          gorm.Expr("CASE WHEN last_ts < ? THEN ? ELSE last_ts END", c.ts, c.ts),
				"value":            c.value,
				"updated_at":       i.Now().UTC(),
			}).Error
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		now := i.Now().UTC()
		row := model.Alarm{
			DedupKey: dedup, EquipmentID: deviceID, PointID: &c.point.ID, ParamCode: c.point.ParamCode,
			AlarmType: model.AlarmTypeThreshold, Level: level, Status: model.AlarmStatusOpen,
			Value: c.value, ThresholdValue: thresholdRef(th, c.value), FirstTS: firstTS, LastTS: c.ts,
			OccurrenceCount: 1, ScoreDelta: delta, Version: 1, CreatedAt: now, UpdatedAt: now,
		}
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		// S2b: merge the deduction by 设备+来源类型+测点/参数+UTC 日 so an alarm
		// escalation tops up the level difference once instead of deducting the
		// whole amount again. The alarm suppression key above still includes the
		// level because escalation is a distinct alarm row/event.
		pointOrParam := c.point.PointCode
		if strings.TrimSpace(pointOrParam) == "" {
			pointOrParam = c.point.ParamCode
		}
		deductionKey := alarm.DeductionKey(deviceID.String(), model.AlarmTypeThreshold, pointOrParam, c.ts)
		statDate := model.Date(c.ts.UTC().Format("2006-01-02"))
		applied := false
		var existingDeduction model.HealthDeduction
		err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("equipment_id = ? AND dedup_key = ? AND stat_date = ?", deviceID, deductionKey, statDate).
			First(&existingDeduction).Error
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			deduction := model.HealthDeduction{
				EquipmentID: deviceID, DedupKey: deductionKey, StatDate: statDate,
				RuleCode: level, Delta: delta, AlarmID: row.ID, Restored: false, CreatedAt: now,
			}
			if err := tx.Create(&deduction).Error; err != nil {
				return err
			}
			if err := i.applyHealth(tx, deviceID, delta, now); err != nil {
				return err
			}
			applied = true
		case err != nil:
			return err
		case existingDeduction.Restored:
			// The chain was fully restored before; a new escalation is a new
			// active deduction and must apply the full level amount.
			if err := tx.Model(&model.HealthDeduction{}).Where("id = ?", existingDeduction.ID).Updates(map[string]any{
				"delta": delta, "rule_code": level, "alarm_id": row.ID, "restored": false,
			}).Error; err != nil {
				return err
			}
			if err := i.applyHealth(tx, deviceID, delta, now); err != nil {
				return err
			}
			applied = true
		case delta < existingDeduction.Delta:
			diff := delta - existingDeduction.Delta
			if err := tx.Model(&model.HealthDeduction{}).Where("id = ?", existingDeduction.ID).Updates(map[string]any{
				"delta": delta, "rule_code": level, "alarm_id": row.ID,
			}).Error; err != nil {
				return err
			}
			if err := i.applyHealth(tx, deviceID, diff, now); err != nil {
				return err
			}
			applied = true
		}
		if applied {
			if err := tx.Model(&model.Alarm{}).Where("id = ?", row.ID).Update("deduction_applied", true).Error; err != nil {
				return err
			}
			row.DeductionApplied = true
		}
		prevHighest := 0
		var prev []model.Alarm
		dayStart := time.Date(c.ts.Year(), c.ts.Month(), c.ts.Day(), 0, 0, 0, 0, time.UTC)
		if err := tx.Where("equipment_id = ? AND point_id = ? AND param_code = ? AND alarm_type = ? AND created_at >= ? AND dedup_key <> ?",
			deviceID, c.point.ID, c.point.ParamCode, model.AlarmTypeThreshold, dayStart, dedup).Find(&prev).Error; err == nil {
			for _, p := range prev {
				if rank := alarm.LevelRank(p.Level); rank > prevHighest {
					prevHighest = rank
				}
			}
		}
		change := model.AlarmChange{AlarmID: row.ID, ChangeType: alarm.ChangeType(prevHighest, alarm.LevelRank(level)), CreatedAt: now}
		if err := tx.Create(&change).Error; err != nil {
			return err
		}
		i.Log.Info("alarm_created", "traceId", requestID, "alarmId", row.ID.String(), "dedupKey", dedup,
			"deviceId", deviceID.String(), "pointId", c.point.ID.String(), "level", level, "scoreDelta", delta)
		if i.Metrics != nil {
			i.Metrics.AlarmsCreated.WithLabelValues(level, model.AlarmTypeThreshold).Inc()
		}
		return nil
	})
}

func (i *Ingestor) applyHealth(tx *gorm.DB, deviceID model.ID, delta int, now time.Time) error {
	var hs model.HealthScore
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("equipment_id = ?", deviceID).First(&hs).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		hs = model.HealthScore{EquipmentID: deviceID, Score: health.ScoreInitial, Level: health.LevelForScore(health.ScoreInitial), UpdatedAt: now, Version: 1}
		if err := tx.Create(&hs).Error; err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	next := health.Apply(hs.Score, delta)
	hs.Score = next
	hs.Level = health.LevelForScore(next)
	hs.UpdatedAt = now
	hs.Version++
	return tx.Save(&hs).Error
}

func (i *Ingestor) createQualityEvent(ctx context.Context, deviceID model.ID, pointID *model.ID, typ string, ts time.Time, detail map[string]any, requestID string) (bool, error) {
	payload, _ := json.Marshal(detail)
	row := model.QualityEvent{
		EquipmentID: deviceID, PointID: pointID, Type: typ, TS: ts.UTC(),
		DetailJSON: string(payload), RequestID: requestID, CreatedAt: i.Now().UTC(),
	}
	if err := i.DB.WithContext(ctx).Create(&row).Error; err != nil {
		i.Log.Warn("quality event write failed", "type", typ, "deviceId", deviceID.String(), "error", err.Error())
		return false, err
	}
	if i.Metrics != nil {
		i.Metrics.QualityEvents.WithLabelValues(typ).Inc()
	}
	return true, nil
}

// RunQualityWindows is the 10 s quality job: missing-rate windows (D-02) and
// flat-value sensor anomaly detection (D-03). It never creates threshold
// alarms.
func (i *Ingestor) RunQualityWindows(ctx context.Context, now time.Time) error {
	// Process the latest completed window and the one before it. A 10 s
	// aligned job can otherwise need up to 20 s to observe a new missing
	// window when the most recent window still holds a burst of points.
	end := now.UTC().Truncate(10 * time.Second)
	for _, w := range []time.Time{end.Add(-10 * time.Second), end} {
		if err := i.runQualityWindow(ctx, w.Add(-10*time.Second), w, now.UTC()); err != nil {
			return err
		}
	}
	return nil
}

func (i *Ingestor) runQualityWindow(ctx context.Context, start, end, now time.Time) error {
	// P1-4: only points with a recent report are inspected. A never-reporting
	// point must not generate 8,640 quality events per day; a point that
	// stopped reporting is covered by the OFFLINE alarm and drops out of this
	// sweep after the 5-minute grace period.
	var latestRows []model.TelemetryLatest
	if err := i.DB.WithContext(ctx).Select("equipment_id, point_id").
		Where("last_seen_at >= ?", now.Add(-5*time.Minute)).Find(&latestRows).Error; err != nil {
		return err
	}
	if len(latestRows) == 0 {
		return nil
	}
	ids := make([]model.ID, 0, len(latestRows))
	for _, r := range latestRows {
		ids = append(ids, r.PointID)
	}
	var points []model.Point
	if err := i.DB.WithContext(ctx).Where("deleted_at IS NULL AND status = ? AND id IN ?", model.StatusEnabled, uniqueIDs(ids)).Find(&points).Error; err != nil {
		return err
	}
	for _, pt := range points {
		var cnt int64
		if err := i.DB.WithContext(ctx).Model(&model.TelemetryRaw{}).
			Where("equipment_id = ? AND point_id = ? AND ts >= ? AND ts < ? AND quality = ? AND quality_flag = ? AND mode = ?",
				pt.EquipmentID, pt.ID, start, end, model.TelemetryQualityGood, model.QualityFlagOK, model.TelemetryModeRealtime).
			Count(&cnt).Error; err != nil {
			return err
		}
		if cnt < 8 {
			var existing int64
			_ = i.DB.WithContext(ctx).Model(&model.QualityEvent{}).
				Where("equipment_id = ? AND point_id = ? AND type = ? AND ts >= ? AND ts < ?",
					pt.EquipmentID, pt.ID, model.QualityTypeWindowSkipped, start, end).Count(&existing).Error
			if existing == 0 {
				_, _ = i.createQualityEvent(ctx, pt.EquipmentID, &pt.ID, model.QualityTypeWindowSkipped, start, map[string]any{
					"expected": 10, "actual": cnt, "windowStart": start.Format(time.RFC3339), "windowSeconds": 10,
				}, "job-quality-"+fmt.Sprint(end.Unix()))
			}
		}
		// FLAT_VALUES is limited to the last minute rather than "the latest
		// 20 rows ever", so a sensor that stopped reporting cannot keep
		// producing 720k events/day from stale data.
		var rows []model.TelemetryRaw
		if err := i.DB.WithContext(ctx).
			Where("equipment_id = ? AND point_id = ? AND ts >= ? AND quality = ? AND quality_flag = ? AND mode = ?",
				pt.EquipmentID, pt.ID, now.Add(-time.Minute), model.TelemetryQualityGood, model.QualityFlagOK, model.TelemetryModeRealtime).
			Order("ts desc").Limit(20).Find(&rows).Error; err != nil {
			return err
		}
		if len(rows) < 20 {
			continue
		}
		minV, maxV := rows[0].Value, rows[0].Value
		for _, r := range rows[1:] {
			if r.Value < minV {
				minV = r.Value
			}
			if r.Value > maxV {
				maxV = r.Value
			}
		}
		if maxV-minV > 1e-9 {
			continue
		}
		var existing int64
		_ = i.DB.WithContext(ctx).Model(&model.QualityEvent{}).
			Where("equipment_id = ? AND point_id = ? AND type = ? AND created_at >= ?",
				pt.EquipmentID, pt.ID, model.QualityTypeFlatValues, now.Add(-60*time.Second)).Count(&existing).Error
		if existing == 0 {
			_, _ = i.createQualityEvent(ctx, pt.EquipmentID, &pt.ID, model.QualityTypeFlatValues, rows[0].TS, map[string]any{
				"sensorAnomaly": true, "diagnosisPending": true, "sampleCount": 20, "value": rows[0].Value,
			}, "job-quality-"+fmt.Sprint(end.Unix()))
		}
	}
	return nil
}

// RunOfflineCheck is the 10 s offline job (BR-30/B-03). Heartbeats never
// refresh last_seen_at, so they can never mask an offline device.
func (i *Ingestor) RunOfflineCheck(ctx context.Context, now time.Time) error {
	var latestRows []model.TelemetryLatest
	if err := i.DB.WithContext(ctx).Model(&model.TelemetryLatest{}).
		Select("equipment_id, last_seen_at").Find(&latestRows).Error; err != nil {
		return err
	}
	lastSeen := map[model.ID]time.Time{}
	for _, r := range latestRows {
		if r.LastSeenAt.After(lastSeen[r.EquipmentID]) {
			lastSeen[r.EquipmentID] = r.LastSeenAt.UTC()
		}
	}
	offlineCount := 0
	for eqID, seen := range lastSeen {
		a := struct {
			EquipmentID model.ID
			LastSeen    time.Time
		}{eqID, seen}
		if now.Sub(a.LastSeen) <= i.OfflineAfter {
			continue
		}
		offlineCount++
		var eq model.Equipment
		if err := i.DB.WithContext(ctx).Select("id", "org_id").Where("id = ? AND deleted_at IS NULL", a.EquipmentID).First(&eq).Error; err != nil {
			continue
		}
		dedup := alarm.DedupKey(a.EquipmentID.String(), "", "OFFLINE", model.AlarmTypeOffline, model.LevelAlarm, now)
		var existing int64
		if err := i.DB.WithContext(ctx).Model(&model.Alarm{}).Where("dedup_key = ?", dedup).Count(&existing).Error; err != nil {
			return err
		}
		if existing == 0 {
			created := now.UTC()
			row := model.Alarm{
				DedupKey: dedup, EquipmentID: a.EquipmentID, ParamCode: "OFFLINE",
				AlarmType: model.AlarmTypeOffline, Level: model.LevelAlarm, Status: model.AlarmStatusOpen,
				Value: 0, FirstTS: a.LastSeen, LastTS: created, OccurrenceCount: 1,
				ScoreDelta: 0, Version: 1, CreatedAt: created, UpdatedAt: created,
			}
			if err := i.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
				if err := tx.Create(&row).Error; err != nil {
					return err
				}
				return tx.Create(&model.AlarmChange{AlarmID: row.ID, ChangeType: model.ChangeCreated, CreatedAt: created}).Error
			}); err != nil {
				return err
			}
			if i.Metrics != nil {
				i.Metrics.AlarmsCreated.WithLabelValues(model.LevelAlarm, model.AlarmTypeOffline).Inc()
			}
			i.Log.Info("offline_alarm_created", "deviceId", a.EquipmentID.String(), "lastSeenAt", a.LastSeen.Format(time.RFC3339Nano), "alarmId", row.ID.String())
		}
		dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		var qCount int64
		_ = i.DB.WithContext(ctx).Model(&model.QualityEvent{}).
			Where("equipment_id = ? AND type = ? AND ts >= ?", a.EquipmentID, model.QualityTypeOffline, dayStart).Count(&qCount).Error
		if qCount == 0 {
			_, _ = i.createQualityEvent(ctx, a.EquipmentID, nil, model.QualityTypeOffline, now, map[string]any{
				"lastSeenAt": a.LastSeen.Format(time.RFC3339Nano), "thresholdSeconds": int(i.OfflineAfter.Seconds()),
			}, "job-offline-"+fmt.Sprint(now.Unix()))
		}
	}
	if i.Metrics != nil {
		i.Metrics.OfflineDevices.Set(float64(offlineCount))
	}
	return nil
}
