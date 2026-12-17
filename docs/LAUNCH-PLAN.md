# Flow launch plan: any country, any org, any company

Date: 13 December 2026
Follows: `docs/PARITY-RESEARCH.md`
Status: plan for approval. No code changed.

---

## 0. The promise

Flow runs people, pay and books for any organisation — a company, an NGO, a school, or another group — in any country, from one conversation.

Not a toy. A platform where:

- Adding a country is a data file, not a code change.
- Adding a company to a group is a row, not a new install.
- A new rule (tax band, levy, allowance) is editable by the customer, with a test that proves it.

Today Flow is close to this in the books layer. It is not close in payroll. This plan fixes that first, because a deep agent on top of an unlocalised payroll is a liability, not a product.

---

## 1. What I checked in the code

These are facts, read from the repo, not guesses.

**Good news.**

- The rule engine is already right. `apps/api/internal/rulcalc` evaluates stored expressions with only `min`, `max`, `if`, `round`, `abs`. No I/O, bounded length and depth. Rules live in `rules` + `rule_versions` with params, test cases, effective dates and a source string. This is the strongest part of the system and the base for everything below.
- The org model exists. `legal_entities` has `country`, `currency`, `fiscal_year_start_month`, `parent_id` and an elimination account. That means group → company → department is already a tree, not a flat table.
- The pay run lifecycle is complete: draft, calculate, approve, post, paid, plus correct and void, plus run types `regular`, `off_cycle`, `bonus`, `retro`.

**The blocks.**

- **Countries are hardcoded in Go.** `pack.go` holds a `USPack` struct with `Federal`, `FICA` and `FUTA` fields. `gambia.go` reuses the same struct, so Gambia's PAYE is stored in a field named `FICA`. There are three installers: `Install`, `InstallUK`, `InstallGM`. Each copies about 150 lines of the same code.
- **The engine picks rules by name, in order.** In `payroll.go` the federal slot tries `us_federal_tax`, then `uk_paye`, then `gm_paye`. FICA tries `us_fica`, then `uk_employee_nic`, then `gm_employee_npf`. Adding Kenya means adding another `if` branch in Go. That is the opposite of flexible.
- **A payslip has four fixed tax columns.** `LineView` has `federal_tax_cents`, `state_tax_cents`, `fica_cents`, `other_deductions_cents`. Kenya needs six separate statutory lines on the payslip (PAYE, NSSF, SHIF, Housing Levy, NITA, HELB). They cannot fit.
- **Rules are scoped to the tenant, not the company.** `tenantCountry()` reads `tenants.country`. An employee in a Kenya company inside a US group would get US tax.
- **Country is not set at signup.** `SignupInput` accepts `country` and `currency`, but the web form never sends them. Every company starts as US/USD, then the wizard changes it later.

So the first job is not "add Kenya". The first job is "make a country a data file". Then Kenya is one file.

---

## 2. The design rule

**One engine. Packs are data. Scope is the company. The agent sits on top.**

Five layers:

```
5  Agent          one conversation over people, pay and books
4  Org            group > company > division > department > team
3  Scope          every rule, pack, book and run belongs to a company
2  Statutory      ordered list of statutory lines, computed by expression
1  Pack           a country is a JSON file: accounts, taxes, lines, files
```

Each layer only reads the layer below it. No layer names a country.

---

## 3. Layer 1: a country pack is a file

New format: one JSON document per country, per effective period. Example path: `apps/api/internal/packs/ke/2026.json`.

```json
{
  "key": "ke-2026",
  "name": "Kenya (2026)",
  "country": "KE",
  "currency": "KES",
  "effective_from": "2026-02-01",
  "source": "KRA PAYE page, NSSF Year 4 notice, Affordable Housing Act 2024, ITA Cap 470",
  "verified_on": "2026-12-13",
  "tax_year_start": { "month": 1, "day": 1 },
  "fiscal_year_start_month": 1,
  "accounts": [ { "code": "1010", "name": "Bank", "type": "asset", "normal": "debit" } ],
  "tax_codes": [ { "code": "VAT16", "name": "VAT 16%", "rate_bps": 1600 } ],
  "pay_elements": [ { "code": "base_pay", "name": "Basic Pay", "kind": "earning", "taxable": true } ],
  "statutory": [ ... see layer 2 ... ],
  "journal_mapping": { "wages_expense": "5010", "payroll_tax_payable": "2100" },
  "payment_file": { "scheme": "mpesa", "format": "mpesa_bulk_v1" },
  "payslip_template": "ke_payslip",
  "leave_kinds": [ { "code": "annual", "days": 21, "paid_bps": 10000 } ],
  "filing": [ { "code": "p10", "name": "P10 monthly return", "due": "9th of next month" } ],
  "tests": [ { "input": {}, "expect": {} } ]
}
```

