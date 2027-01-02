# Xeem — Enterprise Readiness Assessment

Date: 2026-12-26. Owner: platform. Status: living document, update as gaps close.

This file is the map from where Xeem is today to a real company that ships
to thousands or hundreds of thousands of organisations. It is not a feature
list. It covers the things a buyer, an auditor, and a paying customer at
scale will ask about: security, compliance, reliability, operability, and
release discipline. Repo cleanup and polish come after these items are
closed (see "Repo hygiene", last section).

## 1. Where Xeem is today (honest)

Xeem is a multi-tenant ERP (HR, payroll, accounting, agentic layer) with
a strong, tested core. It is not a toy. The evidence:

- 84 SQL migrations, forced RLS on tenant tables, tenant comes from the
  verified session membership, not a client header.
- Money is integer cents end to end. Payroll math is golden-tested.
- 6 factory archetypes, 1,393 exact checks, all green. Archetypes 7-12
  extend org structure, lifecycle, time, payroll completion, accounting,
  and Gambia. Gambia month exact (177/0).
- Capability audit: 1,446 PROVEN, 7 OUT_OF_SCOPE, 0 gaps. Gate passes.
- CI runs go vet, go test, next build, agent build, screen check,
  capability gate, capability audit gate, and the 8-step test platform.
- Three programs (Go API, agent service, web app), no Docker, forward-fix
  migrations only.

What is not yet real or proven:

- No production keys have ever been set. AI replies, judge decisions, R2
  uploads, email send, and Trigger.dev jobs are untested live.
- Phase G (production and launch hardening) is mostly open: backups drill,
  restore drill, SSO/MFA, import/export, OpenAPI, i18n, a11y, etc.
- No external security review, no penetration test, no SOC 2 report.
- No load test, no SLO, no chaos or failure drill.
- No formal policies, no vendor register, no risk register, no runbook
  for incidents beyond the basic ones.

Conclusion: the product core is unusually well tested. The company wrapper
around it (security programme, operations, compliance, release discipline)
is what stands between this repo and a paying customer at scale.

## 2. SOC 2 Type II readiness

Trust Services Criteria in scope for a first audit: Security (required),
Availability, Confidentiality. Privacy and Processing Integrity only when
a customer asks. Type II observation window: 6 months minimum, 12 months
preferred. Many buyers accept Type I first to unblock early deals.

Status key: DONE = built and evidenced. PARTIAL = built, not evidenced or
not consistent. OPEN = not built.

### CC1 — Control environment
- DONE: roles exist (owner/admin/manager/member/viewer), audit writer on
  every mutation, agent kill switch per tenant and per identity.
- PARTIAL: org chart / job descriptions are data, but there is no single
  named security owner documented, no code of conduct, no background-check
  policy, no annual security training.
- OPEN: board/leadership oversight of security on a set schedule; written
  acceptance of policies by every employee with a date.

### CC2 — Communication and information
- DONE: security-relevant config is env-based; secrets never in git
  (`.env` gitignored); error messages are generic on auth failure.
- PARTIAL: customer commitments (privacy, terms, SLA) are not yet written
  as pages. Internal reporting channel for security issues not defined.
- OPEN: security policies published and versioned (information security,
  access, change, incident response, vendor, acceptable use, data retention,
  backup/DR). Today they live in docs/ only.

### CC3 — Risk assessment
- OPEN: no annual risk assessment document, no risk register, no fraud-risk
  consideration, no risk owner per item. This is a pure documentation gap
  but it is the first thing an auditor asks for.

### CC4 — Monitoring activities
- DONE: structured-ish logs exist; capability audit and test platform
  produce evidence artefacts.
- PARTIAL: vulnerability scanning is not wired (no Dependabot/Snyk/Trivy
  in CI). No remediation tracking. No internal control review cadence.
- OPEN: dependency audit clean gate in CI; secret scan in CI; quarterly
  control review with minutes.

### CC5 — Control activities
- DONE: policy gate before every write (tenant limit, amount cap, role);
  same guard for human and agent; maker-checker above thresholds.
- PARTIAL: segregation of duties for production access is not defined
  (who can deploy, who can read the DB, who can rotate keys).
