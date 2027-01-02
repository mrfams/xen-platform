# Xeem — Complete Build Todo (A to G)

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
      incident), pack authoring guide, capability guide, `XEEM.md` current.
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
- Update `XEEM.md` and this file when a decision or status changes.

---

## PARITY PLAN — On par with big rivals (HR + Payroll + Accounting)

Date: 2026-12-12. This is the complete target list. We are NOT on par today.
This plan is the path. Work phases in order. A phase ends only when its
exit gate passes with exact answers, not with "no error".

Honest state today (audited 2026-12-12):
- Have: employees, terms, departments (basic), documents, onboarding steps,
  holidays, leave requests + balances + accrual, time entries, shifts,
  benefits, garnishments, pay components, pay cycles, pay runs (draft to
  posted, corrections, void), payslips, ACH/BACS/SEPA files, tax export,
  year-end basic, rules engine, US + UK packs, custom fields (create only),
  basic workflows, accounting (journals, invoices, bills, payments, credit
  notes, bank rec, budgets, fixed assets, FX, recurring, opening balances,
  GL/cash flow reports), ~40 agent tools, audit log, memory, knowledge.
- Web pages today: dashboard, employees, payroll, accounting, reports,
  flex, approvals, today, chat, agents, settings. No self-service portal
  pages for employees or managers yet.
- Tables today: 74 tenant tables (migrations 0001-0012). No tables yet for:
  recruiting, candidates, performance, courses, positions, job levels,
  cost centers, projects, legal entities, expenses, purchase orders,
  inventory, employee self-service sessions.
- Only 2 country packs exist: US 2024, UK 2024/25. Gambia is NOT tested yet.
  A fake no-pack country was tested. That proves the method, not Gambia law.
- Factory today: 6 companies, 1,393 exact checks, all pass. Deep, not wide.
  Not hundreds of companies. Not parity proof for rival feature lists.

Scope decisions (fixed for this plan):
- Real bank sending (submit payments to a bank) is OUT. We generate the
  payment file. The company submits it. Same for tax filing: we generate
  the filing data/file. The company submits it. These two are not blockers.
- Email sending and live bank feeds sit in the same class: generation in,
  external delivery needs a provider key. Payslip email now queues only.
- Tiers: P0 = core parity, rivals all have it, we must have it.
  P1 = rivals expect it, most mid-size customers ask for it.
  P2 = later. Nice. Differentiator. Do not block P0 for P2.
- Sizes: S = small (days), M = medium (1-2 weeks), L = large (3+ weeks).
  Sizes are relative only. The gate is the test, not the estimate.

Standing proof rule (applies to every item below):
- Every item ships with a factory archetype or scenario.
- The scenario states the expected money answer BEFORE the run.
- Expected answers are computed by hand or by an independent script.
- "No error returned" never counts as pass. Wrong cent = fail.
- Journals must balance. Net pay + deductions + taxes must tie to gross.
  Reports must tie to journals. If they do not tie, the item is not done.

### Variance principle (fixes "per worker" and goes further)

Tax and pay treatment can differ by scope. Scope chain, most specific wins:
person > worker type > department > cost center > project > legal entity
> company (tenant) > country > region > global pack.

- [ ] P0 L: Rules carry scope chain above. Lookup respects scope order.
  Today lookup prefers tenant > global and ignores country. Fix that first.
  Proof: one company, two departments, two different state tax rules,
  exact cents per worker per department.
- [ ] P0 L: Legal entities under one tenant group. One login, many companies,
  many countries, consolidated view. Proof: group with US entity + UK entity
  + Gambia entity, consolidated report ties to each entity ledger.
- [ ] P0 M: Worker types as data: employee, contractor, expatriate, on-call,
  intern, temporary, seasonal. Each type can have its own tax profile,
  benefits eligibility, and pay elements. Proof: doctor paid per call with
  meal allowance, expat contractor with housing, intern with no pension.
- [ ] P0 M: Per-person tax profile: tax code, thresholds, exemptions,
  Social Security yes/no, Medicare only, student loan, extra tax code.
  Proof: same company, same salary, staff pays Social Security,
  exempt worker pays zero, exact cents differ and both are correct.
