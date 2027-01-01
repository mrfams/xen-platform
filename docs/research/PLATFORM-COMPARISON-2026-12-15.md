# Platform Comparison — Payroll and Accounting (2026-12-15)

Scope: how major platforms handle the features Flow has or plans (salary, pay runs, tax, benefits, leave, holiday, country tax rules, custom fields, accounting: journals, invoices, bills, payments, period close, VAT, dimensions, consolidation, fixed assets, FX, bank rec, filing). Sources: vendor public pages and help docs seen 2026-12-15. Prices and features change; verify before relying.

Platforms covered: Gusto, ADP (Run/Global Payroll/SmartCompliance), Paychex, Rippling, Deel, Remote, Workday HCM/Payroll/Financials, UKG, SAP SuccessFactors, BambooHR, Dynamics 365 HR/Finance, QuickBooks Online, Xero, NetSuite, Sage Intacct, FreshBooks, Zoho Books.

---

## A. Payroll core

### A.1 Salary and pay runs
- Gusto: unlimited payrolls; salaried and hourly; multiple pay rates per employee by work performed; multiple pay schedules; 2-day/4-day/next-day/same-day pay; AutoPilot™ runs payroll automatically for fixed hours; cancel payroll in two clicks; paperless paychecks + direct deposit; prints checks. W-2/1099 filed automatically.
- ADP Run: per-payroll billing; multi-state; tax filing handled. ADP Global Payroll: single provider, multi-country, local compliance, standardized operating framework, multi-entity.
- Paychex: per-payroll billing; payroll, HR, benefits services.
- Rippling: HR + IT + finance in one; global payroll; accounting integrations (QBO, Xero, NetSuite, Sage Intacct).
- Deel: owned payroll infrastructure; multi-country EOR; payroll tax filing handled on your behalf; W-2 generation and portal; direct deposit; multi-state; contractor payments in 120+ countries.
- Workday Payroll: worker data config, tax setup by jurisdiction, multiple work jurisdictions (OMWJ, TLM), FLSA overtime, payroll worker data, regulatory reporting.
- UKG: HR, pay, time, scheduling, culture tools; complex shift rules.
- SAP SuccessFactors: core HR, recruiting, performance, learning, pay; global rules at SAP scale.

Flow comparison: Flow has pay runs draft→posted, proration, FTE, multi-rate via adjustments, off-cycle/bonus/retro, pay groups, correction runs, PDF payslips. Flow does not have AutoPilot-style auto-run, same-day pay, or EOR. Flow is honest export-only on filing.

### A.2 Overtime and time
- Workday: FLSA regular rate, overtime premiums, bonus incorporation; state-level rules.
- Gusto: time tracking, scheduling, time kiosk, geo-fenced clock-in (Plus/Premium add-ons).
- Deputy/When I Work: rosters, clock, swaps, alerts, pay link.
- Flow: overtime multiplier as rule data; daily/weekly thresholds; night/weekend/on-call kinds; timesheet approval controls pay; clock punches with method/place; late-minute deduction rules. Good parity on core.

### A.3 Proration and mid-period changes
- Workday: salary segments, assignment changes, position-based time off.
- Flow: mid-period hire/exit/unpaid leave proration; salary segment base cents; mid-period assignment split journals. Good parity.

### A.4 YTD and tax caps
- Workday: tax location mapping, recurring/one-off assignments, OMWJ percentages.
- ADP/Deel: handle YTD caps and multi-jurisdiction automatically.
- Flow: YTDTaxableBeforeCents, TYTDBeforeCents, period number, tax-year start as data (UK 6 April). Good parity on math; Flow lacks auto-registration and filing.

### A.5 Multi-jurisdiction tax
- Workday: tax location mapping (TLM) for unpredictable locations; OMWJ for recurring percentages; reciprocity agreements auto-applied; time-block work location selection.
- Deel: local tax contributions by country; register/de-register employment with government.
- Flow: jurisdiction from attributes/entity country; statutory lines filtered by country; alerts on residency mismatch. Partial: no auto-registration, no reciprocity data, no filing.

---

## B. Benefits

