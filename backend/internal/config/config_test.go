package config

import (
	"strings"
	"testing"
)

func baseEnv(t *testing.T) {
	t.Helper()
	t.Setenv("PDM_ENV", "dev")
	t.Setenv("PDM_DB_DRIVER", "sqlite")
	t.Setenv("PDM_DB_DSN", t.TempDir()+"/pdm.db")
	t.Setenv("PDM_REDIS_ADDR", "")
	t.Setenv("PDM_REDIS_PASSWORD", "")
	t.Setenv("PDM_JWT_SECRET", strings.Repeat("a", 32))
	t.Setenv("PDM_SEED_PASSWORD", "seed-password-123")
	t.Setenv("PDM_TRUSTED_PROXIES", "")
}

func TestLoadValidDevConfig(t *testing.T) {
	baseEnv(t)
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.RedisMode != "memory" || c.Addr != ":8080" || c.MaxImportRows != 10000 {
		t.Fatalf("unexpected defaults: %+v", c)
	}
	if len(c.JWTSecret) != 32 {
		t.Fatalf("unexpected secret length: %d", len(c.JWTSecret))
	}
}

func TestLoadRequiresExplicitJWTSecret(t *testing.T) {
	baseEnv(t)
	t.Setenv("PDM_JWT_SECRET", "")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "PDM_JWT_SECRET") {
		t.Fatalf("missing jwt secret accepted: %v", err)
	}
}

func TestLoadRejectsWeakOrPlaceholderSecrets(t *testing.T) {
	baseEnv(t)
	t.Setenv("PDM_JWT_SECRET", "short")
	if _, err := Load(); err == nil {
		t.Fatal("short jwt secret accepted")
	}
	t.Setenv("PDM_JWT_SECRET", "change-me-jwt-secret-at-least-32-characters")
	if _, err := Load(); err == nil {
		t.Fatal("placeholder jwt secret accepted")
	}
	t.Setenv("PDM_JWT_SECRET", strings.Repeat("a", 32))
	t.Setenv("PDM_SEED_PASSWORD", "short")
	if _, err := Load(); err == nil {
		t.Fatal("short seed password accepted")
	}
	t.Setenv("PDM_SEED_PASSWORD", "demo-seed-password")
	if _, err := Load(); err == nil {
		t.Fatal("placeholder seed password accepted")
	}
}

func TestLoadRejectsUnsafeProdAndRedisConfig(t *testing.T) {
	baseEnv(t)
	t.Setenv("PDM_ENV", "prod")
	if _, err := Load(); err == nil {
		t.Fatal("prod accepted sqlite")
	}
	t.Setenv("PDM_ENV", "dev")
	t.Setenv("PDM_REDIS_ADDR", "127.0.0.1:6379")
	if _, err := Load(); err == nil {
		t.Fatal("redis without password accepted")
	}
	t.Setenv("PDM_REDIS_PASSWORD", "change-me-redis-password")
	if _, err := Load(); err == nil {
		t.Fatal("placeholder redis password accepted")
	}
	t.Setenv("PDM_REDIS_PASSWORD", "redis-password-123")
	t.Setenv("PDM_TRUSTED_PROXIES", "127.0.0.1,10.0.0.0/8")
	if _, err := Load(); err != nil {
		t.Fatalf("valid trusted proxies rejected: %v", err)
	}
	t.Setenv("PDM_TRUSTED_PROXIES", "not-a-cidr")
	if _, err := Load(); err == nil {
		t.Fatal("invalid trusted proxy accepted")
	}
}

func TestLoadRejectsUnsupportedDriver(t *testing.T) {
	baseEnv(t)
	t.Setenv("PDM_DB_DRIVER", "postgres")
	if _, err := Load(); err == nil {
		t.Fatal("unsupported driver accepted")
	}
}

