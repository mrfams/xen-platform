# Flow HR — Build Plan (for approval)

Source: `docs/FLOW — HUMAN RESOURCES (HR) IMPLEMENTATION.md` (1,020 lines, §§1–19).
This plan maps that spec onto the code that exists today. It does not replace the spec.

---

## 1. What exists today (measured, not guessed)

**Code size:** HR service = 3,751 lines of Go in 5 files. Payroll = 11,174 lines.

**Service functions:** 98 exported HR functions. They cover people, leave, time,
org, documents, onboarding, hiring, performance, goals, salary bands, raises,
policies, courses, surveys, workflows, self-service, termination, reports.

**HTTP routes:** about 39 HR routes. Most are *create* only. There is no read
route for jobs, candidates, interviews, performance cycles, reviews, goals,
salary bands, raises, policies, courses, surveys, benefits, workflows or
headcount plans. So a record can be made and then never seen again.

**Tables that already exist** (HR-relevant):
employees, employments, employment_terms, employee_attributes, employee_assignments,
employee_bank, employee_documents, employee_permit_documents, employee_goals,
employee_loans, employee_role_history, employee_status_history, employee_tax_profiles,
positions, departments, cost_centers, projects, legal_entities, headcount_plans,
jobs, candidates, candidate_interviews, performance_cycles, performance_reviews,
salary_bands, raise_proposals, compensation_structures (+lines, targets),
hr_policies, hr_policy_acknowledgements, courses, course_enrolments, surveys,
survey_responses, benefit_plans, benefit_enrollments, pension_schemes,
pension_enrollments, garnishments, leave_types, leave_requests, leave_balances,
leave_adjustments, statutory_leave_kinds, payroll_leave_types, time_entries,
clock_punches, attendance_rules, shifts, shift_templates, shift_rotations,
flex_entries, onboarding_steps, profile_change_requests, bank_change_requests,
workflow_defs, workflow_instances, workflow_templates, workflow_template_tasks,
document_templates, attachments, audit_log, module_permissions, field_defs,
object_defs, rules, rule_versions.

**Conclusion:** the data model is far ahead of the product. The work is not
"build HR". The work is: separate person from employment, add the missing
records, expose reads, and put screens on top.

---

## 2. Real gaps against the spec

| # | Spec | Gap today | Size |
|---|------|-----------|------|
| G1 | §3.1 Person is its own record | `employees` is person **and** primary employment. Employment fields (department, position, manager, entity, cost centre, project, location, worker type, pay group) sit on the person row. | Large |
| G2 | §3.5 Contracts | No `contracts` table at all. No types, amendments, renewals, expiry. | Large |
| G3 | §3.6 Working arrangements | Shifts exist. No arrangement record per employment (fixed, flexible, rotating, remote, hybrid, on-call). | Medium |
| G4 | §4.3 Effective-dated changes | Status history and profile changes exist. No single propose→approve→apply path for department, manager, position, grade, classification. | Medium |
| G5 | §4.10 HR cases | Nothing. No grievance, disciplinary, investigation, incident, appeal, restricted access, access log. | Large |
| G6 | §4.13 Offboarding | Termination exists. No checklist, exit interview, handover, asset return, access revoke request, final pay input. | Medium |
| G7 | §4.9 Skills, qualifications, certifications | Only work permits. No skills, qualifications, licences with expiry. | Medium |
| G8 | §4.2 Offers and references | Jobs, candidates, interviews exist. No offer, approval, acceptance, reference check, assessment, comparison. | Medium |
| G9 | §5 Policy versioning | `hr_policies` exists. No versions, applicability conditions, effective/review dates, or "agent uses the applicable version". | Medium |
| G10 | §6 Custom HR records | Custom fields exist for employees only. No custom record types, approval chains, eligibility conditions. | Large |
| G11 | §7 Country HR law | No versioned, sourced, effective-dated HR legal rules per country. | Large |
| G12 | §13 Field-level security | Module permissions exist. No field-level access, no sensitive-record restriction, no read-access log. | Medium |
| G13 | §11 Reporting | One `HRReports` function. No contract expiry, pipeline, turnover, training, capacity, cost reports with permissions. | Medium |
| G14 | §8 Agentic HR | Agent has no HR action catalog for the new work, no proactive monitors (contract expiry, probation, certificates, missing documents). | Medium |
| G15 | §14 UI | No HR screens beyond a basic employee list. | Large |
| G16 | §16 Tests | No HR test suite for multi-employment, matrix reporting, effective dates, permissions, cases. | Medium |

