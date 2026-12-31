## 2026-12-31 - Real country, currency, and time-zone lists

- One reference list on the server from ISO 3166-1 countries, active ISO 4217 currencies (with decimal places), and IANA time zones. `GET /v1/reference` serves it.
- Every write that takes a country, currency, or time zone now rejects unknown codes instead of storing free text. This covers organizations, legal entities, locations, parties and CSV import, pay groups, bank accounts, offers, purchase orders, loans, FX rates, permits, holidays, workflow templates, statutory leave, rules, and HR country rules.
- The organization profile and the `MAIN` legal entity now stay in step in both directions. Changing the base currency is blocked after invoices, bills, journals, pay runs, or payments exist.
- Web and Android forms use pickers from the server list (new organization, organization settings, locations, legal entities, bank accounts, hiring offers, onboarding). New organizations must choose a real country, currency, and time zone.

## 2026-12-31 - SAML, connectors, MCP, push, payroll profiles, observability, docs

- Public `/trust` and `/developers` pages, linked in the footer. Data subject request procedure in `docs/legal/DSR-PROCEDURE.md`. RUNBOOK has deploy, backup check, offboarding and two-person purge steps.

- SAML 2.0 single sign-on per company next to OIDC (migration 0101, internal/samlsp, metadata + ACS routes, protocol switch in Settings). Signed responses verified end-to-end with a test identity provider.
- Admin app sends the same CSP and security headers as web. Per-route body caps in the API middleware (413 on oversized Content-Length; 32 KiB auth, 64 KiB OAuth/SCIM, 1 MiB default, 2 MiB imports, 3 MiB SAML ACS).
- Connectors framework (migration 0102): bank feed sync into bank lines, Stripe webhooks with signature checks and idempotent events plus tenant billing state, Slack test message, Google Workspace directory sync. See CONNECTORS.md.
- MCP endpoint POST /v1/mcp with read tools list_employees, trial_balance, list_invoices under normal auth and permissions.
- Push notifications: device token routes, FCM HTTP v1 sender, HR notification hook, Android Firebase messaging service and optional Firebase build values.
- Worker tax profiles extended (migration 0104): filing status, allowances, extra withholding, state code, guaranteed net top-up, with payroll rule variables and tests.
- Pack authoring guide and pack posting guards (normal side, unique codes, mapping targets, line accounts, line sides).
- Prior-year comparatives for P&L and balance sheet, monthly trial balance CSV export, fiscal calendar editor routes.
- Manual purge of a closed company with two-person owner approval (migration 0105).
- Signed short R2 upload/download URLs, virus scanner hook (fail closed), upload retention sweep in the agent service.
- Access logs carry tenant, actor id and actor type; DB transaction spans in OpenTelemetry; business counters for invoices, payments, pay runs, employees and journals.
- Langfuse generation events with token usage and cost, safety judge spans, monthly agent token budget (migration 0106).
- Generated API reference (605 routes), connectors guide, pack guide, staging and production env templates, new env variables in .env.example.

## 2026-12-30 - VAT filings, settlement from records, arrears posting, lint errors

- VAT return filings (migration 0100): `POST /v1/vat-filings` saves a draft
  for a date range from the VAT report, `POST /v1/vat-filings/{id}/file`
  marks it filed with a required tax office reference, `GET /v1/vat-filings`
  lists them, and `GET /v1/exports/vat-filing.csv?id=` gives a CSV. A filed
  return keeps its numbers. One range cannot be filed twice. New `/vat` page.
- Final settlement reads the record: `GET /v1/payroll/final-settlement` takes
  the base pay from the salary term on the last day and the unused PTO from
  the leave balance. `/settlement` has a "Use employee record" button.
- Arrears into the next run: `POST /v1/payroll/arrears` posts the difference
  for a paid period as one approved payroll input in the next period (an
  earning for a raise, a deduction for a cut). The next calculation pays it
  once. A duplicate post is refused; the agent is refused.
- k6 noisy-neighbour script `tests/load/k6/noisy-neighbour.js`: one heavy
  tenant and one quiet tenant; the quiet tenant must stay fast and clean.
