// Package timeseries owns the storage boundary for P0-B telemetry. P0-B ships
// a MySQL 8 partitioned implementation plus an in-memory implementation used by
// tests; a future TSDB only needs to implement TimeSeriesStore.
package timeseries

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"

	"github.com/jiageli/pdm-platform/backend/internal/model"
)

type Point struct {
	DeviceID string
	PointID  string
	TS       time.Time
	Value    float64
	Quality  string
	Flag     string
	Mode     string
	BatchID  string
}

type Sample struct {
	TS    time.Time
	Value float64
	Min   float64
	Max   float64
	Count int
}

type Series struct {
	DeviceID  string
	PointID   string
	Unit      string
	Samples   []Sample
	Truncated bool
}

type Reject struct {
	Index   int
	PointID string
	Reason  string
	Message string
}

type WriteResult struct {
	Accepted   int
	Rejected   int
	Duplicates int
	OutOfOrder int
	Reasons    []Reject
}

type RetentionPolicy struct {
	RawDays        int
	RollupDays     int
	ArchiveMonthly bool
}

// TimeSeriesStore is the stable storage contract required by the P0-A review.
// Handlers and services only use this interface; they never build raw SQL.
type TimeSeriesStore interface {
	WriteBatch(ctx context.Context, points []Point) (WriteResult, error)
	QueryRange(ctx context.Context, deviceID, pointID string, from, to time.Time) (Series, error)
	Downsample(series Series, interval time.Duration) (Series, error)
	Retention(days int) (RetentionPolicy, error)
}

// Prober is an optional health capability. It is deliberately not part of
// TimeSeriesStore so a future TSDB can implement the contract alone.
type Prober interface {
	Ping(ctx context.Context) error
}

// ---------------------------------------------------------------------------
// SQL implementation (MySQL 8 in production, SQLite in local/test).
// ---------------------------------------------------------------------------

type SQLTimeSeriesStore struct {
	db         *gorm.DB
	rawDays    int
	rollupDays int
}

func NewSQLTimeSeriesStore(db *gorm.DB, rawDays, rollupDays int) *SQLTimeSeriesStore {
	if rawDays <= 0 {
		rawDays = 90
	}
	if rollupDays <= 0 {
		rollupDays = 400
	}
	return &SQLTimeSeriesStore{db: db, rawDays: rawDays, rollupDays: rollupDays}
}

// NewMySQLTimeSeriesStore keeps the name used by design.md §4. It works with
// either MySQL 8 or SQLite, selected from the GORM dialector.
func NewMySQLTimeSeriesStore(db *gorm.DB, rawDays, rollupDays int) *SQLTimeSeriesStore {
	return NewSQLTimeSeriesStore(db, rawDays, rollupDays)
}

func (s *SQLTimeSeriesStore) Ping(ctx context.Context) error {
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}

