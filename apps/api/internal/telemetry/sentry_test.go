package telemetry

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestSentryCapture proves the client posts a valid envelope with the auth
// header, release, environment, tags, and error message.
func TestSentryCapture(t *testing.T) {
	var gotHeader, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Get("X-Sentry-Auth")
		buf := new(strings.Builder)
		sc := bufio.NewScanner(r.Body)
		for sc.Scan() {
			buf.WriteString(sc.Text() + "\n")
		}
		gotBody = buf.String()
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	host := strings.TrimPrefix(srv.URL, "http://")
	s := NewSentry("https://pub@host/42", "staging", "xeem-api@1.2.3")
	s.Scheme = "http"
	s.Host = host
	s.Client = srv.Client()

	s.Capture(context.Background(), errors.New("boom"), map[string]string{"request_id": "req-1"})

	if !strings.Contains(gotHeader, "sentry_key=pub") {
		t.Fatalf("missing auth header: %q", gotHeader)
	}
	lines := strings.Split(strings.TrimSpace(gotBody), "\n")
	if len(lines) != 3 {
		t.Fatalf("envelope lines = %d: %q", len(lines), gotBody)
	}
	var ev map[string]any
	if err := json.Unmarshal([]byte(lines[2]), &ev); err != nil {
		t.Fatalf("event json: %v", err)
	}
	if ev["release"] != "xeem-api@1.2.3" || ev["environment"] != "staging" {
		t.Fatalf("event fields: %v", ev)
	}
	if !strings.Contains(lines[2], "boom") || !strings.Contains(lines[2], "req-1") {
		t.Fatalf("event missing error or tag: %s", lines[2])
	}
}

func TestNewSentryRejectsBadDSN(t *testing.T) {
	for _, dsn := range []string{"", "not-a-url", "https://host/1", "https://key@host/"} {
		if s := NewSentry(dsn, "env", "rel"); s != nil {
			t.Fatalf("dsn %q accepted", dsn)
		}
	}
}