- ESLint: every web, admin and agent file is clean. Unused vars and hook
  deps are now errors. Admin and agent are formatted and linted too. Eleven
  admin pages with a conditional hook were split into a wrapper and an inner
  component.

## 2026-12-29 - Write-offs, receivable screen, arrears, lint gates

- Invoice write-off (migration 0099): `POST /v1/invoices/{id}/write-off`
  books the remaining balance as bad debt (5055) against receivable and sets
  the invoice to `written_off`. Every remaining rule subtracts write-offs.
  Reason required; refused for held, draft, paid or void invoices.
- New `/receivables` page: open invoices with Hold, Release and Write off, and
  the list of held invoices and bills.
- New `/settlement` page: final settlement calculator form.
- `POST /v1/payroll/arrears/preview`: gross arrears for a paid period split at
  a pay-change date.
- Noisy-neighbour test: after one company hits its per-minute cap (429), a
  second company still gets 200.
- Lint and format: `.golangci.yml` (govet, ineffassign, unconvert, misspell),
  `eslint.config.mjs`, Prettier config. Web code is formatted. CI runs all
  three. Fixed unused conversions and dead assignments the linters found.

## 2026-12-29 - Payment run bank file, dunning send, dispute holds

- `GET /v1/payment-runs/{id}/file.csv` returns the bank file for a run and
  refuses (409) when the lines do not add up to the run total. New page
  `/payments` lists runs, downloads the file, and records the payment.
- `POST /v1/dunning/run` queues one reminder per overdue invoice at the level
  that applies, with a dry run. The same invoice is never reminded twice on the
  same day. One audit row records the counts.
- Dispute holds (migration 0098) on invoices and bills: hold and release routes,
  a `GET /v1/holds` list, audit rows, and a 409 when a payment run contains a
  held bill. Dunning skips held invoices.
- Final settlement calculator `POST /v1/payroll/final-settlement/preview`: days
  worked, prorated pay, leave payout and gross total. Reads and writes nothing.
- A closed company refuses a second close with 403 (no active membership);
  restore first to close again.
- Migrations 0097 and 0098 leave their indexes out on purpose: migrations run
  in one transaction, so a plain CREATE INDEX would lock the table. RUNBOOK has
  the CONCURRENTLY commands for when a table is large.
- The Go tree is `gofmt` clean and CI checks it. The session cache test fake
  answers SADD, SMEMBERS and EXPIRE, so the suite is green.
- Checked 2026-12-29: `go build ./...`, `go vet ./...`, `go test ./... -count=1`
  with a real Postgres 19 (all pass), web `tsc --noEmit`, contract and route
  checks (576 routes), migration lint, no-skip gate. Not checked: the new web
  pages in a browser.

## 2026-12-29 - Customer statement; purge watch

- New `GET /v1/parties/{id}/statement` and `GET /v1/exports/party-statement.csv`
  (finance.read): opening balance, invoices, payments, issued credit notes,
  running balance, totals, closing balance.
- New page `/statements` with a customer picker, date range, the rows, and a
  CSV download.
- `ApplyRunningBalance` is a pure function with tests for order, opening
  balance, running balances, totals, and the empty case.
- Retention now reports `tenants_due_for_purge` (closed more than 30 days ago)
  and still deletes nothing: a person decides after the export.

## 2026-12-29 - Company state in the switcher; lifecycle test

- The organization switcher shows "paused" or "closed" next to a company,
  disables it, and offers a link to `/restore` when any company is not active.
- New real-database test `httpapi/tenant_lifecycle_test.go`: pause blocks the
  company routes, the company stays listed with its state, an owner restores
  it with no active company, close keeps it listable, a second delete is a
  no-op, and four audit rows are recorded.

## 2026-12-29 - Screen names, aria-current, table scroll

- Each app screen sets the document title from its menu label, so a screen
  reader and the browser tab name the page. Before, every screen had the same
  title.
- The current menu item is marked `aria-current="page"`.
- Wide tables scroll inside their card on a small screen instead of pushing
  the page sideways.

## 2026-12-29 - Text-field dialog; no browser prompts left

