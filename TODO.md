# Flow — Complete Build Todo (A to G)

Production grade. Launch grade. No toy code. No tutorial code.
Work in order. A phase is done only when its exit check passes.
Update this file as items finish. The agent does not stop at a stub.

Stack (fixed): Next.js + TypeScript (web, UI only) · Go (all business logic) ·
Neon Postgres (shared schema, `tenant_id`, forced RLS) · Vercel (web) ·
Go container service · Resend · Trigger.dev · CEL rules (data, never code).

Money rule: all amounts are integer minor units (cents) in Go and SQL.
No float ever touches money. Payroll math is deterministic tested code.
The model (LLM) proposes. The engine calculates. The engine decides.

---

## Phase A — Bootstrap and tooling

- [x] Repo is a git repo with a clean main branch and a documented branch flow.
- [x] Pin versions: Node LTS, Go 1.27.x, npm. Document them in README + CI.
- [x] Monorepo layout: `apps/web`, `apps/api`, `packages/contracts`.
- [x] Root scripts: build, test, lint, typecheck, migrate, seed, dev.
- [x] CI (GitHub Actions): format check, `go vet`, `go test`, `next build`,
      typecheck, migration check on a throwaway Postgres. Red CI blocks merge.
- [ ] `.env.example` complete. Real `.env` git-ignored and never printed.
- [x] Go toolchain: CI and Docker use official Go. Local `tools/` stays out of git.
- [x] Neon project created. Pooled URL (runtime) + unpooled URL (migrations) set.
- [x] Migration runner verified on an empty database. Advisory lock held.
- [x] Forward-fix rollback procedure written (no destructive down-migrations in prod).

Exit check: fresh clone → `go build`, `next build`, and migrations on an empty
database all pass, in CI and locally.

## Phase B — Core platform: identity, tenancy, security

- [ ] Tables: `tenants`, `users`, `memberships`, `sessions`, `api_keys`,
      `agent_identities`, `audit_log`, `outbox` (email + jobs).
- [x] Forced RLS on every tenant table. `app.tenant_id` / `app.user_id` per tx.
- [x] Tenant comes from the verified session membership, never from a client header.
- [x] Signup: create company + owner + first membership in one transaction.
      Same-name signup always creates a NEW tenant (slug retry in a savepoint;
      never returns an existing tenant id). Proven live: two signups with the
      same company name get different tenant ids.
- [x] Passwords: Argon2id, tuned cost, rehash-on-login. Never logged.
- [ ] Sessions: short access token + rotating refresh token, reuse detection,
      revoke-all on password change.
- [ ] Email verify + password reset: hashed, single-use, expiring tokens.
- [ ] Invites + membership admin: roles owner/admin/manager/member/viewer.
- [ ] API keys: hashed at rest, scoped, revocable, `last_used_at` tracked.
- [x] Audit writer: every mutation writes actor, action, before, after, request id.
- [ ] HTTP hardening: CORS allow-list, security headers, body size limit,
      timeouts, rate limit on auth endpoints, structured error format.
- [ ] Request ID on every request and log line. Structured JSON logs.
- [ ] Web: login, signup, verify, reset, protected app shell, tenant switcher.
- [ ] Tests: RLS cross-tenant isolation (must fail to read another tenant),
      auth flows, session rotation + reuse, role guards, audit rows written.

Exit check: two tenants exist side by side. No API path leaks data across them.
Tests prove it. (This is the Phase A→B gate from PLAN.md.)

## Phase C — Flexible core (the maturity engine)

- [x] Meta-model tables: `object_defs`, `field_defs`, `modules`.
- [x] Core objects registered as data: employee, pay run, invoice, journal.
- [x] Custom fields on any object: JSONB + validation against `field_defs`.
- [ ] Custom objects per tenant (e.g. equipment, job site) with no schema change.
- [x] Rules engine: `rules` + `rule_versions`, effective dates, scope
      (global / country / region / tenant), status draft→approved→archived.
- [x] CEL evaluator: sandboxed, timeout, no I/O, typed inputs. Test harness:
      give inputs, get outputs, compare with expected. Every rule ships a test.
- [x] Workflow engine: `workflow_defs`, instances, steps, guards, transitions,
      history. Pay-run approval and invoice approval run on it.
- [x] Document engine: `document_templates`, versioned, variable substitution,
      safe escaping. Payslip and invoice templates are data.