func (s *SQLTimeSeriesStore) WriteBatch(ctx context.Context, points []Point) (WriteResult, error) {
	res := WriteResult{Reasons: []Reject{}}
	if len(points) == 0 {
		return res, nil
	}
	rows := make([]rawRow, 0, len(points))
	for i, p := range points {
		eqID, err := model.ParseID(p.DeviceID)
		if err != nil {
			return res, fmt.Errorf("invalid device id %q: %w", p.DeviceID, err)
		}
		ptID, err := model.ParseID(p.PointID)
		if err != nil {
			return res, fmt.Errorf("invalid point id %q: %w", p.PointID, err)
		}
		mode := p.Mode
		if mode == "" {
			mode = model.TelemetryModeRealtime
		}
		quality := p.Quality
		if quality == "" {
			quality = model.TelemetryQualityGood
		}
		flag := p.Flag
		if flag == "" {
			flag = model.QualityFlagOK
		}
		ts := p.TS.UTC().Truncate(time.Millisecond)
		rows = append(rows, rawRow{
			index: i, equipment: eqID, point: ptID, ts: ts, value: p.Value,
			quality: quality, flag: flag, mode: mode, batchID: p.BatchID,
			key: rawKey(eqID, ptID, ts),
		})
	}

	// Duplicate detection must happen before the INSERT: a post-insert probe
	// cannot distinguish rows inserted by this call from pre-existing rows.
	existing, err := s.existingKeys(ctx, rows)
	if err != nil {
		return res, err
	}
	duplicate := make(map[int]bool)
	for _, r := range rows {
		if existing[r.key] {
			duplicate[r.index] = true
			res.Duplicates++
			res.Rejected++
			res.Reasons = append(res.Reasons, Reject{Index: r.index, PointID: r.point.String(), Reason: model.RejectDuplicate, Message: "同 (pointId,ts) 已存在"})
		}
	}

	now := time.Now().UTC()
	inserted := 0
	for start := 0; start < len(rows); start += 100 {
		end := start + 100
		if end > len(rows) {
			end = len(rows)
		}
		pending := make([]rawRow, 0, len(rows[start:end]))
		for _, r := range rows[start:end] {
			if !duplicate[r.index] {
				pending = append(pending, r)
			}
		}
		if len(pending) == 0 {
			continue
		}
		var b strings.Builder
		args := make([]any, 0, len(pending)*9)
		if s.db.Dialector.Name() == "mysql" {
			b.WriteString("INSERT IGNORE INTO telemetry_raw (equipment_id, point_id, ts, value, quality, quality_flag, mode, batch_id, created_at) VALUES ")
		} else {
			b.WriteString("INSERT OR IGNORE INTO telemetry_raw (equipment_id, point_id, ts, value, quality, quality_flag, mode, batch_id, created_at) VALUES ")
		}
		for i, r := range pending {
			if i > 0 {
				b.WriteString(",")
			}
			b.WriteString("(?,?,?,?,?,?,?,?,?)")
			args = append(args, r.equipment, r.point, r.ts, r.value, r.quality, r.flag, r.mode, r.batchID, now)
		}
		tx := s.db.WithContext(ctx).Exec(b.String(), args...)
		if tx.Error != nil {
			return res, fmt.Errorf("insert telemetry_raw: %w", tx.Error)
		}
		inserted += int(tx.RowsAffected)
	}
	res.Accepted = inserted

	// Count only actually inserted out-of-order rows.
	for _, r := range rows {
		if r.flag == model.QualityFlagOutOfOrder && !duplicate[r.index] {
			res.OutOfOrder++
		}
	}

	// A single multi-row upsert per chunk keeps latest fresh within the 1 s
	// budget even when a 1000-point batch touches 500 distinct points.
	latest := map[string]Point{}
	for _, r := range rows {
		if r.mode == model.TelemetryModeBackfill || r.flag == model.QualityFlagOutOfOrder {
			continue
		}
		key := r.equipment.String() + "|" + r.point.String()
		cur, ok := latest[key]
		if !ok || r.ts.After(cur.TS) {
			latest[key] = Point{
				DeviceID: r.equipment.String(), PointID: r.point.String(), TS: r.ts,
				Value: r.value, Quality: r.quality, Flag: r.flag, Mode: r.mode,
			}
		}
	}
	if err := s.upsertLatest(ctx, latest, now); err != nil {
		return res, err
	}
	return res, nil
}

type rawRow struct {
	index     int
	equipment model.ID
	point     model.ID
	ts        time.Time
	value     float64
	quality   string
	flag      string
	mode      string
	batchID   string
	key       string
}

