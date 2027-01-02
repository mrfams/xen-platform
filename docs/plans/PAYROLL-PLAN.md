# Xeem payroll: complete plan to build it properly

Date: 14 December 2026
Status: **awaiting your approval of this expanded version. No code will be built until you approve.**

**Correction (14 Dec 2026):** the first version of this plan grouped your spec into phase headings and hid the detail. That made the work look far smaller than your spec. Sections 11–12 below now list **every named item** from the spec as its own task. The phase table in §4 is only the order of work — it is not a cut-down scope.
Sources merged: `docs/Xeem's Payroll — Complete Engineering.md` (your new spec, 24 sections),
`docs/STATUTORY-RULES.md`, `docs/PRODUCTION-TODO.md`, `docs/PARITY-RESEARCH.md` (§5.6, §5.7, basic gaps 1, 7, 16, 17),
and the current code itself.

Scope of Xeem: **any organisation, any size, any country, any type of worker.**
Not only small companies. Not only monthly salaried staff.

---

## 0. The promise in one line

One payroll engine. Country rules are dated data, not code. Payroll rules belong to the company.
The agent sits on top and works only inside permissions a human set.

Plain words:
- **Pack** — one file of country rules for one period (example: Gambia 2026).
- **Line** — one amount on a payslip (example: income tax, worker social security, company social security).
- **Band** — a slice of pay with its own rate.
- **Base** — the amount a line works on (gross pay, taxable pay, pensionable pay).
- **Tax group** — which set of lines a worker falls under (resident, non-resident, and others later).
- **Effective date** — first pay date a rule applies to.
- **Draft** — saved but not allowed on real payroll until an accountant signs it.

---

## 1. What I checked in the code (facts, not guesses)

### Already built — we reuse it, we do not rebuild it

| Area | What exists today |
|---|---|
| Safe calculator | `internal/rulcalc` — evaluates stored expressions with only `min, max, if, round, abs`. Bounded length and depth. No code execution. Keep unchanged. |
| Rules store | `rules` + `rule_versions` with code, country, expression, params, test cases, source, status. `internal/rules` tests and approves them. |
| Pay structure | `pay_components`, `pay_groups`, `pay_cycles`, `pay_runs`, `pay_adjustments`, `pay_line_splits` |
| Run lifecycle | draft → calculate → approve → post → paid, plus correct and void. Run types regular, off-cycle, bonus, retro already exist. |
| People | `employees`, `employment_terms` (effective-dated), `employee_tax_profiles`, `employee_documents` with versions, `employee_bank`, status and role history |
| Org | `legal_entities` tree (parent company → company) with country, currency, fiscal year start. `departments`, `positions`, `employee_assignments` |
| Time | `time_entries`, shifts, templates, rotations, clock punches, `attendance_rules` |
| Leave | leave types, balances, accrual, requests, holidays, `statutory_leave_kinds` |
| Money extras | `employee_loans`, `garnishments`, `pension_schemes` + enrollments, `benefit_plans` + enrollments, `equity_events` |
| Books | journals, periods, period lock, payments, payment runs, projects, cost centres |
| Control | approvals, agent judge + modes (ask / auto / full / plan), module permissions, admin error log |

### The blocks — what is wrong today and must change

1. **Country is hardcoded in Go.** `payroll.go` lines ~297–333 try `us_federal_tax`, then `uk_paye`, then `gm_paye`;
   FICA tries `us_fica`, then `uk_employee_nic`, then `gm_employee_npf`. Adding a country means a Go release.
2. **Names lie.** `pack/gambia.go` stores Gambia PAYE in a US struct field called `Federal`. There are three near-identical installers.
3. **Payslip has four fixed tax columns** (`federal_tax_cents`, `state_tax_cents`, `fica_cents`, `other_deductions_cents`).
   Kenya needs six lines. Worker side and company side are not modelled the same way.
4. **Rules are scoped to the tenant, not the company.** `tenantCountry()` reads `tenants.country`.
   A Kenya company inside a US group would get US tax.
5. **Country is not set at signup** in the form, so companies start as US/USD.
6. **Proven gaps from parity research:** pay components have no customer-editable formula a user can see (§5.6.1);
   no retro/arrears recalculation proof (§5.6.3); no payslip PDF/email (§5.6.5, basic gap 7);
   no payroll calendar (§5.6.6); mid-year hire year-to-date tax unverified (§5.6.7);
   approved time/shifts → pay join unverified (§5.9.1); no statutory filing, only exports (§5.7, basic gap 17);
   no payment file per country (basic gap 16); no work-permit expiry tracking (§5.8.2).

Money today is integer cents in Go — deterministic and safe. That stays. It meets the spec's "no float64 for money" rule.

---

## 2. The design (already agreed, now made permanent)

Five layers. Each layer only reads the layer below it. **No layer names a country.**

```
5  Agent       one conversation over people, pay and books (existing judge + permissions)
4  Org         group → company → division → department → team (existing tree, completed)
3  Scope       every rule, pack, run and book belongs to ONE company (legal_entities)
2  Statutory   ordered list of statutory lines, dated, per country (the new table)
1  Pack        a country is one JSON file per period: accounts, lines, tests, source
```

**One engine. Packs are data. Scope is the company. The agent sits on top.**

### How a calculation will work after this plan

1. Find the worker's company. Read its country.
2. Read statutory lines where `effective_from <= pay date <= effective_to` (or still open). Sort by `order`.
3. Pick each worker's line set by **tax group** (resident / non-resident / default). Missing group → default line + visible warning. Never guess silently.
4. For each line: get its base, run bands or its small formula, round at the end of the line.
   - `worker` side reduces net pay.
   - `employer` side adds company cost only.
   - `both` does each.
5. Store one result row per worker per line (base, rate, amount, company amount, rule version).
6. Payslip stores the amounts and the pack version it used. **A finished payslip never recalculates.**
   New law = new dated rows. Old version is closed, never overwritten.

### Where rules live (answering "DB or file?")

Both, in roles. The **file** holds the verified source data. The **database** holds dated rows seeded from files.
One generic installer: read file → run every test case → if one fails, write nothing → if all pass, write rows in one transaction, close the old version, record source and file hash, write audit entry.
No `if country ==` anywhere in the calculation path after Phase 0. Forever.

---

## 3. Reuse-versus-new map

