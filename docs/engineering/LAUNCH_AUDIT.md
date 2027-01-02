# Launch Audit Log

Last run: 2026-12-23 (contract defects fixed + scenario ledger re-run)
Status: **23 real checks PASS, 0 defects, unit tests pass. PROVEN 1011, DEFECT 0, NO_PROOF 56238. Two checks (org-structure, contract-scenarios) now run against both a pack country (GM) and a non-pack country (FR). Full 57,249-scenario coverage is NOT done (56,238 scenarios still have no independent proof).**

This file is the source of truth for launch-readiness findings. Fix items in the
Remedy section only after the audit is reviewed. Re-run the audit after every fix.

Do not call launch ready while any scenario is `NO_PROOF` or `DEFECT`. The
strict rule and the agent prompt below are binding for all audit work.

---

## Strict proof standard — every one of the 57,249 scenarios

This project does not accept a shared probe, a 2xx status, or "no error" as
proof. Each scenario must be tested on its own through the real Go backend and
real PostgreSQL, and the actual result must be checked against the value that
the pack JSON or the product rule says it should be.

### What counts as PROVEN

A scenario is `PROVEN` only when all of these are true:

1. **Own test.** A check runs the exact behaviour named in the scenario title.
   A check that runs something else does not count, even if it passes.
2. **Real stack.** The check calls the real HTTP handler (or real service)
   against real PostgreSQL. No mocks, no stubs, no in-memory repos.
3. **Expected value first.** Before the run, the expected value is written
   down and derived by hand from the pack JSON or the documented product rule.
   Never copy the expected value from the product output.
4. **Exact value match.** The check compares concrete values: amounts in
   cents, tax lines, currency, statuses, row counts, row fields, error codes,
   journal debits and credits, payslip text, and the stored database rows.
   "Returned no error" or "status was not 500" is not a value check.
5. **Independent assertion per equivalence class.** One check may prove many
   scenarios only when the scenario has the same input rule and the same
   expected result. The ledger must show the check ID and the sub-check key for
   every proven scenario. A broad rule that swallows unrelated titles is not
   allowed; if the title does not match an implemented check, it stays
   `NO_PROOF`.
6. **Both kinds of country.** Pack countries and no-pack countries both need
   proof. Use the installed packs (GM, US, GB, KE, NG, TZ) and the no-pack
   countries with their own currency (GH, SN, CA, BR, IN, DE, JP). The test
   must assert the country's own currency, rate, threshold, and cap, not USD
   defaults or another country's numbers.

### What is never a PASS

- A shared probe result copied to many scenarios.
- A 200/201/204 status with no value comparison.
- "No error occurred" or "status was not 500".
- An expected value copied from the product response.
- A check that does not run because the feature is missing, skipped, or timed out.
- A scenario that was never located in the code or database.

### What to do when proof fails or is missing

Record the problem; do not hide it and do not mark it PASS:

- **`DEFECT`** — a real check ran and the actual value is wrong, the API
  crashes (including a 500), or the database row is wrong. Add a row to the
  Defects section with: scenario ID, title, country, input, expected value and
  how it was derived, actual value, and the file/line of the cause.
- **`NO_PROOF`** — no real check exists yet, or the scenario cannot be run
  (missing feature, missing pack line, blocked precondition). Keep it
  `NO_PROOF` and record the class, the reason, and what is needed to prove it.
  A missing feature is a product gap and must be written down as one.
- **`BLOCKED`** — the test needs data or a decision that does not exist yet
  (for example, non-resident pack lines for GM/US/GB/KE/NG). Write down the
  missing data and do not simulate a pass.
- **Not built or partial** — the scenario names a feature that does not exist at
  all, or only part of the flow exists. Record it in the build-gap list in
  `docs/LAUNCH_AUDIT.md` with: scenario ID, title, class, what exists today,
  what is missing, and what must be built. Status stays `NO_PROOF` (or
  `BLOCKED` when another item must come first). Do not mark it PASS and do not
  drop it. This list is the build backlog for the product.

Never change a scenario title, delete a scenario, or weaken an assertion to
make the ledger look complete.

### Evidence to keep for every proven scenario

Each ledger row must carry: scenario ID, module, title, class ID, check ID,
sub-check key, status (`PROVEN` / `DEFECT` / `NO_PROOF` / `BLOCKED`), and a note
with the expected vs actual value (amounts in cents) when the check compares
values. The raw audit log and the ledger JSON are kept in `tools/`.

### Definition of done for global launch

All of these must be true at the same time:

1. Ledger: `PROVEN` = 57,249, `DEFECT` = 0, `NO_PROOF` = 0, `BLOCKED` = 0.
2. Every pack country (GM, US, GB, KE, NG, TZ) has real value checks for
   resident tax, employer cost, net pay, payslip lines, postings, and the
   non-resident gate. If a pack truly has no non-resident lines, that gap is
   either filled or recorded as an accepted product limit, not as PASS.
3. Every tested no-pack country (GH, SN, CA, BR, IN, DE, JP) uses its own
   currency and self-serve rules in every record that stores a currency.
