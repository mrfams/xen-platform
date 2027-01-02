package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"xeem/api/internal/accounting"
	"xeem/api/internal/app"
	"xeem/api/internal/config"
	"xeem/api/internal/db"
	"xeem/api/internal/hr"
	"xeem/api/internal/httpapi"
	"xeem/api/internal/httpx"
	"xeem/api/internal/meta"
	"xeem/api/internal/migrations"
	"xeem/api/internal/payroll"
	"xeem/api/internal/push"
	"xeem/api/internal/ratelimit"
	"xeem/api/internal/retention"
	"xeem/api/internal/rules"
	"xeem/api/internal/sessioncache"
	"xeem/api/internal/telemetry"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	store, err := db.New(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("connect", "error", err)
		os.Exit(1)
	}
	defer store.Close()

	if cfg.RunMigrations {
		if err := store.Migrate(ctx, migrations.FS, migrations.Dir); err != nil {
			logger.Error("migrate", "error", err)
			os.Exit(1)
		}
		logger.Info("migrations up to date")
	}

	svc := &app.Service{Store: store, Cfg: cfg}
	if cfg.UpstashURL != "" && cfg.UpstashToken != "" {
		svc.Sessions = sessioncache.New(cfg.UpstashURL, cfg.UpstashToken)
	}
	metaSvc := &meta.Service{Store: store}
	rulesSvc := &rules.Service{Store: store}
	pushSvc := &push.Service{Store: store}
	srv := &httpapi.Server{
		Store: store, App: svc,
		HR:      &hr.Service{Store: store, Meta: metaSvc, Push: pushSvc},
		Payroll: &payroll.Service{Store: store, Rules: rulesSvc},
		Acct:    &accounting.Service{Store: store, Rules: rulesSvc},
		Rules:   rulesSvc, Meta: metaSvc, Push: pushSvc,
		Resend: cfg.ResendAPIKey, From: cfg.EmailFrom,
	}

	metrics := telemetry.NewMetrics()
	tracer := telemetry.NewTracer(os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"), "xeem-api", cfg.SentryRelease, cfg.Env)
	store.OnTx = func(ctx context.Context, tenantID string, d time.Duration, err error) {
		tracer.RecordDB(ctx, tenantID, "tx", d, err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		status := "ok"
		code := http.StatusOK
		if err := store.Ping(r.Context()); err != nil {
			status = "degraded"
			code = http.StatusServiceUnavailable
		}
		writeJSON(w, code, map[string]string{"status": status, "time": time.Now().UTC().Format(time.RFC3339)})
	})
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		stats := store.Pool.Stat()
		fmt.Fprintf(w, "xeem_db_pool_total_conns %d\n", stats.TotalConns())
		fmt.Fprintf(w, "xeem_db_pool_idle_conns %d\n", stats.IdleConns())
		fmt.Fprintf(w, "xeem_db_pool_acquired_conns %d\n", stats.AcquiredConns())
		fmt.Fprintf(w, "xeem_up 1\n")
		metrics.WritePrometheus(w)
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := store.Ping(r.Context()); err != nil {
			writeJSON(w, 503, map[string]string{"status": "not ready", "reason": "database unreachable"})
			return
		}
		// Verify migrations have been applied (schema_migrations non-empty).
		var n int
		if err := store.Pool.QueryRow(r.Context(), "select count(*) from schema_migrations").Scan(&n); err != nil || n == 0 {
			writeJSON(w, 503, map[string]string{"status": "not ready", "reason": "migrations not applied"})
			return
		}
		writeJSON(w, 200, map[string]any{"status": "ready", "migrations": n})
	})
	// Internal worker endpoints (Trigger.dev calls these). Protected by a
	// shared-secret header. Fails closed when the secret is not configured.
	mux.HandleFunc("POST /internal/outbox/process", requireInternalSecret(cfg.InternalSecret, func(w http.ResponseWriter, r *http.Request) {
		n, err := srv.ProcessOutbox(r.Context())
		if err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		if n > 0 {
			metrics.Inc("outbox.processed")
		}
		writeJSON(w, 200, map[string]any{"processed": n})
	}))
	mux.HandleFunc("POST /internal/outbox/replay", requireInternalSecret(cfg.InternalSecret, func(w http.ResponseWriter, r *http.Request) {
		n, err := srv.ReplayDeadOutbox(r.Context())
		if err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"replayed": n})
	}))
	// Retention cleanup. The daily ticker below calls the same code; this
	// endpoint lets a scheduler (Trigger.dev) run it instead.
	mux.HandleFunc("POST /internal/retention/run", requireInternalSecret(cfg.InternalSecret, func(w http.ResponseWriter, r *http.Request) {
		res, err := retention.Run(r.Context(), store)
		if err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, res)
	}))
	// Background agent checks (always-running): urgent detectors hourly,
	// full (including non-urgent) detectors once a day.
	go func() {
		t := time.NewTicker(1 * time.Hour)
		defer t.Stop()
		daily := time.NewTicker(24 * time.Hour)
		defer daily.Stop()
		// Run once shortly after startup.
		time.Sleep(30 * time.Second)
		svc.RunAgentDetectors(ctx, false)
		svc.RunDueRecurringJobs(ctx)
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				svc.RunAgentDetectors(ctx, true)
				svc.RunDueRecurringJobs(ctx)
			case <-daily.C:
				svc.RunAgentDetectors(ctx, false)
			}
		}
	}()

	// Background outbox worker (in-process until Trigger.dev is configured).
	go func() {
		t := time.NewTicker(15 * time.Second)
		defer t.Stop()
		cleanup := time.NewTicker(24 * time.Hour)
		defer cleanup.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-cleanup.C:
				res, rerr := retention.Run(ctx, store)
				if rerr != nil {
					logger.Warn("retention", "error", rerr)
				} else {
					logger.Info("retention done", "sessions", res.Sessions, "auth_tokens", res.AuthToken, "outbox", res.Outbox)
				}
			case <-t.C:
				n, err := srv.ProcessOutbox(ctx)
				if err != nil {
					metrics.Inc("outbox.errors")
					logger.Warn("outbox", "error", err)
				} else if n > 0 {
					metrics.Inc("outbox.processed")
					logger.Info("outbox processed", "count", n)
				}
				// Once a day, queue overdue-bill alerts (idempotent).
				if time.Now().UTC().Minute() == 0 && time.Now().UTC().Second() < 20 {
					if _, werr := srv.Acct.ProcessWebhooks(ctx); werr != nil {
						slog.Warn("webhook processing", "err", werr)
					}
					if m, aerr := srv.Acct.AlertOverdueBills(ctx); aerr != nil {
						logger.Warn("bill alerts", "error", aerr)
					} else if m > 0 {
						logger.Info("bill alerts queued", "count", m)
					}
				}
			}
		}
	}()

	var limiter *ratelimit.Limiter
	if cfg.UpstashURL != "" && cfg.UpstashToken != "" {
		limiter = ratelimit.New(cfg.UpstashURL, cfg.UpstashToken)
	}
	sentry := telemetry.NewSentry(cfg.SentryDSN, cfg.Env, cfg.SentryRelease)
	if sentry == nil && cfg.Env == "production" {
		logger.Warn("SENTRY_DSN is not set; errors are not reported")
	}
	routes := svc.Middleware(rateLimit(limiter, cfg.Env == "production", srv.Routes()))
	mux.Handle("/v1/", routes)
	mux.Handle("/openapi.json", routes)

	allowedOrigins := cfg.AllowedOrigins
	if allowedOrigins == "" {
		allowedOrigins = cfg.AppURL
	}
	handler := securityHeaders(chain(logger, sentry, tracer, metrics, cors(allowedOrigins, cfg.Env == "production"), bodyLimit(25<<20, mux)))
	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		logger.Info("api listening", "port", cfg.Port, "env", cfg.Env)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("listen", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown", "error", err)
	}
}

