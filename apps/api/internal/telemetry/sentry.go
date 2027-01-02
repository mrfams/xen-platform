// Package telemetry sends error events to Sentry without pulling in a large
// SDK. If SENTRY_DSN is empty, Capture is a no-op.
package telemetry

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Sentry holds the parsed DSN parts.
type Sentry struct {
	Scheme    string
	PublicKey string
	Host      string
	Project   string
	Env       string
	Release   string
	Client    *http.Client
}

// NewSentry parses a DSN of the form https://<public-key>@<host>/<project>.
// It returns nil when the DSN is empty or invalid so callers can skip setup.
func NewSentry(dsn, env, release string) *Sentry {
	dsn = strings.TrimSpace(dsn)
	if dsn == "" {
		return nil
	}
	u, err := url.Parse(dsn)
	if err != nil || u.Scheme == "" || u.Host == "" || u.User == nil || u.Path == "" {
		return nil
	}
	proj := strings.Trim(u.Path, "/")
	if proj == "" || u.User.Username() == "" {
		return nil
	}
	scheme := u.Scheme
	if scheme == "" {
		scheme = "https"
	}
	return &Sentry{
		Scheme: scheme, PublicKey: u.User.Username(), Host: u.Host, Project: proj,
		Env: env, Release: release, Client: &http.Client{Timeout: 3 * time.Second},
	}
}

// Capture sends one error event. Tags should be low-cardinality and contain
// no personal data (request ID, tenant ID hash, route).
func (s *Sentry) Capture(ctx context.Context, err error, tags map[string]string) {
	if s == nil || err == nil {
		return
	}
	eventID := make([]byte, 16)
	_, _ = rand.Read(eventID)
	id := hex.EncodeToString(eventID)

	msg := err.Error()
	if len(msg) > 500 {
		msg = msg[:500]
	}
	event := map[string]any{
		"event_id":    id,
		"timestamp":   time.Now().UTC().Format(time.RFC3339),
		"platform":    "go",
		"level":       "error",
		"environment": s.Env,
		"release":     s.Release,
		"tags":        tags,
		"exception": map[string]any{
			"values": []map[string]any{{"type": "error", "value": msg}},
		},
	}
	envHeader, _ := json.Marshal(map[string]any{"event_id": id, "dsn": s.dsn()})
	itemHeader, _ := json.Marshal(map[string]any{"type": "event"})
	body, _ := json.Marshal(event)
	var buf bytes.Buffer
	buf.Write(envHeader)
	buf.WriteByte('\n')
	buf.Write(itemHeader)
	buf.WriteByte('\n')
	buf.Write(body)
	buf.WriteByte('\n')

	scheme := s.Scheme
	if scheme == "" {
		scheme = "https"
	}
	endpoint := fmt.Sprintf("%s://%s/api/%s/envelope/", scheme, s.Host, s.Project)
	req, rerr := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &buf)
	if rerr != nil {
		return
	}
	req.Header.Set("Content-Type", "application/x-sentry-envelope")
	req.Header.Set("X-Sentry-Auth", fmt.Sprintf("Sentry sentry_version=7, sentry_client=xeem-api/1.0, sentry_key=%s", s.PublicKey))
	res, derr := s.Client.Do(req)
	if derr == nil && res != nil {
		_ = res.Body.Close()
	}
}

func (s *Sentry) dsn() string {
	scheme := s.Scheme
	if scheme == "" {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s@%s/%s", scheme, s.PublicKey, s.Host, s.Project)
}