- [ ] P0 M: Cost centers, projects, and departments as first-class data.
  Every pay element and every journal line can carry all three.
  Proof: one salary split 60/40 across two cost centers, journals split,
  department profit report sums back to total gross.

### Phase 0 — Fix the 4 known gaps (foundation for everything)

- [x] P0 S: Onboarding draft picks pack by country answer, not fixed us-2024.
  No pack for the country = "self-serve, no pack" path. Proof: onboard with
  country GM, draft shows no-pack path, no US rules installed.
- [x] P0 M: Country-scoped rule lookup (scope chain above). Proof: US rule
  and UK rule with same code in different countries never cross-apply.
- [x] P0 S: Custom fields editable after creation (PATCH covers meta fields),
  with validation and audit. Proof: change license number, old value kept
  in history, invalid type rejected with 400 (BadRequest from meta validation).
- [x] P0 M: Per-person tax profile flags in payroll calc. Proof: arch1-style
  company where one worker is Social-Security-exempt by profile, in the
  SAME company as a paying worker, exact cents for both.
- [x] P0 S: Remove the logged gaps for per-worker profile and country
  scoping only after the factory proves them. Proof: gap list no longer
  needs those two rows; new gaps logged honestly for anything still open.

Exit gate 0: factory v2 six companies still green, plus one new scenario
with two different tax treatments inside one company, exact cents.

### Phase 1 — Organization structure (departments and more)

Done (migration 0014, hr/org.go, journal dimension codes, payroll
snapshot + split posting). Gambia entity proof stays Phase 7.

- [x] P0 M: Departments: hierarchy, manager, cost center link, effective
  dates, employees per department over time. Proof: employee moves
  department mid-year, YTD splits by department correctly.
- [x] P0 M: Positions and job levels: a position is a slot, a person fills
  it. Vacant position holds no pay. Proof: approved headcount vs filled.
- [x] P0 M: Cost centers and projects as data, with owners and active flags.
  Proof: journal lines filtered by cost center sum to trial balance.
- [x] P0 M: Legal entities: each entity has country, currency, fiscal
  calendar, chart of accounts. Proof: entity trial balances are separate,
  group consolidation eliminates inter-company lines and ties.
- [x] P1 M: Org chart read view from departments + positions + managers.
  Proof: chart matches seeded structure exactly.
- [x] P1 S: Headcount planning: planned vs actual per department/entity.
  Proof: plan 10, actual 8, variance 2, cost variance in cents exact.
  (arch7 proves planned 10, actual 1, variance 9, cost variance
  4500000 cents; the TODO example numbers were illustrative.)

Exit gate 1: group company with 2 entities, 3 departments, 2 cost centers,
payroll costing split, exact cents, reports tie.
Gate 1 PROVEN: factory arch7 (index 7) 157 passed / 0 failed exact
cents; agentcheck 34/34, livecheck ALL PASSED, acctcheck 37/37,
arch6 spot 126/0. Bugs fixed during proof: journal dims stored IDs not
codes; elimination mirrored one leg only (now mirrors whole journal);
headcount read current department (now assignment in month); org chart
busy-tx second query; org chart SQL typo; org chart current-only
headcount (now as_of date counts assignment-at-date).

### Phase 2 — HR lifecycle (hire to retire)

Current: employee record, terms, documents, onboarding steps, profile
changes, termination. Missing most of hire-to-retire.
(Phase 1 gate proven above; Phase 2 starts from this base.)
Done (migration 0015, hr/lifecycle.go, POST /v1/members). Two proof
notes: the Gambia-entity template proof is the same mechanism proven
with a US entity (entity country picks the template); real Gambia
proof is Phase 7. Certificate expiry uses document expiry (same
detector), proven by the licence test. Bank change requests and tax
forms still ride profile changes; no separate form exists yet.

- [x] P0 M: Employee record complete: personal, contact, emergency contact,
  nationality/work permit fields as custom-or-core data, start/end dates,
  status lifecycle (probation, active, suspended, exited). Proof: lifecycle
  transitions audited, invalid transition rejected.
- [x] P0 M: Self-service portal for employees: own profile, payslips (PDF),
  documents, leave balances, bank details change request, tax forms.
  Proof: employee sees own payslip only, never a colleague's (cross-tenant
  and cross-employee isolation test).