- The dialog takes one text field with rules: label, default value, digits
  only, length, and a maximum. `askText` asks for it with one await.
- The step-up authenticator code (normal actions and the audit download) and
  the goal progress box now use it. No `window.prompt` is left in the web app.

## 2026-12-29 - No browser confirm boxes; budgets

- `DialogHost` plus `askConfirm` and `askReason` let a page ask for a
  confirmation or a reason with one await. In-page dialogs now cover cancel
  invitation, delete role, cancel transfer, delete team, delete location, hire,
  waive task, complete exit, cancel plan, and reject timesheet.
- `docs/engineering/PERFORMANCE.md`: budgets for LCP, INP, CLS, route JS, and
  list-route p95, with how to measure and where to record numbers.

## 2026-12-29 - In-page confirm dialogs

- New shared `ConfirmDialog`: alert dialog with a focus trap, Escape to close,
  a typed confirmation word when the action is hard to undo, and a reason box
  when the action needs one.
- Pause company, Close company (type CLOSE), Lock anyway, and Reopen period
  now use it instead of the browser confirm and prompt boxes.

## 2026-12-29 - Accessibility and error states

- Skip link to the main area, for keyboard users.
- New app error screen with Try again, a Home link, and a reference code;
  new loading state.
- Settings > Company says "State not known" with Try again instead of showing
  Active when the state could not be read. The closed message now names the
  last restore day.
- `/close` tables have column headers and captions; `/restore` uses Continue
  for an open company and marks busy and loading states.

## 2026-12-29 - Close: comparatives, reopen, year of periods

- `GET /v1/reports/pl?from=&to=` returns the same-length window before it,
  with the change in cents and percent. Without from/to, the old as-of view is
  unchanged.
- New `POST /v1/periods/{id}/reopen` (manager+, step-up) needs a reason of at
  least 5 characters and writes `period.reopen` with the old status and the
  reason.
- `/close` now shows the period against the one before, lists locked periods
  with Reopen, and can add 12 monthly periods from any start month.
- New tests: previous-window helper, and a real-database test for the close
  checklist, lock, and reopen.

## 2026-12-29 - Month-end close

- New `GET /v1/close/checklist` and page `/close`: seven checks with counts
  (draft bills, pay runs not posted, bank lines not matched, sent invoices
  with no journal, approved claims not paid, ended periods still open, a
  period covers the date, ledger balanced) plus the ended open periods. A
  person locks a period from the same screen, with a confirm step and the
  existing step-up code prompt.
- Balance sheet returns its account rows and a `current_earnings_cents`
  figure; one pure function builds the totals and the balance check.
- Cash-flow statement puts loan, equity, dividend and capital sources under
  financing instead of other.
- New tests for the balance-sheet equation, a one-cent error, and a debit on
  a liability account.

## 2026-12-29 - Company pause, close, and restore

- Fix: `DELETE /v1/tenant` always failed, because it wrote `deleted` and the
  status check allowed only active/suspended/closed. Migration 0097 widens the
  check and adds `status_changed_at`, `status_changed_by`, `deleted_at`.
- Pause stops sign-in and every company route at once. Close keeps the rows
  and starts a 30-day restore window.
- New `POST /v1/organizations/{id}/restore` (owner) and
  `GET /v1/tenant/lifecycle`. A paused or closed company sends its people to
  the new `/restore` page when they sign in.
- `GET /v1/tenants` and `GET /v1/organizations` now return `status`, and keep
  a closed company for 30 days so it can be restored. The org switcher does
  not show the state yet.
- Settings > Company shows the company state with Pause and Close, each with
  an explicit confirm step. Every change is in the audit log.

## 2026-12-29 - Audit export, permission cache, ledger guards

- Audit log export: `GET /v1/audit-report.csv?from=&to=` (admin, step-up).
  Real CSV with quoted fields; each export writes `audit.export` with the
  range and row count. Settings > Audit log has the date range and button.
- Permission reads are cached in Redis for 15 s per person and company. A
  role or membership change clears the cache at once.
- The audit export asks for a fresh authenticator code (step-up MFA).
- New `internal/accounting/rules_break_test.go` guards the shared journal
  check and the reversal mirror.

