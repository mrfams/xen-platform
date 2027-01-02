package telemetry

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"xeem/api/internal/httpx"
)

// ---------- Trace context (W3C traceparent) ----------

type traceKey struct{}

// Trace is the active trace and span for one request.
type Trace struct {
	TraceID string
	SpanID  string
}

// WithTrace stores the trace in the context.
func WithTrace(ctx context.Context, t Trace) context.Context {
	return context.WithValue(ctx, traceKey{}, t)
}

// TraceFrom returns the active trace, or empty values.
func TraceFrom(ctx context.Context) Trace {
	if v, ok := ctx.Value(traceKey{}).(Trace); ok {
		return v
	}
	return Trace{}
}

// ParseTraceparent reads a W3C traceparent header:
// version(2)-trace_id(32 hex)-parent_id(16 hex)-flags(2 hex).
func ParseTraceparent(h string) (traceID, parentID string, ok bool) {
	parts := strings.Split(strings.TrimSpace(h), "-")
	if len(parts) != 4 || len(parts[0]) != 2 || len(parts[1]) != 32 || len(parts[2]) != 16 || len(parts[3]) != 2 {
		return "", "", false
	}
	if parts[0] == "ff" || parts[1] == strings.Repeat("0", 32) || parts[2] == strings.Repeat("0", 16) {
		return "", "", false
	}
	if !isHex(parts[1]) || !isHex(parts[2]) || !isHex(parts[3]) {
		return "", "", false
	}
	return strings.ToLower(parts[1]), strings.ToLower(parts[2]), true
}

func isHex(s string) bool {
	for _, c := range s {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') && (c < 'A' || c > 'F') {
			return false
		}
	}
	return s != ""
}

func randHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return strings.Repeat("0", n*2)
	}
	return hex.EncodeToString(b)
}

// ---------- OTLP/HTTP JSON tracer ----------

// Tracer builds one span per HTTP request and exports spans to an
// OpenTelemetry Collector (OTLP/HTTP JSON) when Endpoint is set. With no
// endpoint it only sets trace headers and context so logs correlate.
type Tracer struct {
	Endpoint string // base URL; spans post to Endpoint + "/v1/traces"
	Service  string
	Release  string
	Env      string
	Client   *http.Client
	// OnExport is called after each export attempt (tests use it).
	OnExport func(status int, body []byte)
}

// NewTracer returns a tracer. Endpoint empty = no export.
func NewTracer(endpoint, service, release, env string) *Tracer {
	return &Tracer{
		Endpoint: strings.TrimRight(strings.TrimSpace(endpoint), "/"),
		Service:  service, Release: release, Env: env,
		Client: &http.Client{Timeout: 5 * time.Second},
	}
}

// Middleware starts a span for the request, sets trace context, echoes a
// traceparent response header, and exports the span on completion.
func (t *Tracer) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		traceID, parentID, ok := ParseTraceparent(r.Header.Get("Traceparent"))
		spanID := randHex(8)
		if !ok {
			traceID = randHex(16)
			parentID = ""
		}
		tr := Trace{TraceID: traceID, SpanID: spanID}
		w.Header().Set("Traceparent", fmt.Sprintf("00-%s-%s-01", traceID, spanID))
		ctx := WithTrace(r.Context(), tr)
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: 200}
		next.ServeHTTP(rec, r.WithContext(ctx))
		if t != nil {
			t.export(ctx, spanInfo{
				TraceID: traceID, SpanID: spanID, ParentID: parentID,
				Name: r.Method + " " + r.URL.Path, Method: r.Method, Path: r.URL.Path,
				Status: rec.status, Start: start, End: time.Now(),
				RequestID: httpx.RequestID(ctx),
			})
		}
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

type spanInfo struct {
	TraceID, SpanID, ParentID string
	Name, Method, Path        string
	Status                    int
	Start, End                time.Time
	RequestID                 string
	Kind                      int // 0/2 = server, 1 = internal
	Attrs                     map[string]string
}

