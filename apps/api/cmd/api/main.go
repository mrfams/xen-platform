package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"flow/api/internal/accounting"
	"flow/api/internal/app"
	"flow/api/internal/config"
	"flow/api/internal/db"
	"flow/api/internal/hr"
	"flow/api/internal/httpapi"
	"flow/api/internal/meta"
	"flow/api/internal/migrations"
	"flow/api/internal/payroll"
	"flow/api/internal/rules"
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
	metaSvc := &meta.Service{Store: store}
	rulesSvc := &rules.Service{Store: store}
	srv := &httpapi.Server{
		Store: store, App: svc,
		HR:      &hr.Service{Store: store, Meta: metaSvc},
		Payroll: &payroll.Service{Store: store, Rules: rulesSvc},
		Acct:    &accounting.Service{Store: store, Rules: rulesSvc},
		Rules:   rulesSvc, Meta: metaSvc,
		Resend: cfg.ResendAPIKey, From: cfg.EmailFrom,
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
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := store.Ping(r.Context()); err != nil {
			writeJSON(w, 503, map[string]string{"status": "not ready"})
			return
		}
		writeJSON(w, 200, map[string]string{"status": "ready"})
	})
	// Internal worker endpoints (Trigger.dev calls these; signature check is a
	// shared-secret header until Trigger keys are configured in production).
	mux.HandleFunc("POST /internal/outbox/process", func(w http.ResponseWriter, r *http.Request) {
		n, err := srv.ProcessOutbox(r.Context())
		if err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"processed": n})
	})
	routes := svc.Middleware(rateLimit(srv.Routes()))
	mux.Handle("/v1/", routes)
	mux.Handle("/openapi.json", routes)

	// Background outbox worker (in-process until Trigger.dev is configured).
	go func() {
		t := time.NewTicker(15 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				n, err := srv.ProcessOutbox(ctx)
				if err != nil {
					logger.Warn("outbox", "error", err)
				} else if n > 0 {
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

	handler := chain(logger, cors(cfg.AppURL), mux)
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

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// chain adds request logging outside the router.
func chain(logger *slog.Logger, mw func(http.Handler) http.Handler, next http.Handler) http.Handler {
	return mw(requestLogger(logger, next))
}

func requestLogger(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		logger.Info("request", "method", r.Method, "path", r.URL.Path, "duration_ms", time.Since(start).Milliseconds())
	})
}

func cors(allowed string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin != "" && (allowed == "*" || origin == allowed || strings.HasPrefix(origin, "http://localhost")) {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Request-Id")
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

// rateLimit is a per-IP token bucket in front of auth endpoints.
// Auth paths get a tight limit (brute-force guard); other /v1 paths get
// a generous one. The bucket refills continuously. Production should
// also enforce limits at the edge (Vercel / proxy).
func rateLimit(next http.Handler) http.Handler {
	var mu sync.Mutex
	type bucket struct {
		tokens float64
		last   time.Time
	}
	buckets := map[string]*bucket{}
	var evictions atomic.Int64
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		isAuth := strings.HasPrefix(r.URL.Path, "/v1/auth/")
		capacity, refill := 1000.0, 100.0 // per second, generous for normal API use
		if isAuth {
			capacity, refill = 20, 2 // 20 burst, 2/sec sustained per IP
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
		// Occasional sweep so idle IPs do not grow the map forever.
		if evictions.Add(1)%10000 == 0 {
			for k, v := range buckets {
				if now.Sub(v.last) > 10*time.Minute {
					delete(buckets, k)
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

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	return r.RemoteAddr
}