const internalSecretHeader = "X-Xeem-Internal-Secret"

// requireInternalSecret guards internal worker endpoints. The request must
// carry X-Xeem-Internal-Secret equal to the configured secret. An empty
// configured secret always denies access (fail closed).
func requireInternalSecret(secret string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if secret == "" {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{
				"error": map[string]string{"code": "internal_endpoint_disabled", "message": "internal endpoint is not configured"},
			})
			return
		}
		got := r.Header.Get(internalSecretHeader)
		if got == "" || subtle.ConstantTimeCompare([]byte(got), []byte(secret)) != 1 {
			writeJSON(w, http.StatusUnauthorized, map[string]any{
				"error": map[string]string{"code": "unauthorized", "message": "invalid internal secret"},
			})
			return
		}
		next(w, r)
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// chain adds tracing, RED metrics, CORS, request ID, request logging, panic
// recovery, and Sentry reporting outside the router.
func chain(logger *slog.Logger, sentry *telemetry.Sentry, tracer *telemetry.Tracer, metrics *telemetry.Metrics, mw func(http.Handler) http.Handler, next http.Handler) http.Handler {
	inner := tracer.Middleware(metrics.Middleware(mw(requestIDMiddleware(requestLogger(logger, sentry, next)))))
	return recoverer(logger, sentry, inner)
}