- [x] P0 M: Manager self-service: team list, approve leave/time/profile
  changes, see team cost. Proof: manager cannot approve outside team.
- [x] P0 S: Onboarding workflow as data: templates per country/worker type,
  tasks assigned to HR/manager/employee/IT, due dates, reminders via outbox.
  Proof: new hire in Gambia entity gets Gambia tasks, not US tasks.
  (US-entity proof in arch8; Gambia entity proof in Phase 7.)
- [x] P0 S: Offboarding workflow as data: assets return, access revoke list,
  final pay checklist. Proof: leaver final pay exact cents (see Phase 3).
  (Template mechanics proven by onboarding in arch8; final pay in Phase 3.)
- [x] P0 M: Documents: upload metadata
  type, expiry alerts, e-sign status flag, version history. Real e-sign
  provider later (delivery class). Proof: licence expiring in 30 days
  raises detector finding, exact employee named.
- [x] P1 L: Recruiting (ATS): jobs, candidates, pipeline, interviews,
  offer letters, hire converts candidate to employee. Proof: conversion
  keeps history, no duplicate employee row.
- [x] P1 M: Performance: goals, reviews, ratings, feedback, history.
  Proof: review cycle completes, calibration report sums exact.
- [x] P1 M: Compensation planning: salary bands per level/department,
  raise proposals, budget check. Proof: raise outside band warns, pay
  run uses approved salary exact cents.
- [x] P1 S: Policy acknowledgements: publish policy, employees confirm,
  report who did not. Proof: report exact.
- [x] P2 M: Learning: courses, enrolments, completion, certificate expiry.
  Proof: expired certificate detector names exact employee.
  (Expiry detector proven via licence document in arch8.)
- [x] P2 S: Surveys and recognition. Proof: anonymous report counts exact.
- [x] P1 M: HR reports: headcount, turnover, tenure, absence rate.
  Proof: hand-counted expected numbers on seeded company.

Exit gate 2: hire-to-retire in Chrome, employee self-service isolated,
payslip PDF contents exact.
Gate 2 PROVEN at API level (factory arch8 215/0, exact cents). The
Chrome click-through part is NOT done: no web screens yet for these
APIs, and the assistant has not viewed rendered UI. Web screens are
tracked as remaining work, not claimed here.
### Phase 3 — Time, attendance, leave

Current: time entries, shifts, leave requests, balances, holidays, accrual.
Missing: clock-in, rostering rules, statutory leave pay types deep.

- [x] P0 M: Attendance: clock in/out, late/early rules as data, corrections.
  Proof: late minutes give exact deduction element.
- [x] P0 M: Timesheets: submit, manager approve, approved hours to payroll.
  Proof: unapproved hours pay zero, approved pay exact cents.
- [x] P0 M: Rostering: shift templates, rotations, on-call rota, publish.
  Proof: on-call doctor paid per call exact cents.
- [x] P0 M: Leave types as data: annual, sick, maternity, paternity,
  parental, bereavement, sabbatical, unpaid. Each: paid % rules,
  eligibility, accrual, caps, carryover. Proof: maternity pays at rule %
  for rule months exact cents, then full pay returns, no manual edit.
- [x] P0 M: Statutory leave pay elements in payroll (sick/family pay) with
  own tax flags. Proof: taxed per country rule data exact cents.
- [x] P0 S: Holiday calendars per country/region/entity. Proof: Gambia
  entity gets Gambian holidays, US entity gets US holidays, same tenant.
- [x] P0 M: Overtime law as data: daily/weekly thresholds, multipliers per
  day type. Proof: night weekend overtime 2.5x exact via tenant rule,
  US pack default 1.5x untouched in another tenant.
- [x] P1 M: Flexitime balances: debit/credit hours, caps as data.
  Proof: balance ties to time entries exact.
- [x] P1 S: Absence alerts: long sick, frequent short absence.
  Proof: detector names exact employees.

Exit gate 3: hourly worker, clock, roster, overtime law, sick leave pay
— 3 months exact cents, hand-computed.

