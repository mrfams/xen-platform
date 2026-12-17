# Flow HR — Gap Matrix (Phase 0)

Status key: **have** = table, service, route and screen work.
**partial** = some layers exist. **missing** = nothing usable.

Measured on 2026-12-15 against `docs/FLOW — HUMAN RESOURCES (HR) IMPLEMENTATION.md`.

| Spec | Topic | Tables | Service | Route | Screen | Status |
|---|---|---|---|---|---|---|
| §3.1 | Person record | employees | yes | yes | yes | partial: person and employment share one row |
| §3.2 | Employment relationship | employments | yes | no | no | partial: table and payroll use, no HR route |
| §3.3 | Organisational assignments | employee_assignments, departments, positions, cost_centers, projects | yes | yes | no | partial |
| §3.4 | Positions and jobs | positions, jobs | yes | yes | no | partial |
| §3.5 | Contracts | contracts, contract_types, contract_amendments | yes | yes | yes | have |
| §3.6 | Working arrangements | working_arrangements, shifts, shift_templates, shift_rotations | yes | yes | yes (on employments) | have |
| §4.1 | People management | employees, employee_attributes, field_defs | yes | yes | yes (person page) | have |
| §4.2 | Recruitment | jobs, candidates, candidate_interviews, interview_scorecards, candidate_offers, candidate_references | yes | yes | yes (hiring page) | have |
| §4.3 | Employment administration | hr_change_requests (new), employee_status_history | yes | yes | yes (changes tab) | have |
| §4.4 | Organisational management | departments, positions, headcount_plans | yes | yes | partial | partial |
| §4.5 | Compensation link to payroll | employment_terms, pay_components, compensation_structures | yes | yes | yes (pay tab) | have |
| §4.6 | Time and attendance | time_entries, clock_punches, attendance_rules, flex_entries, timesheets | yes | yes | yes (timesheets page) | have |
| §4.7 | Leave | leave_types, leave_requests, leave_balances, leave_adjustments | yes | yes | yes (leave tab) | have |
| §4.8 | Performance | performance_cycles, performance_reviews, performance_criteria, performance_scores, employee_goals | yes | yes | yes (performance page, development tab) | have |
| §4.9 | Learning | courses, course_enrolments, course_requirements, employee_skills | yes | yes | yes (development tab) | have |
| §4.10 | HR cases | hr_cases, hr_case_events, hr_case_access_log | yes | yes | yes (cases page) | have |
| §4.11 | Workforce planning | headcount_plans | yes | partial | no | partial |
| §4.12 | Onboarding | onboarding_steps, workflow_templates | yes | yes | yes (onboarding tab) | have |
| §4.13 | Offboarding | offboarding_cases, offboarding_tasks | yes | yes | yes (exits page) | have |
| §5 | Policies | hr_policies, hr_policy_versions, hr_policy_acknowledgements | yes | yes | partial (reports page) | have |
| §6 | Configurability | field_defs, object_defs, rules, hr_custom_record_types, hr_custom_records | yes | yes | partial | have |
| §7 | Country HR law | hr_country_rules | yes | yes | no | have: draft until source + signature + effective date |
| §8 | Agentic HR | agent catalog, ops_alerts | yes | yes | n/a | have: 4 agent HR reads, no case paths, monitors deduped |
| §9 | Workflows | workflow_defs, workflow_instances, workflow_templates | yes | partial | no | partial |
| §10 | Self-service | profile_change_requests, bank_change_requests | yes | yes | partial | partial |
| §11 | Reporting | hr intelligence report | yes | yes | yes (reports page) | have |
| §12 | Data architecture | see tables above | yes | n/a | n/a | partial |
| §13 | Security | module_permissions, audit_log, hr_sensitive_read_log, hr_case_access_log | yes | yes | partial (reports page) | have: field-level masking with read log, case access log, agent never privileged |
| §14 | User interface | n/a | n/a | n/a | one list | **missing** |
| §15 | Integrations | webhooks, outbox | yes | yes | partial | partial |
| §16 | Tests | e2e | **yes (Phases 1–7 HR blocks)** | n/a | n/a | have: full e2e covers all seven phases |

## What this matrix says

1. The data model is strong. Most of the work is exposing it and adding screens.
2. Two things are truly missing: HR cases and country HR law. HR screens are under way.
3. Contracts, arrangements, classifications, dated changes, offboarding, timesheets,
   hiring, performance and learning are now built, tested and on screen.
4. Read routes are the biggest single gap: many resources can be created but not listed.
   Phase 2 closed most of this.

