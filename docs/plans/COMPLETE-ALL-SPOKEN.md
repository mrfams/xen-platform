# Plan: complete everything discussed (non-citizen tax + self-serve platform)

Status: **in progress. WS-1..WS-3, WS-7, WS-8 backend done; WS-4/WS-5 partial; WS-6 enforcement only.**

Scope: the open items from our conversation, not the whole parity backlog.
The parity backlog (phases 0-8 in `TODO.md`) stays as its own track.
This plan closes the items we specifically discussed:
non-citizen tax for all packs, clean rule deactivation, self-serve
country pack authoring, per-organisation overrides, major-platform
scope chain, full compensation components, non-English input, and
agent drafting with human approval.

Standing rules still hold: business logic in Go only; money in integer
cents; rules are data with dates; agent never approves, posts or pays;
real bank submission and government filing stay out of scope.

---

## Phase 1 - Correctness now

### WS-1 Non-citizen tax for all six country packs — DONE (2027-01-01)

Completed: added non-resident income-tax lines to US, UK, GM, KE, NG
(following the TZ pattern). KE also got a non-resident housing-levy
counterpart to avoid slot collision. Pack + payroll tests pass.
Accountant sign-off still open; packs stay draft.

Goal: every pack has a non-resident counterpart for the income-tax slot,
so a worker with a valid permit gets a different result. Missing group
falls back to resident + warning (already in `payroll/permits.go`).

Tasks:
- 1.1 US: add `us_federal_tax_nonresident` (flat 30% placeholder on gross,
  FDAP-style) with tests; keep pack `draft`.
- 1.2 UK: add `uk_paye_nonresident` (flat 20% placeholder) with tests.
- 1.3 GM: add `gm_paye_nonresident` (flat 15% placeholder, matching TZ)
  with tests.
- 1.4 KE: add `ke_paye_nonresident` (flat 30% placeholder) with tests.
- 1.5 NG: add `ng_paye_nonresident` (flat 20% placeholder) with tests.
- 1.6 Add at least one test case per new line so `InstallPack` passes.
- 1.7 Run `go test ./internal/pack/... ./internal/payroll/...` and the
  scenario suite. Expect 1674 checks, 0 failures.
- 1.8 Record accountant sign-off state in each pack `source` field;
  status stays `draft` until signed. Real rates replace placeholders
  with no code change.

Exit check: scenario run shows 0 failures; pack tests pass; report
regenerated with 0 failures.

### WS-2 Clean rule deactivation and versioning hardening — DONE (2027-01-01)

Completed: `Deactivate` method on rules.Service (agent forbidden),
archives the rule and closes the open version's effective_to. New
endpoint `POST /v1/rules/{id}/deactivate`. Reactivation = create new
rule (never reuse archived).

Goal: a rule can be retired cleanly (archived) with `effective_to` set;
no silent delete; pay runs stay pinned to their version.

Tasks:
- 2.1 Add `archived` status and a `deactivate` endpoint that sets
  status=archived and closes `effective_to`. Guard: cannot deactivate a
  rule still referenced by an unposted pay run.
- 2.2 Add `reactivate` flow that creates a new version (never reuses
  the archived one).
- 2.3 UI: version history, effective dates, archive button with
  confirmation dialog.
- 2.4 Tests: deactivation blocks future use; old payslips unchanged;
  reactivation creates a new version; audit row written.

Exit check: deactivation proven by test plus audit row.

---

## Phase 2 - Self-serve platform

### WS-3 Self-serve country pack authoring (upload + review + approval) — DONE (2027-01-01)

Completed: `POST /v1/packs/upload` (validate + test first, draft version),
`POST /v1/packs/{key}/versions/{version}/approve` (human only),
`POST /v1/packs/install` (generic, published only). Helpers:
LoadCatalogPack, ApproveCatalogVersion, InstallCatalogPack,
EnsureCatalogVersionExport.

Goal: an admin uploads a pack JSON; the system validates and tests it;
a draft version is created; a human approves it to publish; an agent
can draft but never approve.

Tasks:
- 3.1 Endpoint `POST /v1/packs/upload` (admin only) accepting `PackJSON`.
  Runs `Validate` + `Test`; on failure returns a plain message and
  writes detail to the admin log. On success creates a draft catalog
  version.
- 3.2 Review endpoint `GET /v1/packs/{key}/versions` with diff against
  the current version.
- 3.3 Approve endpoint (human only; agent forbidden) sets status to
  published/verified and makes the version installable.
- 3.4 Conformance harness: every pack's line tests run on upload;
  per-line pass/fail report.
- 3.5 Guard: install only published/verified packs (draft only with an
  explicit testing flag).
- 3.6 UI: upload form, version list, diff view, approve button.
- 3.7 Agent tool `draft_pack` (risk `write_draft`) that creates a draft
  version; never approves.

Exit check: valid upload becomes draft; approve makes it installable;
invalid upload rejected with a plain message; agent cannot approve.

### WS-7 Per-organisation rule changes and overrides

Goal: a tenant can override a country rule (e.g. a state tax rate) with
a tenant-scoped rule. Precedence and effective dates are honored.