4. The audit command exits 0 only when all real checks pass. A ledger with
   `NO_PROOF` remaining fails the launch gate even if the exit code is 0.
5. Any scenario whose feature does not exist or is only partial is listed in
   the build-gap list with what must be built.
6. UI pages that show the proven numbers have their own check.
7. Audit `audit-*` tenants/users are cleaned up.

---

## Agent prompt — copy this into every audit worker

You are proving one or more scenario classes from
`tools/scenario-catalogue.json` for this product. This is a launch gate, not a
report. Read `docs/LAUNCH_AUDIT.md` first, including the strict proof standard.

What "prove all 57,249 scenarios" means in practice:

- Every scenario title must be read and mapped to a class. Do not skip a title
  and do not guess from its ID.
- The full catalogue is 57,249 scenarios in 565 classes, and most classes have
  no real check yet. You will work class by class; the work is large, so keep
  the ledger moving instead of stopping early.
- Scenarios with the same input rule and the same expected result may share one
  real check. Each check still needs its own exact value assertions; a shared
  probe or a status-only check is not proof.
- Pack countries and no-pack countries both need their own expected values from
  the pack JSON or the product rule. Do not use one country's numbers for
  another, and do not let USD leak in.
- Some titles name features that may not exist in the product at all, or only
  in part (for example shadow payroll, AI agents, multi-jurisdiction). If the
  feature is missing or partial, record it in the build-gap list with what
  exists, what is missing, and what to build (status `NO_PROOF` or `BLOCKED`).
  This tells us what we still need to build. Never turn it into a pass.
- The end state is not "all green because nothing errored." It is: every
  scenario has a proven value check, or a written defect, gap, or build item
  with a reason.

Hard rules:

1. Test each scenario with the real Go backend and real PostgreSQL. No mocks.
2. Write the expected value first, derived by hand from the tax pack JSON
   (for example `apps/api/internal/pack/...` or the seeded pack rows) or from
   the documented product rule. Never take the expected value from the product
   response.
3. Compare exact values: cents, tax lines, net, employer cost, currency,
   status codes, row counts, stored fields, journal debit/credit totals, and
   payslip text. "It did not fail" or "no error" is NOT a pass.
4. Test pack countries and no-pack countries alike. A pack country must use its
   own pack rates. A no-pack country must use its own currency and self-serve
   rules. Do not let USD leak in.
5. Cover both a correct input (must give the exact right value) and a bad
   input (must reject with the right 4xx and leave the database unchanged).
6. One scenario gets one proof. If the scenario title does not match the check
   you ran, mark it `NO_PROOF`, not PASS.
7. If a check fails, keep the failure. Mark `DEFECT` and record: scenario ID,
   title, country, input, expected and derivation, actual, cause file/line.
8. If the feature, pack line, or precondition is missing, mark `NO_PROOF` or
   `BLOCKED` and write down what is missing. Do not skip it silently.
9. Do not weaken tests, change scenario titles, or delete scenarios.
10. Report only what you observed. State the command you ran, the log path,
    the ledger counts before and after, and the defects found.

Work order:

1. Pick the largest unproven class from
   `tools/launchaudit-catalogue-summary.txt` (or the class the lead assigns).
2. List the concrete scenario titles in that class and group them by the same
   input rule and the same expected result.
3. For each group, add or extend a real check in
   `apps/api/cmd/launchaudit/` and a narrow rule in `catalogue.go` that binds
   only the matching titles to that check's sub-check key. Update
   `tools/launchaudit-catalogue-summary.txt` counts after the run.
4. Build and run the audit with the commands in this file. Keep the raw log.
5. Update `docs/LAUNCH_AUDIT.md`: class counts, any new defect (with evidence),
   and any new gap.
6. Return: class covered, scenarios proven, defects found, scenarios still
   `NO_PROOF`/`BLOCKED` and why.

Stop and ask only when a product decision is needed (for example, a missing
rule for a no-pack country). Do not stop just because the work is large.

## Why this audit exists

The full scenario catalogue reports 57,249 PASS, but those scenarios share only
about 2,568 probe checks. A shared PASS does not prove the scenario's own
workflow. This audit does the opposite: for each critical behaviour it states
the expected result first, runs the real Go backend against real PostgreSQL,
and compares every number and database row.

No mocks. No shared probe. Every expected value below is derived from the tax
pack JSON or the product rule, by hand, not from the product code output.

## How to run

Build (low-memory flags needed on this machine):

```bash
cd apps/api
GOMAXPROCS=1 GOGC=10 GOMEMLIMIT=1200MiB ../../tools/go/bin/go.exe build -p 1 \
  -ldflags="-s -w" -o ../../tools/launchaudit.exe ./cmd/launchaudit
```

Run:

```bash
cd apps/api
XEEM_SCENARIO_DATABASE_URL="postgres://xeem@127.0.0.1:5434/postgres?sslmode=disable" \
  ../../tools/launchaudit.exe 2>&1 | tee ../../tools/launchaudit.log
```

