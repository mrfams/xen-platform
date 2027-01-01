package db

import (
	"context"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"time"
)

// Migrate applies every .sql file in dir that has not run yet.
// Files run in name order. Each file runs in its own transaction.
// A Postgres advisory lock stops two instances from running at the same time.
func (s *Store) Migrate(ctx context.Context, fsys fs.FS, dir string) error {
	conn, err := s.Pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()

	// Use try-lock polling instead of a blocking lock. This waits for another
	// migration runner without hitting the short DB lock timeout set on the pool.
	for {
		var got bool
		if err := conn.QueryRow(ctx, "select pg_try_advisory_lock(hashtext('flow:migrations'))").Scan(&got); err != nil {
			return fmt.Errorf("acquire migration lock: %w", err)
		}
		if got {
			break
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("acquire migration lock: %w", ctx.Err())
		case <-time.After(100 * time.Millisecond):
		}
	}
	defer func() {
		_, _ = conn.Exec(context.Background(), "select pg_advisory_unlock(hashtext('flow:migrations'))")
	}()

	if _, err := conn.Exec(ctx, `
		create table if not exists schema_migrations (
			version text primary key,
			applied_at timestamptz not null default now()
		)`); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}
	// Older databases may hold an older shape of this table.
	if _, err := conn.Exec(ctx, `
		alter table schema_migrations add column if not exists version text;
		alter table schema_migrations add column if not exists applied_at timestamptz not null default now()`); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}

	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)

	prefix := dir
	if prefix != "." {
		prefix = strings.TrimSuffix(dir, "/") + "/"
	} else {
		prefix = ""
	}
	for _, name := range names {
		var exists bool
		if err := conn.QueryRow(ctx, "select exists(select 1 from schema_migrations where version = $1)", name).Scan(&exists); err != nil {
			return fmt.Errorf("check migration %s: %w", name, err)
		}
		if exists {
			continue
		}

		body, err := fs.ReadFile(fsys, prefix+name)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", name, err)
		}

		tx, err := conn.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, string(body)); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("apply migration %s: %w", name, err)
		}
		if _, err := tx.Exec(ctx, "insert into schema_migrations (version) values ($1)", name); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("record migration %s: %w", name, err)
		}
		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("commit migration %s: %w", name, err)
		}
	}

	return nil
}