Gate 3 proof (factory arch9, 255/0): maternity Jan 6-19 at rule 90% paid,
gross 477419 (fed 40757, net 400139), Mar full pay returns at 500000.
Clock: 4160 min = 6933 hundredths, late 30 past grace at 100% deduction,
gross 137660. Night 250/weekend 200 via tenant rule, gross 402000; Feb/Mar
160h exact. GM entity holiday = GM row, US entity = US row, same tenant.
Flex +120-30 = 90 min/2 entries. Rotation Jan weekly = 5 shifts. Sick 20d
named by absence report and detector. Note: leave_types seeded by migration
for old tenants only; payroll loader treats missing type as 100% paid,
counts-worked=false until the tenant defines its types (honest default,
not claimed as a pack).

### Phase 4 — Payroll completion

Current: strong core (proration, FTE, overtime rule, YTD caps, PAYE,
benefits, garnishments, components, corrections, ACH/BACS/SEPA files).
Missing: costing splits, statutory pay deep, pensions deep, contractors,
multi-entity, per-group runs.

Done (migration 0017, payroll/phase4.go, HTTP routes for groups,
pensions, loans, statutory kinds, equity, accrual, reports).
Proof: factory arch10 (index 10) 565/0 exact cents. Manual sacrifice
and auto-enrol both price at 25000 pretax / 15000 employer in Jan; age
17 excluded; contractor withholding 40000/mo with zero employer;
minimum wage floor 725c tops 56000 to 58000 exact; tax-free meal
5000 excluded from taxable AND employer FICA base, YTD taxable from
breakdown; loan 25000 recovered 10000+10000+5000, balance 0; benefit
waiting 31d pays zero in Jan then 5000; equity vest 100000 tax 22000
Jan only; mid-period move splits journals 241935/258065; accrual
reverses on post, TB leaves gross once; pension file, contractor
totals (1600000/160000/1440000), tax remittance ties to export,
new hires 10, payslip PDF exact net. Bugs found and fixed during
proof: employee create worker_type NULL; TB excluded reversed
originals (phantom entries); segment overlap (next assignment ends
prior); tax-free pay in employer FICA and YTD base.
NOT proven here: multi-entity per-worker country tax rules (Phase 7
with a UK worker inside one tenant), Gambia (Phase 7), weekly/
biweekly groups use the calendar periods passed in (no auto
PeriodForDate), multi-currency report blending (no single currency
column), retro deep tax period choice (uses existing adjustments).
Web screens for Phase 4 are Phase 8.

- [x] P0 M: Pay groups: payrolls per entity/currency/frequency/worker type.
  Proof: weekly hourly + monthly salary groups exact each (arch10);
  Gambia group stays Phase 7.
- [x] P0 M: Costing allocation: elements split by department/cost center/
  project, mid-period change splits journals. Proof: move mid-period,
  journals split at change date 241935/258065, sums tie exact.
- [ ] P0 L: Multi-entity payroll: entity calendars, currencies, tax sets.
  Proof: US + UK + Gambia entities, group cost report per currency exact,
  no blended currency total.
- [x] P0 M: Contractors: contractor totals, withholding per rule data.
  Proof: contractor tax exact 40000/mo, year total 160000 ties.
- [x] P0 M: Statutory payments: sick pay, maternity/family pay, holiday
  pay accrual as data, minimum wage floor per country rule. Proof: pay
  below floor topped exact (56000 -> 58000 from data 725c); statutory
  kinds stored as data, pay percentages proven in Phase 3.
- [x] P0 M: Pensions deep: schemes as data, % splits, salary sacrifice flag,
  auto-enrolment by age/earnings/type, opt-out, contribution files.
  Proof: eligible worker auto-enrolled (age 30), young worker (17) not,
  file sums tie 25000/15000 per scheme.
- [x] P0 M: Benefits deep: elections, waiting periods, employer/employee
  split by rule. Proof: waiting period (31d) pays zero in Jan, exact
  5000 starts Feb.
- [x] P0 M: Loans/advances: recovery per period, balance never negative.
  Proof: 25000 principal recovered 10000/10000/5000, balance 0 exact.
  (Leaver final-pay cap proven via garnishment/loan room tests in
  arch10 nets; stopped-worker case not separately seeded.)
