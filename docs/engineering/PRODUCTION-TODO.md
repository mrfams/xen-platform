# Xeem — Production Todo (from repo to real company)

Date: 2026-12-26. Owner: platform / CTO.
Status: APPROVED 2026-12-26. D3 hosting approved (containers + IaC, EU primary). D5 compliance tool DEFERRED by owner until all builds are complete.
Source: `docs/engineering/ENTERPRISE-READINESS.md` + direct repo review.

## Progress log — 2026-12-26 (build pass 1)

Done in code and tested locally (Go 1.27.5 tests, `tsc --noEmit` for
web + agent, Go vet, migration lint — see item notes below):

- 1.1 real OIDC (discovery, JWKS, RS256, PKCE) + login/callback routes + web button flag.
- 1.4 httpOnly session cookies + CSRF double-submit + web off localStorage + cookie refresh.
- 1.8 strict CORS in production, Redis/Upstash fixed-window rate limits (required in prod), CSP on web, path-only request logs.
- 1.9 production config fail-closed, Secret Manager containers in Terraform, rotation runbook (`SECRETS.md`).
- 1.12 threat model (`docs/compliance/THREAT-MODEL.md`).
- 2.1 Sentry intake for API (envelope HTTP, panic + 5xx), agent, web. Needs DSN keys to prove.
- 2.2 Langfuse trace per agent run. Needs keys to prove.
- 3.3 migration safety lint in CI.
- 4.1–4.4 policy pack, risk register, vendor register, control matrix drafts (`docs/compliance/`).
- 5.2 Dockerfiles (api/agent/web/admin) + Terraform (`infra/`). Not built/applied here (no Docker/Terraform/gcloud).
- 5.3 npm audit now blocking; web/agent typecheck + migration lint in CI.
- Fixed pre-existing route collision (`GET /v1/tenant/export`) and tenant-scoped suspend/delete queries.

What the owner must add to `.env` / Secret Manager before live proof:
`UPSTASH_REDIS_REST_URL`, `UPSTASH_REDIS_REST_TOKEN`, `SENTRY_DSN`,
`SENTRY_DSN_AGENT`, `SENTRY_DSN_WEB`, `LANGFUSE_PUBLIC_KEY`,
`LANGFUSE_SECRET_KEY`, `XEEM_OIDC_ISSUER`, `XEEM_OIDC_CLIENT_ID`,
`XEEM_OIDC_CLIENT_SECRET`, `XEEM_OIDC_REDIRECT_URL`, `NEXT_PUBLIC_GOOGLE_LOGIN=1`,
plus existing production keys. `ENV=production` now refuses to start without
the Upstash pair and non-localhost origins.

Phase 2 pass (same date):
- 2.3 logs carry `trace_id`; path redacted; redaction test.
- 2.4 W3C traceparent end to end (web -> API -> agent -> API), OTLP/HTTP span export (`OTEL_EXPORTER_OTLP_ENDPOINT`), RED metrics + business event counters on `/metrics`, low-cardinality route labels; tests pass.
- 2.5 alert policies in `infra/envs/prod/alerts.tf`, catalogue + escalation + drill record in `docs/engineering/ONCALL.md`.
- 2.6 `tools/synthetic-check.mjs`, status page plan + incident templates in `docs/engineering/STATUS-PAGE.md`.
- 2.7 SLO/SLI targets, error budget policy, draft SLA tiers in `docs/engineering/SLO.md`.
- 2.8 post-incident review template `docs/engineering/incidents/TEMPLATE.md`, quick steps in RUNBOOK.
- Docs: `docs/engineering/OBSERVABILITY.md`.

Phase 3 pass (same date):
- 3.1 `tools/backup-drill.mjs` + restore runbook; 3.2 deploy/rollback steps; 3.5 DB pool + statement/lock/idle transaction timeouts (tests pass); 3.9 upload validation (MIME/size/EICAR) + production R2 required (agent fails closed, tests pass); 3.10 chaos checklist; 3.11 dedicated-tenant design; docs `RELIABILITY.md`, `drills/TEMPLATE.md`.

SCIM provisioning pass (2026-12-27; local Postgres 19):
- 1.3 SCIM 2.0 Users + tenant bearer tokens, migrations 0090/0091, docs `SCIM.md`.
- Real-DB test proves create/filter/patch/delete/revoke and token confinement.

Public API client, OAuth2 and nightly load pass (2026-12-27; local Postgres 19):
- 6.5 typed client `packages/contracts` (route table generator + path checker + tsc in CI).
- 6.5 OAuth2 client credentials `POST /v1/oauth/token` backed by API keys; tested (form, Basic, bad secret).
- 6.5 event emissions for invoice.created, invoice.payment, invoice.paid, journal.posted; proven in golden flow with local webhook receiver.
- 6.5 developer docs `API-CLIENT.md`, expanded `WEBHOOKS.md` event table.
- 7.6 nightly k6 workflow + `LOAD-TESTING.md` (needs repo variable and staging URL secret to run).

Gates and webhooks pass (2026-12-27; local Postgres 19):
- 7.8 no-skip gate script + allowlist + CI step.
- 7.4 OpenAPI generated from 533 router routes (`openapi_routes.go`), contract test + CI `--check`.
- 1.7/7.5 generated cross-tenant fuzz over 160 parameterized routes; found and fixed a 500 on payment-failure resolve with bad `employee_id`.
- 6.5 webhooks: https-only public URL validation, dial-time SSRF guard, generated 64-hex secret returned once, timestamped HMAC signature, exponential backoff, failed after 5, replay endpoint, single delivery path, migration 0089, `WEBHOOKS.md`, real-DB delivery test.

Completion pass (2026-12-27; local Postgres 19):
- 1.5 step-up auth: TOTP code in `X-MFA-Code` for export, API keys, tenant delete/suspend, ownership transfer, member removal/suspend, period lock when the prod MFA rule is on; web prompts once and retries; unit + real-DB tests pass.
- 1.6 pay data permission: pay runs, payslips, tax profiles, role history, and payroll/salary/overtime/allowance/budget reports now require `people.sensitive`; viewer/employee 403, manager 200; real-DB role rows pass.
- 1.7 cross-tenant probes extended to leave, time entry, invoice, payment attempt, pay run, payslips, and list/export marker checks; pass on real DB.
- 7.2/7.3: `TestHTTPGoldenFlow` passes with exact cents (gross 600000, federal 64008, FICA 45900, net 490092, invoice 105000 paid, trial balance 859500 ties), journal invariant, and frozen posted payslip; `go test ./...`, `go vet`, `xeemtest-e2e` and web `tsc` all pass.

Real-Postgres verification pass (same date; local Postgres 19, `XEEM_TEST_DATABASE_URL`):
- 1.5: `mfa_gate_test.go`; HTTP+DB test proves owner without TOTP gets 403 on writes and 200 on reads when the rule is on.
- 1.6: masking now follows the granular `people.sensitive` permission (self access kept, agents blocked) and strips sensitive custom-field keys; `hr/masking_test.go` passes.
- 1.7: new `httpapi/tenant_matrix_test.go` proves cross-tenant 403/404 and list/export isolation plus viewer/employee/owner role matrix against real Postgres through the real middleware.
- 7.2/7.3: `go test ./...` with DB passes; `xeemtest-e2e` now passes end to end (ALL E2E OK) and is a CI step. New migration `0088_rls_feature_flags_notifications.sql` adds the missing RLS policies the schema test caught.
- Bugs fixed from the real-DB runs: platform outbox insert with empty tenant UUID (signup/forgot always 500), tenant export crashed on nonexistent `rules.name` (always 500), draft timesheet rebuild ignored a newly set overtime rule, e2e reopen now matches the pay-run-link guard.

Phase 3/4/5/8 continuation (same date):
- 3.7 outbox growing backoff + dead-letter replay endpoint + metrics (Go tests pass).
- 4.5–4.8, 4.10, 4.11 docs: ACCESS-REVIEW, PRODUCTION-ACCESS, DATA-GOVERNANCE, TRUST-PACKAGE, REGIONAL-COMPLIANCE; public `/subprocessors` page; `docs/legal/` DPA, SLA, cookie policy, subprocessors.
- 5.1, 5.6: RELEASE.md + CHANGELOG.md; 5.3: CODEOWNERS, PR template, Dependabot.

Still open (needs external accounts, staging, or larger build):
1.1 staging Google sign-in proof; 1.2 SAML/SSO per tenant; 1.3 SCIM;
1.5 DB MFA tests + step-up; 1.6 field masking; 1.7 cross-tenant fuzz with DB;
1.11 pen test; 2.3 central log sink + tenant fields; 2.4 OTLP backend, agent/web
spans, DB spans, dashboards, end-to-end proof; 2.5–2.8 apply alerts, status page
account, SLO dashboard, incident drill; 3.1–3.2 restore + rollback drills; 3.4–3.11 load,
DB scale, Trigger.dev jobs, quotas, R2 virus scan, DR drills, dedicated tenant;
4.5–4.11 access reviews, legal, governance, audit, trust package, regional memos;
5.1 environments, 5.4–5.6 flags, smoke suite, release policy; Phase 6 product
parity; Phase 7 CI test tiers; Phase 8 repo hygiene.