// BuildOTLPSpan returns the OTLP/HTTP JSON body for one span.
func (t *Tracer) BuildOTLPSpan(s spanInfo) map[string]any {
	statusCode := 1 // STATUS_CODE_OK
	if s.Status >= 500 {
		statusCode = 2 // STATUS_CODE_ERROR
	}
	attrs := []map[string]any{
		{"key": "http.request.method", "value": map[string]any{"stringValue": s.Method}},
		{"key": "url.path", "value": map[string]any{"stringValue": s.Path}},
		{"key": "http.response.status_code", "value": map[string]any{"intValue": strconv.Itoa(s.Status)}},
		{"key": "xeem.request_id", "value": map[string]any{"stringValue": s.RequestID}},
		{"key": "xeem.trace.origin", "value": map[string]any{"stringValue": originOf(s.ParentID)}},
	}
	for k, v := range s.Attrs {
		attrs = append(attrs, map[string]any{"key": k, "value": map[string]any{"stringValue": v}})
	}
	kind := 2 // server
	if s.Kind != 0 {
		kind = s.Kind
	}
	span := map[string]any{
		"traceId": s.TraceID, "spanId": s.SpanID,
		"name": s.Name, "kind": kind,
		"startTimeUnixNano": strconv.FormatInt(s.Start.UnixNano(), 10),
		"endTimeUnixNano":   strconv.FormatInt(s.End.UnixNano(), 10),
		"status":            map[string]any{"code": statusCode},
		"attributes":        attrs,
	}
	if s.ParentID != "" {
		span["parentSpanId"] = s.ParentID
	}
	return map[string]any{
		"resourceSpans": []map[string]any{{
			"resource": map[string]any{"attributes": []map[string]any{
				{"key": "service.name", "value": map[string]any{"stringValue": t.Service}},
				{"key": "service.version", "value": map[string]any{"stringValue": t.Release}},
				{"key": "deployment.environment", "value": map[string]any{"stringValue": t.Env}},
			}},
			"scopeSpans": []map[string]any{{
				"scope": map[string]any{"name": t.Service, "version": t.Release},
				"spans": []map[string]any{span},
			}},
		}},
	}
}

// RecordDB exports one database transaction span as a child of the request
// span. Tenant and actor attributes let a trace show who caused a query.
func (t *Tracer) RecordDB(ctx context.Context, tenantID, op string, d time.Duration, err error) {
	if t == nil {
		return
	}
	tr := TraceFrom(ctx)
	if tr.TraceID == "" {
		return
	}
	status := 200
	if err != nil {
		status = 500
	}
	end := time.Now()
	start := end.Add(-d)
	t.export(ctx, spanInfo{
		TraceID: tr.TraceID, SpanID: randHex(8), ParentID: tr.SpanID,
		Name: "db." + op, Method: "DB", Path: op, Status: status,
		Start: start, End: end, RequestID: httpx.RequestID(ctx), Kind: 1,
		Attrs: map[string]string{
			"db.system": "postgresql", "db.tenant_id": tenantID,
			"actor_id": httpx.UserID(ctx), "actor_type": httpx.ActorType(ctx),
			"actor_role": httpx.Role(ctx),
		},
	})
}

func originOf(parentID string) string {
	if parentID == "" {
		return "root"
	}
	return "upstream"
}

func (t *Tracer) export(ctx context.Context, s spanInfo) {
	if t == nil || t.Endpoint == "" || t.Client == nil {
		return
	}
	body, err := json.Marshal(t.BuildOTLPSpan(s))
	if err != nil {
		return
	}
	// Export asynchronously with its own timeout: the request context is done.
	go func() {
		ectx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		req, rerr := http.NewRequestWithContext(ectx, http.MethodPost, t.Endpoint+"/v1/traces", bytes.NewReader(body))
		if rerr != nil {
			return
		}
		req.Header.Set("Content-Type", "application/json")
		res, derr := t.Client.Do(req)
		if derr != nil {
			if t.OnExport != nil {
				t.OnExport(0, []byte(derr.Error()))
			}
			return
		}
		defer res.Body.Close()
		raw, _ := io.ReadAll(io.LimitReader(res.Body, 2048))
		if t.OnExport != nil {
			t.OnExport(res.StatusCode, raw)
		}
	}()
}