## 2026-12-15 — Phase 4 proof

Full e2e `ALL E2E OK` (424 checks). New block proves: candidate → interview →
scorecard (bad score refused) → reference → offer (maker and agent cannot approve,
second person can) → sent → accepted → hire makes person + employment + contract
in one transaction, candidate stage `hired`, employee status `probation`,
double hire refused → review cycle with criterion, manager form, calibrate,
acknowledge, close, closed form frozen → skill with expiry in Profile →
required course rule applied, started, completed, shown in Profile.
Live smoke: `/v1/offers`, `/v1/performance-criteria`, `/v1/employee-skills`,
`/v1/employee-skills/expiring`, `/v1/course-requirements`, `/v1/performance-reviews`,
`/v1/performance-cycles` all 200. Screens not visually checked.

## 2026-12-15 — Phase 5 proof

Full e2e `ALL E2E OK`. New block proves: manager without the `hr_case`
permission gets nothing on list, read and create; owner and admin can use
cases; the agent is blocked even with the admin role; every action writes
an access log row; a closed case refuses events and a second close; bad
kind and bad outcome are refused; case data does not appear in Profile.
Live smoke: `/v1/hr-cases` and `/v1/hr-case-access-log` return 200 for the
owner. The cases screen is built and returns 200. It was not seen in a browser.

## 2026-12-15 — Phase 7 proof

Full e2e `ALL E2E OK`. New block proves: a manager sees all seven
sensitive fields and the read is logged; a member sees none and the
read is logged exposed=false; the agent is masked even with the admin
role; list reads are masked and logged per row; a failed read writes
no log row; the log list is admin-only and agent-blocked, and records
which fields were exposed; a second leave decision is refused; CSV
import validates start_date, pay_frequency and amount_cents before any
insert, so bad rows land in import_errors and create nothing, the good
row applies; the agent cannot import. The agent cannot export employees
CSV either (service and route guard). Agent catalog regenerated: 381
actions, sensitive-read route excluded, zero case paths. Live smoke:
`/v1/hr-sensitive-reads` returns 200 for the owner and 401 with no token.

## 2026-12-15 — Phase 6 proof

Full e2e `ALL E2E OK`. New block proves: policy v1 published, draft never
applies, v2 supersedes v1, acknowledgements re-prefilled for in-scope people,
agent cannot publish; a country rule without a source never applies, and
only a signed, published rule applies; a custom record follows its approval
chain and the submitter cannot decide; monitors raise one contract alert
and dedupe on the second run, and the agent cannot run them; the agent
answers contracts-expiring, headcount and pipeline from real rows; no case
data in the report. Agent catalog regenerated: 381 actions, zero case
paths, four agent HR reads. Live smoke: `/v1/reports/hr-intelligence`,
`/v1/hr-country-rules`, `/v1/hr-custom-record-types`, `/v1/hr-monitors/run`
and `/v1/agent/hr/contracts-expiring` return 200. The reports screen
returns 200. It was not seen in a browser.

## 2026-12-15 — Agent money proof (full-flow audit)

Full e2e `ALL E2E OK`, 543 `ok` checks, 0 FAIL (`tools/e2e-agentmoney.log`).
New block `agent_money.go` proves 35 agent calls are refused before any
state change, even with the owner role: accounting 23 (post journal,
reverse, close period, approve/post bill, approve/pay expense, record
invoice/bill payment, create/execute payment run, post COGS,
depreciation, revenue recognition, void invoice, issue credit note,
recurring runs, intercompany elimination, send invoice, record move),
payroll 8 (approve run, approve input, approve/void payment batch,
payment file, confirmations, prepare/submit filing), HR 3 (approve
timesheet, decide leave approve and reject), rules 1 (approve rule).
Guards sit in the service layer, not only the routes. Draft invoice
creation with send=false stays allowed: a draft posts nothing.
Live smoke after API rebuild: no token 401; owner token 200 on
`/v1/hr-sensitive-reads`, `/v1/employees`, `/v1/accounts`,
`/v1/agent/hr/headcount`. Web: `tsc --noEmit` exit 0, `next build`
exit 0 with all 31 pages, web restarted, key routes return 200
(`/dashboard` returns 307). Screens were not seen in a browser.
Known leftovers, stated plainly: `custom_fields` on an employee is not
masked (tenant-defined fields, not a sensitive column); the employees
CSV export logs one sensitive-read row per employee via the list read;
live agent chat is not tested (no LLM keys in `.env`); `next dev`
(Turbopack) still crashes, `next start` works.