- OPEN: technology controls documented per control; control matrix.

### CC6 — Logical and physical access (the big one)
- DONE: Argon2id passwords, RLS, tenant from session, audit log,
  agent identities, API keys (hashed), role guards.
- PARTIAL: sessions are JWT-based; rotating refresh tokens and reuse
  detection are open (Phase B). MFA is open. SSO (OIDC/SAML) is open.
  Access reviews are not scheduled. Field masking (bank, salary) is open.
  Encryption at rest is handled by Neon (subprocessor) — document it.
  Encryption in transit is TLS via host — document it.
- OPEN: joiner/mover/leaver tickets with evidence; quarterly access review
  with changes recorded; MFA for admin and payroll roles; SSO per tenant;
  SCIM provisioning; scoped API keys with per-scope denial tests;
  background checks per written rule where law allows.

### CC7 — System operations
- DONE: `/healthz` on Go API and agent service; `/v1/agent/config` for
  setup checks.
- PARTIAL: structured JSON logs with request/trace IDs are open. Error
  tracking (Sentry or equivalent) is not wired. Uptime check and alerts
  are not wired. Vulnerability management process is not defined.
- OPEN: readiness endpoint (`/readyz`) separate from liveness; alerting
  with escalation route; incident response plan with severity levels,
  on-call rotation, post-incident review template; patch SLA by severity.

### CC8 — Change management
- DONE: CI pipeline (go vet, go test, next build, agent build, screen
  check, capability gate, audit gate, test platform). Branch protection is
  not visible in repo; assume open. Migrations are forward-fix only.
- PARTIAL: emergency-change record process not defined. Separate
  environments (dev/preview/prod) are documented but not enforced by
  automation. Database migration tested on production-like volume is open.
- OPEN: required review on main, no direct push to production; deployment
  approval gate; rollback rehearsal record; change advisory log.

### CC9 — Risk mitigation (vendors, BCP/DR)
- DONE: vendor list is implicit (Neon, Resend, Trigger.dev, R2, AI
  providers). Vendor criticality not scored.
- PARTIAL: backups via Neon PITR (enabled by Neon default) but restore
  drill not executed or timed. No cyber insurance decision recorded.
- OPEN: vendor register with criticality, their report on file (SOC 2 /
  ISO 27001), yearly review; business continuity plan; disaster recovery
  plan with RTO/RPO per tier; restore drill timed and recorded; tenant
  offboarding (export + delete) end to end.

### Availability (optional, add if customers depend on uptime)
- OPEN: SLO/SLA defined per tier; uptime check external; status page;
  capacity plan; noisy-neighbour controls (per-tenant rate limits, query
  timeouts, job concurrency caps) — not built; autoscaling policy.

### Confidentiality (optional)
- DONE: bank details stored protected, masked in UI, redacted in audit
  and logs (per TODO). RLS.
- PARTIAL: field-level masking for salary by role is open. Data
  classification (public/internal/confidential/restricted) not documented.
- OPEN: data retention rules as data; tenant data export and delete
  proven; encryption key management documented (KMS vs provider-managed).

### Processing integrity (optional, relevant for payroll)
- DONE: double-entry invariant enforced in transaction and tests;
  idempotent posting keys; golden payroll cases; capability audit.
- PARTIAL: period lock / year-end close open; fiscal calendars per entity
  open; reconciliation reports (bank rec exists, but import-count proof
  open).
- OPEN: reconciliation between payroll output and tax remittance report;
  data quality checks on import (per-row error report exists in plan,
  not built).

### Privacy (optional, add if processing personal data under contract)
- OPEN: privacy notice, cookie policy, data processing agreement template,
  subprocessor list, data subject request workflow (export/delete),
  retention schedule, lawful basis documented. GDPR/UK GDPR if EU/UK
  customers. Note: payroll and HR data is special-category-adjacent in
  many jurisdictions; treat as high sensitivity.

## 3. Enterprise scale and reliability

Current architecture: stateless-ish Go API + agent service + Next.js web,
shared Postgres (Neon), RLS. This can scale, but several items are
missing before hundreds of thousands of organisations.

