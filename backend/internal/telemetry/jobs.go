package telemetry

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jiageli/pdm-platform/backend/internal/model"
)

// Maintain applies the retention policy through TimeSeriesStore.Retention:
// raw 90 days, 1-minute rollups 400 days, ingest idempotency rows 7 days.
// Production MySQL can replace the DELETE with partition drops without
// changing this method's contract.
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
	if err := i.DB.WithContext(ctx).Where("ts < ?", rawCutoff).Delete(&model.TelemetryRaw{}).Error; err != nil {
		return fmt.Errorf("retention telemetry_raw: %w", err)
	}
	if err := i.DB.WithContext(ctx).Where("bucket_ts < ?", rollupCutoff).Delete(&model.TelemetryRollup1m{}).Error; err != nil {
		return fmt.Errorf("retention telemetry_rollup_1m: %w", err)
	}
	if err := i.DB.WithContext(ctx).Where("created_at < ?", now.UTC().AddDate(0, 0, -7)).Delete(&model.TelemetryIngestBatch{}).Error; err != nil {
		return fmt.Errorf("retention telemetry_ingest_batches: %w", err)
	}
	i.Log.Info("timeseries_maintenance", "rawOlderThan", rawCutoff.Format(time.RFC3339), "rollupOlderThan", rollupCutoff.Format(time.RFC3339))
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
func (i *Ingestor) RollupDay(ctx context.Context, day time.Time) error {
	start := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, time.UTC)
	end := start.Add(24 * time.Hour)
	var rows []model.TelemetryRaw
	if err := i.DB.WithContext(ctx).
		Where("ts >= ? AND ts < ? AND quality = ? AND quality_flag = ? AND mode = ?", start, end,
			model.TelemetryQualityGood, model.QualityFlagOK, model.TelemetryModeRealtime).
		Find(&rows).Error; err != nil {
		return err
	}
	type key struct {
		eq, pt model.ID
		ts     time.Time
	}
	type agg struct {
		sum, min, max float64
		count         int
	}
	buckets := map[key]*agg{}
	for _, r := range rows {
		k := key{r.EquipmentID, r.PointID, r.TS.UTC().Truncate(time.Minute)}
		a, ok := buckets[k]
		if !ok {
			a = &agg{min: r.Value, max: r.Value}
			buckets[k] = a
		}
		a.sum += r.Value
		a.count++
		if r.Value < a.min {
			a.min = r.Value
		}
		if r.Value > a.max {
			a.max = r.Value
		}
	}
	batch := make([]model.TelemetryRollup1m, 0, len(buckets))
	for k, a := range buckets {
		batch = append(batch, model.TelemetryRollup1m{
			EquipmentID: k.eq, PointID: k.pt, BucketTS: k.ts,
			Avg: a.sum / float64(a.count), Min: a.min, Max: a.max, Count: a.count,
		})
	}
	if len(batch) == 0 {
		return nil
	}
	return i.DB.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "equipment_id"}, {Name: "point_id"}, {Name: "bucket_ts"}},
		DoUpdates: clause.AssignmentColumns([]string{"avg", "min", "max", "count"}),
	}).CreateInBatches(batch, 100).Error
}

// ArchiveBefore writes one CSV snapshot of raw rows older than cutoff to dir
// and then removes them. It is the P0-B stub for monthly partition archival;
// P2 should archive partitions directly to object storage.
func (i *Ingestor) ArchiveBefore(ctx context.Context, cutoff time.Time, dir string) (int64, error) {
	var rows []model.TelemetryRaw
	if err := i.DB.WithContext(ctx).Where("ts < ?", cutoff.UTC()).Order("ts asc").Find(&rows).Error; err != nil {
		return 0, err
	}
	if len(rows) == 0 {
		return 0, nil
	}
	if err := writeArchiveCSV(dir, cutoff, rows); err != nil {
		return 0, err
	}
	res := i.DB.WithContext(ctx).Where("ts < ?", cutoff.UTC()).Delete(&model.TelemetryRaw{})
	if res.Error != nil {
		return 0, res.Error
	}
	return res.RowsAffected, nil
}

func writeArchiveCSV(dir string, cutoff time.Time, rows []model.TelemetryRaw) error {
	if err := ensureDir(dir); err != nil {
		return err
	}
	name := fmt.Sprintf("%s/telemetry_raw_before_%s.csv", dir, cutoff.UTC().Format("20060102T150405Z"))
	f, err := createFile(name)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.WriteString("equipment_id,point_id,ts,value,quality,quality_flag,mode,batch_id,created_at\n"); err != nil {
		return err
	}
	for _, r := range rows {
		if _, err := fmt.Fprintf(f, "%s,%s,%s,%g,%s,%s,%s,%s,%s\n",
			r.EquipmentID.String(), r.PointID.String(), r.TS.UTC().Format(time.RFC3339Nano),
			r.Value, r.Quality, r.QualityFlag, r.Mode, r.BatchID, r.CreatedAt.UTC().Format(time.RFC3339Nano)); err != nil {
			return err
		}
	}
	return nil
}

var _ = gorm.ErrRecordNotFound
