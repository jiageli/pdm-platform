package telemetry

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"time"

	"gorm.io/gorm"

	"github.com/jiageli/pdm-platform/backend/internal/model"
)

const (
	archiveBatchSize = 5000
	retentionBatch   = 10000
)

// Maintain applies the retention policy through TimeSeriesStore.Retention:
// raw 90 days, 1-minute rollups 400 days, quality events 30 days, ingest
// idempotency rows 7 days. Archive always runs before deletion with the same
// cutoff (P1-5); if archiving fails nothing older than the cutoff is removed.
func (i *Ingestor) Maintain(ctx context.Context, now time.Time) error {
	if err := i.ensurePartitions(ctx, now); err != nil {
		return err
	}
	policy, err := i.TS.Retention(i.RetentionDays)
	if err != nil {
		return err
	}
	rawCutoff := now.UTC().AddDate(0, 0, -policy.RawDays)
	rollupCutoff := now.UTC().AddDate(0, 0, -policy.RollupDays)
	if _, err := i.ArchiveBefore(ctx, rawCutoff, i.ArchiveDir); err != nil {
		return fmt.Errorf("archive before retention: %w", err)
	}
	// ArchiveBefore already removes archived rows in bounded batches. This
	// second pass is harmless and also covers a previously archived window
	// whose delete was interrupted.
	rawDeleted, err := i.deleteInBatches(ctx, "telemetry_raw", "ts < ?", []any{rawCutoff})
	if err != nil {
		return fmt.Errorf("retention telemetry_raw: %w", err)
	}
	rollupDeleted, err := i.deleteInBatches(ctx, "telemetry_rollup_1m", "bucket_ts < ?", []any{rollupCutoff})
	if err != nil {
		return fmt.Errorf("retention telemetry_rollup_1m: %w", err)
	}
	qualityDays := i.QualityRetentionDays
	if qualityDays <= 0 {
		qualityDays = 30
	}
	qualityDeleted, err := i.deleteInBatches(ctx, "quality_events", "created_at < ?", []any{now.UTC().AddDate(0, 0, -qualityDays)})
	if err != nil {
		return fmt.Errorf("retention quality_events: %w", err)
	}
	batchDeleted, err := i.deleteInBatches(ctx, "telemetry_ingest_batches", "created_at < ?", []any{now.UTC().AddDate(0, 0, -7)})
	if err != nil {
		return fmt.Errorf("retention telemetry_ingest_batches: %w", err)
	}
	i.Log.Info("timeseries_maintenance",
		"rawOlderThan", rawCutoff.Format(time.RFC3339), "rollupOlderThan", rollupCutoff.Format(time.RFC3339),
		"rawDeleted", rawDeleted, "rollupDeleted", rollupDeleted, "qualityDeleted", qualityDeleted, "batchDeleted", batchDeleted)
	return nil
}

// ensurePartitions pre-creates next month's MySQL range partitions before the
// low-peak retention run. SQLite is intentionally skipped (no partitions).
func (i *Ingestor) ensurePartitions(ctx context.Context, now time.Time) error {
	if i.DB.Dialector.Name() != "mysql" {
		return nil
	}
	next := time.Date(now.UTC().Year(), now.UTC().Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, 1, 0)
	pname := "p" + next.Format("200601")
	upper := next.AddDate(0, 1, 0).Format("2006-01-02 15:04:05")
	for _, table := range []string{"telemetry_raw", "telemetry_rollup_1m"} {
		var count int64
		if err := i.DB.WithContext(ctx).Raw(
			"SELECT COUNT(*) FROM information_schema.PARTITIONS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND PARTITION_NAME = ?",
			table, pname).Scan(&count).Error; err != nil {
			return fmt.Errorf("inspect %s partitions: %w", table, err)
		}
		if count > 0 {
			continue
		}
		stmt := fmt.Sprintf("ALTER TABLE %s REORGANIZE PARTITION pmax INTO (PARTITION %s VALUES LESS THAN ('%s'), PARTITION pmax VALUES LESS THAN (MAXVALUE))", table, pname, upper)
		if err := i.DB.WithContext(ctx).Exec(stmt).Error; err != nil {
			return fmt.Errorf("pre-create %s partition %s: %w", table, pname, err)
		}
		i.Log.Info("timeseries_partition_created", "table", table, "partition", pname, "lessThan", upper)
	}
	return nil
}