// ---------- RED metrics (Prometheus text format) ----------

var idSegment = regexp.MustCompile(`^[0-9a-fA-F-]{16,}$|^\d+$`)

// RouteOf turns a path into a low-cardinality label: UUIDs, hex ids, and
// numbers become {id}.
func RouteOf(path string) string {
	parts := strings.Split(path, "/")
	for i, p := range parts {
		if p != "" && idSegment.MatchString(p) {
			parts[i] = "{id}"
		}
	}
	if len(parts) > 5 {
		parts = append(parts[:5], "…")
	}
	return strings.Join(parts, "/")
}

var bucketLe = []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.2, 0.3, 0.5, 1, 2, 5}

type histData struct {
	counts [12]int64 // 11 finite buckets + +Inf
	sum    float64
	total  int64
}

// Metrics holds in-process RED metrics and business event counters.
// Prometheus scrapes them from GET /metrics.
type Metrics struct {
	mu       sync.Mutex
	start    time.Time
	requests map[string]int64
	hists    map[string]*histData
	events   map[string]int64
}

// NewMetrics creates an empty metrics registry.
func NewMetrics() *Metrics {
	return &Metrics{
		start: time.Now(), requests: map[string]int64{},
		hists: map[string]*histData{}, events: map[string]int64{},
	}
}

// Inc adds one to a business event counter (for example "pay_run.posted").
func (m *Metrics) Inc(event string) {
	if m == nil {
		return
	}
	m.mu.Lock()
	m.events[event]++
	m.mu.Unlock()
}

// Observe records one handled request.
func (m *Metrics) Observe(method, route string, status int, d time.Duration) {
	if m == nil {
		return
	}
	key := method + "\x00" + route + "\x00" + strconv.Itoa(status)
	hk := method + "\x00" + route
	sec := d.Seconds()
	m.mu.Lock()
	m.requests[key]++
	h := m.hists[hk]
	if h == nil {
		h = &histData{}
		m.hists[hk] = h
	}
	// Cumulative histogram: every bucket where the value fits gets a count,
	// and the +Inf bucket always counts the observation.
	for i, le := range bucketLe {
		if sec <= le {
			h.counts[i]++
		}
	}
	h.counts[len(bucketLe)]++
	h.sum += sec
	h.total++
	m.mu.Unlock()
}

// BusinessEvent names the business counter for a successful write, or ""
// when the route is not a tracked business action. Pure and tested.
func BusinessEvent(method, route string) string {
	if method != http.MethodPost && method != http.MethodPut && method != http.MethodPatch && method != http.MethodDelete {
		return ""
	}
	switch {
	case method == http.MethodPost && route == "/v1/invoices":
		return "business.invoice_created"
	case method == http.MethodPost && strings.HasSuffix(route, "/post") && strings.HasPrefix(route, "/v1/invoices/"):
		return "business.invoice_posted"
	case method == http.MethodPost && route == "/v1/payments":
		return "business.payment_recorded"
	case method == http.MethodPost && strings.HasPrefix(route, "/v1/pay-runs/") && strings.HasSuffix(route, "/approve"):
		return "business.pay_run_approved"
	case method == http.MethodPost && strings.HasPrefix(route, "/v1/pay-runs/") && strings.HasSuffix(route, "/complete"):
		return "business.pay_run_completed"
	case method == http.MethodPost && route == "/v1/employees":
		return "business.employee_created"
	case method == http.MethodPost && route == "/v1/journal-entries":
		return "business.journal_posted"
	}
	return ""
}

// Middleware observes every request and counts tracked business events.
func (m *Metrics) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: 200}
		next.ServeHTTP(rec, r)
		route := RouteOf(r.URL.Path)
		m.Observe(r.Method, route, rec.status, time.Since(start))
		if rec.status < 400 {
			if ev := BusinessEvent(r.Method, route); ev != "" {
				m.Inc(ev)
			}
		}
	})
}