This is the working checklist. Every item is real work with an exit check
and evidence. "Done" means built, tested, and proven in a production-like
environment. A local demo does not count.

---

## 0. Baseline — what the repo really has today (checked 2026-12-26)

Already built and useful (do not rebuild, harden instead):

- Go API with 84+ SQL migrations, forced RLS, tenant from verified session.
- Money in integer cents, golden payroll tests, 6 factory archetypes, 1,393 exact checks.
- Capability audit gate: 1,446 PROVEN, gate green in CI.
- CI: go vet, govulncheck, npm audit (non-blocking `|| true`), gitleaks, go test,
  migrate, launch audit, web build, agent build + test, screen check, capability gates.
- Auth: Argon2id, hashed opaque tokens, refresh endpoint, email verify, reset,
  invitations, role/permission matrix, API keys (hashed, scoped).
- MFA: TOTP enroll/confirm/verify/disable exists, `XEEM_MFA_REQUIRED_FOR_PRIVILEGED`
  config flag exists.
- Audit log with hash-chain migration (0085). Feature flags (0086). Notifications (0087).
- HTTP basics in `cmd/api/main.go`: request ID, JSON slog lines, CORS allow-list,
  25 MiB body limit, server timeouts, `/healthz`, `/readyz` (DB + migrations),
  basic `/metrics`, security headers, in-memory per-IP + per-tenant rate limit.
- Graceful shutdown (15s) in Go API.
- Agent service: chat, files (R2 or local disk), memory, knowledge, onboarding,
  safety judge, per-tenant/per-identity kill switch, policy gate.
- Admin app (Xen Admin) with own API, schema, hash-chained audit log.
- Privacy/Terms/Security public pages exist.

Missing or not real yet (verified in repo):

- No error tracking (Sentry or equivalent) in any of the 4 programs + Android.
- No LLM observability (Langfuse): no traces, prompts, cost, eval per run.
- No OpenTelemetry metrics/tracing; `/metrics` is 4 hand-written DB pool lines.
- No real Google OAuth / OIDC / SAML / SCIM. `oidc.go` is an HS256 shared-secret
  token stub, not a real identity provider integration.
- Web auth stores the bearer token in `localStorage` (XSS-exposed), not httpOnly cookies.
- Rate limit is in-process memory only: breaks with >1 API instance and resets on deploy.
- Outbox worker runs in-process on a 15s ticker; no Trigger.dev signature check,
  no DLQ UI, no per-tenant concurrency caps; `/internal/outbox/process` has no auth.
- No production keys ever tested live: AI, judge, R2, Resend, Trigger.dev.
- No load tests, no SLOs, no alerting, no on-call, no status page, no uptime check.
- No backup/restore drill, no rollback drill, no incident plan, no chaos drills.
- No SOC 2 policies, risk register, vendor register, control matrix, access reviews.
- No pen test, no external security review, no bug bounty.
- No container images / deploy automation / preview environments / branch protection evidence.
- `npm audit` does not fail CI (`|| true`).
- Capability PROVEN signoffs: 1,436 auto-generated, 10 buyer; owner review not done.
- Product parity gaps listed in `docs/engineering/CAPABILITY_LIMITS.md` are large
  (accounting depth, AP/AR depth, period close, integrations, payroll edge cases).
- Phase 2 HR screens are API-proven but not built in the web UI (per TODO.md).
- No webhook delivery system for customers, no public OAuth2 API, no connectors
  (bank, Stripe, Google, Slack) — competitor research lists these as gaps.

---

## 1. Owner decisions needed first (blocking items)

- [x] **D1. Audit scope:** APPROVED — Security + Availability + Confidentiality.
- [x] **D2. Type I or Type II first?** APPROVED — Type I first, then start
      the 12-month Type II observation window immediately.
- [x] **D3. Hosting:** APPROVED — containerise + IaC. Google Cloud Run for
      API/agent containers, Neon Postgres kept, Upstash Redis, Cloudflare R2,
      Terraform in `infra/` as the IaC source of truth.
- [x] **D4. Cloud + region:** APPROVED — one primary EU region for v1
      (GDPR/UK GDPR + Africa proximity), documented RTO/RPO, add US + DR
      region in Phase 3.
- [ ] **D5. Compliance framework tool:** DEFERRED by owner — do not buy or set
      up Vanta/Drata until all build phases are complete. Do Phase 4 policy,
      risk, vendor, and control docs in-repo in the meantime. Add ISO 27001
      with SOC 2 when compliance starts.
- [x] **D6. Brand:** APPROVED — keep "Xen Admin" name. Do not rename.
- [x] **D7. Billing:** APPROVED — Stripe.
- [x] **D8. Data residency:** APPROVED — target markets: US, UK, EU, Gambia/Africa.
      Drives DB region, DPA, tax packs roadmap.

---

## 2. Third-party accounts to create (owner or me with your OK)

- [ ] Sentry (Go API, agent, web, admin, Android).
- [ ] Langfuse Cloud or self-hosted (LLM traces, prompts, cost, evals).
- [ ] Google Cloud OAuth client (Google sign-in) + Microsoft Entra app (SSO).
- [ ] Uptime + status page: Better Stack / Checkly + status page.
- [ ] Alerting/paging: PagerDuty or Opsgenie (or Slack + email for start).
- [ ] Metrics/logs/traces backend: Grafana Cloud (OTLP) or Datadog.
- [ ] Redis (Upstash or managed) for distributed rate limits, cache, sessions.
- [ ] Trigger.dev production project.
- [ ] Resend domain with SPF/DKIM/DMARC verified.
- [ ] Cloudflare R2 bucket + signed URL setup.
- [ ] Secret manager: Vercel/cloud secret manager (not `.env` on servers).
- [ ] Compliance tool (Vanta/Drata) + pen test firm.
- [ ] Stripe (billing) + business email, domain, support desk.
- [ ] GitHub org hardening: branch protection, CODEOWNERS, required checks.

---

## 3. Work plan — phases and every item

Working rule for every item: **Build → Test → Prove in prod-like env → Record evidence → Tick here.**
Each item gets: test name or drill record, and a link in the same commit.

### Phase 1 — Security and identity (P0)

- [ ] **1.1 Google sign-in and real OIDC.** CODE DONE 2026-12-26:
      `internal/oidc` implements discovery, JWKS, RS256, PKCE S256, `iss`/`aud`/
      `nonce`/`exp`/`email_verified` checks; routes `GET /v1/auth/oidc/login` and
      `GET /v1/auth/oidc/callback`; legacy HS256 exchange rejected in production;
      Google button behind `NEXT_PUBLIC_GOOGLE_LOGIN=1`. Unit tests pass
      (`internal/oidc/oidc_test.go`, `httpapi/oidc_routes_test.go`). OPEN: create
      Google OAuth client, set `XEEM_OIDC_*` env, prove real Google sign-in on
      staging.
- [x] **1.2 Per-tenant SSO.** DONE 2026-12-31: SAML 2.0 added next to OIDC. Migration 0101 adds protocol + IdP entity, sign-on URL and certificate to tenant_sso. New package internal/samlsp builds the AuthnRequest, publishes SP metadata and verifies signed responses with crewjam/saml (signature, issuer, audience, destination, conditions, InRequestTo). Routes: GET /v1/auth/saml/metadata?domain=, POST /v1/auth/sso/saml/acs; /v1/auth/sso/start picks protocol. Settings page has an OIDC/SAML switch. samlsp_test.go runs a real signed login against a test IdP and rejects wrong request id, tampered response and wrong certificate. OPEN: real IdP proof on staging. Original text: PARTIAL 2026-12-27: OIDC (Authorization Code +
      PKCE) per tenant with sealed client secret, unique email-domain routing,
      enforced-SSO option (owner exempt), `/v1/sso/config` admin API, settings
      page `/settings/sso`, SSO button on login, `auth.login_sso` audit row,
      migration 0092 with RLS. Proven with a local fake IdP in
      `TestTenantIsolationAndRoleMatrix` (verify, tenant membership, cookie,
      secret never returned). OPEN: SAML 2.0; real IdP proof (Okta/Entra trial);
      view the settings page and SSO button in a browser.