// RollupDay aggregates REALTIME raw points into 1-minute buckets (FR-25).
// It never loads a day of raw rows into Go memory: each 10-minute window is a
// single INSERT ... SELECT ... GROUP BY transaction (P0-2).
func (i *Ingestor) RollupDay(ctx context.Context, day time.Time) error {
	start := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, time.UTC)
	end := start.Add(24 * time.Hour)
	window := i.RollupWindow
	if window <= 0 {
		window = 10 * time.Minute
	}
	for ws := start; ws.Before(end); ws = ws.Add(window) {
		we := ws.Add(window)
		if we.After(end) {
			we = end
		}
		if err := i.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			return rollupWindow(tx, ws, we)
		}); err != nil {
			return fmt.Errorf("rollup window %s: %w", ws.Format(time.RFC3339), err)
		}
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	return nil
}

func rollupWindow(tx *gorm.DB, start, end time.Time) error {
	mysql := tx.Dialector.Name() == "mysql"
	var stmt string
	if mysql {
		stmt = `INSERT INTO telemetry_rollup_1m (equipment_id, point_id, bucket_ts, avg, min, max, count)
SELECT equipment_id, point_id,
       FROM_UNIXTIME(FLOOR(UNIX_TIMESTAMP(ts)/60)*60) AS bucket_ts,
       AVG(value), MIN(value), MAX(value), COUNT(*)
FROM telemetry_raw
WHERE ts >= ? AND ts < ? AND quality = ? AND quality_flag = ? AND mode = ?
GROUP BY equipment_id, point_id, bucket_ts
ON DUPLICATE KEY UPDATE avg=VALUES(avg), min=VALUES(min), max=VALUES(max), count=VALUES(count)`
	} else {
		stmt = `INSERT INTO telemetry_rollup_1m (equipment_id, point_id, bucket_ts, avg, min, max, count)
SELECT equipment_id, point_id,
       datetime((strftime('%s', ts)/60)*60, 'unixepoch') AS bucket_ts,
       AVG(value), MIN(value), MAX(value), COUNT(*)
FROM telemetry_raw
WHERE ts >= ? AND ts < ? AND quality = ? AND quality_flag = ? AND mode = ?
GROUP BY equipment_id, point_id, bucket_ts
ON CONFLICT(equipment_id, point_id, bucket_ts) DO UPDATE SET
 avg=excluded.avg, min=excluded.min, max=excluded.max, count=excluded.count`
	}
	return tx.Exec(stmt, start.UTC(), end.UTC(),
		model.TelemetryQualityGood, model.QualityFlagOK, model.TelemetryModeRealtime).Error
}