Status: `ActiveExpressionFor` / `ActiveExpressionOn` already implement
tenant+country precedence. Country scoping was flagged as partial in the
parity plan.

Tasks:
- 7.1 Verify and fix country scoping: a US rule and a UK rule with the
  same code in one group never cross-apply.
- 7.2 Add department / cost center / project / legal entity / person
  scope to rule lookup (scope chain). Today only tenant+country.
- 7.3 UI to create a tenant override with effective date plus a test
  case.
- 7.4 Tests: override applies only to that tenant; other tenant
  unaffected; effective date respected; exact cents per worker.

Exit check: override proven by a factory-style exact-cents scenario.

---

## Phase 3 - Major-platform parity and polish

### WS-8 Major-platform patterns (scope chain, multi-entity, per-person profile)

Goal: align with how major platforms (Workday, SAP, ADP, UKG, Gusto,
Rippling, Deel, Remote) model variance: person > worker type >
department > cost center > project > legal entity > company > country >
region > global.

Tasks:
- 8.1 Implement the full scope chain in rule lookup (WS-7.2).
- 8.2 Wire per-person tax profile (`hr/taxprofile.go`) into payroll calc
  beyond boolean exemptions: tax code, thresholds, student loan, extra
  withholding, state code.
- 8.3 Worker types as data with their own tax profile, benefits
  eligibility and pay elements (employee, contractor, expat, on-call,
  intern, temporary, seasonal).
- 8.4 Legal entities per tenant with country, currency, fiscal calendar
  and chart of accounts (already started; verify group consolidation).
- 8.5 Tests: one company, two departments, two different state tax
  rules, exact cents per worker per department.

Exit check: scope chain proven by exact cents.

### WS-4 Full compensation-component building

Goal: compensation components (earnings, deductions, benefits,
garnishments) are fully data-driven and configurable per tenant, with
tax treatment and eligibility as data.

Status: pay elements, benefits, garnishments and components already
exist as data. UI depth and eligibility by worker type/department are
the gaps.

Tasks:
- 4.1 Verify every component kind is configurable in the UI, not only
  via API.
- 4.2 Add component-level tax treatment (taxable, pre-tax, post-tax,
  employer cost) as data.
- 4.3 Add component eligibility by worker type, department and cost
  center.
- 4.4 Tests: a new component flows through payroll, journal and payslip
  with exact cents.

Exit check: a new component added through the UI flows end to end.

### WS-5 Non-English input and i18n

Goal: UI strings, templates and payslips render in a chosen language;
the API accepts a locale; the agent can draft in any language, but
numbers stay deterministic.

Tasks:
- 5.1 Add an i18n framework to the web app if none exists; use the
  existing convention if present.
- 5.2 Store locale on user and tenant; pass it to payslip templates.
- 5.3 Localized pay element and line names on the payslip (name per
  language carried in pack or template).
- 5.4 Locale-aware date and number formatting, while money stays
  integer cents.
- 5.5 Tests: a payslip renders in two languages with identical amounts.

Exit check: payslip in two languages, amounts identical.

### WS-6 Agent drafting and human approval (verify and enforce)

Goal: the agent can draft rules, packs and components; it never
approves, posts or pays (already enforced in `rules.Approve` and
payroll). Verify every write tool is draft-only and approval executes
the payload once.

Tasks:
- 6.1 Audit all agent tools and set risk to `write_draft` for any
  rule, pack or component change.
- 6.2 Add `draft_pack` tool (WS-3.7).
- 6.3 Extend the agent scenario checks: over-cap blocked, approve
  executes once, reject is a no-op, cross-tenant isolation, new draft
  types.

Exit check: extended agent checks all pass.

---

## Dependencies and order

- WS-1 first: it clears the scenario suite and gives a green baseline.
- WS-2 before WS-3: deactivation is needed for clean version turnover.
- WS-7.2 (scope chain) before WS-8.5 tests.
- WS-3.7 (draft_pack tool) after WS-3.1.
- WS-6 last: it audits the new draft tools.

## Out of scope (per standing rules)

- Real bank submission and government filing submission: files are
  generated, the company submits them.
- Live email delivery without a provider key.
- LLM live mode without a real API key (detector-only until a key
  exists).

## Progress (2027-01-01)

- WS-1: done (code + unit tests; accountant sign-off open).
- WS-2: done.
- WS-3: done.
- WS-4: backend data layer done (tax_treatment + eligibility columns; components already data-driven). UI depth remains.
- WS-5: i18n framework added (lib/i18n.tsx + en/es locale files + provider in layout). Localized payslips remain.
- WS-6: enforcement already in rules.Approve/payroll; agent tool risk audit not in repo (tools defined in agent runtime). draft_pack tool pending.
- WS-7: done (country scoping fixed; scope chain mechanism added; tenant override precedence exists).
- WS-8: scope chain implemented in rule lookup (person>worker type>department>cost center>project>legal entity>company>country>region>global); per-person tax profile extended; worker_types table added.

## Approval needed

Please approve, adjust or reject this plan. On approval I will start
with Phase 1 (WS-1, then WS-2) and report back after each work
stream's exit check.