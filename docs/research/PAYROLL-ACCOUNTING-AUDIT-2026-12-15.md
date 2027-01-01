# Payroll and Accounting Audit — 2026-12-15

Scope: payroll (`apps/api/internal/payroll`) and accounting (`apps/api/internal/accounting`), plus their HTTP routes (`apps/api/internal/httpapi/httpapi.go`, `phase34_routes.go`, `payroll47_routes.go`, `phase5_routes.go`, `phase511_routes.go`). Compare completeness to competitors, find fields the user is asked to enter that the system should manage, find control gaps, find confusing or noisy UX, and cover filing.

## 1. Completeness vs competitors

Source: `docs/research/COMPETITOR-RESEARCH.md` (sections B, G, H, K) and `TODO.md` parity plan (Phases 3-5, 7-8). Verdicts are Meet / Partial / Miss.

### Payroll — Meet (Flow has the same core job)
- Payroll runs with tax tables (integer cents, deterministic).
- Pay run states draft → calculated → pending approval → approved → posted → paid / voided, with lock after posting.
- Proration: mid-period hire, exit, unpaid leave, FTE. Golden tests.
- Overtime law as data (daily/weekly thresholds, multipliers per day type).
- Shifts/roster, clock in/out, timesheet approval controls pay.
- Leave types as data with paid % rules, accrual, caps, carryover.
- Statutory leave pay (sick/family) with own tax flags.
- Benefits (plans, enrollments fixed/%gross/%taxable, annual caps).
- Garnishments (priority order, per-period/total caps, net-pay and garnishment floors as rules).
- Recurring pay components (%base/%gross).
- Off-cycle/bonus/retro runs with supplemental flat tax (US 2200bps seed).
- Departments, managers, job titles, role history.
- Documents with expiry alerts, onboarding steps, profile changes with approve-applies.
- Public holidays as data.
- Leave accrual from rule params.
- Bank payment files (ACH/BACS/SEPA/mobile/cash/cheque from rule `payment_file_format`).
- Tax export and year-end form data (W-2/P60 fields).
- Correction runs (reverse posted run with compensating run).
- Payroll journal mapping (rule `payroll_journal_mapping`, US pack codes fallback).
- Pay groups per entity/currency/frequency/worker type.
- Costing allocation (department/cost center/project, mid-period split).
- Contractors (withholding per rule data).
- Statutory payments (minimum wage floor per country rule).
- Pensions (schemes, % splits, salary sacrifice, auto-enrol by age/earnings, opt-out, files).
- Benefits deep (elections, waiting periods).
- Loans/advances (recovery per period, balance never negative).
- Expenses through payroll (tax-free vs taxable flags).
- Garnishment priority order as data + remittance report.
- Off-cycle runs per group/type.
- Payslips PDF + portal, year-end forms per pack as templates.
- Payment files schemes as data, sums tie to net total.
- Payroll accrual journals (accrue before pay date, reverse on pay).
- Equity/stock elements (vest events, tax per rule).
- New-hire report + tax remittance reports.
- Payroll reports (cost per department/cost center, tax summary).
- Attendance, timesheets, rostering, shift templates/rotations/on-call.
- Holiday calendars per country/region/entity.
- Overtime law as data.
- Flexitime balances.
- Absence alerts.
- Country rules draft until a person signs.
- Benefits and pension records.
- Loans and garnishments deduction flow.
- Invoices, payments and books (accounting).
- Period close and audit trail.
- Agent cannot approve, post or pay money (service guards).
- Audit writer on every mutation.

