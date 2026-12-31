package ratelimit

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// TestAllowFixedWindow proves the limiter sends INCR + EXPIRE with the right
// auth header and enforces the limit.
func TestAllowFixedWindow(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/pipeline" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer tok" {
			t.Errorf("auth header = %q", r.Header.Get("Authorization"))
		}
		var cmds [][]any
		if err := json.NewDecoder(r.Body).Decode(&cmds); err != nil {
			t.Errorf("decode: %v", err)
		}
		if len(cmds) != 2 || cmds[0][0] != "INCR" || cmds[1][0] != "EXPIRE" {
			t.Errorf("unexpected commands: %v", cmds)
		}
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{"result": calls.Add(1)},
			{"result": 1},
		})
	}))
	defer srv.Close()

	l := New(srv.URL, "tok")
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		ok, err := l.Allow(ctx, "rl:ip:1", 3, 60)
		if err != nil {
			t.Fatalf("call %d: %v", i, err)
		}
		if !ok {
			t.Fatalf("call %d blocked before limit", i)
		}
	}
	ok, err := l.Allow(ctx, "rl:ip:1", 3, 60)
	if err != nil {
		t.Fatalf("call 4: %v", err)
	}
	if ok {
		t.Fatal("call 4 allowed past limit")
	}
}

func TestAllowFailsOpenOnError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	l := New(srv.URL, "tok")
	ok, err := l.Allow(context.Background(), "k", 1, 60)
	if err == nil {
		t.Fatal("expected error")
	}
	if !ok {
		t.Fatal("limiter should fail open so Redis outage does not block all traffic")
	}
}