## 2026-12-29 - Agent cap, cache eviction, rule-break tests

- Monthly agent-run cap: `max_agent_runs_month` on `tenant_quotas` (default
  2000). The agent service counts user turns this UTC month and refuses with
  403 before any work runs; Settings shows and edits the cap.
- Session cache lists each entry under its user. Role change, suspend,
  restore and remove call `ForgetUser`, so the change applies at once on
  every replica instead of after the 10 s cache time.
- New `internal/money/rules_break_test.go`: tests that fail when rounding,
  tax bands, the cap, prorate, or the hourly conversion is broken on purpose.

## 2026-12-29 - Quota screen and tests

- Settings > Company shows people and employee-record usage against the
  limits; an owner can change both limits, other roles see read-only text.
- Real-DB test block 4i: manager read, manager write refused, owner write,
  `quota_exceeded` on invite and employee create past the cap, second company
  keeps defaults, create works after the cap is raised, audit rows counted.
- Real-DB retention test: old sessions, tokens, and sent outbox rows are
  removed; fresh and pending rows stay; a second run is safe.

## 2026-12-29 - Quotas, cleanup job, prompt-injection guard

- Per-company quotas: migration 0096 adds `tenant_quotas`; `GET /v1/quotas`
  (manager+) and `PUT /v1/quotas` (owner, audited). Invite create, invite
  accept and employee create return 403 `quota_exceeded` past the cap.
- Retention job `internal/retention`: removes old sessions, one-time tokens,
  and sent/dead outbox rows. Runs daily and on
  `POST /internal/retention/run` (internal secret).
- Agent prompt-injection guard: file text and company-record payloads are
  wrapped in untrusted markers, marker text inside is removed, and the system
  prompt treats marked text as data only. Tests in `untrusted.test.ts`.
- OpenAPI route list and typed contract client regenerated (562 routes).

## 2026-12-29 - Email check, setup retry, session cache

- Profile now returns `email_verified`; Home and Account show the check state
  with a "Send again" button. New public `/verify-email?token=` page posts the
  token once. Verification email carries a full link, and a resend stops older
  unused links.
- Onboarding pay step checks existing pay groups first, so a retry does not
  fail with a false duplicate error.
- Shared session cache on Redis: session identity is cached for 10 s, and
  logout, revoke-all, password change and refresh reuse revoke the token on
  every replica at once. Redis errors fall back to the database.

## 2026-12-29 - New company start

- Home and chat starters now change for a new company: help with setup and
  first records, not payroll runs or reports.
- Chat welcome says there is no history yet, so Flow will not ask about
  changes from last month.
- Agent prompt: never ask why a number changed when no older one exists;
  always give the next small step.

## 2026-12-28 - Signup onboarding fixes

- New organization creation now opens the setup wizard with company name,
  country, and currency prefilled.
- Onboarding ask links now send the chat message.

## 2026-12-28 - Feature flags and kill switches

- Moved app flags to `app_feature_flags` (migration 0095) with RLS.
- Added rollout percentage evaluation and audit rows for flag changes.
- Added kill switches for CSV import and outbound webhook replay/test.
- Added `docs/engineering/FEATURE-FLAGS.md`.

## 2026-12-28 - Performance and pay screen

- Added `/growth` page with Performance, Goals, and Pay tabs, linked in the
  sidebar.
- Added `hrApi.createBand`, `proposeRaise`, and `applyRaise` client methods.
- Real-DB test covers salary band, raise propose/apply, review cycle and
  form, blocked cycle close, and goal progress.

## 2026-12-28 - Recruiting screen

- Added `/hiring` page with Jobs, Candidates, and Offers tabs, linked in the
  sidebar.
- Added `hrApi.candidateStage` client method; real-DB test covers job,
  candidate stage, interview, offer submit, and separation-of-duties block.

## 2026-12-28 - Onboarding and offboarding screens

- Added `/lifecycle` page with onboarding checklist and offboarding exit
  plans, linked in the sidebar.