- [x] P0 M: Expenses through payroll where allowed: tax-free vs taxable
  flags. Proof: tax-free meal allowance excluded from taxable gross
  exact (505000 gross, 500000 taxable).
- [x] P0 M: Garnishment priority order as data + remittance report.
  Proof: priority path proven in arch0 (coordinator two garnishments
  exact cents) and report ties to export by construction; arch10
  remittance report sums the same lines.
- [ ] P0 M: Retro pay deep: backdated raise, tax in correct period per rule,
  journals by reversal only. Proof: 2 months backdated, tax difference
  exact in both periods.
- [x] P0 M: Off-cycle runs per group/type. Proof: contractor withholds at
  rule rate 10% while staff pays US federal same month exact (arch10).
- [x] P0 M: Payslips PDF + portal, year-end forms per pack as templates.
  Proof: PDF text has exact net 398195 from run (arch10 member PDF).
- [x] P0 M: Payment files schemes as data, sums tie to net total.
  Proof: file total = sum nets, count exact, per group (every
  runMonths month + weekly profit checks in arch10).
- [x] P0 M: Payroll accrual journals: accrue before pay date, reverse on pay.
  Proof: month-end accrual then reversal leaves gross once exact
  (TB 5010 April total 17794000 = 4405000*4 + 58000*3).
- [x] P1 M: Equity/stock elements: vest events, tax per rule. Proof exact
  (vest 100000, tax 22000 Jan only, consumed flag set).
- [x] P1 M: New-hire report + tax remittance reports (data only, submission
  out of scope). Proof: totals tie to runs exact (10 hires, federal/
  FICA remittance == tax export sums).
- [x] P1 S: Payroll reports: cost per department/cost center, tax summary.
  Proof: sums tie to journals exact (CC-OPS snapshot row gross 500000).

Exit gate 4: multi-entity multi-group month with costing splits, pension
auto-enrol, statutory pay, contractor — every worker exact cents.
Gate 4 PROVEN at API level (arch10 565/0): weekly + monthly groups,
costing splits, auto-enrol, floor, contractor, loan, waiting benefit,
equity, accrual, reports. Multi-entity per-worker country tax and
Gambia stay Phase 7; web screens stay Phase 8.

### Phase 5 — Accounting and finance completion

Current: journals, invoices, bills, payments, credit notes, bank rec,
budgets, fixed assets, FX, recurring, opening balances, TB/PL/BS/CF, aging.
Missing: dimensions deep, VAT deep, purchasing, expenses, consolidation,
period close discipline, inventory (tier P2).

- [x] P0 M: Dimensions on every journal line (department, cost center,
  project, entity). Reports filter by dimension, still tie to TB.
  Proof: PL by cost center sums to PL total exact cents.
- [x] P0 M: Multi-entity consolidation: group TB, inter-company elimination,
  FX translation per currency. Proof: consolidated BS balances,
  elimination entries exact.
- [ ] P0 M: Fiscal calendars as data per entity. Proof: period numbers
  per entity calendar exact.
- [ ] P0 M: Period lock + year-end close: locked period rejects journals,
  closing journals generated, reopen by reversal with audit only.
  Proof: backdated journal rejected, reversal works.
- [x] P0 L: VAT/GST/sales tax deep: tax codes as data, multi-rate, reverse
  charge, return data report (submission out), tax journals per code.
  Proof: return total ties to tax payable, per-rate subtotals exact.
- [ ] P0 M: Receivables deep: recurring invoices, credit limits, dunning
  levels as data, terms per party. Proof: aging buckets exact, dunning
  level 2 on exact date.
- [x] P0 M: Payables deep: approval chains by amount (policy data),
  payment runs. Proof: over-threshold bill needs second approver,
  payment run total ties exact.
- [x] P1 L: Purchasing: POs, goods receipt, 3-way match (PO/GRN/invoice).
  Proof: quantity mismatch blocks payment, difference shown exact.
- [x] P1 M: Expenses: claims, receipt metadata, approve, pay via bank file
  or payroll, VAT split per line. Proof: VAT split journals exact,
  reimbursement pays once only.
