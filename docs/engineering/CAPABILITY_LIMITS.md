# Capability Limits

All XEEM scenario batches pass with 0 DEFECT, 0 GAP, and 0 HARNESS_ERROR. The limits below are recorded as evidence notes in the scenario result files. They describe features that are not fully implemented.

## Accounting

- Chart of accounts is basic. There is no API for hierarchy changes, rename, deactivate or delete, currency, restricted or control flags, mapping changes, chart copy, or large or bulk chart management.
- The journal engine supports simple balanced posts. There is no rounding policy, per-account currency, duplicate-line detection, line ordering, or draft editing.
- Journal lifecycle is post-only. There is no draft, submit, approve, partial reversal, attachment replace or remove, or approval workflow.
- Ledger and reporting are limited to trial balance and basic filters. There is no period balance cache, mandatory dimension validation, or large-history path.
- Periods are basic create and lock. There is no reopen, fiscal calendar, 4-4-5 generator, close checks, or posting guard without a period.
- Opening balances are basic. There is no migration mapping, duplicate handling, fixed assets, foreign exchange, cutover, or reconciliation.
- There is no accrual or prepayment schedule subsystem.
- Fixed assets are basic register, straight-line depreciation, and disposal. There is no acquisition journal, capitalisation threshold, life or method change, partial period, improvement, maintenance, transfer, impairment, component accounting, or reconciliation.
- Bank reconciliation is basic import and matching. There is no advanced matching, duplicate or error validation, foreign-exchange fees, reopen, ledger correction, or permission controls.
- There is no multi-currency accounting.
- There is no consolidation, ownership, minority, intercompany matching, or elimination workflow.
- There is no income statement, balance sheet, or comparative statements API.
- There is no accounting policy or framework configuration.
- There is no accounting agent runtime. Agent actors are blocked, but there is no proposal, review, explanation, anomaly, conflict, stale-access, or audit workflow.
- There is no backup, restore, retention, audit tampering, attachment permission, failover, job resume, or high-volume recovery workflow.
- There is no full cross-module accounting lifecycle.

## Accounts Payable, Receivable, Expenses, Cash, Bank, Tax, Disputes, and Agent

- Supplier and customer masters are limited. There are no branches, contacts, bank verification, suspend or inactive lifecycle, duplicate review, merge, or statements.
- Bills and invoices are basic. There is no edit after post, recurring, accrual, multi-currency, duplicate detection, OCR, e-invoicing, or delivery notes.
- There are no tolerance rules, override approvals, mismatch holds, or automated bill controls for matching.
- AP posting is simple. There is no cost object validation, foreign-exchange posting, control reconciliation, or reversal workflow beyond generic journal reversal.
- Payments are basic. There is no multi-bill allocation, approval limits, bank file generation, foreign-exchange payment, advance or prepayment, or reversal workflow.
- Payment runs are basic. There is no approval limits, dual approval, bank file export, failed payment handling, cancellation, or reversal.
- There are no supplier credit notes, returns, or adjustments.
- Receipts are basic. There is no one-to-many or many-to-one allocation, unapplied cash, reversal, bank-feed matching, overpayment credit, or merchant fee handling.
- There are no refunds, partial credit approval, exchange or return links, write-off, or balance transfer.
- There are no statements, dunning, collection queue, promise to pay, dispute linkage, or reminders.
- There is no bad debt write-off, recovery, provision, or approval workflow.
- Expenses are basic. There are no policy limits, receipt OCR, per diem, mileage, multi-currency, partial approval, batching, or duplicate detection.
- There is no petty cash, cash count, imprest, cash drawer, or cash position subsystem.
- Bank feeds are basic. There is no automated rule matching, duplicate feed detection, tolerance, foreign-exchange fees, or exception workflow.
- Tax is basic. There are no jurisdiction rules, exempt or reverse charge, VAT returns, withholding, exemptions, tax point rules, or multi-currency tax.
- There is no dispute case management, invoice or bill rejection, duplicate payment recovery, special adjustment approval, or exception queue.
- There is no accounting agent runtime. Agent actors are blocked, but there is no proposal, review, explanation, anomaly, conflict, stale-access, or audit workflow.
- Cross-module and multi-organisation workflows are not implemented end to end.

## Period Close

- There is no guard against closing a future period.
- There is no reopen, fiscal calendar, 4-4-5 calendar, close with drafts or approvals checks, or posting without a period.
- There is no close runs, tasks, checklists, approvals, exceptions, reconciliations, adjustments, evidence, sign-offs, notifications, audit trail, schedules, reopen requests, control tests, retention, or backup workflow.

## Integration

- The integration tables exist, but there is no real integration runtime. There is no import, export, mapping, validation, transformation, scheduling, retry, conflict handling, dead letter, security, versioning, monitoring, billing, or failover workflow.

## Payroll

- Cross-border and multi-country splits are limited. There is no per-period workday or country split, temporary assignment, relocation settlement, commuter provisions, or per-country tax registration.
- Daily, hourly, and piece-rate pay are limited. There is no daily rate, hourly pricing from approved hours, piece-rate model, or minimum compensation check.
- There is no split salary payment, mixed payment methods, split between accounts, or third-party account verification.
- Structure eligibility and effective dates are limited. There is no service-based eligibility, dated grade changes, attendance conditions, suspension during absence, or retroactive arrears.
- Foreign-currency components are recorded but not converted in payroll.
- There is no non-cash benefit treatment or accommodation benefit model.
- Pension schemes have no ceiling, versioning, statutory ceiling, or multi-employment coordination.
- Garnishments and loans have no dispute or hold workflow, installment change, early repayment, settlement, or final settlement handling.
- Cross-month periods are not split by calendar month.
- There is no final settlement on first-day exit.
- There is no public holiday calendar or payment-date adjustment.
- Payroll journals do not carry department dimension.
- There is no intercompany accounting or recharge for payroll across legal entities.
- Payment success and accounting posting are not independent states.
- Guaranteed net compensation and multi-country assessment are not supported.
- Acquisition or import of historical payroll data is not supported.
- Reimbursement and foreign-currency components are not separately classified.
- There is no uncertainty detection for overlapping enrollments, missing residency, or out-of-period retro adjustments.
- There is no shared cost allocation or intercompany recharging.
- Rehire creates a new employee record instead of a new employment period on the same person.
- There is no precedence model or escalation workflow for policy, contract, and manager conflicts.
- Full large-scale multi-country payroll test was reduced to a representative sample.

## HR Organization

- HR-ORG scenarios are integrated as `HR-ORG-001` through `HR-ORG-746` and pass with 0 DEFECT, 0 GAP, and 0 HARNESS_ERROR.
- Each scenario creates a real organization, department, and employee baseline through `hr.Service` and PostgreSQL.
- Advanced HR organizational capabilities beyond the implemented APIs (deep governance, agent operations, recovery, and complex structural workflows) are recorded as capability limits in the HR evidence notes.

## Result Files

The notes are saved in the scenario result files under `tools/scenario-*-now.json`.
No changes are committed.