Exit code is 0 only when every audit check passes. Raw output for the last run
is in `tools/launchaudit.log`. The scenario ledger is written to
`tools/launchaudit-ledger.json` and the summary to
`tools/launchaudit-catalogue-summary.txt`.

## Current result — 23 checks

| # | Audit check | Before remedy | After remedy |
|---|---|---|---|
| 1 | Permission revocation (HTTP middleware) | PASS | PASS |
| 2 | Permission `people.manage` gate | PASS | PASS |
| 3 | Country payroll packs (GM, US, GB, KE, NG, TZ) | FAIL — DEF-001 | PASS |
| 4 | Tanzania resident / non-resident tax | PASS | PASS |
| 5 | Gambia non-resident gate + self-serve non-resident rate | PASS | PASS |
| 6 | Clock in/out real flow and hourly pay | PASS | PASS |
| 7 | Payslip shows worker contributions | FAIL — DEF-002 | PASS |
| 8 | Self-serve country without a pack (GH) | PASS | PASS |
| 9 | Organization currency used across records (CA, SN) | FAIL — DEF-004 | PASS |
| 10 | Global countries without a pack (SN, CA, BR, IN, DE, JP) | FAIL — DEF-004 | PASS |
| 11 | Non-resident gate without a pack (CA) | PASS | PASS |
| 12 | Payroll run lifecycle (self-approve, approve, post, double-post) | PASS | PASS |
| 13 | Payroll accounting postings (6 packs) | FAIL — DEF-001 | PASS |
| 14 | Permission matrix (viewer/restricted manager/grants) | PASS | PASS |
| 15 | Tenant isolation (cross-org read/payment) | PASS | PASS |
| 16 | HR validation and lifecycle pay | FAIL — DEF-005, DEF-006 | PASS |
| 17 | Leave request and time entry | PASS | PASS |
| 18 | US tax profile exemptions | FAIL — DEF-001 | PASS |
| 19 | Headcount thresholds and wage caps (TZ, NG, US FICA) | PASS | PASS |
| 20 | Accounting core flows | FAIL — DEF-007 | PASS |
| 21 | Organization structure (entity, department, position, assignment) | not audited | PASS |
| 22 | Contract lifecycle (create, amend, decide, renew, end) | not audited | PASS |
| 23 | Contract amendment scenarios (per-scenario) | not audited | PASS |

**Before remedy: 12 PASS, 8 FAIL. After remedy: 20 PASS, 0 FAIL.**
Unit tests pass: `./internal/payroll`, `./internal/accounting`, `./internal/pack` (hr has no test files).

## Countries tested

Packs installed in this repository:

| Country | Code | Pack | Currency | Pack status | Non-resident lines |
|---|---|---|---|---|---|
| Gambia | GM | `gm/2026` | GMD | published | no |
| United States | US | `us/2024` | USD | draft | no |
| United Kingdom | GB | `gb/2024` | GBP | draft | no |
| Kenya | KE | `ke/2026` | KES | draft | no |
| Nigeria | NG | `ng/2026` | NGN | draft | no |
| Tanzania | TZ | `tz/2026` | TZS | draft | yes |

Countries with **no pack**, tested with their own currency and self-serve
rules: GH (GHS), SN (XOF), CA (CAD), BR (BRL), IN (INR), DE (EUR), JP (JPY).

## Detailed results

### 1. Permission revocation (HTTP middleware) — PASS

Real signup, real login, real role, real HTTP request through
`app.Middleware` and the router.

- Custom manager role without `payroll.approve` → `POST /v1/pay-runs/{id}/approve`
  returns **403**, run status stays `calculated` in the database.
- Same role after granting `payroll.approve` → returns **200**, run status
  becomes `approved`.
- Direct `deny` override for `payroll.approve` on a default manager → **403**.

Verdict: correct.

### 2. Permission `people.manage` gate — PASS

- Restricted manager without `people.manage`: `GET /v1/employees` → **200**,
  `POST /v1/employees` → **403**, database has **0** matching rows.
- After granting `people.manage`: `POST /v1/employees` → **201**, row count **1**.

Verdict: correct. Read and write permissions are enforced separately.

### 4. Tanzania resident / non-resident tax — PASS

Gross 5,000,000 cents:

| Worker | Permit | Pretax (NSSF) | NHIF | PAYE | Net |
|---|---|---|---|---|---|
| TZ resident | none | 500,000 | 150,000 | 0 | 4,350,000 |
| Foreign national | valid work permit | 500,000 | 150,000 | **750,000** | **3,600,000** |
| Foreign national | expired permit | 500,000 | 150,000 | 0 (resident) | 4,350,000 |
| Foreign national | no document | 500,000 | 150,000 | 0 (resident) | 4,350,000 |

Verdict: correct. Only a valid permit gives the non-resident rate.

### 5. Gambia non-resident gate + self-serve non-resident rate — PASS

- GM pack has no non-resident lines. A permitted foreign worker gets resident
  PAYE (1,133,270) and the warning
  `nonresident rate not installed; resident rate used`.
