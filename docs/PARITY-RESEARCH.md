# Flow parity research: HR, payroll and accounting against the market

Date: 13 December 2026
Author: Flow research pass
Status: research only. No code changed. No product trials run.

---

## 1. What this report is

This report compares Flow with the products it must beat.
It covers three areas: HR, payroll, and accounting.
It also covers full ERPs, because those set the bar for things like multi-company books and period close.

Three questions for every area:

1. What do rivals have that is basic, and we do not have it?
2. What do rivals have that is advanced, and we do not have it?
3. Where are we already ahead, or where can we get ahead?

Every gap names a source, because a gap without a source is a guess.

---

## 2. How I researched it

What I read:

- Vendor product pages, feature pages and pricing pages.
- Vendor help centres and user documentation, which list real features, not marketing.
- Developer documentation and API references.
- Release notes, which show what each vendor thinks is worth building.
- Blogs and comparison articles, including vendor-written comparisons and independent review sites.
- Source code and model definitions for the open products: Frappe HR, ERPNext, Odoo payroll, OCA payroll, Dolibarr, Akaunting.
- Flow's own action list, generated from the Go routes, so the comparison is against what Flow really does.

What I did not do in this pass:

- I did not sign up and click through every rival product. Some claims below come from docs, not from my own use.
- I did not measure performance, uptime or support quality.
- I did not read every vendor blog. I read the ones that describe features.
- I did not verify pricing for every product, because pricing changes weekly and is often quote-only.

Where a claim is only from a vendor page, I say "vendor page".
Where a claim is from documentation or code, I say "docs" or "code".
Where I could not confirm something, I say so. I do not fill the gap with a guess.

---

## 3. The products studied

### Open source ERP and HR

- **ERPNext / Frappe HR.** Python and JavaScript, on the Frappe framework. HR and payroll moved out of core ERPNext into a separate app, Frappe HR (`frappe/hrms`), from version 14.
- **Odoo.** Python. Big app suite: Employees, Payroll, Time Off, Attendances, Planning, Recruitment, Appraisals, Expenses, Accounting, Invoicing. Payroll is data-driven with a salary rule engine. Country localizations ship as modules. OCA has a community payroll port.
- **Dolibarr.** PHP. Modular. Modules are switched on per company.
- **Akaunting.** PHP/Laravel. Accounting core plus a paid app marketplace (payroll, inventory, projects, CRM, expenses).

### Commercial payroll and HR

- **Gusto.** US small business payroll, benefits, HR, time, hiring.
- **QuickBooks Payroll (Intuit).** Attached to QuickBooks Online.
- **Rippling.** HR, payroll, IT and spend on one employee record.
- **Deel.** Global payroll, employer of record, contractors.
- **BambooHR.** HR data, ATS, onboarding, payroll (US), benefits, time, performance.
- **HiBob.** Core HR, talent, payroll (US and UK), planning, finance data.

### Commercial accounting and ERP

- **QuickBooks Online.** Small business accounting, plus Advanced tier.
- **Xero.** Small business accounting with a large app store.
- **NetSuite.** Mid-market and enterprise ERP.
- **Microsoft Dynamics 365 Business Central.** Mid-market ERP.
- **Campfire, Rillet, Puzzle, Digits.** AI-native accounting and ERP products. These matter most for the agent experience.

### Africa-focused payroll (very relevant, because our demo country is Kenya)

- **PaySpace (now Deel Local Payroll) – Kenya.**
- **Workpay.**
- **SeamlessHR.**
- **Paylist HR.**
- **Ezen HR & Payroll.**
- **SmartHR Africa.**
- **PayrollMaster Africa.**
- **FaidiHR.**

---

## 4. What Flow has now

This comes from Flow's own action catalog, generated from the Go routes: 242 actions across five modules.

**Finance (94 actions).** Accounts, journals, journal reversal, recurring journals, periods, period lock, period checklist, fiscal calendars, year-end close, opening balances, parties, invoices, invoice void, credit notes, bills, bill approve, bill post, AP policies, payments, payment runs, payment run execute, dunning levels, recurring invoices, tax codes, tax compute, VAT return report, tax remittance report, fixed assets, asset components, depreciation, disposal, FX rates, FX revalue, intercompany loans with interest accrual, budgets, budgets by dimension, rolling forecast, cost centres, consolidated trial balance, consolidation report, bank imports, bank import rules, bank reconciliations, reconciliation line match, reports (trial balance, P&L, P&L by dimension, balance sheet, cash flow, cash flow forecast, general ledger, aging, dunning, department cost, payroll cost, headcount, absence, new hires, contractor totals, garnishment remittance, bank reconciliations), trial balance CSV export.

**Payroll (35 actions).** Pay components, pay groups, pay cycles, pay cycle preview, pay runs, calculate, approve, accrue, post, correct, void, payslips, bank file, pension file, payroll tax export, year-end, pension schemes, pension enrollments, opt-out, employee loans, loan balance, garnishments, garnishment end, pay adjustments.