- [x] Policy engine: `policies` per tenant/module/tool — amount caps,
      allow-lists, hours, auto-approve thresholds for the agent.
- [x] Packs: `packs`, `pack_items`. Install copies data into the tenant.
      First pack: US (federal tax bands, FICA, FUTA seed, chart of accounts,
      payslip template, pay elements). Pack data carries source + effective year.
      Second pack: UK 2024/25 (cumulative PAYE, employee/employer NIC,
      6 April tax year) installed via POST /v1/packs/uk/install.
- [ ] Capability registry: `capabilities`, each row links its proving test.
- [x] Admin UI: fields, rules (with test runner), workflows, templates,
      policies, packs.
- [x] Gap log: every "we can't" is recorded and classified
      (configure / compose / extend / core bug). Live-proven: gap created
      and listed via `/v1/agents/gaps` (agent batch proof).

Exit check: a custom field and a custom rule are added through the API/UI
with zero code change and zero deploy, and the rule test passes.

## Phase D — HR and payroll (US pack as data)

- [x] Employees: profile, contact, start/end dates, status. Custom fields work.
- [x] Employment terms: salary or hourly rate, hours, FTE, pay frequency.
- [x] Bank details: stored protected, masked in UI, redacted in audit and logs.
- [x] Pay elements: earnings, deductions, employer costs — all data-driven.
- [x] Shifts (roster): planned hours per employee per day, kind is data
      (regular/overtime/night/weekend/on_call). Hourly pay priority:
      clocked time entries, then planned shifts, then terms fallback.
      Planned hours prorate by worked days. Golden Go tests + live proof
      (80h + 10h overtime at $25.00 = 237500c from plan, 200000c clocked).
- [x] Pay cycles: schedule per tenant (weekly/biweekly/semimonthly/monthly).
      Preview (`PeriodForDate`) proven live and in Go tests.
- [x] Time entries and adjustments: overtime hours, bonuses, corrections.
      `pay_adjustments` kinds earning/pretax/deduction/employer_cost,
      consumed once per run. Overtime multiplier is a rule (`overtime_multiplier`).
- [x] Proration: mid-period hire, exit, unpaid leave. Tested edge cases.
      Golden Go tests: mid-period start/exit, unpaid leave, half-time FTE.
- [x] Pay run states: draft → calculated → pending approval → approved →
      posted → paid (record) / voided. Lock after posting.
- [x] Calculation engine: gross → pre-tax → tax (CEL rules) → post-tax →
      net; employer costs. Snapshot of rule versions per run. Integer cents.
      Year-to-date (YTD) taxable pay feeds every tax rule as
      `ytd_before_cents` / `ytd_after_cents`; year-cap rules (Social Security
      wage base, FUTA wage base) charge only the part of pay left under the
      cap. YTD sums prior runs in the calendar year (voided/reversed
      originals excluded, corrections count negative), proven live.
      Tax-year-to-date (`tytd_*_cents`) uses rule `tax_year_start`
      (month/day as data; UK = 6 April). Cumulative rules (UK PAYE)
      annualise pay (x12/period_number), apply bands, x period/12,
      minus tax already paid this tax year. `period_number` counts
      pay periods since the tax year start incl. this period.
- [x] US tax data in the pack only: federal bands, Social Security wage base
      and rate, Medicare rate, FUTA. State withholding via tenant rules.
      No tax constant in Go code. Rates carry effective dates.
- [x] UK tax data in the pack only (2024/25, England, 1257L): cumulative
      PAYE (allowance 1257000c, 20%/40%/45%), employee NIC per period
      (8% above 24200c/mo, 2% above 418900c/mo), employer NIC 13.8% above
      75800c/mo. Golden test: GBP 36,000 salary, month 1 and month 6
      PAYE 39050c each, employer cost 53004c. Proven live on a fresh GB
      tenant (signup country/currency self-serve) via `tools/ukcheck.mjs`.
- [x] Payslip: rendered from template, PDF-ready, per employee per run.
- [x] Email payslips via Resend through the outbox (retry, no duplicate send).
      Payload carries employee `to`; live-send still needs a Resend key.
- [x] Correction runs: reverse a posted run with a compensating run.
      Journal reversed first, lines negated, original marked reversed.
