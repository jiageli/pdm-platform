package telemetry

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/jiageli/pdm-platform/backend/internal/config"
	"github.com/jiageli/pdm-platform/backend/internal/model"
	"github.com/jiageli/pdm-platform/backend/internal/timeseries"
)

type fixture struct {
	db   *gorm.DB
	ing  *Ingestor
	ts   *timeseries.SQLTimeSeriesStore
	eqID model.ID
	ptID model.ID
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "ingest.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent), TranslateError: true,
		NowFunc: func() time.Time { return time.Now().UTC() },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(
		&model.Equipment{}, &model.Parameter{}, &model.Sensor{}, &model.Point{}, &model.Threshold{},
		&model.TelemetryRaw{}, &model.TelemetryLatest{}, &model.TelemetryIngestBatch{}, &model.TelemetryRollup1m{},
		&model.Alarm{}, &model.AlarmChange{}, &model.HealthScore{}, &model.HealthDeduction{}, &model.HealthRule{},
		&model.QualityEvent{}, &model.CollectorHeartbeat{}, &model.DeviceCredential{},
	); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	eq := model.Equipment{OrgID: 1, Code: "T-EQ", Name: "T-EQ", Type: model.EquipmentTypePUMP, Status: model.EquipmentStatusRunning, HealthStatus: model.HealthHealthy, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := db.Create(&eq).Error; err != nil {
		t.Fatal(err)
	}
	param := model.Parameter{ParamCode: "T_VIB", Name: "振动", Unit: "mm/s", ValueType: model.ValueTypeFloat, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := db.Create(&param).Error; err != nil {
		t.Fatal(err)
	}
	minV, maxV := 0.0, 200.0
	param.RangeMin, param.RangeMax = &minV, &maxV
	if err := db.Save(&param).Error; err != nil {
		t.Fatal(err)
	}
	sn := model.Sensor{SensorSN: "T-SN", Type: "VIBRATION", EquipmentID: &eq.ID, OrgID: &eq.OrgID, Status: model.StatusEnabled, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := db.Create(&sn).Error; err != nil {
		t.Fatal(err)
	}
	pt := model.Point{EquipmentID: eq.ID, PointCode: "T-PT", Name: "T-PT", SensorID: sn.ID, ParamCode: param.ParamCode, Status: model.StatusEnabled, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := db.Create(&pt).Error; err != nil {
		t.Fatal(err)
	}
	for idx, lvl := range []string{model.LevelWarning, model.LevelAlarm, model.LevelCritical, model.LevelStop} {
		th := model.Threshold{PointID: pt.ID, Level: lvl, Direction: model.DirectionHigh, Op: model.OpGT, Value: float64(70 + idx*10), DurationPoints: 3, Enabled: true, Version: 1, CreatedAt: now, UpdatedAt: now}
		if err := db.Create(&th).Error; err != nil {
			t.Fatal(err)
		}
	}
	cfg := &config.Config{TelemetryMaxBatch: 1000, TSRetentionDays: 90, AlarmMinPoints: 3, OfflineSeconds: 60}
	ts := timeseries.NewSQLTimeSeriesStore(db, 90, 400)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return &fixture{db: db, ing: New(db, ts, cfg, log), ts: ts, eqID: eq.ID, ptID: pt.ID}
}

func tsAt(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }

// TestBackfill24hNoHistoricalAlarm is the executable B-04 contract: 24 h of
// BACKFILL fills the trend, never updates latest and never creates alarms.
func TestBackfill24hNoHistoricalAlarm(t *testing.T) {
	f := newFixture(t)
	now := time.Now().UTC().Truncate(time.Second)
	start := now.Add(-24 * time.Hour)
	total := 24 * 3600
	batchSize := 1000
	for offset := 0; offset < total; offset += batchSize {
		n := batchSize
		if offset+n > total {
			n = total - offset
		}
		pts := make([]model.TelemetryPointIn, 0, n)
		for j := 0; j < n; j++ {
			ts := start.Add(time.Duration(offset+j) * time.Second)
			v := 10.0
			pts = append(pts, model.TelemetryPointIn{PointID: f.ptID.String(), TS: tsAt(ts), Value: &v, Quality: model.TelemetryQualityGood})
		}
		res, aerr := f.ing.Ingest(context.Background(), model.TelemetryBatchRequest{
			BatchID: fmt.Sprintf("backfill-%06d", offset/batchSize), Mode: model.TelemetryModeBackfill,
			DeviceID: f.eqID.String(), Points: pts,
		}, fmt.Sprintf("req-%d", offset))
		if aerr != nil {
			t.Fatalf("backfill batch %d: %v", offset, aerr)
		}
		if res.Accepted != n {
			t.Fatalf("backfill batch %d accepted=%d want %d", offset, res.Accepted, n)
		}
	}
	series, err := f.ts.QueryRange(context.Background(), f.eqID.String(), f.ptID.String(), start, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(series.Samples) != total {
		t.Fatalf("backfill series len=%d want %d", len(series.Samples), total)
	}
	var latest int64
	if err := f.db.Model(&model.TelemetryLatest{}).Where("equipment_id = ?", f.eqID).Count(&latest).Error; err != nil {
		t.Fatal(err)
	}
	if latest != 0 {
		t.Fatalf("BACKFILL must not update latest, got %d rows", latest)
	}
	var alarms int64
	if err := f.db.Model(&model.Alarm{}).Count(&alarms).Error; err != nil {
		t.Fatal(err)
	}
	if alarms != 0 {
		t.Fatalf("BACKFILL created %d historical alarms", alarms)
	}
}

// TestIngest500Points1Hz10Min is the executable B-12 contract: 500 points ×
// 1 Hz × 10 min (300k points) with 0 loss/duplication and p95 batch ≤1 s.
func TestIngest500Points1Hz10Min(t *testing.T) {
	f := newFixture(t)
	// Create 499 additional points so the fixture has 500.
	now := time.Now().UTC().Truncate(time.Second)
	pointIDs := []model.ID{f.ptID}
	for n := 1; n < 500; n++ {
		pt := model.Point{EquipmentID: f.eqID, PointCode: fmt.Sprintf("T-PT-%03d", n), Name: fmt.Sprintf("T-PT-%03d", n), SensorID: 1, ParamCode: "T_VIB", Status: model.StatusEnabled, Version: 1, CreatedAt: now, UpdatedAt: now}
		if err := f.db.Create(&pt).Error; err != nil {
			t.Fatal(err)
		}
		pointIDs = append(pointIDs, pt.ID)
	}
	const seconds = 600
	start := now.Add(-time.Duration(seconds) * time.Second)
	total := 0
	latencies := make([]time.Duration, 0, 300)
	batchNo := 0
	for sec := 0; sec < seconds; sec += 2 {
		pts := make([]model.TelemetryPointIn, 0, 1000)
		for _, pid := range pointIDs {
			for k := 0; k < 2; k++ {
				ts := start.Add(time.Duration(sec+k) * time.Second)
				v := float64((sec+k)%60) + 0.5
				pts = append(pts, model.TelemetryPointIn{PointID: pid.String(), TS: tsAt(ts), Value: &v, Quality: model.TelemetryQualityGood})
			}
		}
		sort.Slice(pts, func(a, b int) bool { return pts[a].TS < pts[b].TS })
		began := time.Now()
		res, aerr := f.ing.Ingest(context.Background(), model.TelemetryBatchRequest{
			BatchID: fmt.Sprintf("perf-%06d", batchNo), Mode: model.TelemetryModeRealtime,
			DeviceID: f.eqID.String(), Points: pts,
		}, fmt.Sprintf("perf-req-%d", batchNo))
		latencies = append(latencies, time.Since(began))
		if aerr != nil {
			t.Fatalf("perf batch %d: %v", batchNo, aerr)
		}
		if res.Accepted != len(pts) || res.Rejected != 0 {
			t.Fatalf("perf batch %d accepted=%d rejected=%d want %d/0", batchNo, res.Accepted, res.Rejected, len(pts))
		}
		total += len(pts)
		batchNo++
	}
	if total != 500*seconds {
		t.Fatalf("pushed %d points want %d", total, 500*seconds)
	}
	var rawCount, distinctCount int64
	if err := f.db.Model(&model.TelemetryRaw{}).Where("equipment_id = ?", f.eqID).Count(&rawCount).Error; err != nil {
		t.Fatal(err)
	}
	if err := f.db.Model(&model.TelemetryRaw{}).Where("equipment_id = ?", f.eqID).
		Select("COUNT(DISTINCT point_id, ts)").Scan(&distinctCount).Error; err != nil {
		// SQLite supports COUNT(DISTINCT a,b) via SELECT COUNT(*) FROM (SELECT DISTINCT ...).
		row := f.db.Raw("SELECT COUNT(*) FROM (SELECT DISTINCT point_id, ts FROM telemetry_raw WHERE equipment_id = ?)", f.eqID).Row()
		if err := row.Scan(&distinctCount); err != nil {
			t.Fatal(err)
		}
	}
	if rawCount != int64(total) || distinctCount != int64(total) {
		t.Fatalf("raw=%d distinct=%d want %d (lost/duplicated)", rawCount, distinctCount, total)
	}
	var latestCount int64
	if err := f.db.Model(&model.TelemetryLatest{}).Where("equipment_id = ?", f.eqID).Count(&latestCount).Error; err != nil {
		t.Fatal(err)
	}
	if latestCount != 500 {
		t.Fatalf("latest rows=%d want 500", latestCount)
	}
	sort.Slice(latencies, func(a, b int) bool { return latencies[a] < latencies[b] })
	p95 := latencies[int(float64(len(latencies))*0.95)-1]
	t.Logf("batches=%d points=%d raw=%d distinct=%d p95=%s max=%s", batchNo, total, rawCount, distinctCount, p95, latencies[len(latencies)-1])
	if p95 > time.Second {
		t.Fatalf("p95 batch latency %s exceeds 1s", p95)
	}
}