**People (87 actions).** Employees, employee record and fields, custom fields, terms, bank, documents with versions and e-sign, tax profile, status, status history, role history, terminate, pay group, departments, positions, org chart, org assignments, shifts, shift templates, shift rotations publish, clock in and out, clock punches, time entries and approval, attendance rules, leave types, leave balances, leave accrual, leave adjustments, leave requests and decisions, holidays, statutory leave kinds, onboarding steps, candidates, jobs, interviews, candidate stage, hire, performance cycles, reviews, calibration, goals, salary bands, raise proposals, benefits plans and enrollments, courses and enrolments, surveys and responses, policies and acknowledgement, flex balance and entries, profile changes with decisions, headcount plans, workflow templates, start workflow.

**Stock and buying (15 actions).** Inventory items, moves, valuation, post COGS, purchase orders, PO lines, three-way match, goods receipts, expenses, expense approve, expense pay, projects.

**Company setup (11 actions).** Entities, members, bank accounts, API keys, module permissions.

So Flow's data model is already wide. The gaps below are mostly about depth, proof, country rules, and the things users see.

---

## 5. Parity by area

Format for each area: what rivals do, what Flow does, what is missing.

### 5.1 Company setup and localization

**Rivals.**
Odoo ships fiscal localizations for 24+ countries, and picks the right chart of accounts, taxes and reports from the country you choose (vendor page). QuickBooks and Xero do the same for their markets (vendor pages). Digits asks one question at the start: start fresh with a standard chart of accounts, or import yours from QuickBooks or Xero (help centre). Odoo payroll says it applies "the right tax rules" in seconds for 24+ countries (vendor page).

**Flow.**
Entities take a country, currency and fiscal start month. Country packs exist for US, UK and Gambia only (`apps/api/internal/pack`). Country and currency are not applied at signup: `SignupInput` accepts them, but the signup form never sends them, so every new company starts as US/USD.

**Gaps.**
1. **Core:** no country pack for Kenya, Nigeria, Ghana, South Africa, India, EU, UAE. For a anycountry-first product this is the biggest single hole.
2. **Core:** signup does not create a company with the right country and currency. The start wizard now collects them, but only after signup, and only as onboarding data.
3. Fiscal calendars exist in the API but there is no country default (e.g. April–March for Kenya, January–December for US).
4. No chart-of-accounts import from QuickBooks or Xero. Digits does this in the first minute, and says it matters because the AI then codes to your structure.

### 5.2 Accounting core: ledger, periods, audit

**Rivals.**
QuickBooks Online and Xero ship: chart of accounts, journal entries, bank feeds, reconciliation, aged receivables and payables, P&L, balance sheet, cash flow, sales tax/VAT, multicurrency, classes/locations or tracking categories, user roles, and an audit trail. Odoo adds: period lock through audit trail improvements, GoBD certification support in Germany, abnormal invoice alert, autopost bills, email aliases that create entries from attachments (release notes). NetSuite and Business Central add: multi-book, multiple accounting standards per transaction, intercompany postings with an inbox/outbox, consolidation companies, fixed asset depreciation books (vendor pages, capability guide).

**Flow.**
Has period lock, period checklist, year-end close, journal reversal, consolidated trial balance, FX revalue, intercompany loans, fixed assets with components and disposal, budgets with dimensions, and a full report set. This is stronger than QuickBooks Online on consolidation and intercompany, and stronger than Xero on assets and budgets.

**Gaps.**
1. **Core:** no audit trail the customer can see. Buyers' checklists name this as must-have: "a permanent record of who created, changed or deleted each entry" (SoftProgrammer checklist). Odoo and Business Central both advertise it.
2. **Core:** no proof yet that a locked period actually blocks postings from every path (payroll post, bill post, journal post). Period lock exists as an action; the enforcement is not verified in this pass.
3. No multi-book: one set of books per entity only. NetSuite and Business Central support a second set for tax or group reporting.
4. No revenue recognition engine (ASC 606 / IFRS 15). NetSuite, Rillet and Campfire all have it, and it is the reason finance teams move to them (vendor pages).
5. No lease accounting.
6. No cost allocations (recurring allocation of a cost pool to departments). Odoo has analytic budgets, NetSuite has allocations.
7. No account reconciliation module (balance-sheet account recs with sign-off), which NetSuite sells as part of EPM.
8. Consolidated TB exists, but there is no elimination engine with an audit trail of eliminations.

### 5.3 Receivables

**Rivals.**
Invoicing with templates, recurring invoices, reminders, payment links, partial payments, credit notes (all). QuickBooks Online Advanced adds batch invoices, custom fields (up to 48), Excel sync, custom report builder (vendor pages). Xero has 1,000+ apps in its store, and accepts card and direct debit payments (vendor page). Odoo groups invoices, credit notes, payment terms and e-invoicing (Peppol) together.

