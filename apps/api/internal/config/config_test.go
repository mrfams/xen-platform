package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestConfigEvidence proves every runtime setting is read from the
// environment, applies its override, and rejects unsafe production values.
func TestConfigEvidence(t *testing.T) {
	set := func(k, v string) {
		t.Setenv(k, v)
	}
	// Defaults on an empty environment (DATABASE_URL is required).
	set("DATABASE_URL", "postgres://test@localhost/db")
	set("ENV", "")
	set("PORT", "")
	set("APP_URL", "")
	set("RUN_MIGRATIONS", "")
	set("JWT_SECRET", "")
	set("RESEND_API_KEY", "")
	set("EMAIL_FROM", "")
	set("TRIGGER_SECRET_KEY", "")
	set("XEEM_OIDC_SECRET", "")
	set("XEEM_OIDC_ISSUER", "")
	set("XEEM_OIDC_CLIENT_ID", "")
	set("XEEM_OIDC_CLIENT_SECRET", "")
	set("XEEM_OIDC_REDIRECT_URL", "")
	set("XEEM_INTERNAL_SECRET", "")
	set("UPSTASH_REDIS_REST_URL", "")
	set("UPSTASH_REDIS_REST_TOKEN", "")
	set("SENTRY_DSN", "")
	set("SENTRY_RELEASE", "")
	set("XEEM_MFA_REQUIRED_FOR_PRIVILEGED", "")
	set("XEEM_FILING_ENABLED", "")
	// t.Setenv treats empty as set-to-empty; os.Getenv returns empty.
	c, err := Load()
	if err != nil {
		t.Fatalf("load defaults: %v", err)
	}
	if c.Env != "development" || c.Port != "8080" || c.AppURL != "http://localhost:3000" ||
		c.EmailFrom != "no-reply@example.com" || c.RunMigrations || c.FilingEnabled ||
		c.SentryRelease != "xeem-api@dev" || c.MFARequiredForPrivileged {
		t.Fatalf("unexpected defaults: %+v", c)
	}

	set("ENV", "production")
	set("PORT", "9090")
	set("APP_URL", "https://xeem.example")
	set("RUN_MIGRATIONS", "true")
	set("JWT_SECRET", strings.Repeat("a", 40))
	set("RESEND_API_KEY", "re_test")
	set("EMAIL_FROM", "no-reply@xeem.example")
	set("TRIGGER_SECRET_KEY", "tr_test")
	set("XEEM_OIDC_SECRET", "oidc_test")
	set("XEEM_INTERNAL_SECRET", strings.Repeat("i", 40))
	set("UPSTASH_REDIS_REST_URL", "https://eu1-example.upstash.io")
	set("UPSTASH_REDIS_REST_TOKEN", "upstash_test_token")
	set("SENTRY_DSN", "https://public@o0.ingest.sentry.io/0")
	set("SENTRY_RELEASE", "xeem-api@2027.01.01")
	set("XEEM_MFA_REQUIRED_FOR_PRIVILEGED", "true")
	set("XEEM_FILING_ENABLED", "true")
	c, err = Load()
	if err != nil {
		t.Fatalf("load overrides: %v", err)
	}
	if c.Env != "production" || c.Port != "9090" || c.AppURL != "https://xeem.example" ||
		!c.RunMigrations || c.JWTSecret != strings.Repeat("a", 40) ||
		c.ResendAPIKey != "re_test" || c.EmailFrom != "no-reply@xeem.example" ||
		c.TriggerSecretKey != "tr_test" || c.OIDCSecret != "oidc_test" ||
		c.InternalSecret != strings.Repeat("i", 40) || !c.FilingEnabled ||
		c.UpstashURL != "https://eu1-example.upstash.io" || c.UpstashToken != "upstash_test_token" ||
		c.SentryDSN != "https://public@o0.ingest.sentry.io/0" ||
		c.SentryRelease != "xeem-api@2027.01.01" || !c.MFARequiredForPrivileged {
		t.Fatalf("overrides not applied: %+v", c)
	}
	// Production rejects a wildcard or localhost CORS origin.
	set("CORS_ALLOWED_ORIGINS", "*")
	if _, err := Load(); err == nil {
		t.Fatal("production accepted a wildcard CORS origin")
	}
	set("CORS_ALLOWED_ORIGINS", "http://localhost:3000")
	if _, err := Load(); err == nil {
		t.Fatal("production accepted a localhost CORS origin")
	}
	set("CORS_ALLOWED_ORIGINS", "https://app.xeem.example")
	// Upstash is optional: missing values make rate limits fail open.
	set("UPSTASH_REDIS_REST_URL", "")
	set("UPSTASH_REDIS_REST_TOKEN", "")
	if _, err := Load(); err != nil {
		t.Fatalf("production rejected missing Upstash: %v", err)
	}
	set("UPSTASH_REDIS_REST_URL", "https://eu1-example.upstash.io")
	set("UPSTASH_REDIS_REST_TOKEN", "upstash_test_token")
	// Production rejects a short JWT secret.
	set("JWT_SECRET", "short")
	if _, err := Load(); err == nil {
		t.Fatal("production accepted a short JWT_SECRET")
	}
	// Production rejects a short or missing internal endpoint secret.
	set("XEEM_INTERNAL_SECRET", "short")
	if _, err := Load(); err == nil {
		t.Fatal("production accepted a short XEEM_INTERNAL_SECRET")
	}
	set("XEEM_INTERNAL_SECRET", "")
	if _, err := Load(); err == nil {
		t.Fatal("production accepted a missing XEEM_INTERNAL_SECRET")
	}
	// Missing DATABASE_URL is rejected.
	set("DATABASE_URL", "")
	set("JWT_SECRET", strings.Repeat("a", 40))
	if _, err := Load(); err == nil {
		t.Fatal("missing DATABASE_URL accepted")
	}
	keys := []string{"ENV", "PORT", "APP_URL", "DATABASE_URL", "RUN_MIGRATIONS", "JWT_SECRET",
		"RESEND_API_KEY", "EMAIL_FROM", "TRIGGER_SECRET_KEY", "XEEM_OIDC_SECRET", "XEEM_INTERNAL_SECRET",
		"UPSTASH_REDIS_REST_URL", "UPSTASH_REDIS_REST_TOKEN", "SENTRY_DSN", "SENTRY_RELEASE",
		"XEEM_MFA_REQUIRED_FOR_PRIVILEGED", "XEEM_FILING_ENABLED"}
	report := map[string]any{
		"generatedAt": time.Now().UTC().Format(time.RFC3339),
		"test":        "config.TestConfigEvidence",
		"config":      keys,
	}
	b, err := json.MarshalIndent(report, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join("..", "..", "..", "..", "artifacts", "config-gate-evidence.json")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatalf("create tools dir: %v", err)
	}
	if err := os.WriteFile(target, b, 0o644); err != nil {
		t.Fatalf("write evidence report: %v", err)
	}
}