- Added `hrApi.onboardingSteps` and `hrApi.setOnboardingStep` client methods;
  real-DB test covers step create/list and exit start/blocked complete/cancel.

## 2026-12-28 - HR self-service and manager screens

- Expanded `/me`: profile contact edit, leave requests and history, own time
  entries, payslip list with PDF download, team list.
- Added `/team`: team list with pay cost, pending leave approvals, submitted
  timesheet approvals.
- Added self-service API endpoints `/v1/me/leave-requests` and
  `/v1/me/time-entries` (GET/POST); routes, client, and tests updated.

## 2026-12-28 - Payroll history import and filtered tenant export

- Added `payroll_history` CSV import kind: creates paid imported pay runs and
  lines that feed YTD sums; refuses duplicate employee+period rows.
- Tenant JSON export accepts `sections`, `from`, `to` (audit date range), and
  `audit_limit` filters; invalid dates/sections return 400.
- Import page adds the payroll-history template and tenant-export filters.

## 2026-12-28 - SCIM Groups and SCIM audit rows

- Added SCIM 2.0 Groups (`/scim/v2/Groups` CRUD, filters, PATCH) with
  migrations 0093/0094 and RLS. Groups mirror IdP groups and do not grant
  Flow permissions.
- Added audit rows for SCIM token create/use/revoke and SCIM user/group
  changes; `audit_log.actor_type` now allows `scim`.
- Docs updated in `docs/engineering/SCIM.md`.

## 2026-12-27 - Per-tenant OIDC SSO

- Added per-tenant OIDC SSO (migration 0092): `tenant_sso` and `sso_domains`
  with RLS; client secrets sealed with `FLOW_FIELD_KEY`.
- Added admin API `GET/PUT /v1/sso/config` (admin, step-up) and public
  `/v1/auth/sso/resolve`, `/v1/auth/sso/start`, `/v1/auth/sso/callback`.
- Callback verifies state, nonce, PKCE, RS256 ID token, and active membership
  in the routed tenant; writes `auth.login_sso`.
- Enforced SSO blocks password sign-in for non-owner members.
- Added `/settings/sso` page and "Sign in with SSO" button; docs in
  `docs/engineering/SSO.md`.

# Changelog

All notable changes to Flow. Format based on Keep a Changelog.
Versions follow semantic versioning. The first production release is pending.

## [Unreleased]

### Added

- Real OIDC sign-in (Authorization Code + PKCE, discovery, JWKS, RS256,
  `iss`/`aud`/`nonce`/`exp`/`email_verified` checks) with `/v1/auth/oidc/login`
  and `/v1/auth/oidc/callback`, and a "Continue with Google" button flag.
- httpOnly session cookies (`flow_token`, `flow_refresh`) with readable
  `flow_csrf` cookie and CSRF double-submit check on writes. Web no longer
  stores tokens in localStorage and refreshes sessions automatically.
- Distributed rate limits backed by Upstash Redis (required in production),
  strict production CORS, web CSP, path-only request logs.
- Sentry error reporting for API, agent, and web (envelope HTTP client, no SDK).
- Langfuse trace per agent run (prompt, output, tools, latency).
- OpenTelemetry tracing: W3C `Traceparent` end to end, OTLP/HTTP JSON export,
  RED metrics and business event counters on `/metrics`.
- Ops docs: observability, SLO and error budget, alert catalogue and on-call,
  status page and incident templates, post-incident review template.
- Cloud Monitoring alert policies and Terraform Cloud Run infrastructure.
- Dockerfiles for API, agent, web, and admin (non-root, health checks).
- DB pool and per-session timeouts (`DB_MAX_CONNS`, statement/lock/idle tx).
- Upload safety checks (size, MIME allow-list, blocked extensions, EICAR) and
  production R2 requirement in the agent.
- Outbox exponential backoff and dead-letter replay endpoint
  (`POST /internal/outbox/replay`, internal secret).
- Real-Postgres HTTP integration test for tenant isolation, role matrix, and
  MFA write gate (`tenant_matrix_test.go`); `flowtest-e2e` now runs in CI.