**Flow.**
Invoices, credit notes with issue, void, send with limit, recurring invoices with run-due, dunning levels and a dunning report, aging report. This matches the basics.

**Gaps.**
1. **Core:** no customer portal and no payment link. A customer cannot open an invoice and pay it. Every rival has this.
2. **Core:** no reminder emails sent by Flow; dunning levels exist as data but there is no scheduler that sends them.
3. No PDF invoice template editor (branding, logo, colours).
4. No e-invoicing (Peppol, KSeF, FatturaPA, ZATCA). Odoo and Dynamics both ship this. In Kenya and the EU this becomes mandatory, not optional.
5. No automatic receipt matching from email or bank notification.
6. No sales tax filing to a tax authority. Xero lodges BAS with the ATO (vendor page).

### 5.4 Payables and spend

**Rivals.**
QuickBooks: bills, bill approvals, batch payments, 1099 e-file, receipt capture, Bill Pay. Xero: bills, free ACH bill payments, Smart Document Capture. Odoo: vendor bills, autopost bills, invoice automation with OCR, approval thresholds. Rippling: cards, expenses, bills and procurement on the same employee record. NetSuite: Bill Capture with AI, payment automation.

**Flow.**
Bills with approve, approve-policy and post; AP policies; payment runs with execute; expenses with approve and pay; three-way match on purchase orders; goods receipts.

**Gaps.**
1. **Core:** no document capture. No way to upload a bill photo or PDF and get a draft bill with vendor, date, amount and tax. QuickBooks, Xero, Odoo, NetSuite, Campfire and Rillet all do this. This is the single most-used accounting automation in small business.
2. **Core:** no vendor payment files by country (BACS, SEPA, ACH, M-Pesa). A payment run executes, but there is no bank-ready file format per country.
3. No supplier portal for invoice submission.
4. No duplicate-invoice detection. Campfire flags duplicates as a continuous agent.
5. No corporate cards or spend controls (Rippling, Ramp, Brex).

### 5.5 Banking

**Rivals.**
Xero: bank feeds from 21,000+ institutions, daily import, reconciliation automation, plus a Bank Feeds API for partners (vendor page, developer docs). QuickBooks: bank feeds, rules, one-click reconcile. Odoo: bank sync, ML reconciliation that matches "95% of bank transactions", retrigger sync.

**Flow.**
Bank imports, bank import rules, bank reconciliations with line match, bank accounts, bank change requests with approve/reject, cash flow forecast.

**Gaps.**
1. **Core:** no live bank feed. Import only. Without feeds, the books are always behind, and every reconciliation is manual.
2. No automatic matching suggestions; the user must match lines.
3. No bank feed for mobile money. In Gambia, Mobile money is the bank account. many pay through mobile money .
4. No statement parsing for CSV/OFX variants beyond the import path.

### 5.6 Payroll engine

**Rivals.**
Odoo: salary structures are ordered lists of salary rules; each rule computes one payslip line; rules read categories computed by earlier rules; rules can run in rounds across a batch; work entries come from attendance, time off and planning (docs). Frappe HR: salary components with condition and formula fields, salary structures, payroll entry that bulk-creates draft slips for a company, branch, department or designation, tax slabs per payroll period, employee tax declarations and proofs, additional salary, overtime slip, payroll correction, gratuity rules, loans (docs). Gusto: unlimited runs, AutoPilot, off-cycle bonuses and corrections, custom semi-monthly schedules, multi-location payroll with the right tax per location, tip credit adjustment, same-day pay (vendor page). PaySpace: retroactive pay with delta recalculation, run-free automation, bulk changes (vendor page).

**Flow.**
Pay components, pay groups, pay cycles with preview, pay runs with calculate, approve, accrue, post, correct and void, payslips, bank file, pension file, tax export, year-end, loans, garnishments, adjustments. The run lifecycle is complete and correct in shape: draft, calculate, approve, post, paid. That is better than most small-business products, which hide the posting step.

**Gaps.**
1. **Core:** no formula or rule language for pay components that a customer can see and edit. Flow has a tax rules engine in Flex, but pay components are data rows. Odoo and Frappe both give a customer-editable rule model with a formula field. Without this, every new allowance becomes a support ticket.
2. **Core:** no statutory calculation for any country except what the US/UK/Gambia packs seed. No Kenya PAYE bands, NSSF Tier 1 and Tier 2, SHIF, Housing Levy, NITA, HELB. Local rivals ship these and update them when the Finance Act changes (PaySpace, Paylist, Ezen, PayrollMaster).
3. No retroactive pay or arrears recalculation across periods. PaySpace does this automatically.
4. No off-cycle run type as a first-class thing; correction exists, but there is no "bonus run" or "13th month run".
5. No payslip PDF template per company, and no payslip email delivery.
6. No payroll calendar with cut-off dates, approval deadlines and reminders.
7. No year-to-date recalculation for tax on mid-year hires (the engine has YTD fields but the behaviour is unverified).
8. No multiple pay rates per employee (hourly plus salary, or two hourly rates). Gusto and PaySpace both support multiple rates.
9. No benefit deductions with carrier billing (Gusto, BambooHR, HiBob).
10. No earned wage access or pay advances (Gusto, Rippling, Deel all push this).