One installer replaces three:

```go
pack.Install(ctx, tx, tenantID, entityID, packDoc)
```

The installer:

1. Validates the document against a schema.
2. Checks every expression compiles in `rulcalc`.
3. Runs every test vector. If one fails, it refuses to install.
4. Writes `rule_versions` tagged with country, effective date and source.
5. Writes accounts with `on conflict do nothing`, so it never overwrites edits.

Adding a country later = drop a folder. No Go change. No new struct. No new installer.

**Proof for this layer:** install a pack from a JSON string inside a unit test. Then delete `DefaultGambia2026` and read Gambia back from `gm/2026.json` with the same code path. If Gambia runs from a file, Kenya will too.

---

## 4. Layer 2: statutory lines, not fixed columns

A statutory line is one deduction or one employer cost, as data:

```json
{
  "code": "ke_nssf",
  "label": "NSSF",
  "side": "employee",
  "order": 10,
  "base": "gross",
  "expression": "min(pensionable_cents,10800000)*0.06",
  "reduces_taxable": true,
  "payslip_line": true,
  "liability_account": "2110",
  "filing_box": "NSSF",
  "employer_mirror": true,
  "source": "NSSF Notice to Employers, Year 4, Feb 2026"
}
```

Fields that matter:

- **`order`** — Kenya deducts NSSF, SHIF and Housing Levy *before* PAYE. Order makes that real instead of hardcoded.
- **`base`** — `gross`, `taxable`, `basic`, `pensionable`. Kenya's NSSF uses pensionable pay capped at 108,000.
- **`reduces_taxable`** — one flag replaces the special case for pre-tax deductions.
- **`employer_mirror`** — employer pays the same as the employee. Removes a second rule for the employer half.
- **`liability_account`** — each statutory amount lands in its own payable account, so the remittance report is exact.
- **`filing_box`** — the P10 return and the P9 certificate read the same data.

The engine change is small and central:

1. Load the ordered statutory list for the company's country and the run's pay date.
2. Walk the list. Each line gets the variables it needs (`gross_cents`, `taxable_cents`, `pensionable_cents`, year-to-date values, period number).
3. Write one `statutory_lines` row per employee per code: base, rate, amount, employer amount.
4. Payslip and reports read those rows. The four fixed columns become a compatibility view, then go away.

No country name appears in `payroll.go` after this change. The `us_federal_tax` / `uk_paye` / `gm_paye` chain is deleted.

**Proof for this layer:** a Kenya salary of 100,000 must produce exactly this, and the numbers must match an accountant's hand calculation:

| Item | Amount (KES) |
|---|---|
| Gross | 100,000.00 |
| NSSF (6%, capped) | 6,000.00 |
| SHIF (2.75%) | 2,750.00 |
| Housing Levy (1.5%) | 1,500.00 |
| Taxable pay | 89,750.00 |
| PAYE before relief | 21,708.35 |
| Personal relief | 2,400.00 |
| PAYE | 19,308.35 |
| Net pay | 70,441.65 |
| Employer NSSF | 6,000.00 |
| Employer Housing Levy | 1,500.00 |
| NITA levy | 50.00 |
| Employer cost | 107,550.00 |

That table becomes test vector number one in `ke/2026.json`. Every later change to the pack must still pass it.

---

## 5. Layer 3: scope to the company

Today: one country per tenant, rules read from `tenants.country`.

After: rules, packs, accounts, pay groups and runs read from the **company** (`legal_entities`), which already has `country` and `currency`.

Changes:

- `tenantCountry()` becomes `entityCountry(entityID)`.
- A pay group belongs to one company (it already has `entity_id`).
- A pay run takes the country from its pay group's company, and the effective date from the pay date, so a mid-year rate change picks the right version.
- An employee's statutory rules come from the company on their active assignment, not the tenant.
- Posting to the ledger uses the company's chart and the company's payable accounts.

Result: one login, one conversation, many companies in many countries. A group in the US can run a Kenya company and a UK company in the same week, with no extra setup.

**Proof for this layer:** create a tenant with two companies (KE and GB). Run one pay run in each. Both must use their own rules, and each must post to its own books.

---

## 6. Layer 4: any org

`legal_entities` is already a tree. What is missing is the rest of the shape and the UI:

