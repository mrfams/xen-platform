# Complete Platform Plan (for approval)

Date: 2027-01-01. Status: awaiting your approval. No code will be built until you approve.

This plan unifies the existing HR, payroll, accounting and mobile plans into one
master plan. It lists every part of the platform so nothing is left out, and it
orders the work so each phase can be checked.

---

## 1. What Xeem is (fixed)

- Agentic ERP. HR and payroll first, accounting and finance second.
- Any organisation: company, NGO, school, charity, partnership. Any size, any country.
- Business logic in Go only. Money in integer cents. Rules as data with dates.
- The agent never approves, posts or pays. A human approves consequential work.
- No hard ceiling: a need is met by configure, compose or extend. No core rewrite.
- Web = Next.js. Mobile = native Android (Kotlin + Jetpack Compose). No iOS now.
- One shared schema, tenant_id on every table, Postgres row-level security.

## 2. What exists today (measured)

- Backend: data model is far ahead of the product. HR service = 98 functions.
  Payroll = 11,000+ lines. Accounting has COA, journals, invoices, bills, payments,
  periods, bank, VAT, inventory, PO, expenses, assets, FX, budgets, reports.
- Web: 60 pages under (app). Many pages are thin shells over deep services.
- Mobile: Kotlin + Compose, ~50 screens, data layer ~60 calls. Modern base, but
  gaps remain (company creation, members, employees edit, payroll/accounting depth,
  chat upgrades, MFA step-up, caching, tests).
- Agent: runs, tools, actions, approvals, detectors, recurring jobs, today endpoint.
- Migrations: 0001-0111 range. RLS on tenant tables.
- Tests: factory vectors pass to the cent (arch0-arch12). Launch audit blocked by
  local memory; run in CI.

## 3. Definition of "complete"

A new user can do the whole journey with no missing step:

1. Sign up, verify email, create organisation (name, country, currency, timezone, type).
2. Invite members by email with a role. Accept invitation. Switch organisations.
3. Set up structure: legal entities/branches, departments, teams, positions,
   cost centres, projects, headcount plans, org chart.
4. Add employees: person + employment + contract + terms + tax profile + bank +
   documents + onboarding checklist. Effective-dated changes. Status lifecycle.
5. Run time and leave: schedules, shifts, punches, timesheets, leave requests,
   balances, accruals, holidays by entity country, overtime, corrections.
6. Run payroll: inputs → calculate → review → approve → post → payslip PDF/email →
   payment file → reconcile → reports → filings (honest per-country status).
7. Run accounting: COA, journals, invoices, bills, payments, bank reconcile,
   VAT, inventory, PO, expenses, assets, FX, budgets, period close, reports.
8. Use the agent: ask questions with sources, draft work, approve actions, undo.
9. Get alerts: expiring documents, missing data, anomalies, deadlines.
10. Self-serve: employee sees own record, payslips, documents, leave. Manager sees
    team. Admin sees all within permission.
11. Mobile: do the daily work on a phone with a modern, professional UI.

## 4. Non-negotiables (from XEEM.md)

- Business logic in Go only. Next.js and Android render and call the API.
- Money in integer cents. No float.
- Rules as data with dates. No country name in payroll.go.
- Agent never approves, posts or pays.
- Every action auditable. Agent actions reversible where possible.
- Tenant isolation enforced by the database (RLS).
- Custom fields/objects via meta-model, no schema change per customer.
- Packs are data, not forks.
- No commit/push/deploy without your separate OK.

## 5. Workstreams

### W1 Identity and access
Sign up, email verify, login, refresh, MFA (TOTP), scoped API keys, session
families, invite/accept, member list, role change, suspend/restore/remove,
org switcher, password change, forgot password, break-glass (later), passkeys (later).

### W2 Organisation structure
Legal entities tree (group → company → branch), departments with manager/cost
centre/entity/effective dates, teams, positions (slot; vacant holds no pay),
cost centres, projects, employee assignments as dated facts, headcount plans,
org chart by date, consolidation with intercompany elimination.

