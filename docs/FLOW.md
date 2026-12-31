# Flow — Project Context

This file is the shared memory for Flow. Read it before you work on the code.
Update it when a decision changes.

---

## 1. What Flow is

Flow is an AI-native, agentic ERP.

A normal ERP waits for a person to open a form and type. Flow is different:

- It is **proactive**. It watches the data and starts work by itself.
- It **does tasks**. It does not only show screens. It runs the work.
- It is **agentic**. An AI agent acts inside limits. A person can see and undo every action.

The agent is as capable as a real employee. It can prepare a full pay run,
post a journal entry, or fix a bad record. Guardrails and approvals decide
what it may do alone.

### First modules

1. HR and payroll
2. Accounting and finance

More modules come later. The platform must accept new modules without a rewrite.

### Target users

**Any organisation. Not only small companies.**

A company, an NGO, a school, a charity, a partnership, or another
group. Any size, any country. Tax and payroll rules differ by country,
region, and organisation. So **rules are data, not code**. Nothing about
a country, a tax rate, or a policy is hardcoded.

Customers can:

- use the rules we ship,
- change and extend them with no code,
- describe a new rule in words and let the agent write and test it.

---

## 2. Decisions (do not change without a note here)

| Area | Decision |
|---|---|
| Product shape | Agentic ERP. Proactive, does tasks. Not a form-first SaaS. |
| Frontend | Next.js (App Router) + TypeScript |
| Backend | Go. Owns business logic, database access, agent runs, long jobs. |
| Database | Neon Postgres |
| Hosting | Vercel for the web app; Go API runs as a container service |
| Email | Resend |
| Agent runs / jobs | Trigger.dev |
| Auth | Custom identity in Go. Email + password, plus Google/Microsoft OIDC. API keys and agent identities are ours. No Clerk. |
| Tenancy | One shared schema. `tenant_id` on every table. Postgres row-level security (RLS). |
| Money movement (v1) | Compute only. We calculate pay, tax, and invoices. We do not move funds. |
| Rules | Data-driven rule engine. No hardcoded country logic. Agent can author rules. |
| Flexibility | Nothing in the core is specific to one country, industry, or company. Variation is data. |
| First milestone | Full skeleton: auth, tenancy, DB, both modules stubbed, agent runtime. Then go deep. |

### Frontend component stack (GenUI)

Decided 2026-12-26 for the Generative UI build. Modular approach:
no single all-in-one UI framework.

| Area | Decision |
|---|---|
| Core design system | shadcn/ui (copy-in components, owns the code) |
| Styling | Tailwind CSS, adopted now (Flow had none before) |
| Data tables | TanStack Table |
| Charts | Recharts |
| Forms | React Hook Form + Zod |
| Date picker | React DayPicker |
| Agent-to-frontend / GenUI | AG-UI protocol (transport). CopilotKit is not a dependency: its open source components (cards, etc.) are reused as patterns and copied in. |
| Vercel AI SDK | Only where it complements the existing agent service |
| Design language | Must match Flow's existing tokens in `apps/web/app/globals.css` |
| Duplicates | Avoid libraries that solve the same problem |
| Registry | Central component registry; modules register without editing core |
| Composition | AI composes interfaces from registered components |
| Extensibility | New ERP modules register their own components |
| Dependencies | Only with clear architectural benefit |
| Pre-install rule | Inspect existing codebase before installing or replacing |
| Priority | Maintainability, performance, consistency, flexibility |

Transport, validation location, and registry shape for GenUI are still
resolved in Phase 0 of `docs/plans/GENUI-TODO.md`.

### Why custom auth

- The Go API needs machine credentials anyway: agents, API keys, service accounts.
- No per-seat vendor cost.
- No lock-in. SAML and SCIM can be added later in one small layer.

---

## 3. The flexibility model (how we serve every business)

No ERP covers every company on day one. That is not possible and not needed.
What we promise is **no hard ceiling**: any need is met by configure, compose,
or extend, without a rewrite of the core.

### Split the world in two

**The same for every business.** Fixed, deep, strong:

- People (who works, who approves)
- Money (accounts, debits, credits, balances)
- Time (dates, periods, calendars)
- Documents (create, send, store)
- Permissions and audit (who did what, when)
- Events (every change is recorded)