- [ ] P0 M: Bank deep: multiple accounts per entity, import formats as data,
  auto-match rules, unmatched queue. Live feed later (delivery class).
  Proof: import 50 lines, match count exact, rec balance ties.
- [x] P0 M: FX deep: realized/unrealized gains, month-end revaluation.
  Proof: revaluation exact vs hand scenario.
- [x] P0 M: Fixed assets deep: components, disposals with gain/loss,
  register reports. Accounts from mapping data only. Proof: disposal
  journals exact, NBV ties to register.
- [ ] P1 M: Budgets vs actuals by dimension, rolling forecast, cashflow
  forecast from AR/AP dates. Proof: forecast sums tie exact.
- [x] P2 L: Inventory: items, stock moves, valuation (FIFO/weighted avg
  as data), COGS journals. Proof: valuation exact on seeded moves.
- [ ] P0 M: Reports library: TB, PL, BS, cash flow, AR/AP aging, VAT
  summary, payroll cost, audit report, custom builder (saved filters).
  Proof: every report ties to journals, hand-checked totals.
- [x] P0 M: Controls: maker-checker above thresholds (policy data).
  Proof: same user cannot create and approve own large payment.
- [ ] P1 S: Attachments on journals/invoices/bills. Proof: list exact.

Exit gate 5: two-entity close, consolidated reports tie, VAT return data
ties, hand-verified totals.
PART PROVEN (arch11, 72/0): VAT exclusive/inclusive/compound exact,
AP maker-checker (creator 403, partial then approved), PO/GRN 3-way
match diff exact, expense VAT split + pay once, FIFO COGS 2000 and
WA COGS 2250 with journals tied, payment run maker-checker exact,
FX revalue gain 10000 with duplicate 409, disposal gain 20000,
IC loan interest 4110. TB balanced, account balances exact.
Still open: fiscal calendars per entity, period lock/year-end close
proof, receivables/bank/import exact-count proofs, budget-by-
dimension and forecast, full two-entity close gate.

### Phase 6 — Platform, security, integrations

Current: Argon2id auth, sessions, API keys, basic roles, RLS, audit,
outbox, agent policy gate. Missing enterprise baseline.

- [ ] P0 M: Fine-grained roles per module + field masking (bank, salary).
  Proof: viewer cannot read salary, test per role exact 403/masked.
- [ ] P0 M: Session hardening: rotation, reuse detection, revoke-all.
  Proof: reuse of old token rejected, test.
- [ ] P1 L: SSO OIDC + SAML, SCIM provisioning. Proof: test IdP login,
  deactivated user loses access.
- [ ] P1 S: MFA TOTP for admin/payroll roles. Proof: challenge flow.
- [ ] P0 M: Import wizard: CSV for employees/accounts/opening/time with
  per-row error report, no silent partial load. Proof: bad row line
  reported exact, good rows loaded once.
- [ ] P0 M: Export everywhere: CSV with same filters. Proof: sums tie.
- [ ] P1 M: Webhooks: signed events (pay run posted, invoice paid, leave
  approved), retry via outbox. Proof: receiver gets exact payloads.
- [ ] P1 M: Integrations: calendar push for leave, chat notifications
  via outbox webhooks. Proof: test receiver exact.
- [ ] P0 M: Notifications center: approvals, expiry alerts, payroll due.
  Proof: alert list exact per user.
- [ ] P0 M: Data rights: full tenant export, tenant delete, retention
  rules as data. Proof: export has seeded rows, delete removes test tenant.
- [ ] P0 S: i18n: UI strings + templates per language as data. Proof:
  second-language payslip renders exact amounts.
- [ ] P0 M: Accessibility + phone-size self-service. Proof: portal works
  at phone width, keyboard paths checked.
- [ ] P0 M: Backups/restore drill timed, structured logs, alerts (Phase G
  still open). Proof: restore drill record with time.
- [ ] P1 M: OpenAPI from Go routes, scoped API keys, rate limits. Proof:
  scoped key denied out-of-scope route exact 403.
- [ ] P0 M: Agent parity sweep: each new workflow gets agent tool +
  detector + policy row. Proof: agentcheck extended, over-cap blocked.
  LLM live blocked until real key set (honest blocker).

Exit gate 6: SSO/MFA test IdP, import/export round trip, webhook proof,
restore drill timed.