| Spec area | Reuse (exists) | Extend | New |
|---|---|---|---|
| Compensation (§4–5) | `pay_components`, `pay_elements`, salary bands | component formulas a customer can edit safely (`rulcalc`), calculation methods, dependencies | compensation structures (reusable bundles) + assignments (person / employment / department / position / grade / location / category) with dated overrides |
| Employment (§6) | `employees`, `employment_terms`, assignments | employment classification extensible (custom field kinds, not fixed columns) | multiple employment records per person, fully wired to payroll |
| Eligibility (§7) | `employee_tax_profiles`, custom fields (`field_defs`) | tax group, exemptions | eligibility evaluator: nationality incl. multiple, tax residency, immigration status, work location, age/disability only where law requires; **immigration documents: type, number, issuing country, status, issue/expiry dates, renewal alerts**; non-resident rate only when residency is confirmed/documented, else default + warning |
| Inputs (§8–9) | time entries, shifts, leave, employees | normalized input record with source, period, approval status for every input | input collection for orgs without attendance, hourly/daily work, commissions from sales records, external/manual/agent-prepared inputs |
| Compliance (§10) | `rules`, `rule_versions`, `rulcalc` | effective dates, order, side, base, account on lines | statutory lines table, country packs (JSON), generic installer, per-country tests, verified/draft/outdated labels |
| Engine (§11) | `calcLine` logic, money cents, YTD fields | method registry in Go (fixed, percentage, progressive, capped, tiered, min/max, threshold, formula, quantity, hourly/daily, attendance, component-dependent) | one engine loop replacing the country chain; explainable result (rules used, bases, rates, rounding) |
| Lifecycle (§12–13) | runs, groups, cycles, correct/void, off-cycle/bonus/retro | payroll calendar, cut-offs, frequencies incl. weekly/daily/custom | scenario engine: joiner/leaver mid-period, retro raise, transfers, tax-residency change, unpaid leave, multiple employments/currencies/groups, negative net, failed payment, correction/reversal, final settlement, rule-change recalculation as explicit correction runs (never silent history rewrite) |
| Governance (§14) | agent judge, modes, module permissions, approvals | payroll-specific permissions | separable duties: who can prepare / modify inputs / approve / pay / reverse; approval thresholds; agent never approves its own consequential work unless org config explicitly allows and it is audited |
| Payments (§15) | payment runs, employee bank | — | payment files per country (bank file, mobile money bulk), batch states, failed-payment handling, idempotency keys, reconciliation to journals |
| Payslips (§16) | payslips data, documents | — | payslip PDF with company template, email delivery, employee self-service history, YTD summary |
| Accounting (§17) | journals, `payroll_journal_mapping`-style posting, liabilities | per-line liability accounts | balanced journal from finalised run, duplicate-posting prevention, dept/project/cost-centre allocation, reversal handling |
| Reports (§18) | payroll cost, headcount, garnishment reports | per-line totals | cost by dept/location/category, employer contributions, tax/pension liabilities, overtime, trends, budget vs actual, statutory report data + filing calendar |
| Filing (§10, §18) | tax export, year-end | — | honest per-country status: verified filing / export-only / unsupported. Never claim compliance we have not verified. Filing for Gambia first (export), Kenya second. |
| Audit/security (§21) | tenant isolation everywhere, admin log, audit_log | payroll audit screen for customers (who changed what, old → new) | immutable finalised snapshots, reproducible calculations, sensitive-field handling for bank/ID documents |

---

## 4. The phases (your spec §23 order, with Phase 0 first)

Sizes are working days for one focused engineer. They exclude waiting on accountant sign-off or provider credentials.
Every phase ends with proof you can see. Nothing is called done on my word alone.

### Phase 0 — Foundation: country as data (10 days)  ← this is the base everything stands on

| ID | Work | Done when (proof) |
|---|---|---|
| P0.1 | Statutory lines: extend `rules`/`rule_versions` (effective dates, order, side, base, account, tax group) — tests first, then code | Migration applies on a copy of the live DB shape; old data intact |
| P0.2 | Pack file `packs/gm/2026.json` (GRA bands, tests, source) + one generic installer (tests fail = nothing written) | A deliberately wrong test case makes install fail and writes zero rows |
| P0.3 | Engine loop replaces the `if country` chain; results become per-line rows; payslip stores pack version | **Gambia D30,000 payslip before/after matches to the cent; US and UK vectors still pass on the same code** |
| P0.4 | Company scope: rules and runs read the company country (`entityCountry`), not the tenant | Two-company test (KE + GB in one tenant) — each uses its own rules and books |
| P0.5 | Delete `gambia.go`, `DefaultGambia2026`, the three installers, fixed federal/FICA slots in the calc path | `grep` shows no country code in the calculation path |

**Gate:** all existing countries (GM, US, UK) run through one code path. No `if country` in `payroll.go`.
An accountant signs the Gambia test sheet. Until signed, the pack stays draft and cannot run real payroll.

### Phase 1 — Compensation and employment (25 days)  [spec Phase 1]

| ID | Work | Done when |
|---|---|---|
| P1.1 | Initial component library (earnings, deductions, company-funded) as editable data, not columns | Org admin creates housing, transport, overtime, commission etc. from the library |
| P1.2 | Customer-editable component formulas via `rulcalc` (percentage of basic, capped, hourly, daily, quantity, attendance) with test-before-save | A new component nobody anticipated (e.g. location allowance) works with **zero schema change and zero release**; a component cannot mark pay legally tax-exempt — compliance decides treatment |
| P1.3 | Compensation structures + assignments (person, employment, department, position, grade, location, category), dated overrides, optional vs mandatory | Sales bundle, hospital bundle and executive bundle coexist; one person overrides one line with audit |
| P1.4 | Employment model completed: person ≠ employment; multiple employments; extensible classification (permanent, temporary, fixed-term, part-time, casual, hourly, daily, weekly, seasonal, contract, custom) | One person holds a full-time post + part-time post and is paid correctly on both |

### Phase 2 — Inputs and calculation engine (28 days)  [spec Phase 2]

| ID | Work | Done when |
|---|---|---|
| P2.1 | Normalized payroll inputs: source + period + approval status + audit for every input (compensation, attendance, shifts, overtime, leave, commissions, bonuses, expenses, loans, manual, agent-prepared, external) | Engine consumes the same shape whether input came from attendance, a CSV, or the agent |
| P2.2 | Working time completed: schedules, rotating/split/night/on-call shifts, overtime rules (multiplier after N hours, weekend, holiday), corrections; attendance optional per org | **Approved time and shifts provably change pay** (test); a fixed-salary org with no attendance runs payroll untouched |
| P2.3 | Leave completed: accruals, balances, carry-over, encashment, partial days, unpaid leave effect on pay | Unpaid leave reduces that period's pay once, correctly |
| P2.4 | Calculation method registry in Go + dependency-aware order per country rules; marginal progressive bands; rounding stages configurable | Every method in §11 has unit tests; Kenya-style "deduct X before tax" ordering works from data |
| P2.5 | YTD/cumulative tax verified incl. mid-year hires; multiple rates per employee (hourly + salary) | Mid-year hire vector matches accountant sheet |

### Phase 3 — Country compliance and eligibility (22 days + 5–10 per new country)  [spec Phase 3]