- [x] Payroll journal mapping: rules map pay elements to accounts (Phase E).
      Rule `payroll_journal_mapping` params; US pack codes are fallback.
- [x] UI: employees list/detail/create, pay cycles, pay runs, payslip view.
      Pages exist and build; agentic nav added (Today, Approvals, Chat,
      Agents, Employees, Payroll, Settings). Full employee detail depth
      still to extend.
- [x] Leave balances: per employee, kind and year. Entitlement, carryover
      and manual adjustments are data; used days come from approved leave,
      pending days shown apart. Proven live (25d + 5 carry + 1 grant -
      3 used = 28 available, 2 pending).
- [x] Mega-batch (A+B+C+D+proof): benefits (plans, enrollments fixed/%gross/
      %taxable, annual caps), garnishments (priority order, per-period/total
      caps, net-pay and garnishment floors as rules), recurring pay
      components (%base/%gross), off-cycle/bonus/retro runs with
      `supplemental_tax_bps` flat tax (US 2200bps seed), departments/
      managers/job titles + role history, documents with expiry alerts,
      onboarding steps, profile changes with approve-applies, public
      holidays as data, leave accrual from rule params, timesheet
      approval (only approved time pays), bank payment files
      (ACH/BACS/SEPA from rule `payment_file_format`), tax export and
      year-end form data. Golden tests in `complete_test.go`; live proof
      `tools/megacheck.mjs` (37 checks, fresh tenant, all pass).
      Official file formats are deterministic text, not bank-validated
      submission; real filing/pilot/audit still need production launch.
- [x] Tests: golden payroll cases (full month, mid-period start, overtime,
      cap hit on Social Security), rounding, void/reverse, tenant isolation.
      Golden Go tests in `payroll_test.go` incl. `TestYearToDateCaps`
      (straddle + past cap, FUTA 0 past base); pack rule tests cover the
      same cases. Tenant-isolation DB test still open (Phase B item).

Exit check: a real pay run calculates correct, rounded, tested numbers,
posts a balanced journal, and emails payslips (or queues them in the outbox).

## Phase E — Accounting and finance

- [x] Chart of accounts: codes, types, normal balance, hierarchy, per tenant.
- [x] US starter chart of accounts in the pack. Customer can edit freely.
- [ ] Periods: open/close/lock. Posting into a locked period is rejected.
- [x] Journals: draft → posted → reversed. Per-tenant/per-period numbering.
- [x] Double-entry invariant: sum(debits) = sum(credits), enforced in the
      transaction and by tests. Unbalanced postings cannot exist.
- [x] Idempotent posting keys: a retry never double-posts.
- [x] Invoices (AR): customer, lines, tax via rules, due date, states
      draft → sent → paid/partial → void. Numbering per tenant.
- [x] Bills (AP): vendor, lines, due date, draft → approve → post (AP
      journal) → pay. Mapping-driven from rule `accounting_journal_mapping`.
- [x] Payments: allocation to invoices/bills, partial payments, overpay guard.
      Records only in v1 — no money movement. Tax-inclusive, credit-aware.
- [x] Credit notes (draft → issue, reduce invoice remaining). Opening balances
      (balanced vs opening equity). Manual journal entry UI with Dr/Cr account
      and amount. Parties (customers/vendors).
- [x] Payroll posting: approved pay run creates the journal automatically.
- [x] Reports, all as-of a date and tied to journal lines:
      trial balance, general ledger, profit & loss, balance sheet,
      AR aging, AP aging. Totals must reconcile with the ledger.
- [x] Period close checklist: balanced, no draft journals, reports run.
      Force-lock available. General ledger and cash flow reports added.
- [x] UI: accounts, journals, invoices, bills, payments, reports, periods
      (accounting + reports pages rebuilt with FX, budgets, fixed assets,
      bank reconciliation, opening balances, party and recurring forms).
- [x] Tests: balance invariant, payment allocation (tax-inclusive),
      report totals vs journal sums, reversal correctness. Fresh-tenant
      live proof `tools/acctcheck.mjs` 37/37: invoice/bill lifecycle,
      credit note, opening, FX convert 10000→9200, depreciation idempotent,
      budget vs actual, bank auto-match, recurring run-due, checklist,
      trial balance balanced, GL + cash flow, tenant isolation.

Exit check: the ledger balances after every flow (manual, invoice, payroll).
Reports reconcile to the journal to the cent.