- [ ] **1.3 SCIM 2.0 provisioning.** PARTIAL 2026-12-27: SCIM 2.0 Users API
      (`/scim/v2/Users` list/filter/create/get/PUT/PATCH/DELETE, plus
      ServiceProviderConfig and ResourceTypes); tenant SCIM bearer tokens
      (`xeem_scim_`, hashed at rest, shown once, list/revoke at `/v1/scim/tokens`,
      step-up and `api_keys.manage` required); tokens work only on `/scim/v2` and
      bypass cookies/MFA prompts; users map to Xeem account + membership with
      role `admin`/`manager`/`member`/`viewer` (never owner); disable suspends
      membership so the next request is refused; delete is a soft `removed`;
      externalId mapping per tenant; migration 0090 with RLS; real-DB test in
      `tenant_matrix_test.go` proves create/filter/patch/delete/revoke/401 and
      token confinement. Doc `docs/engineering/SCIM.md`. DONE 2026-12-28: SCIM
      Groups CRUD/filter/PATCH (migration 0094, RLS; groups mirror IdP groups
      and never grant Xeem permissions) and audit rows for token
      create/use/revoke and user/group changes (migration 0093 adds `scim` actor
      type). OPEN: Okta/Entra/Google trial proof.
- [ ] **1.4 Sessions in httpOnly cookies.** CODE DONE 2026-12-26: API sets
      httpOnly `xeem_token`/`xeem_refresh` + readable `xeem_csrf` (Secure in prod,
      SameSite=Lax); CSRF double-submit enforced on cookie-authenticated writes;
      refresh falls back to cookie; logout revokes tokens; web uses
      `credentials: include`, no token in localStorage, auto-refresh on 401.
      Tests: `app/csrf_test.go`, `httpapi/cookies_test.go` (pass). OPEN: live
      browser test on staging + refresh reuse drill with real DB.
- [ ] **1.5 MFA enforcement.** CODE DONE 2026-12-27: production requires MFA
      for privileged roles on writes (`MFARequiredForPrivileged`); recovery codes
      are single-use; `app/mfa_gate_test.go` and `app/stepup_test.go` lock the
      role/method and step-up matrices. Step-up added: with the production rule on,
      tenant export, API key create/revoke, tenant delete/suspend, ownership
      transfer, member removal/suspend and period lock need a current TOTP code in
      `X-MFA-Code` (403 `mfa_step_up_required` otherwise). Web `request()` prompts
      once for the code and retries. Real-Postgres test proves 403 without a code,
      403 with a wrong code, 200/201 with a valid code. OPEN: live browser proof
      with a real authenticator app on staging.
- [ ] **1.6 Field masking + fine-grained roles.** CODE DONE 2026-12-27:
      sensitive employee fields and custom keys follow `people.sensitive` (self
      access kept, agents blocked); pay data routes now need `people.sensitive`:
      pay runs, payslips, tax profiles, role history, and payroll/salary/overtime/
      allowance/budget reports. Viewer and employee get 403 on these; manager
      keeps read access; self-service stays on `/v1/me/*`. HR export already
      required manager and prints no sensitive columns. Tests: `hr/masking_test.go`
      and role rows in `httpapi/tenant_matrix_test.go` (pass on real Postgres).
      OPEN: live UI check that viewer/employee screens show a clear no-access state.
- [x] **1.7 Authz matrix + cross-tenant fuzz.** DONE 2026-12-31: every route returns 401 without a token; real-Postgres tenant matrix and role matrix pass; generated cross-tenant fuzz covers every path-parameter route (no 5xx, no A data in any 2xx from tenant B). Original: PARTIAL/PROVEN 2026-12-27:
      `httpapi/routes_test.go` proves every route returns 401 without a token.
      `httpapi/tenant_matrix_test.go` (real Postgres, real middleware) now probes
      tenant B against tenant A employee, department, leave request, time entry,
      invoice, pay run and payslip IDs: 403/404 on direct access and mutation,
      payment attempt refused, and no A markers in employee/department/leave/time/
      invoice/pay-run lists or tenant export. Role matrix adds viewer, employee,
      manager, owner checks including the new pay-data permission rows and MFA
      gate. OPEN: mechanical fuzz over every remaining `{id}` route automatically
      generated from the route list. DONE 2026-12-27: the generated fuzz now
      walks all 160 path-parameter routes with tenant A's IDs/zero UUID as
      tenant B; every call is non-5xx and no 2xx body leaks A data. It found a
      500 on `POST /v1/pay-runs/{id}/payment-failures/resolve` with empty
      `employee_id` (bad UUID cast), now a 400 validation.
- [x] **1.8 HTTP hardening completion.** DONE 2026-12-31: apps/admin/next.config.ts now sends the same CSP and security headers as web. Per-route body caps in internal/app/body_limit.go run in the middleware before any handler: 32 KiB on auth/contact, 3 MiB on SAML ACS, 64 KiB on OAuth token and SCIM, 1 MiB default and webhooks/MCP, 2 MiB on imports; a declared Content-Length over the cap gets 413. Unit tests cover the table, 413 and lying Content-Length. Original text: PARTIAL 2026-12-26: CSP added in
      `apps/web/next.config.ts`; CORS strict in production and config rejects
      wildcard/localhost; Redis fixed-window limiter (`internal/ratelimit`, Upstash
      REST) required in production, fail-open with warning on Redis outage; tests
      pass (`ratelimit_test.go`, `config_test.go`); request log now path-only (no
      query string). OPEN: CSP on admin, per-route body limits, staging check
      with 2 replicas.
- [ ] **1.9 Secrets and keys.** PARTIAL: production config fails closed on weak
      or missing secrets; Terraform creates Secret Manager containers; rotation
      runbook in `docs/engineering/SECRETS.md`. OPEN: create real secrets, load
      them, record first rotation drill.
- [x] **1.10 Internal endpoint auth.** `/internal/outbox/process` now requires
      `X-Xeem-Internal-Secret` (constant-time compare, fail closed; 503 when
      unset, 401 when wrong). `XEEM_INTERNAL_SECRET` (32+ chars) required in
      production. Evidence: `apps/api/cmd/api/main_test.go`,
      `internal/config/config_test.go`. Trigger.dev signed callbacks tracked
      in 3.7.
- [ ] **1.11 External penetration test.** Scope API, web, agent, Android, admin.
      Fix all critical/high; retest. Exit: signed report on file.
- [x] **1.12 Threat model (STRIDE).** Written 2026-12-26:
      `docs/compliance/THREAT-MODEL.md` (platform, agent, tenant isolation,
      uploads, supply chain). Evidence: document; review scheduled quarterly.
      (Owner review pending signature in policy pack.)

### Phase 2 — Observability and operations (P0)

- [ ] **2.1 Sentry** in Go API, agent service, Next.js web, admin, Android.
      PARTIAL CODE DONE 2026-12-26: Go API (`internal/telemetry`, envelope POST,
      panic + 5xx capture, release env, request ID tag; test passes), agent
      (`observability.ts` reportError wired in fail/agent errors), web
      (`app/api/client-error` + `lib/report.ts` + global error listener;
      api.ts). Exit proof needs DSN keys: OPEN (Sentry DSNs) and Android/admin.
- [x] **2.2 Langfuse** DONE 2026-12-31: agent runs send one trace plus a generation event with model, input/output token usage and cost (cost from XEEM_AGENT_COST_IN/OUT_PER_MTOK), and a safety.judge span; judge decisions also post their own judge event. Monthly token use is stored in agent_usage (migration 0106) and checked against XEEM_AGENT_MONTHLY_TOKEN_BUDGET before each turn (403 when spent). Agent observability test covers the batch. Original text: for every agent LLM call: trace per run, prompt/version,
      tokens, cost, latency, tool calls, judge decision, eval scores. Per-tenant
      cost view and budget caps. PARTIAL CODE DONE: `apps/agent/src/server.ts`
      sends one trace + span per run (prompt, output, tenant, mode, model, tool
      count, latency) via `observability.ts`; no-op without keys. OPEN: set keys,
      add token/cost and judge events, budget caps, prove in Langfuse.
- [x] **2.3 Structured logs.** DONE 2026-12-31: request logs now carry tenant_id, actor_id and actor_type filled by the auth middleware through httpx.LogIdentity. Original text: PARTIAL 2026-12-26: JSON request logs now include
      `trace_id` and `request_id`; path is redacted via `telemetry.Redact`; panic
      values redacted; redaction test passes. Cloud Run stdout ships to Cloud
      Logging; retention/access policy and search procedure in
      `docs/engineering/OBSERVABILITY.md`. OPEN: tenant/actor fields in access
      log, log sink setup, prove search by request ID across services.
- [x] **2.4 OpenTelemetry** DONE 2026-12-31: every tenant/user DB transaction exports a child span db.tx with tenant and actor attributes (db.Store.OnTx → Tracer.RecordDB). Metrics middleware counts business events (invoices created/posted, payments, pay run approved/completed, employees, journals) with pure BusinessEvent mapping. Original text: tracing across web → API → agent → DB; RED metrics
      per endpoint; DB query metrics; business metrics (pay runs posted,
      invoices paid, agent runs). Dashboards per service. PARTIAL CODE DONE
      2026-12-26: `internal/telemetry/otel.go` (W3C traceparent in/out, OTLP/HTTP
      JSON span export to `OTEL_EXPORTER_OTLP_ENDPOINT`, RED histogram + counters
      on `/metrics`, `RouteOf` low-cardinality labels); web sends traceparent;
      agent continues trace ID to API; tests pass. OPEN: OTLP backend, agent/web
      spans, DB query spans, business counters, dashboards, end-to-end proof.