### 5.7 Statutory filing and compliance

**Rivals.**
Gusto files federal, state and local payroll tax forms, W-2s and 1099s, pays garnishments, reports new hires, and monitors government mail. It also now sells "Business Compliance": state tax registration, annual report filing (vendor page, company news). HiBob: HMRC recognised for UK payroll, P11Ds, P60s. PaySpace Kenya: PAYE with P9 certificates, NSSF both tiers, SHIF with relief, Housing Levy, NITA/DITL, HELB, P9A and P10 with e-signature (vendor pages).

**Flow.**
Tax export, year-end report, pension file, garnishment remittance report. These are data exports, not filings.

**Gaps.**
1. **Core:** Flow does not file anything. No tax authority accepts a Flow file today. This is the top reason a small business pays Gusto rather than using software.
2. No e-signature submissions to a government portal.
3. No tax notice handling (a letter arrives, someone must answer it). Gusto and QuickBooks both sell this.
4. No compliance calendar for registrations, annual returns, and licence renewals.

Honest position: Flow should not claim "payroll compliance" until filing exists for at least one country.

### 5.8 HR records and documents

**Rivals.**
BambooHR: HR data and reporting, ATS, onboarding, payroll, benefits, time and attendance, performance, compensation, employee experience, compliance, global employment (vendor page). HiBob: core HR record, smart workflows and approvals, eSign and document management, time and attendance, people analytics, hiring and onboarding, performance and calibration, surveys, learning, planning (vendor page). Frappe HR: employee lifecycle from onboarding to exit interview, promotions, transfers, grievances, documents (docs).

**Flow.**
Employee record with custom fields, terms, bank, tax profile, documents with versions and e-sign flag, status and role history, termination, onboarding steps, policies with acknowledgement, profile change requests with decisions, workflows and templates.

**Gaps.**
1. **Core:** no document templates with merge fields (offer letter, contract, NDA) that produce a PDF and send for signature. Flow has documents and an e-sign flag, but no template and no signing provider.
2. No expiry tracking: work permits, certifications, licences, right-to-work documents with reminder dates. HiBob and BambooHR both do this, and it is a real compliance need in Kenya and the Gulf.
3. No employee self-service portal the employee can log into (leave, payslips, bank change). Bank change exists as a request for admins; the employee side is thin.
4. No org chart editing in the UI (the API has org chart and assignments).
5. No HR case management or grievance workflow with SLAs.

### 5.9 Time, attendance, shifts

**Rivals.**
Odoo: attendances, planning, time off, work entries that feed payslips, conflicts surface automatically (vendor page). Gusto: time tracking, PTO sync to payroll. Rippling: time and attendance plus device and app provisioning. Frappe HR: check-in and check-out with geolocation, shift types, auto attendance from biometric devices (docs). Kenyan rivals: biometric and digital attendance with geo capture, casual pay computed from attendance (Ezen, Paylist).

**Flow.**
Clock in and out, clock punches, time entries with approval, attendance rules, shifts, shift templates, shift rotations with publish, leave types, balances, accrual, adjustments, requests and decisions, holidays, statutory leave kinds, flex balance and entries.

**Gaps.**
1. **Core:** no proof that approved time entries and shifts actually change pay. Odoo and Frappe feed them into payslips by design. Flow has both halves but the join is unverified.
2. No biometric device or kiosk integration, and no geolocation on clock punches.
3. No timesheet approval policy per department, and no overtime rules engine (1.5x after N hours, weekend rates, holiday rates). Flow has overtime as data.
4. No scheduling grid where a manager drags shifts and sees clashes and cost.
5. No mobile app for clock in or leave. Everyone else has one; Frappe HR ships a mobile app for exactly this (docs).

### 5.10 Hiring and talent

**Rivals.**
BambooHR, HiBob, Rippling and Personio all have ATS, careers pages, interview kits, scorecards, offer letters, onboarding checklists, performance cycles and surveys. Frappe HR has manpower planning, job requisitions, job openings published to the website, applicants, interview rounds, offer and appointment letters (docs, vendor page).

**Flow.**
Candidates, jobs, interviews, stage, hire, onboarding steps, performance cycles, reviews, calibration, goals, salary bands, raise proposals, courses and enrolments, surveys.

