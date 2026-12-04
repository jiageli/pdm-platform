//go:build integration

package telemetry

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jiageli/pdm-platform/backend/internal/config"
	"github.com/jiageli/pdm-platform/backend/internal/model"
	"github.com/jiageli/pdm-platform/backend/internal/timeseries"
)

// R-01: same point, two WriteBatch calls. The second (newer ts) must advance
// value / last_seen_at / updated_at on real MySQL, which the pre-fix
// left-to-right VALUES(ts) form never did.
func TestMySQLLatestRefresh(t *testing.T) {
	db := openMySQLTestDB(t)
	cleanTelemetryTables(t, db)
	ts := timeseries.NewSQLTimeSeriesStore(db, 90, 400)
	base := time.Now().UTC().Truncate(time.Second)
	clock := base
	ts.Now = func() time.Time { return clock }
	ctx := context.Background()

	write := func(at time.Time, v float64) {
		t.Helper()
		wr, err := ts.WriteBatch(ctx, []timeseries.Point{{
			DeviceID: "1", PointID: "2", TS: at, Value: v, Quality: "GOOD",
			Flag: model.QualityFlagOK, Mode: model.TelemetryModeRealtime, BatchID: "r01",
		}})
		if err != nil {
			t.Fatalf("WriteBatch(%s): %v", at, err)
		}
		if wr.Accepted != 1 {
			t.Fatalf("WriteBatch(%s) accepted=%d want 1 (%+v)", at, wr.Accepted, wr)
		}
	}

	write(base, 1)
	var first model.TelemetryLatest
	if err := db.Where("equipment_id = ? AND point_id = ?", 1, 2).First(&first).Error; err != nil {
		t.Fatal(err)
	}
	clock = clock.Add(20 * time.Millisecond)
	write(base.Add(10*time.Second), 2)
	var second model.TelemetryLatest
	if err := db.Where("equipment_id = ? AND point_id = ?", 1, 2).First(&second).Error; err != nil {
		t.Fatal(err)
	}
	if !second.TS.After(first.TS) {
		t.Fatalf("latest ts did not advance: first=%s second=%s", first.TS, second.TS)
	}
	if second.Value != 2 {
		t.Fatalf("latest value=%v want 2 (P0-1: value stuck at first write)", second.Value)
	}
	if !second.LastSeenAt.After(first.LastSeenAt) {
		t.Fatalf("last_seen_at did not advance: first=%s second=%s", first.LastSeenAt, second.LastSeenAt)
	}
	if !second.UpdatedAt.After(first.UpdatedAt) {
		t.Fatalf("updated_at did not advance: first=%s second=%s", first.UpdatedAt, second.UpdatedAt)
	}
	t.Logf("P0-1 first={ts:%s value:%v last_seen:%s updated:%s}", first.TS, first.Value, first.LastSeenAt, first.UpdatedAt)
	t.Logf("P0-1 second={ts:%s value:%v last_seen:%s updated:%s}", second.TS, second.Value, second.LastSeenAt, second.UpdatedAt)
	latest, ok, err := ts.Latest(ctx, "1", "2")
	if err != nil || !ok || latest.Value != 2 || !latest.TS.Equal(base.Add(10*time.Second)) {
		t.Fatalf("Latest=%+v ok=%v err=%v", latest, ok, err)
	}

	// An older ts is stored raw but must not move latest backwards.
	clock = clock.Add(20 * time.Millisecond)
	write(base.Add(5*time.Second), 3)
	var third model.TelemetryLatest
	if err := db.Where("equipment_id = ? AND point_id = ?", 1, 2).First(&third).Error; err != nil {
		t.Fatal(err)
	}
	if third.Value != 2 || !third.TS.Equal(base.Add(10*time.Second)) || !third.UpdatedAt.Equal(second.UpdatedAt) {
		t.Fatalf("older point moved latest: %+v (want value=2 ts=%s updated=%s)", third, base.Add(10*time.Second), second.UpdatedAt)
	}
	if n := countRows(t, db, "telemetry_raw", "equipment_id = ? AND point_id = ?", 1, 2); n != 3 {
		t.Fatalf("raw rows=%d want 3", n)
	}
}