### Data and tenancy
- DONE: forced RLS, tenant from session, 84 migrations, indexes on tenant
  query paths (per TODO standing rules).
- PARTIAL: cross-tenant isolation is proven at API level for some flows
  (acctcheck, agentcheck). No automated fuzz across every endpoint. No
  tenant-level rate limits. No noisy-neighbour test.
- OPEN: automated cross-tenant access tests across every API, job, cache,
  file path; tenant ID in every cache key, queue message, file path; path
  to move one tenant to a dedicated DB/region without rewrite; tenant
  lifecycle (provision, suspend, delete, restore) as an observable
  workflow; per-tenant quotas and back-pressure.

### Performance
- OPEN: no load test at 2-3x expected peak; no query budgets; no slow
  query monitoring; connection pool sizing for Neon documented but not
  measured; no read replica strategy; no caching layer (Redis) decision;
  no pagination audit across all list endpoints.

### Availability and DR
- OPEN: SLO/SLA per tier; uptime check external; status page; backups
  PITR enabled (Neon) but restore drill not executed or timed; RTO/RPO
  documented; chaos/failure drill; graceful shutdown verified under load;
  multi-region decision (single region is acceptable for v1 if documented).

### Background work
- PARTIAL: Trigger.dev wired in plan; jobs run in-process without key.
  Signature-verified callbacks and idempotency are open (Phase F).
- OPEN: pay-date detector, missing bank details, overdue invoice chase,
  unbalanced draft flag, period-close reminder as real jobs; retry and
  dead-letter handling; job concurrency caps per tenant.

### File storage
- PARTIAL: R2 wired; local disk fallback for single host. Multi-host
  requires R2 before launch (documented).
- OPEN: file access control (signed URLs, tenant-scoped paths); virus
  scan on upload; size limits; retention.

### Database operations
- OPEN: migration rehearsal on production-like volume; index review for
  top queries; partitioning strategy for high-volume tables (audit_log,
  agent_runs, outbox) when they grow; archival policy.

## 4. Security architecture review

### Strengths
- Forced RLS, tenant from verified session, Argon2id, audit writer,
  policy gate, agent kill switch, PII minimization in agent transcripts,
  secret redaction, output schema validation, integer money.

### Gaps to close (ordered)
1. Session hardening: rotating refresh tokens, reuse detection,
   revoke-all on password change. (Phase B open.)
2. Email verify + password reset with hashed, single-use, expiring tokens.
   (Phase B open.)
3. Invites + membership admin with role guards and audit.
4. API keys: hashed at rest (done), scoped, revocable, last_used_at
   tracked (partial), per-scope denial tests (open).
5. HTTP hardening: CORS allow-list, security headers (CSP, HSTS, X-Frame,
   X-Content-Type), body size limit, timeouts, rate limit on auth
   endpoints (rate limit exists on auth), structured error format.
   Security headers are set only in xenadmin today, not the main API.
6. Request ID on every request and log line; structured JSON logs.
7. MFA (TOTP) for admin and payroll roles.
8. SSO (OIDC + SAML) per tenant, SCIM provisioning.
9. Fine-grained roles per module + field masking (bank, salary).
10. Dependency audit and secret scan in CI.
11. Threat model document (STRIDE or similar) for the platform.
12. Penetration test by an external firm before launch, and annually.
13. Security headers on the web app (Next.js middleware).
14. CSP for the agent chat (uploads, tool results).

### Agent-specific security
- DONE: policy gate, kill switch, PII minimization, redaction, schema
  validation, LLM behind interface, secrets in env only.
- OPEN: LLM live check with a real key (Anthropic native API differs from
  OpenAI-compatible); judge model wiring; prompt injection defenses
  tested; tool allow-list audit; cost/latency caps per tenant.

## 5. Compliance and data governance

### Data classification
- OPEN: classify data (public, internal, confidential, restricted). HR
  and payroll data is restricted. Define handling rules per class.

### Data rights and lifecycle
- OPEN: full tenant export (CSV/JSON) with same filters as UI; tenant
  delete with cascade and verification; retention rules as data; legal
  hold concept for disputes; backup retention vs deletion (right to be
  forgotten tension with backups — document the approach).

