package sessioncache

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// fakeRedis answers the few commands the cache sends as a JSON command array,
// the same shape Upstash REST accepts.
type fakeRedis struct {
	mu   sync.Mutex
	data map[string]string
	sets map[string]map[string]bool
}

func (f *fakeRedis) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var args []any
	if err := json.NewDecoder(r.Body).Decode(&args); err != nil || len(args) < 2 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	cmd := strings.ToUpper(args[0].(string))
	key := args[1].(string)
	f.mu.Lock()
	defer f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	switch cmd {
	case "SET":
		val, _ := args[2].(string)
		f.data[key] = val
		_, _ = w.Write([]byte(`{"result":"OK"}`))
	case "GET":
		v, ok := f.data[key]
		if !ok {
			_, _ = w.Write([]byte(`{"result":null}`))
			return
		}
		b, _ := json.Marshal(v)
		_, _ = w.Write([]byte(`{"result":` + string(b) + `}`))
	case "DEL":
		_, ok := f.data[key]
		delete(f.data, key)
		if ok {
			_, _ = w.Write([]byte(`{"result":1}`))
			return
		}
		_, _ = w.Write([]byte(`{"result":0}`))
	case "EXISTS":
		if _, ok := f.data[key]; ok {
			_, _ = w.Write([]byte(`{"result":1}`))
			return
		}
		_, _ = w.Write([]byte(`{"result":0}`))
	case "SADD":
		if f.sets == nil {
			f.sets = map[string]map[string]bool{}
		}
		if f.sets[key] == nil {
			f.sets[key] = map[string]bool{}
		}
		added := 0
		for _, a := range args[2:] {
			if s, ok := a.(string); ok && !f.sets[key][s] {
				f.sets[key][s] = true
				added++
			}
		}
		_, _ = w.Write([]byte(`{"result":` + strconv.Itoa(added) + `}`))
	case "SMEMBERS":
		members := []string{}
		for m := range f.sets[key] {
			members = append(members, m)
		}
		b, _ := json.Marshal(members)
		_, _ = w.Write([]byte(`{"result":` + string(b) + `}`))
	case "EXPIRE":
		_, _ = w.Write([]byte(`{"result":1}`))
	default:
		w.WriteHeader(http.StatusBadRequest)
	}
}

func newTestCache(t *testing.T) *Cache {
	t.Helper()
	fake := &fakeRedis{data: map[string]string{}}
	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)
	return New(srv.URL, "test-token")
}

func TestPutGetRoundTrip(t *testing.T) {
	c := newTestCache(t)
	ctx := context.Background()
	in := Entry{UserID: "user-1", TenantID: "tenant-1", Role: "owner"}
	if err := c.Put(ctx, "hash-1", in); err != nil {
		t.Fatalf("put: %v", err)
	}
	got, ok := c.Get(ctx, "hash-1")
	if !ok || got != in {
		t.Fatalf("get = %+v, %v; want %+v", got, ok, in)
	}
	if _, ok := c.Get(ctx, "missing"); ok {
		t.Fatal("missing key must be a miss")
	}
}

func TestRevokeHidesEntryAndBlocksToken(t *testing.T) {
	c := newTestCache(t)
	ctx := context.Background()
	if err := c.Put(ctx, "hash-2", Entry{UserID: "user-2", TenantID: "tenant-2", Role: "admin"}); err != nil {
		t.Fatalf("put: %v", err)
	}
	c.Revoke(ctx, "hash-2")
	if _, ok := c.Get(ctx, "hash-2"); ok {
		t.Fatal("revoked token must not come from the cache")
	}
	revoked, err := c.IsRevoked(ctx, "hash-2")
	if err != nil || !revoked {
		t.Fatalf("IsRevoked = %v, %v; want true, nil", revoked, err)
	}
}

func TestForgetDropsEntryWithoutRevoking(t *testing.T) {
	c := newTestCache(t)
	ctx := context.Background()
	if err := c.Put(ctx, "hash-3", Entry{UserID: "user-3", Role: "member"}); err != nil {
		t.Fatalf("put: %v", err)
	}
	c.Forget(ctx, "hash-3")
	if _, ok := c.Get(ctx, "hash-3"); ok {
		t.Fatal("forgotten key must be a miss")
	}
	revoked, err := c.IsRevoked(ctx, "hash-3")
	if err != nil || revoked {
		t.Fatalf("IsRevoked = %v, %v; want false, nil", revoked, err)
	}
}

func TestUnconfiguredCacheFallsBack(t *testing.T) {
	c := New("", "")
	ctx := context.Background()
	if _, ok := c.Get(ctx, "hash-4"); ok {
		t.Fatal("empty cache must not return an entry")
	}
	if err := c.Put(ctx, "hash-4", Entry{UserID: "u"}); err == nil {
		t.Fatal("empty cache must report an error so the caller uses the DB")
	}
	if revoked, err := c.IsRevoked(ctx, "hash-4"); revoked || err == nil {
		t.Fatal("empty cache must report an error so the caller uses the DB")
	}
}