### Payroll — Partial (basic form, less depth than rivals)
- Global tax engine / global rules (SAP, Oracle, Deel, Remote, Oyster, Papaya) — only US + UK packs plus Gambia (in progress); country rules start as draft and need a signed source.
- Tax filing done for the firm at scale (ADP, Paychex) — Flow calculates and reports; Flow does not file for you. Honest: export-only.
- On-demand earned wage access (Dayforce) — not present.
- Guided employee enrolment (Gusto) — benefits data only, no shop.
- Multi-entity payroll: US + UK + Gambia entities still open per Phase 4 note (per-worker country tax inside one tenant not proven).
- Weekly/biweekly pay groups use the calendar periods passed in (no auto `PeriodForDate`).
- Multi-currency report blending (no single currency column).
- Retro pay deep (backdated raise, tax in correct period per rule, journals by reversal only) — only basic.
- Fiscal calendars as data per entity (Phase 5 open).
- Period lock + year-end close proof (Phase 5 open).
- Receivables deep (recurring invoices, credit limits, dunning levels as data, terms per party) — partial.
- Bank deep (multiple accounts per entity, import formats as data, auto-match rules, unmatched queue) — partial.
- Budgets vs actuals by dimension, rolling forecast, cashflow forecast — partial.
- Reports library (custom builder, saved filters) — partial.
- Attachments on journals/invoices/bills — partial.
- Fine-grained roles per module + field masking (bank, salary) — partial (role ranks exist; field masking partial).
- Import/export wizard (CSV) — partial.
- Webhooks — partial.
- Notifications center — partial.
- Data rights (tenant export/delete) — partial.
- i18n — partial.
- Accessibility + phone-size self-service — partial.

### Payroll — Miss (Flow does not have it)
- Tax filing at scale (EOR partners, filing done for the firm).
- Native mobile apps.
- Bank-feed network (Xero claim: 21,000+ banks).
- Native e-sign engine (signed PDFs only).
- PEO service / co-employment (Justworks, TriNet, Paychex, Insperity).
- EOR legal entities in 90+ lands (Deel, Remote, Oyster, Multiplier).
- Predictive people analytics.
- On-demand earned wage access.

### Accounting — Meet
- Chart of accounts (codes, types, normal balance, hierarchy, per tenant).
- US starter chart in the pack; customer can edit freely.
- Journals draft → posted → reversed; per-tenant/per-period numbering.
- Double-entry invariant enforced in transaction and by tests.
- Idempotent posting keys.
- Invoices (AR) draft → sent → paid/partial → void; numbering per tenant.
- Bills (AP) draft → approve → post (AP journal) → pay; mapping-driven.
- Payments (allocation, partial, overpay guard); records only (no money movement).
- Credit notes (draft → issue, reduce invoice remaining).
- Opening balances (balanced vs opening equity).
- Manual journal entry UI (Dr/Cr account and amount).
- Parties (customers/vendors).
- Payroll posting (approved pay run creates journal).
- Reports: trial balance, GL, P&L, balance sheet, AR/AP aging, cash flow.
- Period close checklist (balanced, no draft journals, reports run; force-lock).
- VAT/GST/sales tax deep (tax codes as data, multi-rate, reverse charge, return data report, tax journals per code).
- Payables deep (approval chains by amount via policy data, payment runs).
- Purchasing (POs, goods receipt, 3-way match).
- Expenses (claims, receipt metadata, approve, pay via bank file or payroll, VAT split per line).
- Inventory (items, stock moves, valuation FIFO/weighted avg as data, COGS journals).
- Fixed assets deep (components, disposals with gain/loss, register reports; accounts from mapping data only).
- FX deep (realized/unrealized gains, month-end revaluation).
- Consolidation (group TB, inter-company elimination, FX translation).
- Dimensions on every journal line (department, cost center, project, entity).
- Maker-checker above thresholds (policy data).
- Periods open/close/lock (reject posting into locked period).
- Accounting + reports pages (FX, budgets, fixed assets, bank rec, opening balances, party and recurring forms).

### Accounting — Partial
- Fiscal calendars as data per entity.
- Period lock + year-end close proof (backdated journal rejected, reversal works) — proof open.
- Receivables deep (recurring invoices, credit limits, dunning levels as data, terms per party) — credit limits wired; recurring/dunning partial.
- Bank deep (multiple accounts per entity, import formats as data, auto-match rules, unmatched queue) — import CSV wired; multi-account/auto-match partial.
- Budgets vs actuals by dimension, rolling forecast, cashflow forecast — partial.
- Reports library (custom builder, saved filters) — partial.
- Attachments on journals/invoices/bills — partial.
- Dimensions reporting depth (Sage Intacct) — partial.
- Multi-entity consolidation at ERP scale (NetSuite) — partial.