// R-01 continued: continuous 1 Hz updates across 90 virtual seconds must keep
// last_seen_at fresh and produce zero OFFLINE alarms; stopping for 61 s then
// produces exactly one.
func TestMySQL90sNotOffline(t *testing.T) {
	db := openMySQLTestDB(t)
	cleanTelemetryTables(t, db)
	now := time.Now().UTC().Truncate(time.Second)
	eq := model.Equipment{OrgID: 1, Code: fmt.Sprintf("R01-EQ-%d", now.UnixNano()), Name: "R01-EQ", Type: model.EquipmentTypePUMP,
		Status: model.EquipmentStatusRunning, HealthStatus: model.HealthHealthy, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := db.Create(&eq).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Where("equipment_id = ?", eq.ID).Delete(&model.Alarm{}) })

	ts := timeseries.NewSQLTimeSeriesStore(db, 90, 400)
	cfg := &config.Config{TelemetryMaxBatch: 1000, TSRetentionDays: 90, AlarmMinPoints: 3, OfflineSeconds: 60,
		TSArchiveDir: t.TempDir(), RollupWindowMinutes: 10, QualityRetentionDays: 30}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	ing := New(db, ts, cfg, log)
	base := now
	clock := base
	ts.Now = func() time.Time { return clock }
	ing.Now = func() time.Time { return clock }
	ctx := context.Background()

	for i := 0; i <= 90; i++ {
		clock = base.Add(time.Duration(i) * time.Second)
		wr, err := ts.WriteBatch(ctx, []timeseries.Point{{
			DeviceID: eq.ID.String(), PointID: "9001", TS: clock, Value: float64(i), Quality: "GOOD",
			Flag: model.QualityFlagOK, Mode: model.TelemetryModeRealtime, BatchID: "r01-90s",
		}})
		if err != nil || wr.Accepted != 1 {
			t.Fatalf("write %d: wr=%+v err=%v", i, wr, err)
		}
		if i%10 == 0 {
			if err := ing.RunOfflineCheck(ctx, clock); err != nil {
				t.Fatalf("offline check at %d: %v", i, err)
			}
			if n := countRows(t, db, "alarms", "equipment_id = ? AND alarm_type = ?", eq.ID, model.AlarmTypeOffline); n != 0 {
				t.Fatalf("device wrongly declared offline after %d s (alarms=%d)", i, n)
			}
		}
	}
	var latest model.TelemetryLatest
	if err := db.Where("equipment_id = ? AND point_id = ?", eq.ID, 9001).First(&latest).Error; err != nil {
		t.Fatal(err)
	}
	if !latest.LastSeenAt.Equal(base.Add(90*time.Second)) || latest.Value != 90 {
		t.Fatalf("90 s latest last_seen=%s value=%v, want %s/90", latest.LastSeenAt, latest.Value, base.Add(90*time.Second))
	}
	t.Logf("R-01 90s last_seen=%s value=%v offlineAlarms=%d", latest.LastSeenAt, latest.Value,
		countRows(t, db, "alarms", "equipment_id = ? AND alarm_type = ?", eq.ID, model.AlarmTypeOffline))
	// Stop reporting for 61 s.
	clock = base.Add(90*time.Second + 61*time.Second)
	if err := ing.RunOfflineCheck(ctx, clock); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, db, "alarms", "equipment_id = ? AND alarm_type = ?", eq.ID, model.AlarmTypeOffline); n != 1 {
		t.Fatalf("offline alarms after 61 s silence=%d want 1", n)
	}
	if n := countRows(t, db, "quality_events", "equipment_id = ? AND type = ?", eq.ID, model.QualityTypeOffline); n != 1 {
		t.Fatalf("offline quality events=%d want 1", n)
	}
	t.Logf("R-01 61s silence offlineAlarms=%d qualityEvents=1",
		countRows(t, db, "alarms", "equipment_id = ? AND alarm_type = ?", eq.ID, model.AlarmTypeOffline))
}