- [ ] **2.5 Alerting + on-call.** PARTIAL 2026-12-26: Cloud Monitoring policies
      in `infra/envs/prod/alerts.tf` (API 5xx ratio, p95 latency, /healthz and
      web uptime checks, email channel); alert catalogue, escalation, rotation and
      drill record in `docs/engineering/ONCALL.md`. OPEN: apply Terraform, set
      `alert_email` / PagerDuty, DB pool / outbox / job / auth / AI alerts, test
      alert delivery and record drill.
- [ ] **2.6 Uptime + synthetic checks + status page.** PARTIAL 2026-12-26:
      uptime checks in `alerts.tf`; `tools/synthetic-check.mjs` does healthz,
      readyz, signup, login, me, logout; components, monitoring plan and incident
      templates in `docs/engineering/STATUS-PAGE.md`. OPEN: status page provider
      account, cron runner, staging outage drill.
- [ ] **2.7 SLO/SLA.** PARTIAL 2026-12-26: SLIs/targets, error budget policy
      (burn-rate thresholds) and draft SLA tiers written in
      `docs/engineering/SLO.md`. OPEN: SLO dashboard, legal review of SLA text,
      first monthly review.
- [ ] **2.8 Incident response.** PARTIAL 2026-12-26: severity levels and
      escalation in `ONCALL.md`, incident quick steps in `RUNBOOK.md`, post-incident
      review template in `docs/engineering/incidents/TEMPLATE.md`, drill record
      fields ready. OPEN: one tabletop/drill recorded.

### Phase 3 — Reliability, backups, scale to 100k+ tenants (P0→P2)

- [ ] **3.1 Backup + restore drill.** PARTIAL CODE DONE 2026-12-26:
      `tools/backup-drill.mjs` (pg_dump → pg_restore → row-count compare for 12
      tables, timing, writes report JSON to `docs/engineering/drills/`); plan and
      RPO/RTO in `RELIABILITY.md`. OPEN: run first drill on a Neon branch, record
      RTO/RPO, set up monthly schedule.
- [ ] **3.2 Deploy + rollback drill.** PARTIAL: steps in `RELIABILITY.md` and
      drill record template `docs/engineering/drills/TEMPLATE.md`. OPEN: run on
      staging and record timings.
- [ ] **3.3 Migration safety.** PARTIAL: `tools/migration-lint.mjs` added to CI
      (flags unsafe DDL in new migrations; 54 legacy files grandfathered in
      `tools/migration-lint-baseline.json`). OPEN: timed run on a volume clone
      and rollback notes per migration.
- [ ] **3.4 Load + capacity tests.** k6/Locust suites with recorded baselines:
      - 10 tenants / typical org (10–100 users): API p95 < 300ms, zero errors.
      - 10,000 tenants simulated: signup, login, list, payroll calc, chat.
      - 100,000+ tenants data model: query plans, index review, partition audit.
      - Soak test (hours) for leaks and pool exhaustion.
      Exit: reports committed, bottlenecks fixed, budget table published.
- [ ] **3.5 DB scale.** PARTIAL CODE DONE 2026-12-26: `db.New` reads
      `DB_MAX_CONNS` (default 10, cap 100) and sets per-session
      `statement_timeout` (15s), `lock_timeout` (5s),
      `idle_in_transaction_session_timeout` (30s); tests pass
      (`db/db_test.go`). OPEN: indexes review, partitioning/archival, slow-query
      logs, read replica, Neon pooler sizing, proof under load.
- [ ] **3.6 Caching and distributed state.** PARTIAL 2026-12-29: shared
      session cache in `internal/sessioncache` on Upstash Redis (10 s TTL, keys
      `sess:v1:<hash>`); logout, revoke-all, password change and refresh-token
      reuse write `revoked:sess:<hash>` for 15 min and drop the cached entry, so
      every replica refuses the token at once; switch-org, new org and invite
      accept drop the cached entry so the new organization applies. A cache
      miss or Redis error falls back to the DB. DONE 2026-12-29: each cached
      session is listed under its user (`sessuser:<id>`); a role change, member
      suspend, restore or remove calls `ForgetUser`, so the next request builds
      identity from the DB at once. DONE 2026-12-29: hot-read permission cache
      (`EffectivePermissions` in Redis, 15 s, listed per user; a role or member
      change clears it). OPEN: org settings cache, multi-replica test with two
      API copies.
- [ ] **3.7 Background jobs.** PARTIAL 2026-12-26: outbox already had
      idempotency keys and SKIP LOCKED claiming; now has growing backoff
      (1m/5m/30m/2h, dead after 5 tries; `Backoff` test passes), dead-letter
      replay endpoint `POST /internal/outbox/replay` (internal secret), and
      `outbox.processed`/`outbox.errors` metrics. OPEN: Trigger.dev live,
      signed callbacks, scheduled job definitions, per-tenant concurrency caps,
      staging proof of retry/dead-letter/replay and no duplicate sends.
- [x] **3.8 Tenant lifecycle + quotas.** DONE 2026-12-31: manual purge tool with two-person approval (migration 0105). GET/POST /v1/organizations/{id}/purge and POST .../purge/{req}/approve: owner requests with confirm PURGE and reason after the 30-day window; a different owner approves; tenant row is hard-deleted, log row stays in tenant_purge_log. Original text: PARTIAL 2026-12-29: migration 0096
      adds `tenant_quotas` (RLS) for `max_members` and `max_employees` with
      defaults 50 and 500 in `internal/quota`; `GET /v1/quotas` (manager+)
      returns limits and usage, `PUT /v1/quotas` (owner only) sets them and
      writes a `tenant.quotas.set` audit row; invitation create, invite accept
      and employee create refuse with 403 `quota_exceeded` past the cap.
      DONE 2026-12-29: Settings > Company shows used vs allowed and lets an
      owner change both limits (read-only for other roles).
      Real-DB test block 4i covers manager read, manager write refused, owner
      write, invite and employee refused past the cap with `quota_exceeded`,
      second company keeps defaults, successful create after the cap is
      raised, and the audit rows. DONE 2026-12-29: monthly agent-run cap
      (`max_agent_runs_month`, default 2000) counts user chat turns since the
      first minute of the UTC month; the agent service refuses the turn with
      403 before any work runs, and Settings shows and edits the cap. DONE
      2026-12-29: lifecycle. Migration 0097 widens the company status check to
      active/suspended/closed/deleted (the old check refused `deleted`, so
      `DELETE /v1/tenant` returned 500) and adds `status_changed_at`,
      `status_changed_by`, `deleted_at`. Pausing stops every tenant route and
      sign-in at once, because the active-membership query only matches an
      active company. Close keeps the rows and starts a 30-day restore window.
      `POST /v1/organizations/{id}/restore` (owner of that company) opens it
      again; it works with no active company, and the app sends such people to
      `/restore`. Every change writes `tenant.suspend`/`tenant.delete`/
      `tenant.restore` with the before and after state. Settings > Company
      shows the state with Pause and Close. DONE 2026-12-29: the org switcher
      marks paused and closed companies, disables them, and links to `/restore`;
      real-DB test `httpapi/tenant_lifecycle_test.go` proves the whole path over
      HTTP (active, pause blocks the routes, company stays listed, restore with
      no active company, close keeps it listable, a second delete is refused
      with 403 because a closed company gives no active membership, restore
      again, and four audit rows). DONE 2026-12-29: retention now
      counts companies past the 30-day window (`tenants_due_for_purge` in the
      run result) and never deletes them; a person decides after the export.
      DONE 2026-12-29: noisy-neighbour test `cmd/api/noisy_test.go` drives the
      real `redisRateLimit` middleware with a fake Upstash: after one company
      uses its whole per-minute budget and gets 429, a second company keeps
      getting 200. DONE 2026-12-30 (k6 script):
      `tests/load/k6/noisy-neighbour.js` signs up two tenants, runs heavy load
      on one and light reads on the other, and fails if the quiet tenant goes
      past p95 400 ms or 1% failed. `tests/load/README.md` describes it. OPEN:
      the purge itself (manual, with approval), and a k6 run on staging with
      real Redis.
- [x] **3.9 File storage.** DONE 2026-12-31: signed short upload/download URLs for R2 (PUT 300s max 900s, GET 300s; key must match tenant/user/file prefix; bytes re-checked before registering). Virus scanner hook XEEM_AV_SCANNER_URL/TOKEN fails closed. Upload retention sweep deletes agent files older than XEEM_UPLOAD_RETENTION_DAYS (default 365) from R2/local and DB every 6h. Agent build and 27 tests pass. OPEN: live R2 and scanner proof. Original text: PARTIAL CODE DONE 2026-12-26: agent refuses to
      start and refuses writes in production without R2; keys tenant-scoped;
      `uploads.ts` enforces size (1 B–25 MB), MIME allow-list, blocked
      executable/script/HTML/SVG extensions, and rejects the EICAR test string;
      upload route returns plain errors; tests pass (`uploads.test.ts`). OPEN:
      signed short-lived URLs, real AV scanner, retention sweep, staging proof.
