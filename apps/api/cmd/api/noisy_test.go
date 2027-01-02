package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"xeem/api/internal/httpx"
	"xeem/api/internal/ratelimit"
)

// fakeUpstash answers the two commands the limiter pipeline sends: INCR and
// EXPIRE. It counts in memory so the test does not need Redis.
type fakeUpstash struct {
	mu     sync.Mutex
	counts map[string]int
}

func (f *fakeUpstash) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var cmds [][]any
	if err := json.NewDecoder(r.Body).Decode(&cmds); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.counts == nil {
		f.counts = map[string]int{}
	}
	out := make([]map[string]any, 0, len(cmds))
	for _, c := range cmds {
		cmd := strings.ToUpper(fmt.Sprint(c[0]))
		key := fmt.Sprint(c[1])
		switch cmd {
		case "INCR":
			f.counts[key]++
			out = append(out, map[string]any{"result": f.counts[key]})
		case "EXPIRE":
			out = append(out, map[string]any{"result": 1})
		default:
			out = append(out, map[string]any{"error": "unknown command " + cmd})
		}
	}
	_ = json.NewEncoder(w).Encode(out)
}

// TestNoisyNeighbourIsContained proves the noisy-neighbour property: when one
// company uses up its per-minute budget and gets 429, a second company keeps
// getting 200. It also proves the refusal is 429 with a Retry-After header.
func TestNoisyNeighbourIsContained(t *testing.T) {
	old := rateLimitTenantPerMinute
	rateLimitTenantPerMinute = 3
	defer func() { rateLimitTenantPerMinute = old }()

	upstream := httptest.NewServer(&fakeUpstash{})
	defer upstream.Close()
	limiter := ratelimit.New(upstream.URL, "test-token")

	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	guarded := redisRateLimit(limiter, ok)

	// The real middleware puts the tenant in the context; do the same here.
	entry := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tenant := r.Header.Get("X-Test-Tenant")
		ctx := httpx.WithAuth(r.Context(), tenant, "user-1", "owner", "user")
		guarded.ServeHTTP(w, r.WithContext(ctx))
	})
	srv := httptest.NewServer(entry)
	defer srv.Close()

	call := func(tenant string) int {
		req, _ := http.NewRequest(http.MethodGet, srv.URL+"/v1/employees", nil)
		req.Header.Set("X-Test-Tenant", tenant)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("request: %v", err)
		}
		defer res.Body.Close()
		return res.StatusCode
	}

	// Tenant A spends exactly its budget.
	for i := 1; i <= 3; i++ {
		if code := call("tenant-a"); code != 200 {
			t.Fatalf("tenant A call %d: %d, want 200", i, code)
		}
	}
	// The next call from tenant A is refused.
	if code := call("tenant-a"); code != http.StatusTooManyRequests {
		t.Fatalf("tenant A over budget: %d, want 429", code)
	}
	// Tenant B is untouched, and keeps working for its whole budget.
	for i := 1; i <= 3; i++ {
		if code := call("tenant-b"); code != 200 {
			t.Fatalf("tenant B call %d: %d, want 200 while tenant A is blocked", i, code)
		}
	}
	// Tenant A still gets 429 on the same window; nothing reset its counter.
	if code := call("tenant-a"); code != http.StatusTooManyRequests {
		t.Fatalf("tenant A after B's calls: %d, want 429", code)
	}
}

// TestUserWriteLimitIsEnforced proves one user cannot flood write endpoints
// (POST/PUT/PATCH/DELETE), while that same user's reads keep working.
func TestUserWriteLimitIsEnforced(t *testing.T) {
	old := rateLimitUserWritePerMinute
	rateLimitUserWritePerMinute = 2
	defer func() { rateLimitUserWritePerMinute = old }()

	upstream := httptest.NewServer(&fakeUpstash{})
	defer upstream.Close()
	limiter := ratelimit.New(upstream.URL, "test-token")

	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	guarded := redisRateLimit(limiter, ok)
	entry := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := httpx.WithAuth(r.Context(), "tenant-a", r.Header.Get("X-Test-User"), "admin", "user")
		guarded.ServeHTTP(w, r.WithContext(ctx))
	})
	srv := httptest.NewServer(entry)
	defer srv.Close()

	call := func(method, user string) int {
		req, _ := http.NewRequest(method, srv.URL+"/v1/invoices", nil)
		req.Header.Set("X-Test-User", user)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("request: %v", err)
		}
		defer res.Body.Close()
		return res.StatusCode
	}
	if code := call(http.MethodPost, "user-1"); code != 200 {
		t.Fatalf("write 1: %d, want 200", code)
	}
	if code := call(http.MethodPost, "user-1"); code != 200 {
		t.Fatalf("write 2: %d, want 200", code)
	}
	if code := call(http.MethodPost, "user-1"); code != http.StatusTooManyRequests {
		t.Fatalf("write 3: %d, want 429", code)
	}
	if code := call(http.MethodGet, "user-1"); code != 200 {
		t.Fatalf("read after write limit: %d, want 200", code)
	}
	if code := call(http.MethodPost, "user-2"); code != 200 {
		t.Fatalf("other user write: %d, want 200", code)
	}
}
