# Flow Scenario Test Report

Date: 2027-01-01

## Scope

Black-box API scenarios against the local Flow API and Postgres.
Countries: US, UK, GM, KE, TZ, NG.
Created: 6 organizations, 114 employees, 24 pay runs, 6 invoices, 6 journals.

## Result

- Checks run: **1674**
- Failed checks: **5**
- Passed checks: **1669**

## Problems found

Grouped by area. Each item is a real failed check from this run.

### tax (5)

- **[high] US:noncitizen-tax — non-citizen worker gets a different tax result**
  - Expected: different tax/net from citizen
  - Actual: same as citizen (fed=43467, fica=38250)
- **[high] UK:noncitizen-tax — non-citizen worker gets a different tax result**
  - Expected: different tax/net from citizen
  - Actual: same as citizen (fed=295267, fica=43198)
- **[high] GM:noncitizen-tax — non-citizen worker gets a different tax result**
  - Expected: different tax/net from citizen
  - Actual: same as citizen (fed=12383270, fica=2500000)
- **[high] KE:noncitizen-tax — non-citizen worker gets a different tax result**
  - Expected: different tax/net from citizen
  - Actual: same as citizen (fed=1930835, fica=0)
- **[high] NG:noncitizen-tax — non-citizen worker gets a different tax result**
  - Expected: different tax/net from citizen
  - Actual: same as citizen (fed=14810000, fica=0)

## Scenario coverage

- Setup: signup, pack install for US, UK, GM, KE, TZ, NG.
- HR: employee create, duplicate email, empty name, invalid date, terms, termination, status move, leave request, leave approval, invalid leave range, time entry, profile change request and approval.
- Payroll: monthly run, mid-month start, mid-month exit, future hire exclusion, terminated-before exclusion, no-term employee, part-time FTE, hourly worker, contractor, non-citizen, tax profile exemptions (fed/FICA/state/FUTA/all), weekly run, bonus/pretax/deduction adjustments, payslips, totals, self-approval block, second approver, post, double-post block.
- Access: employee read of pay runs and other employee salary, self salary edit, self phone edit, self term creation, self profile change, cross-organization isolation.
- Accounting: chart of accounts, party, invoice with tax, full payment, overpayment, credit note, duplicate invoice, negative invoice line, bill approve/post/pay, unbalanced journal, balanced journal, trial balance, P&L, balance sheet, period lock, FX rate and conversion, fixed asset depreciation and duplicate block, budget vs actual.

## Notes

- Exact tax numbers are checked against the signed-off test sheet for each country. A mismatch can be a pack issue or a sign-off drift.
- The non-citizen and contractor checks test whether the system changes tax treatment. A failure means the current model has no separate tax residency or contractor tax rule.
- The employee pay-run checks test data privacy. A failure means an employee role can see other workers' pay.

Raw results: `tools/flow-scenario-results.json`.