func (s *SQLTimeSeriesStore) existingKeys(ctx context.Context, rows []rawRow) (map[string]bool, error) {
	out := map[string]bool{}
	if len(rows) == 0 {
		return out, nil
	}
	eqSet := map[model.ID]bool{}
	ptSet := map[model.ID]bool{}
	minTS, maxTS := rows[0].ts, rows[0].ts
	for _, r := range rows {
		eqSet[r.equipment] = true
		ptSet[r.point] = true
		if r.ts.Before(minTS) {
			minTS = r.ts
		}
		if r.ts.After(maxTS) {
			maxTS = r.ts
		}
	}
	eqs := make([]model.ID, 0, len(eqSet))
	pts := make([]model.ID, 0, len(ptSet))
	for id := range eqSet {
		eqs = append(eqs, id)
	}
	for id := range ptSet {
		pts = append(pts, id)
	}
	var found []struct {
		EquipmentID model.ID
		PointID     model.ID
		TS          time.Time
	}
	if err := s.db.WithContext(ctx).Model(&model.TelemetryRaw{}).
		Select("equipment_id, point_id, ts").
		Where("equipment_id IN ? AND point_id IN ? AND ts >= ? AND ts <= ?", eqs, pts, minTS, maxTS).
		Find(&found).Error; err != nil {
		return nil, fmt.Errorf("query duplicate telemetry: %w", err)
	}
	for _, f := range found {
		out[rawKey(f.EquipmentID, f.PointID, f.TS)] = true
	}
	return out, nil
}

func (s *SQLTimeSeriesStore) upsertLatest(ctx context.Context, latest map[string]Point, now time.Time) error {
	if len(latest) == 0 {
		return nil
	}
	points := make([]Point, 0, len(latest))
	for _, p := range latest {
		points = append(points, p)
	}
	sort.Slice(points, func(i, j int) bool {
		if points[i].DeviceID != points[j].DeviceID {
			return points[i].DeviceID < points[j].DeviceID
		}
		return points[i].PointID < points[j].PointID
	})
	mysql := s.db.Dialector.Name() == "mysql"
	for start := 0; start < len(points); start += 100 {
		end := start + 100
		if end > len(points) {
			end = len(points)
		}
		chunk := points[start:end]
		var b strings.Builder
		args := make([]any, 0, len(chunk)*7)
		if mysql {
			b.WriteString("INSERT INTO telemetry_latest (equipment_id, point_id, ts, value, quality, last_seen_at, updated_at) VALUES ")
		} else {
			b.WriteString("INSERT INTO telemetry_latest (equipment_id, point_id, ts, value, quality, last_seen_at, updated_at) VALUES ")
		}
		for i, p := range chunk {
			if i > 0 {
				b.WriteString(",")
			}
			b.WriteString("(?,?,?,?,?,?,?)")
			args = append(args, p.DeviceID, p.PointID, p.TS, p.Value, p.Quality, p.TS, now)
		}
		if mysql {
			b.WriteString(` ON DUPLICATE KEY UPDATE
 ts = IF(VALUES(ts) > ts, VALUES(ts), ts),
 value = IF(VALUES(ts) > ts, VALUES(value), value),
 quality = IF(VALUES(ts) > ts, VALUES(quality), quality),
 last_seen_at = IF(VALUES(ts) > ts, VALUES(last_seen_at), last_seen_at),
 updated_at = IF(VALUES(ts) > ts, VALUES(updated_at), updated_at)`)
		} else {
			b.WriteString(` ON CONFLICT(equipment_id, point_id) DO UPDATE SET
 ts = excluded.ts, value = excluded.value, quality = excluded.quality,
 last_seen_at = excluded.last_seen_at, updated_at = excluded.updated_at
 WHERE excluded.ts > telemetry_latest.ts`)
		}
		if err := s.db.WithContext(ctx).Exec(b.String(), args...).Error; err != nil {
			return fmt.Errorf("upsert telemetry_latest: %w", err)
		}
	}
	return nil
}