### B.1 Enrollment and waiting periods
- Gusto: benefits add-ons (health, 401k, commuter, HSA/FSA); premiums paid; ACA/COBRA compliance.
- Workday: benefit groups with eligibility rules (dynamic assignment by criteria); enrollment event rules; waiting period number/units; coverage begin date rules (first of month on/after later of event/submission); ignore waiting periods option; auto-enroll by default; mandatory plan; closed for new enrollments; auto-enroll from prior year; flex credit programs.
- Dynamics 365: benefits plans with allow/continue enrollment, auto enroll from prior year, auto enroll by default, closed for new enrollments, mandatory plan, inception date; coverage options; eligibility rules; life event processing; rate updates.
- BambooHR: benefits tab with overview, dependents, history; one plan per type.
- bswift/Businessolver/Benefitfocus/PlanSource: guided enrollment shop (Flow partial).

Flow comparison: Flow has benefit plans, enrollments (fixed/%gross/%taxable, annual caps), waiting days, effective from/to, end enrollment. Flow lacks guided enrollment shop, life events, flex credits, dynamic eligibility groups, open enrollment notifications. Flow is data-records level.

### B.2 Employer/employee split
- All platforms: employer and employee contributions, pre-tax vs post-tax.
- Flow: EmployeeCents/EmployeeBPS, EmployerCents/EmployerBPS, calc types fixed/pct_gross/pct_taxable, annual caps, waiting days. Good parity on math.

---

## C. Leave and holiday

### C.1 Leave types and accrual
- Gusto: time off policies with accrual types Hours worked / Fixed amount / Unlimited; fixed amount per pay period or yearly; waiting periods for accrual and usage (none/30/60/90/custom); request/approval.
- Workday: time off plans that track balances; accruals (constant value or service rate table); front-loaded vs incremental; period schedule (weekly minimum, not daily); balance period; carryover limit; pass time off to payroll; eligibility rules.
- Dynamics 365: leave/absence plans with accrual frequencies (daily/weekly/biweekly/semimonthly/monthly/quarterly/semiannually/annually/none); grant on a specific date; proration.
- BambooHR: (not detailed in search; basic leave).
- Flow: leave types as data (annual/sick/maternity/paternity/parental/bereavement/sabbatical/unpaid), paid % rules, eligibility, accrual, caps, carryover; leave balances in hundredths of a day; used vs pending days; accrual from rule params. Good parity on core.

### C.2 Holiday calendars
- BambooHR: Global Holiday feature (country-specific holidays in bulk, introduced Oct 2025); observance dates auto-update each year for template holidays; custom holidays manual; assign by all employees/employee groups/specific people; country tags for filtering.
- Flow: public holidays as data; holiday calendars per country/region/entity; Gambia entity gets Gambian holidays, US entity US holidays. Good parity on data model; Flow lacks bulk auto-update of observance dates (needs annual refresh).

### C.3 Statutory leave pay
- Workday: third-party sick pay recording.
- Flow: statutory leave pay elements (sick/family) with own tax flags; maternity at rule % for rule months. Good parity on math.

---

## D. Custom fields, rules, packs

### D.1 Custom fields
- Deel: Data Fields (custom fields) with field placement (Personal Profile vs Contract/Agreement Details); privacy sets control visibility (managers/colleagues cannot see contract fields); suggested fields list; edit existing.
- Workday: Country-Specific Fields (CSF) for 100+ countries; custom objects; Workday GPC custom fields sync to Deel via APD plugin; permissions required (security domains).
- SAP SuccessFactors: Country and region-specific fields for succession data model (100+ countries preconfigured); custom fields by country.
- Flow: custom fields via field_defs + JSONB; validation against meta.ValidateCustom; sensitive custom keys masked (hardcoded list, should be admin-defined). Partial: no privacy sets, no country-specific field packs, no placement concept.

### D.2 Country tax rules and packs
- Workday: tax setup by country; transaction tax rules by country/region with VAT/GST groups and exception groups; withholding tax rules by country; start dates determine effective values; country-specific fields for 100+ countries.
- SAP SuccessFactors: country-specific fields for 100+ countries; compensation info country-specific.
- Deel: local payroll data by country; APD syncs country-specific fields and compliance documents; real-time validation (e.g., bank country code exactly 12 digits).
- Flow: packs (US, UK, GM, KE, TZ, NG) installed via POST; rules with effective dates; country-scoped rule lookup (in progress); statutory lines from approved rule versions. Good parity on data-driven approach; partial on country count (6 vs 100+) and auto-registration.