| ID | Work | Done when |
|---|---|---|
| P3.1 | Eligibility evaluator: conditions (AND/OR, nested), tax groups, exemptions; worker attributes incl. multiple nationalities, tax residency, work location, employment type | Changing tax residency mid-year switches lines from the right date; nationality alone never decides |
| P3.2 | Immigration/residence tracking: document type/number, issuing country, status, issue/expiry, renewal alerts; confirmed-residency flag gates non-resident rates | Expired permit raises alert before the run; unconfirmed residency → default line + warning on payslip |
| P3.3 | Gambia pack completed: PAYE + social security worker/employer lines (`gm_ss_worker`, `gm_ss_employer`) once rates confirmed by accountant | Signed test sheet; worker/employer split shown separately on payslip and journal |
| P3.4 | Kenya pack: PAYE bands, personal relief, NSSF Tier I+II, SHIF, Housing Levy, NITA, HELB, accounts, VAT | **KES 100,000 vector exact:** NSSF 6,000 · SHIF 2,750 · Housing 1,500 · taxable 89,750 · PAYE 19,308.35 after 2,400 relief · net 70,441.65 · employer cost 107,550 |
| P3.5 | Pack lifecycle: draft → verified → published; version per law change; old payslips never move | Installing a new version leaves a 2025 payslip byte-identical |
| P3.6 | Legislative monitoring workflow: agent watches official sources, drafts update + tests, human approves; never auto-publishes | Draft update arrives with source links and failing/passing tests visible |

### Phase 4 — Processing, approvals, governance (15 days)  [spec Phase 4]

| ID | Work | Done when |
|---|---|---|
| P4.1 | Full lifecycle completed: periods, groups, calendars, preparation, validation, exceptions, review, approval, finalisation; frequencies monthly/weekly/biweekly/semimonthly/daily/custom; off-cycle, advances, corrections, reversals, supplementary, final settlements | Two frequencies run side by side in one org |
| P4.2 | Payroll calendar: cut-off, approval deadline, reminders (email) | Deadline email arrives once, on time |
| P4.3 | Scenario suite (§13) implemented as tests: joiner/leaver mid-period, retro raise, promotion, transfers, residency/nationality change, leave types, overtime, multiple employments/structures/groups/currencies, negative net, insufficient earnings, failed payment, correction, reversal, retirement, final settlement, rule change | Every scenario has a named automated test; historical runs never silently rewritten |
| P4.4 | Governance: prepare/modify/approve/pay/reverse permissions, thresholds, multi-level approval, separation of duties | Agent prepares, human approves; payment cannot execute without approval path configured |

### Phase 5 — Accounting and payments (14 days)  [spec Phase 5]

| ID | Work | Done when |
|---|---|---|
| P5.1 | Journal from finalised run: expenses, liabilities per line, salary payable; dept/project/cost-centre allocation; duplicate-post guard; reversal support | Journal balances and ties line-by-line to payslip rows |
| P5.2 | Payment preparation: bank file, mobile-money bulk file, cash/cheque tracking, partial and failed payments, references per employee | File opens in the expected format for Gambia (and Kenya M-Pesa) |
| P5.3 | Reconciliation: payroll ↔ payments ↔ journals ↔ bank | One screen shows any mismatch with the run and journal ids |

### Phase 6 — Payslips, reports, filing (20 days)  [spec Phase 6]

| ID | Work | Done when |
|---|---|---|
| P6.1 | Payslip PDF (company template) + email to employee + employee history access + YTD | Employee receives a correct PDF by email |
| P6.2 | Reports: cost by dept/location/category, gross/net, employer contributions, liabilities, overtime, allowances, distribution, headcount, trends, budget vs actual, YTD | Numbers tie to run totals; permissions respected |
| P6.3 | Statutory reports + filing calendar + honest status per country (Gambia export first, labelled clearly) | Remittance totals per authority tie to liability accounts |

### Phase 7 — Agent operations on payroll (14 days)  [spec Phase 7]

| ID | Work | Done when |
|---|---|---|
| P7.1 | Agent actions completed and catalogued: gather inputs, flag missing data, prepare, calculate, explain, detect anomalies, prepare reports/payslips/payment batches, reconcile, monitor obligations, draft filings — always through existing judge + permissions | "Why did payroll cost rise?" answered with the payslip and journal ids behind the number |
| P7.2 | Anomaly checks: unusual pay change, missing tax group, expired permit, duplicate payment risk | Flags appear before approval, not after |
| P7.3 | Legislative monitoring goes live (with P3.6) | New-law draft prepared with tests; human publishes |

**Total: about 148 working days (Phase 0–7), roughly 7 months with review and fixes.**
This replaces the earlier 105-day figure, which was based on grouped headings. The full item-by-item list is §11 below.
Plus 5–10 days per additional country pack after Kenya. Excludes accountant/legal waiting time and provider credentials.

**Suggested launch slice:** Phase 0 → 1 → 2 → 3 (Gambia complete, Kenya pack) → 4 core.
That is roughly 16–18 weeks to a payroll a real Gambia/Kenya organisation can run.
Phases 5–7 then deepen payments, reporting and agent autonomy. You choose the slice when you approve.

---

## 5. Testing — how we will prove it, not just claim it

- Unit tests for every calculation method; eligibility tests; progressive-band, threshold, cap, rounding tests.
- Component tests, multiple-employment, multiple-country, effective-date, retro tests.
- Integration: migrations on copies of real DB shape; journal reconciliation; payment idempotency; permissions/approvals.
- Historical reproducibility: rerun a finalised run from stored inputs + versions → identical numbers.
- Regression vectors per published pack: Gambia (D30,000 and band edges), US, UK, Kenya KES 100,000.
- No invented rates presented as law. Every pack line carries source + verification status. Unverified = draft = cannot run real payroll.

---

## 6. Launch gate — payroll is done only when all of these are true (spec §24, in plain words)

1. An organisation can create a pay component we never anticipated — no developer needed.
2. Different workers can have different pay packages in the same run.
3. Multiple employments for one person calculate correctly.
4. Different pay frequencies coexist.
5. Attendance can be used or ignored, per organisation.
6. Gambia and Kenya (two very different systems) run on the same engine, from data.
7. Eligibility (residency, permits, exemptions) is evaluated correctly and visibly.
8. A law change is a new dated version; history never corrupts.
9. Every calculation is explainable and reproducible years later.
10. The agent works inside configured permissions; humans approve consequential actions.
11. Payments, journals and payroll reconcile to the cent.
12. Historical payroll stays auditable and unchanged.
13. The full test suite passes, including the scenario list.

---

## 7. Rules that stay permanent during all phases

- No country name in `payroll.go`. Adding a country or a tax = new data file + tests. No release.
- Rules live as **dated DB rows seeded from pack files**. Paid payslips store amounts + pack version, forever.
- Users never see raw technical errors. Detail goes to the admin log; users get calm plain-language messages.
- Users never choose a model. Server env `XEEM_MODEL` only.
- Every user/company sees **only its own data**. Tenant isolation enforced in Go on every payroll read/write.
- A new company must never see demo/test data or another company's records.
- `apps/api/internal/auth/auth_disable.go` is a temporary test shortcut only. **It must be deleted before any user trial or launch** (separate explicit approval).
- Agent never silently publishes legal changes, alters finalised payroll, or executes payment without the configured approval path.

---

## 8. Risks and honest limits