**Different for every business.** Data, never code:

- Fields on an object
- Rules (tax, pay, approval limits)
- Workflows (states and steps)
- Documents and templates
- Chart of accounts
- Pay items and deduction types
- Approval matrix
- Country and industry packs

### Three layers of flexibility

Every customer need must fit one of these:

1. **Configure (no code).** Add a field, edit a rule, change a workflow, edit a template.
2. **Compose (no code).** The agent builds it. The user says "we pay overtime after
   9 pm at 1.5x." The agent writes the rule, tests it, and submits it for approval.
3. **Extend (code).** A webhook, an API, or a small function in Trigger.dev.
   This is the escape hatch for the rare true custom need.

Rule: a customer need should never require a change to our core. If it does,
the framework is wrong. Fix the framework once.

### How one system serves all businesses

**Meta-model.** Every object is described by data: fields, types, links,
validation. Core objects ship with us (employee, invoice, pay run). A customer
can add fields, and can create new objects (for example "equipment", "job site").
Custom fields are stored in JSONB and checked against field definitions. No
schema change is needed per customer.

**Engines, not screens.** Four engines carry the variation:

- **Rules engine** — all math. Versioned, dated, scoped, sandboxed.
  The agent can write rules.
- **Workflow engine** — any process = states + steps + guards + actions.
  Pay run approval, invoice approval, onboarding. The customer edits the flow.
- **Document engine** — templates with variables. Payslips and invoices differ
  by country. The customer edits the template.
- **Permission engine** — roles, plus policy limits for what the agent may do alone.

**Packs.** A country pack = rules + templates + chart of accounts + pay items +
legal checks. An industry pack = extra objects + workflows + rules. Packs are
data, not forks. We add packs over time. Customers can copy and edit them.

**The agent as implementer.** Onboarding is a conversation:

> "What do you sell? Where do you operate? How do you pay people? Who approves what?"

The agent turns the answers into configuration: fields, rules, workflows,
accounts, approval limits. Then it shows a test run. A human approves. The
customer gets their own ERP shape without a consultant.

When a customer hits a gap later, the agent fills it: new field, new rule,
new workflow, new template, or a small function. If many customers need the
same gap, it becomes a pack, then a platform feature.

### How we stay mature and never "miss something"

1. **Capability registry.** One list of everything the system can do, per module.
   Each item has a test that proves it.
2. **Gap loop.** Every "we can't" is logged, classified (configure / compose /
   extend / core bug), and fixed. We review gaps weekly. A gap that repeats
   becomes a pack.
3. **Coverage tests.** Packs are tested against real cases per country and
   industry. No rule pack ships without tests. Payroll math is deterministic
   and tested. The model never does the math.
4. **Audit and undo from day one.** Every action, human or agent, is recorded
   and reversible where possible.

---

## 4. Core principles

1. **Every action is auditable.** Actor, time, before, after. Agent actions too.
2. **Every agent action is reversible where possible.** Prefer draft + approve.
3. **Rules are data.** A rule has an expression, a rate, dates, and a scope.
4. **Tenant isolation is enforced by the database**, not only by app code.
5. **The agent uses the same tools as a human.** No hidden back door.
6. **Modules are plugins.** A module registers tables, tools, rules, screens,
   and agent skills. The core does not know "payroll" by name.
7. **Compute is deterministic.** The agent proposes. The engine calculates.
   Payroll math runs in code that we test, never in the model.
8. **No hard ceiling.** A customer need is met by configure, compose, or extend.
9. **The framework is the product.** Packs are the content. Depth grows by pack.
10. **The agent is the implementer.** Setup is a conversation, not a project.

---

## 5. Architecture

```
apps/
  web/            Next.js + TypeScript (UI only; calls the API)
  api/            Go service (business logic, DB, auth, agent runtime)
packages/
  ui/             shared UI components
  contracts/      shared types / OpenAPI client
db/
  migrations/     SQL migrations (Neon)
docs/
FLOW.md
```

### Request path

```
Browser -> Next.js (Vercel) -> Go API (JWT/session) -> Neon Postgres
                                     |
                                     +-> Trigger.dev (agent runs, long jobs)
                                     +-> Resend (email)
```