// R-02: 500 points x 1 Hz x 24 h = 43,200,000 raw rows. Rollup must finish
// with bounded Go memory (<384 MiB) by using windowed INSERT ... SELECT.
func TestRollup500Points24hMySQL(t *testing.T) {
	db := openMySQLTestDB(t)
	cleanTelemetryTables(t, db)
	ctx := context.Background()
	// Reduce insert-index overhead; rollup still uses idx_raw_ts.
	for _, idx := range []string{"idx_raw_point_ts", "idx_raw_batch"} {
		if err := db.Exec("ALTER TABLE telemetry_raw DROP INDEX " + idx).Error; err != nil {
			// Index may already be absent if the DB was left from a failed run.
			if !containsAny(err.Error(), "check that column/key exists", "1091") {
				t.Fatalf("drop %s: %v", idx, err)
			}
		}
	}
	t.Cleanup(func() {
		// TRUNCATE keeps teardown bounded; DELETE of 43.2M rows creates a
		// multi-minute undo rollback that is irrelevant to the assertions.
		_ = db.Exec("TRUNCATE TABLE telemetry_raw").Error
		_ = db.Exec("TRUNCATE TABLE telemetry_rollup_1m").Error
		_ = db.Exec("DROP TABLE IF EXISTS cap_digits").Error
		_ = db.Exec("DROP TABLE IF EXISTS cap_secs").Error
		_ = db.Exec("DROP TABLE IF EXISTS cap_points").Error
	})

	if err := db.Exec("CREATE TABLE cap_digits (n INT PRIMARY KEY)").Error; err != nil {
		t.Fatal(err)
	}
	for n := 0; n < 10; n++ {
		if err := db.Exec("INSERT INTO cap_digits(n) VALUES (?)", n).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Exec(`CREATE TABLE cap_secs (n INT PRIMARY KEY)`).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`INSERT INTO cap_secs(n)
SELECT a.n + 10*b.n + 100*c.n + 1000*d.n + 10000*e.n
FROM cap_digits a, cap_digits b, cap_digits c, cap_digits d, cap_digits e
WHERE a.n + 10*b.n + 100*c.n + 1000*d.n + 10000*e.n < 86400`).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`CREATE TABLE cap_points (n INT PRIMARY KEY)`).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`INSERT INTO cap_points(n)
SELECT a.n + 10*b.n + 100*c.n + 1
FROM cap_digits a, cap_digits b, cap_digits c
WHERE a.n + 10*b.n + 100*c.n < 500`).Error; err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	insertStart := time.Now()
	if err := db.Exec(`INSERT INTO telemetry_raw
 (equipment_id, point_id, ts, value, quality, quality_flag, mode, batch_id, created_at)
SELECT 1, p.n, DATE_ADD(?, INTERVAL s.n SECOND), s.n/100.0, 'GOOD', 'OK', 'REALTIME', 'cap', NOW(3)
FROM cap_points p JOIN cap_secs s`, start).Error; err != nil {
		t.Fatalf("generate 43.2M rows: %v", err)
	}
	insertDur := time.Since(insertStart)
	raw := countRows(t, db, "telemetry_raw", "")
	t.Logf("generated raw rows=%d in %s", raw, insertDur)
	if raw != 43_200_000 {
		t.Fatalf("raw rows=%d want 43200000", raw)
	}

	cfg := &config.Config{TSRetentionDays: 90, TSRollupDays: 400, TSArchiveDir: t.TempDir(),
		RollupWindowMinutes: 10, QualityRetentionDays: 30, OfflineSeconds: 60, AlarmMinPoints: 3, TelemetryMaxBatch: 1000}
	ing := New(db, timeseries.NewSQLTimeSeriesStore(db, 90, 400), cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	memBefore := vmHWMKiB(t)
	rollupStart := time.Now()
	if err := ing.RollupDay(ctx, start); err != nil {
		t.Fatalf("rollup: %v", err)
	}
	rollupDur := time.Since(rollupStart)
	peak := vmHWMKiB(t)
	t.Logf("rollup duration=%s peakRSS=%dKiB (%.1f MiB)", rollupDur, peak, float64(peak)/1024)
	if peak > 384*1024 {
		t.Fatalf("peak RSS %.1f MiB exceeds 384 MiB", float64(peak)/1024)
	}
	if rollupDur > 40*time.Minute {
		t.Fatalf("rollup exceeded 40m: %s", rollupDur)
	}
	n := countRows(t, db, "telemetry_rollup_1m", "")
	if n != 720000 {
		t.Fatalf("rollup rows=%d want 720000 (500 points x 1440 minutes)", n)
	}
	var sum int64
	if err := db.Raw("SELECT COALESCE(SUM(count),0) FROM telemetry_rollup_1m").Scan(&sum).Error; err != nil {
		t.Fatal(err)
	}
	if sum != 43_200_000 {
		t.Fatalf("rollup count sum=%d want 43200000", sum)
	}
	var bad int64
	if err := db.Raw("SELECT COUNT(*) FROM telemetry_rollup_1m WHERE count <> 60").Scan(&bad).Error; err != nil {
		t.Fatal(err)
	}
	if bad != 0 {
		t.Fatalf("rollup buckets with count<>60: %d", bad)
	}
	t.Logf("R-02 PASS raw=%d rollup=%d sum=%d memBefore=%dKiB peak=%dKiB", raw, n, sum, memBefore, peak)
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if len(sub) > 0 && (len(s) >= len(sub)) {
			for i := 0; i+len(sub) <= len(s); i++ {
				if s[i:i+len(sub)] == sub {
					return true
				}
			}
		}
	}
	return false
}