| Risk | Why it hurts | What we do |
|---|---|---|
| Tax numbers wrong | Legal problem for the customer | Signed test sheets per pack; draft until signed; source on every line |
| Legal facts not yet confirmed | Gambia social-security split/rates and any non-resident rate are open | Listed as open questions below — not invented |
| Filing is country-by-country law | Each return format is separate work | Export-first, honestly labelled; filing added per country with verification |
| Engine grows special cases again | Flexibility dies quietly | Gate rule: no `if country` in calc path, checked in review |
| Scope creep | 7 phases is a lot | Phase gates. Each phase returns for your review before the next starts |
| Payment providers differ per country | Bank/mobile-money rails vary | File-based first (works everywhere); direct integrations behind provider interfaces later |

Not in this plan (separate decisions): employer of record, corporate cards, earned-wage access (§5.6.10 — only if you explicitly approve it later), native mobile app, direct tax-authority filing partnerships.

---

## 9. Open questions needing an accountant (not blockers for Phase 0)

1. Gambia social security: worker rate, company rate, bases, caps? (Currently expected as `gm_ss_worker` + `gm_ss_employer`.)
2. Gambia: is there a separate non-resident rate, and what confirms residency in law?
3. Gambia filing: what exact export does GRA accept today?
4. Kenya pack sign-off: who signs the KES 100,000 sheet and the P10/P9 data?

---

## 10. Decisions I need from you

1. **Approve this plan as written?** Approve / adjust / reject — say which part to change.
2. **Start slice:** Phase 0 only first (recommended — you see the Gambia proof before anything else), or jump straight to the launch slice (Phase 0–3 + 4 core)?
3. **First country proof:** Gambia first (already live, fastest), then Kenya forces the design right. Agree?
4. **Accountant:** who signs the Gambia and Kenya test sheets? I can prepare them; I cannot sign them.

**Approval means:** I start Phase 0 only — statutory table, `packs/gm/2026.json`, generic installer, engine loop — then bring you the Gambia before/after proof (D30,000 to the cent) before deleting the old code and before Phase 1.
**I will not build anything until you approve.**


---

## 11. Full spec coverage checklist — every item in your spec, as its own task

How to read this table:
- **Phase** — where the work happens in §4. "Plan" means this document already does it; no code.
- **Proof** — what you will be shown. Nothing is done on my word alone.
- **Tag** — Reuse = already built. Extend = exists, needs work. New = must be built.

### §1 Objective and §2 Inspection (plan stage)

| # | Item | Phase | Proof | Tag |
|---|---|---|---|---|
| 1.1 | Objective: payroll inside Xeem, not a separate product | Plan | This plan is a Xeem module plan | Reuse |
| 1.2 | Works for any size, industry, country, employment structure | Plan | Scope line in §0; every phase tested multi-country | Reuse |
| 1.3 | No schema/engine rewrite for new country, component, category, method | 0–3 | Kenya added from one JSON file, zero Go change in calc path | New |
| 2.1 | Inspect architecture | Plan | §1 of this plan | Done |
| 2.2 | Identify employee/org/department/position/contract/accounting/attendance/leave/permissions/agent/approval/workflow | Plan | §1 tables name the tables | Done |
| 2.3 | Identify DB tables, APIs, services, reusable parts | Plan | §1 + §3 reuse map | Done |
| 2.4 | Understand agentic interface | Plan | §1 agent judge row | Done |
| 2.5 | Identify existing payroll | Plan | §1 blocks 1–6 | Done |
| 2.6 | Identify calculation/journal/payment/audit infrastructure | Plan | §1 rows | Done |
| 2.7 | Identify UI conventions | Plan | §11 §23 row 8 below | Extend |

### §3 Architecture

| # | Item | Phase | Proof | Tag |
|---|---|---|---|---|
| 3.1 | Next.js UI (existing) | 1–7 | Payroll screens use existing design system | Reuse |
| 3.2 | Go payroll services/engine (existing backend) | 0–7 | Engine in Go, tests pass | Reuse |
| 3.3 | PostgreSQL (existing) | 0–7 | Migrations apply in tests | Reuse |
| 3.4 | Existing agent infrastructure | 7 | Agent actions run through judge | Reuse |
| 3.5 | Existing background jobs | 2, 4, 6 | Reminders/filing-calendar jobs run on schedule | Reuse |
| 3.6 | Existing object storage for documents/files | 6 | Payslip PDFs stored and retrievable | Reuse |
| 3.7 | No new infrastructure without proven need | All | Any proposal returns to you first | Rule |
| 3.8 | Domain boundaries: compensation mgmt; earnings/deductions; employment records; inputs; calculations; country compliance; processing; payments; reporting; accounting; governance/audit | 0–7 | §20 package rows below | New |

### §4 Flexible compensation system

Initial library — each seeded as editable data, none becomes a database column:

| # | Item | Phase | Proof | Tag |
|---|---|---|---|---|
| 4.1 | Earnings library: basic salary, housing, transport, meal, communication, medical, education, utility, hardship, shift, night, overtime, weekend pay, public holiday pay, commission, performance bonus, annual bonus, 13th-month pay, gratuity, tips/service charges, benefits-in-kind, reimbursements, other org-defined | 1 | Library screen shows each; assign one to a worker; run payslip | Extend (`pay_components` exists) |
| 4.2 | Deduction library: income tax, worker social security, worker pension, health insurance, insurance premiums, union dues, loan repayments, salary advance recovery, court-ordered, voluntary savings, other statutory/org deductions | 1 | Same proof per kind | Extend |
| 4.3 | Company-funded library: employer social security, employer pension, employer health insurance, workers' comp, employer insurance, retirement benefits, statutory levies, other employer-funded | 1 | Employer-cost total changes; worker net does not | Extend |
| 4.4 | Unique ID + organisation ownership per component | 1 | Tenant-isolation test: company B cannot see company A's component | Extend |
| 4.5 | Name, description, category | 1 | Screen shows all three | Extend |
| 4.6 | Fixed amount | 1 | Vector test | Extend |
| 4.7 | Percentage calculation | 1 | Vector test (e.g. 10% of basic) | New in `rulcalc` wiring |
| 4.8 | Formula-based calculation | 1 | Customer writes formula, test-before-save blocks bad formula | Extend |
| 4.9 | Hourly calculation | 1+2 | Hours × rate vector | Extend |
| 4.10 | Daily calculation | 1+2 | Days × rate vector | Extend |
| 4.11 | Usage-based calculation | 2 | Units vector (e.g. per-trip, per-piece) | New |
| 4.12 | Attendance-based calculation | 2 | Days present vector | New |
| 4.13 | Quantity-based calculation | 2 | Quantity vector | New |
| 4.14 | Recurring or one-time | 1 | One-time bonus does not repeat next run | Extend |
| 4.15 | Eligibility conditions per component | 1+3 | Ineligible worker gets zero, with reason shown | New |
| 4.16 | Effective dates per component | 1 | Change applies from its date only | Extend |
| 4.17 | Currency per component | 1 | Multi-currency run vector | Extend |
| 4.18 | Minimum and maximum limits | 1 | Capped/floored vectors | New |
| 4.19 | Frequency per component | 1 | Monthly vs weekly payslip test | Extend |
| 4.20 | Priority and calculation order | 1+2 | Order-dependent vector (commission on overtime) | New |
| 4.21 | Applicable employee groups | 1 | Group-only component proof | Extend |
| 4.22 | Optional or mandatory assignment | 1 | Unassigned optional = zero effect on pay | Extend |
| 4.23 | Tax and contribution classifications (set by compliance, never by the label) | 0+3 | Component marked "exempt" by user still taxed per pack — test proves it | New |
| 4.24 | Accounting mapping per component | 5 | Journal line uses mapped account | Extend |
| 4.25 | Approval requirement where applicable | 4 | Component needing approval blocks run until approved | Extend |
| 4.26 | Dependencies (e.g. transport = % of basic) | 1+2 | Dependency vector; circular dependency rejected with plain message | New |
| 4.27 | Values change over time (history kept) | 1 | Old payslip keeps old value after edit | Extend |
| 4.28 | Depends on attendance/shifts/performance/sales/approved expenses/Xeem records | 2 | Each source feeds a payslip in tests | New/Extend |
| 4.29 | Org creates unanticipated component, no developer, no schema change | 1 | Worked example in proof session | New |