- **Division** between company and department (a company can have several businesses).
- **Team** under department (already possible with `parent_id` on departments; needs a check constraint and one screen).
- **Position** tied to company and department (exists).
- **Pay group** per company, per worker type, per frequency (exists, needs the company link enforced).
- **Cost centre and project** on the pay line (exists).
- **One org screen** that shows the tree and lets an owner drag a person between teams.

Keep it to one screen. Depth without menus is the whole point of the product.

---

## 7. Layer 5: the agent on top

The agent does not change in this plan's phases 0 to 3. It gets the new power in phase 4, when every action is already country-aware and audited.

The one early change: the agent's catalog must gain the new actions (install a pack, add a statutory line, run a country check) so a user can say "add the Kenya payroll rules" and get a card, not a support ticket.

---

## 8. The work plan

Sizes are working days for one focused engineer. Numbers in brackets are the report's item numbers.

### Phase 0: foundations (10 days)

| ID | Work | Done when | Days |
|---|---|---|---|
| P0.1 | Pack as data: JSON schema, loader, generic `Install` | Gambia runs from `gm/2026.json`; `gambia.go` deleted | 4 |
| P0.2 | Statutory lines: table, engine loop, payslip from data | Kenya vector passes; US/UK/Gambia vectors pass on the same code | 5 |
| P0.3 | Company scope: rules and runs read the company country | Two-country tenant test passes | 1 |

Gate: all three existing countries run through one code path, and no `if country ==` exists in `payroll.go`.

### Phase 1: honest core (25 days)

| ID | Work | Done when | Days |
|---|---|---|---|
| P1.1 | Kenya pack: PAYE bands, personal relief, NSSF Tier I and II, SHIF, Housing Levy, NITA, HELB, chart of accounts, VAT 16% (1) | The 100,000 vector passes; an accountant signs the sheet | 6 |
| P1.2 | Kenya returns: P10 monthly, P9 annual, P9A card, M-Pesa bulk payout file, remittance report per authority (17) | Files open in the official templates; totals tie to the payslip rows | 3 |
| P1.3 | Signup and wizard create the company with its country, currency and pack (2) | New signup in KE gets KES, Kenya accounts and Kenya rules with no manual step | 2 |
| P1.4 | Audit trail: who changed what, old and new, one screen (5) | Every write shows up with user, time, before and after | 3 |
| P1.5 | Notifications by email: approval needed, bill due, run failed, leave request (6) | A pay run waiting for approval sends one email, once | 3 |
| P1.6 | Payslip PDF with the company's template, plus email to the employee (7) | An employee receives a correct PDF | 2 |
| P1.7 | CSV importers with a mapping step: employees, contacts, chart of accounts, opening balances (9) | A 50-row file imports with a preview and a reject list | 3 |
| P1.8 | Proof passes: period lock blocks every posting path; approved time and shifts change pay (report items 5.2.2 and 5.9.1) | One test per path, all failing closed | 2 |
| P1.9 | Payroll calendar: cut-off, approval deadline, reminders (5.6.6) | Calendar shows the month and emails the deadline | 1 |

Gate: a Kenya company can be created, staffed, paid, posted, and its staff can get payslips, with a visible trail. No manual SQL.

### Phase 2: daily friction (25 days)

| ID | Work | Days |
|---|---|---|
| P2.1 | Bill and receipt capture: upload or photo, OCR, draft bill with vendor, date, amount, tax (3, 4) | 6 |
| P2.2 | Statement import with suggested matches, then one live bank feed provider (4) | 5 |
| P2.3 | Report builder: pick lines, columns, period; save; schedule by email (10) | 5 |
| P2.4 | Customer portal: invoice link, view, pay now (8) | 5 |
| P2.5 | Duplicate bills, unusual amounts, unmatched lines: checks with a review queue (report 5.16.6) | 4 |

### Phase 3: platform (35 days)

| ID | Work | Days |
|---|---|---|
| P3.1 | SSO (OIDC) and user provisioning from the identity provider (12) | 6 |
| P3.2 | Public API: docs, keys, webhooks, sandbox company (16) | 7 |
| P3.3 | Mobile: installable app for approvals, leave, payslips, clock in (11) | 6 |
| P3.4 | Document templates with merge fields and e-signature (13) | 5 |
| P3.5 | Sales orders, quote to cash, project time to invoice (14) | 5 |
| P3.6 | Warehouses, stock adjustments, reorder points (15) | 4 |
| P3.7 | Filing for one country, or an honest "export only" label everywhere else (17) | 2 |

### Phase 4: agent lead (20 days)

