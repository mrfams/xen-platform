// Package sessioncache keeps signed-in session identity in Upstash Redis.
// Several API replicas then agree on who a token belongs to, and most
// requests skip the three DB reads the auth check needs. The DB stays the
// source of truth: a cache miss falls back to it.
//
// Every cache error is reported to the caller and the caller must fall back
// to the DB. Redis being down never blocks sign-in.
package sessioncache

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Entry is the small part of a session the API needs on each request.
type Entry struct {
	UserID   string `json:"u"`
	TenantID string `json:"t"`
	Role     string `json:"r"`
}

// Cache talks to one Upstash Redis database over its REST API.
type Cache struct {
	URL    string
	Token  string
	Client *http.Client
	// TTL bounds how long a role or organization change can take to show.
	// Logout and revoke-all clear the key at once.
	TTL time.Duration
}

// New returns a cache. Both url and token must be non-empty; otherwise the
// cache stays off and every method fails, so callers use the DB.
func New(url, token string) *Cache {
	return &Cache{
		URL:    strings.TrimRight(url, "/"),
		Token:  token,
		Client: &http.Client{Timeout: 2 * time.Second},
		TTL:    10 * time.Second,
	}
}

func (c *Cache) enabled() bool {
	return c != nil && c.URL != "" && c.Token != ""
}

func (c *Cache) ttl() time.Duration {
	if c != nil && c.TTL > 0 {
		return c.TTL
	}
	return 10 * time.Second
}

func sessionKey(hash string) string { return "sess:v1:" + hash }
func revokeKey(hash string) string  { return "revoked:sess:" + hash }
func userKey(userID string) string  { return "sessuser:" + userID }
func permKey(tenantID, userID, role string) string {
	return "perm:v1:" + tenantID + ":" + userID + ":" + role
}
func permUserKey(userID string) string { return "permuser:" + userID }

// Perms is a cached permission set for one person in one company role.
type Perms struct {
	List []string `json:"p"`
	Rank int      `json:"r"`
}