### W3 People and HR
Person vs employment (D1-A, compatibility view). Contracts: types, amendments,
renewals, expiry. Working arrangements. Effective-dated changes (propose →
approve → apply). Onboarding/offboarding checklists. ATS (jobs, candidates,
interviews, offers, hire). Performance (cycles, reviews, goals, calibration,
PIP). Compensation (salary bands, raises). Policies (versions, ack). Learning
(courses, enrolments). Surveys. Skills/qualifications/certifications with
expiry. HR cases (restricted, access log, agent blocked). Documents with e-sign
and versions. Self-service and manager scope. HR reports. Proactive monitors.

### W4 Time and attendance
Schedules (fixed, flexible, rotating, split, night, on-call), shift templates
and rotations, clock punches (idempotent client_ref), timesheets (submit/approve/
lock), attendance corrections, overtime rules, leave types (paid_bps, counts_
worked, accrual, carryover), balances, requests, holidays by legal entity
country, flex/TOIL (idea), shift swap (idea).

### W5 Payroll
Country as data (statutory lines, packs, generic installer, no country code in
calc path). Compensation components + structures + assignments. Employment
model (multiple employments). Eligibility evaluator (nationality, residency,
permits, age, disability with legal basis). Normalised inputs. Calculation
method registry. Lifecycle (periods, groups, calendars, frequencies, off-cycle,
corrections, reversals, final settlements). Governance (prepare/modify/approve/
pay/reverse, thresholds, separation of duties). Payments (bank files, mobile
money, cash/cheque, batches, failed handling, reconciliation). Payslips (PDF,
email, history, YTD). Reports (cost by dept/location/category, liabilities,
overtime, trends, budget vs actual, statutory). Filing (honest per-country
status; Gambia export first). Agent operations (gather inputs, flag missing,
prepare, calculate, explain, anomalies, reports, reconcile, monitor, draft
filings). Scenario suite as tests.

### W6 Accounting and finance
COA, journals, journal lines with entity/cc/project codes, invoices, bills,
payments, periods open/closed, parties, credit notes, bank reconciliations,
bank lines auto-match, budgets, fixed assets + straight-line depreciation +
disposal, FX rates + revaluation, recurring journals, opening balances, trial
balance, GL, cash flow, AR/AP aging, VAT tax codes (exclusive/inclusive/
compound), maker-checker, PO + goods receipt + three-way match, expense claims
with VAT split, inventory (FIFO/weighted avg), payment runs, intercompany loans,
saved reports, attachments, webhooks, import batches, backups, ops alerts.

### W7 Rules, workflows, documents, packs, meta-model
Rules engine (versioned, dated, scoped, sandboxed, CEL-like). Workflow engine.
Document template engine. Policy engine (agent limits). Capability registry.
Meta-model (object_defs, field_defs, custom objects). Country/industry packs.
Custom HR record types and approval chains.

### W8 Agent and automation
Agent runtime (runs, tools, actions, approvals). Risk levels (read, write_draft,
write_direct). Policy per tenant/module. Detectors (absence, late, contract
expiry, permit expiry, missing docs, anomalies). Recurring jobs (new table +
CRUD + due runner). Today endpoint. Background ticker (urgent hourly, all daily).
Agent HR/accounting/payroll action catalog. Proactive monitors → ops_alerts.
Legislative monitoring (draft updates with tests, human publishes). Undo/rollback
(where possible).

### W9 Notifications and integrations
Email (Resend), Trigger.dev jobs, webhooks delivery, CSV import, tenant export,
push (FCM, later), bank feeds (later), R2 storage (files), Resend sender.

### W10 Web UX
Design system (shadcn + Tailwind + tokens in globals.css). Data tables (TanStack).
Charts (Recharts). Forms (RHF + Zod). Date picker (DayPicker). GenUI (AG-UI
transport, component registry, AI composition). Screens for every resource with
read surfaces (today many are write-only). Empty/error/loading states. Toasts.
Accessibility (keyboard, screen reader, focus). i18n (partial). Responsive.
Money input bound to minor units (MoneyInput done). Filing label clarified.