func (s *SQLTimeSeriesStore) QueryRange(ctx context.Context, deviceID, pointID string, from, to time.Time) (Series, error) {
	out := Series{DeviceID: deviceID, PointID: pointID, Samples: []Sample{}}
	if to.Before(from) {
		return out, fmt.Errorf("to must not be before from")
	}
	var rows []model.TelemetryRaw
	if err := s.db.WithContext(ctx).
		Where("equipment_id = ? AND point_id = ? AND ts >= ? AND ts <= ?", deviceID, pointID, from.UTC(), to.UTC()).
		Order("ts asc").Find(&rows).Error; err != nil {
		return out, fmt.Errorf("query telemetry range: %w", err)
	}
	for _, r := range rows {
		out.Samples = append(out.Samples, Sample{TS: r.TS.UTC(), Value: r.Value, Min: r.Value, Max: r.Value, Count: 1})
	}
	return out, nil
}

func (s *SQLTimeSeriesStore) Downsample(series Series, interval time.Duration) (Series, error) {
	return downsample(series, interval)
}

// Latest returns the latest accepted in-order point for a device/point.
func (s *SQLTimeSeriesStore) Latest(ctx context.Context, deviceID, pointID string) (Point, bool, error) {
	var row model.TelemetryLatest
	err := s.db.WithContext(ctx).Where("equipment_id = ? AND point_id = ?", deviceID, pointID).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return Point{}, false, nil
	}
	if err != nil {
		return Point{}, false, err
	}
	return Point{DeviceID: deviceID, PointID: pointID, TS: row.TS.UTC(), Value: row.Value, Quality: row.Quality, Flag: model.QualityFlagOK, Mode: model.TelemetryModeRealtime}, true, nil
}

func (s *SQLTimeSeriesStore) Retention(days int) (RetentionPolicy, error) {
	if days <= 0 {
		days = s.rawDays
	}
	rollup := s.rollupDays
	if rollup < days {
		rollup = days
	}
	return RetentionPolicy{RawDays: days, RollupDays: rollup, ArchiveMonthly: true}, nil
}

func rawKey(eq, pt model.ID, ts time.Time) string {
	return eq.String() + "|" + pt.String() + "|" + ts.UTC().Truncate(time.Millisecond).Format(time.RFC3339Nano)
}

// ---------------------------------------------------------------------------
// In-memory implementation (unit tests and explicit dev fallback).
// ---------------------------------------------------------------------------

type MemoryTimeSeriesStore struct {
	mu      sync.RWMutex
	raw     map[string]Point
	latest  map[string]Point
	rawDays int
	rollup  int
}

func NewMemoryTimeSeriesStore() *MemoryTimeSeriesStore {
	return &MemoryTimeSeriesStore{raw: map[string]Point{}, latest: map[string]Point{}, rawDays: 90, rollup: 400}
}

func (m *MemoryTimeSeriesStore) Ping(context.Context) error { return nil }

func (m *MemoryTimeSeriesStore) WriteBatch(_ context.Context, points []Point) (WriteResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	res := WriteResult{Reasons: []Reject{}}
	for i, p := range points {
		mode := p.Mode
		if mode == "" {
			mode = model.TelemetryModeRealtime
		}
		flag := p.Flag
		if flag == "" {
			flag = model.QualityFlagOK
		}
		ts := p.TS.UTC().Truncate(time.Millisecond)
		key := rawKeyString(p.DeviceID, p.PointID, ts)
		if _, exists := m.raw[key]; exists {
			res.Duplicates++
			res.Rejected++
			res.Reasons = append(res.Reasons, Reject{Index: i, PointID: p.PointID, Reason: model.RejectDuplicate, Message: "同 (pointId,ts) 已存在"})
			continue
		}
		p.TS, p.Mode, p.Flag = ts, mode, flag
		if p.Quality == "" {
			p.Quality = model.TelemetryQualityGood
		}
		m.raw[key] = p
		res.Accepted++
		if flag == model.QualityFlagOutOfOrder {
			res.OutOfOrder++
		}
		if mode == model.TelemetryModeBackfill || flag == model.QualityFlagOutOfOrder {
			continue
		}
		lk := p.DeviceID + "|" + p.PointID
		if cur, ok := m.latest[lk]; !ok || ts.After(cur.TS) {
			m.latest[lk] = p
		}
	}
	return res, nil
}

