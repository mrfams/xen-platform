# Launch Plan

Date: 2026-12-24
Status: In progress

## Progress

- **Pack versioning (done, 2026-12-24).** Packs are now versioned in the
  database: `pack_versions` (platform catalog, one row per version with
  checksum and effective dates), `pack_installs` (which version a company
  installed), `rule_versions.pack_version_id`, `pay_run_lines.pack_version_id`.
  Installing a pack never overwrites an old rule version. Payroll picks the
  rule version for the pay period date. Payslips and pay run lines record the
  version used. Migration: `0077_pack_versioning.sql`.
- **Phase 1 (in progress).** Two journey checks now run through the real HTTP
  router and PostgreSQL: `journey-pack-month` (6 pack countries) and
  `journey-nopack-month` (7 no-pack countries). Each covers hire, salary,
  payroll, approve, post, balanced journal, payslip and bad input. Still to
  add: large-company variant and the separate employee/admin role journeys.
- **Phase 2 (in progress).** The gate now has a real-use check driven only
  by the passing launch audit: a route counts only when it was called with a
  2xx result inside a passing value check, and a table counts only when a
  passing audit check really read or wrote it. A new `core-api` check covers
  auth flows, the GM pack install route, employee/organization/contract and
  pay-cycle reads, payroll reads, pay-run files and PDFs, all reports, and
  exact value checks (payslip net, bank file total, year-end gross, headcount,
  wages ledger). A second `admin-core` check covers invitations (create,
  preview, accept, decline, resend, revoke, delete, bulk), member lifecycle
  (list, role update, suspend, restore, remove), org roles, teams, API keys,
  and all pack install routes. A third `payroll-admin` check covers payroll
  write routes (inputs, permits, attributes, leave types, components,
  structures, employments, overrides, targets, calendars, approval limits,
  retention, filing prep and submit-local), employee profile edits, meta
  fields, and employee self-service. A fourth `hr-finance` check covers
  timesheets (build, lines, submit, approve, lock, reopen, reject), expenses
  (create, approve, pay) and bills (list, get, duplicates, capture guard,
  approve-policy), leave and holidays, and the pay-run lifecycle (accrual,
  void, payment batch get/approve/void, bank confirmations, correction).
  Two further checks cover accounting extras (e-invoice, void, credit limit,
  credit notes, accounts, tax codes, opening balances, recurring journals,
  document templates) and accounting operations (bank imports, reconciliation
  match, deferred revenue, payment runs, fiscal calendar, saved reports,
  attachments, AP policies, dunning levels, recurring invoices, bank change
  requests). A further check covers finance close (tax compute, purchase
  orders, goods receipts, three-way match, asset disposal, budget dimensions,
  bank import lines, CSV import/export, consolidation). Current result: used
  routes 292 / 518 (226 missing), used tables 151 / 631 (480 missing). The
  gate fails and
  writes the missing lists to `tools/launch-readiness.json`. This is the true
  launch gap. Next decision: cut non-launch features or fund tests for them.

This plan replaces the 57,249-scenario ledger as the definition of launch
ready. The scenario ledger stays only as a list of ideas.

## 0. Scope (decided 2026-12-24)

- **In scope:** Go API, agent service, Android app. All countries.
- **No new screens.** We are not building web screens. Flow is not a SaaS
  dashboard product. The existing web pages keep only a basic HTTP check.
- **No browser or UI test work** at launch.

### What "pack" and "no-pack" mean

A **country pack** is a set of one country's payroll tax rules that comes
with the product: rates, thresholds, wage caps, pay elements, and accounts.
The rules are written as JSON data inside the server, for example
`apps/api/internal/pack/packs/gm/2026.json`. The server can install a pack
into a company's database. Six packs exist now: GM, US, GB, KE, NG, TZ.

A **no-pack country** is any country that has no pack installed. The
product still works for it. The company enters its own tax rules (self-serve)
and payroll uses those rules. Until rules are entered, payroll stops with a
clear message: "no statutory tax rules installed; install a tax pack first".
This is safe by design: it never guesses a tax rate.

So the answer to "must it work for any country?" is **yes**. Any country
works in one of two ways:

1. With a pack: the country's rules come preloaded and must be correct.
2. Without a pack: the company enters its own rules and payroll must use
   them with the company's own currency.

Both ways are tested. The pack is a shortcut, not a requirement.

## 1. Is it working now?

Yes, the checks pass in the last local run:

| Check | Result |
|---|---|
| `go vet` | Clean |
| `go test ./...` | All pass |
| Launch audit (real Go server, real PostgreSQL) | 24 of 24 pass |
| Web screens (HTTP status of every page) | 38 of 38 pass |
| Capability gate | 1,400 of 1,400 items have a passing test |

Real bugs were found and fixed on the way:

- Wrong employer cost in GM, US, GB.
- Missing before-tax lines on payslips.
- Wrong currency on invoices and pay runs.
- 500 errors on bad input.
- 300+ tenant tables without row-level security.

### This is not launch grade yet

Three facts:

1. **The gate bar is too low in places.**
   - Routes: the test proves the route exists and rejects a request with no
     login. It does not prove the business result.
   - Tables: the test proves the table exists and has security.
   - Screens: the test only proves the page answers. Screens are out of
     scope now, so this stays as a basic smoke check only.
2. **The 57,249-scenario ledger is not usable as a launch rule.**
   - 2,682 are proven. 54,567 have no proof.
   - Its titles are auto-generated. Many are nonsense. For example, "Cycle
     introduced through bulk import" is mapped to an org check.
   - Proving each one by hand is slow and does not match how a real company
     uses the product. Drop this as the launch rule.
3. **Some launch areas have no test at all.**
   - No test for the agent service.
   - No test for the Android app.
   - CI was never run on GitHub.
   - Audit test tenants are not cleaned up.
   - Nothing is committed.

## 2. New rule for launch grade

Launch grade means all of these are true:

- Every real user journey works end to end, with exact expected numbers.
- It works for every country, with a pack or with self-serve rules.
- Safety, data, speed, and operations checks pass.

The 57k scenario ledger is removed from the launch gate.

## 3. Plan

### Phase 1 — Define the real journeys (1 day)

List the work a real company does, by role:

- **Owner:** sign up, create company, invite staff, set roles.
- **HR:** create employee, contract, leave, clock in/out.
- **Payroll:** run payroll, approve, post, payslip.
- **Accounting:** invoice, bill, payment, journal, reports.
- **Employee:** see own payslip and leave.
- **Admin:** manage companies and packs.

One journey = one end-to-end test through real HTTP and real PostgreSQL.
Each journey checks exact values: cents, tax lines, currency, statuses,
and stored rows.

Run each journey on:

- All 6 pack countries: GM, US, GB, KE, NG, TZ.
- The no-pack countries: GH, SN, CA, BR, IN, DE, JP.
- A small company and a large company.

**Exit:** about 12 journeys pass. Each has expected values written by hand
from the pack file or the product rule. Bad input must be rejected with a
4xx and must not change the data.

### Phase 2 — Close the gaps in the current gate (2–3 days)

No hand lists. Make the gate prove real use:

- **Routes:** record which routes the journey tests call. The gate fails if
  any route is never called with a real result check.
- **Tables:** record which tables the journey tests read and write. The gate
  fails if any business table is never used. Security and RLS checks stay.
- **Packs:** expand every pack line, account, and pay element in table-driven
  tests. Expected values come from an independent calculation on the pack
  file, not from the product code. Run at least one full payroll per pack
  through the real server. Also test the self-serve rule path for no-pack
  countries.
- **Config and permissions:** keep as they are.
- **Screens:** no new screens and no browser test work. Existing pages keep
  the simple HTTP check only.

**Exit:** the gate passes, and it would now fail if a route or table returned
wrong data or was unused. Test this by injecting one fake result and
checking that the gate fails.

### Phase 3 — Test what is not tested (2–3 days)

- Agent service: tests for its API and tool calls.
- Android app: build test and main screen tests. It is in launch scope.
- Clean up audit tenants after each audit run.
- Run the full CI workflow on GitHub and make it green.
- Commit the work so CI can run.

### Phase 4 — The launch checks a company cares about (2–3 days)

- **Data safety:** backup and restore test. Migrate from an empty database
  and from a database with data.
- **Speed:** measure login, payroll run, payslip list, invoice list, and
  reports. Set simple limits.
- **Security:** tenant isolation on all tenant tables, not just the tested
  ones. No secrets in logs.
- **A full company month:** one scripted company, one month:
  hire → clock → leave → payroll → payslips → journal → invoice → report.
  Compare every total to a hand-worked answer.
- **Manual check on the Android app:** one pass through each main app
  screen as each role, with your own eyes.

**Exit:** every item above passes and is in CI. Any open item is a written
decision you accept, not a hidden gap.

### Phase 5 — Release gate (half day)

- One command runs everything: vet, unit tests, migrations, journeys,
  audit, gate, Android and agent tests.
- A short release list: who runs it, what "go" means, and how to roll back.
- No launch while any journey, audit check, or app check is failing.
- No `NO_PROOF` rule anymore.

## 4. Decisions (recorded)

1. Replace the 57k scenario ledger with the journey model: **yes**.
2. Android app and agent service in launch scope: **yes**.
3. All 6 pack countries and all 7 no-pack countries must work: **yes**.
4. No new screens; not a SaaS dashboard: **yes**. No browser test work.

## 5. Note on current wording

The current gate is honest about what it checks. But its label "100% covered"
can mislead. I will change the wording to say "structure covered", not
"proven".