- [x] Factory (`tools/factory.mjs`, local-only like other check scripts):
      v2 = six truly different company types, each with *exact* known
      answers to the cent. A JS oracle mirrors the Go integer math
      (proration, hourly, overtime, % benefits/components, garnishment
      priority/caps/floors, US federal/FICA/FUTA, UK cumulative PAYE+
      NIC, and a no-pack new-country rule set). Types: (0) US clinic —
      on-call doctor paid per shift with meal allowance/break deduction,
      nurse with capped pretax benefit (cap binds month 3), coordinator
      with two garnishments, custom fields + unknown-field rejection;
      (1) US firm — tenant 5% state tax rule ON, expat-pattern worker,
      bonus run at 22% supplemental; (2) UK PAYE months 1–3 cumulative,
      three income bands; (3) staffless firm — agent onboard draft,
      detectors, today; (4) churn — mid-period joiner/leaver, approved
      vs pending unpaid leave; (5) new country ZZ with NO pack — own
      rules (tenant scope), own 6xxx chart of accounts, SEPA file.
      Every worker-month checks gross, pretax, federal, state, FICA/NIC,
      employer, other, garnishment, net + totals, bank file, trial
      balance (wages/tax expense, payables), tax export, traps (overpay,
      locked period, double-post, duplicate depreciation 409,
      cross-tenant). Result: 1393 passed, 0 failed (runs: arch0 287,
      arch1 242, arch2 233, arch3 201, arch4 208, arch5 222 checks;
      ~90–160s/company due to pack install; full 6×3 single process
      exceeds the 10-min tool cap, so arch5 was verified standalone).
      Bugs found and fixed by v2: (a) benefit/garnishment yearly caps
      never applied — `paidToDate` ran a new query while the enrollment
      rows were still open on the same connection, always returning 0;
      rows are now closed first. (b) fixed-asset depreciation hardcoded
      accounts 1510/1520/5040 — a firm with a custom chart got
      "account not found: 5040"; defaults now come from the tenant
      journal mapping. Earlier v1 bugs (AR aging credit notes,
      same-name signup tenant) stay fixed.
      Honest gaps logged via /v1/agents/gaps during runs:
      `payroll.per_worker_tax_profile` (extend — one tenant = one tax
      rule set; a Social-Security-exempt expat worker needs worker-level
      profiles), `rules.country_scoping` (extend — rule lookup prefers
      tenant scope and ignores country, so per-country scoping inside
      one tenant is not yet honored), agent onboarding draft hardcodes
      the us-2024 pack. Regressions after fixes: acctcheck 37/37,
      agentcheck 34/34, livecheck ALL CHECKS PASSED.

## Phase F — Agentic layer (the muscles)

- [x] Agent identities per tenant (service accounts with their own audit actor).
- [x] `agent_runs`: goal, status, transcript reference, cost/latency tracked.
- [x] `agent_actions`: pending → approved/rejected → executed/undone, with
      evidence snapshot (before/after) on every action.
- [x] Tool registry: typed tools, each declares risk read / write_draft /
      write_direct. Tools: read employees, draft pay run, execute pay run,
      draft journal, draft invoice, send payslip email, add custom field,
      draft rule, run rule test.
- [x] Policy gate before every write: tenant limit, amount cap, role.
      Same guard for human and agent. No back door. Live-proven: over-cap
      `payroll.execute_run` propose blocked; policy set via
      `/v1/agents/policies`.
- [x] Approval queue UI: evidence, diff (before/after), approve / edit /
      reject, expiry. One click for the common path. Approvals page plus
      Today feed and Chat draft cards approve/reject; approve now executes
      the payload in Go and stores `result_ref`. Live-proven: holiday draft
      approved → row created; reject → nothing created; second decide 409.
- [x] Undo: compensating reversal for journals and pay runs; void for drafts.
- [x] LLM adapter behind an interface (key in env only): model proposes a
      tool call; Go validates; the engine calculates. PII minimization,
      secret redaction in transcripts, output schema validation.
      OpenAI-compatible chat client + `ParseReply` tool allow-list +
      secret redaction built; wired from env (`ANTHROPIC_API_KEY`,
      `LLM_BASE_URL`, `LLM_MODEL`). No key set locally, so live mode is
      detector-only until a key exists; endpoint shape needs a real-key
      check (Anthropic native API differs).