### W11 Mobile app (modern, professional, complete)
Native Android, Kotlin + Compose, Material 3 with Xeem styling, light/dark,
bottom nav (Today/Waiting/Time/Pay/Me) + More hub. Offline punch queue with
idempotency. Camera/gallery upload. Share sheet for PDFs. Native date picker.
Haptics. Splash, adaptive icon. Role-aware navigation. Step-up MFA sheet.
Shared UI pieces (form fields, date picker, money input in cents, select sheets,
confirm sheets, error/empty/loading, pull to refresh). WorkManager retry.
Local cache for lists. Accessibility (content descriptions, 48dp, dark mode,
font scale). Unit tests for mapping + offline queue; Compose UI tests for
critical forms. Parity table in docs/engineering/MOBILE-PARITY.md.

### W12 Quality and launch
Capability registry + tests. Route/contract checks. Screen check. Migration
lint. No-skip gate. golangci-lint, eslint, prettier, tsc. Go tests with
Postgres. Launch audit binary (CI). Android build/test. Security (pen test,
backup/restore drill, SLO, oncall). Docs (LAUNCH, RUNBOOK, trust package).
Owner items (signing keys, accountant sign-off, env keys).

## 6. Phase plan (order of work)

Each phase ends with: Go build, vet, tests, fresh-DB end-to-end run, screen
check, short written check sheet. No phase is "done" on my word alone.

### Phase 0 — Gap matrix and baseline (small, do first)
- Write a gap matrix: every spec section → table → service → route → screen → test,
  marked have / partial / missing.
- Run capability gate, screen check, audit; record baseline.
- Done when: every W1-W12 row has a status and a named owner.

### Phase 1 — Foundation and identity (W1 + W2 base)
- Org creation, invite/accept, member management, roles, org switcher, MFA.
- Legal entities, departments, teams, positions, cost centres, projects.
- Done when: a new user creates a company, invites a colleague, and both can
  sign in and switch orgs.

### Phase 2 — Read surface and core operations (HR + accounting + payroll reads)
- Read routes for every resource that has a table but no GET (HR, payroll, accounting).
- Employee profile read model (person + employments + assignments + contracts +
  documents + leave, filtered by permission).
- Screens: person page with tabs, contracts, documents, onboarding, offboarding, requests.
- Accounting: invoices/bills/journals/payments lists with detail, filters, search.
- Done when: every listed resource returns rows over HTTP and screens load with
  real data.

### Phase 3 — Time to pay (W4 + payroll inputs)
- Timesheets: period sheet, submit, approve, lock. Approved time → payroll_inputs
  with idempotency.
- Attendance corrections with approval. Rosters published, coverage gaps.
- Leave: accruals, balances, carry-over, encashment, partial days, unpaid effect.
- Done when: a timesheet changes a pay run by the exact expected cents.

### Phase 4 — Hiring, performance, learning (W3 depth)
- Requisition → job → offer → approval → acceptance → hire to employment.
- Interview scorecards, feedback, references, candidate comparison.
- Performance cycles with configurable criteria, self/manager/peer, PIP.
- Skills, qualifications, certifications with expiry.
- Courses, enrolment, completion, required-by-role.
- Guard: no automated screening on protected characteristics.
- Done when: a candidate becomes a person + employment + contract in one flow.

### Phase 5 — Sensitive cases and policy (W3 sensitive)
- HR cases, case events, case documents, restricted roles, access log on every read.
- Agent blocked from case data at the service layer.
- Policy versions, applicability, effective/review dates, acknowledgement.
- Country HR rule packs (Gambia first, draft until signed).
- Done when: case data never appears in agent search or normal reports.

### Phase 6 — Payroll country-as-data (W5 core) — biggest single block
- Statutory lines table + pack files + generic installer (tests fail = nothing written).
- Engine loop replaces if-country chain; per-line rows; payslip stores pack version.
- Company scope (entityCountry, not tenantCountry).
- Delete gambia.go, DefaultGambia2026, three installers, fixed federal/FICA slots.
- Gate: all existing countries (GM, US, UK) run through one code path; no if-country in payroll.go.
- Then: compensation components/structures/assignments; multiple employments;
  eligibility evaluator; normalised inputs; calculation method registry; lifecycle;
  governance; payments; payslips; reports; filing; agent operations; scenario suite.