func (m *MemoryTimeSeriesStore) QueryRange(_ context.Context, deviceID, pointID string, from, to time.Time) (Series, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := Series{DeviceID: deviceID, PointID: pointID, Samples: []Sample{}}
	if to.Before(from) {
		return out, fmt.Errorf("to must not be before from")
	}
	for _, p := range m.raw {
		if p.DeviceID != deviceID || p.PointID != pointID {
			continue
		}
		if p.TS.Before(from.UTC()) || p.TS.After(to.UTC()) {
			continue
		}
		out.Samples = append(out.Samples, Sample{TS: p.TS, Value: p.Value, Min: p.Value, Max: p.Value, Count: 1})
	}
	sort.Slice(out.Samples, func(i, j int) bool { return out.Samples[i].TS.Before(out.Samples[j].TS) })
	return out, nil
}

func (m *MemoryTimeSeriesStore) Downsample(series Series, interval time.Duration) (Series, error) {
	return downsample(series, interval)
}

func (m *MemoryTimeSeriesStore) Latest(_ context.Context, deviceID, pointID string) (Point, bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.latest[deviceID+"|"+pointID]
	return p, ok, nil
}

func (m *MemoryTimeSeriesStore) Retention(days int) (RetentionPolicy, error) {
	if days <= 0 {
		days = m.rawDays
	}
	rollup := m.rollup
	if rollup < days {
		rollup = days
	}
	return RetentionPolicy{RawDays: days, RollupDays: rollup, ArchiveMonthly: true}, nil
}

func rawKeyString(deviceID, pointID string, ts time.Time) string {
	return deviceID + "|" + pointID + "|" + ts.UTC().Truncate(time.Millisecond).Format(time.RFC3339Nano)
}

// ---------------------------------------------------------------------------
// Shared downsampling
// ---------------------------------------------------------------------------

func downsample(series Series, interval time.Duration) (Series, error) {
	if interval <= 0 {
		return series, fmt.Errorf("interval must be positive")
	}
	out := Series{DeviceID: series.DeviceID, PointID: series.PointID, Unit: series.Unit, Truncated: series.Truncated}
	if len(series.Samples) == 0 {
		out.Samples = []Sample{}
		return out, nil
	}
	type acc struct {
		sum   float64
		min   float64
		max   float64
		count int
		ts    time.Time
	}
	buckets := map[int64]*acc{}
	order := make([]int64, 0)
	for _, s := range series.Samples {
		b := s.TS.UTC().Truncate(interval)
		key := b.UnixNano()
		a, ok := buckets[key]
		if !ok {
			a = &acc{min: math.Inf(1), max: math.Inf(-1), ts: b}
			buckets[key] = a
			order = append(order, key)
		}
		a.sum += s.Value
		a.count += 1
		if s.Value < a.min {
			a.min = s.Value
		}
		if s.Value > a.max {
			a.max = s.Value
		}
	}
	sort.Slice(order, func(i, j int) bool { return order[i] < order[j] })
	out.Samples = make([]Sample, 0, len(order))
	for _, k := range order {
		a := buckets[k]
		out.Samples = append(out.Samples, Sample{TS: a.ts, Value: a.sum / float64(a.count), Min: a.min, Max: a.max, Count: a.count})
	}
	return out, nil
}

// CapSamples keeps the first N downsampled buckets and marks the series
// truncated, matching the OpenAPI maxPoints contract.
func CapSamples(series Series, max int) Series {
	if max <= 0 || len(series.Samples) <= max {
		return series
	}
	series.Samples = series.Samples[:max]
	series.Truncated = true
	return series
}

// ParseID is a small helper for callers that need a numeric identifier.
func ParseID(raw string) (model.ID, error) {
	if strings.TrimSpace(raw) == "" {
		return 0, fmt.Errorf("empty id")
	}
	n, err := strconv.ParseUint(strings.TrimSpace(raw), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid id %q", raw)
	}
	return model.ID(n), nil
}
