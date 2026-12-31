# Statutory rules: how Flow works out tax

Status: **agreed design, not built yet.** Next step is Gambia (see `docs/PRODUCTION-TODO.md` / `docs/plans/MOBILE-RELEASE-PLAN.md` Phase 7).

Scope: any organisation, any country, any size. Not only small companies.

This file is for a future agent. Read it before you touch payroll.

---

## 1. The idea in one line

One engine. Country rules are data in a table. Flow picks the rules by country and pay date. No country name in the maths.

---

## 2. Why we are doing this

Today the country is hardcoded in three places:

- `apps/api/internal/payroll/payroll.go` lines ~297-333: `if US ... else if UK ... else if GM ...`
- `apps/api/internal/pack/gambia.go`: `DefaultGambia2026()`. Gambia PAYE sits in a slot named `Federal`.
- `apps/api/internal/payroll/payroll.go` `CalcInput`: fixed slots `FederalCents`, `StateCents`, `FICACents`, `OtherCents`, `EmployerCents`.

That means:

- A new country needs a Go release.
- Names lie. A Gambia tax is called "federal tax".
- Two taxes of the same kind cannot exist in one country.
- The worker side and the company side are not modelled the same way.

---

## 3. The five parts

### 3.1 One table: `statutory_lines`

One row per line, per country, per effective period.

| Column | Meaning |
|---|---|
| `country` | 2-letter code, e.g. `GM` |
| `effective_from` | First pay date this line applies to |
| `effective_to` | Last pay date, or null = still in force |
| `code` | Stable name, e.g. `gm_paye` |
| `name` | Plain name shown on the payslip, e.g. "Income tax" |
| `order` | Run order, 10, 20, 30 ... |
| `side` | `worker`, `employer`, or `both` |
| `base` | What the line reads: `gross`, `taxable`, `pension`, a line code, or a formula |
| `brackets` | Band table as JSON, or null |
| `formula` | Small expression, or null |
| `account_code` | Ledger account for this line |
| `pack_version_id` | Which pack install made this row |
| `tests` | Cases that must pass: pay in, line out |

Build on the tables we already have: `rules` and `rule_versions` in `apps/api/internal/rules/rules.go`. They already hold `code`, `country`, `expression`, `params`, `test_cases`, `version` and `status`. We add `effective_from`, `effective_to`, `order`, `side`, `base`, `account_code`.

### 3.2 One pack file per country per year

`packs/gm/2026.json`. Data only. No Go code.

Rules for the file:

- All money in cents.
- Formulas use only: `min`, `max`, `if`, `round`, `abs`. This is the safe calculator in `apps/api/internal/rulcalc/rulcalc.go`.
- Every line has at least one test case.
- Numbers need a source: the law, the revenue authority, or an accountant. Write the source in the file.

Example shape (numbers are placeholders — do not ship them without a signature):

```json
{
  "country": "GM",
  "year": 2026,
  "effective_from": "2026-01-01",
  "source": "GRA / Income Tax Act — TO BE CONFIRMED",
  "lines": [
    {
      "code": "gm_paye",
      "name": "Income tax",
      "order": 30,
      "side": "worker",
      "base": "taxable",
      "brackets": [
        { "from": 0, "to": 5000000, "rate": 0 },
        { "from": 5000001, "to": 10000000, "rate": 10, "subtract": 500000 }
      ],
      "account_code": "2200",
      "tests": [
        { "in": { "taxable": 7500000 }, "out": 250000 }
      ]
    }
  ]
}
```

### 3.3 One installer

`InstallPack(country, file)` does this, in this order:

1. Read the file. Check the fields and the dates.
2. Run every test case through the calculator.
3. If one test fails: stop. Write nothing. Return a plain error to the admin log.
4. If all pass: write the rows in one transaction. Mark the old version closed with `effective_to`. Record the new version, its source, and a hash of the file.
5. Write an audit entry.

There is one installer. Not one per country.

### 3.4 One engine loop

Replace the `if country` chain with a loop:

1. Find the company's country.
2. Read the lines where `effective_from <= pay date` and (`effective_to` is null or `effective_to >= pay date`). Sort by `order`.
3. For each line: get its base (gross, taxable, another line, or a formula). Run brackets or the formula. Store the result under the line code.
4. Worker lines reduce net pay. Employer lines add to company cost. `both` lines do each.
5. Round to cents at the end of each line.