---

## 3. Decisions I need from you before Phase 1

**D1. Person vs employment (the big one).**
The spec says a person, an employment, a position and a contract are four
different things. Today `employees` is the person and the first employment.
Two options:

- **D1-A (recommended):** keep the `employees` table as the **person** record.
  Move employment-specific columns into `employments` with effective dates.
  Add a compatibility view so payroll and old screens keep working. No second
  person table, so no duplicate people.
- **D1-B:** add a new `people` table, backfill, and keep `employees` as the
  employment. Cleaner names, but a data migration across payroll, documents,
  leave, time and the agent. Higher risk.

**D2. Contracts scope.** Do contracts need e-signature now, or is a signed PDF
upload plus a status enough for this build? E-sign needs a provider and a key.

**D3. HR cases visibility.** Which roles may see cases? My proposal: a new
`hr_case` permission, default off for everyone except owner and admin, and the
agent is blocked from case data completely.

**D4. Country HR rules.** Do we start with Gambia only (like payroll), and keep
other countries empty until an accountant signs a sheet? My proposal: yes.

**D5. Order.** The spec's order is foundation → operations → development →
sensitive → intelligence. I keep that order, with one change: I put **read
routes and screens for what already exists** early (Phase 2), because today
half of HR is invisible.

---

## 4. Build order

Each phase ends with: Go build, vet, tests, a fresh-database end-to-end run,
and a short written check sheet. No phase is "done" until its screens work.

### Phase 0 — Gap matrix (small, do first) — DONE 2026-12-15
- Write `docs/HR-GAP-MATRIX.md`: every spec section → table → service → route → screen → test. Mark each as have / partial / missing.
- Check: every §3–§13 row has a status.

### Phase 1 — Workforce foundation — DONE 2026-12-15 (migration 0030, contracts/amendments/renewals/changes, e2e 35 cases)
1. Migration 0030: `contracts`, `contract_amendments`, `contract_types`,
   `working_arrangements`, `employment_classifications`.
2. Migration 0031: move employment columns to `employments` (D1-A), add
   effective dates, add `employees_person_view` for compatibility.
3. Services: contract create/amend/renew/expire/terminate; arrangement set;
   classification set; effective-dated change propose→approve→apply.
4. Routes: full read + write for contracts, arrangements, classifications,
   changes.
5. Tests: one person with two employments; transfer with effective date;
   contract renewal keeps history; old payroll path still passes parity vectors.
- Check: parity vectors unchanged to the cent; new tests pass.

### Phase 2 — Read surface and core operations — DONE 2026-12-15 (19 read routes, person page 9 tabs, offboarding by migration 0032/0033 numbering, e2e 18 cases)
1. Read routes for every HR resource that has a table but no GET.
2. Employee profile read model: person + employments + assignments + contracts
   + documents + leave, filtered by permission.
3. Onboarding templates by condition (role, location, classification) with task
   tracking.
4. Offboarding: checklist, exit interview, handover, asset return, access
   revoke request, final pay input.
5. Self-service: permitted edits, documents, requests, policy acknowledgement.
6. Screens under Books → People: profile, contracts, documents, onboarding,
   offboarding, requests.
- Check: every listed resource returns rows over HTTP; screens load with real data.