func promEscape(v string) string {
	v = strings.ReplaceAll(v, `\`, `\\`)
	v = strings.ReplaceAll(v, "\n", `\n`)
	v = strings.ReplaceAll(v, `"`, `\"`)
	return v
}

// WritePrometheus writes the metrics in Prometheus text format.
func (m *Metrics) WritePrometheus(w io.Writer) {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	fmt.Fprintf(w, "# HELP xeem_http_requests_total HTTP requests handled by method, route, status.\n")
	fmt.Fprintf(w, "# TYPE xeem_http_requests_total counter\n")
	reqKeys := make([]string, 0, len(m.requests))
	for k := range m.requests {
		reqKeys = append(reqKeys, k)
	}
	sort.Strings(reqKeys)
	for _, k := range reqKeys {
		p := strings.Split(k, "\x00")
		fmt.Fprintf(w, "xeem_http_requests_total{method=%q,route=%q,status=%q} %d\n",
			promEscape(p[0]), promEscape(p[1]), promEscape(p[2]), m.requests[k])
	}
	fmt.Fprintf(w, "# HELP xeem_http_request_duration_seconds HTTP request latency.\n")
	fmt.Fprintf(w, "# TYPE xeem_http_request_duration_seconds histogram\n")
	hKeys := make([]string, 0, len(m.hists))
	for k := range m.hists {
		hKeys = append(hKeys, k)
	}
	sort.Strings(hKeys)
	for _, k := range hKeys {
		p := strings.Split(k, "\x00")
		h := m.hists[k]
		for i, le := range bucketLe {
			leStr := strconv.FormatFloat(le, 'g', -1, 64)
			fmt.Fprintf(w, "xeem_http_request_duration_seconds_bucket{method=%q,route=%q,le=%q} %d\n",
				promEscape(p[0]), promEscape(p[1]), leStr, h.counts[i])
		}
		fmt.Fprintf(w, "xeem_http_request_duration_seconds_bucket{method=%q,route=%q,le=\"+Inf\"} %d\n",
			promEscape(p[0]), promEscape(p[1]), h.counts[len(bucketLe)])
		fmt.Fprintf(w, "xeem_http_request_duration_seconds_sum{method=%q,route=%q} %s\n",
			promEscape(p[0]), promEscape(p[1]), strconv.FormatFloat(h.sum, 'f', 6, 64))
		fmt.Fprintf(w, "xeem_http_request_duration_seconds_count{method=%q,route=%q} %d\n",
			promEscape(p[0]), promEscape(p[1]), h.total)
	}
	fmt.Fprintf(w, "# HELP xeem_business_events_total Business events recorded in process.\n")
	fmt.Fprintf(w, "# TYPE xeem_business_events_total counter\n")
	evKeys := make([]string, 0, len(m.events))
	for k := range m.events {
		evKeys = append(evKeys, k)
	}
	sort.Strings(evKeys)
	for _, k := range evKeys {
		fmt.Fprintf(w, "xeem_business_events_total{event=%q} %d\n", promEscape(k), m.events[k])
	}
	up := int64(time.Since(m.start).Seconds())
	if up < 0 {
		up = 0
	}
	fmt.Fprintf(w, "xeem_metrics_uptime_seconds %d\n", up)
}

// ---------- PII redaction for logs ----------

var (
	emailRe  = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)
	bearerRe = regexp.MustCompile(`(?i)(bearer\s+)[A-Za-z0-9._~+/=\-]+`)
	apiKeyRe = regexp.MustCompile(`(?:xeem|flow)_sk_[A-Za-z0-9_\-]+`)
)

// Redact masks emails, bearer tokens, and Xeem API keys in a log line.
func Redact(s string) string {
	s = emailRe.ReplaceAllString(s, "[email]")
	s = bearerRe.ReplaceAllString(s, "${1}[token]")
	s = apiKeyRe.ReplaceAllString(s, "[api_key]")
	return s
}

// GoNoop keeps math imported for bucket edge tests without changing output.
var _ = math.Inf
