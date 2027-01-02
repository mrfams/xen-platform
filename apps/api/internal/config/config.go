package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds runtime settings. Values come from the environment only.
type Config struct {
	Env                      string
	Port                     string
	AppURL                   string
	AllowedOrigins           string
	DatabaseURL              string
	RunMigrations            bool
	JWTSecret                string
	ResendAPIKey             string
	EmailFrom                string
	TriggerSecretKey         string
	OIDCSecret               string
	OIDCIssuer               string
	OIDCClientID             string
	OIDCClientSecret         string
	OIDCRedirectURL          string
	InternalSecret           string
	UpstashURL               string
	UpstashToken             string
	SentryDSN                string
	SentryRelease            string
	FilingEnabled            bool
	MFARequiredForPrivileged bool
}

// Load reads the environment and returns a Config.
// It fails when a required value is missing.
func Load() (Config, error) {
	// Legacy compatibility: read old FLOW_* names when XEEM_* is not set yet.
	for _, kv := range os.Environ() {
		k, v, ok := strings.Cut(kv, "=")
		if !ok || !strings.HasPrefix(k, "FLOW_") {
			continue
		}
		legacy := "XEEM_" + strings.TrimPrefix(k, "FLOW_")
		if _, set := os.LookupEnv(legacy); !set {
			_ = os.Setenv(legacy, v)
		}
	}
	c := Config{
		Env:              getenv("ENV", "development"),
		Port:             getenv("PORT", "8080"),
		AppURL:           getenv("APP_URL", "http://localhost:3000"),
		AllowedOrigins:   getenv("CORS_ALLOWED_ORIGINS", ""),
		DatabaseURL:      os.Getenv("DATABASE_URL"),
		RunMigrations:    getbool("RUN_MIGRATIONS", false),
		JWTSecret:        os.Getenv("JWT_SECRET"),
		ResendAPIKey:     os.Getenv("RESEND_API_KEY"),
		EmailFrom:        getenv("EMAIL_FROM", "no-reply@example.com"),
		TriggerSecretKey: os.Getenv("TRIGGER_SECRET_KEY"),
		OIDCSecret:       os.Getenv("XEEM_OIDC_SECRET"),
		OIDCIssuer:       strings.TrimRight(strings.TrimSpace(os.Getenv("XEEM_OIDC_ISSUER")), "/"),
		OIDCClientID:     strings.TrimSpace(os.Getenv("XEEM_OIDC_CLIENT_ID")),
		OIDCClientSecret: strings.TrimSpace(os.Getenv("XEEM_OIDC_CLIENT_SECRET")),
		OIDCRedirectURL:  strings.TrimSpace(os.Getenv("XEEM_OIDC_REDIRECT_URL")),
		InternalSecret:   os.Getenv("XEEM_INTERNAL_SECRET"),
		UpstashURL:       os.Getenv("UPSTASH_REDIS_REST_URL"),
		UpstashToken:     os.Getenv("UPSTASH_REDIS_REST_TOKEN"),
		SentryDSN:        os.Getenv("SENTRY_DSN"),
		SentryRelease:    getenv("SENTRY_RELEASE", "xeem-api@dev"),
		FilingEnabled:    getbool("XEEM_FILING_ENABLED", false),
	}
	c.MFARequiredForPrivileged = getbool("XEEM_MFA_REQUIRED_FOR_PRIVILEGED", false)

	if c.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	if c.Env == "production" && len(c.JWTSecret) < 32 {
		return Config{}, fmt.Errorf("JWT_SECRET must be at least 32 characters in production")
	}
	if c.Env == "production" && len(c.InternalSecret) < 32 {
		return Config{}, fmt.Errorf("XEEM_INTERNAL_SECRET must be at least 32 characters in production")
	}
	if c.Env == "production" {
		// Distributed rate limits are preferred in production (an in-process
		// map breaks with more than one API replica and resets on deploy).
		// Allow running without Upstash for single-instance deploys; rate
		// limits then fail open.
		if c.UpstashURL == "" || c.UpstashToken == "" {
			fmt.Fprintln(os.Stderr, "warning: UPSTASH_REDIS_REST_URL/TOKEN not set; rate limits fail open")
		}
		// Private webhook targets are a local test option only.
		if os.Getenv("XEEM_WEBHOOK_ALLOW_PRIVATE") == "1" {
			return Config{}, fmt.Errorf("XEEM_WEBHOOK_ALLOW_PRIVATE must not be set in production")
		}
		// Strict CORS: no wildcard and no localhost origins in production.
		for _, o := range splitOrigins(c.AllowedOrigins) {
			lower := lowerTrim(o)
			if lower == "*" || containsLocalhost(lower) {
				return Config{}, fmt.Errorf("CORS_ALLOWED_ORIGINS cannot include %q in production", o)
			}
		}
		if a := lowerTrim(c.AppURL); a == "*" || containsLocalhost(a) {
			return Config{}, fmt.Errorf("APP_URL cannot be a wildcard or localhost in production")
		}
	}
	// Real OIDC sign-in: all three settings are needed together.
	if c.OIDCIssuer != "" || c.OIDCClientID != "" || c.OIDCRedirectURL != "" {
		if c.OIDCIssuer == "" || c.OIDCClientID == "" || c.OIDCClientSecret == "" || c.OIDCRedirectURL == "" {
			return Config{}, fmt.Errorf("XEEM_OIDC_ISSUER, XEEM_OIDC_CLIENT_ID, XEEM_OIDC_CLIENT_SECRET and XEEM_OIDC_REDIRECT_URL must be set together")
		}
	}

	return c, nil
}

func splitOrigins(v string) []string {
	out := []string{}
	for _, o := range strings.Split(v, ",") {
		if o = strings.TrimSpace(o); o != "" {
			out = append(out, o)
		}
	}
	return out
}

func lowerTrim(v string) string { return strings.ToLower(strings.TrimSpace(v)) }

func containsLocalhost(v string) bool {
	return strings.Contains(v, "localhost") || strings.Contains(v, "127.0.0.1") || strings.Contains(v, "0.0.0.0")
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getbool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

func getint(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}