### D.3 Custom rules (effective dates)
- Workday: transaction tax rules with start dates; rule lines; exception groups; country tax rule cannot change country once created.
- Flow: rules + rule_versions with effective dates, scope (global/country/region/tenant), status draft→approved→archived; CEL evaluator; rule test harness. Good parity on versioning; Flow lacks the breadth of rule types (transaction tax, withholding tax) — those are accounting, not payroll.

---

## E. Accounting

### E.1 Journals and GL
- QuickBooks: simple chart of accounts; classes and locations (Plus/Advanced).
- Xero: tracking categories (2 categories, up to 100 options each).
- NetSuite: customizable GL, custom GL impact lines on transactions, multi-book (primary + secondary books with functional currencies), prebuilt mapping between primary and secondary CoA.
- Sage Intacct: 8+ standard + custom dimensions; native multi-entity consolidation.
- Flow: journal lines with dimensions (department, cost center, project, entity); double-entry enforced; reversal; idempotent posting keys; multi-book not present (single book per tenant). Partial on multi-book.

### E.2 Invoices and bills (AR/AP)
- QuickBooks: invoices, bills, bill capture, basic approval workflows (expanded in Advanced); credit limits partial.
- Xero: invoices, bills, Hubdoc capture, approval steps, bill cap on Early plan.
- NetSuite: full AR/AP, dunning, recurring invoices, credit limits, 3-way match (PO/GRN/invoice).
- Sage Intacct: multi-entity AP approval workflows, purchasing modules.
- Flow: invoices (draft/sent/paid/partial/void), bills (draft/approve/post/pay), credit notes, payments with allocation, POs, GRNs, 3-way match, expenses with VAT split, dunning (partial), recurring invoices (partial). Good parity on core; partial on recurring/dunning depth.

### E.3 Period close
- NetSuite: period close checklist (lock A/P, A/R, payroll, all); tasks (intercompany adjustments, FX revalue, revenue recognition, reclassification, consolidated exchange rates); period status Open/Closed prevents posting by anyone; preliminary lock tasks; permissions per task.
- Flow: period close checklist (balanced, no draft journals, reports run); force-lock; reopen with reason + audit; periodLocked check on post. Partial: no lock A/P-A/R-payroll sub-locks; no FX revalue as a checklist task (revalue exists but not tied to checklist); no revenue recognition task.

### E.4 VAT / sales tax
- QuickBooks: sales tax by jurisdiction.
- Xero: GST/VAT returns.
- NetSuite: tax management, multi-jurisdiction.
- Workday Financials: transaction tax rules by country/region (VAT/GST groups, exception groups); withholding tax rules by country; tax applicability, tax code, recoverability.
- Flow: VAT/GST/sales tax deep (tax codes as data, multi-rate, reverse charge, return data report, tax journals per code); VAT filing draft/file with reference. Good parity on data model; Flow lacks automatic tax code defaulting rules by country (Workday-style).

### E.5 Dimensions and consolidation
- QuickBooks: classes and locations (2 dimensions).
- Xero: 2 tracking categories.
- NetSuite: unlimited segments, multi-book, multi-subsidiary.
- Sage Intacct: 8+ standard + custom dimensions; multi-entity consolidation; intercompany eliminations; currency translation; multiple consolidation books.
- Flow: 4 dimensions (department, cost center, project, entity) on every journal line; reports filter by dimension; group TB with intercompany elimination; FX translation per currency. Partial: fewer dimensions than Sage Intacct; no multi-book; no multiple consolidation books per currency.

### E.6 Fixed assets
- NetSuite: fixed asset management, depreciation, disposal gain/loss, register reports.
- Flow: fixed assets (components, disposals with gain/loss, register reports; accounts from mapping data only). Good parity on core.

### E.7 FX
- NetSuite: multi-currency, revaluation of open balances.
- Sage Intacct: multi-currency consolidation with automated exchange rates.
- Flow: FX deep (realized/unrealized gains, month-end revaluation). Good parity on core.

### E.8 Bank reconciliation
- QuickBooks: auto-match by amount/date; reconcile to statement.
- Xero: bank feeds from 21,000+ banks; auto-match; unmatched queue.
- Flow: bank CSV import, auto-match rules, unmatched queue, reconciliation. Partial: no live bank feeds (deferred).

