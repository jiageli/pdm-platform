package config

import (
	"strings"
	"testing"
)

func setProdPlatformSecrets(t *testing.T) {
	t.Helper()
	t.Setenv("PDM_PLATFORM_TOKEN", "platform-token-0123456789")
	t.Setenv("PDM_PLATFORM_SIGNING_SECRET", "signing-secret-0123456789")
	t.Setenv("PDM_PLATFORM_STREAM_TOKEN", "stream-token-0123456789")
}

func TestP2ProdPlatformRealRequiresSecrets(t *testing.T) {
	baseEnv(t)
	t.Setenv("PDM_ENV", "prod")
	t.Setenv("PDM_DB_DRIVER", "mysql")
	t.Setenv("PDM_DB_PASSWORD", "longpassword")
	t.Setenv("PDM_DB_DSN", "pdm:longpassword@tcp(127.0.0.1:3306)/pdm?parseTime=true")
	t.Setenv("PDM_REDIS_ADDR", "redis:6379")
	t.Setenv("PDM_REDIS_PASSWORD", "long-redis-password")
	t.Setenv("PDM_PLATFORM_MODE", "real")
	t.Setenv("PDM_PLATFORM_BASE_URL", "https://platform.invalid")
	t.Setenv("PDM_PLATFORM_TOKEN", "")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "PDM_PLATFORM_TOKEN") {
		t.Fatalf("real platform without token accepted: %v", err)
	}
	setProdPlatformSecrets(t)
	if _, err := Load(); err != nil {
		t.Fatalf("complete real platform config rejected: %v", err)
	}
}

func TestP2ProdOIDCRequiresFullConfig(t *testing.T) {
	baseEnv(t)
	t.Setenv("PDM_ENV", "prod")
	t.Setenv("PDM_DB_DRIVER", "mysql")
	t.Setenv("PDM_DB_PASSWORD", "longpassword")
	t.Setenv("PDM_DB_DSN", "pdm:longpassword@tcp(127.0.0.1:3306)/pdm?parseTime=true")
	t.Setenv("PDM_REDIS_ADDR", "redis:6379")
	t.Setenv("PDM_REDIS_PASSWORD", "long-redis-password")
	setProdPlatformSecrets(t)
	t.Setenv("PDM_SSO_MODE", "oidc")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "PDM_SSO_CLIENT_ID") {
		t.Fatalf("prod oidc without client accepted: %v", err)
	}
	t.Setenv("PDM_SSO_CLIENT_ID", "client")
	t.Setenv("PDM_SSO_CLIENT_SECRET", "client-secret")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "PDM_OIDC_AUTHORIZE_URL") {
		t.Fatalf("prod oidc without endpoints accepted: %v", err)
	}
}

func TestP2ProdMockRequiresExplicitAck(t *testing.T) {
	baseEnv(t)
	t.Setenv("PDM_ENV", "prod")
	t.Setenv("PDM_DB_DRIVER", "mysql")
	t.Setenv("PDM_DB_PASSWORD", "longpassword")
	t.Setenv("PDM_DB_DSN", "pdm:longpassword@tcp(127.0.0.1:3306)/pdm?parseTime=true")
	t.Setenv("PDM_REDIS_ADDR", "redis:6379")
	t.Setenv("PDM_REDIS_PASSWORD", "long-redis-password")
	setProdPlatformSecrets(t)
	t.Setenv("PDM_MOCK_ALLOW", "true")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "PDM_MOCK_ALLOW_ACK") {
		t.Fatalf("prod mock without ack accepted: %v", err)
	}
	t.Setenv("PDM_MOCK_ALLOW_ACK", "true")
	if _, err := Load(); err != nil {
		t.Fatalf("acknowledged mock rejected: %v", err)
	}
}

func TestP2ImageDigestFormat(t *testing.T) {
	baseEnv(t)
	t.Setenv("PDM_IMAGE_DIGEST", "not-a-digest")
	if _, err := Load(); err == nil {
		t.Fatal("invalid image digest accepted")
	}
	t.Setenv("PDM_IMAGE_DIGEST", "sha256:"+strings.Repeat("a", 64))
	if _, err := Load(); err != nil {
		t.Fatalf("valid digest rejected: %v", err)
	}
}

func TestP2InvalidModesRejected(t *testing.T) {
	baseEnv(t)
	t.Setenv("PDM_SSO_MODE", "saml")
	if _, err := Load(); err == nil {
		t.Fatal("invalid SSO mode accepted")
	}
	t.Setenv("PDM_SSO_MODE", "mock")
	t.Setenv("PDM_PLATFORM_MODE", "hybrid")
	if _, err := Load(); err == nil {
		t.Fatal("invalid platform mode accepted")
	}
	t.Setenv("PDM_PLATFORM_MODE", "mock")
	t.Setenv("PDM_MODEL_MODE", "training")
	if _, err := Load(); err == nil {
		t.Fatal("invalid model mode accepted")
	}
}

func TestP2ProdMockStillRequiresPlatformSecrets(t *testing.T) {
	baseEnv(t)
	t.Setenv("PDM_ENV", "prod")
	t.Setenv("PDM_DB_DRIVER", "mysql")
	t.Setenv("PDM_DB_PASSWORD", "longpassword")
	t.Setenv("PDM_DB_DSN", "pdm:longpassword@tcp(127.0.0.1:3306)/pdm?parseTime=true")
	t.Setenv("PDM_REDIS_ADDR", "redis:6379")
	t.Setenv("PDM_REDIS_PASSWORD", "long-redis-password")
	t.Setenv("PDM_PLATFORM_MODE", "mock")
	t.Setenv("PDM_MOCK_ALLOW", "true")
	t.Setenv("PDM_MOCK_ALLOW_ACK", "true")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "PDM_PLATFORM_TOKEN") {
		t.Fatalf("prod mock without platform token accepted: %v", err)
	}
	setProdPlatformSecrets(t)
	if _, err := Load(); err != nil {
		t.Fatalf("prod mock with platform secrets rejected: %v", err)
	}
}