`CalcInput` keeps the facts (pay, dates, pension, tax group). It loses the fixed tax slots. Results become a map of line code to amount, plus the totals the payslip needs.

### 3.5 Pick by date, never by hand

- A payslip uses the lines that cover its pay date.
- The payslip stores the exact amounts and the pack version it used.
- A finished payslip never recalculates. Open a 2025 payslip in 2027: same numbers.
- New law from 1 July: add new rows with `effective_from` 1 July. Payslips before that date keep the old rows.

---

## 4. Gambia, worked

Gambia starts with one worker line: income tax (PAYE) on taxable pay.

1. I write `packs/gm/2026.json` with the real GRA bands and two or three test cases.
2. An accountant signs the test sheet. Until then the pack is `draft` and cannot run a real payroll.
3. Install writes the rows. The payslip shows "Income tax", not "Federal tax".
4. A payslip of D 30,000 is calculated before and after the change. Both must match to the cent.
5. Only after that do we delete `DefaultGambia2026` and the `GM` branch in `payroll.go`.

Social security comes later, as more lines in the same file:

- `gm_ss_worker` — worker part, side `worker`
- `gm_ss_employer` — employer part, side `employer`

Net pay drops by the worker part only. Company cost adds both.

---

## 5. Different people pay different rates

The table can hold more than one line of the same kind:

- `gm_paye_resident` — bands
- `gm_paye_nonresident` — flat rate, if the law says so

Each worker has a **tax group** on their record: `resident` or `nonresident`. The engine picks the line whose group matches.

If the group is missing: use the default line and mark the payslip "tax group missing, please check". Do not guess.

The same field covers other cases later: expat, junior, age-based, permit-based.

---

## 6. Adding taxes later

To add any tax, levy or contribution:

1. Add lines to the pack file.
2. Add test cases.
3. Install a new version.

No code change. No release. Existing payslips do not move.

---

## 7. How a new version reaches the platform

Two ways, same gate:

1. **We ship it.** New file in `packs/`, installed by the update.
2. **An admin uploads it.** The upload runs the same installer, tests first.

If a test fails, the version stays off and the admin sees a plain message plus the detail in the admin log. Users never see the raw error.

---

## 8. What changes in the code

| File | Change |
|---|---|
| `migrations/00xx_statutory_lines.sql` | New columns on rules, or a new table. Migration only, no code. |
| `internal/pack/pack.go` | `USPack`, `Install`, `InstallUK` become the generic loader. |
| `internal/pack/gambia.go` | Deleted after Gambia matches. |
| `internal/pack/packs/gm/2026.json` | New. Data. |
| `internal/payroll/payroll.go` | Delete the country chain (~297-333). Loop the lines. `CalcInput` loses fixed slots. |
| `internal/rulcalc` | Unchanged. Already safe, already has `RunTests`. |
| `internal/rules/rules.go` | Keep. Add effective dates, order, side, account. |
| `internal/httpapi` | Install and upload endpoints call the one installer. |

Keep `rulcalc` as it is. Do not add general code to formulas.

---

## 9. Acceptance checks for Gambia

Do not call Gambia done until all of these are true:

1. A Gambia payslip gives the same numbers before and after the change, to the cent.
2. `payroll.go` has no `GM`, `US` or `UK` string in the calculation path.
3. `gambia.go` is deleted.
4. The pack's test cases pass on install, and one deliberately wrong case makes the install fail.
5. An old payslip shows old numbers after a new version is installed.
6. A worker with no tax group gets the default line and a warning, not a silent guess.
7. The accountant has signed the test sheet.

---

## 10. Open questions

- Gambia: does the law split social security between worker and company, and at what rates? Needs the accountant.
- Gambia: is there a separate rate for non-residents? Needs the accountant.
- Do we keep the old `rules` UI for tenant-level overrides, or hide it until packs are stable? Not decided.
- Where do filing layouts (the tax return form) live? Separate files, later. Not payroll maths.

---

## 11. Terms

- **Pack** — one file of country rules for one period.
- **Line** — one tax, levy or contribution on a payslip.
- **Band** — a slice of pay with its own rate.
- **Base** — the amount a line works on.
- **Tax group** — which set of lines a worker falls under.
- **Effective date** — the first pay date a rule applies to.
- **Draft** — installed but not allowed on real payroll until signed.