### Accounting — Miss
- Bank-feed network (Xero claim: 21,000+ banks).
- Native mobile apps.
- Predictive analytics.

## 2. Fields the user is asked to enter that the system should manage

Principle: ask the user only for facts only they know. Everything else (IDs, status, dates of record creation, computed flags, sequencing) must be set by the system and never exposed as input.

### 2.1 Status on create / user-set status
- `payroll.ConfirmationInput.Status` (`payments2.go`) accepts `paid|partial|failed|pending` from the caller when recording payment confirmations. The bank result should be recorded by a separate "record result" action with audit, not a free status string. Risk: marking a failed payment as paid by hand.
- `payroll.PermitInput.Status` (`permits.go`) accepts a status string on work-permit create. Status should follow document expiry and verification, not a typed value.
- `payroll.PensionEnrollmentInput.Status` (`phase4.go`) accepts optional `status`. Should default to `active` by system rule; ending is a separate action (already `EndEnrollment` pattern exists for benefits).
- `httpapi` route `POST /v1/onboarding-steps` accepts `Status` from caller (`hr` side, but affects payroll onboarding). Already flagged in HR audit.
- `httpapi` route `POST /v1/time-entries` accepts `Status` (`pending|approved|rejected`) via variadic. Already flagged in HR audit; payroll consumes approved time only.
- Pay run `Status`, journal `Status`, invoice/bill `Status`, VAT filing `Status`, period `Status` are system-managed (good). No input struct exposes them for create (good), except the items above.

### 2.2 Dates that should be system-set or guarded
- `payroll.EnrollmentInput.EffectiveFrom` defaults to today if empty (good), but caller can set any past date. Past effective dates rewrite benefit history. Should require a reason and manager role, or default to next pay period.
- `payroll.GarnishmentInput.EffectiveFrom` same concern.
- `payroll.EmploymentInput.EffectiveFrom` defaults to today (good).
- `accounting` `CreatePeriod` accepts free start/end dates; overlap check exists (good). But past-dated periods and future periods are not bounded.
- `JournalLineInput` has no date (good, journal date is header-level).
- `PayrollInputInput.PeriodStart/PeriodEnd` are free dates. Should be validated against an existing pay cycle; an input outside any cycle is silently stored and may never be consumed.

### 2.3 IDs that should be resolved, not typed
- `payroll.EnrollmentInput.EmployeeID`, `GarnishmentInput.EmployeeID`, `ComponentCreateInput.EmployeeID`, `EmploymentInput.EmployeeID`, `PayrollInputInput.EmployeeID`/`EmploymentID`, `PermitInput.EmployeeID` are raw UUID strings. Web forms must present pickers, never free text.
- `accounting.JournalLineInput.AccountCode`, `DocLineInput.AccountCode`, `TaxCodeCode` are raw code strings. Should be pickers from the chart of accounts / tax code list. Free text leads to "account not found" errors at post time.
- `accounting.DocLineInput.PartyID` raw ID; prefer `CreateInvoiceWithParty` with resolved party.
- `payroll.StructureInput.Lines[].ComponentCode` raw code; should be picker from component library.

### 2.4 Computed flags / system-managed fields
- `payroll` `AutoApprove` on `PayrollInputInput`: system sources (attendance/shifts/overtime/leave) may pre-approve at create; manual/agent need a human approve step. The flag is caller-controlled. A caller can set `auto_approve=true` on a `manual` source and skip the human gate. Should be: only system sources may auto-approve; manual/agent always pending. (Verify service enforces: currently `if in.AutoApprove && (src == "attendance" || ...)` — manual/agent not in list, so manual cannot auto-approve. Good. But `agent` source is in `inputSources` and could create inputs; agent-created inputs stay pending unless auto-approve allowed — agent source not in the auto-approve allow-list. Good.)
- `PayrollInputInput.Source` accepts `agent` as a source. An agent can create payroll inputs (pending). That is intended (agent proposes), but the input is not a draft action in the approval queue; it is a pending payroll input. Ensure it is visible and requires a human approve. (Service has `ApprovePayrollInput` with agent guard. Good.)
- `EmployeeView.PossibleDuplicate` is system-computed (good). No input exposes it.
- `created_at`, `updated_at`, `created_by`, `approved_by`, `approved_at`, `tenant_id`, `id`, `journal_id`, `consumed_run_id` appear only in views and audit writes (good). No input struct exposes them (good), except none found.
- `payroll` `ComponentDef.IsLibrary`, `Active` are system/view (good, not in create input except Active set true on create).

