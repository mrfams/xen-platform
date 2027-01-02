package telemetry

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"xeem/api/internal/httpx"
)

func TestParseTraceparent(t *testing.T) {
	tid, pid, ok := ParseTraceparent("00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01")
	if !ok || tid != "4bf92f3577b34da6a3ce929d0e0e4736" || pid != "00f067aa0ba902b7" {
		t.Fatalf("parse = %q %q %v", tid, pid, ok)
	}
	for _, bad := range []string{
		"", "00-abc-def-01",
		"ff-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01",
		"00-00000000000000000000000000000000-00f067aa0ba902b7-01",
		"00-4bf92f3577b34da6a3ce929d0e0e4736-0000000000000000-01",
		"00-zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz-00f067aa0ba902b7-01",
	} {
		if _, _, ok := ParseTraceparent(bad); ok {
			t.Fatalf("bad traceparent accepted: %q", bad)
		}
	}
}

// TestTracerMiddleware proves: incoming traceparent is continued, response
// gets traceparent, context carries the trace, and span posts to OTLP.
func TestTracerMiddleware(t *testing.T) {
	var mu sync.Mutex
	var got map[string]any
	done := make(chan struct{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/traces" {
			t.Errorf("path = %s", r.URL.Path)
		}
		b, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(b, &body)
		mu.Lock()
		got = body
		mu.Unlock()
		done <- struct{}{}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	tr := NewTracer(srv.URL, "xeem-api", "xeem-api@test", "test")
	var seen Trace
	h := tr.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = TraceFrom(r.Context())
		if httpx.RequestID(r.Context()) == "" {
			t.Error("missing request id")
		}
		w.WriteHeader(200)
	}))
	req := httptest.NewRequest(http.MethodGet, "http://x/v1/employees?secret=1", nil)
	req.Header.Set("Traceparent", "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01")
	req = req.WithContext(httpx.WithRequestID(req.Context(), "req-1"))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if seen.TraceID != "4bf92f3577b34da6a3ce929d0e0e4736" || seen.SpanID == "" {
		t.Fatalf("trace in ctx = %+v", seen)
	}
	if tp := rec.Header().Get("Traceparent"); !strings.HasPrefix(tp, "00-4bf92f3577b34da6a3ce929d0e0e4736-") {
		t.Fatalf("response traceparent = %q", tp)
	}
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("no span exported")
	}
	mu.Lock()
	raw, _ := json.Marshal(got)
	mu.Unlock()
	s := string(raw)
	for _, want := range []string{"resourceSpans", "xeem-api@test", "xeem-api", "GET /v1/employees", "upstream", "req-1"} {
		if !strings.Contains(s, want) {
			t.Errorf("span missing %q: %s", want, s)
		}
	}
	if strings.Contains(s, "secret=1") {
		t.Errorf("query string leaked into span: %s", s)
	}
}

func TestTracerRootSpan(t *testing.T) {
	tr := NewTracer("", "xeem-api", "rel", "env")
	rec := &statusRecorder{ResponseWriter: httptest.NewRecorder(), status: 503}
	_ = rec
	body := tr.BuildOTLPSpan(spanInfo{TraceID: "t", SpanID: "s", Name: "GET /x", Method: "GET", Path: "/x", Status: 503, Start: time.Now(), End: time.Now()})
	b, _ := json.Marshal(body)
	s := string(b)
	if !strings.Contains(s, `"code":2`) {
		t.Errorf("5xx should be error status: %s", s)
	}
	if !strings.Contains(s, `"xeem.trace.origin"`) || !strings.Contains(s, `"root"`) {
		t.Errorf("root span should mark origin=root: %s", s)
	}
}