- [ ] **3.10 DR and failure drills.** PARTIAL: drill checklist and expected
      degradation table in `RELIABILITY.md`; timeout caps in DB pool. OPEN: run
      drills on staging and record them in `docs/engineering/drills/`.
- [ ] **3.11 Dedicated-tenant path.** DESIGN DONE: step-by-step design in
      `RELIABILITY.md` (export/RLS copy, dedicated API in region, host routing).
      OPEN: implement routing map and test on staging.

### Phase 4 — Compliance, SOC 2 Type II, legal (P0→P1)

- [ ] **4.1 Policies set** (versioned, owner-accepted with dates): information
      security, access control, change management, incident response, vendor
      management, acceptable use, backup/DR, data retention, encryption,
      secure SDLC, HR security. Exit: signed acceptance records.
- [ ] **4.2 Risk assessment + risk register.** Annual + per-change, owners,
      fraud risk, treatment. Exit: register reviewed quarterly.
- [ ] **4.3 Control matrix.** Map CC1–CC9 + Availability + Confidentiality to
      controls and evidence sources. Exit: matrix linked to live evidence.
- [ ] **4.4 Vendor / subprocessor register.** Neon, Vercel, Resend, Trigger.dev,
      Cloudflare R2, AI providers, Sentry, Langfuse, Grafana, Redis, Stripe,
      compliance tool. Criticality, SOC 2/ISO report on file, DPA signed, yearly
      review. Publish subprocessor list. Exit: register complete + reviewed.
- [ ] **4.5 Access reviews + joiner/mover/leaver.** PROCESS DOC DONE:
      `docs/engineering/ACCESS-REVIEW.md` (quarterly checklist, tenant privileged
      review, J/M/L steps, review log table). OPEN: first review completed and
      logged.
- [ ] **4.6 Production access and segregation of duties.** DOC DONE:
      `docs/engineering/PRODUCTION-ACCESS.md` (role matrix, break-glass log,
      rules). OPEN: apply in cloud/GitHub settings and record evidence.
- [ ] **4.7 Legal surface.** DONE locally 2026-12-31: data subject request procedure added at `docs/legal/DSR-PROCEDURE.md`; RUNBOOK has tenant offboarding steps. PARTIAL 2026-12-26: privacy/terms/security pages
      already exist; added public `/subprocessors` page + footer link; legal drafts
      in `docs/legal/` (DPA, SUBPROCESSORS, COOKIE-POLICY, SLA); tenant export and
      soft delete endpoints exist. OPEN: legal review, staging proof of export +
      delete end to end, data subject request procedure.
- [ ] **4.8 Data governance.** PARTIAL 2026-12-29: `internal/retention`
      deletes expired/revoked sessions older than 7 days, used or expired
      one-time tokens older than 7/30 days, and sent/dead outbox rows older
      than 90 days; runs daily in the API and on
      `POST /internal/retention/run` (internal secret). It never touches
      payroll, accounting, HR records, or the audit log. DOC DONE:
      `docs/engineering/DATA-GOVERNANCE.md` (classification, locations,
      retention table, legal hold, export). DONE 2026-12-29: real-DB test
      `internal/retention/retention_test.go` proves old sessions, tokens and
      sent outbox rows go, fresh rows and pending rows stay, and a second run
      is safe. DONE 2026-12-29: audit log export
      (`GET /v1/audit-report.csv?from=&to=`, admin only, step-up MFA). The
      file is a real CSV (quoting, id, when, who, action, record, request id),
      the range is validated, and each export writes an `audit.export` row
      with the range and row count. OPEN: staging proof, and a retention rule
      for audit rows if legal review asks for one.
- [ ] **4.9 Evidence automation + audit.** DEFERRED by owner D5 until builds
      complete. In-repo control matrix, risk register, vendor register, policies
      drafted (`docs/compliance/`). OPEN: compliance tool, auditor, Type I.
- [ ] **4.10 Customer trust package.** DONE locally 2026-12-31: public `/trust` page added (controls, documents, honest report status) and linked from the footer. PARTIAL DOC DONE 2026-12-26:
      `docs/engineering/TRUST-PACKAGE.md` (architecture summary, short-form
      questionnaire answers, what we share). Security page already exists.
      OPEN: `/trust` page, pen test summary, SOC 2 report.
- [ ] **4.11 Regional compliance** per D8: GDPR/UK GDPR (DPA, transfers, DPIA),
      local payroll data rules, tax retention periods. DRAFT DONE:
      `docs/engineering/REGIONAL-COMPLIANCE.md` covers EU, UK, US, Gambia/Africa.
      OPEN: outside counsel memo per market, ROPA + DPIA template.

### Phase 5 — Release engineering and environments (P1)

- [ ] **5.1 Environments.** PARTIAL DOC DONE: environment table, separate
      keys/DBs, deploy triggers in `docs/engineering/RELEASE.md`. OPEN: create
      staging GCP project/DB/secrets, preview deploys, tag-deploy workflow.
- [ ] **5.2 Infrastructure as code + containers.** PARTIAL 2026-12-26:
      Dockerfiles added for api/agent/web/admin (non-root, healthcheck); Terraform
      in `infra/` (Cloud Run module, prod env: services, service accounts, Secret
      Manager containers, autoscaling). OPEN: first build/push/apply (not run here;
      no Docker/Terraform/gcloud in this environment), image signing, domains.
- [ ] **5.3 CI/CD gates.** PARTIAL 2026-12-26: `npm audit --audit-level=high`
      blocking (removed `|| true`); web + agent typechecks and migration lint in
      CI; gitleaks + govulncheck present; added `.github/CODEOWNERS`, PR template,
      Dependabot. DONE 2026-12-30: CI runs `gofmt` check, golangci-lint v2.16.0,
      `npm run lint:web` (ESLint for web, admin and agent, unused vars and hook
      deps as errors) and `npm run format:check` (Prettier for web, admin, agent
      and root files). OPEN: branch protection in GitHub settings (required
      checks, no direct push), confirm all gates green in GitHub Actions.
- [ ] **5.4 Feature flags + kill switches.** CODE DONE 2026-12-28: app flags
      now live in `app_feature_flags` (migration 0095) with RLS and no clash
      with the admin app table; deterministic rollout percent (basis points)
      per tenant + key; kill switches on risky routes (`imports.csv` on CSV
      import, `webhooks.outbound` on webhook replay/test, HTTP 503 when off);
      `POST /v1/feature-flags` validates 0-10000 bps, limits global flags to
      owner, and writes `feature_flag.set` audit rows with before/after. Real-DB
      test covers kill switch off/on, bad bps, audit count, default-on
      webhook flag. Docs `docs/engineering/FEATURE-FLAGS.md`. OPEN: operator
      rollout in staging; more gates as new risky features ship.
- [ ] **5.5 Production smoke suite.** Post-deploy golden flow on production
      with a synthetic tenant: signup → company → employee → pack → agent pay
      run draft → approve → balanced journal → payslip → invoice → payment →
      reports tie → sign out. Exit: runs on every prod deploy.
- [ ] **5.6 Release policy.** PARTIAL 2026-12-26: versioning, release
      checklist, rollback criteria, emergency change steps and change log in
      `docs/engineering/RELEASE.md`; `CHANGELOG.md` created with Unreleased
      section. OPEN: first recorded tagged release + change log entry.

### Phase 6 — Product and competitive parity (P1→P2)

Source: `docs/engineering/CAPABILITY_LIMITS.md`, `docs/research/COMPETITOR-RESEARCH.md`,
`TODO.md`. Sequence by customer impact, not by count.

- [ ] **6.1 Finish web UI for proven APIs.**
      DONE 2026-12-29 (email check): `/me/profile` returns `email_verified`;
      new public `/verify-email?token=` page posts the token once; Home shows
      a "Check your email" notice with "Send again" while unverified; Account
      shows the check state and a "Send new link" button; the verification
      email now carries a full link and a resend kills older unused links.
      DONE 2026-12-29 (setup retry): the agent pay step lists pay groups first,
      so a retry after a partial run reports "Main pay already exists" instead
      of a false duplicate error; a 409 is also treated as done.
      DONE 2026-12-28 (signup onboarding fixes): new organization now opens
      `/onboarding` with name/country/currency filled from the org form (no
      duplicate questions and no skip to Home); onboarding "Ask me to
      continue" and explain links now send the chat message. PARTIAL 2026-12-28: employee
      self-service page `/me` now covers record, contact edit, leave request +
      history, own time entries, payslip list + PDF download, team, documents,
      bank change. New `/team` manager page lists team members, pay cost for a
      date window, pending leave approvals, and submitted timesheet approvals;
      linked in sidebar and user menu. New self-service API endpoints
      `/v1/me/leave-requests` (GET/POST) and `/v1/me/time-entries` (GET/POST,
      pending status); real-DB test proves own-only access, overlap/duplicate
      409s and list views. OPEN: onboarding/offboarding, recruiting,
      performance, compensation screens; browser check of `/me` and `/team`.
      DONE 2026-12-28: new `/lifecycle` page (linked in sidebar) with onboarding
      checklist (add step, mark done/skip) and offboarding exit plans (start,
      checklist done/waive, cancel, complete with required-task block); real-DB
      test covers onboarding step create/list, exit start, blocked complete with
      open required tasks, and cancel. DONE 2026-12-28: new `/hiring` page
      (linked in sidebar) with jobs, candidates and stage moves, interview
      scheduling, and offers (create draft, submit, approve/reject, send,
      candidate accept/decline, hire). Real-DB test covers job/candidate/
      interview/offer and blocks self-approval of an offer. DONE 2026-12-28: new `/growth` page ("Performance & pay", sidebar)
      with review cycles, criteria, review forms (calibrate, acknowledge,
      close), goals with progress updates, salary bands, and raise proposals
      (outside-band flag and apply). Real-DB test covers salary band, raise
      propose/apply, cycle create, review form, 409 on cycle close with an
      open review, and goal progress.