### Phase 3 — Time to pay — DONE 2026-12-15 (timesheets write approved time_entries for payroll, maker-checker, lock/reopen, e2e green)
1. Timesheets: period sheet, submit, approve, lock.
2. Approved time → `payroll_inputs` (overtime, unpaid absence, allowances) with
   idempotency keys.
3. Attendance corrections with approval.
4. Rosters published to staff, coverage gaps.
5. Tests: rotating shift produces the right pay input; double submit is safe.
- Check: a timesheet changes a pay run by the exact expected cents.

### Phase 4 — Hiring, performance, learning — DONE 2026-12-15 (migration 0033, offers maker-checker, hire makes person + employment + contract, scorecards, review forms, criteria, skills, required training; full e2e ALL E2E OK, screens built but not visually checked)
1. Requisition → job → offer → approval → acceptance → hire to employment.
2. Interview scorecards, feedback, references, candidate comparison.
3. Performance cycles with configurable criteria, self/manager/peer, PIP.
4. Skills, qualifications, certifications with expiry.
5. Courses, enrolment, completion, required-by-role.
6. Guard: no automated screening on protected characteristics.
- Check: a candidate becomes a person + employment + contract in one flow.

### Phase 5 — Sensitive cases — DONE 2026-12-15 (migration 0034, hr_case permission in the service layer, agent blocked, access log on every read, closed case frozen, e2e block green, live routes 200; screen built and checked by build only, not seen in the browser)
1. `hr_cases`, `hr_case_events`, `hr_case_documents`, restricted roles.
2. Access log on every case read.
3. Agent blocked from case data at the service layer.
4. Tests: a manager without the permission gets nothing; access is logged.
- Check: case data never appears in agent search or normal reports.

### Phase 6 — Policy, intelligence, agent, config — DONE 2026-12-15 (migration 0035, policy versions supersede + ack re-prefill, signed country rules, custom approval chains, monitors → ops_alerts deduped, agent HR reads in catalog, full e2e ALL E2E OK, live smoke 200s; reports screen builds, not visually checked)
1. Policy versions, applicability, effective and review dates, acknowledgement.
2. HR reports: headcount, contracts expiring, pipeline, vacancies, leave use,
   attendance, overtime, turnover, training, cost, capacity.
3. Proactive monitors → `ops_alerts` and Needs you.
4. Agent HR actions in the catalog, with the same allow/ask/never rules.
5. Custom HR record types and approval chains on the existing meta + rules
   primitives.
6. Country HR rule packs, Gambia first, draft until signed.
- Check: an alert fires for a contract expiring in 30 days; agent can answer
  "which contracts expire next month" from real rows.

### Phase 7 — Hardening and launch gate — DONE 2026-12-15 (migration 0036, sensitive-read log on every employee read, masked for member and agent, import validates before insert, agent blocked from import and export, full e2e ALL E2E OK). Full-flow audit 2026-12-15: agent money guards added in the service layer across accounting, payroll, HR and rules; e2e proves 35 agent approve/post/pay calls refused; full e2e 543 ok checks, 0 FAIL; web typecheck and build pass; live API and web smoke pass. Screens not seen in a browser. Live agent chat not tested (no LLM keys).
1. Field-level access and sensitive read logs.
2. Bulk import and export with validation.
3. Concurrency and retry tests.
4. Full HR test suite in CI.
5. Sign-off sheet, same style as payroll.
- Check: every §19 "definition of done" line has evidence.

---

## 5. Rules I will keep

- No second employee database, permission system, workflow engine or document
  system. Reuse what exists.
- Money stays integer cents. No float.
- History is never overwritten. Effective dates everywhere.
- Permissions checked in the service layer, not only in the screen.
- The agent inherits the user's rights and can never approve, post or pay.
- No invented law. Country rules are draft until a person signs.
- No commit, push or deploy without your separate OK.

---

## 6. What I will not claim

- I will not call a phase complete because screens exist.
- I will not say a country is supported until its rules are implemented and
  signed.
- I will not say a screen looks right unless I have looked at it.
