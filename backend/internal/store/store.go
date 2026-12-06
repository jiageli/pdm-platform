package store

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/jiageli/pdm-platform/backend/internal/config"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

const cacheDenyPrefix = "pdm:jwt:deny:"

type Store struct {
	DB    *gorm.DB
	Cache Cache
	cfg   *config.Config
	log   *slog.Logger
}

func Open(cfg *config.Config, log *slog.Logger) (*Store, error) {
	var dial gorm.Dialector
	switch cfg.DBDriver {
	case "mysql":
		dsn := cfg.DBDSN
		dial = mysql.Open(dsn)
	case "sqlite":
		dsn := cfg.DBDSN
		if err := os.MkdirAll(filepath.Dir(dsn), 0o755); err != nil {
			return nil, fmt.Errorf("create sqlite directory: %w", err)
		}
		dial = sqlite.Open(dsn)
	default:
		return nil, fmt.Errorf("unsupported db driver %q", cfg.DBDriver)
	}
	db, err := gorm.Open(dial, &gorm.Config{
		Logger:         logger.Default.LogMode(logger.Silent),
		TranslateError: true,
		NowFunc:        func() time.Time { return time.Now().UTC() },
	})
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	// P2 load target is 2000 devices x 1 Hz. Each ingest is short but issues
	// several queries; a 25-connection pool serialized requests and pushed
	// p95 far above 200 ms. The pool is configurable and still bounded.
	maxOpen := cfg.DBMaxOpenConns
	if maxOpen <= 0 {
		maxOpen = 100
	}
	idle := maxOpen / 4
	if idle < 5 {
		idle = 5
	}
	sqlDB.SetMaxOpenConns(maxOpen)
	sqlDB.SetMaxIdleConns(idle)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)

	var cache Cache
	if cfg.RedisMode == "redis" {
		cache = NewRedisCache(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
		pctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		if err := cache.Ping(pctx); err != nil {
			log.Warn("redis unavailable at startup", "addr", cfg.RedisAddr, "error", err.Error())
		}
		cancel()
	} else {
		cache = NewMemoryCache()
		log.Warn("PDM_REDIS_ADDR is empty: using in-memory cache (development only)")
	}
	return &Store{DB: db, Cache: cache, cfg: cfg, log: log}, nil
}

func (s *Store) Close() error {
	if s.Cache != nil {
		_ = s.Cache.Close()
	}
	sqlDB, err := s.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

func (s *Store) PingDB(ctx context.Context) error {
	sqlDB, err := s.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}

func (s *Store) PingCache(ctx context.Context) error {
	if s.Cache == nil {
		return errors.New("cache unavailable")
	}
	return s.Cache.Ping(ctx)
}

func (s *Store) Revoke(ctx context.Context, jti string, ttl time.Duration) error {
	return s.Cache.Set(ctx, cacheDenyPrefix+jti, "1", ttl)
}

func (s *Store) IsRevoked(ctx context.Context, jti string) (bool, error) {
	_, err := s.Cache.Get(ctx, cacheDenyPrefix+jti)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	// Fail closed: if the denylist is unreachable we cannot prove that a
	// logged-out token is still valid, so the request must be rejected with
	// 503 DEPENDENCY_UNAVAILABLE (requirement §5.7, A-25).
	return false, fmt.Errorf("%w: jwt denylist: %v", model.ErrDependencyUnavailable, err)
}

func (s *Store) InvalidateOrgCache(ctx context.Context, orgID model.ID) {
	_ = s.Cache.Delete(ctx, "pdm:org:closure:"+orgID.String())
}

// Tx runs fn inside a transaction; any error rolls back all writes including
// audit rows, which is the audit atomicity guarantee of P0-A.
func (s *Store) Tx(ctx context.Context, fn func(tx *gorm.DB) error) error {
	return s.DB.WithContext(ctx).Transaction(fn)
}

func (s *Store) IsMySQL() bool { return s.cfg.DBDriver == "mysql" }