### §5 Compensation structures and assignments

| # | Item | Phase | Proof | Tag |
|---|---|---|---|---|
| 5.1 | Reusable structures (admin bundle, sales bundle, hospital bundle, executive bundle examples) | 1 | Four bundles created and assigned | New |
| 5.2 | Assign to: individual employees | 1 | Person-level proof | New |
| 5.3 | Assign to: employment records | 1 | Second job of same person gets different bundle | New |
| 5.4 | Assign to: departments | 1 | Dept-wide proof | New |
| 5.5 | Assign to: positions | 1 | Position proof | New |
| 5.6 | Assign to: grades and salary bands | 1 | Band proof | Extend (`salary_bands`) |
| 5.7 | Assign to: locations | 1 | Location proof | New |
| 5.8 | Assign to: employee categories | 1 | Category proof | New |
| 5.9 | Assign to: other org-defined groups | 1 | Custom group proof | New |
| 5.10 | Individual overrides: authorised, dated, audited | 1 | Override shows who/when/old/new | New |
| 5.11 | Worker not forced to have every component | 1 | Partial package payslip | Extend |
| 5.12 | Multiple structures coexist in one org | 1 | Two bundles in one run | New |

### §6 Employee and employment model

| # | Item | Phase | Proof | Tag |
|---|---|---|---|---|
| 6.1 | Person ≠ employment; multiple employment records (full-time + part-time + consulting examples) | 1 | One person, three records, three correct pays | Extend (`employees` + `employment_terms`) |
| 6.2 | Employment ID | 1 | Shown on payslip | Extend |
| 6.3 | Contract and classification | 1 | Filter/report proof | Extend |
| 6.4 | Position and department | 1 | Payslip + reports | Reuse |
| 6.5 | Work location | 1 | Location report | Extend |
| 6.6 | Start and end dates | 1+4 | Joiner/leaver scenarios (§13) | Extend |
| 6.7 | Salary structure | 1 | Bundle attached to record | New |
| 6.8 | Compensation assignments | 1 | §5 proofs | New |
| 6.9 | Working schedule | 2 | Schedule drives attendance pay | Extend |
| 6.10 | Pay frequency | 4 | Two frequencies, one org | Extend (`pay_groups`) |
| 6.11 | Currency | 3 | Multi-currency scenario | Extend |
| 6.12 | Jurisdiction | 3 | Country switch mid-year proof | New |
| 6.13 | Tax classification | 3 | Tax-group switch proof | Extend (`employee_tax_profiles`) |
| 6.14 | Exemptions | 3 | Exempt worker vector | Extend |
| 6.15 | Employment status | 1 | Status history kept | Reuse |
| 6.16 | Effective-dated changes | 1 | Dated change proof | Extend |
| 6.17 | Classifications: permanent, temporary, fixed-term, part-time, casual, hourly, daily, weekly, seasonal, contract-based | 1 | Each classification created; casual/daily paid from attendance | Extend |
| 6.18 | Additional/custom classifications without schema change | 1 | Custom kind added from screen | Extend (`field_defs`) |

### §7 Eligibility and legal classification

| # | Item | Phase | Proof | Tag |
|---|---|---|---|---|
| 7.1 | Nationality incl. multiple nationalities | 3 | Dual-national worker vector | New |
| 7.2 | Tax residency | 3 | Residency change switches lines from correct date | New |
| 7.3 | Immigration and residency status: document type, number, issuing country, status, issue date, expiry date, renewal alerts | 3 | Expired permit alerts before run; alerts list visible | New |
| 7.4 | Work location | 3 | Location-rule proof | New |
| 7.5 | Employment location | 3 | Same | New |
| 7.6 | Employment type | 3 | Type-rule proof | Extend |
| 7.7 | Contract type | 3 | Same | Extend |
| 7.8 | Employee category | 3 | Same | New |
| 7.9 | Age, where law requires | 3 | Age-rule test with synthetic law | New |
| 7.10 | Disability status, where lawful and legally relevant | 3 | Collected only with documented legal basis flag | New |
| 7.11 | Industry classification | 3 | Industry levy line proof | New |
| 7.12 | Tax classification | 3 | Person 6.13 | Extend |
| 7.13 | Exemptions | 3 | Person 6.14 | Extend |
| 7.14 | Org-defined + jurisdiction-specific attributes, no schema change | 3 | New attribute added from screen, used in rule test | New (`field_defs`) |
| 7.15 | Effective-dated eligibility changes | 3 | Mid-year residency change proof | New |
| 7.16 | No sensitive data without documented need | 3 | Attribute register shows legal basis per sensitive attribute | New |
| 7.17 | Non-resident rate only when residency confirmed/documented; else default + warning | 0+3 | Unconfirmed worker payslip shows warning text | New |

### §8 Payroll inputs

| # | Item | Phase | Proof | Tag |
|---|---|---|---|---|
| 8.1 | Sources: compensation records, attendance, schedules, overtime, approved leave, unpaid absences, shifts, commissions, bonuses, approved expenses, salary adjustments, loans/advances, external integrations, authorised manual entries, agent-prepared (needs approval) | 2 | Each source feeds a test payslip | Extend/New per source |
| 8.2 | Every input keeps source, period, approval status, audit history | 2 | Input list shows all four | New |
| 8.3 | Engine consumes normalised validated inputs from any source | 2 | Same input via CSV and manual = same payslip | New |
| 8.4 | Org shapes: with attendance; fixed salary no attendance; hourly/daily; sales/output-based; external attendance; manual approved inputs | 2 | Six org-shape tests pass | New |

### §9 Working time, attendance and leave