**Gaps.**
1. **Core:** no public careers page or job board syndication. Frappe publishes job openings to the company website. Without it, the ATS is only a spreadsheet.
2. No email or calendar integration for interviews (invites, reminders).
3. No scorecards or structured interview feedback.
4. No talent pools, no referrals, no sourcing.
5. Learning exists as courses, but there is no content and no path or certification.
6. No compensation benchmarking data. HiBob and Rippling sell planning and benchmarks.

### 5.11 Benefits

**Rivals.**
Gusto administers medical, dental, vision, HSA, FSA, 401(k), commuter, life and disability, and connects carriers (vendor page). BambooHR has benefits administration. Rippling connects benefits to payroll deductions automatically.

**Flow.**
Benefit plans and enrollments, with deductions that can be referenced by pay components.

**Gaps.**
1. **Core:** no carrier connection and no eligibility rules (waiting period, class, dependants).
2. No open-enrolment workflow, no life-event changes.
3. No benefit cost reporting for the employer, and no COBRA-like continuation handling.

### 5.12 Inventory, buying and projects

**Rivals.**
QuickBooks: inventory with FIFO costing and reorder points (Advanced and newer plans), purchase orders, projects with profitability. Xero: basic inventory, projects with time. Dolibarr and ERPNext: full stock with warehouses, lots and serials, manufacturing, MRP, shipments. Akaunting: inventory app with variants and transfer orders.

**Flow.**
Inventory items, moves, valuation, COGS posting, purchase orders with lines and three-way match, goods receipts, projects, expenses.

**Gaps.**
1. **Core:** no warehouses or locations, and no transfers between them. Inventory exists per item, not per place.
2. No lots, serials or expiry dates. This blocks food, pharmacy and medical supply businesses.
3. No stock take or adjustment document with a reason code.
4. No reorder points or low-stock alerts.
5. No sales orders, and therefore no quote-to-cash link. Xero, Odoo and ERPNext all have sales orders; QuickBooks has estimates that convert.
6. No project time billing to an invoice. Time entries and invoices both exist, but they are not joined.

### 5.13 Reporting

**Rivals.**
QuickBooks Online Advanced: custom report builder with saved templates, custom chart builder, industry benchmark dashboard (vendor page). Xero: reporting with comparisons and tax reports. Odoo: report engine with annotations and exports. NetSuite and Business Central: account schedules and financial reporting layouts. Campfire: describe the report you need and Ember builds it, with sources attached (vendor page).

**Flow.**
A fixed report set: trial balance, P&L, P&L by dimension, balance sheet, cash flow, forecast, GL, aging, dunning, department cost, payroll cost, headcount, absence, new hires, contractor totals, garnishment remittance, bank reconciliations. Plus CSV export.

**Gaps.**
1. **Core:** no report builder and no custom report saving. Users will ask for "P&L by department, per month, to Excel" on day two.
2. No dashboards with charts that a user can edit.
3. No scheduled report emails.
4. No benchmarking.
5. No Excel or Google Sheets sync.

### 5.14 Platform, security, and control

**Rivals.**
Rippling and HiBob: role-based access, approvals, audit, SSO, SCIM, sandbox for some tiers. QuickBooks: role permissions, backup and restore (Advanced). Odoo: audit trail with GoBD, multi-company permissions, email aliases. Xero: 1,000+ certified apps and a public API with OAuth2. Campfire and Ripple: MCP servers so other agents can read the books safely.

**Flow.**
Tenant scoping on every query, API keys, module permissions, agent access modes with a judge, and full admin logs of errors. That is a stronger agent safety story than any rival, and it is genuinely ahead.

**Gaps.**
1. **Core:** no SSO (SAML/OIDC) and no SCIM. Any company above about 50 people asks for this.
2. No customer-facing audit log of changes. The admin log is for errors, not for who changed what.
3. No sandbox or test company.
4. No webhooks for customers, and no public API documentation for third parties. The API is internal.
5. No import wizards (employees, opening balances, contacts) beyond opening balances. Every rival has a CSV importer with a mapping step.
6. No data residency choice, no published SOC 2 or ISO 27001. Buyers now ask for these in the first call.
7. No backup/restore for the customer, and no data export of everything in one file.

### 5.15 Mobile, notifications, and collaboration

**Rivals.**
Every rival has a mobile app. Gusto, Rippling, HiBob and BambooHR run payroll, approvals and leave from the phone. PaySpace lets staff use WhatsApp for payslips and leave (vendor page). Campfire answers in Slack. Frappe HR has a mobile app.

**Flow.**
Web only. No email notifications, no SMS, no Slack, no WhatsApp, no push. A user is told nothing unless they log in.

**Gaps.**
1. **Core:** no notifications at all. A pay run awaiting approval, a bill due, a leave request, a failed job: nobody is told.
2. No mobile app and no mobile-friendly approval flow.
3. No Slack or Teams app.
4. No WhatsApp channel. In Kenya this is the default channel, and PaySpace already uses it.

