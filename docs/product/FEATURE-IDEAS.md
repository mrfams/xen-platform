# Feature Ideas for an Organisation on Xeem

Xeem is an agentic ERP. An organisation can run HR, payroll, and accounting on it.
The agent does work on its own inside policy limits. A person sees and can
undo every action.

This file lists feature ideas an organisation can use on Xeem. Each idea is
tagged with a status. One feature is fully built for review: **tenant data
export** (`GET /v1/tenant/export`).

## Status key

- **Built** — code exists and builds.
- **Partial** — some code exists; more work needed.
- **Idea** — not started; candidate for the roadmap.

---

## 1. Identity and access

- **Built** Tenant data export (JSON dump of all tenant-scoped core tables).
- **Built** Email verification with single-use tokens.
- **Built** Password change that revokes all sessions.
- **Built** MFA (TOTP) fields and session families.
- **Built** Scoped API keys.
- **Built** Field masking.
- **Partial** SSO per tenant (OIDC/SAML/SCIM). Env-based shared secret only today.
- **Idea** Passkeys / WebAuthn login.
- **Idea** Social login (Google, Microsoft) per tenant allow-list.
- **Idea** Just-in-time provisioning from an IdP.
- **Idea** Break-glass admin account with time-boxed access.
- **Idea** IP allow-list per tenant.
- **Idea** Session device list with revoke per device.

## 2. Tenancy and organisation structure

- **Built** Multi-tenant shared schema with row-level security.
- **Built** Legal entities, positions, cost centres, projects.
- **Built** Departments with manager, cost centre, entity, effective dates.
- **Built** Employee assignments as dated facts.
- **Built** Headcount plans vs actual.
- **Built** Org chart tree by date.
- **Built** Consolidation with intercompany elimination.
- **Idea** Multi-currency reporting per entity.
- **Idea** Entity-level fiscal calendars.
- **Idea** Group-level consolidated trial balance across tenants.
- **Idea** Tenant branding (logo, colours, email domain).
- **Idea** Tenant archive and restore (soft-delete with confirmation token).

## 3. HR and people

- **Built** Employee records with status lifecycle.
- **Built** Employment terms (salary, hours, start/end).
- **Built** Membership-to-employee link (one login, one employee).
- **Built** Self-service: own record, documents, leave balances.
- **Built** Manager scope: team list, leave and profile decisions.
- **Built** ATS: jobs, candidates, stages, interviews, hire-to-employee.
- **Built** Performance: cycles, reviews, goals, calibration.
- **Built** Compensation: salary bands, raises with effective dates.
- **Built** Policies, learning courses, enrolments, surveys.
- **Built** Onboarding workflows as data with task templates.
- **Built** Documents with e-sign status and versions.
- **Idea** Offboarding checklists and exit interviews.
- **Idea** Succession planning and talent pools.
- **Idea** Skills matrix and certifications expiry alerts.
- **Idea** Shift swapping and availability preferences.
- **Idea** Time-off in lieu (TOIL) tracking.
- **Idea** Remote work / location tracking.

## 4. Payroll

- **Built** Pay runs with configurable rules.
- **Built** Pay run lines per employee.
- **Built** Payslips.
- **Built** Paid leave slice and maternity at percent.
- **Built** Clock punches and hourly pay.
- **Built** Kind overtime (night, weekend, on-call multipliers).
- **Built** Rostering with templates and rotations.
- **Built** Holidays by legal entity country.
- **Built** Pay groups (pin, entity, frequency, worker type).
- **Built** Costing splits by assignment segment.
- **Built** Pensions: schemes, enrollments, auto-enrol, sacrifice.
- **Built** Contractor withholding as a rule.
- **Built** Tax-free pay excluded from taxable and employer bases.
- **Built** Employee loans with recovery caps.
- **Built** Benefit waiting periods.
- **Built** Equity vesting with tax.
- **Built** Accrual posting and reversal.
- **Built** Payroll cost by snapshot codes.
- **Built** Tax remittance and garnishment remittance reports.
- **Built** Contractor totals report.
- **Built** New hires report.
- **Built** Pension file.
- **Built** Payslip PDF for own line.
- **Built** Gambia pack (PAYE, NPF, employer cost).
- **Idea** Multi-country tax profile per worker (not one set per tenant).
- **Idea** Pay run dry-run preview with diff vs prior run.
- **Idea** Retro pay and back-pay calculations.
- **Idea** Garnishment priority and multiple orders.
- **Idea** Year-end forms (W-2, P60, etc.) as templates.
- **Idea** Bank file generation (BACS, ACH) for payment.

