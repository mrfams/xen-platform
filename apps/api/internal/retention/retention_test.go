package retention_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"xeem/api/internal/db"
	"xeem/api/internal/migrations"
	"xeem/api/internal/retention"
)

// TestRetentionRun deletes only rows past their keep time and leaves fresh
// rows alone. It is skipped when XEEM_TEST_DATABASE_URL is unset.
func TestRetentionRun(t *testing.T) {
	dbURL := os.Getenv("XEEM_TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("set XEEM_TEST_DATABASE_URL to run retention DB test")
	}
	ctx := context.Background()
	store, err := db.New(ctx, dbURL)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer store.Close()
	if err := store.Migrate(ctx, migrations.FS, migrations.Dir); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	tag := fmt.Sprintf("%d", time.Now().UnixNano())

	var userID string
	if err := store.Pool.QueryRow(ctx, `
		insert into users (email, name) values ($1, 'Retention Test') returning id`,
		"ret-"+tag+"@example.test").Scan(&userID); err != nil {
		t.Fatalf("user: %v", err)
	}
	mkSession := func(hash string, expires time.Time) {
		t.Helper()
		if _, err := store.Pool.Exec(ctx, `
			insert into sessions (user_id, token_hash, expires_at, kind)
			values ($1,$2,$3,'session')`, userID, hash, expires); err != nil {
			t.Fatalf("session %s: %v", hash, err)
		}
	}
	oldSession := "ret-old-" + tag
	freshSession := "ret-fresh-" + tag
	mkSession(oldSession, time.Now().Add(-10*24*time.Hour))
	mkSession(freshSession, time.Now().Add(15*time.Minute))

	oldToken := "ret-token-old-" + tag
	freshToken := "ret-token-fresh-" + tag
	if _, err := store.Pool.Exec(ctx, `
		insert into auth_tokens (user_id, kind, token_hash, expires_at, used_at)
		values ($1,'verify_email',$2, now() - interval '40 days', now() - interval '31 days')`,
		userID, oldToken); err != nil {
		t.Fatalf("old token: %v", err)
	}
	if _, err := store.Pool.Exec(ctx, `
		insert into auth_tokens (user_id, kind, token_hash, expires_at)
		values ($1,'verify_email',$2, now() + interval '1 day')`,
		userID, freshToken); err != nil {
		t.Fatalf("fresh token: %v", err)
	}

	oldOutbox := "ret-outbox-old-" + tag
	freshOutbox := "ret-outbox-fresh-" + tag
	pendingOutbox := "ret-outbox-pending-" + tag
	if _, err := store.Pool.Exec(ctx, `
		insert into outbox (kind, payload, status, sent_at, created_at, idempotency_key)
		values ('email','{}'::jsonb,'sent', now() - interval '100 days', now() - interval '100 days', $1)`,
		oldOutbox); err != nil {
		t.Fatalf("old outbox: %v", err)
	}
	if _, err := store.Pool.Exec(ctx, `
		insert into outbox (kind, payload, status, sent_at, created_at, idempotency_key)
		values ('email','{}'::jsonb,'sent', now(), now(), $1)`, freshOutbox); err != nil {
		t.Fatalf("fresh outbox: %v", err)
	}
	if _, err := store.Pool.Exec(ctx, `
		insert into outbox (kind, payload, status, created_at, idempotency_key)
		values ('email','{}'::jsonb,'pending', now() - interval '100 days', $1)`,
		pendingOutbox); err != nil {
		t.Fatalf("pending outbox: %v", err)
	}

	res, err := retention.Run(ctx, store)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if res.Sessions < 1 || res.AuthToken < 1 || res.Outbox < 1 {
		t.Errorf("run counts = %+v, want at least 1 in each", res)
	}

	exists := func(sql string, arg string) bool {
		t.Helper()
		var n int
		if err := store.Pool.QueryRow(ctx, sql, arg).Scan(&n); err != nil {
			t.Fatalf("count: %v", err)
		}
		return n > 0
	}
	if exists(`select count(*)::int from sessions where token_hash=$1`, oldSession) {
		t.Error("old session was not removed")
	}
	if !exists(`select count(*)::int from sessions where token_hash=$1`, freshSession) {
		t.Error("fresh session was removed")
	}
	if exists(`select count(*)::int from auth_tokens where token_hash=$1`, oldToken) {
		t.Error("old token was not removed")
	}
	if !exists(`select count(*)::int from auth_tokens where token_hash=$1`, freshToken) {
		t.Error("fresh token was removed")
	}
	if exists(`select count(*)::int from outbox where idempotency_key=$1`, oldOutbox) {
		t.Error("old sent outbox row was not removed")
	}
	if !exists(`select count(*)::int from outbox where idempotency_key=$1`, freshOutbox) {
		t.Error("fresh sent outbox row was removed")
	}
	if !exists(`select count(*)::int from outbox where idempotency_key=$1`, pendingOutbox) {
		t.Error("pending outbox row was removed")
	}

	// A second run finds nothing new to delete for these rows.
	if _, err := retention.Run(ctx, store); err != nil {
		t.Fatalf("second run: %v", err)
	}
}