func TestLoadProdRequiresExplicitRedis(t *testing.T) {
	baseEnv(t)
	t.Setenv("PDM_ENV", "prod")
	t.Setenv("PDM_DB_DRIVER", "mysql")
	t.Setenv("PDM_DB_PASSWORD", "longpassword")
	t.Setenv("PDM_DB_DSN", "pdm:longpassword@tcp(127.0.0.1:3306)/pdm?parseTime=true")
	t.Setenv("PDM_REDIS_ADDR", "")
	t.Setenv("PDM_REDIS_PASSWORD", "")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "PDM_REDIS_ADDR") {
		t.Fatalf("prod without PDM_REDIS_ADDR accepted or wrong error: %v", err)
	}
	t.Setenv("PDM_REDIS_ADDR", "change-me-redis:6379")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "PDM_REDIS_ADDR") {
		t.Fatalf("prod placeholder PDM_REDIS_ADDR accepted or wrong error: %v", err)
	}
	t.Setenv("PDM_REDIS_ADDR", "redis:6379")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "PDM_REDIS_PASSWORD") {
		t.Fatalf("prod without PDM_REDIS_PASSWORD accepted or wrong error: %v", err)
	}
	t.Setenv("PDM_REDIS_PASSWORD", "change-me-redis-password")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "PDM_REDIS_PASSWORD") {
		t.Fatalf("prod placeholder PDM_REDIS_PASSWORD accepted: %v", err)
	}
	t.Setenv("PDM_REDIS_PASSWORD", "long-redis-password")
	t.Setenv("PDM_PLATFORM_TOKEN", "platform-token-0123456789")
	t.Setenv("PDM_PLATFORM_SIGNING_SECRET", "signing-secret-0123456789")
	t.Setenv("PDM_PLATFORM_STREAM_TOKEN", "stream-token-0123456789")
	c, err := Load()
	if err != nil {
		t.Fatalf("valid prod redis rejected: %v", err)
	}
	if c.RedisMode != "redis" {
		t.Fatalf("prod must use redis mode, got %q", c.RedisMode)
	}
}

func TestLoadRejectsWeakOrPlaceholderDBPassword(t *testing.T) {
	baseEnv(t)
	t.Setenv("PDM_DB_DRIVER", "mysql")
	t.Setenv("PDM_DB_DSN", "pdm:short@tcp(127.0.0.1:3306)/pdm?parseTime=true")
	t.Setenv("PDM_DB_PASSWORD", "short")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "PDM_DB_PASSWORD") {
		t.Fatalf("short db password accepted: %v", err)
	}
	t.Setenv("PDM_DB_PASSWORD", "change-me-db-password")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "PDM_DB_PASSWORD") {
		t.Fatalf("placeholder db password accepted: %v", err)
	}
	t.Setenv("PDM_DB_PASSWORD", "long-db-password-123")
	if _, err := Load(); err != nil {
		t.Fatalf("valid db password rejected: %v", err)
	}
}

func TestLoadProdRequiresSeedPasswordEvenWhenSeedingDisabled(t *testing.T) {
	baseEnv(t)
	t.Setenv("PDM_ENV", "prod")
	t.Setenv("PDM_DB_DRIVER", "mysql")
	t.Setenv("PDM_DB_PASSWORD", "longpassword")
	t.Setenv("PDM_DB_DSN", "pdm:longpassword@tcp(127.0.0.1:3306)/pdm?parseTime=true")
	t.Setenv("PDM_REDIS_ADDR", "redis:6379")
	t.Setenv("PDM_REDIS_PASSWORD", "long-redis-password")
	setProdPlatformSecrets(t)
	t.Setenv("PDM_SEED_ENABLED", "false")
	t.Setenv("PDM_SEED_PASSWORD", "")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "PDM_SEED_PASSWORD") {
		t.Fatalf("prod with seeding disabled accepted an empty seed password: %v", err)
	}
	t.Setenv("PDM_SEED_PASSWORD", "seed-password-123")
	if _, err := Load(); err != nil {
		t.Fatalf("prod with a valid seed password rejected: %v", err)
	}
}