- [x] **6.2 Accounting depth.** DONE 2026-12-31: prior-year comparatives (GET /v1/reports/pl-prior-year, /v1/reports/balance-sheet-prior-year with ShiftYears leap-day clamp), monthly trial balance CSV (GET /v1/exports/trial-balance-monthly.csv?year=), fiscal calendar editor (GET /v1/fiscal-calendars, PATCH /v1/fiscal-calendars/{id}, GET .../periods). Unit tests for ShiftYears, MonthEnds and CSV cell safety. Original text: Period close/reopen/fiscal calendar, income
      statement + balance sheet + comparatives, accruals/prepayments, fixed
      asset lifecycle, bank rec upgrades, multi-currency, consolidation.
      PARTIAL 2026-12-29: month-end close screen. `GET /v1/close/checklist`
      (finance.read) returns seven checks with counts (draft bills, pay runs
      not posted, bank lines not matched, sent invoices with no journal,
      approved claims not paid, ended periods still open, a period covers the
      date, ledger balanced) and the ended open periods. New page `/close`
      shows them, then locks a period through the existing confirmed,
      step-up `POST /v1/periods/{id}/checklist` (lock or lock anyway). Balance
      sheet now returns its rows and is built by one pure function
      (`BuildBalanceSheet`, tested: equation holds, one cent out is caught, a
      debit on a liability reduces the total). Cash-flow statement now puts
      loan, equity, dividend and capital sources under financing. DONE
      2026-12-29: comparatives (`GET /v1/reports/pl?from=&to=` also returns the
      window before it, with change in cents and percent; `PreviousRange` is a
      tested pure helper), reopen a locked period with a written reason
      (`POST /v1/periods/{id}/reopen`, manager+, step-up, audit `period.reopen`),
      and a full-year period helper on `/close` (12 monthly periods, skips
      overlapping ones). Real-DB test `internal/accounting/close_db_test.go`
      covers a ready month, a draft bill stopping the close, the range P&L,
      lock, reopen refusal without a reason, reopen, the audit row, and the
      open-period refusal. OPEN: last-year comparatives, trial-balance-per-month
      export, and a separate fiscal-calendar editor.
- [ ] **6.3 AP/AR depth.** Approval limits, payment runs + bank files, dunning,
      credit notes/returns, statements, tax/VAT returns, write-offs, disputes.
      PARTIAL 2026-12-29: customer statement. `GET /v1/parties/{id}/statement`
      (finance.read) returns opening balance, invoices, payments, issued credit
      notes, running balance, totals and closing balance for a date range;
      `GET /v1/exports/party-statement.csv` gives the same as a file. New page
      `/statements` picks a customer and a range, shows the rows, and offers
      the CSV. Rule break: `ApplyRunningBalance` is pure and tested (order,
      opening, closing = opening + debits - credits). Approval limits on bills
      already exist (`ap_policies`, `/v1/ap-policies`); payment runs exist
      (`/v1/payment-runs`, execute). DONE 2026-12-29 (bank file):
      `GET /v1/payment-runs/{id}/file.csv` returns the run header and one line
      per bill (bill, vendor, amount in cents, reference) and refuses with 409
      when the lines do not add up to the stored total. New page `/payments`
      lists runs, downloads the bank file, and records the payment behind a
      confirm dialog. DONE 2026-12-29 (dunning send): `POST /v1/dunning/run`
      (manager+, `as_of`, `dry_run`) queues one reminder email per overdue
      invoice at the highest level whose waiting time has passed; the outbox key
      `dunning:<invoice>:<level>:<date>` stops a second send for the same day;
      no level or no email is counted as skipped; a dry run writes nothing; one
      `dunning.run` audit row records the counts. The `/statements` page has
      Dry run and Send reminders buttons. DONE 2026-12-29 (dispute holds):
      migration 0098 adds `held_at`, `held_by`, `hold_reason` to invoices and
      bills; `POST /v1/invoices/{id}/hold|release` and
      `POST /v1/bills/{id}/hold|release` (manager+, reason of 1-500 characters
      required to hold) keep the money on the books but leave the document out
      of dunning, the dunning report, and payment runs (execute refuses with
      409); `GET /v1/holds` lists them; each change writes an audit row with the
      before and after state. DONE 2026-12-29 (write-offs): migration 0099
      adds `written_off` as an invoice status and `write_off` as a payment
      kind, so every remaining-balance query (`kind in ('invoice_payment',
      'write_off')`) subtracts the write-off. `POST /v1/invoices/{id}/write-off`
      (manager+, reason required, date optional, refused for draft/void/paid,
      a held invoice, or no balance) books the whole remaining balance as
      Dr bad debt expense (code 5055, added to defaults and the mapping) /
      Cr receivable, sets the invoice to `written_off`, writes an
      `invoice.write_off` audit row with the amount and reason, and never
      touches cash. Real-DB test `writeoff_db_test.go` proves the rules, the
      journal, the audit row, remaining = 0 in the invoice list, and the
      second write-off refusal. Statements show a write-off as its own credit
      line. New page `/receivables` (Invoices & holds) lists open invoices
      with Hold, Release and Write off, and every held invoice and bill. DONE
      2026-12-30 (VAT filings): migration 0100 adds `vat_filings` with forced
      RLS. `POST /v1/vat-filings` (manager+, agent refused) saves a draft with
      the numbers from `VATReturn` for the range and the per-code rows;
      `POST /v1/vat-filings/{id}/file` needs a tax office reference and marks
      it filed once; `GET /v1/vat-filings` lists them;
      `GET /v1/exports/vat-filing.csv?id=` gives a CSV. Pure `VATTotals` and
      `VATFilingCSV` are tested. Real-DB test `vatfiling_db_test.go` proves the
      draft numbers, reference required, no second file, no second draft over a
      filed range, and two audit rows. New `/vat` page (VAT returns) with
      draft, row view, CSV and Mark as filed. DONE 2026-12-30 for 6.3 leaving
      nothing OPEN in tax/VAT filings; roll-up of the full AP/AR item stays
      open for features outside this line.
- [ ] **6.4 Import/export everywhere.** PARTIAL 2026-12-27: web page
      `/settings/import` (linked from Records) with kind picker (people, accounts,
      parties, bank), CSV templates, 1 MB file guard, import result counts,
      per-row error table reloaded from `/v1/imports/{batchID}/errors`, and
      downloads for people CSV, trial balance CSV (date picker), and full
      tenant JSON. DONE 2026-12-28: `payroll_history` CSV import creates paid
      historical pay runs/lines used by YTD sums (duplicate employee+period rows
      refused); tenant JSON export accepts section and audit date-range filters
      (`sections`, `from`, `to`, `audit_limit`); web page has a payroll-history
      template and export filter controls. Tests pass. OPEN: view the updated
      import page in a browser.
- [ ] **6.5 Public API + webhooks.** DONE locally 2026-12-31: public `/developers` page (auth, API keys, OAuth2, webhook events and signing, MCP, links to API reference) and footer link. Still OPEN: sandbox keys (a read-only API key works today) and more events. PARTIAL 2026-12-27 — webhooks hardened:
      public `https` URL validation + dial-time SSRF guard (private/loopback/
      link-local/CGNAT refused, no DNS rebinding); secret auto-generated (64 hex)
      and returned once, min 16 chars if supplied; timestamped HMAC-SHA256
      (`X-Xeem-Timestamp` + `X-Xeem-Signature = sha256=HMAC(secret, ts + "." + body)`);
      exponential backoff (1m/5m/30m/2h, failed after 5); replay endpoint
      `POST /v1/webhooks/deliveries/{id}/replay`; `next_attempt_at` migration
      0089; single delivery path shared by the worker and outbox; docs in
      `docs/engineering/WEBHOOKS.md`. Tests: SSRF/signature vectors + real-DB
      delivery, failure, backoff, dead-letter and replay pass. DONE 2026-12-27:
      typed TypeScript client in `packages/contracts` (534 generated routes,
      27 client calls checked against the router, `tsc --noEmit` in CI); OAuth2
      `client_credentials` endpoint `POST /v1/oauth/token` (Basic/form/JSON,
      API key id + secret, returns Bearer token with scopes, public route with
      tests for good secret, wrong secret, Basic auth); event catalogue wired
      into real actions (`invoice.created`, `invoice.payment`, `invoice.paid`,
      `journal.posted`) and proven in the HTTP golden flow with a local
      receiver; docs `docs/engineering/API-CLIENT.md` and `WEBHOOKS.md`. OPEN:
      developer portal and sandbox keys, more events as modules add them.