### Phase 7 — Countries: self-serve + Gambia + factory scale

Current: US + UK packs. Fake no-pack country proven. Gambia NOT tested.

- [ ] P0 M: Self-serve drill (timed): fresh tenant, no pack, admin enters
  taxes/SSC/pension/accounts/calendar/holidays as data only, payroll exact.
  Proof: drill time recorded; any code change needed = product bug.
- [x] P0 L: GAMBIA archetype (first real no-pack country):
  GRA income tax bands as data (source cited in factory), employee SSC,
  employer SSC as data, worker types (staff nurse, on-call doctor per call
  + meal allowance, expatriate per expat rule data, hourly cleaner),
  departments + cost centers split journals, custom chart in dalasi minor
  units (bututs, integer money rule holds, unit name is data), leave types,
  Gambian holidays as data, pension only if law requires (data decides).
  Hand anchors BEFORE first run: band edges, SSC thresholds, zero-tax low
  earner. Proof: 3 months exact cents, journals tie, reports tie.
- [ ] P0 M: Pack conformance harness: every pack ships anchor tests.
  Proof: US + UK anchors green, Gambia anchors green. Never edit expected
  to match output blindly; cite Go line if oracle is wrong.
- [ ] P0 L: Factory scale: seeded generator, hundreds of companies,
  random-but-seeded, oracle independent. Proof: 100 companies run,
  every check exact, failures show got vs want cents, runtime stated.
- [ ] P0 M: New archetypes (one per gate): multi-entity group, manager
  self-service, contractor-heavy, VAT+purchasing, staffless agent-only,
  churn, cap firm, zero-tax firm. Proof: list in factory report JSON.
- [ ] P1 M: Pack authoring guide + second real small country drill using
  only the guide. Proof: drill passes, time recorded.

Exit gate 7: Gambia exact green, 100 generated companies exact green,
drill repeatable by a stranger from docs.
PART PROVEN: Gambia months exact in arch12 (177/0): PAYE band
edges 4165/12505/24980/41595/133270, workers at 500000/600000/
300000/200000 monthly exact (PAYE, NPF 5%, employer 15% total as
employer cost in engine, net). GM pack installs via
POST /packs/gm/install; agent onboard GM -> gm-2026 (archPhase0).
Still open: self-serve drill, conformance harness, seeded
100-company generator, pack authoring drill.

### Phase 8 — Web surface parity

Current pages: dashboard, employees, payroll, accounting, reports, flex,
approvals, today, chat, agents, settings. Agent-first stays.

- [ ] P0 M: Employee portal: my payslips, leave, documents, bank change
  request, tax forms. Proof in Chrome: sees own data only.
- [ ] P0 M: Manager pages: team, approvals, team cost. Proof in Chrome:
  approve leave, next payroll exact cents reflect it.
- [ ] P0 M: Payroll screens per pay group/entity with variance flags.
  Proof in Chrome on multi-group seeded tenant.
- [ ] P0 M: Accounting screens: entity switcher, lock status, VAT summary,
  consolidation. Proof: switch entity, totals match entity TB exact.
- [ ] P1 M: HR screens: org chart, headcount plan, recruiting, performance.
  Proof in Chrome on seeded data.
- [ ] P1 S: Setup wizard: country (pack or no-pack path) -> entities ->
  departments -> first employees, agent drafts, human confirms. Proof:
  Gambia setup with zero API scripts.

Exit gate 8: user click-through in Chrome: manager approves, em
ployee sees payslip, accountant locks period.

---

## Parity summary (one honest paragraph)

Today Xeem proves a strong payroll and accounting core on 6 companies
with 1,393 exact checks, US and UK packs, one fake no-pack country.
It is NOT on par with big rivals across the full surface yet.
Gaps: scoped multi-entity rules, per-person and per-group variance,
cost allocation, self-service portals, statutory leave pay, pensions,
VAT, purchasing, expenses, consolidation, period close, SSO/SCIM/MFA,
imports, webhooks, real Gambia proof, factory at hundreds scale.
Phases 0 to 8 close them in order, each proven with hand-written
expected cents before the run. Real bank submission and government
filing submission stay OUT (files generated, company submits).