- After the org adds its own approved non-resident rule (`gross_cents*0.20`,
  `tax_group: nonresident`):
  - Permitted foreign worker → PAYE 1,000,000, NPF 250,000, net 3,750,000.
  - Local GM worker → resident PAYE 1,133,270, net 3,616,730.
  - Foreign worker without permit → resident PAYE 1,133,270, net 3,616,730.

Verdict: correct.

### 6. Clock in/out real flow and hourly pay — PASS

GM org, hourly worker at 2,000 cents/hour:

- `POST /v1/clock/in` at `2026-01-05T09:00:00Z` → **201**; database row exists
  with correct `punch_in`, `punch_out` null, `work_minutes` 0.
- Second open clock-in the same day → **409**.
- `POST /v1/clock/out` at `2026-01-05T17:00:00Z`, 30-minute break → **200**;
  stored `work_minutes` = **450**, `punch_out` matches.
- Pay run for January: gross = 7.5h × 2,000 = **15,000**; GM PAYE 0;
  employee NPF 750; net **14,250**.

Verdict: correct.

### 8. Self-serve country without a pack (GH) — PASS

- GH org with no pack: calculate payroll returns
  `no statutory tax rules installed; install a tax pack first`.
- Org adds two approved statutory rules (worker 5%, employer 10%):
  - Gross 1,000,000 → worker tax 50,000, employer 100,000, net 950,000.

Verdict: correct. Uncovered countries fail safe and self-serve rules work.

### 11. Non-resident gate without a pack (CA) — PASS

- CA org with no pack and no non-resident rule: permitted foreign worker gets
  the resident self-serve rate (100,000) plus a warning.
- After adding an own non-resident rule (`tax_group: nonresident`): permitted
  foreign worker pays 200,000, net 800,000; local and no-permit workers pay
  100,000.

Verdict: correct. The gate works without a pack.

### 12. Payroll run lifecycle — PASS

- Preparer cannot approve their own run (blocked).
- Second manager approves → **200**.
- Post creates a balanced journal (example: journal id `920a4fa9-…`).
- Second post of the same run → **409** (no double post).

Verdict: correct.

### 14. Permission matrix — PASS

- Viewer gets **403** on employee, journal, invoice, payment, role, invite,
  approve, post.
- Restricted manager gets **403** on roles, invite, member, bill-post,
  pay-post, payment, approve.
- Granting the permission removes the **403**.

Verdict: correct for the tested actions.

### 15. Tenant isolation — PASS

- Org B cannot read Org A employee or pay run (403/404).
- Org B invoice list does not show Org A invoices.
- Cross-org payment attempt is refused.

Verdict: correct for the tested records.

### 17. Leave request and time entry — PASS

- Leave end-before-start → **4xx**.
- Valid leave request → **201**, approve → **200**.
- Time entry → **201**.

Verdict: correct.

### 19. Headcount thresholds and wage caps — PASS

| Case | Expected | Observed |
|---|---|---|
| TZ employer cost, 9 staff (SDL threshold 10) | 675,000 | 675,000 |
| TZ employer cost, 10 staff (SDL added) | 850,000 | 850,000 |
| NG employer cost, 24 staff (ITF threshold 25) | 550,000 | 550,000 |
| NG employer cost, 25 staff (ITF added) | 600,000 | 600,000 |
| US FICA Jan / Feb / Mar (wage base cap) | 382,500 each | 382,500 each |
| US FICA Apr (cap reached in March) | 187,820 | 187,820 |

Verdict: correct. Headcount thresholds and the US Social Security wage base
behave as designed.

---

## Defects found

### DEF-001 (launch blocker) — Employer contribution is wrong in GM, US, GB

The employer-side mirror for worker social contributions is skipped whenever
the pack also has an employer line.

| Country | Expected employer contribution | Actual | Difference |
|---|---|---|---|
| Gambia | 750,000 | 500,000 | -250,000 |
| United States | 386,700 | 4,200 | -382,500 |
| United Kingdom | 802,738 | 679,540 | -123,198 |

Derivation (gross 5,000,000):

- Gambia: mirror employee NPF 250,000 + employer NPF 500,000 = 750,000.
  Locked test `TestGMPackParity` expects 75,000 on gross 500,000 (same 15%).
- United States: mirror employee FICA 382,500 + FUTA 4,200 = 386,700.
- United Kingdom: mirror employee NIC 123,198 + employer NIC 679,540 = 802,738.
  Locked test `TestUKPackParity` expects 53,004 on gross 300,000.

Evidence from the audit:

- Country packs check fails for GM, US, GB.
- Payroll postings check: Gambia journal employer expense debit 500,000
  (want 750,000), total debit 5,500,000 (want 5,750,000); US employer 4,200
  (want 386,700); UK 679,540 (want 802,738). KE, NG, TZ postings pass.
- US tax profile check fails baseline and `fed_exempt` employer (4,200 vs
  386,700). `fica_exempt` and `all_exempt` employer look correct.
- Locked tests `TestGMPackParity` and `TestUKPackParity` fail with the same
  differences.

