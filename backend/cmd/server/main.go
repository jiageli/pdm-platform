package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"

	klog "github.com/go-kratos/kratos/v2/log"
	khttp "github.com/go-kratos/kratos/v2/transport/http"

	"github.com/jiageli/pdm-platform/backend/internal/api"
	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/config"
	"github.com/jiageli/pdm-platform/backend/internal/jobs"
	"github.com/jiageli/pdm-platform/backend/internal/observability"
	"github.com/jiageli/pdm-platform/backend/internal/service"
	"github.com/jiageli/pdm-platform/backend/internal/store"
)

const version = "0.3.0-p2"

func main() {
	migrateOnly := flag.Bool("migrate", false, "apply migrations and seed data, then exit")
	healthcheck := flag.Bool("healthcheck", false, "probe the local /api/v1/health endpoint and exit")
	flag.Parse()

	if *healthcheck {
		url := os.Getenv("PDM_HEALTHCHECK_URL")
		if url == "" {
			url = "http://127.0.0.1:8080/api/v1/health"
		}
		client := &http.Client{Timeout: 4 * time.Second}
		resp, err := client.Get(url)
		if err != nil {
			fmt.Fprintf(os.Stderr, "healthcheck: %v\n", err)
			os.Exit(1)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			fmt.Fprintf(os.Stderr, "healthcheck: status=%d\n", resp.StatusCode)
			os.Exit(1)
		}
		return
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config: %v\n", err)
		os.Exit(1)
	}
	log := observability.NewLogger(cfg.LogLevel)
	klog.SetLogger(observability.NewKratosLogger(log))
	log.Info("pdm-backend starting", "version", version, "phase", "P2", "env", cfg.Env, "addr", cfg.Addr, "dbDriver", cfg.DBDriver, "redisMode", cfg.RedisMode)

	st, err := store.Open(cfg, log)
	if err != nil {
		log.Error("open store failed", "error", err.Error())
		os.Exit(1)
	}
	defer st.Close()

	ctx := context.Background()
	if cfg.AutoMigrate || *migrateOnly {
		if err := st.Migrate(ctx); err != nil {
			log.Error("migration failed", "error", err.Error())
			os.Exit(1)
		}
		if err := st.Seed(ctx, cfg.SeedPassword); err != nil {
			log.Error("seed failed", "error", err.Error())
			os.Exit(1)
		}
	}
	if *migrateOnly {
		log.Info("migrations and seed completed")
		return
	}

	am := auth.NewManager(cfg.JWTSecret, cfg.JWTTTL, st)
	svc := service.New(st, cfg, am, log)

	go purgeLoop(ctx, svc, log)
	go svc.StartP1Workers(ctx)
	go svc.StartP2Workers(ctx)
	if cfg.JobsEnabled {
		jobs.New(svc.Ingest, cfg, log).Start(ctx)
	}

	metrics := observability.NewMetrics(version)
	svc.Metrics = metrics
	svc.Ingest.Metrics = metrics
	apiServer := api.New(svc, cfg, log, metrics)
	srv := khttp.NewServer(
		khttp.Address(cfg.Addr),
		khttp.Timeout(cfg.RequestTimeout),
	)
	srv.HandlePrefix("/", apiServer.Handler())

	errCh := make(chan error, 1)
	go func() {
		if err := srv.Start(ctx); err != nil {
			errCh <- err
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	select {
	case s := <-sig:
		log.Info("shutdown signal received", "signal", s.String())
	case err := <-errCh:
		log.Error("server stopped unexpectedly", "error", err.Error())
		os.Exit(1)
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Stop(shutdownCtx); err != nil {
		log.Error("graceful shutdown failed", "error", err.Error())
	}
	log.Info("pdm-backend stopped")
}

func purgeLoop(ctx context.Context, svc *service.Service, log interface{ Info(string, ...any) }) {
	loc, err := time.LoadLocation(svc.Cfg.CleanupTZ)
	if err != nil {
		log.Info("cleanup timezone invalid, falling back to UTC", "error", err.Error())
		loc = time.UTC
	}
	for {
		now := time.Now().In(loc)
		next := time.Date(now.Year(), now.Month(), now.Day(), 3, 0, 0, 0, loc)
		if !next.After(now) {
			next = next.Add(24 * time.Hour)
		}
		timer := time.NewTimer(time.Until(next))
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
			n, err := svc.PurgeExpiredEquipments(ctx, time.Now().UTC())
			if err != nil {
				log.Info("equipment purge failed", "error", err.Error())
			} else if n > 0 {
				log.Info("equipment purge completed", "purged", n)
			}
			if qn, qerr := svc.PurgeExpiredQaMessages(ctx, time.Now().UTC()); qerr != nil {
				log.Info("qa purge failed", "error", qerr.Error())
			} else if qn > 0 {
				log.Info("qa purge completed", "purged", qn)
			}
		}
	}
}
