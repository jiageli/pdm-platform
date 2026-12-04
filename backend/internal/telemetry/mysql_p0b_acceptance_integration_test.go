//go:build integration

package telemetry

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"math"
	"sort"
	"testing"
	"time"

	"github.com/jiageli/pdm-platform/backend/internal/config"
	"github.com/jiageli/pdm-platform/backend/internal/model"
	"github.com/jiageli/pdm-platform/backend/internal/timeseries"
)

// TestBackfill24hMySQL is B-04 on real MySQL: 24 h of 1 Hz BACKFILL fills the
// trend, never touches telemetry_latest and never creates a historical alarm.
func TestBackfill24hMySQL(t *testing.T) {
	db := openMySQLTestDB(t)
	cleanTelemetryTables(t, db)
	now := time.Now().UTC().Truncate(time.Second)
	eq := model.Equipment{OrgID: 1, Code: fmt.Sprintf("BF-EQ-%d", now.UnixNano()), Name: "BF-EQ",
		Type: model.EquipmentTypePUMP, Status: model.EquipmentStatusRunning, HealthStatus: model.HealthHealthy,
		Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := db.Create(&eq).Error; err != nil {
		t.Fatal(err)
	}
	param := model.Parameter{ParamCode: fmt.Sprintf("BF_VIB_%d", now.UnixNano()), Name: "振动", Unit: "mm/s",
		ValueType: model.ValueTypeFloat, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := db.Create(&param).Error; err != nil {
		t.Fatal(err)
	}
	pt := model.Point{EquipmentID: eq.ID, PointCode: fmt.Sprintf("BF-PT-%d", now.UnixNano()), Name: "BF-PT",
		SensorID: model.ID(now.UnixNano()), ParamCode: param.ParamCode, Status: model.StatusEnabled, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := db.Create(&pt).Error; err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{TelemetryMaxBatch: 1000, TSRetentionDays: 90, AlarmMinPoints: 3, OfflineSeconds: 60,
		TSArchiveDir: t.TempDir(), RollupWindowMinutes: 10, QualityRetentionDays: 30}
	ts := timeseries.NewSQLTimeSeriesStore(db, 90, 400)
	ing := New(db, ts, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	start := now.Add(-24 * time.Hour)
	ctx := context.Background()
	total := 24 * 3600
	const batchSize = 1000
	for offset := 0; offset < total; offset += batchSize {
		n := batchSize
		if offset+n > total {
			n = total - offset
		}
		pts := make([]model.TelemetryPointIn, 0, n)
		for j := 0; j < n; j++ {
			v := 10.0
			pts = append(pts, model.TelemetryPointIn{PointID: pt.ID.String(),
				TS: start.Add(time.Duration(offset+j) * time.Second).Format(time.RFC3339Nano), Value: &v, Quality: model.TelemetryQualityGood})
		}
		res, aerr := ing.Ingest(ctx, model.TelemetryBatchRequest{
			BatchID: fmt.Sprintf("bf-%06d", offset/batchSize), Mode: model.TelemetryModeBackfill,
			DeviceID: eq.ID.String(), Points: pts,
		}, "bf")
		if aerr != nil {
			t.Fatalf("backfill batch %d: %v", offset, aerr)
		}
		if res.Accepted != n {
			t.Fatalf("backfill accepted=%d want %d", res.Accepted, n)
		}
	}
	series, err := ts.QueryRange(ctx, eq.ID.String(), pt.ID.String(), start, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(series.Samples) != total {
		t.Fatalf("backfill samples=%d want %d", len(series.Samples), total)
	}
	if n := countRows(t, db, "telemetry_latest", "equipment_id = ?", eq.ID); n != 0 {
		t.Fatalf("BACKFILL updated latest: %d rows", n)
	}
	if n := countRows(t, db, "alarms", "equipment_id = ?", eq.ID); n != 0 {
		t.Fatalf("BACKFILL created historical alarms: %d", n)
	}
	t.Logf("B-04 MySQL backfill samples=%d latest=%d alarms=0", len(series.Samples), 0)
}

// TestIngest500Points1Hz10MinMySQL is B-12 on real MySQL: 500 points x 1 Hz x
// 10 min = 300,000 points in 300 batches of 1000, zero loss/duplication and
// p95 batch latency < 1 s.
func TestIngest500Points1Hz10MinMySQL(t *testing.T) {
	db := openMySQLTestDB(t)
	cleanTelemetryTables(t, db)
	now := time.Now().UTC().Truncate(time.Second)
	eq := model.Equipment{OrgID: 1, Code: fmt.Sprintf("B12-EQ-%d", now.UnixNano()), Name: "B12-EQ",
		Type: model.EquipmentTypePUMP, Status: model.EquipmentStatusRunning, HealthStatus: model.HealthHealthy,
		Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := db.Create(&eq).Error; err != nil {
		t.Fatal(err)
	}
	param := model.Parameter{ParamCode: fmt.Sprintf("B12_VIB_%d", now.UnixNano()), Name: "振动", Unit: "mm/s",
		ValueType: model.ValueTypeFloat, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := db.Create(&param).Error; err != nil {
		t.Fatal(err)
	}
	points := make([]model.Point, 0, 500)
	for i := 0; i < 500; i++ {
		points = append(points, model.Point{EquipmentID: eq.ID, PointCode: fmt.Sprintf("B12-PT-%03d", i),
			Name: "B12-PT", SensorID: model.ID(now.UnixNano()) + model.ID(i), ParamCode: param.ParamCode, Status: model.StatusEnabled, Version: 1,
			CreatedAt: now, UpdatedAt: now})
	}
	if err := db.CreateInBatches(points, 100).Error; err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{TelemetryMaxBatch: 1000, TSRetentionDays: 90, AlarmMinPoints: 3, OfflineSeconds: 60,
		TSArchiveDir: t.TempDir(), RollupWindowMinutes: 10, QualityRetentionDays: 30}
	ts := timeseries.NewSQLTimeSeriesStore(db, 90, 400)
	ing := New(db, ts, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ctx := context.Background()
	lat := make([]time.Duration, 0, 300)
	accepted := 0
	base := now.Add(-10 * time.Minute)
	for sec := 0; sec < 600; sec += 2 {
		pts := make([]model.TelemetryPointIn, 0, 1000)
		for _, p := range points {
			for d := 0; d < 2; d++ {
				v := 10.0 + float64((sec+d)%50)
				pts = append(pts, model.TelemetryPointIn{PointID: p.ID.String(),
					TS: base.Add(time.Duration(sec+d) * time.Second).Format(time.RFC3339Nano), Value: &v, Quality: model.TelemetryQualityGood})
			}
		}
		started := time.Now()
		res, aerr := ing.Ingest(ctx, model.TelemetryBatchRequest{
			BatchID: fmt.Sprintf("b12-%04d", sec/2), Mode: model.TelemetryModeRealtime,
			DeviceID: eq.ID.String(), Points: pts,
		}, "b12")
		lat = append(lat, time.Since(started))
		if aerr != nil {
			t.Fatalf("batch %d: %v", sec/2, aerr)
		}
		if res.Accepted != 1000 || res.Duplicates != 0 {
			t.Fatalf("batch %d accepted=%d duplicates=%d", sec/2, res.Accepted, res.Duplicates)
		}
		accepted += res.Accepted
	}
	if accepted != 300000 {
		t.Fatalf("accepted=%d want 300000", accepted)
	}
	if n := countRows(t, db, "telemetry_raw", "equipment_id = ?", eq.ID); n != 300000 {
		t.Fatalf("raw rows=%d want 300000", n)
	}
	var distinct int64
	if err := db.Raw("SELECT COUNT(*) FROM (SELECT DISTINCT equipment_id,point_id,ts FROM telemetry_raw WHERE equipment_id = ?) x", eq.ID).Scan(&distinct).Error; err != nil {
		t.Fatal(err)
	}
	if distinct != 300000 {
		t.Fatalf("distinct rows=%d want 300000", distinct)
	}
	if n := countRows(t, db, "telemetry_latest", "equipment_id = ?", eq.ID); n != 500 {
		t.Fatalf("latest rows=%d want 500", n)
	}
	sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] })
	p95 := lat[int(math.Ceil(0.95*float64(len(lat))))-1]
	if p95 > time.Second {
		t.Fatalf("p95=%s exceeds 1s", p95)
	}
	t.Logf("B-12 MySQL batches=%d points=%d distinct=%d latest=%d p95=%s max=%s", len(lat), accepted, distinct, 500, p95, lat[len(lat)-1])
}