### 2.5 Over-asking in forms (things the system can derive)
- `payroll.ComponentCreateInput.TaxFree` bool: user can request tax-free treatment. Guarded: `guardTaxTreatment` refuses any user tax_free attempt (law exempts, not user). Good. But the field is still in the input; web should not expose it, or expose as read-only "tax treatment set by country rule".
- `accounting.DocLineInput.Quantity` is a decimal string parsed by `parseDecimal100`. Web must use a number input and format; free text risks parse errors.
- `accounting.JournalLineInput.DebitCents`/`CreditCents`: user enters cents. Web must convert from major units or label clearly (same money-input concern as HR).
- `payroll` `BenefitInput`/`ComponentInput` amounts are cents; same concern.
- `accounting.CreateInvoice` `send bool`: posting at create time. Agent cannot send (guarded). Human can. But mixing draft vs sent in one call is a UX foot-gun: a misclick posts AR and a journal. Consider separate "create draft" then "send" action. (Service supports send=false draft. Good. But route passes send through; web must make the difference clear.)
- `accounting.CreateBill` has no send flag (draft only, good). Approve+post is separate (good).
- `payroll.CreateRun` run_type free string validated against `ValidRunTypes` (good).
- `payroll` `AdjustmentInput` kinds validated (good).

### 2.6 Filing inputs
- `payroll.PrepareFiling` takes `packKey` (raw string) and `year`. Pack key should be a picker from installed packs, not free text. Service validates via `pack.LoadPack`. Good, but web should list installed packs.
- `accounting.CreateDraftVATFiling` takes `from`, `to` dates and `note`. Dates validated. Good.
- `accounting.FileVATFiling` requires a `reference` (tax office receipt). Good — system does not fabricate a receipt.

## 3. Control gaps (users get too much)

### 3.1 Role enforcement on routes
Payroll routes in `pay()` (`httpapi.go`) lack `RequireRole` on several mutating endpoints:
- `POST /v1/pay-cycles` (create cycle) — no role check. Any member can create pay cycles. Should require admin.
- `POST /v1/pay-adjustments` (create adjustment) — no role check. Any member can add pay adjustments. Should require manager (or at least member for own input via payroll inputs).
- `POST /v1/pay-runs` (create run) — no role check. Any member can draft a run. Should require manager.
- `POST /v1/pay-runs/{id}/calculate` — no role check. Any member can calculate. Should require manager.
- `GET /v1/pay-runs`, `GET /v1/pay-runs/{id}` — no role check. Any member can read runs (includes pay amounts). Should require at least manager, or mask amounts for plain members. (Sensitive pay data.)
- `POST /v1/pay-runs/{id}/approve` and `/post` require manager (good).
- `POST /v1/pay-runs/{id}/payment-file` (in payments2) — agent blocked; role? Need verify. (Service blocks agent; route role not seen.)
- Accounting routes in `acct()` (not fully read) — need audit of which mutations lack role checks. From `phase34_routes.go`: `POST /v1/bills/capture` requires manager (good); `POST /v1/bank-imports/csv` uses `GuardModule` not `RequireRole` (may allow any member). Need verify `acct()` routes.