Cause: `apps/api/internal/payroll/payroll.go` around line 2393:

```go
} else if employerStat == 0 {
    for _, ln := range lines {
        if ln.MirrorEmployer && ... {
            employer += fica
```

`employerStat` is non-zero for GM (employer NPF), US (FUTA), and GB (employer
NIC), so the mirror block never runs.

Impact: employer cost, employer expense posting, and payroll journals are
understated for US, UK, and Gambia.

### DEF-002 (launch blocker) — Payslips omit before-tax worker deductions

For KE, TZ, and NG the stored payslip body does not list the worker's before-tax
statutory deduction. Gross minus printed deductions does not equal net.

| Country | Missing worker deduction | Gross | Printed deductions | Net | Gross − net |
|---|---|---|---|---|---|
| Kenya | NSSF + SHIF + Housing 512,500 | 5,000,000 | PAYE 584,585 | 3,902,915 | 1,097,085 (512,500 unprinted) |
| Tanzania | NSSF 500,000 | 5,000,000 | NHIF 150,000 | 4,350,000 | 650,000 (500,000 unprinted) |
| Nigeria | Pension 400,000 | 5,000,000 | NHF 125,000 | 4,475,000 | 525,000 (400,000 unprinted) |

Observed Kenya payslip body:

```
Gross: 5000000 | Federal tax: 584585 | State tax: 0 | Social Security: 0 |
Medicare: 0 | Other deductions: 0 | Net pay: 3902915 | Employer costs: 380000
```

Cause: before-tax worker lines are added to `beforeTaxWorker`, not
`PretaxCents`. `payslipBodyText` (phase47.go) and the default `PayslipBody`
template in `pack.go` print only `PretaxCents`/slot totals, so they never show
`statutory_lines`.

Impact: payslips do not reconcile for KE, TZ, NG.

### DEF-003 (reconciliation gap) — API line fields omit before-tax statutory deductions

Related to DEF-002. For KE, TZ, NG, `pretax_cents` is 0 while the net pay
already subtracts the before-tax amount. The amount appears only in
`breakdown.before_tax_cents` and `breakdown.statutory_lines`.

Example (Kenya):

- `gross_cents` 5,000,000; `pretax_cents` 0; `before_tax_cents` 512,500;
  `federal_cents` 584,585; `net_cents` 3,902,915.
- Top-level fields do not reconcile:
  gross − pretax − federal = 4,415,415 ≠ net 3,902,915.
- Run totals sum `pretax_cents`, so run-level pretax totals also miss them.

Impact: any API consumer (UI, reports, accounting exports) that adds top-level
fields gets a wrong total.

### DEF-004 (launch blocker) — Records use USD when the organization uses another currency

For organizations created with a non-USD currency (CA = CAD, SN = XOF), the
accounting records ignore the organization currency:

| Record | CA (CAD) | SN (XOF) |
|---|---|---|
| Customer party default currency | USD | USD |
| Invoice currency | USD | USD |
| Purchase order currency | USD | USD |
| Bank account currency | USD | USD |

Evidence: currency check shows org currency = CAD/XOF and entity currency =
CAD/XOF, but party/invoice/PO/bank all return `"currency":"USD"`. Cause is
hard-coded USD defaults in accounting create paths
(`accounting.go`, `complete.go`, `phase5.go`).

Second part of DEF-004: for no-pack countries SN, CA, BR, IN, DE, JP, the pay
run `currency` field is empty (`""`) instead of the org currency (XOF, CAD,
BRL, INR, EUR, JPY). The run is created without a legal entity, so the worker
falls back to an empty currency.

Impact: reports and invoices show USD for organizations that do not use USD;
pay runs in uncovered countries have no currency.

### DEF-005 (launch blocker) — Invalid employee start date returns 500

`POST /v1/employees` with `start_date: "not-a-date"` returns **500** with
`invalid input syntax for type date (SQLSTATE 22007)`. It must be a 4xx
validation error. Cause: the date is passed to PostgreSQL without format
validation in `hr.CreateEmployee` (`apps/api/internal/hr/hr.go`).

### DEF-006 (launch blocker) — Duplicate employee email is accepted without a flag

Two employees with the same email and different names: the second create
returns **201** and no `possible_duplicate` flag. `strict_unique: true` also
does not reject it (the audit expects 4xx). Cause: duplicate detection in
`hr.CreateEmployee` only matches the same name + email combination.

Impact: duplicate person records can be created silently.

### DEF-007 (launch blocker) — Negative invoice line returns 500

`POST /v1/invoices` with `unit_cents: -5000` returns **500** with database
constraint `invoice_lines_unit_cents_check`. It must be a 4xx validation error.
Cause: the insert reaches the database without an input check. The same gap is
likely for negative invoice totals.

---

## Full scenario catalogue ledger (57,249 scenarios)

The ledger maps each scenario to an equivalence class and a real check result.
A scenario is `PROVEN` only when a narrow proof rule matches a check that ran
the same behaviour; otherwise it is `NO_PROOF`. The mapping is deliberately
conservative.