### 5.16 The agent layer

This is where Flow is strongest, so it is worth stating plainly.

**Rivals.**
Campfire: named agent Ember, "What should Ember work on?" on the home screen, a "Tonight's run" log of what it did, a short review queue with approve or edit, connectors by OAuth, always-running agents that watch the books, on-demand agents for close and board reporting, sources attached to every answer (vendor pages, blog). Rillet: Aura answers from the live GL, runs scheduled workflow agents written in plain English, proposes accruals, and never posts without approval; approvals route by amount (vendor pages). Puzzle: two verbs, Ask (read only) and Do (agent prepares work for review), plus close checklists; nothing is final without approval (vendor page). Digits: an "Ask Digits" bar on every page that answers, starts actions, and surfaces tasks. QuickBooks: Intuit AI chat can prepare and submit payroll, and QuickBooks connects to ChatGPT and Claude for invoicing (release notes). Xero: JAX in beta. Odoo: an AI assistant in accounting.

**Flow.**
One agent with five modules, loaded on demand. Search actions, load module, call action, read files, memory. Risk comes from the HTTP method. A judge model reads the user's exact words and the proposed action and allows, or interrupts with a card. Three modes: ask, auto, full access, plus plan mode. Per-chat mode. Admin error log. No model choice for users.

**Where Flow leads.**
1. Judge-based guardrails with a plain-words diff and a card. Among the products read, only Rillet and Campfire describe approval before posting; neither describes a judge that reads the user's sentence to decide whether they meant it.
2. One agent over HR, payroll and accounting at once. Campfire is accounting only. Gusto is payroll and HR. Nobody joins people, pay and books in one agent conversation.
3. Onboarding by conversation with a "what do you need" question. Puzzle asks goals; nobody else asks which modules to switch on and then skips the rest.
4. Risk derived from the HTTP method means no action can hide its risk.

**Where Flow lags in the agent layer.**
1. No always-running agent. Nothing happens unless a user asks. Campfire, Rillet and Digits all run checks in the background and report what they did.
2. No memory of user preferences beyond explicit memories; no learned rules ("always code AWS to 6010").
3. No agent-authored recurring jobs ("on the 1st, build the prepaid schedule").
4. No connectors or marketplace. No OAuth to Stripe, Ramp, bank, Google, Slack, or MCP for other agents to read Flow.
5. No sources or citations on answers. Rillet and Campfire attach the entries behind the number. In accounting, an answer without a source is unusable.
6. No anomaly detection (duplicate bills, unusual amount, miscoded account).
7. No file ingestion pipeline for bills, statements and receipts.

---

## 6. Basic gaps: things a buyer expects on day one

These are not advanced. Their absence loses deals.

1. Country pack for Kenya (PAYE, NSSF, SHIF, Housing Levy, NITA, HELB) and for the other markets we sell into.
2. Signup that creates the company with the right country and currency.
3. Bill and receipt capture with OCR.
4. Bank feeds, or at least automatic statement import plus suggested matches.
5. Audit trail visible to the customer.
6. Email notifications for approvals, due dates and failures.
7. Payslip PDF and email delivery.
8. Customer portal with a payment link on invoices.
9. CSV importers for employees, contacts, opening balances and chart of accounts.
10. A report builder or saved custom reports.
11. Mobile access for approvals, leave and payslips.
12. SSO for companies above about 50 people.
13. Document templates with e-signature for contracts and offer letters.
14. Sales orders and quote-to-cash.
15. Warehouses, stock adjustments and reorder points.
16. Payment files per country (ACH, BACS, SEPA, M-Pesa).
17. Statutory filing for at least one country, or an honest "export only" label.

---

## 7. Advanced gaps: what the leaders have

1. Always-running agents that watch the books and report nightly (Campfire, Rillet).
2. Revenue recognition under ASC 606 and IFRS 15 (NetSuite, Rillet, Campfire).
3. Multi-book accounting and multiple standards per transaction (NetSuite, Business Central).
4. Lease accounting and asset depreciation books.
5. Cost allocations and analytic budgets (Odoo, NetSuite).
6. E-invoicing: Peppol, KSeF, FatturaPA, ZATCA (Odoo, Dynamics).
7. Tax filing and notice handling as a service (Gusto, QuickBooks).
8. Employer of record and global payroll (Deel, Rippling, Gusto Global, Workpay).
9. Spend management: cards, bills, procurement (Rippling, Ramp, Brex).
10. Device and app provisioning tied to the employee record (Rippling).
11. Workforce and compensation planning with benchmarks (HiBob, Rippling).
12. Agent-authored recurring jobs and plain-English rules (Rillet).
13. MCP servers so other agents can read the books (Campfire, Puzzle).
14. Consolidation with elimination engine and audit trail (NetSuite).
15. Account reconciliation with sign-off (NetSuite EPM).
16. Benchmarks and peer data (QuickBooks Advanced).
17. Public API ecosystem with 800–1,000 certified apps (QuickBooks, Xero).
18. Certifications: SOC 1 and 2, GoBD, ISO 27001.

