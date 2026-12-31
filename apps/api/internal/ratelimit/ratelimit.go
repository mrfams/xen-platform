// Package ratelimit provides a shared fixed-window rate limiter backed by
// Upstash Redis over its REST API. It keeps limits correct across many API
// replicas; a per-process map cannot do that.
package ratelimit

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

// Limiter talks to one Upstash Redis database.
type Limiter struct {
	URL    string
	Token  string
	Client *http.Client
}

// New returns a limiter. Both url and token must be non-empty.
func New(url, token string) *Limiter {
	return &Limiter{
		URL:    strings.TrimRight(url, "/"),
		Token:  token,
		Client: &http.Client{Timeout: 2 * time.Second},
	}
}

type pipelineResult struct {
	Result json.RawMessage `json:"result"`
	Error  string          `json:"error"`
}

// Allow counts one hit for key in a fixed window of windowSeconds. It returns
// true when the count is within limit. INCR and EXPIRE run in one pipeline so
// a key never exists without an expiry.
func (l *Limiter) Allow(ctx context.Context, key string, limit int, windowSeconds int) (bool, error) {
	if l == nil || l.URL == "" || l.Token == "" {
		return true, fmt.Errorf("ratelimit not configured")
	}
	cmds := [][]any{
		{"INCR", key},
		{"EXPIRE", key, windowSeconds, "NX"},
	}
	body, err := json.Marshal(cmds)
	if err != nil {
		return true, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, l.URL+"/pipeline", bytes.NewReader(body))
	if err != nil {
		return true, err
	}
	req.Header.Set("Authorization", "Bearer "+l.Token)
	req.Header.Set("Content-Type", "application/json")
	res, err := l.Client.Do(req)
	if err != nil {
		return true, err
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 1<<16))
	if res.StatusCode != http.StatusOK {
		return true, fmt.Errorf("upstash status %d: %s", res.StatusCode, strings.TrimSpace(string(raw)))
	}
	var out []pipelineResult
	if err := json.Unmarshal(raw, &out); err != nil || len(out) == 0 {
		return true, fmt.Errorf("upstash bad response")
	}
	if out[0].Error != "" {
		return true, fmt.Errorf("upstash error: %s", out[0].Error)
	}
	var n int
	if err := json.Unmarshal(out[0].Result, &n); err != nil {
		return true, fmt.Errorf("upstash bad count")
	}
	return n <= limit, nil
}
