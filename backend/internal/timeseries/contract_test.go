package timeseries

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/jiageli/pdm-platform/backend/internal/model"
)

type contractStore interface {
	TimeSeriesStore
	Latest(ctx context.Context, deviceID, pointID string) (Point, bool, error)
	Ping(ctx context.Context) error
}

func openContractDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "ts.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent), NowFunc: func() time.Time { return time.Now().UTC() },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.TelemetryRaw{}, &model.TelemetryLatest{}); err != nil {
		t.Fatal(err)
	}
	return db
}

// TestTimeSeriesStoreContract is the executable D-07 contract: the SQL stub
// and the memory stub must behave identically for write/query/duplicate/
// out-of-order/downsample/retention/backfill.
func TestTimeSeriesStoreContract(t *testing.T) {
	// Align to a 2 s boundary so the 2 s bucket assertions are deterministic.
	base := time.Now().UTC().Truncate(2 * time.Second)
	stores := map[string]contractStore{
		"sql":    NewMySQLTimeSeriesStore(openContractDB(t), 90, 400),
		"memory": NewMemoryTimeSeriesStore(),
	}
	for name, st := range stores {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			p := func(ts time.Time, v float64, flag, mode string) Point {
				return Point{DeviceID: "1", PointID: "2", TS: ts, Value: v, Quality: "GOOD", Flag: flag, Mode: mode}
			}
			// Three accepted in-order points.
			if _, err := st.WriteBatch(ctx, []Point{p(base, 1, "", ""), p(base.Add(time.Second), 2, "", ""), p(base.Add(2*time.Second), 3, "", "")}); err != nil {
				t.Fatal(err)
			}
			// Duplicate + out-of-order + backfill in one batch.
			wr, err := st.WriteBatch(ctx, []Point{
				p(base.Add(time.Second), 2, "", ""),
				p(base.Add(-10*time.Second), 99, model.QualityFlagOutOfOrder, ""),
				p(base.Add(3*time.Second), 4, "", model.TelemetryModeBackfill),
			})
			if err != nil {
				t.Fatal(err)
			}
			if wr.Accepted != 2 || wr.Duplicates != 1 || wr.OutOfOrder != 1 {
				t.Fatalf("%s write result %+v", name, wr)
			}
			series, err := st.QueryRange(ctx, "1", "2", base.Add(-20*time.Second), base.Add(10*time.Second))
			if err != nil {
				t.Fatal(err)
			}
			if len(series.Samples) != 5 {
				t.Fatalf("%s range samples=%d want 5", name, len(series.Samples))
			}
			latest, ok, err := st.Latest(ctx, "1", "2")
			if err != nil || !ok {
				t.Fatalf("%s latest err=%v ok=%v", name, err, ok)
			}
			if !latest.TS.Equal(base.Add(2*time.Second)) || latest.Value != 3 {
				t.Fatalf("%s latest=%v/%v want t2/3 (out-of-order and backfill must not win)", name, latest.TS, latest.Value)
			}
			// Downsample 2 s buckets: [base,base+2s) avg 1.5,
			// [base+2s,base+4s) values 3,4 -> avg 3.5.
			down, err := st.Downsample(series, 2*time.Second)
			if err != nil {
				t.Fatal(err)
			}
			// Buckets: [base-10s] (out-of-order), [base,base+2s) with
			// base/base+1s, and [base+2s,base+4s) with base+2s/base+3s.
			if len(down.Samples) != 3 {
				t.Fatalf("%s downsample buckets=%d want 3: %+v", name, len(down.Samples), down.Samples)
			}
			var main *Sample
			for idx := range down.Samples {
				if down.Samples[idx].TS.Equal(base) {
					main = &down.Samples[idx]
				}
			}
			if main == nil || main.Count != 2 || main.Min != 1 || main.Max != 2 || main.Value != 1.5 {
				t.Fatalf("%s main bucket=%+v all=%+v", name, main, down.Samples)
			}
			policy, err := st.Retention(90)
			if err != nil {
				t.Fatal(err)
			}
			if policy.RawDays != 90 || policy.RollupDays != 400 || !policy.ArchiveMonthly {
				t.Fatalf("%s retention=%+v", name, policy)
			}
			if err := st.Ping(ctx); err != nil {
				t.Fatalf("%s ping: %v", name, err)
			}
			// Bounded samples helper.
			capped := CapSamples(down, 1)
			if len(capped.Samples) != 1 || !capped.Truncated {
				t.Fatalf("%s cap=%+v", name, capped)
			}
			_ = fmt.Sprint(name)
		})
	}
}

// TestCapSamplesKeepsNewest is the P0-3 boundary contract: 24 h/1 min = 1440
// and 7 d/5 min = 2016 buckets must keep the newest tail, never the oldest.
func TestCapSamplesKeepsNewest(t *testing.T) {
	mk := func(n int) Series {
		s := Series{Samples: make([]Sample, 0, n)}
		for i := 0; i < n; i++ {
			s.Samples = append(s.Samples, Sample{TS: time.Unix(int64(i), 0).UTC(), Value: float64(i), Count: 1})
		}
		return s
	}
	all := mk(1440)
	capped := CapSamples(all, 1200)
	if len(capped.Samples) != 1200 || !capped.Truncated {
		t.Fatalf("cap len=%d truncated=%v want 1200/true", len(capped.Samples), capped.Truncated)
	}
	if capped.Samples[0].TS.Unix() != 240 || capped.Samples[len(capped.Samples)-1].TS.Unix() != 1439 {
		t.Fatalf("cap kept wrong window: first=%d last=%d want 240..1439",
			capped.Samples[0].TS.Unix(), capped.Samples[len(capped.Samples)-1].TS.Unix())
	}
	if got := CapSamples(all, 1500); len(got.Samples) != 1440 || got.Truncated {
		t.Fatalf("24h explicit 1500: len=%d truncated=%v", len(got.Samples), got.Truncated)
	}
	week := mk(2016)
	if got := CapSamples(week, 2100); len(got.Samples) != 2016 || got.Truncated {
		t.Fatalf("7d explicit 2100: len=%d truncated=%v", len(got.Samples), got.Truncated)
	}
	got := CapSamples(week, 1200)
	if got.Samples[0].TS.Unix() != 816 || got.Samples[len(got.Samples)-1].TS.Unix() != 2015 {
		t.Fatalf("7d default cap kept %d..%d want 816..2015", got.Samples[0].TS.Unix(), got.Samples[len(got.Samples)-1].TS.Unix())
	}
}