---

## 8. Where Flow can win, and how

**1. One agent for people, pay and books.**
No rival does this. Campfire is books only. Gusto is pay and HR. Rillet is books. Flow can answer "why did payroll cost rise in March" by reading the pay run, the journal and the headcount in one turn. That is the product story, and it should be the home screen.

**2. Judge-gated changes.**
Every other agent either asks for every change or posts without asking. A judge that reads the user's sentence and only interrupts when intent is unclear is a better default. It lets Flow feel autonomous without being reckless. This is already built; it needs to be visible and explained.

**3. Onboarding that asks what you need.**
Asking "payroll, HR, accounting" and then asking only those questions is better than a 6-screen wizard and better than a 4-week implementation. Keep it.

**4. Country-first.**
Local rivals win on statutory rules and mobile money. If Flow ships a correct country like gambia or Kenya pack (PAYE bands, NSSF Tier 1 and 2, SHIF with relief, Housing Levy, NITA, HELB, P9 and P9A, M-Pesa payout) plus everything else Flow already has, it beats Paylist and Ezen on breadth and beats QuickBooks on local fit. This is the clearest path to a real market.

**5. Depth without menus.**
Flow has 242 actions and one agent. Rivals make users learn 200 screens. If every action is reachable by sentence, Flow can carry ERP depth with the feel of a chat product. That is the "outcompete" angle: NetSuite depth, Gusto simplicity.

**6. Money movement as the wedge.**
Nobody in the agent-native group runs real money. Campfire, Rillet and Puzzle stop at the ledger. Flow could own "agent runs pay, agent pays, agent reconciles" for one country, with the judge as the control. That is a defensible position, and it makes the compliance work pay for itself.

---

## 9. Build order after this report

Phase 1: make the core honest and usable (4–6 weeks)
1. Kenya pack: chart of accounts, tax codes, PAYE/NSSF/SHIF/Housing/NITA/HELB components, P9 data, M-Pesa payout file.
2. Signup creates the company in the wizard country and currency.
3. Audit trail table plus a read screen.
4. Notifications: email for approvals, due bills, failed runs.
5. Payslip PDF and email.
6. CSV importers.

Phase 2: remove the daily friction (4–6 weeks)
7. Bill and receipt capture with OCR into draft bills.
8. Statement import with suggested matches, then bank feeds for one provider.
9. Report builder with saved views and scheduled email.
10. Customer portal with pay-now links.

Phase 3: close the platform gap (6–8 weeks)
11. SSO and SCIM.
12. Public API docs, webhooks, and a sandbox company.
13. Mobile approval and leave.
14. Document templates with e-signature.
15. Sales orders and project billing.

Phase 4: take the agent lead
16. Always-running checks: duplicates, unusual amounts, missing accruals, unmatched bank lines, pay anomalies, with a nightly "what I did" log.
17. Sources on every answer (entry IDs, invoice numbers, payslip IDs).
18. Agent-authored recurring jobs.
19. Connectors and an MCP server so other agents can read Flow.

Do not start Phase 2 before Phase 1 ships. A deep agent on top of an unlocalised payroll is a liability.

---

## 10. Claims I could not confirm

1. Whether Flow's period lock blocks posting from every path. The action exists; enforcement is unverified.
2. Whether approved time entries and shifts change pay in a real run. Both halves exist; the join is unverified.
3. Whether Flow's tax rules engine handles bands, reliefs and cumulative PAYE correctly for any country. Only US federal was exercised in earlier demos.
4. Personio, Sage 300 People, Factorial, Humaans and some regional vendors were named in the sources but not read directly in this pass. I did not include claims about them.
5. Odoo's Kenya payroll localization: the country list I saw did not show Kenya, so I do not claim it exists.
6. Pricing for Rillet, Campfire, Workpay, SeamlessHR and HiBob is quote-only.
7. Akaunting payroll and HR are paid apps, not core. I did not read their internals.

---

## 11. Sources