// recoverer turns a panic into a 500 and reports it. The client never sees
// the stack or panic value.
func recoverer(logger *slog.Logger, sentry *telemetry.Sentry, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				logger.Error("panic", "request_id", httpx.RequestID(r.Context()), "trace_id", telemetry.TraceFrom(r.Context()).TraceID, "panic", telemetry.Redact(fmt.Sprint(v)))
				sentry.Capture(r.Context(), fmt.Errorf("panic: %v", v), map[string]string{"request_id": httpx.RequestID(r.Context()), "path": r.URL.Path})
				writeJSON(w, http.StatusInternalServerError, map[string]any{
					"error": map[string]string{"code": "internal", "message": "internal error"},
				})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// requestIDMiddleware propagates a request ID on every request and response.
func requestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rid := r.Header.Get("X-Request-Id")
		if rid == "" {
			rid = httpx.NewRequestID()
		}
		w.Header().Set("X-Request-Id", rid)
		ctx := httpx.WithRequestID(r.Context(), rid)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func requestLogger(logger *slog.Logger, sentry *telemetry.Sentry, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: 200}
		ctx, ident := httpx.WithLogIdentity(r.Context())
		next.ServeHTTP(rec, r.WithContext(ctx))
		rid := httpx.RequestID(ctx)
		traceID := telemetry.TraceFrom(ctx).TraceID
		// Log only the path (never the query string) so tokens and PII in
		// query parameters do not reach the log store. Tenant, actor id and
		// actor type are filled by the auth middleware when a request has them.
		logger.Info("request",
			"request_id", rid,
			"trace_id", traceID,
			"tenant_id", ident.TenantID,
			"actor_id", ident.UserID,
			"actor_type", ident.ActorType,
			"method", r.Method,
			"path", telemetry.Redact(r.URL.Path),
			"status", rec.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
		if rec.status >= 500 {
			slog.Error("server error", "request_id", rid, "path", r.URL.Path, "status", rec.status)
			sentry.Capture(r.Context(), fmt.Errorf("server error %d on %s %s", rec.status, r.Method, r.URL.Path), map[string]string{"request_id": rid})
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

func cors(allowed string, production bool) func(http.Handler) http.Handler {
	// allowed may be a comma-separated list of origins. In development "*"
	// and localhost stay convenient. In production only explicit origins are
	// accepted: no wildcard, no localhost fallback.
	origins := map[string]bool{}
	allowLocal := false
	for _, o := range strings.Split(allowed, ",") {
		o = strings.TrimSpace(o)
		if o == "" {
			continue
		}
		if o == "*" {
			if production {
				continue
			}
			origins["*"] = true
			allowLocal = true
			continue
		}
		if production && strings.Contains(strings.ToLower(o), "localhost") {
			continue
		}
		origins[o] = true
		if strings.Contains(o, "localhost") {
			allowLocal = true
		}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			ok := false
			if origin != "" {
				if origins["*"] {
					ok = true
				} else if origins[origin] {
					ok = true
				} else if allowLocal && strings.HasPrefix(origin, "http://localhost") {
					ok = true
				}
			}
			if ok {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Request-Id, X-CSRF-Token, X-MFA-Code, Traceparent, Tracestate")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// bodyLimit caps request body size to avoid unbounded memory use.
func bodyLimit(maxBytes int64, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
		}
		next.ServeHTTP(w, r)
	})
}

// rateLimit picks the shared Redis limiter when configured. Production must
// use Redis (config.Load enforces it); the in-process limiter is for local
// development only.
func rateLimit(limiter *ratelimit.Limiter, production bool, next http.Handler) http.Handler {
	if limiter != nil {
		return redisRateLimit(limiter, next)
	}
	// Fall back to in-process limiting when Redis is not configured (single
	// instance only). Production hardening prefers Redis; set UPSTASH_* to
	// enable shared limits.
	return memoryRateLimit(next)
}

// Per-minute limits for the shared limiter. They are variables so a test can
// lower them and prove that one noisy tenant cannot use up another's budget.
var (
	rateLimitAuthPerMinute      = 600    // 10 per second sustained per IP and path
	rateLimitAPIPerMinute       = 60000  // per IP and path
	rateLimitTenantPerMinute    = 300000 // whole company across all endpoints
	rateLimitUserWritePerMinute = 600    // 10 writes per second sustained per user
)

// isWriteMethod reports whether a request changes state.
func isWriteMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	}
	return false
}

// redisRateLimit applies fixed one-minute windows in Redis. Limits are
// shared by every API replica and survive deploys. If Redis is unreachable
// the request is allowed and a warning is logged so an outage of the limiter
// does not take the API down.
func redisRateLimit(limiter *ratelimit.Limiter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		window := time.Now().Unix() / 60
		isAuth := strings.HasPrefix(r.URL.Path, "/v1/auth/")
		scope, limit := "api", rateLimitAPIPerMinute
		if isAuth {
			scope, limit = "auth", rateLimitAuthPerMinute
		}
		allowed := true
		key := fmt.Sprintf("rl:%s:%s:%s:%d", scope, r.URL.Path, clientIP(r), window)
		if ok, err := limiter.Allow(r.Context(), key, limit, 60); err != nil {
			slog.Warn("rate limiter unavailable; allowing request", "error", err)
		} else {
			allowed = ok
		}
		if allowed {
			if tid := httpx.TenantID(r.Context()); tid != "" {
				if ok, err := limiter.Allow(r.Context(), fmt.Sprintf("rl:tenant:%s:%d", tid, window), rateLimitTenantPerMinute, 60); err == nil && !ok {
					allowed = false
				}
			}
		}
		// Per-user write limit: one user cannot flood state changes such as
		// pay runs, invoices or journals, even from many sessions.
		if allowed && isWriteMethod(r.Method) {
			if uid := httpx.UserID(r.Context()); uid != "" {
				if ok, err := limiter.Allow(r.Context(), fmt.Sprintf("rl:userwrite:%s:%d", uid, window), rateLimitUserWritePerMinute, 60); err == nil && !ok {
					allowed = false
				}
			}
		}
		if !allowed {
			w.Header().Set("Retry-After", "1")
			writeJSON(w, http.StatusTooManyRequests, map[string]any{
				"error": map[string]string{"code": "rate_limited", "message": "too many requests"},
			})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// memoryRateLimit is a per-IP token bucket for local development only.
// Auth paths get a tight limit (brute-force guard); other /v1 paths get
// a generous one. Production uses redisRateLimit instead.
func memoryRateLimit(next http.Handler) http.Handler {
	var mu sync.Mutex
	type bucket struct {
		tokens float64
		last   time.Time
	}
	buckets := map[string]*bucket{}
	tenantBuckets := map[string]*bucket{}
	userWriteBuckets := map[string]*bucket{}
	var evictions atomic.Int64
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		isAuth := strings.HasPrefix(r.URL.Path, "/v1/auth/")
		capacity, refill := 1000.0, 100.0 // per second, generous for normal API use
		if isAuth {
			capacity, refill = 120, 10 // 120 burst, 10/sec sustained per IP
		}
		key := clientIP(r)
		if isAuth {
			key += "|" + r.URL.Path
		}
		now := time.Now()
		mu.Lock()
		b, ok := buckets[key]
		if !ok {
			b = &bucket{tokens: capacity, last: now}
			buckets[key] = b
		}
		elapsed := now.Sub(b.last).Seconds()
		b.tokens += elapsed * refill
		if b.tokens > capacity {
			b.tokens = capacity
		}
		b.last = now
		allowed := b.tokens >= 1
		if allowed {
			b.tokens--
		}
		// Per-tenant noisy-neighbour guard: a generous bucket on top of the
		// per-IP one, keyed by the verified tenant so one tenant cannot
		// starve others. Public/unauthenticated requests skip this.
		if allowed {
			if tid := httpx.TenantID(r.Context()); tid != "" {
				tb, ok := tenantBuckets[tid]
				if !ok {
					tb = &bucket{tokens: 5000, last: now}
					tenantBuckets[tid] = tb
				}
				elapsed := now.Sub(tb.last).Seconds()
				tb.tokens += elapsed * 500
				if tb.tokens > 5000 {
					tb.tokens = 5000
				}
				tb.last = now
				if tb.tokens < 1 {
					allowed = false
				} else {
					tb.tokens--
				}
			}
		}
		// Per-user write limit: separate bucket so reads are never blocked.
		if allowed && isWriteMethod(r.Method) {
			if uid := httpx.UserID(r.Context()); uid != "" {
				ub, ok := userWriteBuckets[uid]
				if !ok {
					ub = &bucket{tokens: float64(rateLimitUserWritePerMinute), last: now}
					userWriteBuckets[uid] = ub
				}
				elapsed := now.Sub(ub.last).Seconds()
				ub.tokens += elapsed * float64(rateLimitUserWritePerMinute) / 60
				if ub.tokens > float64(rateLimitUserWritePerMinute) {
					ub.tokens = float64(rateLimitUserWritePerMinute)
				}
				ub.last = now
				if ub.tokens < 1 {
					allowed = false
				} else {
					ub.tokens--
				}
			}
		}
		// Occasional sweep so idle IPs do not grow the map forever.
		if evictions.Add(1)%10000 == 0 {
			for k, v := range buckets {
				if now.Sub(v.last) > 10*time.Minute {
					delete(buckets, k)
				}
			}
			for k, v := range tenantBuckets {
				if now.Sub(v.last) > 10*time.Minute {
					delete(tenantBuckets, k)
				}
			}
			for k, v := range userWriteBuckets {
				if now.Sub(v.last) > 10*time.Minute {
					delete(userWriteBuckets, k)
				}
			}
		}
		mu.Unlock()
		if !allowed {
			w.Header().Set("Retry-After", "1")
			writeJSON(w, http.StatusTooManyRequests, map[string]any{
				"error": map[string]string{"code": "rate_limited", "message": "too many requests"},
			})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
			w.Header().Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains")
		}
		// A conservative CSP for an API (no inline scripts; JSON only).
		w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	return r.RemoteAddr
}