- Done when: Gambia and Kenya run on the same engine from data; all 13 launch-gate
  items in PAYROLL-PLAN §6 are true.

### Phase 7 — Accounting depth (W6)
- Period lock and year-end close proof. Bank import exact counts. Budget by
  dimension forecast sums. Multi-currency report blending. Recurring invoices.
  Dunning/collections. Cash forecasting. Cost allocation rules.
- Done when: trial balance ties, period close checklist passes, reopen with reason.

### Phase 8 — Rules, workflows, documents, packs (W7)
- Rule authoring UI with test runner. Workflow visual editor. Document template
  visual editor. Pack conformance harness. Agent-drafted rules with approval.
- Done when: a user authors a rule in the UI, tests it, and submits for approval.

### Phase 9 — Agent and automation (W8)
- Action catalog complete for HR/accounting/payroll. Proactive monitors live.
- Legislative monitoring (draft updates with tests, human publishes).
- Undo/rollback where possible. Recurring jobs verified.
- Done when: "Why did payroll cost rise?" answered with payslip and journal ids.

### Phase 10 — Web UX polish (W10)
- Design system applied consistently. Empty/error/loading states everywhere.
- Read surfaces complete. Accessibility pass. i18n pass. Responsive pass.
- Money input everywhere money is entered. Toasts. Confirm dialogs.
- Done when: screen check passes; no raw JSON shown; no dead buttons.

### Phase 11 — Mobile app modern and complete (W11)
Follow MOBILE-RELEASE-PLAN phases M4-M8 plus cross-cutting. Modern, professional,
no slop. Parity table complete.
- Done when: for every web route group there is a phone path or a documented
  reason it is web-only, and MOBILE-PARITY.md is complete.

### Phase 12 — Quality and launch (W12)
- Capability gate, route/contract checks, screen check, migration lint, no-skip gate.
- Go tests with Postgres (CI). Launch audit binary (CI). Android build/test (CI).
- Security: pen test, backup/restore drill, SLO, oncall. Docs complete.
- Done when: all launch-gate items in docs/engineering/PRODUCTION-TODO.md pass.

## 7. Size (honest)

- Phase 0: 3-5 days.
- Phase 1: 10-15 days.
- Phase 2: 15-20 days.
- Phase 3: 10-15 days.
- Phase 4: 15-20 days.
- Phase 5: 10-15 days.
- Phase 6: 100-150 days (payroll is the biggest block; per PAYROLL-PLAN).
- Phase 7: 15-20 days.
- Phase 8: 15-20 days.
- Phase 9: 15-20 days.
- Phase 10: 20-30 days.
- Phase 11: 30-45 days.
- Phase 12: 15-20 days.

Total: roughly 6-9 months for one focused engineer. With review gates between
phases, longer. The launch slice (Phases 0-6 core + 10 basic + 11 M0-M3) is
about 16-20 weeks.

## 8. Suggested launch slice

Phases 0 → 1 → 2 → 3 → 4 → 5 → 6 (Gambia complete, Kenya pack) → 4 core
governance → 10 (basic screens) → 11 (M0-M3 mobile).

That is roughly 16-20 weeks to a payroll a real Gambia/Kenya organisation can
run, with a working phone app. Phases 7-9 and 11 M4-M8 then deepen.

## 9. Mobile app: modern and professional (no slop)

Principles:
- Native Android, Kotlin + Jetpack Compose, Material 3 with Xeem styling.
- Light and dark theme following the phone. Indigo + lime accents, warm neutrals.
- Bottom nav (Today, Waiting, Time, Pay, Me) + More hub. One-hand reach.
- Large touch targets (48dp min), bottom sheets not pop-ups, pull to refresh,
  Android back gesture, edge-to-edge with safe areas.
- Fast on low-end phones: lazy lists, no heavy charts, light screens.
- Real Android touches: splash, adaptive icon, haptics, native date picker,
  share sheet for PDF, camera/gallery picker.