// call sends one Redis command as a JSON array to the REST root.
func (c *Cache) call(ctx context.Context, args ...any) (json.RawMessage, error) {
	if !c.enabled() {
		return nil, fmt.Errorf("session cache not configured")
	}
	body, err := json.Marshal(args)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 1<<16))
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("upstash status %d: %s", res.StatusCode, strings.TrimSpace(string(raw)))
	}
	var out struct {
		Result json.RawMessage `json:"result"`
		Error  string          `json:"error"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("upstash bad response")
	}
	if out.Error != "" {
		return nil, fmt.Errorf("upstash error: %s", out.Error)
	}
	return out.Result, nil
}

// Get returns a cached session entry. ok is false on a miss or any error.
func (c *Cache) Get(ctx context.Context, hash string) (Entry, bool) {
	if hash == "" {
		return Entry{}, false
	}
	raw, err := c.call(ctx, "GET", sessionKey(hash))
	if err != nil || len(raw) == 0 || string(raw) == "null" {
		return Entry{}, false
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil || s == "" {
		return Entry{}, false
	}
	var e Entry
	if err := json.Unmarshal([]byte(s), &e); err != nil || e.UserID == "" {
		return Entry{}, false
	}
	return e, true
}

// Put stores a session entry for the cache TTL.
func (c *Cache) Put(ctx context.Context, hash string, e Entry) error {
	if hash == "" || e.UserID == "" {
		return nil
	}
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	seconds := int(c.ttl().Seconds())
	if seconds < 1 {
		seconds = 1
	}
	if _, err = c.call(ctx, "SET", sessionKey(hash), string(b), "EX", seconds); err != nil {
		return err
	}
	// Index the token under its user so a role change or removal can drop
	// every cached entry for that person at once.
	if _, err = c.call(ctx, "SADD", userKey(e.UserID), hash); err != nil {
		return err
	}
	_, err = c.call(ctx, "EXPIRE", userKey(e.UserID), 900)
	return err
}

// Forget drops the cached entry for the given token hashes. Use it when a
// session is still valid but its details changed (for example a switch of
// active organization).
func (c *Cache) Forget(ctx context.Context, hashes ...string) {
	if !c.enabled() {
		return
	}
	for _, h := range hashes {
		if h == "" {
			continue
		}
		_, _ = c.call(ctx, "DEL", sessionKey(h))
	}
}

// GetPerms returns a cached permission set. ok is false on a miss or error.
func (c *Cache) GetPerms(ctx context.Context, tenantID, userID, role string) (Perms, bool) {
	if tenantID == "" || userID == "" || role == "" {
		return Perms{}, false
	}
	raw, err := c.call(ctx, "GET", permKey(tenantID, userID, role))
	if err != nil || len(raw) == 0 || string(raw) == "null" {
		return Perms{}, false
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil || s == "" {
		return Perms{}, false
	}
	var p Perms
	if err := json.Unmarshal([]byte(s), &p); err != nil {
		return Perms{}, false
	}
	return p, true
}

// PutPerms stores a permission set for 15 seconds and lists it under the
// user, so a role or membership change can drop it at once.
func (c *Cache) PutPerms(ctx context.Context, tenantID, userID, role string, p Perms) error {
	if tenantID == "" || userID == "" || role == "" {
		return nil
	}
	b, err := json.Marshal(p)
	if err != nil {
		return err
	}
	key := permKey(tenantID, userID, role)
	if _, err = c.call(ctx, "SET", key, string(b), "EX", 15); err != nil {
		return err
	}
	if _, err = c.call(ctx, "SADD", permUserKey(userID), key); err != nil {
		return err
	}
	_, err = c.call(ctx, "EXPIRE", permUserKey(userID), 900)
	return err
}

// ForgetUser drops every cached entry for one person. Use it when a role or
// membership changes: the session stays valid, but the next request rebuilds
// its identity and permissions from the DB on every replica.
func (c *Cache) ForgetUser(ctx context.Context, userID string) {
	if !c.enabled() || userID == "" {
		return
	}
	// Session index holds token hashes.
	if raw, err := c.call(ctx, "SMEMBERS", userKey(userID)); err == nil {
		var hashes []string
		if json.Unmarshal(raw, &hashes) == nil {
			for _, h := range hashes {
				if h != "" {
					_, _ = c.call(ctx, "DEL", sessionKey(h))
				}
			}
		}
		_, _ = c.call(ctx, "DEL", userKey(userID))
	}
	// Permission index holds full permission keys.
	if raw, err := c.call(ctx, "SMEMBERS", permUserKey(userID)); err == nil {
		var keys []string
		if json.Unmarshal(raw, &keys) == nil {
			for _, k := range keys {
				if k != "" {
					_, _ = c.call(ctx, "DEL", k)
				}
			}
		}
		_, _ = c.call(ctx, "DEL", permUserKey(userID))
	}
}

// Revoke drops the cached entry and marks the token revoked for 15 minutes,
// which covers the longest access token life. Every replica then refuses it
// at once, even before the DB update shows up.
func (c *Cache) Revoke(ctx context.Context, hashes ...string) {
	if !c.enabled() {
		return
	}
	for _, h := range hashes {
		if h == "" {
			continue
		}
		_, _ = c.call(ctx, "SET", revokeKey(h), "1", "EX", 900)
		_, _ = c.call(ctx, "DEL", sessionKey(h))
	}
}

// IsRevoked reports the revocation marker. A Redis error means "unknown" and
// the caller must check the DB.
func (c *Cache) IsRevoked(ctx context.Context, hash string) (bool, error) {
	if hash == "" {
		return false, nil
	}
	raw, err := c.call(ctx, "EXISTS", revokeKey(hash))
	if err != nil {
		return false, err
	}
	var n int
	if err := json.Unmarshal(raw, &n); err != nil {
		return false, err
	}
	return n > 0, nil
}
