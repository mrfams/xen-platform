package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds runtime settings. Values come from the environment only.
type Config struct {
	Env               string
	Port              string
	AppURL            string
	DatabaseURL       string
	RunMigrations     bool
	JWTSecret         string
	ResendAPIKey      string
	EmailFrom         string
	TriggerSecretKey  string
	OIDCSecret        string
	FilingEnabled     bool
}

// Load reads the environment and returns a Config.
// It fails when a required value is missing.
func Load() (Config, error) {
	c := Config{
		Env:               getenv("ENV", "development"),
		Port:              getenv("PORT", "8080"),
		AppURL:            getenv("APP_URL", "http://localhost:3000"),
		DatabaseURL:       os.Getenv("DATABASE_URL"),
		RunMigrations:     getbool("RUN_MIGRATIONS", false),
		JWTSecret:         os.Getenv("JWT_SECRET"),
		ResendAPIKey:      os.Getenv("RESEND_API_KEY"),
		EmailFrom:         getenv("EMAIL_FROM", "no-reply@example.com"),
		TriggerSecretKey:  os.Getenv("TRIGGER_SECRET_KEY"),
		OIDCSecret:        os.Getenv("FLOW_OIDC_SECRET"),
		FilingEnabled:     getbool("FLOW_FILING_ENABLED", false),
	}

	if c.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	if c.Env == "production" && len(c.JWTSecret) < 32 {
		return Config{}, fmt.Errorf("JWT_SECRET must be at least 32 characters in production")
	}

	return c, nil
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