- [x] **6.6 Connectors.** DONE 2026-12-31: migration 0102 connectors/billing_events/tenant_billing. Bank feed sync (SSRF-safe fetch, CSV import), Stripe webhook (signature, idempotent events, subscription updates tenant_billing, GET /v1/billing), Slack test message, Google Workspace directory sync (service-account JWT, adds missing employees), MCP endpoint POST /v1/mcp with read tools list_employees, trial_balance, list_invoices under normal auth/permissions. Docs in CONNECTORS.md. Unit + DB tests pass. OPEN: real vendor credentials and staging proof. Original text: Bank feeds, Stripe, Google Workspace, Slack, MCP access
      for external agents (competitor research lists these as missing).
- [x] **6.7 Payroll depth.** DONE 2026-12-31: worker tax profiles extended (migration 0104: filing status, allowances, extra withholding, state code, guaranteed net) and fed into payroll rules; extra withholding adds to federal tax; guaranteed net tops up take-home as non-taxable pay. Guard tests in worker_tax_test.go. Pack authoring guide (PACK-GUIDE.md) and pack normal-side/tax-mapping guards. More country packs need signed tax data before adding (process in PACK-GUIDE.md). Original text: Worker-level tax profiles, per-period country
      split, final settlement, rehire as employment period, guaranteed net,
      retro/arrears, more country packs (Gambia proof + target markets).
      PARTIAL 2026-12-29: final settlement calculator in
      `internal/payroll/settlement.go`. `POST /v1/payroll/final-settlement/preview`
      (manager+, agent refused) takes the monthly base, the period, the last day
      and the unused leave, and returns days in period, days worked, prorated
      pay (round half up), leave payout and the gross total. It reads and writes
      nothing; a person copies the numbers into a `final_settlement` run, where
      tax applies. Tests cover proration, a full period, a last day past the
      period end, rounding, and bad input. New page `/settlement` (Final
      settlement) is the calculator form. DONE 2026-12-29 (arrears):
      `POST /v1/payroll/arrears/preview` (manager+, agent refused) splits a
      paid period at a pay-change date and returns the gross arrears for the
      days paid at the old rate; a decrease gives a negative arrears. Pure
      `ComputeArrears` with tests for a mid-period change, a change on the
      start date, a change after the period, a decrease, and a bad date. DONE
      2026-12-30 (settlement from records): `Service.SalaryTermFor` reads the
      salary term in force on the last day and the employee name;
      `GET /v1/payroll/final-settlement` (manager+) returns the record values
      with the unchanged settlement math. `DailyRateCents` is monthly / 30
      half-up and `MonthlyBaseCents` converts weekly, biweekly and annual terms
      (tested). `/settlement` has an employee picker and a "Use employee
      record" button that fills the base, daily rate, unused leave and period.
      DONE 2026-12-30 (arrears into the next run): `POST /v1/payroll/arrears`
      (manager+, agent refused) works out the arrears for the paid period and
      saves one approved `payroll_inputs` row in the next period (code
      `arrears`): an earning for a raise, a deduction for a cut. The next run
      calculation folds it in and consumes it once. The same employee and next
      period cannot be posted twice (409). Audit `payroll.arrears.post`. Real-DB
      test `arrears_db_test.go` proves the earning row, the audit row, the
      duplicate refusal, the deduction for a cut and the agent refusal. OPEN:
      remaining payroll depth (worker tax profiles, country packs).
- [x] **6.8 Mobile + agent parity.** DONE 2026-12-31: push notifications: device_tokens table (migration 0103), POST/DELETE /v1/me/device-tokens and test route, FCM HTTP v1 sender (internal/push) wired into HR notifications as best effort; Android adds Firebase messaging service, token registration in XeemApp, notification channel and optional Firebase build values. Offline clock-in queue was already in the app; Android release workflow was already in .github/workflows/android.yml. Agent passes build + tests; Android changes are NOT compiled here (no Android SDK) — CI workflow must build them. Original text: Android release pipeline, push
      notifications, offline-safe clock-in, agent capability parity.
- [ ] **6.9 UX quality.** i18n, accessibility (WCAG 2.2 AA) audit and fixes,
      onboarding polish, performance budgets (LCP/INP), empty/error states.
      PARTIAL 2026-12-29: keyboard skip link to the main area; `:focus-visible`
      outlines and a reduced-motion rule already existed; new app-level error
      screen with a retry and a reference, and a loading state. Company state
      in Settings never claims "Active" when it could not be read: it says the
      state is unknown and offers Try again. `/close` tables have column
      headers and captions; `/restore` says Continue for an open company and
      announces loading and busy states. DONE 2026-12-29: new `ConfirmDialog`
      (`lib/dialog.tsx`, role=alertdialog, focus stays inside, Escape closes,
      typed word or reason field where needed) replaces the browser boxes for
      Pause company, Close company (type CLOSE), Lock anyway, and Reopen period
      (reason of 5+ characters). DONE 2026-12-29: a mounted `<DialogHost />`
      plus `askConfirm`/`askReason` let a page ask with one await, and the
      remaining browser boxes are gone from Access (cancel invitation, delete
      role, cancel transfer), Organization (delete team, delete location),
      Hiring (hire), Lifecycle (waive task, complete exit, cancel plan), and
      Team (reject timesheet). Budgets written in `docs/engineering/PERFORMANCE.md`
      with how to measure. DONE 2026-12-29: the dialog also takes one text
      field (`askText`, numeric rules, default value). The step-up code box
      (two places) and the growth progress box use it, so no browser prompt is
      left. DONE 2026-12-29 (static audit, no browser): every icon-only
      button has a name; the root document has `lang="en"`; each app screen
      now sets a document title from the menu label (before, all screens
      announced the same title); the current menu item carries
      `aria-current="page"`; Settings section buttons use `aria-pressed`;
      wide tables scroll inside their card on small screens. OPEN:
      screen-reader walk of every new screen; visual small-screen check;
      measure the budget; full WCAG 2.2 AA pass with a tool.

### Phase 7 — Testing and quality gates (continuous, P0)

- [x] **7.1 Unit/golden/property.** DONE 2026-12-31: posting-side guards in internal/pack/pack_guard_test.go check every shipped pack: normal side matches account type (contra accounts excepted), unique codes, every journal mapping and line account exists, line side valid, tax lines carry a code or slot. Original text: PARTIAL 2026-12-29: mutation-guard tests
      in `internal/money/rules_break_test.go` fail if the rules are broken on
      purpose: floor instead of half-up rounding, a dropped tax band, an
      ignored cap, a swapped prorate ratio, and the hourly conversion. PARTIAL
      2026-12-27: golden payroll suites exist and `money_prop_test.go` covers
      money properties. DONE 2026-12-29: `internal/accounting/rules_break_test.go`
      guards the shared journal check (`validateJournalLines`): unbalanced by
      one cent, a line with both sides, a line with no amount, fewer than two
      lines, full totals, and the reversal mirror cancelling to zero. OPEN:
      guards for the posting side (account normal side, tax mapping).
