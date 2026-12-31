package db

import (
	"context"
	"fmt"
	"os"
	"strconv"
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
	// OnTx, when set, is called after each tenant/user transaction with its
	// duration and result. Tracing uses it for DB spans.
	OnTx func(ctx context.Context, tenantID string, d time.Duration, err error)
}

// poolSettings holds the connection pool and safety limits, read from env.
type poolSettings struct {
	MaxConns         int32
	StatementTimeout time.Duration
	LockTimeout      time.Duration
	IdleInTxTimeout  time.Duration
}

// readPoolSettings reads DB_MAX_CONNS (default 10, cap 100),
// DB_STATEMENT_TIMEOUT_MS (default 15000), DB_LOCK_TIMEOUT_MS (default 5000),
// and DB_IDLE_IN_TX_TIMEOUT_MS (default 30000). Invalid or zero values fall
// back to the defaults so a bad env var cannot remove the safety caps.
func readPoolSettings() poolSettings {
	return poolSettings{
		MaxConns:         int32(clampInt(envInt("DB_MAX_CONNS", 10), 1, 100)),
		StatementTimeout: time.Duration(clampInt(envInt("DB_STATEMENT_TIMEOUT_MS", 15000), 100, 600000)) * time.Millisecond,
		LockTimeout:      time.Duration(clampInt(envInt("DB_LOCK_TIMEOUT_MS", 5000), 100, 60000)) * time.Millisecond,
		IdleInTxTimeout:  time.Duration(clampInt(envInt("DB_IDLE_IN_TX_TIMEOUT_MS", 30000), 1000, 600000)) * time.Millisecond,
	}
}

func envInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}

func clampInt(n, lo, hi int) int {
	if n < lo {
		return lo
	}
	if n > hi {
		return hi
	}
	return n
}

// New creates a pool and checks the connection.
func New(ctx context.Context, url string) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}
	ps := readPoolSettings()
	cfg.MaxConns = ps.MaxConns
	cfg.MaxConnLifetime = time.Hour
	cfg.MaxConnIdleTime = 15 * time.Minute
	cfg.HealthCheckPeriod = 30 * time.Second
	// Per-session safety caps: no request can hold a connection forever, and
	// a stuck lock wait or idle transaction is cancelled by the database.
	if cfg.ConnConfig.RuntimeParams == nil {
		cfg.ConnConfig.RuntimeParams = map[string]string{}
	}
	cfg.ConnConfig.RuntimeParams["statement_timeout"] = strconv.FormatInt(ps.StatementTimeout.Milliseconds(), 10)
	cfg.ConnConfig.RuntimeParams["lock_timeout"] = strconv.FormatInt(ps.LockTimeout.Milliseconds(), 10)
	cfg.ConnConfig.RuntimeParams["idle_in_transaction_session_timeout"] = strconv.FormatInt(ps.IdleInTxTimeout.Milliseconds(), 10)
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

func (s *Store) withContext(ctx context.Context, tenantID, userID string, fn func(pgx.Tx) error) (retErr error) {
	start := time.Now()
	defer func() {
		if s.OnTx != nil {
			s.OnTx(ctx, tenantID, time.Since(start), retErr)
		}
	}()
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