| # | Item | Phase | Proof | Tag |
|---|---|---|---|---|
| 9.1 | Schedules: fixed, flexible, rotating, split, night, on-call, multiple shifts, part-time, hourly/daily | 2 | Each drives pay in tests | Extend (shifts exist) |
| 9.2 | Overtime, weekend work, public holiday work pay rules | 2 | Multiplier vectors (1.5x, 2x) | New |
| 9.3 | Late arrivals, early departures, absences, attendance corrections | 2 | Correction changes payslip once, audited | Extend |
| 9.4 | Different arrangements per worker/department/location/record | 2 | Mixed-org test | Extend |
| 9.5 | Leave kinds: annual, sick, maternity, paternity, parental, unpaid, compassionate, study, special, other configurable | 2 | Each kind created; unpaid reduces pay; paid does not | Extend |
| 9.6 | Accruals, balances, carry-overs, encashments, partial-day leave, statutory requirements per country | 2+3 | Balance rollover test; pack supplies statutory minimums | Extend |
### §10 Country compliance engine

| # | Item | Phase | Proof | Tag |
|---|---|---|---|---|
| 10.1 | Hierarchy: national, then state/provincial/regional/municipal, then org policy, then individual agreement; law always wins | 0+3 | Org policy cannot override mandatory line (test) | New |
| 10.2 | Obligations: income tax, progressive brackets, flat tax, credits, allowances, taxable benefits, social security, employer contributions, worker contributions, pension, health insurance, workers' compensation, statutory levies | 0+3 | Gambia + Kenya packs cover applicable subset, each line sourced | New |
| 10.3 | Thresholds; min/max contribution bases; annual + monthly limits; exemptions | 0+3 | Cap/floor vectors per pack | New |
| 10.4 | Residency distinctions; nationality distinctions only where law requires; employment-category distinctions; industry obligations | 3 | Each distinction tested or proven absent per law | New |
| 10.5 | Reporting requirements; filing deadlines; other statutory obligations | 3+6 | Filing calendar shows deadlines per pack | New |
| 10.6 | Rules as structured versioned data, not Go country code | 0 | Grep gate: no country code in calc path | New |
| 10.7 | Eligibility conditions; AND/OR groups; nested conditions; comparison operators | 3 | Evaluator tests incl. nested AND/OR | New |
| 10.8 | Thresholds, ranges, progressive brackets (marginal), fixed amounts, percentages, capped %, min/max contributions, formulas, credits, exemptions | 0+3 | Unit test per feature | New (extends `rulcalc`) |
| 10.9 | Calculation bases; component inclusion/exclusion per line | 0 | Kenya before-PAYE ordering from data | New |
| 10.10 | Effective dates; priority/precedence; worker vs employer side; currency; rounding rules; annual + cumulative calculations | 0+2 | Dated-version tests; cumulative/YTD vectors | New |
| 10.11 | Controlled Go method registry; never arbitrary code/SQL from DB; safe expression language only | 0 | Registry in code review; `rulcalc` unchanged | Reuse+Extend |
| 10.12 | Package fields: country/jurisdiction IDs, version, effective date, expiry, publication status, legal sources, verification status, approval records, regression tests | 0 | Package screen shows all; missing source blocks publish | New |
| 10.13 | Never overwrite published packages; run keeps exact package + rule versions | 0 | Old payslip unchanged after new version (byte test) | New |
| 10.14 | Legislative monitoring: research, compare, find affected calculations, draft updates, generate tests, notify reviewers | 3+7 | Draft update arrives with sources + test results | New |
| 10.15 | No silent auto-publish; human approval required; verified/unverified/outdated/unsupported shown honestly | 3 | Status labels visible; draft pack cannot run real payroll | New |

### §11 Calculation engine

| # | Item | Phase | Proof | Tag |
|---|---|---|---|---|
| 11.1 | Go engine; money in integer cents (no float64 money); deterministic. Cents chosen to match existing engine/tests | 0+2 | Same inputs twice = identical output | Reuse+Extend |
| 11.2 | Computes: gross, taxable, pensionable, contribution bases, employer contributions, worker deductions, progressive tax, cumulative YTD, credits, thresholds, caps/floors, proration, rounding, multiple currencies, retroactive adjustments, final settlements | 2+3 | Named test per item | Extend |
| 11.3 | Methods: fixed amount, flat %, progressive %, tiered, capped %, min contribution, max contribution, threshold, formula, quantity, hourly, daily, attendance, component-dependent | 1+2 | Unit test per method | New |
| 11.4 | New methods by controlled code extension, no schema change | 2 | New method = registry entry + tests only | New |
| 11.5 | Order steps 1-13: collect approved earnings; attendance earnings; overtime/bonuses; gross; taxable; pensionable/contribution bases; statutory worker deductions; employer contributions; voluntary deductions; limits/priorities; net pay; total employer cost; full breakdown. Reorderable per country data | 0+2 | Kenya order proof; synthetic pack with different order proves reorder works | New |
| 11.6 | Progressive bands marginal; rounding at legally correct stages | 0 | Gambia band-edge vectors: 4165, 12505, 24980, 41595, 133270 | New |

### §12 Payroll lifecycle

| # | Item | Phase | Proof | Tag |
|---|---|---|---|---|
| 12.1 | Stages: periods, groups, calendars, preparation, input collection, validation, calculation, exception detection, review, approval, finalisation, payment preparation, payment execution, accounting posting, statutory reporting, reconciliation, historical records | 4 (+5, 6) | End-to-end run walks every stage | Extend (lifecycle exists) |
| 12.2 | Frequencies: monthly, weekly, biweekly, semimonthly, daily, custom; different groups/schedules in one org | 4 | Two-frequency org test | Extend |
| 12.3 | Off-cycle, advances, corrections, reversals, supplementary payments, final settlements | 4 | Each run type executed in tests | Extend |
| 12.4 | No duplicates: idempotency + state transitions block double calculate/pay/post | 4+5 | Double-submit tests fail closed | New |

### §13 Scenarios — each one is its own test

| # | Scenario | Phase | Proof | Tag |
|---|---|---|---|---|
| 13.1 | New employee joining halfway through a period | 4 | Prorated vector | Extend |
| 13.2 | Employee termination halfway through a period | 4 | Prorated + final pay vector | Extend |
| 13.3 | Salary increase | 4 | Before/after vectors | Extend |
| 13.4 | Retroactive salary increase | 4 | Arrears delta run | Extend (`retro` exists) |
| 13.5 | Promotion | 4 | New bundle applied automatically | Extend |
| 13.6 | Department transfer | 4 | Cost moves; pay unchanged unless bundle differs | Extend |
| 13.7 | Location transfer | 4 | Location-based lines switch | New |
| 13.8 | Change in employment type | 4 | Vector | Extend |
| 13.9 | Change in tax residency | 4 | Lines switch from change date | New |
| 13.10 | Change in nationality where legally relevant | 4 | Vector, or proven irrelevant per pack | New |
| 13.11 | Unpaid leave | 4 | Reduced-pay vector | Extend |
| 13.12 | Paid leave | 4 | Full-pay vector | Extend |
| 13.13 | Sick leave | 4 | Pack-rule vector | Extend |
| 13.14 | Overtime | 4 | Person 9.2 vectors in a real run | Extend |
| 13.15 | Multiple employments | 4 | Person 6.1 proof in a run | Extend |
| 13.16 | Multiple compensation structures | 4 | Person 5.12 in a run | New |
| 13.17 | Multiple payroll groups | 4 | Two groups, one company | Extend |
| 13.18 | Multiple currencies | 4 | FX vector with rate source | Extend |
| 13.19 | Negative net pay | 4 | Blocked or handled per org policy — explicit test | New |
| 13.20 | Insufficient earnings for deductions | 4 | Priority/limit test | New |
| 13.21 | Failed employee payment | 5 | Retry/repair flow test | New |
| 13.22 | Payroll correction | 4 | Correct run type | Reuse |
| 13.23 | Payroll reversal | 4+5 | Journal + payslips reversed together | Extend |
| 13.24 | Retirement | 4 | Final settlement vector | New |
| 13.25 | Death-related final settlement where applicable | 4 | Pack-flagged handling test | New |
| 13.26 | Statutory rule changes | 0+4 | Mid-year new version; old runs unmoved | New |
| 13.27 | Recalculation of historical payroll | 4 | Explicit correction run only; never silent rewrite | New |
### §14 Governance and agent autonomy