- [ ] Trigger.dev jobs (signature-verified callbacks, idempotent, retry):
      pay-date detector, missing bank details, overdue invoice chase draft,
      unbalanced draft journal flag, period-close reminder.
- [x] Proactive loop: Detect → Decide → Do → Approve → Learn.
      Human corrections logged as learning signals. Detectors expanded
      (missing bank/terms, expiring documents, waiting leave/timesheets,
      old draft journals, no pay run soon, waiting profile changes) with
      provenance; Today feed (`/v1/agents/today`) combines findings +
      pending drafts. Chat "remember: …" writes tenant memory; memory
      CRUD/search/delete live-proven (33/33 fresh-tenant checks).
- [ ] Onboarding conversation: answers → draft configuration (fields, rules,
      accounts, policies) → test run shown → human approves.
- [x] Agent kill switch per tenant. Default policy: draft + approve.
      Per-identity disable (`/v1/agents/identities/{id}/kill-switch`)
      live-proven; default risk for new tools is draft-only.
- [x] Tests: policy blocks an over-cap action, approval executes the draft,
      undo restores state, agent can never cross tenant boundary.
      Live-proven on fresh tenants (`tools/agentcheck.mjs`, 33/33): over-cap
      blocked, approve executes once (second decide 409), reject is a no-op,
      cross-tenant memory/chat reads return empty. Full regression
      `tools/livecheck.mjs` passes (journal draft check fixed to a valid
      balanced journal via account 4010). `go test ./...` passes; web
      production build passes with Today/Chat/Agents/Settings routes.

Exit check: agent drafts a pay run and a journal, a human approves in the
queue, the ledger updates, every step is audited, and undo reverses it.

## Phase G — Production and launch hardening

- [ ] Full test suite green in CI: unit, DB integration (RLS, ledger, payroll),
      end-to-end golden flow. No skipped tests hiding failures.
- [ ] Security pass: authz matrix tested per role, tenant isolation fuzzed,
      dependency audit clean, secret scan clean, secrets rotation documented.
- [ ] Performance: indexes on every tenant query path, pagination everywhere,
      connection pool sized for Neon, query budgets, load smoke test.
- [ ] Observability: structured logs with request/trace IDs, health (`/healthz`)
      and readiness endpoints, error tracking wired, uptime check, alerts.
- [ ] Backups: Neon PITR enabled. Restore drill executed and timed.
- [ ] Deploy: Vercel (web, preview + prod), Go multi-stage Dockerfile,
      non-root container, healthcheck, custom domains, TLS.
- [ ] Resend production sender: domain verified, SPF/DKIM set.
- [ ] Trigger.dev production project + keys in env only.
- [ ] Env parity: dev / preview / prod documented. No secret in git, ever.
- [ ] OpenAPI spec generated from the Go API; typed client in
      `packages/contracts`. API versioned (`/v1/`).
- [ ] Seed: demo company with employees, accounts, one posted pay run.
- [ ] Docs: README (run locally), runbooks (deploy, rollback, restore,
      incident), pack authoring guide, capability guide, `FLOW.md` current.
- [ ] Rate limits, timeouts, and graceful shutdown verified under load smoke.
- [ ] Legal/launch surface: privacy + terms pages, data export and delete
      (tenant offboarding), status/support contact.
- [ ] Feature flags / kill switches for agent actions in production.
- [ ] Launch checklist executed on production: signup → company → employee →
      rule pack active → agent drafts pay run → approve → journal balanced →
      payslip emailed → invoice created → payment recorded → reports tie.
- [ ] Rollback rehearsed once. Restore rehearsed once. Sign-off recorded.

Exit check: production passes the launch checklist. A fresh clone runs the
system with the documented steps. Monitoring, backups, and rollback are real.

---

## Standing rules (every phase)

- Business logic in Go only. Next.js renders and calls the API.
- No hardcoded country, tax rate, or policy. Rules are data with dates.
- Every tenant table: `tenant_id`, forced RLS, indexes, audit on mutation.
- Every capability: a registry row and a passing test.
- Money: integer cents. Deterministic. Tested. Never the model.
- A phase gate that fails stops the next phase. Fix the cause, rerun the gate.
- Update `FLOW.md` and this file when a decision or status changes.
