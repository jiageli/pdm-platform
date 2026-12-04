// Package jobs runs P0-B's single-instance schedule: 1 s latest visibility
// check, 10 s quality/offline sweep, daily 02:00 retention and 02:30 rollup,
// plus monthly archive. P2 can move these to a distributed worker.
package jobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/jiageli/pdm-platform/backend/internal/config"
	"github.com/jiageli/pdm-platform/backend/internal/telemetry"
)

type Scheduler struct {
	Ingest *telemetry.Ingestor
	Cfg    *config.Config
	Log    *slog.Logger
}

func New(ing *telemetry.Ingestor, cfg *config.Config, log *slog.Logger) *Scheduler {
	return &Scheduler{Ingest: ing, Cfg: cfg, Log: log}
}

func (s *Scheduler) Start(ctx context.Context) {
	if s.Ingest == nil {
		return
	}
	go s.oneSecondLoop(ctx)
	go s.tenSecondLoop(ctx)
	go s.dailyLoop(ctx)
}

// Latest is already refreshed synchronously inside the ingest transaction,
// which is stronger than the 1 s async requirement. This 1 s ticker exists so
// the scheduler shape matches design §5.4 and can later refresh a Redis cache.
func (s *Scheduler) oneSecondLoop(ctx context.Context) {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			// Intentionally empty: latest visibility is synchronous (≤1 s).
		}
	}
}

func (s *Scheduler) tenSecondLoop(ctx context.Context) {
	// Run once shortly after startup so a restarted server does not wait a
	// full window before detecting an offline device.
	timer := time.NewTimer(2 * time.Second)
	select {
	case <-ctx.Done():
		timer.Stop()
		return
	case <-timer.C:
	}
	s.runTenSecond(ctx)
	t := time.NewTicker(10 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.runTenSecond(ctx)
		}
	}
}

func (s *Scheduler) runTenSecond(ctx context.Context) {
	callCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	now := time.Now().UTC()
	if err := s.Ingest.RunQualityWindows(callCtx, now); err != nil {
		s.Log.Error("quality window job failed", "error", err.Error())
	}
	if err := s.Ingest.RunOfflineCheck(callCtx, now); err != nil {
		s.Log.Error("offline check job failed", "error", err.Error())
	}
}

func (s *Scheduler) dailyLoop(ctx context.Context) {
	for {
		now := time.Now().UTC()
		maintainAt := nextAt(now, 2, 0)
		rollupAt := nextAt(now, 2, 30)
		next, kind := maintainAt, "maintain"
		if rollupAt.Before(maintainAt) {
			next, kind = rollupAt, "rollup"
		}
		timer := time.NewTimer(time.Until(next))
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
		if kind == "maintain" {
			s.runMaintenance(ctx, time.Now().UTC())
		} else {
			s.runRollup(ctx, time.Now().UTC())
		}
	}
}

func nextAt(now time.Time, hour, minute int) time.Time {
	next := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, time.UTC)
	if !next.After(now) {
		next = next.Add(24 * time.Hour)
	}
	return next
}

func (s *Scheduler) runMaintenance(ctx context.Context, now time.Time) {
	callCtx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	if err := s.Ingest.Maintain(callCtx, now); err != nil {
		s.Log.Error("retention job failed", "error", err.Error())
	}
}

func (s *Scheduler) runRollup(ctx context.Context, now time.Time) {
	callCtx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	yesterday := now.UTC().AddDate(0, 0, -1)
	if err := s.Ingest.RollupDay(callCtx, yesterday); err != nil {
		s.Log.Error("rollup job failed", "error", err.Error())
	}
	if now.Day() == 1 {
		cutoff := now.UTC().AddDate(0, 0, -s.Ingest.RetentionDays)
		if n, err := s.Ingest.ArchiveBefore(callCtx, cutoff, s.Cfg.TSArchiveDir); err != nil {
			s.Log.Error("archive job failed", "error", err.Error())
		} else if n > 0 {
			s.Log.Info("archive job completed", "rows", n, "dir", s.Cfg.TSArchiveDir)
		}
	}
}