- Empty, loading, error states on every screen. No raw JSON. No dead buttons.
- Accessibility: content descriptions, 48dp targets, dark mode, font scale.
- Offline: punch queue with idempotency (client_ref), WorkManager retry.
- Step-up MFA sheet for sensitive writes.
- Role-aware navigation: hide actions the role cannot do; show 403 message.
- Money input in minor units (cents) everywhere.
- Parity table in docs/engineering/MOBILE-PARITY.md, kept current.

Mobile phases (from MOBILE-RELEASE-PLAN):
- M0: build tools, project, theme, nav, sign in, server setting, APK build.
- M1: Today, Time, Leave, Pay, Me.
- M2: Waiting/approvals, leave decisions, team view, bill/agent approval cards.
- M3: Xeem chat, camera upload, idempotent punches.
- M4: company/users/settings (org create, members, invites, onboarding, account,
  MFA, sessions, company settings).
- M5: people and HR (employees CRUD, terms, tax profile, departments/teams/
  locations, time approvals, leave calendars/balances, lifecycle, hiring, growth,
  records).
- M6: payroll and approvals (pay runs, inputs, tax profiles, settlement, arrears,
  payslips, waiting queue expansion, expenses).
- M7: accounting and money (invoices, bills, payments/runs, bank, receivables,
  statements, VAT, month close, reports, journals).
- M8: agent, settings, platform (chat upgrades, API keys, webhooks, SSO view,
  SCIM, audit export, feature flags, connectors, billing, quotas, agents page,
  push deep links, restore).
- Cross-cutting: More hub, shared UI, step-up MFA, cache, WorkManager,
  accessibility, tests, parity table.

## 10. What I will not claim

- I will not call a phase complete because screens exist.
- I will not say a country is supported until its rules are implemented and signed.
- I will not say a screen looks right unless I have looked at it.
- I will not claim a speedup without a measurement.
- I will report honestly what I could not check (memory, keys, devices).

## 11. Risks

- Scope is large. Phase gates return to you before the next starts.
- Tax numbers need accountant sign-off. Packs stay draft until signed.
- Local machine has ~600MB free RAM; launch audit and Android build need CI.
- Neon schema differs from canonical (organizations vs tenants); reconcile.
- Migration 0111 not applied to live Neon.
- Live agent/LLM paths untested (no keys).
- Bulk RequireRole(manager) on accounting routes may need role review.
- Mobile needs real device testing; I cannot run an emulator here.

## 12. Decisions needed from you before Phase 1

1. Approve this plan as written, or say which part to change.
2. Start slice: Phase 0 only first (recommended), or launch slice (0-6 core + 10 basic + 11 M0-M3)?
3. First country proof: Gambia first (already live), then Kenya. Agree?
4. Accountant: who signs the Gambia and Kenya test sheets?
5. Mobile delivery: GitHub Release APK first, then Play Store AAB, or both?
6. Production URLs for API and agent (Cloud Run domains) for mobile build.
7. Android signing keystore: create now or later? (needed for signed release).
8. Read access to pay runs: managers only, or masked for plain members?
9. Agent writability of payroll entities: human-only or propose-only?
10. Invoice send: same call (send flag) or separate draft-then-send?


---

## 14. Decisions recorded (2027-01-01)

User answers to section 12:

1. Plan approved as written.
2. Phase 0 first (this turn). Launch slice later.
3. First country proof: Gambia only. No Kenya or others now.
4. Accountant sign-off: pending (pack stays draft).
5. Mobile delivery: APK only (no Play Store AAB, no iOS).
6. Production URLs: not yet set.
7. Android signing keystore: none for now (debug/unsigned APK).
8. Pay-run read access: managers only.
9. Agent payroll: propose only (never approve, post, or pay).
10. Invoice send: unchanged (same call with send flag, per current code).

Phase 0 deliverable written: `docs/research/GAP-MATRIX-2027-01-01.md`.
Baseline checks run: capability audit, capability gate, screen check (60/60 pass).
Not run this turn: Go tests, launch audit, Android build (memory/keys).


Phase 0 only:
1. Write docs/research/GAP-MATRIX-2027-01-01.md (every spec section → table →
   service → route → screen → test, have/partial/missing).
2. Run capability gate, screen check, audit; record baseline.
3. Bring you the matrix and the baseline before any code change.

I will not build anything until you approve this plan.