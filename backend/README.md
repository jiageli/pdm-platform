# backend

Go 1.23 + Kratos v2 + GORM backend for PDM P0-A/P0-B.

## Layout

- `cmd/server`: server and `-migrate` entrypoint.
- `internal/config`: all environment configuration.
- `internal/api`: HTTP routing, auth/RBAC middleware, request IDs, structured logs.
- `internal/service`: domain rules (equipment, parameters, sensors, points, thresholds, import, audit, stats).
- `internal/store`: GORM repositories, MySQL migrations, Redis/memory cache, seed data.
- `internal/auth`: JWT/device-token principal, bcrypt, permission and menu matrix.
- `internal/timeseries`: stable `TimeSeriesStore` interface, MySQL/SQLite partitioned stub, memory stub and contract test.
- `internal/telemetry`: batch ingest (≤1000 points), idempotency, quality rules, threshold evaluation, offline/flat/missing jobs.
- `internal/alarm`: suppression/dedup key (`device+point+param+type+level+UTC-date`).
- `internal/service/health`: score rules (`FAULT -30` … `STOP -20`) and level boundaries.
- `internal/monitor`: 20/30/40 Hz ±5% condition matching.
- `internal/collector`: HTTP-only `Collect/Flush/Heartbeat` adapter contract; no DB/Redis imports.
- `internal/jobs`: 1 s/10 s/02:00/02:30/monthly scheduler.
- `internal/observability`: slog JSON logger and Prometheus `/metrics` (HTTP + telemetry/alarm/quality/TS metrics).
- `internal/ai`: adapter placeholders only (P0-A/P0-B do not call an LLM).
- `migrations`: append-only MySQL 8 SQL migrations (`000010`–`000013` are P0-B).

## Local run (SQLite fallback, no Docker needed)

```bash
cd backend
PDM_DB_DRIVER=sqlite PDM_DB_DSN=/tmp/pdm.db \
PDM_REDIS_ADDR= \
PDM_JWT_SECRET='<32+-char-random-secret>' \
PDM_SEED_PASSWORD='<local-strong-password>' \
go run ./cmd/server
```

The empty `PDM_REDIS_ADDR` selects the in-memory cache; production compose always
supplies Redis 7. `go run` uses the repository root `.git`, so on runners with a
broken Git configuration add `GOFLAGS=-buildvcs=false`.

## Tests

```bash
cd backend
GOFLAGS=-buildvcs=false go vet ./...
GOFLAGS=-buildvcs=false go test ./... -count=1
```

Unit/API tests use a temporary SQLite database and the real HTTP router. The P0-1/
P0-2 regressions require a real MySQL 8 and never fall back to SQLite:

```bash
PDM_MYSQL_TEST_DSN='pdm:<pw>@tcp(127.0.0.1:3306)/pdm_it?parseTime=true&charset=utf8mb4&loc=UTC' \
GOFLAGS=-buildvcs=false go test -tags=integration ./internal/telemetry \
  -run 'TestMySQLLatestRefresh|TestMySQL90sNotOffline|TestRollup500Points24hMySQL|TestArchiveRetentionBatchMySQL' \
  -count=1 -v -timeout 45m
```

P0-B coverage adds `internal/api/p0b_test.go` (B-01/B-02/B-03/B-05..B-10/B-13/B-14,
D-01..D-03/D-05), `internal/telemetry/ingest_test.go` (B-04/B-12),
`internal/timeseries/contract_test.go` (D-07), `internal/collector/collector_test.go`
(D-08), `internal/monitor/condition_test.go` (D-04) and
`internal/service/health/health_test.go` (B-11).

## P0-B HTTP acceptance through the public edge

Start the stack (MySQL 8 + Redis 7 + backend + nginx on `:30030`), then:

```bash
BASE=http://127.0.0.1:30030 \
PDM_SEED_PASSWORD='<local-strong-password>' \
bash scripts/acceptance-p0b.sh
```

The script only uses public HTTP responses (no SQLite/MySQL direct reads), never
prints or stores a credential, and writes JSON evidence to `backend/artifacts/p0b/`
(ignored by git). Go-only cases are run with the commands listed in the task
acceptance matrix.
