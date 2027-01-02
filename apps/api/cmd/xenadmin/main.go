package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"xeem/api/internal/xenadmin"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	dbURL := os.Getenv("ADMIN_DATABASE_URL")
	if dbURL == "" {
		dbURL = os.Getenv("DATABASE_URL")
	}
	if dbURL == "" {
		log.Fatal("ADMIN_DATABASE_URL or DATABASE_URL is required")
	}
	port := os.Getenv("ADMIN_PORT")
	if port == "" {
		port = "8090"
	}
	origin := os.Getenv("ADMIN_WEB_ORIGIN")
	if origin == "" {
		origin = "http://localhost:3100"
	}
	env := os.Getenv("ENV")
	if env == "" {
		env = "development"
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		log.Fatalf("admin db config: %v", err)
	}
	cfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		_, err := conn.Exec(ctx, "set search_path to xen_admin, public")
		return err
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		log.Fatalf("admin db connect: %v", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("admin db ping: %v", err)
	}
	srv, err := xenadmin.New(ctx, pool, origin, env != "production", os.Getenv("ADMIN_SECRET_KEY"))
	if err != nil {
		log.Fatalf("admin init: %v", err)
	}
	httpSrv := &http.Server{Addr: ":" + port, Handler: srv, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 60 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 120 * time.Second}
	go func() {
		log.Printf("Xen Admin API listening on :%s (origin %s)", port, origin)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("admin http: %v", err)
		}
	}()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutdown)
}