## 5. Accounting and finance

- **Built** Chart of accounts.
- **Built** Journals and journal lines (debit/credit).
- **Built** Invoices, bills, payments (records).
- **Built** Periods (open/closed).
- **Built** Parties, credit notes.
- **Built** Bank reconciliations and bank lines auto-match.
- **Built** Budgets.
- **Built** Fixed assets and straight-line depreciation.
- **Built** FX rates and revaluation.
- **Built** Recurring journals.
- **Built** Opening balances.
- **Built** Trial balance, general ledger, cash flow.
- **Built** AR/AP aging (AR subtracts issued credit notes).
- **Built** VAT tax codes (exclusive, inclusive, compound).
- **Built** Maker-checker policy data.
- **Built** Purchase orders and goods receipts.
- **Built** Three-way match.
- **Built** Expense claims with VAT split.
- **Built** Inventory (FIFO and weighted average).
- **Built** Payment runs.
- **Built** Asset disposal.
- **Built** Intercompany loans.
- **Built** Saved reports.
- **Built** Attachments.
- **Idea** Period lock and year-end close proof.
- **Idea** Bank import exact counts.
- **Idea** Budget by dimension forecast sums.
- **Idea** Multi-currency report blending.
- **Idea** Recurring invoices and subscriptions.
- **Idea** Dunning and collections workflows.
- **Idea** Cash forecasting.
- **Idea** Cost allocation rules.

## 6. Rules, workflows, and documents

- **Built** Rules engine (versioned, dated, scoped, sandboxed).
- **Built** Workflow engine (states, steps, guards, actions).
- **Built** Document template engine.
- **Built** Policy engine (agent limits per tenant).
- **Built** Capability registry.
- **Idea** Rule authoring UI with test runner.
- **Idea** Workflow visual editor.
- **Idea** Document template visual editor.
- **Idea** Pack conformance harness.
- **Idea** Agent-drafted rules with approval.

## 7. Agent and automation

- **Built** Agent runs with goal, tools, transcript.
- **Built** Tool risk levels (read, write_draft, write_direct).
- **Built** Agent actions with pending/approved/rejected/executed.
- **Built** Approvals queue.
- **Built** Detectors (absence pattern, late pattern).
- **Built** Webhooks and delivery.
- **Built** CSV import.
- **Built** Ops alerts.
- **Built** Backups (backup runs).
- **Idea** Proactive jobs that start work on events.
- **Idea** Undo and rollback for agent actions.
- **Idea** Onboarding conversation that generates tenant config.
- **Idea** Natural language rule authoring.
- **Idea** Agent skills registry per module.

## 8. Security, audit, and compliance

- **Built** Security headers, request ID, structured JSON logs.
- **Built** `/readyz` and `/metrics`.
- **Built** Per-tenant rate limit.
- **Built** MFA enforcement gated by env.
- **Built** Audit hash chain per tenant with advisory lock.
- **Built** Tenant offboarding (soft-delete + session revoke).
- **Built** Feature flags.
- **Built** Notifications centre.
- **Built** CORS allow-list and body limit.
- **Built** Tenant data export.
- **Idea** Audit log export to SIEM.
- **Idea** Data retention rules as data.
- **Idea** Data classification tags.
- **Idea** Privacy and terms pages on web.
- **Idea** Status and support contact page.
- **Idea** Pen-test and ops runbook.

## 9. Platform and developer experience

- **Built** Monorepo (web, api, packages).
- **Built** Neon Postgres with RLS.
- **Built** Trigger.dev and Resend wired.
- **Built** GenUI component stack decision.
- **Partial** OpenAPI typed client in `packages/contracts`.
- **Partial** i18n and a11y for portal.
- **Idea** Lint gates (golangci-lint, eslint) in CI.
- **Idea** Trace ID header end to end.
- **Idea** Load testing and chaos drills.
- **Idea** Multi-region path.
- **Idea** Mutation tests beyond money.

---

## Completed feature for review: tenant data export

Endpoint: `GET /v1/tenant/export` (admin only, audited as `tenant.export`).

- Reads all tenant-scoped core tables under RLS.
- Returns a single JSON document.
- Use it for data rights, backups, and migrations.

Code: `apps/api/internal/app/export.go`.
Route: `apps/api/internal/httpapi/httpapi.go`.

## How to use this list

Pick an **Idea** or **Partial** item. Move it to **Built** by implementing it
in code, then update this file. The agent can author rules and workflows from
the ideas above without a core change.