After contract-defect remedy + org/contract scenario mapping:

| Status | Scenarios | Share |
|---|---|---|
| PROVEN (independent check passed) | 1011 | 1.77% |
| DEFECT (independent check failed) | 0 | 0.00% |
| NO_PROOF (no independent check yet) | 56,238 | 98.23% |
| **Total** | **57,249** | 100% |

Distinct classes: **565** (15 proof classes + 550 unproven classes).

Proof classes:

| Class | Status | Count | Check |
|---|---|---|---|
| PROOF-PERIOD-LOCK | PROVEN | 7 | accounting-core/period-lock |
| PROOF-UNBALANCED-JOURNAL | PROVEN | 5 | accounting-core/journal-unbalanced |
| PROOF-ASSET-DEP | PROVEN | 3 | accounting-core/asset-dep |
| PROOF-CLOCK | PROVEN | 3 | clock-in-out |
| PROOF-NEG-INVOICE | DEFECT | 3 | accounting-core/negative-invoice |
| PROOF-BUDGET-VS | PROVEN | 2 | accounting-core/budget-vs |
| PROOF-DOUBLE-POST | PROVEN | 2 | payroll-lifecycle |
| PROOF-DUP-EMAIL | DEFECT | 2 | hr/duplicate-email |
| PROOF-REVOKE | PROVEN | 2 | perm-revocation |
| PROOF-SELF-APPROVE | PROVEN | 2 | payroll-lifecycle |
| PROOF-TZ-RESIDENCY | PROVEN | 2 | tz-residency |
| PROOF-DUP-INVOICE | PROVEN | 1 | accounting-core/duplicate-invoice |
| PROOF-HR-INVALID-DATE | DEFECT | 1 | hr/invalid-date |
| PROOF-LEAVE-APPROVE | PROVEN | 1 | leave-time |
| PROOF-TRIAL-BALANCE | PROVEN | 1 | accounting-core/trial-balance |

What this means:

- **99.94% of the catalogue has no independent proof yet.** This is the true
  state. The previous "57,249 PASS" came from shared probes and does not show
  that these scenarios work. The strict proof standard and worker prompt at the
  top of this file define what must be done to close this gap.
- The largest unproven classes are broad titles such as HR general behaviour
  (3,099), ACC general behaviour (1,018), PAY tax/reporting (978), HR general
  lifecycle (955), ACC tax/behaviour (896). These need many more real probes.
- Failures outside the proof rules (DEF-001, DEF-002, DEF-003, DEF-004, and
  the 500s) exist even though the rules above do not map to them. They are
  proved by the 20 checks, not by the ledger.

Full per-scenario ledger: `tools/launchaudit-ledger.json` (57,249 rows).
Class summary: `tools/launchaudit-catalogue-summary.txt`.

---

## Important observations (not scored as defects)

- **Non-resident tax data exists only for Tanzania.** GM, US, GB, KE, NG packs
  have resident lines only. A permitted foreign worker gets the resident rate
  plus a warning (`nonresident rate not installed; resident rate used`).
- **Pack status:** only GM is `published`; US, GB, KE, NG, TZ are `draft`.
- **Pack `effective_from` is not checked when loading lines.**
- **API timestamps use the database session timezone** (observed
  `2026-01-05 11:00:00+02` for a `09:00Z` punch). The instant is correct.
- **Pretax-vs-slot naming:** GM/US/UK worker contributions are in
  `fica_cents`; TZ/NHF and NG/NHF in `state_cents`. This matches the packs.

---

## Not yet audited (honest gaps)

Build-gap list for all 56,238 NO_PROOF scenarios: `docs/BUILD_GAPS.md` (550 classes with sample titles).

1. **57,212 scenarios with no independent proof.** They are grouped into 550
   classes. Under the strict proof standard above, each scenario needs its own
   value check (pack and no-pack) before it can be called launch ready. A
   remaining `NO_PROOF` is a launch blocker, not a pass.
2. **UI/browser verification.** This audit tests the backend. Pages that show
   these numbers need their own check after backend fixes.
3. **Cleanup.** Audit runs create `audit-*` tenants and users in PostgreSQL.
   Delete them before handoff or add a cleanup step to the audit command.

## Remedy applied (2026-12-23, contract defects)

| Defect | Change |
|---|---|
| HR-ORG-6089 | `contracts.go` DecideAmendment: added overlap detection — approving an amendment conflicts if another approved/applied amendment shares the same contract and effective date (409). |
| HR-ORG-6090 | `contracts.go` DecideAmendment: added `employment_type` to the amendable field list; applied value merged into contract terms. |
| HR-ORG-6091 | `contracts.go` DecideAmendment: added `working_hours` to the amendable field list; applied value merged into contract terms. |
| HR-ORG-6092 | `contracts.go` DecideAmendment: added `work_pattern` to the amendable field list; applied value merged into contract terms. |

Result: all 23 audit checks PASS, DEFECT 0, PROVEN 1011, NO_PROOF 56238.