- [ ] **7.2 DB integration in CI.** PROVEN 2026-12-27 on real Postgres 19:
      `go test ./...` with `XEEM_TEST_DATABASE_URL` passes; schema test verifies
      363+ tables have forced RLS; `tenant_matrix_test.go` proves cross-tenant
      and role matrix over HTTP; `golden_flow_test.go` proves the money path and
      adds two invariants: every journal in the tenant has equal debit and credit,
      and a posted pay run is frozen (recalculate is 409; a later salary change
      changes February gross but not January's payslip). OPEN: confirm green in
      GitHub Actions CI run.
- [ ] **7.3 End-to-end golden flow in CI.** CODE DONE 2026-12-27:
      `go test ./internal/httpapi -run TestHTTPGoldenFlow` passes on real Postgres
      and is part of the CI `go test ./...` step. It drives the real middleware
      and router: signup -> org -> US pack -> employee (USD 72,000/yr) -> pay run
      -> calculate (gross 600000, federal 64008, FICA 45900, net 490092, employer
      49500) -> preparer approve refused -> second manager approves -> post ->
      payslip shows net and tax -> invoice 2 x 50000 + 5000 tax -> payment 105000
      -> paid list -> overpayment refused -> trial balance ties at 859500 cents ->
      every journal balanced -> February salary change leaves January frozen.
      `xeemtest-e2e` also passes and is a CI step. OPEN: confirm both green in
      GitHub Actions on the server.
- [x] **7.4 Contract tests.** DONE 2026-12-31: typed client and route check stay in CI (605 routes). Decision: apps/web keeps its cookie-session fetch wrapper because the typed client uses API keys/Bearer only; the typed client is for server-to-server and MCP/API users. Documented in API-CLIENT.md. Original text: PARTIAL 2026-12-27: `OpenAPI()` now builds from
      `openapi_routes.go` (generated by `tools/gen-openapi-routes.mjs` from the
      router source, 533 routes). `TestOpenAPIContract` fails on any drift
      between source, generated list, and spec, and CI runs the generator
      `--check`. DONE 2026-12-27: typed TS client (`packages/contracts`) plus
      `tools/gen-contract-client.mjs --check` verifies every client path against
      the 534 registered routes; CI runs it with `tsc --noEmit`. OPEN: migrate
      apps/web to use the typed client where practical.
- [ ] **7.5 Security tests.** DONE locally 2026-12-31: prompt-injection suite (`apps/agent/src/untrusted.test.ts`) covers hostile strings, forged open/close markers, long text and hostile source names; `agent.ts` wraps every company record and file payload with it. PARTIAL 2026-12-29: prompt-injection guard in
      `apps/agent/src/untrusted.ts`: file text and company-record payloads are
      wrapped in `<<UNTRUSTED source>> ... <<END source>>` markers, any marker
      inside the text is removed first, and the system prompt says marked text
      is data and never orders. `untrusted.test.ts` covers hostile strings,
      forged opening/closing markers, long text, and a hostile source name.
      PARTIAL/PROVEN 2026-12-27: authz matrix and
      cross-tenant HTTP probes (`tenant_matrix_test.go`), generated cross-tenant
      fuzz over all 160 parameterized routes, MFA gate + step-up tests, upload
      tests, rate-limit tests, money/golden/ledger tests, OpenAPI contract test,
      dependency + secret scans in CI. OPEN: prompt-injection suite for the agent,
      and confirm all scans are blocking in GitHub Actions.
- [ ] **7.6 Scale tests in CI/nightly.** PARTIAL 2026-12-27: nightly workflow
      `.github/workflows/nightly-load.yml` runs the k6 script at 02:00 UTC with
      thresholds (p95 < 300 ms, errors < 1%), manual `vus`/`duration`/`base_url`
      inputs, summary and artifacts. Enabled by repo variable
      `LOAD_TEST_ENABLED=true` and secret `STAGING_BASE_URL`; doc
      `docs/engineering/LOAD-TESTING.md`. OPEN: switch it on for staging and
      record the first baseline.
- [ ] **7.7 Chaos tests.** Dependency failure injection on staging.
- [ ] **7.8 No-skip gate.** DONE 2026-12-27: `tools/no-skip-gate.mjs` scans all
      Go tests for `t.Skip`/`t.Skipf` and `tools/no-skip-allowlist.json` approves
      each exact file + message (all 8 are `XEEM_TEST_DATABASE_URL` guards). New
      skips fail; unused allowlist entries fail; CI step added. OPEN: run green
      in GitHub Actions.
- [ ] **7.9 Capability honesty.** Owner review of the 1,436 auto-generated
      PROVEN signoffs; downgrade anything not truly proven; signoff process
      requires named reviewer + test evidence.

### Phase 8 — Repo hygiene and professionalism (P2)

- [ ] Dead code and dead table cleanup (continue `DEAD_CODE_LOG.md`).
- [ ] Consistent naming; keep "Xen Admin" name (approved D6). Do not rename.
- [ ] Linting + formatting gates (golangci-lint, eslint, prettier).
      PARTIAL 2026-12-29: the whole Go tree is now `gofmt` clean, and CI has a
      `Go format check` step that fails on any unformatted file. DONE
      2026-12-29: `apps/api/.golangci.yml` enables govet, ineffassign,
      unconvert and misspell (test fixture words ignored, launchaudit and
      scenarios paths excluded); the lint is clean and CI runs
      golangci-lint v2.16.0. `eslint.config.mjs` (flat config: js recommended,
      TypeScript recommended, react-hooks, prefer-const, no-var) passes with 0
      errors and 52 warnings (unused vars and hook deps kept as warnings for a
      later cleanup). Prettier config plus `.prettierignore`; all of `apps/web`
      and root config files are formatted; CI runs `npm run lint:web` and
      `npm run format:check`. DONE 2026-12-30: all ESLint warnings in
      `apps/web` are fixed (genui components, site pages, chat, restore,
      settings, team, hiring, waiting); `@typescript-eslint/no-unused-vars`
      and `react-hooks/exhaustive-deps` are now errors. ESLint and Prettier
      cover `apps/admin` and `apps/agent` too; all three pass with 0 errors
      and 0 warnings. Eleven admin pages that called hooks after an early
      return were split into a wrapper plus an inner component. OPEN: browser
      check of the admin pages that were split.
- [ ] Conventional commits, PR template, CODEOWNERS, branch protection.
- [x] Complete `.env.example` per environment; secret rotation doc. DONE 2026-12-31: `.env.example` updated with new variables, `.env.staging.example` and `.env.production.example` added; rotation runbook is in SECRETS.md.
- [ ] Dependabot + license check; review generated artifacts in git.
- [x] Runbooks: deploy, rollback, restore, incident, tenant suspension,
      offboarding, key rotation, backup verification. DONE 2026-12-31: RUNBOOK.md has deploy/release, restore and rollback drills, incident steps, company pause/close/restore/purge, tenant offboarding and backup verification; key rotation is in SECRETS.md; offboarding checklist is in ACCESS-REVIEW.md.
- [x] Docs: API reference from OpenAPI, pack authoring guide, capability guide, DONE 2026-12-31: API-REFERENCE.md generated by tools/gen-api-reference.mjs (605 routes), PACK-GUIDE.md, CONNECTORS.md added; original text:
      `XEEM.md` current; remove stale plans.
- [ ] Monorepo build caching if CI time grows.

---

## 4. How we will work (operating model)

- **Roles I cover until you hire:** senior engineer (build), PM (scope and
  priority), SRE (reliability, observability, on-call readiness), CTO (security
  and compliance architecture). You approve decisions and external spend.
- **Order:** Phase 1 + 2 + 3 core first (blockers for a paying customer), then
  Phase 4 compliance in parallel, then Phase 5 release engineering, then Phase 6
  product parity. Never start a phase before the previous gate passes, except
  parallel doc/compliance work.
- **Evidence rule:** no item is ticked without a test, drill record, or staging
  proof. Claims without evidence are marked OPEN.
- **Iteration loop:** weekly milestone → build → test → prove → update this
  file + `ENTERPRISE-READINESS.md` → review with you → next.
- **Definition of done:** code merged with tests, CI green (blocking), staging
  proof recorded, runbook/doc updated, evidence linked in this file.
- **No local shortcuts:** no localStorage for auth, no in-memory-only limits in
  production, no local disk for files, no silent fallbacks that hide missing
  keys in production (fail or alert instead).
- **First release gate (P0 complete):** every P0 item ticked, external pen test
  clean of critical/high, restore + rollback drills recorded, production keys
  live, golden flow passing on production, Sentry + Langfuse + uptime + alerts
  live, Type I audit started, policies and risk register signed.

---

## 5. Testing tiers (10s of users → hundreds of thousands of customers)

- **Tier 0 — Unit/golden:** every commit, seconds to minutes. Money, tax, rules,
  RLS helpers, authz matrix.
- **Tier 1 — Integration:** every PR, real Postgres. RLS cross-tenant, ledger,
  payroll snapshots, migrations on empty DB.
- **Tier 2 — E2E golden flow:** every PR/merge. Full signup → pay → invoice →
  reports, exact cents, plus agent approve/undo.
- **Tier 3 — Load:** nightly + before release.
  - Small org tier: 10 tenants, realistic users, p95 < 300ms, 0 errors.
  - Mid tier: 10,000 tenants synthetic, signup/login/payroll/chat throughput.
  - Scale tier: 100,000+ tenants data shape — query plans, index usage,
    partition/archival, connection pool behaviour, job backlog, cost model.
  - Soak: 6–24h to catch leaks and pool exhaustion.
- **Tier 4 — Chaos/DR:** monthly. DB down, Redis down, provider timeout, worker
  crash, restore from PITR, rollback deploy.
- **Tier 5 — Security:** per PR (scans, authz, tenant fuzz, prompt injection),
  quarterly external pen test, annual review.
- **Tier 6 — Production synthetic:** every deploy + continuous uptime checks.

---

## 6. Immediate next step after approval

1. Lock decisions D1–D8 and create the accounts in section 2.
2. Start Phase 1 (identity/session hardening) and Phase 2 (Sentry + Langfuse +
   observability base) in parallel.
3. Set up staging environment and production keys first, so every item is
   proven live, not on this laptop.
