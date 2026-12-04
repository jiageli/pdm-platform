//go:build integration

package telemetry

import (
	"context"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/jiageli/pdm-platform/backend/internal/config"
	"github.com/jiageli/pdm-platform/backend/internal/store"
)

// openMySQLTestDB requires a real MySQL 8 DSN. It deliberately fails (does not
// skip) when PDM_MYSQL_TEST_DSN is missing: SQLite-only evidence is not
// accepted for the P0-1/P0-2 regressions.
func openMySQLTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := strings.TrimSpace(os.Getenv("PDM_MYSQL_TEST_DSN"))
	if dsn == "" {
		t.Fatal("PDM_MYSQL_TEST_DSN is required for integration tests (real MySQL 8, no SQLite fallback)")
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	st, err := store.Open(&config.Config{DBDriver: "mysql", DBDSN: dsn, RedisMode: "memory"}, log)
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	if err := st.Migrate(context.Background()); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st.DB
}

func cleanTelemetryTables(t *testing.T, db *gorm.DB) {
	t.Helper()
	for _, table := range []string{
		"alarm_changes", "health_deductions", "alarms", "health_scores",
		"quality_events", "telemetry_ingest_batches", "telemetry_latest",
		"telemetry_raw", "telemetry_rollup_1m", "collector_heartbeats",
	} {
		if err := db.Exec("DELETE FROM " + table).Error; err != nil {
			t.Fatalf("clean %s: %v", table, err)
		}
	}
}

func vmHWMKiB(t *testing.T) int64 {
	t.Helper()
	b, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "VmHWM:") {
			var n int64
			for _, f := range strings.Fields(line)[1:] {
				for _, c := range f {
					if c < '0' || c > '9' {
						break
					}
					n = n*10 + int64(c-'0')
				}
				break
			}
			return n
		}
	}
	return 0
}

func countRows(t *testing.T, db *gorm.DB, table, where string, args ...any) int64 {
	t.Helper()
	var n int64
	q := db.Table(table)
	if where != "" {
		q = q.Where(where, args...)
	}
	if err := q.Count(&n).Error; err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return n
}

var _ = time.Second
