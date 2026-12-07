package config

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config is entirely environment driven. Secrets have no defaults: the
// process refuses to start unless JWT and seed credentials are explicitly
// injected and strong enough (requirement §5.7 / A-18).
type Config struct {
	Env             string
	Addr            string
	DBDriver        string
	DBDSN           string
	DBMaxOpenConns  int
	AutoMigrate     bool
	RedisAddr       string
	RedisPassword   string
	RedisDB         int
	RedisMode       string
	JWTSecret       []byte
	JWTTTL          time.Duration
	SeedPassword    string
	SeedEnabled     bool
	SSOMode         string
	ImportDir       string
	MaxUploadBytes  int64
	MaxImportRows   int
	MaxExportRows   int
	LoginRateLimit  int
	RequestTimeout  time.Duration
	ShutdownTimeout time.Duration
	LogLevel        string
	MetricsEnabled  bool
	CleanupTZ       string
	TrustedProxies  []string

	// P0-B telemetry / alarm / health / device-token knobs. Every value is
	// environment driven and has a safe non-secret default.
	TSRetentionDays      int
	TSRollupDays         int
	TSArchiveDir         string
	RollupWindowMinutes  int
	QualityRetentionDays int
	OfflineSeconds       int
	AlarmMinPoints       int
	TelemetryMaxBatch    int
	TelemetryMaxBytes    int64
	TelemetryRateLimit   int
	DeviceTokenTTLDays   int
	JobsEnabled          bool

	// P1 AI orchestration. The backend never receives an LLM credential:
	// it only holds the internal AI-service bearer token. Model endpoint/key
	// stay in the ai container and are never logged.
	AIBaseURL        string
	AIAPIToken       string
	AITimeout        time.Duration
	MechanismMode    string
	ModelServiceURL  string
	MechanismTimeout time.Duration
	P1WorkerEnabled  bool

	// P2 platform integration. Integration mode is explicit per adapter:
	// mock/stub must be visible in every response and never presented as a
	// real integration. Secrets stay environment-only.
	PublicBaseURL            string
	FrontendURL              string
	SSOClientID              string
	SSOClientSecret          string
	SSOOIDCIssuer            string
	SSOOIDCAuthorizeURL      string
	SSOOIDCTokenURL          string
	SSOOIDCUserinfoURL       string
	SSOOIDCJWKSURL           string
	SSORedirectURI           string
	SSOScopes                string
	PlatformMode             string
	PlatformBaseURL          string
	PlatformToken            string
	PlatformSigningSecret    string
	PlatformStreamToken      string
	MockAllow                bool
	ModelMode                string
	ModelProbeInterval       time.Duration
	ModelCircuitCooldown     time.Duration
	ModelFailureThreshold    int
	BreakGlassEnabled        bool
	AuditFailInject          bool
	IntegrationWorkerEnabled bool
	ImageDigest              string
	BuildVersion             string
	BuildCommit              string
	BuildBuiltAt             string
}