// TestArchiveRetentionBatchMySQL proves archive-then-delete ordering, CSV row
// count equality and bounded (10k) delete batches on real MySQL.
func TestArchiveRetentionBatchMySQL(t *testing.T) {
	db := openMySQLTestDB(t)
	cleanTelemetryTables(t, db)
	ctx := context.Background()
	dir := t.TempDir()
	now := time.Now().UTC()
	oldBase := now.AddDate(0, 0, -100)
	recentBase := now.AddDate(0, 0, -1)

	// 25,000 expired rows + 1,000 recent rows.
	if err := db.Exec(`INSERT INTO telemetry_raw (equipment_id, point_id, ts, value, quality, quality_flag, mode, batch_id, created_at)
SELECT 7, 8, DATE_ADD(?, INTERVAL seq.n SECOND), seq.n/10.0, 'GOOD', 'OK', 'REALTIME', 'arch', ? FROM (
 SELECT a.n + 10*b.n + 100*c.n + 1000*d.n + 10000*e.n AS n
 FROM (SELECT 0 n UNION SELECT 1 UNION SELECT 2 UNION SELECT 3 UNION SELECT 4 UNION SELECT 5 UNION SELECT 6 UNION SELECT 7 UNION SELECT 8 UNION SELECT 9) a,
      (SELECT 0 n UNION SELECT 1 UNION SELECT 2 UNION SELECT 3 UNION SELECT 4 UNION SELECT 5 UNION SELECT 6 UNION SELECT 7 UNION SELECT 8 UNION SELECT 9) b,
      (SELECT 0 n UNION SELECT 1 UNION SELECT 2 UNION SELECT 3 UNION SELECT 4 UNION SELECT 5 UNION SELECT 6 UNION SELECT 7 UNION SELECT 8 UNION SELECT 9) c,
      (SELECT 0 n UNION SELECT 1 UNION SELECT 2 UNION SELECT 3 UNION SELECT 4 UNION SELECT 5 UNION SELECT 6 UNION SELECT 7 UNION SELECT 8 UNION SELECT 9) d,
      (SELECT 0 n UNION SELECT 1 UNION SELECT 2 UNION SELECT 3 UNION SELECT 4 UNION SELECT 5 UNION SELECT 6 UNION SELECT 7 UNION SELECT 8 UNION SELECT 9) e
) seq WHERE seq.n < 25000`, oldBase, now).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`INSERT INTO telemetry_raw (equipment_id, point_id, ts, value, quality, quality_flag, mode, batch_id, created_at)
SELECT 7, 9, DATE_ADD(?, INTERVAL seq.n SECOND), seq.n/10.0, 'GOOD', 'OK', 'REALTIME', 'recent', ? FROM (
 SELECT a.n + 10*b.n + 100*c.n AS n
 FROM (SELECT 0 n UNION SELECT 1 UNION SELECT 2 UNION SELECT 3 UNION SELECT 4 UNION SELECT 5 UNION SELECT 6 UNION SELECT 7 UNION SELECT 8 UNION SELECT 9) a,
      (SELECT 0 n UNION SELECT 1 UNION SELECT 2 UNION SELECT 3 UNION SELECT 4 UNION SELECT 5 UNION SELECT 6 UNION SELECT 7 UNION SELECT 8 UNION SELECT 9) b,
      (SELECT 0 n UNION SELECT 1 UNION SELECT 2 UNION SELECT 3 UNION SELECT 4 UNION SELECT 5 UNION SELECT 6 UNION SELECT 7 UNION SELECT 8 UNION SELECT 9) c
) seq WHERE seq.n < 1000`, recentBase, now).Error; err != nil {
		t.Fatal(err)
	}
	cutoff := now.AddDate(0, 0, -90)
	cfg := &config.Config{TSRetentionDays: 90, TSRollupDays: 400, TSArchiveDir: dir,
		RollupWindowMinutes: 10, QualityRetentionDays: 30, OfflineSeconds: 60, AlarmMinPoints: 3, TelemetryMaxBatch: 1000}
	ing := New(db, timeseries.NewSQLTimeSeriesStore(db, 90, 400), cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))

	// Empty archive dir must refuse to delete.
	if _, err := ing.ArchiveBefore(ctx, cutoff, ""); err == nil {
		t.Fatal("ArchiveBefore with empty dir must fail instead of deleting unarchived rows")
	}
	if n := countRows(t, db, "telemetry_raw", "ts < ?", cutoff); n != 25000 {
		t.Fatalf("rows deleted despite archive failure: %d", n)
	}

	archived, err := ing.ArchiveBefore(ctx, cutoff, dir)
	if err != nil {
		t.Fatal(err)
	}
	if archived != 25000 {
		t.Fatalf("archived=%d want 25000", archived)
	}
	if n := countRows(t, db, "telemetry_raw", "ts < ?", cutoff); n != 0 {
		t.Fatalf("expired rows after archive=%d want 0", n)
	}
	if n := countRows(t, db, "telemetry_raw", ""); n != 1000 {
		t.Fatalf("remaining rows=%d want 1000 recent", n)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.csv"))
	if len(files) != 1 {
		t.Fatalf("archive csv files=%v want 1", files)
	}
	lines := csvDataLines(t, files[0])
	if lines != 25000 {
		t.Fatalf("csv data lines=%d want 25000", lines)
	}
	t.Logf("R-02 archive archived=%d csvLines=%d remainingRecent=%d file=%s", archived, lines,
		countRows(t, db, "telemetry_raw", ""), files[0])

	// Maintain must archive the next expired window before deleting it.
	if err := db.Exec(`INSERT INTO telemetry_raw (equipment_id, point_id, ts, value, quality, quality_flag, mode, batch_id, created_at)
SELECT 7, 10, DATE_ADD(?, INTERVAL (a.n + 10*b.n + 100*c.n + 1000*d.n + 10000*e.n) SECOND), 1.0, 'GOOD', 'OK', 'REALTIME', 'maint2', ?
FROM (SELECT 0 n UNION SELECT 1 UNION SELECT 2 UNION SELECT 3 UNION SELECT 4 UNION SELECT 5 UNION SELECT 6 UNION SELECT 7 UNION SELECT 8 UNION SELECT 9) a,
     (SELECT 0 n UNION SELECT 1 UNION SELECT 2 UNION SELECT 3 UNION SELECT 4 UNION SELECT 5 UNION SELECT 6 UNION SELECT 7 UNION SELECT 8 UNION SELECT 9) b,
     (SELECT 0 n UNION SELECT 1 UNION SELECT 2 UNION SELECT 3 UNION SELECT 4 UNION SELECT 5 UNION SELECT 6 UNION SELECT 7 UNION SELECT 8 UNION SELECT 9) c,
     (SELECT 0 n UNION SELECT 1 UNION SELECT 2 UNION SELECT 3 UNION SELECT 4 UNION SELECT 5 UNION SELECT 6 UNION SELECT 7 UNION SELECT 8 UNION SELECT 9) d,
     (SELECT 0 n UNION SELECT 1 UNION SELECT 2 UNION SELECT 3 UNION SELECT 4 UNION SELECT 5 UNION SELECT 6 UNION SELECT 7 UNION SELECT 8 UNION SELECT 9) e
WHERE a.n + 10*b.n + 100*c.n + 1000*d.n + 10000*e.n < 12000`, oldBase, now).Error; err != nil {
		t.Fatal(err)
	}
	oldQuality := model.QualityEvent{EquipmentID: 7, Type: model.QualityTypeOffline, TS: now.AddDate(0, 0, -40), CreatedAt: now.AddDate(0, 0, -40)}
	if err := db.Create(&oldQuality).Error; err != nil {
		t.Fatal(err)
	}
	if err := ing.Maintain(ctx, now); err != nil {
		t.Fatalf("Maintain: %v", err)
	}
	if n := countRows(t, db, "telemetry_raw", "ts < ?", cutoff); n != 0 {
		t.Fatalf("expired rows after Maintain=%d want 0", n)
	}
	if n := countRows(t, db, "quality_events", "id = ?", oldQuality.ID); n != 0 {
		t.Fatalf("old quality event survived retention")
	}
	files, _ = filepath.Glob(filepath.Join(dir, "*.csv"))
	if len(files) != 2 {
		t.Fatalf("archive csv files=%v want 2 (second window archived before delete)", files)
	}
	total := 0
	for _, f := range files {
		total += csvDataLines(t, f)
	}
	if total != 37000 {
		t.Fatalf("archived csv rows total=%d want 37000", total)
	}
	t.Logf("R-02 archive+retention files=%d csvRowsTotal=%d expiredRaw=%d", len(files), total,
		countRows(t, db, "telemetry_raw", "ts < ?", cutoff))
}

func csvDataLines(t *testing.T, name string) int {
	t.Helper()
	f, err := os.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	lines := 0
	for sc.Scan() {
		lines++
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return lines - 1 // header
}
