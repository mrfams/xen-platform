package db

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// queryObserver receives every SQL statement sent through a Store pool.
// Tests and the launch audit set it to record which tables they touch.
var queryObserver atomic.Value // func(string)

// SetQueryObserver registers a callback for every SQL statement. Pass nil to
// stop observing.
func SetQueryObserver(fn func(string)) {
	if fn == nil {
		queryObserver.Store(func(string) {})
		return
	}
	queryObserver.Store(fn)
}

type queryTracer struct{}

func (queryTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	if fn, ok := queryObserver.Load().(func(string)); ok && fn != nil {
		fn(data.SQL)
	}
	return ctx
}

func (queryTracer) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

// Store wraps the Postgres pool. It is the only writer of business data.
type Store struct {
	Pool *pgxpool.Pool
}

// New creates a pool and checks the connection.
func New(ctx context.Context, url string) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}
	cfg.MaxConns = 10
	cfg.MaxConnLifetime = time.Hour
	cfg.MaxConnIdleTime = 15 * time.Minute
	cfg.ConnConfig.Tracer = queryTracer{}

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return &Store{Pool: pool}, nil
}

// Close releases all connections.
func (s *Store) Close() {
	s.Pool.Close()
}

// Ping checks the database is reachable.
func (s *Store) Ping(ctx context.Context) error {
	return s.Pool.Ping(ctx)
}

// WithTenant runs fn inside a transaction with the tenant context set.
// Row-level security uses app.tenant_id and app.user_id.
func (s *Store) WithTenant(ctx context.Context, tenantID, userID string, fn func(pgx.Tx) error) error {
	return s.withContext(ctx, tenantID, userID, fn)
}

// WithUser runs fn with only the user context set. Used by login, before a
// tenant is chosen.
func (s *Store) WithUser(ctx context.Context, userID string, fn func(pgx.Tx) error) error {
	return s.withContext(ctx, "", userID, fn)
}

func (s *Store) withContext(ctx context.Context, tenantID, userID string, fn func(pgx.Tx) error) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // rollback after commit is a no-op

	if _, err := tx.Exec(ctx, "select set_config('app.tenant_id', $1, true), set_config('app.user_id', $2, true)", tenantID, userID); err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