- Next.js holds no business logic. It renders and calls the Go API.
- The Go API is the only writer of business data.
- Long or scheduled work goes to Trigger.dev. Trigger.dev calls back into the Go API.

### Agent runtime

- A **run** is one agent task. It has a goal, a set of tools, and a transcript.
- Tools are typed and registered. Each tool declares its risk level.
- Risk levels:
  - `read` — runs at once.
  - `write_draft` — creates a pending action. Needs approval if the policy says so.
  - `write_direct` — runs at once, but only inside the tenant's policy limits
    (amount caps, allow-lists, working hours).
- Every tool call writes an `agent_actions` row. Every run writes an `agent_runs` row.
- Policy is per tenant and per module. Default is safe: agents draft, humans approve.

### Rules engine

- A rule = `{ code, scope (country/region/company), effective_from, effective_to,
  expression, params, version }`.
- Expression language: small, safe, sandboxed. No network, no loops over unbounded data.
- Examples: income tax bands, social insurance caps, overtime multipliers,
  approval thresholds, account mappings.
- Rule changes are versioned and audited. Old pay runs keep the rule version
  they used.
- The agent can draft a rule, test it against sample inputs, and submit it for approval.

---

## 6. Domain model (first pass)

All tables carry `tenant_id` and `created_at`, plus RLS policy.

**Identity and tenancy**
- `tenants` (company)
- `users`
- `memberships` (user in tenant, role)
- `sessions`
- `api_keys`
- `agent_identities`
- `audit_log`

**Meta-model (flexibility)**
- `object_defs` (core and custom objects)
- `field_defs` (fields, types, validation)
- `custom_objects` support via `object_defs` + JSONB on rows
- `modules` (installed modules per tenant)

**Engines**
- `rules`, `rule_versions`
- `workflow_defs`, `workflow_instances`, `workflow_steps`
- `document_templates`
- `policies` (agent limits per tenant)
- `capabilities` (capability registry, with test refs)

**HR and payroll**
- `employees`
- `employment_terms` (salary, hours, start/end)
- `pay_cycles`
- `pay_runs`
- `pay_run_lines` (per employee, per run)
- `payslips`
- `time_entries`, `leave_requests`

**Accounting and finance**
- `accounts` (chart of accounts), `journals`, `journal_lines` (debit/credit)
- `invoices`, `bills`, `payments` (records only in v1), `periods` (open/closed)
- `parties`, `credit_notes`, `bank_reconciliations`, `bank_lines`, `budgets`,
  `fixed_assets`, `depreciation_entries`, `fx_rates`, `recurring_journals`,
  `opening_balances`
- Account mapping is data: rule `accounting_journal_mapping` (seeded by the
  US and UK packs, fallback codes in Go). Bills follow draft → approve →
  post → pay. Credit notes reduce invoice remaining. Straight-line
  depreciation is integer-cents and idempotent per month. Bank lines
  auto-match posted journals by amount. Reports: trial balance, general
  ledger, cash flow, AR/AP aging (AR aging subtracts issued credit notes).
- Verification: a local factory (`tools/factory.mjs`) creates six very
  different company types (US clinic with on-call doctor, US firm with
  tenant state tax + bonus run, UK cumulative PAYE, staffless firm
  driven by agent/detectors, joiner/leaver churn, and a brand-new country
  with no pack — its own rules and its own chart of accounts) and checks
  every worker-month to the exact cent against an independent JS oracle
  (gross, pretax, federal, state, FICA/NIC, employer, garnishment, net,
  bank file, trial balance, tax export) plus accounting traps: 1393
  checks passed, 0 failed. It caught four real bugs across versions: AR
  aging ignoring credit notes, same-name signup returning an existing
  tenant, benefit/garnishment yearly caps never applying (a query ran
  while enrollment rows were still open), and depreciation hardcoding
  account codes so a custom-chart firm could not depreciate (defaults
  now come from the tenant journal mapping). Known honest gap: one
  tenant uses one tax rule set for all workers — a differently-taxed
  worker class (e.g. Social-Security-exempt expat) needs per-worker tax
  profiles; this is logged as a platform gap, not faked.

**Agents and approvals**
- `agent_runs`
- `agent_actions` (pending, approved, rejected, executed)
- `approvals`

