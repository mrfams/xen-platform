# Flow Observability (Phase 2: items 2.3 and 2.4)

Owner: CTO. Updated: 2026-12-26.

## Logs (2.3)

- The Go API writes JSON lines to stdout with `slog`:
  `request_id`, `trace_id`, `method`, `path` (path only, never the query
  string), `status`, `duration_ms`. On 5xx it also logs `server error`.
- Panic logs pass through `telemetry.Redact` (masks emails, bearer tokens,
  `flow_sk_` keys). Unit test: `internal/telemetry/otel_test.go:TestRedact`.
- On Cloud Run, stdout/stderr go to Google Cloud Logging automatically.
  Create a log sink to a GCS bucket for long-term retention:
  - hot: Cloud Logging default 30 days (set to 90 days for production),
  - cold: GCS bucket with lifecycle delete after 365 days, locked access.
- Log access is limited to the CTO and on-call engineers (IAM).
- Search: Cloud Logging query `jsonPayload.request_id="req-..."` or
  `jsonPayload.trace_id="..."` finds the same request across services
  that log the trace ID. Agent `logForAdmin` writes the admin log table.
- OPEN: ship agent + web logs to the same central store (agent stdout on
  Cloud Run also goes to Cloud Logging; confirm in staging).

## Traces (2.4)

- Web sends a W3C `Traceparent` header on every API and agent request.
- The Go API (`internal/telemetry/otel.go`) continues the trace, creates a
  server span per request, echoes `Traceparent`, puts the trace ID in logs,
  and exports OTLP/HTTP JSON to `OTEL_EXPORTER_OTLP_ENDPOINT` when set
  (for example Grafana Cloud OTLP gateway or a collector).
- Agent parses `Traceparent` on incoming calls and forwards it to the Go API
  (`erp.ts`, `onboarding.ts`), so API spans share the browser trace ID.
- Span attributes: method, path, status, request ID, origin (root/upstream),
  service name/version/environment.
- OPEN: agent and web spans of their own (only trace ID propagation today);
  DB query spans; one end-to-end trace screenshot from staging (needs OTLP
  backend keys).

## Metrics (2.4)

`GET /metrics` (Prometheus text) on the Go API exposes:

- `flow_db_pool_total_conns`, `flow_db_pool_idle_conns`,
  `flow_db_pool_acquired_conns`, `flow_up` (existing).
- RED: `flow_http_requests_total{method,route,status}` and
  `flow_http_request_duration_seconds` histogram per method and normalized
  route (IDs become `{id}` to keep labels small).
- `flow_business_events_total{event}` (use `metrics.Inc("pay_run.posted")`
  in handlers as they are wired).
- `flow_metrics_uptime_seconds`.

Tests: `internal/telemetry/otel_test.go`.

Scrape: Grafana Agent / Cloud Monitoring managed Prometheus on Cloud Run
needs a metrics sidecar or scrape job; document chosen path when Grafana
Cloud is set up. OPEN: dashboards per service.

## Error tracking (2.1) and LLM traces (2.2)

- Sentry: API `SENTRY_DSN`, agent `SENTRY_DSN_AGENT`, web `SENTRY_DSN_WEB`.
  API sends panics and 5xx with request ID tag; agent sends 5xx and agent
  run errors; web sends uncaught errors via `/api/client-error`.
- Langfuse: agent sends one trace + span per run (`observability.ts`):
  prompt, output, model, tools count, pending state, latency. No-op without
  `LANGFUSE_PUBLIC_KEY` / `LANGFUSE_SECRET_KEY`.
- OPEN: admin and Android Sentry; token/cost in Langfuse; budget caps.