Accounting has better coverage: `PostJournal`, `ReverseJournal`, `ClosePeriod`, `ReopenPeriod`, `IntercompanyElimination` block agent and require manager where seen. But `CreateAccount`, `CreatePeriod`, `CreateInvoice`, `CreateBill`, `RecordInvoicePayment`, `RecordBillPayment`, FX, assets, budgets, recurring, opening balances, bank accounts/rules, connectors — role checks not verified in this audit (service-level only). Recommend a route-by-route role audit.

### 3.2 Agent guards
Payroll agent guards present (good) in:
- `PaymentFileForRun` (agent cannot make payment files).
- `PrepareFiling`, `SubmitPreparedFiling` (agent cannot prepare/submit filings).
- `Calculate` (agent can prepare only up to approval limit; larger runs require a manager).
- `ApprovePayrollInput` (agent cannot approve).
- `arrears`, `settlement`, `payments2`, `inputs` (agent guards seen).
- `PayrollInputInput` with `agent` source stays pending (good).

Payroll agent guards missing / unclear:
- `CreateRun` / `CreateRunForGroup` — no agent guard in service. Agent can create a run shell (draft). That is intended (agent prepares), but there is no approval-limit check at creation (only at calculate). Acceptable, but document.
- `CreateAdjustment`, `CreateEnrollment`, `CreateGarnishment`, `CreateComponent`, `CreateComponentDef`, `CreateEmployment`, `CreateBenefitPlan`, `CreatePayrollInput` — no agent guard. Agent could create benefits, garnishments, components, employments, adjustments. If these are meant to be agent-proposable, they should go through the draft/action queue, not direct writes. Currently direct service writes. Either add `noAgent` (if human-only) or route through agent actions (if agent-proposable). This is a control decision needed.
- `CreateCycle`, `UpsertCalendar`, `SetAttribute`, `UpsertLeaveType`, `AssignStructureToTarget`, `SetApprovalLimits`, `SetRetention` — no agent guard seen. Admin settings should be human-only (`noAgent` + admin role).

Accounting agent guards present (good) in many mutations (PostJournal, ReverseJournal, ClosePeriod, ReopenPeriod, IntercompanyElimination, CreateInvoice send, VAT filing, filing prep, disputes, connectors, writeoff, revrec, etc.).
Accounting agent guards missing / unclear:
- `CreateAccount`, `CreatePeriod`, `CreateInvoice` (draft), `CreateBill`, `RecordInvoicePayment`/`RecordBillPayment`, credit notes, opening balances, FX reval, assets, budgets, bank accounts/rules/import, recurring, expenses, POs/GRNs, items/moves, connectors config, saved reports, attachments — need verify each has an agent guard or is intentionally agent-allowed. From the agent-guard count (32 matches in accounting) many are covered, but not all functions. Recommend a function-by-function check against the agent tool catalog.

### 3.3 Tenant isolation
- All queries use `tenant_id=$1` with `httpx.TenantID(ctx)` (good).
- RLS policies exist on new tables (good).
- `entityScope` limits members to one legal entity (good).
- Cross-tenant references: need verify all foreign keys are tenant-scoped (e.g., `party_id` on invoice, `purchase_order_id` on bill, `po_line_id` on bill line). Spot checks show `tenant_id` filters on main tables; join tables need verify.
- `orgCurrency` reads `tenants` by id = tenant (good).

### 3.4 Sensitive data
- Bank numbers stored masked (last 4) plus sealed full numbers (good).
- Salary/pay amounts: any member can read pay runs (if no role check). Sensitive. Should be manager+.
- `custom_fields` on accounting parties / employees not masked (same as HR).
- Audit log captures before/after for journals (good).

### 3.5 Rate limiting / abuse
- No rate limit on pay run creation, invoice/bill creation, journal posting. A member could spam. Consider per-user rate limits on write endpoints (same as HR).

## 4. Confusing or noisy UX

### 4.1 Duplicate status paths
- `payroll` run status changes via approve/post/void/reverse (separate actions, good). But `Calculate` can be called on `draft` or `calculated` runs (recalculation). Two ways to "fix" a run: recalculate vs void+new. Web must make recalculation vs void clear.
- `accounting` invoice status: `CreateInvoice` with `send=true` jumps draft→sent and posts AR in one call. Web must make "save draft" vs "send" explicit (button labels), otherwise a user posts AR by accident.