**Packs**
- `packs` (country / industry bundles)
- `pack_items` (rules, templates, accounts, objects, workflows in a pack)

---

## 7. Security

- Postgres RLS on every tenant table. The API sets `app.tenant_id` per request.
- Passwords hashed with Argon2id.
- Sessions: short-lived access token + rotating refresh token.
- API keys: hashed at rest, scoped, revocable.
- All writes go through one guarded path that checks tenant and role.
- Agent actions never bypass policy. The same guard applies to them.
- Custom fields and rules are validated against their definitions before save.
- Secrets stay in env vars. Never commit them. Never print them in chat.

---

## 8. Roadmap

**Milestone 0 — Foundation (current)**
- Monorepo, tooling, env template
- Neon schema + RLS + migrations
- Go API: config, DB, auth, tenancy guard, audit log
- Meta-model: object and field definitions, custom fields in JSONB
- Workflow engine (states, steps, guards, actions)
- Document template engine
- Policy engine (agent limits)
- Capability registry
- Rules engine v0 (versioned rules, safe evaluator)
- Agent runtime v0 (runs, tools, actions, approvals)
- Next.js shell: login, dashboard, employees, approvals queue
- Trigger.dev and Resend wired as stubs

**Milestone 1 — Payroll vertical slice**
- Employees and contracts
- One pay run end to end with configurable rules
- Payslip output, email via Resend
- Agent drafts a pay run; human approves
- First country pack (rules + templates + accounts)

**Milestone 2 — Accounting vertical slice**
- Chart of accounts, journals, double-entry
- Invoices and bills
- Period close
- Agent drafts journal entries from events

**Milestone 3 — Proactivity**
- Agent watches events and starts work (missing data, due dates, anomalies)
- Policy presets per tenant and per industry
- Undo and rollback for agent actions
- Onboarding conversation that generates a tenant configuration

**Milestone 4 — Scale and enterprise**
- SAML, SCIM
- Per-tenant isolation path for large customers
- Module SDK and pack authoring tools

---

## 9. Current state

- Repo has `FLOW.md` only.
- Go is **not installed** on the dev machine yet. Install it before building `apps/api`.
- No database yet. Need a Neon project and `DATABASE_URL`.
- No Trigger.dev project yet. Need keys.
- No Resend key yet.

### Env vars (planned)

```
DATABASE_URL=            # Neon pooled connection
DATABASE_URL_UNPOOLED=   # Neon direct connection for migrations
JWT_SECRET=
RESEND_API_KEY=
TRIGGER_SECRET_KEY=
NEXT_PUBLIC_API_URL=
API_INTERNAL_URL=
```

---

## 10. Open questions