// ArchiveBefore streams raw rows older than cutoff into one CSV file using a
// keyset cursor over (ts, equipment_id, point_id), 5000 rows per batch. The
// file is written to a temp path and only renamed after the whole stream
// succeeds; deletion happens after the rename, in bounded batches (P0-2).
func (i *Ingestor) ArchiveBefore(ctx context.Context, cutoff time.Time, dir string) (int64, error) {
	cutoff = cutoff.UTC()
	var probe int64
	if err := i.DB.WithContext(ctx).Model(&model.TelemetryRaw{}).Where("ts < ?", cutoff).Limit(1).Count(&probe).Error; err != nil {
		return 0, err
	}
	if probe == 0 {
		return 0, nil
	}
	if dir == "" {
		return 0, fmt.Errorf("PDM_TS_ARCHIVE_DIR is empty; refusing to delete unarchived telemetry")
	}
	if err := ensureDir(dir); err != nil {
		return 0, err
	}
	base := fmt.Sprintf("%s/telemetry_raw_before_%s", dir, cutoff.Format("20060102T150405Z"))
	finalName := base + ".csv"
	if _, err := os.Stat(finalName); err == nil {
		finalName = fmt.Sprintf("%s_%d.csv", base, time.Now().UTC().UnixNano())
	}
	tmpName := finalName + ".tmp"
	f, err := createFile(tmpName)
	if err != nil {
		return 0, err
	}
	closed := false
	defer func() {
		if !closed {
			_ = f.Close()
			_ = os.Remove(tmpName)
		}
	}()
	w := csv.NewWriter(f)
	if err := w.Write([]string{"equipment_id", "point_id", "ts", "value", "quality", "quality_flag", "mode", "batch_id", "created_at"}); err != nil {
		return 0, err
	}
	var (
		count  int64
		lastTS time.Time
		lastEq model.ID
		lastPt model.ID
	)
	for {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		var rows []model.TelemetryRaw
		q := i.DB.WithContext(ctx).Where("ts < ?", cutoff)
		if !lastTS.IsZero() {
			q = q.Where("(ts > ? OR (ts = ? AND equipment_id > ?) OR (ts = ? AND equipment_id = ? AND point_id > ?))",
				lastTS, lastTS, lastEq, lastTS, lastEq, lastPt)
		}
		if err := q.Order("ts asc, equipment_id asc, point_id asc").Limit(archiveBatchSize).Find(&rows).Error; err != nil {
			return 0, err
		}
		if len(rows) == 0 {
			break
		}
		for _, r := range rows {
			rec := []string{
				r.EquipmentID.String(), r.PointID.String(), r.TS.UTC().Format(time.RFC3339Nano),
				fmt.Sprintf("%g", r.Value), r.Quality, r.QualityFlag, r.Mode, r.BatchID,
				r.CreatedAt.UTC().Format(time.RFC3339Nano),
			}
			if err := w.Write(rec); err != nil {
				return 0, err
			}
		}
		count += int64(len(rows))
		last := rows[len(rows)-1]
		lastTS, lastEq, lastPt = last.TS.UTC(), last.EquipmentID, last.PointID
		if len(rows) < archiveBatchSize {
			break
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return 0, err
	}
	if err := f.Sync(); err != nil {
		return 0, err
	}
	if err := f.Close(); err != nil {
		return 0, err
	}
	closed = true
	if err := os.Rename(tmpName, finalName); err != nil {
		return 0, err
	}
	// Archive is durable; only now delete the archived window in batches.
	if _, err := i.deleteInBatches(ctx, "telemetry_raw", "ts < ?", []any{cutoff}); err != nil {
		return count, fmt.Errorf("delete archived telemetry_raw: %w", err)
	}
	i.Log.Info("telemetry_archived", "file", finalName, "rows", count, "cutoff", cutoff.Format(time.RFC3339))
	return count, nil
}

// deleteInBatches issues bounded DELETE statements so a 90-day retention run
// never creates one giant transaction/undo log. Each DELETE is atomic; the
// loop is restartable because the predicate is monotonic.
func (i *Ingestor) deleteInBatches(ctx context.Context, table, cond string, args []any, batches ...int) (int64, error) {
	batch := retentionBatch
	if len(batches) > 0 && batches[0] > 0 {
		batch = batches[0]
	}
	var total int64
	for {
		if err := ctx.Err(); err != nil {
			return total, err
		}
		var res *gorm.DB
		if i.DB.Dialector.Name() == "mysql" {
			res = i.DB.WithContext(ctx).Exec(fmt.Sprintf("DELETE FROM %s WHERE %s LIMIT %d", table, cond, batch), args...)
		} else {
			res = i.DB.WithContext(ctx).Exec(fmt.Sprintf(
				"DELETE FROM %s WHERE rowid IN (SELECT rowid FROM %s WHERE %s LIMIT %d)",
				table, table, cond, batch), args...)
		}
		if res.Error != nil {
			return total, res.Error
		}
		total += res.RowsAffected
		if res.RowsAffected < int64(batch) {
			return total, nil
		}
	}
}