### 4.2 Money units
- Money is integer cents (good). But `AnnualCents`, `AmountCents`, `UnitCents`, `DebitCents`, `CreditCents`, `BonusCents` naming is inconsistent across modules. UI must convert to major units or label "in cents". Risk of user entering 5000 meaning $5000 but system reads $50.00. Need consistent money input components (same as HR).

### 4.3 Date formats and IDs
- All dates are YYYY-MM-DD strings. Web must use date pickers.
- IDs (employee, account, party, PO line) must be pickers, not free text. Free-text account codes are the main source of "account not found" errors.

### 4.4 Quantity as decimal string
- `DocLineInput.Quantity` is a decimal string (`"1"`, `"1.5"`). Web must use a number input and format. Inconsistent with money-as-cents (quantity is a float-ish decimal). Consider storing quantity as integer hundredths internally (already `parseDecimal100`), and expose as number.

### 4.5 Notifications noise
- `RunAgentDetectors` (hourly ticker) inserts a notification per finding per tenant per run, deduped by (tenant, kind, body, unread). HR audit recommends daily, not hourly, for HR findings. Same applies to payroll/accounting findings (missing bank details, overdue invoice chase, unbalanced draft journal, period-close reminder). Recommend daily for non-urgent findings; hourly only for urgent (unbalanced journal, overdue invoice).

### 4.6 Period coverage gaps
- `periodLocked` returns "no accounting period covers the posting date" only if periods exist. If no periods exist, posting is allowed (legacy). This is confusing: a tenant that never created periods can post anywhere; one that created periods gets hard errors. Web should prompt "create your first accounting period" and default-create one on tenant setup.

### 4.7 Filing status honesty
- `FilingPrepView.Status` is `prepared|submitted_local|rejected_local`. `SubmitPreparedFiling` only records a local submission state; no network call is made unless `FLOW_FILING_ENABLED=true`. The UI must say plainly "recorded locally — send to the tax office outside Flow" to avoid the impression that Flow filed taxes. (Code comment says this; web must match.)

### 4.8 Payment file schemes
- Scheme comes from rule `payment_file_format` params. If the rule is absent, default is `ach`. A tenant in the UK or Gambia that never set the rule gets an ACH file. Web setup wizard must set the scheme from country pack, or prompt. (Pack install should set `payment_file_format`.)

### 4.9 VAT filing vs payroll tax export
- Two separate filing surfaces: `vat_filings` (accounting VAT return) and `filing_preparations` (payroll tax filing per pack). Both are "filing" but different offices. Web navigation must label them clearly ("VAT return" vs "Payroll tax filing") to avoid confusion.

## 5. Filing and year-end

### 5.1 Payroll filing (export-only, honest)
- `TaxExport` produces per-employee YTD gross, taxable, federal, state, FICA, employer, net. Year-end forms (`YearEndForm`) map to W-2/P60 fields as data.
- `PrepareFiling` builds filing data, checks readiness (pack published, at least one employee with pay, totals tie), hashes content, stores one record per (pack, year). Agent blocked.
- `SubmitPreparedFiling` records local submission only; requires `FLOW_FILING_ENABLED=true`. No network call. Receipt = stored content hash.
- Honest gap: no actual submission to a tax office. Post-launch item (owner decision: "Flow has no countries to file to yet").

### 5.2 VAT filing (export-only, honest)
- `CreateDraftVATFiling` saves draft VAT return for a date range from `VATReturn`. Agent blocked; requires manager role.
- `FileVATFiling` marks draft as filed with a tax office reference (required, max 200 chars). Filed return never changes; correction needs a new filing. Agent blocked.
- Honest gap: no submission to a tax authority; reference is typed by the user. Good — Flow does not fabricate receipts.

### 5.3 Year-end forms
- `YearEndForm` returns one employee's year-end form data (wages, gross, federal/state/FICA tax, employer cost, net). Data only; official form layout is tenant template data. Good.