| # | Item | Phase | Proof | Tag |
|---|---|---|---|---|
| 14.1 | Agent can: gather inputs; identify missing info; prepare payroll; calculate; explain calculations; detect unusual changes; identify compliance exceptions; prepare reports; generate payslips; prepare payment batches; reconcile payments; monitor obligations; suggest corrections; prepare statutory filings — always through judge + permissions | 7 | Each action catalogued and gated | Extend (242-action catalog exists) |
| 14.2 | Config per org: which agents can prepare; modify inputs; approve operations; execute payments; operations needing human approval; approval thresholds; multi-level approvals; separation of duties | 4+7 | Config screen + enforcement tests (agent cannot self-approve payment) | New on existing permissions |
| 14.3 | Permission never from ability alone; approve/finalise/pay/reverse controlled and audited; finalised payroll never silently altered | 4 | Audit log shows every consequential step | Extend |

### §15 Payments

| # | Item | Phase | Proof | Tag |
|---|---|---|---|---|
| 15.1 | Bank transfers, mobile money, cash, cheques — availability per country, never assumed | 5 | Gambia bank + mobile-money files; Kenya M-Pesa file | New (payment runs exist) |
| 15.2 | Payment batches; multiple currencies; multiple employee bank accounts where permitted; partial payments; failed payments; reconciliation; payment confirmations; status + reference per employee | 5 | Batch file test; failed-payment scenario 13.21 | New |

### §16 Payslips and employee access

| # | Item | Phase | Proof | Tag |
|---|---|---|---|---|
| 16.1 | Contents: employee + employment details; pay period; basic salary; individual earnings; allowances; bonuses; overtime; deductions; tax; employee contributions; employer contributions where appropriate; gross pay; net pay; payment information; year-to-date summaries | 6 | Sample PDF checked line by line against run rows | New (data exists) |
| 16.2 | Historical access for employees; organisation-specific layouts; legally required disclosures per pack | 6 | Layout-change test; disclosure lines from pack | New |

### §17 Accounting integration

| # | Item | Phase | Proof | Tag |
|---|---|---|---|---|
| 17.1 | Salary expenses; allowance expenses; bonus expenses; employer contribution expenses; employee deduction liabilities; tax liabilities; pension liabilities; salary payable | 5 | Balanced journal ties to payslip rows | Extend |
| 17.2 | Payment reconciliation; department allocation; project allocation; cost-center allocation; accruals and provisions; payroll reversals | 5 | Allocation test; reversal test | Extend |
| 17.3 | Balanced entries only after approval/finalisation; prevent duplicate posting; references link runs, journals, liabilities, payments; reconcile calculations-payments-ledger | 5 | Duplicate-post test fails closed | New |

### §18 Reporting and analytics

| # | Item | Phase | Proof | Tag |
|---|---|---|---|---|
| 18.1 | Payroll cost by department; by location; by employee category; gross and net payroll; employer contribution totals; tax liabilities; pension liabilities; overtime costs; allowance breakdowns; salary distribution; headcount; payroll trends; budget versus actual; year-to-date summaries; historical comparisons | 6 | Each report totals tie to runs | Extend (some exist) |
| 18.2 | Statutory reports; filing calendars; outstanding obligations | 6 | Calendar + obligation list per pack | New |
| 18.3 | Reports respect organisation permissions and data access | 6 | Restricted-role test | Extend |

### §19 Database

| # | Item | Phase | Proof | Tag |
|---|---|---|---|---|
| 19.1 | Compensation components | 0-1 | Migration test | Reuse |
| 19.2 | Compensation structures | 1 | Migration test | New |
| 19.3 | Compensation assignments; compensation component assignments | 1 | Migration test | New |
| 19.4 | Earnings; deductions; benefits | 1-2 | Run-line rows per kind | Extend |
| 19.5 | Employee employment relationships; employment history | 1 | History preserved test | Extend |
| 19.6 | Payroll input records | 2 | Person 8.2 proof | New |
| 19.7 | Payroll periods; payroll groups; payroll runs | 0-4 | Scoped to company | Reuse+Extend |
| 19.8 | Payroll calculations; calculation line items; calculation snapshots | 0 | Per-line result rows; snapshot immutable test | New |
| 19.9 | Countries; jurisdictions | 0 | Pack seeds countries; jurisdiction on lines | New |
| 19.10 | Compliance packages; payroll rules; rule versions | 0 | Installer tests | Extend (`rules` exists) |
| 19.11 | Rule conditions; rule brackets (structured JSON on the line) | 0+3 | Evaluator tests | New |
| 19.12 | Legal sources; rule approvals | 0 | Publish blocked without source | New |
| 19.13 | Payment batches; employee payments | 5 | Batch tests | Extend |
| 19.14 | Accounting mappings | 0+5 | Person 4.24 proof | Extend |
| 19.15 | Payroll reports; filing obligations | 6 | Person 18 proofs | New |
| 19.16 | Approval records; audit events | 4 | Customer-visible audit screen | Extend (`audit_log`) |
| 19.17 | UUIDs consistent with app; foreign keys; unique constraints; cents amounts (spec decimal maps to cents to match existing engine); effective-dated records; organisation isolation; indexes; transactional operations; referential integrity; JSONB only for extensible attributes/conditions; migrations preserve existing data | 0-7 | Migration tests on copies of live DB shape per phase | Extend |

### §20 Go implementation

| # | Item | Phase | Proof | Tag |
|---|---|---|---|---|
| 20.1 | Logical packages: compensation; employment; inputs; eligibility; compliance; rules; calculations; payroll; approvals; payments; accounting; reporting; audit — inside existing Go service, not new apps | 0-7 | Package map in code review | New organisation of existing code |
| 20.2 | Domain calculations independent of HTTP handlers, database access, agent orchestration | 0-2 | Pure-function tests without DB | Extend |
| 20.3 | Interfaces: loading applicable rules; resolving eligibility; resolving bases; evaluating methods; resolving dependencies; calculating earnings; worker deductions; employer contributions; producing results | 0-3 | Interfaces implemented + tested | New |
| 20.4 | Explainable result: applied rule IDs; rule versions; input references; bases; rates; thresholds; intermediate amounts; rounding decisions; final amounts; excluded rules + reasons where useful | 0+2 | Breakdown on every payslip row | New |
| 20.5 | Deterministic: same inputs + rule versions = same result | 0 | Reproducibility test (22.16) | New |

