# Flow — Build Plan

Approval draft. Nothing is built until you approve.

## Goal

A working, production-grade ERP for:

1. **HR & payroll** — people, contracts, pay cycles, pay runs, payslips.
2. **Accounting & finance** — chart of accounts, double-entry ledger, invoices,
   bills, payments, periods, reports.

Plus the agentic layer: the agent owns jobs, does work inside policy, and a person
approves. Flexible by design: nothing is hardcoded to one country, industry, or company.

## Definition of done (today)

One real end-to-end flow, not a demo shell:

1. Create a company and a user. Login works.
2. Add employees with contracts and bank details.
3. Configure a rule pack (tax bands, deductions) with no code.
4. Agent detects the pay date, drafts a pay run.
5. Human approves. Pay run calculates gross, deductions, net, employer costs.
6. Payslips are generated and emailed via Resend.
7. Payroll posts a balanced journal to the ledger.
8. Create an invoice, send it, record payment. Ledger stays balanced.
9. Reports: trial balance, P&L, balance sheet, AR aging.
10. Every action is audited. Every agent action can be undone.
11. All data is tenant-isolated by Postgres RLS.
12. Tests cover payroll math, ledger balance, rules, and tenant isolation.

## Non-goals (today)

These are packs or later phases, not gaps in the core:

- Tax filing and statutory submissions
- Bank feeds and reconciliation
- Moving real money (v1 computes; it does not pay out)
- SSO, SAML, SCIM
- Mobile app
- Multiple languages
- Industry-specific objects

## Architecture (fixed)

- `apps/web` — Next.js + TypeScript. UI only.
- `apps/api` — Go. All business logic, DB access, auth, agent runtime.
- Neon Postgres — one schema, `tenant_id` on every table, RLS.
- Trigger.dev — agent runs and long jobs.
- Resend — email.
- Vercel — web hosting; Go runs as a container.

## Phases

Each phase ends with a check. No phase starts until the one before it passes.

### Phase A — Bootstrap
- Monorepo, workspaces, env template, gitignore, README
- Go toolchain (local install)
- Migration runner
- Neon project and connection

Exit check: `go build` and `next build` pass. Migrations run on an empty database.

### Phase B — Core platform
- Tables: tenants, users, memberships, sessions, api_keys, audit_log
- RLS on every tenant table
- Go: config, DB pool, auth (Argon2id), sessions, tenant guard, audit writer
- Endpoints: signup, login, logout, me
- Next: login page, app shell, dashboard

Exit check: two tenants cannot see each other's data. Test proves it.

### Phase C — Flexible core
- Meta-model: object_defs, field_defs, custom fields (JSONB, validated)
- Rules engine: versioned rules, CEL expressions, sandboxed evaluator
- Workflow engine: definitions, instances, steps, guards
- Document templates: variables, versioned
- Policy engine: per-tenant agent limits
- Capability registry: every capability has a test reference

Exit check: a rule and a custom field can be added with no code change.

### Phase D — HR & payroll
- Employees, employment terms, pay cycles, pay elements
- Pay runs, pay run lines, payslips
- Calculation engine: gross, deductions, net, employer costs, proration
- One starter rule pack (country configurable)
- Payslip document + email via Resend
- UI: employees, employee detail, pay runs, payslip view

Exit check: a pay run produces correct, rounded, tested numbers and payslips.

### Phase E — Accounting & finance
- Chart of accounts, journals, journal lines, periods
- Double-entry posting with balance and period checks
- Invoices (AR), bills (AP), payments
- Payroll-to-ledger posting
- Reports: trial balance, P&L, balance sheet, AR/AP aging
- UI: accounts, invoices, bills, journals, reports

Exit check: the ledger always balances. Reports match the journal lines.

### Phase F — Agentic layer
- Agent identities, runs, actions, approvals
- Tool registry with risk levels (read, draft, direct)
- Tools: read data, draft pay run, execute pay run, draft journal, create invoice, send email
- Policy checks before every write
- Approvals queue UI with evidence and undo
- Trigger.dev jobs for runs and schedules
- Proactive detectors: pay date near, missing bank details, overdue invoice, unbalanced journal

Exit check: agent drafts a pay run and a journal, human approves, ledger updates, action is undoable.

### Phase G — Hardening
- Tests: payroll math, ledger, rules, RLS, auth
- Seed data for a demo company
- Structured logs, request IDs, rate limiting, error format
- OpenAPI spec and typed client
- Dockerfile, deploy config, health checks
- Docs: run the system, add a pack, add a capability

Exit check: full test suite passes. A fresh clone runs with documented steps.

## Order of work

A → B → C → D → E → F → G.

Phases D and E can run in parallel after C, because both only need the core.
Phases are worked in order of dependency, never skipped.

## What I need from you

1. **Go install.** It was interrupted twice. Approve the local install (no admin).
2. **Neon.** Approve me to create the project with you, or give me the
   `DATABASE_URL` and `DATABASE_URL_UNPOOLED`.
3. **Resend key.** Can wait until Phase D. Without it, email queues in an outbox.
4. **Trigger.dev key.** Can wait until Phase F. Without it, jobs run in-process.
5. **First rule pack.** Which country do we ship first? (US, UK, or India.)

## Rules of work

- No hardcoded country, tax, or policy. Ever.
- Business logic only in Go.
- Every tenant table has `tenant_id` and RLS.
- Every capability gets a test.
- Every phase ends with a passing check before the next phase.
- Update `FLOW.md` when a decision changes.