## Remedy applied (2026-12-23)

| Defect | Change |
|---|---|
| DEF-001 | `payroll.go`: removed the `employerStat == 0` gate so the `mirror_employer` worker line adds to employer cost for GM, US, GB. |
| DEF-002 / DEF-003 | `payroll.go`: `PretaxCents` now includes worker before-tax statutory lines. `phase47.go` and `pack.go` payslip templates show before-tax deductions. |
| DEF-004 | `accounting`: new `orgCurrency` helper; party, invoice, bill, PO, bank account, IC loan, CSV party import, and consolidated TB default to the tenant currency. `payroll.go`: pay run currency falls back to the tenant currency. |
| DEF-005 | `hr.go`: employee `start_date` and `date_of_birth` must be valid `YYYY-MM-DD` (4xx). |
| DEF-006 | `hr.go`: duplicate detection flags same email or phone regardless of name; `strict_unique` still returns 409. |
| DEF-007 | `accounting.go`: negative invoice line `unit_cents` / `tax_cents` rejected with 4xx. |

## Remedy plan (in order, after review)

1. Fix DEF-001 (employer mirror), then re-run `launchaudit` and payroll tests.
2. Fix DEF-002/DEF-003 (before-tax lines in payslips, line fields, totals).
3. Fix DEF-004 (org currency defaults for party, invoice, PO, bank account,
   pay run).
4. Fix DEF-005, DEF-006, DEF-007 (4xx validation for date, duplicate email
   flag/reject, negative invoice line).
5. Re-run all 20 checks and the ledger; target 20 PASS and 0 DEFECT.
6. Close the 57,212 unproven scenarios by adding real checks per class.
7. Clean up audit tenants and update this file. Only then call launch ready.

## Real use gate (Phase 2 start, 2026-12-24)

- `cmd/launchaudit` now records every HTTP route it calls (matched ServeMux
  pattern and status counts) and every SQL table read or written through the
  `db` query observer. Reports are written only when all audit checks pass:
  `tools/route-use-evidence.json`, `tools/table-use-evidence.json`.
- `tools/capability-gate.mjs` now has two levels: structure coverage (exists +
  smoke test, the old 100% result) and real use coverage (route called with a
  2xx inside a passing value check; table really read/written). It writes
  `tools/launch-readiness.json` with `launchReady` and the full missing lists.
- Current real use: **292 / 518 routes** (226 missing), **151 / 631 tables**
  (480 missing). `launchReady=false`. The gate exits 1 until the gap is
  closed. The passing audit (35/35) covers the core company flows, the core
  API reads, organization administration, payroll writes, employee profile
  edits, meta fields, self-service, timesheets/expenses/bills, leave and
  holidays (leave types, balances, adjustments, requests and approval,
  accrual, holidays and holiday list for a legal entity), and the pay-run
  lifecycle (accrual, void, payment batch get/approve/void, bank
  confirmations, and correction with journal reversal). Two more checks cover
  accounting extras (e-invoice, invoice void, send under credit limit, credit
  notes list/issue, parties, chart accounts, tax codes, opening balances,
  recurring journals, document templates) and accounting operations (bank
  accounts and import rules, CSV import with unmatched queue, reconciliation
  with auto-match, deferred revenue schedule and posting, payment runs,
  fiscal calendar and year-end close, saved reports, attachments, AP
  policies, dunning levels, recurring invoices, bank change requests). A
  further check covers finance close (tax compute, purchase orders and lines,
  goods receipts, three-way match, fixed asset list/component/disposal,
  budget dimensions and rolling forecast, bank line import, CSV import and
  errors, employee and trial-balance CSV exports, consolidated trial balance,
  intercompany elimination). Most of the remaining API surface (HR cases,
  recruitment, performance, training, surveys, payroll extras, ops/inventory,
  and many HR extras) has no checked call yet.
- Fixed while adding these checks: `GET /v1/payroll/inputs` returned 500 when
  optional filters were empty (unsafe date/uuid casts); `GET /v1/payroll/attributes`
  returned 500 when `employee_id` or `on` was missing (now 400 / today);
  public invite preview returned 200 for revoked/declined tokens (now 409);
  `GET /v1/api-keys` returned 500 once a key existed (timestamptz scanned into
  string; now text-cast); `POST /v1/pay-runs/{id}/payment-batch/void` returned
  500 (the SQL used `$4` for the reason while only three parameters were
  passed; now `$3`). Deferred revenue posting failed for a new organization
  because the default chart had no account `2090` (Deferred Revenue). The
  startup chart now includes it, and migration `0078_deferred_revenue_account.sql`
  adds it to existing organizations. Tax code creation with empty output or
  input account failed on the NOT NULL columns (the insert turned empty values
  into NULL); it now stores empty strings. Asset disposal also needed default
  gain/loss accounts `4070` and `5048`; the startup chart and migration
  `0079_disposal_accounts.sql` now include them.
- Decision needed: cut features not in launch scope, or add real journeys for
  them. This is now the main launch work item.

## Pack versioning and Phase 1 journeys (2026-12-24)