1. Which country and state rules ship first in Milestone 1?
2. What is the first proactive job the agent should own? (Candidate: "flag a pay run
   that will be late or wrong, then draft the fix.")
3. Approval matrix defaults: who approves pay runs and journal entries?
4. Do we need a mobile view in v1?
5. Which expression syntax do we use for rules? (Candidate: CEL, safe and testable.)

---

## 11. Notes for the agent working on this repo

- Edit existing files before you create new ones.
- Keep business logic in Go, never in Next.js.
- Never hardcode a country, tax rate, or policy. Put it in `rules`.
- Every new tenant table needs RLS and a `tenant_id`.
- Every new capability needs a row in `capabilities` and a test.
- A customer need that does not fit configure/compose/extend is a framework bug.
- Update this file when a decision changes.

## Phase 0 parity update (2026-12-12)

- Onboarding draft picks pack by country: US us-2024, UK/GB uk-2024, other country empty pack plus self_serve true. Go table test green.
- Country-scoped rule lookup: payroll passes tenant country. Rules for other countries excluded. Legacy lookup unchanged for empty country.
- Custom fields PATCH: PATCH /v1/employees/{id}/custom-fields merges, validates, writes role history and audit. Bad key or type returns 400.
- Per-person tax profile: migration 0013, GET/POST tax-profile API, payroll exemption flags. Employer FICA follows employee exemption.
- Proof: factory arch6 126 passed 0 failed. Jan net 418283. Feb FICA-exempt net 456533. Mar US-scoped fica 50000 net 406533. Exact got equals want.
- Regressions: agentcheck 34/34, livecheck ALL PASSED, acctcheck 37/37. Vet clean. Go tests agents and payroll pass.
- Gambia not tested yet. It is Phase 7. Parity not claimed.

## Phase 1 parity update (2026-12-12)

- Migration 0014: legal_entities, positions (slot; vacant holds no pay; one person on one filled slot), cost_centers, projects, headcount_plans, employee_assignments (dated facts; employees columns mirror latest). Departments gain manager, cost center, entity, effective dates.
- Journal lines carry entity_code, cost_center_code, project_code (tenant codes, not IDs). Pay run lines snapshot assignment IDs at period start; posting resolves codes and splits only wage and employer-tax debit legs per entity|cc|project group. Credit legs stay at run level. Totals tie.
- Reports: trial balance filtered by codes, headcount planned vs actual (assignment in month) with cost variance, department cost by snapshot, org chart tree (as_of date counts assignment-at-date; no date counts current), consolidation elimination mirrors whole journals carrying an intercompany leg.
- Proof: factory arch7 157 passed 0 failed. Per worker gross 500000 fed 43467 fica 38250 employer 41250 net 418283. CC-OPS Jan wages debit 500000, employer debit 41250. Entity A and B wages 500000 each, sum ties to total 1000000. Headcount OPS Jan planned 10 actual 1 variance 9 cost variance 4500000. Intercompany 100000 pair on 1150 nets zero after elimination. Feb HR gross 500000, OPS Feb zero; YTD OPS 500000 and HR 500000.
- Bugs fixed during proof: posting stored dimension IDs not codes; elimination mirrored one leg only; headcount read current department; org chart queried on busy tx and had an SQL typo; org chart needed as_of semantics.
- Regressions: arch6 spot 126/0, agentcheck 34/34, livecheck ALL PASSED, acctcheck 37/37. Vet clean.
- Gambia not tested yet. It is Phase 7. Parity not claimed.

## Phase 2 parity update (2026-12-12)

- Migration 0015: membership employee link (one login, one employee). Admins create a member login (POST /v1/members); HR links it to an employee row. Self-service and manager scope read the link.
- Status lifecycle: probation, active, on_leave, suspended, exited, terminated. Legal moves only, each move writes history and audit. Terminated only through the terminate endpoint.
- Self-service: own record, documents, leave balances, self-edit of phone and emergency contact only. Payslip PDF for own line only; a managing manager may also read a team payslip. Other employees are denied.
- Manager scope: team list with cost from run lines; leave and profile decisions check the manager chain server-side. Outside team is denied.
- Workflows as data: templates by kind, country, worker type with owners and due offsets; start copies tasks into onboarding_steps. Best match wins (country and type, then country, then type, then any).
- Documents: e-sign status flag and version rows; the expiry detector names the document (already existed, proven in arch8).
- ATS: jobs, candidates with stage moves, interviews, hire converts once into a probation employee with links kept both ways. A second hire is rejected.
- Performance: cycles, reviews 1 to 5, goals, calibration sums. Manager scope applies.
- Compensation: salary bands as data; a raise outside the band is flagged, not blocked. Applying a raise closes the old term and opens the new one; payroll uses it (Feb gross 550000 proven).
- Policies, learning, surveys: publish and acknowledge with an exact report, courses and enrolments, anonymous survey counts.
- HR reports: headcount by status, tenure days per employee, leavers in year, employees on approved leave at a date.
- Proof: factory arch8 215 passed 0 failed. Anchors: raise to 6600000 annual gives Feb gross 550000 fed 53008 fica 42075 employer 45375 net 454917. Calibration 5+4+3=12, count 3. Policy acked 1, total 4. Survey yes 2, no 1. HR report as_of 2024-06-30: headcount 4, active 3, probation 1, A tenure 181 days, leavers 0.
- Bugs fixed during proof: leave kind outside the database list returned 500 (now mapped, id returned); empty template fields and empty interview outcome became NULL (now empty text is kept); payslip PDF pinned the caller as owner so managers got 404 (now checks the real owner); employee view lacked candidate_id.
- Regressions: arch7 spot 157/0, agentcheck 34/34, livecheck ALL PASSED, acctcheck 37/37. Vet clean.
- Not done: web screens for Phase 2 APIs (Chrome click-through pending, not claimed). Gambia entity template proof is Phase 7. Parity not claimed.

## Phase 3 parity update (2026-12-12)

- Migration 0016: leave kind check dropped (kinds are data), leave_types (paid_bps, counts_worked, accrual, carryover), clock_punches, attendance_rules, flex_entries, shift_templates, shift_rotations.
- Payroll paid-leave slice: counts-worked leave cuts worked window, pay returns at rule percent. Maternity Jan 6-19 at 90 percent: gross 477419, fed 40757, net 400139. March full pay 500000 returns with no manual edit (arch9 255/0).
- Clock: hourly staff without approved time entries paid from punches. 4160 minutes = 6933 hundredths. Late past grace deducts at rule bps: 30 minutes at 100 percent = 1000, gross 137660.
- Kind overtime: night/weekend/on-call at own multipliers from tenant rule (night 250, weekend 200, gross 402000). Regular hours count kind=regular only, so no double count. Arch0 spot 222/0.
- Rostering: templates plus rotation publish (5 Jan shifts). Flex balance 90 minutes from 2 entries.
- Holidays by legal entity country: GM entity gets GM day, US entity gets US day, same tenant. This proves routing only, not Gambia payroll. Gambia is Phase 7.
- Detectors: absence_pattern and late_pattern name the employee.
- Regressions: agentcheck 34/34, livecheck ALL PASSED, acctcheck 37/37. Vet clean.
- Not done: web screens for Phase 3 APIs. New-tenant leave type seeding at signup. Parity not claimed.

## Phase 4 parity update (2026-12-12)

- Migration 0017: pay groups, pension schemes and enrollments, employee loans, statutory leave kinds, equity events, pay line splits, accrual fields on runs, worker type and date of birth on employees.
- Pay groups: a run pins one group. Workers match by pin first, else by entity, frequency, worker type (empty means any). Weekly hourly proof: 3 weekly runs pay only the floor worker, gross topped 56000 to 58000 each week (rule 725c per hour, topup mode).
- Costing splits: assignment segments end the day before the next one starts. Jan split posts 241935 to OPS and 258065 to HR (prorate 15 of 31 days, remainder to last segment). Sums tie exact.
- Pensions: schemes are data (bps, sacrifice flag). Manual sacrifice 5 percent prices 25000 pretax and 15000 employer. Auto-enrol runs inside calculate: age 30 enrolled, age 17 not, opted-out never re-enrolled. Pension file sums tie (SACRIFICE 25000/15000 count 1, AUTO same).
- Contractor: withholding is one rule expression (10 percent of taxable). FICA, FUTA, employer go to zero. Contractor totals report 1600000 gross, 160000 withholding, 1440000 net for Jan to Apr.
- Tax-free pay: excluded from taxable wage AND from employer FICA base AND from YTD taxable. Year-to-date now sums the stored taxable amount from each line breakdown, so year caps count only taxable pay (Feb employer tax-free line exact after this fix).
- Loans: fixed 10000 per month on 25000 principal recovers 10000, 10000, 5000; balance endpoint exact 0. Recovery caps by balance and by room above protected pay.
- Benefit waiting: 31-day waiting from Jan 1 pays zero in January, exact 5000 from February.
- Equity: vest 100000 on Jan 15 taxed at rule 22 percent = 22000 in other, January only; consumed flag set; event consumed once.
- Accrual: accrue posts the same legs at the accrual date; posting reverses it first (reversal carries the accrual date), so month-end accrual then pay leaves gross once. Trial balance April total 17794000 exact.
- Trial balance fixed: reversed originals and their mirrors both count, so pairs net to zero instead of leaving phantom entries. General ledger got the same status fix.
- Reports: payroll cost by snapshot codes, tax remittance ties to tax export, garnishment remittance, contractor totals, new hires (10), pension file. Payslip PDF for the worker's own line carries exact net 398195.
- Proof: factory arch10 565 passed 0 failed. Regressions: agentcheck 34/34, livecheck ALL PASSED, acctcheck 37/37, arch9 255/0, arch0 222/0. Vet clean.
- Not proven: multi-entity per-worker country tax rules inside one tenant (Phase 7), Gambia payroll (Phase 7; a statutory kind row stored as data is not Gambia proof), multi-currency report blending stays open, weekly group periods use caller-supplied dates. Web screens for Phase 4 are Phase 8. Parity not claimed.


## Phase 5-8 update (2026-12-13)

- Migration 0018: tax codes, AP policies, purchase orders and goods
  receipts, expense claims, inventory items and stock moves, payment
  runs, bank accounts and import rules, FX revaluation events, asset
  disposal fields, fiscal calendars, budget dimensions, intercompany
  loans, saved reports, attachments, webhooks, import batches, backup
  runs, ops alerts, MFA fields, session families, module permissions.
- VAT: tax codes are data (rate bps, compound, reverse charge, output
  and input accounts). Exclusive, inclusive and compound math in
  integer cents. Proof: 100000 at 2000 bps gives tax 20000 and gross
  120000; inclusive 120000 gives net 100000; compound on net 5000, on
  tax 6000 (arch11).
- Maker-checker is policy data. Creator cannot approve own bill (403);
  two distinct approvers needed at threshold: partial then approved.
  Same rule gates payment-run execute and expense approve.
- Purchasing: PO, goods receipt, bill with po_line_id, three-way match
  reports ordered 1000, received 800, billed 1000, diff 200 units and
  10000 cents exact. Big mismatch is reported, not hidden.
- Expenses: VAT split per line from its tax code. Net 10000 gives tax
  2000, total 12000. Pay posts once; second pay is 409.
- Inventory: FIFO and weighted average as data. FIFO lots 10 at 100 and
  10 at 200: issue 15 gives COGS 2000, value left 1000. Weighted
  average 150: issue 15 gives COGS 2250, value left 750. Post-COGS
  journal ties to valuation movement to the cent.
- Payment run: total 75000 exact, creator blocked, second execute
  rejected.
- FX revalue: USD 100000 at old 800000 micros is 80000, at new 900000
  is 90000, gain 10000. Same event again is 409 (no double count).
- Asset: cost 100000, life 10 months, monthly 10000. Three months
  depreciation 30000. Dispose for 90000: book 70000, gain 20000.
- Intercompany loan: 1000000 at 500 bps for 30 days gives 4110.
- Trial balance balances. Account balances exact: tax receivable 1006110
  (2000 + 1000000 + 4110), disposal gain -20000, COGS 4250, inventory
  -4250.
- Bugs found and fixed by this proof: inclusive VAT tax was recomputed
  on net (double count); nullif empty strings broke NOT NULL columns in
  PO lines, expense lines, stock moves, expense pay and payment runs;
  weighted-average issue used signed (negative) quantity; FX duplicate
  returned 500 instead of 409; budget create used the old unique key
  after migration 0018 changed it.
- Gambia (Phase 7): pack gm-2026 as data. GRA monthly PAYE table on
  gross, SSHFC NPF employee 5 percent, employer 10 percent of gross.
  Employer cost in the engine is employee FICA plus employer NPF:
  15 percent of gross. FPS 15 percent stays a tenant-added rule; the
  pack does not claim it. Proof (arch12, 177/0): band edges exact
  4165/12505/24980/41595/133270; monthly gross 500000 gives PAYE 17480,
  NPF 25000, employer 75000, net 457520; 600000 gives 34935/30000/
  90000/535065; 300000 gives 0/15000/45000/285000; 200000 gives
  0/10000/30000/190000.
- Phase 6 code is in (scoped API keys, MFA TOTP, session families,
  field masking, CSV import, webhook delivery, ops alerts, backups)
  and compiles. No exact-cent proof was run for Phase 6 flows in this
  pass except regressions. SSO OIDC/SAML/SCIM are NOT implemented (no
  IdP library in go.mod) and stay open. Chrome click-through of the
  Phase 8 screens was not done in this pass; the web build passes.
- Regressions this pass: factory arch11 72/0, arch12 177/0, arch10
  565/0, arch0 222/0; agentcheck 34/34; livecheck ALL PASSED;
  acctcheck 37/37. Go build and vet clean. Web build clean.
- Not proven: fiscal calendars per entity, period lock and year-end
  close proof, bank import exact counts, budget-by-dimension forecast
  sums, self-serve drill, seeded 100-company generator, pack
  conformance harness. Parity not claimed.
