# backend

Go 1.23 + Kratos v2 + GORM backend for PDM P0-A.

## Layout

- `cmd/server`: server and `-migrate` entrypoint.
- `internal/config`: all environment configuration.
- `internal/api`: HTTP routing, auth/RBAC middleware, request IDs, structured logs.
- `internal/service`: domain rules (equipment, parameters, sensors, points, thresholds, import, audit, stats).
- `internal/store`: GORM repositories, MySQL migrations, Redis/memory cache, seed data.
- `internal/auth`: JWT, bcrypt, permission and menu matrix.
- `internal/observability`: slog JSON logger and Prometheus `/metrics`.
- `internal/ai`: adapter placeholders only (P0-A does not call an LLM).
- `migrations`: append-only MySQL 8 SQL migrations.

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

Integration tests use a temporary SQLite database and the real HTTP router; they
cover A-04..A-16 except the Docker/Compose health case.