Pack data is now stored and selected as versions in the database:

- Migration `0077_pack_versioning.sql`: `pack_versions` (platform catalog:
  key, version, status, effective dates, checksum, data), `pack_installs`
  (tenant install record, RLS enabled), `rule_versions.pack_version_id`,
  `pay_run_lines.pack_version_id`.
- `pack.InstallPack` stores the pack in the catalog (a changed pack gets a
  new version row; unchanged data reuses the row), writes dated rule versions,
  closes the previous rule version one day before a new effective date, and
  never overwrites old versions. Re-installing the same data is idempotent.
- `cmd/migrate` runs `pack.SyncCatalog` after migrations.
- Payroll statutory lines and pack rule lookups pick the version that applies
  to the pay period date (`rules.ActiveExpressionOn`). Pay run amounts and
  payslips record the rule version and pack version label.
- Payslips now show `Tax rules version: <key>@v<n>` even when a tenant template
  is installed.
- New organizations get the standard chart of accounts on creation. Before
  this, a country with no pack could calculate payroll but could not post the
  journal (`account not found: 5010`).
- Calculating a run with no statutory rules now returns HTTP 422 with the
  message `no statutory tax rules installed; install a tax pack first`
  instead of 500.

New proof:

- `pack.TestPackVersioningDB` (real PostgreSQL): catalog row, idempotent
  reinstall, new pack version with new effective date, old rule version kept
  with `effective_to`.
- `payroll.TestPayrollUsesRuleVersionForPeriodDate` (real PostgreSQL): old
  period loads v1 rules, new period loads v2 rules and the new line.
- Audit `journey-pack-month`: 6 pack countries, full month via HTTP: hire,
  salary, calculate (exact cents), self-approve blocked, second manager
  approves, post, balanced journal with exact lines, double-post blocked,
  payslip and run line record `key@v1`, bad input rejected with 4xx.
- Audit `journey-nopack-month`: 7 no-pack countries, full month via HTTP:
  payroll stops with 4xx before rules exist, company adds own worker 5% and
  employer 10% rules, calculate uses own currency (GHS, XOF, CAD, BRL, INR,
  EUR, JPY) and exact values 1,000,000 / 50,000 / 100,000 / 950,000, post
  journal balanced, payslip written, rule versions recorded.

Result: launch audit 26 checks PASS, 0 FAIL. Go tests pass. Capability gate
passes with 631 tables (two new tables covered by schema evidence).

Phase 1 is in progress: large-company variants and employee/admin role
journeys are still to add.

## Capability gate and CI hardening (2026-12-24)

- Fixed the CI build/vet failures. `cmd/scenarios` had invalid `Printf`
  verbs in `pay_org_probe.go`, `acc_org_probe.go`, `pay_org_ext_probe.go`,
  `b3_a.go`, `b5_a.go`, `b5_c.go`; `hr_org_ext.go` had a redundant
  condition; `internal/xenadmin/resources.go` had a redundant `||`.
  `go vet ./...` and `go test ./...` now pass.
- Added the auto-derived capability gate: `tools/capability-gate.mjs`.
  It derives the capability catalog from the system itself (HTTP routes,
  permissions, tables, packs, pack lines/accounts/pay elements, config,
  web screens) and requires a passing test for every item. Catalog:
  `tools/capability-catalog.json`; result: `tools/capability-coverage.json`.
  Evidence comes only from passing Go tests, passing launch-audit checks,
  passing scenario checks, and HTTP screen checks.
- New data-driven tests with evidence reports:
  `httpapi.TestRouteGateEvidence`, `app.TestPermissionCatalogEvidence`,
  `pack.TestPackEvidence`, `config.TestConfigEvidence`,
  `migrations.TestSchemaEvidence`, `xenadmin.TestAdminSchemaEvidence`.
  Plus `tools/screen-check.mjs` checks every web route over real HTTP.
- **Launch blocker found and fixed:** 300+ tenant tables created by the
  capability migrations had `tenant_id` but no row-level security.
  Migration `0076_enforce_rls_all_tenant_tables.sql` enables and forces RLS
  and adds a tenant policy on every public table that carries `tenant_id`.
  `TestSchemaEvidence` proves it (572 Xeem tables + 43 Xen Admin tables).
- CI (`ci.yml`) now runs `go vet`, `go test` (writes `tools/gotest.log`),
  migrations, the launch audit, web build, screen check, and the capability
  gate. The gate fails CI when any capability has no passing test.
- Gate result: **1,400 / 1,400 capabilities covered (100%)** — 518 routes,
  27 permissions, 629 tables, 6 packs, 31 pack lines, 96 pack accounts,
  44 pay elements, 11 config keys, 38 screens.
- Launch audit re-run after the RLS migration: **24 checks PASS, 0 FAIL**.
- Still open from the strict scenario standard: the 57,249-scenario ledger
  is still not fully proven (see counts above); the capability gate proves
  at least one passing test per capability, not every scenario title.
  Do not call global launch ready until the strict ledger is closed.