### Subprocessors and vendors
- OPEN: subprocessor list published; vendor register with criticality;
  review of each vendor's SOC 2 / ISO 27001 report; yearly review;
  contract terms (DPA) with each.

### Regional / industry
- OPEN: GDPR/UK GDPR if EU/UK customers (lawful basis, DPA, transfer
  mechanisms). Country-specific payroll data rules (some countries
  require local storage or local filing). Tax data retention periods
  (often 7+ years). Not a blocker for v1 if scope is stated, but must
  be documented.

### Audit evidence
- DONE: audit writer with actor, action, before, after, request id.
- PARTIAL: audit log hash-chaining exists in xenadmin; main API audit
  log immutability not stated. Retention policy not defined.
- OPEN: tamper-evident audit log (hash chain or append-only store);
  export of audit log per tenant; retention period as data.

## 6. Observability and operations

### Logging
- OPEN: structured JSON logs with request ID and trace ID on every line;
  PII redaction in logs; log retention and access policy.

### Metrics and tracing
- OPEN: RED metrics per endpoint (rate, errors, duration); tenant-aware
  metrics; database query metrics; business metrics (pay runs posted,
  invoices paid); distributed tracing (OpenTelemetry) across the three
  programs; dashboards per service.

### Alerting
- OPEN: alert rules with thresholds; escalation route; on-call rotation;
  runbooks linked from alerts; synthetic checks (uptime, signup flow).

### Health and readiness
- PARTIAL: `/healthz` exists. `/readyz` (DB reachable, migrations applied,
  dependencies reachable) is open.

### Incident response
- OPEN: incident severity levels; runbooks (deploy, rollback, restore,
  incident, tenant suspension, offboarding); post-incident review
  template; communication plan (status page, customer notice).

## 7. Deployment and release engineering

### Build and deploy
- PARTIAL: CI builds all three programs. No Dockerfile exists (by
  design — "no Docker"). Deploy is manual (run programs). For scale,
  consider container images with a non-root user and healthcheck, or
  keep the manual model with documented steps. Decision needed.
- OPEN: reproducible build; artifact signing; deployment approval gate;
  blue/green or rolling deploy; environment parity documented
  (dev/preview/prod); config as code for infra.

### Database changes
- DONE: forward-fix migrations; advisory lock in runner.
- OPEN: migration rehearsal on production-like volume; backward-compatible
  migrations (expand/contract) so deploys do not break old code; rollback
  plan per migration.

### Feature flags and kill switches
- PARTIAL: agent kill switch per tenant and per identity. App-level
  feature flags are open. Needed for safe rollout of new features at
  scale.

### Environments
- PARTIAL: dev documented. Preview and prod documented in LAUNCH.md but
  not automated. Need: preview deploys per PR for web; prod deploy on
  tag; secrets per environment in a secret manager (not in CI variables
  only).

## 8. Testing and quality gates

### Current gates (strong)
- go vet, go test, next build, agent build, screen check, capability
  gate, capability audit gate, test platform (8 steps), factory
  archetypes.

### Gaps
- OPEN: DB integration tests in CI against a real Postgres (CI already
  spins Postgres — good, but RLS cross-tenant tests are open).
- OPEN: end-to-end golden flow in CI (signup → company → employee →
  rule pack → agent drafts pay run → approve → journal balanced →
  payslip queued → invoice → payment → reports tie). Today this is
  manual checklist.
- OPEN: contract tests between web and API (OpenAPI + typed client).
- OPEN: performance/load tests with recorded baselines.
- OPEN: chaos/failure tests (DB down, dependency timeout).
- OPEN: mutation testing or property-based tests for money math.
- OPEN: "no skipped tests" gate (today some tests skip by design).

### Coverage honesty
- The capability audit counts 1,446 PROVEN. PROVEN requires real use +
  independent oracle + owner signoff. Most signoffs are auto-generated
  (1,436 auto + 10 buyer). Owner review is still needed before these
  count as real evidence. This is the single biggest honesty gap.

## 9. Repo hygiene and professionalism (after perfecting)

