package main

import (
	"context"
	"log/slog"
	"os"

	"flow/api/internal/config"
	"flow/api/internal/db"
	"flow/api/internal/migrations"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config", "error", err)
		os.Exit(1)
	}

	url := os.Getenv("DATABASE_URL_UNPOOLED")
	if url == "" {
		url = cfg.DatabaseURL
	}

	ctx := context.Background()
	store, err := db.New(ctx, url)
	if err != nil {
		logger.Error("connect", "error", err)
		os.Exit(1)
	}
	defer store.Close()

	if err := store.Migrate(ctx, migrations.FS, migrations.Dir); err != nil {
		logger.Error("migrate", "error", err)
		os.Exit(1)
	}

	logger.Info("migrations up to date")
}