func Load() (*Config, error) {
	c := &Config{
		Env:             strings.ToLower(env("PDM_ENV", "dev")),
		Addr:            env("PDM_ADDR", ":8080"),
		DBDriver:        strings.ToLower(env("PDM_DB_DRIVER", "sqlite")),
		DBDSN:           os.Getenv("PDM_DB_DSN"),
		DBMaxOpenConns:  envInt("PDM_DB_MAX_OPEN_CONNS", 100),
		AutoMigrate:     envBool("PDM_AUTO_MIGRATE", true),
		RedisAddr:       os.Getenv("PDM_REDIS_ADDR"),
		RedisPassword:   os.Getenv("PDM_REDIS_PASSWORD"),
		RedisDB:         envInt("PDM_REDIS_DB", 0),
		SeedPassword:    os.Getenv("PDM_SEED_PASSWORD"),
		SeedEnabled:     envBool("PDM_SEED_ENABLED", true),
		SSOMode:         env("PDM_SSO_MODE", "mock"),
		ImportDir:       env("PDM_IMPORT_DIR", "./data/imports"),
		MaxUploadBytes:  int64(envInt("PDM_IMPORT_MAX_BYTES", 50*1024*1024)),
		MaxImportRows:   envInt("PDM_IMPORT_MAX_ROWS", 10000),
		MaxExportRows:   envInt("PDM_EXPORT_MAX_ROWS", 50000),
		LoginRateLimit:  envInt("PDM_LOGIN_RATE_LIMIT", 5),
		RequestTimeout:  envDuration("PDM_REQUEST_TIMEOUT", 120*time.Second),
		ShutdownTimeout: envDuration("PDM_SHUTDOWN_TIMEOUT", 15*time.Second),
		LogLevel:        env("PDM_LOG_LEVEL", "info"),
		MetricsEnabled:  envBool("PDM_METRICS_ENABLED", true),
		CleanupTZ:       env("PDM_CLEANUP_TZ", "Asia/Shanghai"),

		TSRetentionDays:      envInt("PDM_TS_RETENTION_DAYS", 90),
		TSRollupDays:         envInt("PDM_TS_ROLLUP_DAYS", 400),
		TSArchiveDir:         env("PDM_TS_ARCHIVE_DIR", "./data/ts-archive"),
		RollupWindowMinutes:  envInt("PDM_ROLLUP_WINDOW_MINUTES", 10),
		QualityRetentionDays: envInt("PDM_QUALITY_RETENTION_DAYS", 30),
		OfflineSeconds:       envInt("PDM_OFFLINE_SECONDS", 60),
		AlarmMinPoints:       envInt("PDM_ALARM_MIN_POINTS", 3),
		TelemetryMaxBatch:    envInt("PDM_TELEMETRY_MAX_BATCH", 1000),
		TelemetryMaxBytes:    int64(envInt("PDM_TELEMETRY_MAX_BYTES", 2*1024*1024)),
		TelemetryRateLimit:   envInt("PDM_TELEMETRY_RATE_LIMIT", 200),
		DeviceTokenTTLDays:   envInt("PDM_DEVICE_TOKEN_TTL_DAYS", 90),
		JobsEnabled:          envBool("PDM_JOBS_ENABLED", true),

		AIBaseURL:        env("PDM_AI_BASE_URL", ""),
		AIAPIToken:       os.Getenv("PDM_AI_API_TOKEN"),
		AITimeout:        envDuration("PDM_AI_TIMEOUT_SECONDS", 12*time.Second),
		MechanismMode:    strings.ToLower(env("PDM_MECHANISM_MODE", "stub")),
		ModelServiceURL:  os.Getenv("PDM_MODEL_SERVICE_URL"),
		MechanismTimeout: envDuration("PDM_MODEL_TIMEOUT_SECONDS", 10*time.Second),
		P1WorkerEnabled:  envBool("PDM_P1_WORKER_ENABLED", true),

		PublicBaseURL:            env("PDM_PUBLIC_BASE_URL", "http://127.0.0.1:30030"),
		FrontendURL:              env("PDM_FRONTEND_URL", "http://127.0.0.1:30030"),
		SSOClientID:              os.Getenv("PDM_SSO_CLIENT_ID"),
		SSOClientSecret:          os.Getenv("PDM_SSO_CLIENT_SECRET"),
		SSOOIDCIssuer:            os.Getenv("PDM_OIDC_ISSUER"),
		SSOOIDCAuthorizeURL:      os.Getenv("PDM_OIDC_AUTHORIZE_URL"),
		SSOOIDCTokenURL:          os.Getenv("PDM_OIDC_TOKEN_URL"),
		SSOOIDCUserinfoURL:       os.Getenv("PDM_OIDC_USERINFO_URL"),
		SSOOIDCJWKSURL:           os.Getenv("PDM_OIDC_JWKS_URL"),
		SSORedirectURI:           env("PDM_SSO_REDIRECT_URI", env("PDM_PUBLIC_BASE_URL", "http://127.0.0.1:30030")+"/api/v1/auth/sso/callback"),
		SSOScopes:                env("PDM_SSO_SCOPES", "openid profile email"),
		PlatformMode:             strings.ToLower(env("PDM_PLATFORM_MODE", "mock")),
		PlatformBaseURL:          os.Getenv("PDM_PLATFORM_BASE_URL"),
		PlatformToken:            os.Getenv("PDM_PLATFORM_TOKEN"),
		PlatformSigningSecret:    os.Getenv("PDM_PLATFORM_SIGNING_SECRET"),
		PlatformStreamToken:      os.Getenv("PDM_PLATFORM_STREAM_TOKEN"),
		MockAllow:                envBool("PDM_MOCK_ALLOW", false),
		ModelMode:                strings.ToLower(env("PDM_MODEL_MODE", "stub")),
		ModelProbeInterval:       envDuration("PDM_MODEL_PROBE_INTERVAL", 30*time.Second),
		ModelCircuitCooldown:     envDuration("PDM_MODEL_CIRCUIT_COOLDOWN", 60*time.Second),
		ModelFailureThreshold:    envInt("PDM_MODEL_FAILURE_THRESHOLD", 3),
		BreakGlassEnabled:        envBool("PDM_BREAK_GLASS_ENABLED", false),
		AuditFailInject:          envBool("PDM_AUDIT_FAIL_INJECT", false),
		IntegrationWorkerEnabled: envBool("PDM_INTEGRATION_WORKER_ENABLED", true),
		ImageDigest:              env("PDM_IMAGE_DIGEST", "sha256:"+strings.Repeat("0", 64)),
		BuildVersion:             env("PDM_BUILD_VERSION", "0.3.0-p2"),
		BuildCommit:              env("PDM_BUILD_COMMIT", "unknown"),
		BuildBuiltAt:             env("PDM_BUILD_BUILT_AT", "1970-01-01T00:00:00Z"),
	}
	if c.DBDriver == "" {
		c.DBDriver = "sqlite"
	}
	if c.DBDriver != "mysql" && c.DBDriver != "sqlite" {
		return nil, fmt.Errorf("PDM_DB_DRIVER must be mysql or sqlite, got %q", c.DBDriver)
	}
	if c.DBMaxOpenConns < 5 || c.DBMaxOpenConns > 300 {
		return nil, fmt.Errorf("PDM_DB_MAX_OPEN_CONNS must be between 5 and 300")
	}
	if c.DBDriver == "sqlite" {
		if c.DBDSN == "" {
			c.DBDSN = env("PDM_SQLITE_PATH", "./data/pdm.db")
		}
	}
	if c.DBDriver == "mysql" {
		if c.DBDSN == "" {
			return nil, fmt.Errorf("PDM_DB_DSN is required when PDM_DB_DRIVER=mysql")
		}
		if unsafeSecret(c.DBDSN) {
			return nil, fmt.Errorf("PDM_DB_DSN still contains a placeholder password")
		}
		// The password must be strong even outside prod: compose interpolates
		// it into the DSN and the API, and a short/placeholder value would be
		// silently usable. There is no generated fallback.
		if err := checkSecret("PDM_DB_PASSWORD", os.Getenv("PDM_DB_PASSWORD"), 12); err != nil {
			return nil, err
		}
	}
	// Redis is a hard dependency in production. There is deliberately no
	// production path to MemoryCache: a missing address/password is a fatal
	// configuration error, not a silent degradation (requirement §5.7/§5.8,
	// design §5.1.1, A-26).
	if c.Env == "prod" {
		if strings.TrimSpace(c.RedisAddr) == "" {
			return nil, fmt.Errorf("PDM_REDIS_ADDR is required when PDM_ENV=prod (memory cache is not allowed)")
		}
		if unsafeSecret(c.RedisAddr) {
			return nil, fmt.Errorf("PDM_REDIS_ADDR must not be a placeholder value")
		}
		if strings.TrimSpace(c.RedisPassword) == "" {
			return nil, fmt.Errorf("PDM_REDIS_PASSWORD is required when PDM_ENV=prod (memory cache is not allowed)")
		}
	}
	if c.RedisAddr == "" {
		c.RedisMode = "memory"
	} else {
		c.RedisMode = "redis"
		if strings.TrimSpace(c.RedisPassword) == "" {
			return nil, fmt.Errorf("PDM_REDIS_PASSWORD is required when PDM_REDIS_ADDR is set")
		}
		if unsafeSecret(c.RedisPassword) {
			return nil, fmt.Errorf("PDM_REDIS_PASSWORD must not be a placeholder value")
		}
	}

	secret := os.Getenv("PDM_JWT_SECRET")
	if err := checkSecret("PDM_JWT_SECRET", secret, 32); err != nil {
		return nil, err
	}
	c.JWTSecret = []byte(secret)
	c.JWTTTL = envDuration("PDM_JWT_TTL", 8*time.Hour)
	if c.JWTTTL <= 0 || c.JWTTTL > 24*time.Hour {
		return nil, fmt.Errorf("PDM_JWT_TTL must be between 1s and 24h")
	}
	// Production must always carry a real seed password, even when seeding is
	// disabled: PDM_SEED_PASSWORD is a mandatory prod secret (requirement F6)
	// and PDM_SEED_ENABLED=false must not be a way to bypass that check.
	if c.Env == "prod" {
		if err := checkSecret("PDM_SEED_PASSWORD", c.SeedPassword, 12); err != nil {
			return nil, err
		}
	} else if c.SeedEnabled {
		if err := checkSecret("PDM_SEED_PASSWORD", c.SeedPassword, 12); err != nil {
			return nil, err
		}
	}
	if c.Env == "prod" && c.DBDriver == "sqlite" {
		return nil, fmt.Errorf("PDM_ENV=prod does not allow PDM_DB_DRIVER=sqlite")
	}
	rawProxies := strings.TrimSpace(os.Getenv("PDM_TRUSTED_PROXIES"))
	if rawProxies != "" {
		for _, part := range strings.Split(rawProxies, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			if _, _, err := net.ParseCIDR(part); err != nil {
				if net.ParseIP(part) == nil {
					return nil, fmt.Errorf("PDM_TRUSTED_PROXIES contains invalid CIDR/IP %q", part)
				}
			}
			c.TrustedProxies = append(c.TrustedProxies, part)
		}
	}
	if c.MaxUploadBytes <= 0 || c.MaxUploadBytes > 200*1024*1024 {
		return nil, fmt.Errorf("PDM_IMPORT_MAX_BYTES out of range")
	}
	if c.MaxImportRows <= 0 || c.MaxImportRows > 100000 {
		return nil, fmt.Errorf("PDM_IMPORT_MAX_ROWS out of range")
	}
	if c.MaxExportRows <= 0 || c.MaxExportRows > 500000 {
		return nil, fmt.Errorf("PDM_EXPORT_MAX_ROWS out of range")
	}
	if c.LoginRateLimit <= 0 {
		c.LoginRateLimit = 5
	}
	if _, err := time.LoadLocation(c.CleanupTZ); err != nil {
		return nil, fmt.Errorf("PDM_CLEANUP_TZ must be a valid IANA timezone: %w", err)
	}
	if c.TSRetentionDays < 1 || c.TSRetentionDays > 3650 {
		return nil, fmt.Errorf("PDM_TS_RETENTION_DAYS must be between 1 and 3650")
	}
	if c.TSRollupDays < c.TSRetentionDays || c.TSRollupDays > 3650 {
		return nil, fmt.Errorf("PDM_TS_ROLLUP_DAYS must be >= PDM_TS_RETENTION_DAYS and <= 3650")
	}
	if strings.TrimSpace(c.TSArchiveDir) == "" {
		return nil, fmt.Errorf("PDM_TS_ARCHIVE_DIR must not be empty")
	}
	if c.RollupWindowMinutes < 1 || c.RollupWindowMinutes > 60 {
		return nil, fmt.Errorf("PDM_ROLLUP_WINDOW_MINUTES must be between 1 and 60")
	}
	if c.QualityRetentionDays < 1 || c.QualityRetentionDays > 365 {
		return nil, fmt.Errorf("PDM_QUALITY_RETENTION_DAYS must be between 1 and 365")
	}
	if c.OfflineSeconds < 10 || c.OfflineSeconds > 3600 {
		return nil, fmt.Errorf("PDM_OFFLINE_SECONDS must be between 10 and 3600")
	}
	if c.AlarmMinPoints < 1 || c.AlarmMinPoints > 60 {
		return nil, fmt.Errorf("PDM_ALARM_MIN_POINTS must be between 1 and 60")
	}
	if c.TelemetryMaxBatch < 1 || c.TelemetryMaxBatch > 10000 {
		return nil, fmt.Errorf("PDM_TELEMETRY_MAX_BATCH must be between 1 and 10000")
	}
	if c.TelemetryMaxBytes < 1024 || c.TelemetryMaxBytes > 32*1024*1024 {
		return nil, fmt.Errorf("PDM_TELEMETRY_MAX_BYTES must be between 1KiB and 32MiB")
	}
	if c.TelemetryRateLimit < 1 || c.TelemetryRateLimit > 100000 {
		return nil, fmt.Errorf("PDM_TELEMETRY_RATE_LIMIT must be between 1 and 100000")
	}
	if c.DeviceTokenTTLDays < 1 || c.DeviceTokenTTLDays > 365 {
		return nil, fmt.Errorf("PDM_DEVICE_TOKEN_TTL_DAYS must be between 1 and 365")
	}
	switch c.MechanismMode {
	case "stub", "mock", "remote":
	default:
		return nil, fmt.Errorf("PDM_MECHANISM_MODE must be stub, mock or remote")
	}
	if c.AITimeout <= 0 || c.AITimeout > 30*time.Second {
		return nil, fmt.Errorf("PDM_AI_TIMEOUT_SECONDS must be between 1s and 30s")
	}
	if c.MechanismTimeout <= 0 || c.MechanismTimeout > 30*time.Second {
		return nil, fmt.Errorf("PDM_MODEL_TIMEOUT_SECONDS must be between 1s and 30s")
	}
	switch c.SSOMode {
	case "mock", "oidc":
	default:
		return nil, fmt.Errorf("PDM_SSO_MODE must be mock or oidc")
	}
	switch c.PlatformMode {
	case "mock", "real":
	default:
		return nil, fmt.Errorf("PDM_PLATFORM_MODE must be mock or real")
	}
	switch c.ModelMode {
	case "stub", "remote":
	default:
		return nil, fmt.Errorf("PDM_MODEL_MODE must be stub or remote")
	}
	// Production always requires the platform service credentials, even in
	// mock mode: the HMAC-protected integration routes are mounted either way
	// and must never fall back to an empty token. Mock affects the upstream
	// adapter, not authentication of the local service account.
	if c.Env == "prod" {
		if err := checkSecret("PDM_PLATFORM_TOKEN", c.PlatformToken, 16); err != nil {
			return nil, err
		}
		if err := checkSecret("PDM_PLATFORM_SIGNING_SECRET", c.PlatformSigningSecret, 16); err != nil {
			return nil, err
		}
		if err := checkSecret("PDM_PLATFORM_STREAM_TOKEN", c.PlatformStreamToken, 16); err != nil {
			return nil, err
		}
	}
	if c.PlatformMode == "real" {
		if strings.TrimSpace(c.PlatformBaseURL) == "" {
			return nil, fmt.Errorf("PDM_PLATFORM_BASE_URL is required when PDM_PLATFORM_MODE=real")
		}
		if err := checkSecret("PDM_PLATFORM_TOKEN", c.PlatformToken, 16); err != nil {
			return nil, err
		}
		if err := checkSecret("PDM_PLATFORM_SIGNING_SECRET", c.PlatformSigningSecret, 16); err != nil {
			return nil, err
		}
		if err := checkSecret("PDM_PLATFORM_STREAM_TOKEN", c.PlatformStreamToken, 16); err != nil {
			return nil, err
		}
	}
	if c.SSOMode == "oidc" && c.Env == "prod" {
		if strings.TrimSpace(c.SSOClientID) == "" {
			return nil, fmt.Errorf("PDM_SSO_CLIENT_ID is required when PDM_SSO_MODE=oidc")
		}
		if err := checkSecret("PDM_SSO_CLIENT_SECRET", c.SSOClientSecret, 8); err != nil {
			return nil, err
		}
		if strings.TrimSpace(c.SSOOIDCAuthorizeURL) == "" || strings.TrimSpace(c.SSOOIDCTokenURL) == "" || strings.TrimSpace(c.SSOOIDCUserinfoURL) == "" || strings.TrimSpace(c.SSOOIDCJWKSURL) == "" {
			return nil, fmt.Errorf("PDM_OIDC_AUTHORIZE_URL, PDM_OIDC_TOKEN_URL, PDM_OIDC_USERINFO_URL and PDM_OIDC_JWKS_URL are required when PDM_SSO_MODE=oidc")
		}
	}
	if !strings.HasPrefix(c.ImageDigest, "sha256:") || len(c.ImageDigest) != 71 {
		return nil, fmt.Errorf("PDM_IMAGE_DIGEST must match sha256:<64 hex>")
	}
	if c.ModelProbeInterval < 5*time.Second || c.ModelProbeInterval > 10*time.Minute {
		return nil, fmt.Errorf("PDM_MODEL_PROBE_INTERVAL must be between 5s and 10m")
	}
	if c.ModelCircuitCooldown < 5*time.Second || c.ModelCircuitCooldown > time.Hour {
		return nil, fmt.Errorf("PDM_MODEL_CIRCUIT_COOLDOWN must be between 5s and 1h")
	}
	if c.ModelFailureThreshold < 1 || c.ModelFailureThreshold > 10 {
		return nil, fmt.Errorf("PDM_MODEL_FAILURE_THRESHOLD must be between 1 and 10")
	}
	if c.Env == "prod" && c.MockAllow {
		// Explicit opt-in is allowed but must be a deliberate deployment
		// choice; the response/audit still labels every mock call.
		if !envBool("PDM_MOCK_ALLOW_ACK", false) {
			return nil, fmt.Errorf("PDM_MOCK_ALLOW=true in prod requires PDM_MOCK_ALLOW_ACK=true")
		}
	}
	// An AI base URL without a token simply leaves the client disabled; this
	// keeps a default compose value harmless when the P1 AI surface is off.
	return c, nil
}

// checkSecret rejects empty, short and well-known placeholder secrets. There
// is deliberately no generated fallback: a missing PDM_JWT_SECRET is a fatal
// configuration error in every environment.
func checkSecret(name, v string, minLen int) error {
	if strings.TrimSpace(v) == "" {
		return fmt.Errorf("%s is required and has no default", name)
	}
	if len(v) < minLen {
		return fmt.Errorf("%s must be at least %d characters", name, minLen)
	}
	if unsafeSecret(v) {
		return fmt.Errorf("%s must not use a change-me/demo/replace-me placeholder", name)
	}
	return nil
}

func unsafeSecret(v string) bool {
	l := strings.ToLower(strings.TrimSpace(v))
	for _, p := range []string{"change-me", "changeme", "replace-me", "replace_me", "placeholder", "demo"} {
		if strings.HasPrefix(l, p) {
			return true
		}
	}
	return false
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

func envInt(key string, fallback int) int {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func envDuration(key string, fallback time.Duration) time.Duration {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return d
}
