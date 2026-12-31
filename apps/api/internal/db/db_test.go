package db

import (
	"testing"
	"time"
)

// TestReadPoolSettings proves defaults, overrides, and safety caps.
func TestReadPoolSettings(t *testing.T) {
	t.Setenv("DB_MAX_CONNS", "")
	t.Setenv("DB_STATEMENT_TIMEOUT_MS", "")
	t.Setenv("DB_LOCK_TIMEOUT_MS", "")
	t.Setenv("DB_IDLE_IN_TX_TIMEOUT_MS", "")
	ps := readPoolSettings()
	if ps.MaxConns != 10 || ps.StatementTimeout != 15*time.Second ||
		ps.LockTimeout != 5*time.Second || ps.IdleInTxTimeout != 30*time.Second {
		t.Fatalf("defaults = %+v", ps)
	}
	t.Setenv("DB_MAX_CONNS", "40")
	t.Setenv("DB_STATEMENT_TIMEOUT_MS", "2000")
	t.Setenv("DB_LOCK_TIMEOUT_MS", "1000")
	t.Setenv("DB_IDLE_IN_TX_TIMEOUT_MS", "5000")
	ps = readPoolSettings()
	if ps.MaxConns != 40 || ps.StatementTimeout != 2*time.Second ||
		ps.LockTimeout != time.Second || ps.IdleInTxTimeout != 5*time.Second {
		t.Fatalf("overrides = %+v", ps)
	}
	// Bad or extreme values fall back or clamp; the caps never disappear.
	t.Setenv("DB_MAX_CONNS", "9999")
	t.Setenv("DB_STATEMENT_TIMEOUT_MS", "nope")
	t.Setenv("DB_LOCK_TIMEOUT_MS", "-5")
	t.Setenv("DB_IDLE_IN_TX_TIMEOUT_MS", "999999999")
	ps = readPoolSettings()
	if ps.MaxConns != 100 {
		t.Fatalf("MaxConns cap = %d", ps.MaxConns)
	}
	if ps.StatementTimeout != 15*time.Second || ps.LockTimeout != 5*time.Second {
		t.Fatalf("fallbacks = %+v", ps)
	}
	if ps.IdleInTxTimeout != 10*time.Minute {
		t.Fatalf("idle timeout clamp = %v", ps.IdleInTxTimeout)
	}
}
