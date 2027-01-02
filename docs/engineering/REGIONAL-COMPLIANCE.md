# Regional Compliance Notes (item 4.11)

Version: 1.0-draft, 2026-12-26. Owner: CTO. Needs local legal review per
market before selling.

Markets (decision D8): US, UK, EU, Gambia/Africa.

## EU / EEA (GDPR)

- Xeem is processor for workspace data; controller for website/sales data.
- Primary data region: EU (Google Cloud europe-west1, Neon EU).
- Lawful basis: contract for processing; legitimate interest for security
  and product improvement; consent where used.
- DPA with SCCs for subprocessors outside EEA. Transfer impact assessment
  on file (draft: EU region + SCCs).
- Records of processing (ROPA): keep a simple table of processing
  activities, purposes, categories, recipients, retention.
- DPIA: required for large-scale payroll or monitoring; offer a template to
  customers.
- Breach notification: controller within 72 hours. Processor notifies
  controller without undue delay (target 24h).
- Data subject rights: access, correction, delete, export, restrict,
  object; respond within 1 month.
- Cookie consent: no optional cookies today (see Cookie Policy).
- Employee monitoring: time/clock features are provided to the employer;
  employer must inform staff and do any works council consultation.

## UK (UK GDPR + DPA 2018)

- Same as EU, plus the UK Addendum to SCCs and UK representative if needed
  (not required for occasional processing; monitor as we grow).
- ICO breach reporting by the controller within 72 hours.
- Right to work and payroll records retention: 6 years after employment
  ends (PAYE records 3 years after tax year end).

## United States

- State privacy laws (California CCPA/CPRA, Colorado, Virginia, and
  others): Xeem is a service provider/processor. Contract terms must limit
  use, prohibit sale, and require deletion on termination.
- No sale of personal data; no targeted advertising.
- Payroll/tax: federal and state tax retention rules (for example FLSA
  payroll records 3 years, IRS employment tax records 4 years). Customer is
  the employer of record; Xeem is the payroll software provider, not an
  employer or tax agent.
- State data breach laws: notify affected residents and regulator as
  required; timings vary (often 30–60 days).
- Background checks and E-Verify are customer responsibilities; Xeem
  stores results only if the customer adds them.

## Gambia and Africa

- Gambia Data Protection Act 2025 (and ECOWAS/regional rules): registration
  with the Commissioner may apply to data controllers. Check as we sell.
- Local payroll/tax rules: PAYE/NSSF/GRA filings belong to the customer's
  country pack. Xeem stores records for at least 6 years where local law
  requires.
- Cross-border transfers: rely on consent/contract clauses and keep data in
  the EU where possible.
- Currency and language: GMD support in the Gambia pack; French/Portuguese
  for future markets (Phase 6 i18n).

## Open legal work

- [ ] Legal memo per market (EU, UK, US, Gambia).
- [ ] ROPA table and DPIA template.
- [ ] Tax record retention table per country pack.
- [ ] Named EU/UK representatives if thresholds are met.
- [ ] Review this file with outside counsel before first enterprise sale.
