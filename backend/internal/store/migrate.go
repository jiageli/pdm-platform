package store

import (
	"context"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/jiageli/pdm-platform/backend/internal/model"
	migrations "github.com/jiageli/pdm-platform/backend/migrations"
)

// Migrate applies append-only SQL migrations for MySQL. SQLite (development
// and tests only) uses GORM AutoMigrate because generated columns and MySQL
// CHECK syntax are engine specific. Production always runs MySQL 8.
func (s *Store) Migrate(ctx context.Context) error {
	if s.cfg.DBDriver == "sqlite" {
		return s.migrateSQLite()
	}
	db := s.DB.WithContext(ctx)
	if err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version VARCHAR(64) NOT NULL PRIMARY KEY,
		applied_at DATETIME(3) NOT NULL
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`).Error; err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}
	entries, err := fs.ReadDir(migrations.FS, ".")
	if err != nil {
		return err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for _, name := range names {
		var count int64
		if err := db.Model(&model.SchemaMigration{}).Where("version = ?", name).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			continue
		}
		raw, err := fs.ReadFile(migrations.FS, name)
		if err != nil {
			return err
		}
		for _, stmt := range splitStatements(string(raw)) {
			if err := db.Exec(stmt).Error; err != nil {
				return fmt.Errorf("migration %s: %w", name, err)
			}
		}
		if err := db.Create(&model.SchemaMigration{Version: name, AppliedAt: nowUTC()}).Error; err != nil {
			return fmt.Errorf("record migration %s: %w", name, err)
		}
		s.log.Info("migration applied", "version", name)
	}
	return nil
}

func (s *Store) migrateSQLite() error {
	db := s.DB
	err := db.AutoMigrate(
		&model.OrgNode{}, &model.OrgClosure{}, &model.User{}, &model.Role{}, &model.UserRole{},
		&model.Equipment{}, &model.Parameter{}, &model.ParameterModel{}, &model.Sensor{}, &model.SensorParam{},
		&model.Point{}, &model.Threshold{}, &model.ImportBatch{}, &model.AuditLog{}, &model.SchemaMigration{},
		// P0-B persistence (MySQL gets the authoritative partitioned DDL from
		// migrations/000010..000013; SQLite is the local/test fallback).
		&model.TelemetryRaw{}, &model.TelemetryLatest{}, &model.TelemetryIngestBatch{},
		&model.TelemetryRollup1m{}, &model.Alarm{}, &model.AlarmChange{}, &model.HealthScore{},
		&model.HealthDeduction{}, &model.HealthRule{}, &model.QualityEvent{},
		&model.CollectorHeartbeat{}, &model.DeviceCredential{},
	)
	if err != nil {
		return fmt.Errorf("sqlite auto migrate: %w", err)
	}
	// Partial unique indexes emulate MySQL generated-column unique indexes for
	// active points: soft-deleted rows do not reserve a code/sensor binding.
	stmts := []string{
		`CREATE UNIQUE INDEX IF NOT EXISTS uk_points_active_code ON points(equipment_id, point_code) WHERE deleted_at IS NULL`,
		`CREATE UNIQUE INDEX IF NOT EXISTS uk_points_active_sensor ON points(sensor_id) WHERE deleted_at IS NULL`,
		`CREATE INDEX IF NOT EXISTS idx_equipments_org_deleted ON equipments(org_id, deleted_at)`,
		`CREATE INDEX IF NOT EXISTS idx_audits_target ON audit_logs(target_type, target_id, created_at)`,
		`CREATE INDEX IF NOT EXISTS idx_raw_point_ts ON telemetry_raw(point_id, ts)`,
		`CREATE INDEX IF NOT EXISTS idx_raw_batch ON telemetry_raw(batch_id)`,
		`CREATE INDEX IF NOT EXISTS idx_raw_ts ON telemetry_raw(ts)`,
		`CREATE INDEX IF NOT EXISTS idx_latest_seen ON telemetry_latest(last_seen_at)`,
		`CREATE INDEX IF NOT EXISTS idx_alarms_eq_status ON alarms(equipment_id, status, level, last_ts)`,
		`CREATE INDEX IF NOT EXISTS idx_quality_eq_type_ts ON quality_events(equipment_id, type, ts)`,
		`CREATE INDEX IF NOT EXISTS idx_device_credentials_eq ON device_credentials(equipment_id)`,
		// Backfill 000009 ownership for an existing SQLite dev database. MySQL
		// gets the equivalent UPDATE in migrations/000009_sensor_org.sql.
		`UPDATE sensors SET org_id = (SELECT org_id FROM equipments WHERE equipments.id = sensors.equipment_id)
		 WHERE org_id IS NULL AND equipment_id IS NOT NULL`,
	}
	for _, stmt := range stmts {
		if err := db.Exec(stmt).Error; err != nil {
			return fmt.Errorf("sqlite index: %w", err)
		}
	}
	return nil
}

func splitStatements(sql string) []string {
	var b strings.Builder
	lines := strings.Split(sql, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "--") || trimmed == "" {
			continue
		}
		b.WriteString(line)
		b.WriteString("\n")
	}
	parts := strings.Split(b.String(), ";")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if v := strings.TrimSpace(p); v != "" {
			out = append(out, v)
		}
	}
	return out
}