### 5.4 Filing gaps
- No filing calendar auto-generated from country pack (filing calendar report exists but is data-driven from pay runs).
- No multi-country consolidated filing (one tenant, many entities) — partial.
- No e-filing / submission connector — deferred (owner decision).

## 6. Recommended fixes (priority order)

1. Add `RequireRole` to payroll write routes that lack it: create cycle (admin), create adjustment (manager), create run (manager), calculate (manager), read runs (manager or masked). (High, security/privacy)
2. Audit accounting `acct()` routes for missing role checks; add manager/admin as appropriate. (High)
3. Decide and document agent writability for payroll entities (enrollments, garnishments, components, employments, adjustments, cycles, calendars, leave types, structure targets, approval limits, retention): either `noAgent` (human-only) or route through agent draft actions. (High, security)
4. Add `noAgent` to payroll admin settings (`UpsertCalendar`, `SetAttribute`, `UpsertLeaveType`, `AssignStructureToTarget`, `SetApprovalLimits`, `SetRetention`, `CreateCycle`). (High)
5. Remove user-set `Status` from `ConfirmationInput`, `PermitInput`, `PensionEnrollmentInput` (and onboarding steps route); default system-set. (Medium, correctness)
6. Guard `PayrollInputInput.AutoApprove` so only system sources may auto-approve (already mostly; verify and document). (Medium)
7. Make `CreateInvoice` send flag explicit in web: separate "save draft" and "send" actions; label clearly. (Medium, UX)
8. Consistent money input components (major units ↔ cents) across HR, payroll, accounting. (Medium, UX)
9. Require pickers (not free text) for account codes, tax codes, party IDs, PO line IDs, component codes, employee IDs in web forms. (Medium, UX)
10. Run detectors daily for non-urgent findings (overdue invoice, period-close reminder); keep hourly for urgent (unbalanced journal). (Low, noise)
11. Prompt/default-create first accounting period on tenant setup. (Low, UX)
12. Set `payment_file_format` from country pack on install; prompt in setup wizard. (Low, UX)
13. Label filing surfaces clearly ("VAT return" vs "Payroll tax filing"); state "recorded locally" plainly. (Low, UX)
14. Add per-user rate limits on write endpoints (pay runs, invoices, bills, journals). (Low)
15. Verify cross-tenant scoping on all join tables (party, PO, PO line, tax code). (Medium, security)

## 7. What is already good (do not touch)

- Money in integer cents throughout; deterministic; tested.
- History never overwritten (correction runs, reversals, leave cancellations keep rows).
- Agent never approves, posts or pays (service guards on approve/post/pay/file/prepare).
- Double-entry invariant enforced in transaction and by tests; unbalanced postings cannot exist.
- Idempotent posting keys; retry never double-posts.
- Period lock rejects journals into locked periods.
- Pay run states with lock after posting; correction via compensating run.
- YTD and tax-year-to-date caps from prior runs (voided/reversed excluded).
- Country rules draft until signed.
- Payment files deterministic text from posted runs only.
- Filing is export-only and honest (no fabricated receipts).
- Audit writer on every mutation.
- RLS on tenant tables.
- Agent HR/payroll reads only in safe areas.
- Permissions checked in service layer, not only routes (mostly).

## 8. Open questions for the owner

- Should a plain member be allowed to read pay runs (amounts), or only managers? (Recommend managers only; mask for others.)
- Should agents be allowed to create payroll entities (enrollments, garnishments, components, employments) directly, or only propose via draft actions? (Recommend propose-only, human approves.)
- Should `CreateInvoice` allow posting (send=true) in the same call, or always create draft then send separately? (Recommend separate for safety.)
- Should the detector run be hourly or daily for payroll/accounting findings? (Recommend daily for non-urgent.)
- Should accounting periods be auto-created on tenant setup, or require an admin to create them? (Recommend auto-create current + next from country fiscal calendar.)
- Should payment file scheme default to the country pack's value, or require explicit setup? (Recommend pack default + prompt.)
- Is tax filing at scale (actual submission) in scope post-launch, or permanently out? (Owner decision already: defer until countries to file to exist.)