### §21 Auditability, security and accuracy

| # | Item | Phase | Proof | Tag |
|---|---|---|---|---|
| 21.1 | Strict organisation isolation | 0-7 | Cross-tenant tests per endpoint group | Reuse+Extend |
| 21.2 | Role-based + permission-based access; field-level restrictions where appropriate | 4 | Role tests | Extend |
| 21.3 | Encryption of sensitive information; secure bank-detail handling; protection against unauthorised access | 4 | Review + tests; credential-dependent items flagged honestly, never marked done without proof | Extend |
| 21.4 | Audit trails; approval history; customer-visible who-changed-what screen (old to new) | 4 | Screen test | Extend (`audit_log`) |
| 21.5 | Immutable finalised snapshots; idempotent operations; transactional posting; secure agent permissions | 0+4+5 | Person 12.4 / 17.3 tests | New/Extend |
| 21.6 | Retention and deletion policies | 4 | Policy config + deletion test on synthetic data | New |
| 21.7 | Finalised calculations reproducible from original inputs + engine version + rule versions; never silently modify history | 0+4 | Reproducibility test | New |

### §22 Testing — each type is a required suite

| # | Suite | Phase | Proof | Tag |
|---|---|---|---|---|
| 22.1 | Unit tests for every calculation method | 1-2 | Suite green | New |
| 22.2 | Eligibility evaluator tests | 3 | Suite green | New |
| 22.3 | Progressive tax tests | 0+3 | Band-edge vectors | New |
| 22.4 | Threshold and cap tests | 0-3 | Suite green | New |
| 22.5 | Rounding tests | 0-2 | Suite green | New |
| 22.6 | Compensation component tests | 1 | Suite green | Extend |
| 22.7 | Multiple-employment tests | 1+4 | Suite green | New |
| 22.8 | Multiple-country tests | 0+3 | GM/US/UK/KE vectors on one engine | New |
| 22.9 | Effective-date tests | 0 | Dated-version vectors | New |
| 22.10 | Retroactive adjustment tests | 4 | Person 13.4 proof | Extend |
| 22.11 | Integration tests | 0-7 | Suite green per phase | Extend |
| 22.12 | Database migration tests | 0-7 | Applied on copies, data intact | Extend |
| 22.13 | Accounting reconciliation tests | 5 | Person 5.3 / 17 proofs | New |
| 22.14 | Payment idempotency tests | 5 | Double-pay tests fail closed | New |
| 22.15 | Permission and approval tests | 4+7 | Person 14 proofs | New |
| 22.16 | Historical reproducibility tests | 4 | Person 21.7 proof | New |
| 22.17 | Regression tests for every published country package: Gambia (D30,000 + band edges), US, UK, Kenya KES 100,000 vector | 0+3 | Vectors in pack files, run on every install | New |
| 22.18 | Independently verified legal examples only; never invent rates and present them as real | 0-7 | Source field mandatory per line | Rule |

### §23 Process and §24 Definition of done

| # | Item | Phase | Proof | Tag |
|---|---|---|---|---|
| 23.1 | Existing architecture assessment | Plan | Section 1 of this plan | Done |
| 23.2 | Reuse-versus-new implementation map | Plan | Section 3 | Done |
| 23.3 | Domain model | Plan | Section 11 above, itemised | Done in this file |
| 23.4 | PostgreSQL schema proposal | 0 | Section 19 rows; migration per phase with tests | New |
| 23.5 | Go package architecture | 0 | Person 20.1 | New |
| 23.6 | Calculation and eligibility interfaces | 0-3 | Person 20.3 | New |
| 23.7 | API integration plan | 0-7 | Existing API conventions; new actions catalogued in Phase 7 | Extend |
| 23.8 | Existing Xeem UI integration plan | 1-7 | Existing design system and screen pattern | Extend |
| 23.9 | Agent integration and permission plan | 4+7 | Person 14 rows | Extend |
| 23.10 | Testing strategy | Plan | Section 22 rows | Done in this file |
| 23.11 | Phased implementation (spec Phases 1-7, with Phase 0 foundation first) | 0-7 | Section 4 gates | New |
| 23.12 | No mock implementations passed off as production; incomplete capabilities and unsupported jurisdictions clearly identified | All | Status labels + Tag column in Section 11 | Rule |
| 24 | Definition of done = Section 6 launch gate: unanticipated components work; different packages; multiple employments; mixed frequencies; attendance optional; different countries same engine; eligibility correct; versioned law, safe history; explainable + reproducible; agent inside permissions, humans approve; payments + accounting reconcile; history auditable; comprehensive tests pass | Gate | Section 6 checks 1-13, each proven per phase | Gate |

### Standing rules carried into every row above

- Scope: any organisation, any size, any country. Five layers: Pack, Statutory lines, Scope (company), Org, Agent.
- Dated DB rows seeded from pack JSON files. Payslips store amounts + pack version and never recalculate.
- Tax groups select the line set; missing group = default line + visible warning, never a silent guess.
- Social security = separate worker and employer lines (`gm_ss_worker`, `gm_ss_employer` once rates are confirmed).
- Immigration/residence documents gate non-resident rates (row 7.17); no country immigration law is invented.
- No country name in `payroll.go`, permanently. A new component cannot bypass statutory tax treatment (row 4.23).
- Money = integer cents, deterministic. Users never see raw technical errors (admin log only). No model picker; server env `XEEM_MODEL` only.
- Full tenant/company isolation: a new company never sees test data or another company's records.
- `auth_disable.go` deleted before any user trial or launch (separate explicit approval).
- Accountant sign-off required on Gambia and Kenya test sheets before payroll is called correct. Open legal facts stay open (Section 9).
- Filing labelled honestly per country: verified filing / export only / unsupported.

---

## 12. Deliberately not in this plan — each needs your separate approval to add

Nothing here is hidden inside a phase. If you want any of it, say so and it becomes rows in §11 with days added.

| Item | Why it is out | When it could enter |
|---|---|---|
| Earned wage access / pay advances as a product feature (parity 5.6.10) | Money-movement product, not core payroll correctness | After Phase 5, separate decision |
| Employer of record (legal employment in another country) | A regulated service business, not software | Partner decision, not a phase |
| Corporate cards / spend controls | Needs bank partner or licence | Separate decision |
| Direct filing submission to tax authorities (versus honest export) | Per-country legal/portal work; Gambia export first, filing added country by country with verification | Per country, Phase 6 extension |
| Native mobile app | Installable web covers approvals, leave, payslips, clock-in first | Separate decision |
| New infrastructure (extra services/databases) | Spec section 3 forbids without proven need | Only with your approval |

---