The user asked for this last. It is real work but should not block
launch. Items:

- Remove dead code and drop dead tables (migrations 0082-0084 already
  do this — continue). Run the dead-code log.
- Consistent naming and folder layout; `packages/contracts` for the typed
  client (open).
- Linting: golangci-lint, eslint, prettier, with CI gates. Format check
  in CI (open in Phase A).
- Commit hygiene: conventional commits, PR template, CODEOWNERS, branch
  protection.
- Documentation: API reference from OpenAPI (open), pack authoring guide,
  capability guide, runbooks (partially done).
- Secrets hygiene: `.env.example` complete (open in Phase A); secret scan
  in CI; rotation documented.
- Dependency hygiene: lockfiles committed, Dependabot, license check.
- Remove generated artefacts from git if any slipped in; `.gitignore`
  review.
- Monorepo tooling: consider Turborepo/Nx for build caching if build
  times grow (not needed now).
- Naming: product is "Xeem"; admin app is "Xen Admin"; internal package
  paths say `xenadmin`. Decide on one brand and rename consistently.

## 10. Prioritised roadmap

### P0 — must close before any paying customer (launch blockers)
1. Owner review of the 1,436 auto-signoffs (honesty of PROVEN).
2. Session hardening + email verify + password reset + invites (Phase B).
3. HTTP hardening: security headers, CORS allow-list, body limits,
   timeouts, structured errors, request IDs, JSON logs.
4. MFA for admin and payroll roles.
5. Backup + restore drill timed and recorded (Neon PITR).
6. Deploy + rollback rehearsed once, recorded.
7. Legal surface: privacy + terms pages, data export + delete, status/
   support contact.
8. External penetration test + remediation of critical/high findings.
9. Production keys set and smoke-tested (AI, judge, R2, Resend,
   Trigger.dev) per LAUNCH.md checklist.
10. Capability audit gate green on a clean clone in CI (already green;
    keep it).

### P1 — before enterprise deals (SOC 2 Type II window start)
1. SSO (OIDC + SAML) per tenant, SCIM.
2. Fine-grained roles + field masking.
3. Import wizard (CSV) with per-row errors; export everywhere.
4. Webhooks (signed, retried via outbox).
5. Notifications center.
6. i18n + a11y for self-service portal.
7. OpenAPI spec + typed client (`packages/contracts`).
8. Vendor register + risk register + policy set (CC1-CC3, CC9).
9. Vulnerability scanning + secret scan in CI (CC4).
10. Observability: tracing, metrics, alerting, on-call (CC7).
11. Feature flags / kill switches at app level.
12. Rate limits per tenant + noisy-neighbour controls.

### P2 — scale and maturity
1. Load testing at 2-3x peak + recorded baselines.
2. Multi-region / dedicated-tenant isolation path.
3. Tamper-evident audit log + retention policy.
4. Data classification + retention rules as data.
5. Chaos/failure drills; RTO/RPO documented and tested.
6. Mutation/property tests for money math.
7. Repo hygiene pass (section 9).

## 11. Decisions needed from the owner

1. Audit scope for v1: Security only, or Security + Availability +
   Confidentiality? (Recommend Security + Availability for payroll SaaS.)
2. Type I first or straight to Type II? (Recommend Type I to unblock
   early deals, then start Type II observation period.)
3. Containerise or keep "no Docker"? At scale, container images with
   healthchecks are strongly recommended. Decision affects deploy runbooks.
4. Single region or multi-region for v1? Single region is acceptable if
   RTO/RPO and data residency are documented.
5. Whether HR/payroll data stays in the same DB as accounting or splits
   by module later (affects isolation and compliance).
6. Brand: "Xeem" vs "Xen" for the admin app and internal packages.

## 12. How to use this document

- Every item maps to a TODO.md phase item or a new one. When an item
  closes, tick it here and in TODO.md, and add the evidence (test name,
  drill record, policy doc link) in the same commit.
- Run `npm run check:audit` and the capability gate before claiming any
  capability is PROVEN. Do not claim a control is operating without
  evidence sampled across the observation period.
- Re-review this document quarterly and after any incident.