Open source
- Frappe HR docs: https://docs.frappe.io/hr
- Frappe HR repo: https://github.com/frappe/hrms
- Salary slip model: https://github.com/frappe/hrms/blob/develop/hrms/payroll/doctype/salary_slip/salary_slip.py
- ERPNext payroll setup: https://docs.erpnext.com/docs/user/manual/en/payroll-setup
- ERPNext payment reconciliation: https://docs.frappe.io/erpnext/payment-reconciliation
- Odoo payroll docs: https://www.odoo.com/documentation/18.0/applications/hr/payroll.html
- Odoo salary rules: https://www.odoo.com/documentation/20.0/developer/reference/standard_modules/payroll/hr_salary_rule.html
- Odoo payslips: https://www.odoo.com/documentation/master/developer/reference/standard_modules/payroll/hr_payslip.html
- OCA payroll: https://github.com/OCA/payroll
- Dolibarr modules: https://wiki.dolibarr.org/index.php/Category:List_of_Modules
- Dolibarr repo: https://github.com/Dolibarr/dolibarr
- Akaunting docs: https://akaunting.com/docs
- Akaunting plans: https://akaunting.com/pricing

Commercial payroll and HR
- Gusto payroll features: https://www.gusto.com/product/payroll/features
- Gusto FAQ: https://www.gusto.com/product/faq
- Gusto tax forms list: https://support.gusto.com/article/106622058100000/view-a-list-of-tax-forms-gusto-files-for-you-federal-and-state
- Gusto Fall Showcase 2026: https://gusto.com/company-news/fall-showcase-2026
- Rippling HR features: https://www.rippling.com/blog/hr-management-software-features
- HiBob platform: https://www.hibob.com/
- HiBob payroll: https://www.hibob.com/platform/payroll
- BambooHR platform: https://www.bamboohr.com/platform
- Deel vs Rippling comparison: https://interviewersignal.com/blog/deel-vs-rippling

Accounting and ERP
- QuickBooks Online Advanced: https://quickbooks.intuit.com/online/advanced
- QuickBooks Online comparison chart: https://quickbooks.intuit.com/accountants/compchart/
- QuickBooks what's new: https://quickbooks.intuit.com/learn-support/en-us/help-article/intuit-subscriptions/new-quickbooks-online/L66q5XLC5_US_en_US
- QuickBooks payroll: https://quickbooks.intuit.com/payroll/software
- Xero all features: https://www.xero.com/accounting-software/all-features
- Xero bank feeds API: https://developer.xero.com/documentation/api/bankfeeds/overview
- Xero reports API: https://developer.xero.com/documentation/api/accounting/reports
- Odoo accounting features: https://www.odoo.com/app/accounting-features
- Odoo 18 release notes: https://www.odoo.com/odoo-18-release-notes
- NetSuite revenue recognition: https://www.netsuite.com/portal/products/erp/financial-management/revenue-management.shtml
- NetSuite consolidation: https://www.netsuite.com/portal/products/erp/financial-management/global-accounting-consolidation.shtml
- Dynamics 365 Business Central finance: https://learn.microsoft.com/en-us/dynamics365/business-central/finance
- Business Central capability guide: https://d2h87rbqc48mm2.cloudfront.net/ws/2024/dynamics-365-business-central-capability-guide.pdf
- Campfire home and product tour: https://campfire.ai/
- Campfire Ember: https://campfire.ai/ember
- Campfire AI hub: https://campfire.ai/ai-hub
- Campfire MCP store post: https://campfire.ai/blog/campfire-is-the-first-erp-with-an-mcp-store
- Rillet Aura: https://www.rillet.com/product/aura-ai
- Rillet CPA-led implementation: https://rillet.com/cpa-led-implementations
- Puzzle AI suite: https://puzzle.io/ai-suite
- Puzzle onboarding walkthrough: https://help.puzzleapp.io/en/articles/16520850-setting-up-your-puzzle-account-onboarding-walkthrough
- Digits business setup: https://help.digits.com/business-getting-started/set-up-your-business-in-digits
- Digits Ask Digits: https://help.digits.com/firms-home/ask-digits

Africa
- PaySpace Kenya: https://www.payspace.com/kenya
- PaySpace payroll features: https://www.payspace.com/
- Workpay pricing: https://www.myworkpay.com/pricing
- SmartHR Africa: https://smarthrafrica.com/
- PayrollMaster Africa: https://payrollmaster.africa/
- Paylist Kenya guides: https://paylisthr.com/guides/top-20-payroll-software-kenya
- Ezen HR and payroll: https://ezenfinancials.com/hr/

Buyer checklists used to define "basic"
- SoftProgrammer accounting checklist: https://www.softprogrammer.com/blog/accounting-software-features-checklist
- Rework evaluation criteria: https://resources.rework.com/guides/choosing-software/accounting-software-evaluation-criteria
- NetSuite accounting software requirements: https://www.netsuite.com/portal/resource/articles/accounting/accounting-software-requirements.shtml
- Treevoxa ERP requirements: https://treevoxa.com/guides/erp-requirements-checklist-small-business
- easyb 15 features: https://easyb.org/accounting-software-features-checklist-2026

Flow internal
- `apps/agent/src/catalog.ts` (242 actions, five modules)
- `apps/api/internal/pack/` (US, UK, Gambia packs only)
- `apps/api/internal/app/app.go` (signup inputs)
