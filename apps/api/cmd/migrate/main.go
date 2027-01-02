package main

import (
	"context"
	"log/slog"
	"os"

	"xeem/api/internal/config"
	"xeem/api/internal/db"
	"xeem/api/internal/migrations"
	"xeem/api/internal/pack"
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

	// Seed/refresh the platform pack catalog from the embedded pack files.
	tx, err := store.Pool.Begin(ctx)
	if err != nil {
		logger.Error("pack catalog begin", "error", err)
		os.Exit(1)
	}
	if _, err := pack.SyncCatalog(ctx, tx); err != nil {
		_ = tx.Rollback(ctx)
		logger.Error("pack catalog sync", "error", err)
		os.Exit(1)
	}
	if err := tx.Commit(ctx); err != nil {
		logger.Error("pack catalog commit", "error", err)
		os.Exit(1)
	}

	logger.Info("migrations up to date")
}