### E.9 Reporting
- QuickBooks: P&L, BS, cash flow, AR/AP aging, custom reports (Advanced).
- Xero: standard reports, tracking category reports.
- NetSuite/Sage Intacct: dimensional reporting, consolidated reports, custom builder.
- Flow: TB, GL, P&L, BS, AR/AP aging, cash flow, payroll cost reports, VAT summary, filing calendar, obligations. Partial: no custom report builder with saved filters (partial).

---

## F. Filing and year-end

- Gusto: files all federal/state/local payroll taxes; W-2s and 1099s filed and distributed; state tax registration; ACA/COBRA compliance.
- ADP: tax filing and deposits across jurisdictions; quarterly/annual forms.
- Deel: handles all tax payments to authorities; W-2/W-3 bulk or individual; mailed distribution; registers/de-registers employment.
- Workday: regulatory reporting; periodic/quarterly tax filing data to third-party filing services.
- QuickBooks/Xero/NetSuite: VAT/GST returns (data export; submission varies).
- Flow: export-only honest filing (payroll tax prep with hash, VAT filing draft/file with reference). No submission to authorities. Gap is deliberate (owner decision: no countries to file to yet).

---

## G. Key gaps Flow should close (from platform comparison)

1. Auto-run payroll (Gusto AutoPilot) — optional, human-confirm.
2. Guided benefits enrollment shop (bswift/Businessolver) — deferred.
3. Country-specific field packs for 100+ countries (Workday/SAP) — long-term.
4. Country tax rule defaulting by country (Workday transaction tax rules) — accounting.
5. Multi-book accounting (NetSuite) — if needed for statutory reporting.
6. Period close sub-locks (A/P, A/R, payroll) and FX revalue as checklist task (NetSuite).
7. Custom report builder with saved filters (NetSuite/Sage Intacct).
8. Live bank feeds (Xero) — deferred.
9. Bulk holiday auto-update of observance dates (BambooHR) — add.
10. Privacy sets for custom fields (Deel) — add.
11. Dynamic benefit eligibility groups (Workday) — add.
12. Life event processing for benefits (Dynamics 365) — add.
13. Auto-registration/de-registration with tax authorities (Deel) — post-launch.
14. Same-day/next-day pay (Gusto) — post-launch.
15. EOR legal entities (Deel/Remote) — deferred.

---

## H. What Flow already does as well as or better than rivals

- Integer cents everywhere (no float money) — rivals often use decimals internally.
- Rules as data with effective dates and versioning — rivals often hard-code tax updates.
- Agent cannot approve/post/pay — rivals' AI features often can act.
- Double-entry invariant enforced in transaction — rivals rely on app logic.
- Correction runs with compensating journals — rivals often edit in place.
- YTD/tax-year caps from prior runs (voided excluded) — rivals sometimes include voided.
- Costing split by assignment mid-period — rivals often split at run level only.
- Honest export-only filing — rivals claim filing; Flow is honest about not filing.
- Custom records with maker-checker chain — rivals often lack this.
- Permissions checked in service layer, not only routes — rivals often UI-only.

---

## I. Sources

- Gusto product pages and help center (gusto.com, support.gusto.com) — payroll, time off, benefits, filing.
- ADP (adp.com) — SmartCompliance, Global Payroll.
- Deel (deel.com, help.letsdeel.com) — payroll, custom fields, APD, filing.
- Workday docs (doc.workday.com) — tax setup, benefits enrollment, accruals, time off, transaction tax rules, withholding tax, country fields.
- BambooHR (help.bamboohr.com) — benefits tab, global holidays.
- Dynamics 365 (learn.microsoft.com) — leave/absence plans, benefits management.
- SAP SuccessFactors (learning.sap.com) — country-specific fields.
- QuickBooks (quickbooks.intuit.com) — bank reconciliation, multi-entity.
- Xero, NetSuite, Sage Intacct (finofo.com, netsuite.com, intacct.com) — dimensions, consolidation, period close.
- Goodlisticle, Paycove, Itexus — reporting tiers, multi-entity, accounting integration.
- Deel blog — payroll platform comparison table (2026-12-04).
