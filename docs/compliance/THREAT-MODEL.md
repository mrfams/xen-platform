# Flow Threat Model (STRIDE)

Status: v1.0 draft, 2026-12-26. Review each quarter or after architecture
change. Method: STRIDE over the trust boundaries below.

## Assets

1. Tenant financial and payroll data (employee PII, bank details, salaries).
2. Session tokens, refresh tokens, API keys, TOTP secrets.
3. Audit log integrity (hash chain).
4. AI provider keys, R2 keys, database credentials.
5. Platform availability and tenant isolation.

## Trust boundaries

- Browser (untrusted) -> Next.js web -> Go API.
- Go API -> Neon Postgres (RLS, tenant transaction context).
- Go API -> agent service (`/v1/agent/*`), agent -> API (user token).
- Agent -> LLM providers, Langfuse, R2, Trigger.dev.
- Web/API -> Sentry.
- Internal worker -> `POST /internal/outbox/process` (shared secret).

## STRIDE analysis

### Spoofing

- Risk: stolen bearer token from XSS (was in localStorage).
  Control: tokens moved to httpOnly SameSite=Lax cookies; CSRF double-submit
  token required on cookie-authenticated writes; CSP on web.
- Risk: brute-force or credential stuffing on login.
  Control: Argon2id, generic error messages, Redis fixed-window rate limit
  on `/v1/auth/*`, MFA required for privileged roles in production.
- Risk: forged internal worker call.
  Control: `X-Flow-Internal-Secret` constant-time check; empty secret fails
  closed; production requires a 32+ char secret.
- Risk: forged OIDC token (current stub uses shared secret).
  OPEN: replace with real OIDC code+PKCE, JWKS RS256 verification, and
  `iss`/`aud`/`nonce`/`exp` checks (item 1.1).
- Risk: MFA challenge replay. Control: challenge is single-use, revoked on
  use, 10-minute expiry; TOTP secret not enabled until a valid code.
- Risk: refresh token theft. Control: rotation on every refresh; reuse of a
  revoked token revokes the whole session family.

### Tampering

- Risk: cross-tenant writes by passing another tenant ID.
  Control: tenant ID is taken from the verified session only; every tenant
  table has forced RLS; routes scan checks (`TestRouteGateEvidence`).
  OPEN: automated cross-tenant fuzz per route (item 1.7) needs DB test.
- Risk: money manipulation. Control: integer cents, golden payroll tests,
  server-side policy gate and approval flow, hash-chained audit log.
- Risk: CSRF on cookie writes. Control: double-submit `X-CSRF-Token` check
  in middleware; cookie writes without the header fail 403.

### Repudiation

- Control: audit log with hash chain; login, MFA, API keys, tenant
  lifecycle, approvals are logged with actor and tenant.
- OPEN: log export to immutable storage and central log access policy.

### Information disclosure

- Risk: XSS reading tokens. Control: httpOnly cookies; web no longer stores
  tokens in localStorage; CSP in `apps/web/next.config.ts`.
- Risk: PII in logs. Control: request logger logs path only (no query
  string or body); Sentry messages truncated and token-like strings
  redacted in agent reporter.
- Risk: cross-tenant data leak. Control: RLS, service-layer tenant filter,
  file keys scoped per tenant; OPEN: signed short-lived R2 URLs (3.9).
- Risk: error details leak internals. Control: `httpx.WriteError` maps
  unknown errors to generic 500 and logs details server-side.

### Denial of service

- Control: Redis fixed-window limits per IP/auth path and per tenant;
  production refuses to start without Upstash; body limits (25 MiB global,
  1 MiB JSON); server read/write/idle timeouts; in-process rate limit only
  for local development.
- OPEN: per-endpoint budgets, k6 load tests (3.4), abusive-tenant test.

### Elevation of privilege

- Control: permission matrix checked per route; granular permissions;
  role rank checks; MFA for privileged roles; API key scopes gate read vs
  write; internal endpoints guarded by shared secret.
- Risk: privileged role without MFA. Control: middleware rejects writes
  from privileged roles without TOTP in production.
- OPEN: recovery-code count and step-up auth for sensitive actions (1.5
  remaining checks); authz matrix fuzz for wrong role per route (1.7).

## Agent-specific threats

- Prompt injection from uploaded files or tool results: the agent cannot
  bypass server policy; every write goes through the Go API with the user's
  token and permissions; the safety judge can only downgrade to "ask".
- Autonomy risk: modes ask/autonomous/full; confirmation cards; per-tenant
  and per-identity kill switch.
- Data exfiltration through tools: tools only call the Go API within the
  user's tenant and role.
- Model/provider outage: agent fails closed (no-key reply, no writes).

## Supply chain

- Control: pinned Go modules and npm packages, `govulncheck`, `npm audit`
  blocking in CI, `gitleaks` secret scan, image builds from CI only.
- OPEN: image signing, SBOM, Dependabot, license check.

## Open risks to track in the risk register

1. Real OIDC not implemented (1.1) — HIGH for enterprise SSO.
2. Cross-tenant fuzz and DB authz integration tests not in CI (1.7/7.2) —
   HIGH.
3. No external pen test yet (1.11) — HIGH for enterprise sales.
4. No load/soak test evidence (3.4) — MEDIUM.
5. Files on local disk when R2 is unset (dev only) — MEDIUM until 3.9.
6. Compliance tool deferred (D5) — accepted by owner.
