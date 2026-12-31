# Country pack authoring guide

A country pack is JSON data, not code. The payroll engine reads the line
expressions, rates, account codes and tests from the pack. Packs live in
`apps/api/internal/pack/packs/<country>/<year>.json` and are installed per
company from Settings or with `POST /v1/packs/install`.

## File shape

| Field | Meaning |
| --- | --- |
| `key` | Unique pack key, for example `us-2024`. |
| `name`, `year`, `country`, `currency` | Display and matching values. |
| `effective_from`, `effective_to` | Date window when the pack applies (`null` = open). |
| `source` | Where the numbers come from. Cite the law or official table. |
| `status` | `draft`, `verified` or `published`. `published` needs passing tests. |
| `tax_year_start` | `{start_month, start_day}` (US: 1/1, UK: 4/6). |
| `supplemental_bps` | Flat rate in basis points for bonus/off-cycle runs. |
| `accounts` | Chart rows: `code`, `name`, `type` (asset/liability/equity/income/expense), `normal` (debit/credit). A contra account (name contains "Accumulated" or "contra") may use the opposite side. |
| `pay_elements` | Codes and kinds (`earning`, `pretax`, `deduction`, `employer_cost`). |
| `lines` | Statutory lines in run order (see below). |
| `journal_mapping` | Posting targets (`wages_expense`, `employer_tax_expense`, `wages_payable`, `payroll_tax_payable`). Every code must exist in `accounts`. |
| `payment_scheme` | Bank file scheme: `ACH`, `BACS`, etc. |

## Lines

Each line has `code`, `name`, `expression`, `side` (`worker`, `employer`,
`both`), `base` (`taxable` or `gross`), `order`, `cumulative`, `account_code`,
`tax_group`, `slot` (`federal`, `state`, `fica`, `futa` or empty),
`exempt_flag` (`fed_exempt`, `fica_exempt`, `state_exempt`, `futa_exempt`),
optional `before_tax`, `mirror_employer`, `trailing_employer_share_bps` and
`condition`.

Expressions are small formulas over cents and facts, for example
`min(max(ytd_after_cents - 16860000, 0), gross_cents) * 620 / 10000`.
Do not use floating point. Common inputs: `gross_cents`, `taxable_cents`,
`annual_gross_cents`, `pay_periods`, `ytd_*_cents`, `tytd_*_cents`,
`period_number`, `employee_count`, `tenant_headcount`, `federal_allowances`,
`extra_withholding_cents`, `guaranteed_net_cents`, `filing_status_married`,
`filing_status_head`.

## Tests are part of the pack

Every line carries `tests`: `{input, want, name?}` cases. Pack install and the
CI pack suite evaluate each line against these cases. A pack with a failing
test must not be marked `published`.

## Guard rails (CI)

`internal/pack/pack_guard_test.go` checks every shipped pack:

- each account has a valid type and the normal side that matches it (contra
  accounts excepted);
- account codes are unique;
- every `journal_mapping` value and every line `account_code` exists in the
  pack chart;
- every line has a known `side`; income tax lines carry an account or slot.

## Adding a pack or a new tax year

1. Copy the previous year file to `packs/<country>/<year>.json`.
2. Update `key`, `year`, `effective_from`, `source`, numbers and tests.
3. Run `go test ./internal/pack/... ./internal/payroll/...`.
4. Set `status` to `published` only after a tax professional signs off the
   source and tests. Record the sign-off in `docs/engineering/PRO_REGISTER.md`.