| ID | Work | Days |
|---|---|---|
| P4.1 | Always-on checks with a nightly "what I did" log (report 5.16.1) | 5 |
| P4.2 | Sources on every answer: entry ids, invoice numbers, payslip ids (5.16.5) | 4 |
| P4.3 | Agent-authored recurring jobs and learned coding rules (5.16.2, 5.16.3) | 5 |
| P4.4 | Connectors and an MCP server so other agents can read Flow (5.16.4) | 4 |
| P4.5 | Multi-country run: one group, two countries, one conversation | 2 |

**Total: 115 working days.** About 23 weeks at full focus. Add review, fixes and the work that always appears: call it 6 months.

The shortest credible launch slice is Phase 0 + Phase 1 + P2.1 and P2.2: **about 11 weeks**. That ships a country-correct payroll and books product that a real
organisation can run on. Phases 3 and 4 are what make it a platform rather than a product.

---

## 9. Launch gate

We do not call it launched until all of these are true, for one real country and one real company:

1. Signup in that country produces the right currency, chart and tax rules, with no manual step.
2. Payroll for 10 staff runs in one month with correct statutory amounts, proven against an accountant's sheet.
3. Statutory returns are produced and accepted, or clearly labelled as exports.
4. Every change has a visible trail with a user and a time.
5. Approval emails arrive.
6. Payslips arrive as PDFs.
7. Period lock blocks every path, proven by test.
8. A bank statement imports, matches, and reconciles.
9. A bill photo becomes a draft bill.
10. A customer opens an invoice link and pays.
11. The agent answers "why did payroll cost rise" with ids behind the number.
12. A second company in a second country runs in the same tenant.

---

## 10. What we will not build

Saying no is part of the plan.

- **Employer of record.** Legal employment in another country is a service business, not software. Partner later.
- **Corporate cards.** Needs a bank licence or a partner. Not before launch.
- **Certifications (SOC 2, ISO 27001).** Start the paperwork in Phase 3; they follow the product, they do not block it.
- **A public app store.** An API and an MCP server get us the integrations. 1,000 certified apps is a decade of partner work.
- **Revenue recognition, leases, multi-book.** Real needs for large companies, but not for the buyers we can serve in the first year. Revisit after the gate.
- **A native app in two stores.** One installable web app covers approvals, leave, payslips and clock-in.

---

## 11. Order rules

1. No country is added before Phase 0 is done. Otherwise we write three more Go files and paint ourselves in.
2. No OCR or bank feed before the statutory core is correct. Automating a wrong number multiplies the error.
3. Every pack ships with test vectors. A pack without a passing vector does not install.
4. Every new rule that a country needs must be expressible by a customer, in data, with a test. If it needs Go, the design is wrong.
5. Two countries must always pass: the newest one, and the oldest one. That is how we catch a regression in the engine.
6. The customer's own edits to a pack are never overwritten by an update. A new pack version adds rows; it does not replace them.

---

## 12. Risks

| Risk | Why it hurts | What we do |
|---|---|---|
| Tax numbers change | A wrong rate is a legal problem for the customer | Effective dates and sources in data; a version per rate change; a review date on every pack |
| Legal review is slow | Blocks the launch gate | An accountant signs the Kenya sheet in parallel with Phase 0, not after Phase 1 |
| The engine grows special cases again | We lose the flexibility we are buying | The gate rule: no `if country` in `payroll.go`, checked in review |
| Scope creep from the report | 19 items is 6 months | Phase gates. Nothing from Phase 3 starts early |
| Kenya needs more than the pack | eTIMS invoices, NSSF portal files | eTIMS is one export in P1.2; portal upload is Phase 3.7 |
| No live bank feed partner | Statement import is manual | Suggest matches well; the feed is one provider behind a flag |

---

## 13. Decisions I need from you

1. **Approve Phase 0 as written?** It deletes the three hardcoded installers and rebuilds them as one loader. Gambia, US and UK must still pass. This is the flexible base you asked for.
2. **Kenya first, or another country?** My pick is Kenya: it is our demo country, four local rivals ship it, and it has six statutory lines, which forces the design to be right. If you prefer Gambia first because it is live, that also works and is faster (two lines).
3. **Who signs the tax numbers?** I can build the pack with sources and dates, but an accountant must sign the vector sheet before we call payroll correct.
4. **Launch slice or full run?** Option A: Phase 0 + 1 + bill capture and statement matching, about 11 weeks, then a real customer. Option B: go straight through all four phases, about 6 months, then launch. I recommend A, because a real customer will reorder the rest.

If you approve, I start with P0.1 and P0.2 and show you the Gambia pack running from a JSON file, with all three countries on one code path, before I touch Kenya.