- Step-up re-verification (`X-MFA-Code` TOTP) for tenant export, API key
  changes, tenant delete/suspend, ownership transfer, member removal/suspend,
  and period lock when `FLOW_MFA_REQUIRED_FOR_PRIVILEGED` is on. The web client
  asks for the code once and retries.
- HTTP golden-flow test with exact cents: payroll run, two-person approval,
  posting, payslip, invoice, payment, trial balance tie, journal balance
  invariant, and frozen posted payslip snapshot.
- Generated cross-tenant fuzz over all 160 path-parameter routes: tenant B
  never gets a 5xx and never sees tenant A data in a 2xx body.
- No-skip gate (`tools/no-skip-gate.mjs` + allowlist): new test skips fail CI.
- OpenAPI document built from all 533 registered routes, with a contract test
  and generator `--check` in CI.
- Webhook hardening: public HTTPS targets only, dial-time SSRF guard, generated
  secret returned once, timestamped HMAC-SHA256 signature, exponential backoff,
  failed state after 5 tries, replay endpoint and `WEBHOOKS.md`.
- Webhook events wired into real actions: `invoice.created`, `invoice.payment`,
  `invoice.paid`, `journal.posted`, proven end-to-end in the HTTP golden flow.
- OAuth2 client-credentials token endpoint `POST /v1/oauth/token` using an API
  key id and secret (Basic auth, form, or JSON). Returns a Bearer token with
  the key's scopes.
- Typed TypeScript client package `packages/contracts` with generated route
  table (534 routes) and a check that every client path exists in the Go router.
- Nightly k6 load workflow (off until enabled with a staging URL) and load
  testing doc.
- Web import/export page at `/settings/import` with CSV templates, per-row
  import errors, and CSV/JSON export downloads.
- SCIM 2.0 Users provisioning (`/scim/v2/Users` create, read, list/filter,
  replace, patch, deactivate, delete) with tenant SCIM bearer tokens managed at
  `/v1/scim/tokens`. Tokens are hashed, shown once, revocable, and limited to
  `/scim/v2`. New migration 0090 adds `scim_tokens` and `scim_users` with RLS.

### Fixed

- Payment-failure resolve with an empty or invalid `employee_id` returned 500;
  it now returns 400 before any database cast.

### Security

- Pay runs, payslips, tax profiles, role history, and payroll/salary/overtime/
  allowance/budget reports now require `people.sensitive`. Viewers and employees
  no longer see organisation-wide pay data; self-service stays on `/v1/me/*`.
- Cross-tenant probes extended to leave requests, time entries, invoices,
  payments, pay runs, and payslips.
- Backup restore drill tool (`tools/backup-drill.mjs`), synthetic check tool,
  k6 load script, migration safety lint in CI.
- Subprocessors public page and legal drafts (DPA, SLA, cookie policy,
  data governance, access reviews, production access, regional compliance,
  trust package), GitHub CODEOWNERS, PR template, Dependabot, release policy.

### Fixed

- Signup and password-reset emails failed against Postgres because the outbox
  insert passed an empty tenant UUID; platform emails now store a null tenant.
- `GET /v1/tenant/export` always returned 500 because it selected a nonexistent
  `rules.name` column; it now exports the real rules columns.
- `feature_flags` and `notifications` now have forced row-level security
  (migration 0088), closing the gap the schema test found.
- Rebuilding a draft or rejected timesheet now uses the current overtime rule
  instead of the first snapshot; the end-to-end reopen test matches the
  pay-run-link guard.
- Employee sensitive fields and sensitive custom keys are now masked by the
  granular `people.sensitive` permission, not only by role rank.
- Removed duplicate `GET /v1/tenant/export` route registration that crashed
  route tests.
- Tenant suspend/delete updates now run in tenant transactions (RLS applied).
- Request logs no longer include query strings; panic and path values pass
  through PII redaction.
- `npm audit --audit-level=high` now fails CI instead of being ignored.

### Security

- Production config fails closed on weak or missing secrets, missing Upstash
  credentials, and wildcard/localhost origins.
- Internal worker endpoint requires `X-Flow-Internal-Secret` (constant-time
  compare, 503 when unset, 401 when wrong).