func TestRouteOf(t *testing.T) {
	cases := map[string]string{
		"/v1/employees": "/v1/employees",
		"/v1/employees/3f2a8c1e-9b4d-4c7e-8f1a-2b3c4d5e6f70": "/v1/employees/{id}",
		"/v1/invoices/12345/void":                            "/v1/invoices/{id}/void",
		"/v1/pay-runs":                                       "/v1/pay-runs",
	}
	for in, want := range cases {
		if got := RouteOf(in); got != want {
			t.Errorf("RouteOf(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMetricsMiddlewareAndPrometheus(t *testing.T) {
	m := NewMetrics()
	h := m.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "fail") {
			w.WriteHeader(500)
			return
		}
		w.WriteHeader(200)
	}))
	for _, p := range []string{"/v1/employees", "/v1/employees/3f2a8c1e-9b4d-4c7e-8f1a-2b3c4d5e6f70", "/v1/fail"} {
		req := httptest.NewRequest(http.MethodGet, p, nil)
		h.ServeHTTP(httptest.NewRecorder(), req)
	}
	m.Inc("pay_run.posted")
	var buf bytes.Buffer
	m.WritePrometheus(&buf)
	out := buf.String()
	for _, want := range []string{
		`xeem_http_requests_total{method="GET",route="/v1/employees",status="200"} 1`,
		`xeem_http_requests_total{method="GET",route="/v1/employees/{id}",status="200"} 1`,
		`xeem_http_requests_total{method="GET",route="/v1/fail",status="500"} 1`,
		`xeem_http_request_duration_seconds_bucket{method="GET",route="/v1/fail",le="+Inf"} 1`,
		`xeem_business_events_total{event="pay_run.posted"} 1`,
		`xeem_metrics_uptime_seconds`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("metrics missing %q\n%s", want, out)
		}
	}
}

func TestRedact(t *testing.T) {
	in := "user jane.doe@example.com sent Bearer abc.def-123 and key xeem_sk_abc123 to /path"
	out := Redact(in)
	for _, leak := range []string{"jane.doe@example.com", "abc.def-123", "xeem_sk_abc123"} {
		if strings.Contains(out, leak) {
			t.Errorf("redaction leaked %q: %s", leak, out)
		}
	}
	for _, keep := range []string{"[email]", "/path"} {
		if !strings.Contains(out, keep) {
			t.Errorf("redaction lost %q: %s", keep, out)
		}
	}
	_ = context.Background()
}

func TestBusinessEvent(t *testing.T) {
	cases := []struct {
		method, route, want string
	}{
		{"POST", "/v1/invoices", "business.invoice_created"},
		{"POST", "/v1/invoices/{id}/post", "business.invoice_posted"},
		{"POST", "/v1/payments", "business.payment_recorded"},
		{"POST", "/v1/pay-runs/{id}/approve", "business.pay_run_approved"},
		{"POST", "/v1/pay-runs/{id}/complete", "business.pay_run_completed"},
		{"POST", "/v1/employees", "business.employee_created"},
		{"POST", "/v1/journal-entries", "business.journal_posted"},
		{"GET", "/v1/invoices", ""},
		{"POST", "/v1/invoices/{id}/send", ""},
		{"DELETE", "/v1/employees/{id}", ""},
	}
	for _, c := range cases {
		if got := BusinessEvent(c.method, c.route); got != c.want {
			t.Errorf("%s %s: got %q, want %q", c.method, c.route, got, c.want)
		}
	}
}

func TestRecordDBSpanHasTenantAndActor(t *testing.T) {
	tr := NewTracer("http://collector.invalid", "xeem-api", "rel@1", "test")
	var body []byte
	tr.Client = &http.Client{Transport: rtFunc(func(r *http.Request) (*http.Response, error) {
		body, _ = io.ReadAll(r.Body)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("{}")), Header: http.Header{}}, nil
	})}
	tr.OnExport = func(int, []byte) {}
	ctx := WithTrace(context.Background(), Trace{TraceID: "0123456789abcdef0123456789abcdef", SpanID: "0123456789abcdef"})
	ctx = httpx.WithAuth(ctx, "tenant-1", "user-1", "manager", "user")
	tr.RecordDB(ctx, "tenant-1", "tx", 15*time.Millisecond, nil)
	// Export is async; wait for the callback.
	deadline := time.Now().Add(2 * time.Second)
	for len(body) == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	s := string(body)
	if !strings.Contains(s, "db.tx") || !strings.Contains(s, "db.tenant_id") || !strings.Contains(s, "manager") {
		t.Fatalf("db span missing fields: %s", s)
	}
}

type rtFunc func(*http.Request) (*http.Response, error)

func (f rtFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
