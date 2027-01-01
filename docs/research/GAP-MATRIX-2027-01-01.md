# Gap Matrix — 2027-01-01 (Phase 0 baseline)

Date: 2027-01-01. Phase 0 of `docs/plans/COMPLETE-PLATFORM-PLAN.md`.

Scope decisions recorded from the user (2027-01-01):
- Country: Gambia only. No Kenya or other countries now.
- Mobile: Android APK only. No Play Store AAB, no iOS.
- Pay-run read access: managers only.
- Agent payroll: propose only (agent never approves, posts, or pays).
- Android signing keystore: none for now (debug/unsigned APK).
- Plan approved as written; Phase 0 first.

Status key: **have** = table, service, route and screen work (with passing evidence
where noted). **partial** = some layers exist. **missing** = nothing usable.
Owners: hr, payroll, accounting, platform, agent, web, product (per
`docs/engineering/CAPABILITY_PROOF_PLAN.md`).

---

## 1. Baseline check results (run 2027-01-01)

| Check | Command | Result |
|---|---|---|
| Capability audit | `node tools/capability-audit.mjs` | PASS run. 1612 capabilities: PROVEN 567, UNPROVEN 935, MISSING 103, OUT_OF_SCOPE 7. Gaps 1038 (blocker 103, major 124, minor 811). |
| Capability audit gate | `node tools/capability-audit-gate.mjs` | FAIL — 2 config toggles have no coverage (SENTRY_RELEASE, FLOW_MFA_REQUIRED_FOR_PRIVILEGED). |
| Capability gate (structure) | `node tools/capability-gate.mjs` | FAIL. routes 553/618, tables 364/381, pack_lines 31/37, config 21/23, screens 46/59. Real use: 0/618 routes, 0/381 tables (launch audit not run). |
| Screen check | `node tools/screen-check.mjs` | PASS — 60/60 routes return 2xx/3xx. |
| Go build | `go build ./...` | Not re-run this turn (memory). Last recorded: PASS. |
| Go tests | `go test ./...` | Not run this turn per user instruction (no testing run now). Baseline unknown; recorded in UNCHECKED-ITEMS. |
| Launch audit | `launchaudit.exe` | Not run this turn (memory OOM locally; run in CI). Real-use coverage 0. |
| Android build | gradle | Not run this turn (memory). |

Honest note: structure coverage is not proof of behaviour. Real-use coverage is
0 because the launch audit did not run. This is the baseline to improve.

---

## 2. Matrix by workstream

### W1 Identity and access — owner platform

| Spec | Topic | Tables | Service | Route | Screen | Test | Status |
|---|---|---|---|---|---|---|---|
| W1.1 | Sign up, email verify, login, refresh | users, sessions, auth_tokens | auth | /v1/auth/*, /v1/auth/verify-email | /login, /signup, /verify-email | partial | have |
| W1.2 | MFA TOTP | users (mfa fields), session_families | auth | /v1/auth/mfa/* | /settings | partial | partial (no step-up sheet on mobile) |
| W1.3 | Scoped API keys | api_keys | auth | /v1/api-keys | /settings | partial | have |
| W1.4 | Session families | session_families | auth | /v1/sessions | /settings | partial | have |
| W1.5 | Invite/accept | memberships, invitations | org | /v1/invitations, /v1/members | /organization | partial | have |
| W1.6 | Member list, role change, suspend/restore/remove | memberships | org | /v1/members | /organization | partial | have |
| W1.7 | Org switcher | memberships | org | /v1/tenants, /v1/orgs | /organizations, shell | partial | have |
| W1.8 | Password change, forgot password | users, auth_tokens | auth | /v1/auth/password, /v1/auth/forgot | /login | partial | partial (verify-email route missing test) |
| W1.9 | Break-glass, passkeys | — | — | — | — | — | missing (deferred) |
| W1.10 | SSO/SAML/SCIM | tenant_sso, sso_domains, scim_* | xenadmin | /v1/sso/*, /v1/scim/* | /settings/sso | partial | partial (tables missing tests) |

### W2 Organisation structure — owner platform/hr

| Spec | Topic | Tables | Service | Route | Screen | Test | Status |
|---|---|---|---|---|---|---|---|
| W2.1 | Legal entities tree | legal_entities | org | /v1/entities | /organization | partial | have |
| W2.2 | Departments (manager, cc, entity, effective dates) | departments | org/hr | /v1/departments | /organization | partial | have |
| W2.3 | Teams | teams | org | /v1/teams | /team | partial | have |
| W2.4 | Positions (slot; vacant holds no pay) | positions | org | /v1/positions | /organization | partial | have |
| W2.5 | Cost centres | cost_centers | org | /v1/cost-centers | /organization | partial | have |
| W2.6 | Projects | projects | org | /v1/projects | /organization | partial | have |
| W2.7 | Employee assignments (dated facts) | employee_assignments | hr | /v1/assignments | /employees | partial | have |
| W2.8 | Headcount plans | headcount_plans | hr | /v1/headcount-plans | /organization | partial | partial (no screen) |
| W2.9 | Org chart by date | (derived) | org | /v1/org-chart | /organization | partial | have |
| W2.10 | Consolidation, intercompany elimination | journals (intercompany leg) | accounting | /v1/consolidation | /books | partial | partial |

### W3 People and HR — owner hr

| Spec | Topic | Tables | Service | Route | Screen | Test | Status |
|---|---|---|---|---|---|---|---|
| W3.1 | Person vs employment (compatibility view) | employees, employments | hr | /v1/employees, /v1/employments | /employees | partial | partial |
| W3.2 | Contracts, amendments, renewals, expiry | contracts, contract_types, contract_amendments | hr | /v1/contracts | /employees | partial | have |
| W3.3 | Working arrangements | working_arrangements, shifts, shift_templates, shift_rotations | hr | /v1/working-arrangements | /employees | partial | have |
| W3.4 | Effective-dated changes (propose/approve/apply) | hr_change_requests, employee_status_history | hr | /v1/hr-change-requests | /employees | partial | have |
| W3.5 | Onboarding/offboarding checklists | onboarding_steps, workflow_templates, offboarding_cases, offboarding_tasks | hr | /v1/onboarding, /v1/offboarding | /lifecycle | partial | have |
| W3.6 | ATS (jobs, candidates, interviews, offers, hire) | jobs, candidates, candidate_interviews, interview_scorecards, candidate_offers, candidate_references | hr | /v1/jobs, /v1/candidates, /v1/offers | /hiring | partial | have (screen exists, not visually checked) |
| W3.7 | Performance (cycles, reviews, goals, calibration, PIP) | performance_cycles, performance_reviews, performance_criteria, performance_scores, employee_goals | hr | /v1/performance-* | /growth | partial | have (screen exists) |
| W3.8 | Compensation (salary bands, raises) | employment_terms, pay_components, compensation_structures, salary_bands | hr/payroll | /v1/compensation, /v1/salary-bands | /employees | partial | have |
| W3.9 | Policies (versions, ack) | hr_policies, hr_policy_versions, hr_policy_acknowledgements | hr | /v1/hr-policies | /records | partial | have |
| W3.10 | Learning (courses, enrolments) | courses, course_enrolments, course_requirements, employee_skills | hr | /v1/courses | /growth | partial | have |
| W3.11 | Surveys | surveys, survey_responses | hr | /v1/surveys | /growth | partial | have |
| W3.12 | Skills/qualifications/certifications with expiry | employee_skills, qualifications | hr | /v1/employee-skills | /employees | partial | have |
| W3.13 | HR cases (restricted, access log, agent blocked) | hr_cases, hr_case_events, hr_case_access_log | hr | /v1/hr-cases, /v1/hr-case-access-log | /records | partial | have |
| W3.14 | Documents (e-sign, versions) | documents, document_versions | hr | /v1/documents | /employees | partial | have |
| W3.15 | Self-service and manager scope | profile_change_requests, bank_change_requests | hr | /v1/me, /v1/team | /me, /team | partial | partial |
| W3.16 | HR reports | (derived) | hr | /v1/reports/hr-* | /reports | partial | have |
| W3.17 | Proactive monitors | ops_alerts | hr | /v1/hr-monitors | /today | partial | have |
| W3.18 | Workforce planning | headcount_plans | hr | /v1/headcount-plans | — | partial | partial (no screen) |
| W3.19 | Custom records, approval chains | hr_custom_record_types, hr_custom_records | hr | /v1/hr-custom-records | /records | partial | have |

### W4 Time and attendance — owner hr

| Spec | Topic | Tables | Service | Route | Screen | Test | Status |
|---|---|---|---|---|---|---|---|
| W4.1 | Schedules (fixed/flexible/rotating/split/night/on-call) | schedules | hr | /v1/schedules | /team | partial | have |
| W4.2 | Shift templates and rotations | shift_templates, shift_rotations | hr | /v1/shift-templates | /team | partial | have |
| W4.3 | Clock punches (idempotent client_ref) | clock_punches | hr | /v1/clock-in, /v1/clock-out | /me, /team | partial | have |
| W4.4 | Timesheets (submit/approve/lock) | timesheets, time_entries | hr | /v1/timesheets | /team | partial | have |
| W4.5 | Attendance corrections | attendance_corrections | hr | /v1/attendance-corrections | /team | partial | partial |
| W4.6 | Overtime rules | attendance_rules | hr | /v1/overtime-rules | /team | partial | have |
| W4.7 | Leave types (paid_bps, counts_worked, accrual, carryover) | leave_types | hr | /v1/leave-types | /team | partial | have |
| W4.8 | Balances, requests | leave_balances, leave_requests, leave_adjustments | hr | /v1/leave, /v1/leave-requests | /me, /team | partial | have |
| W4.9 | Holidays by legal entity country | holidays | hr | /v1/holidays | /team | partial | have (routing proven, not Gambia payroll) |
| W4.10 | Flex/TOIL, shift swap | flex_entries | hr | /v1/flex | /team | partial | partial (idea) |

### W5 Payroll — owner payroll

| Spec | Topic | Tables | Service | Route | Screen | Test | Status |
|---|---|---|---|---|---|---|---|
| W5.1 | Country as data (statutory lines, packs, generic installer) | packs, pack_items, statutory lines | payroll | /v1/packs | /packs | partial | partial (Gambia pack exists; engine still has country paths to remove) |
| W5.2 | Compensation components + structures + assignments | pay_components, compensation_structures, compensation_assignments | payroll | /v1/pay-components, /v1/compensation-structures | /payroll | partial | have |
| W5.3 | Employment model (multiple employments) | employments | payroll | /v1/employments | /employees | partial | partial |
| W5.4 | Eligibility evaluator | eligibility rules | payroll | /v1/eligibility | /payroll | partial | have |
| W5.5 | Normalised inputs | payroll_inputs | payroll | /v1/payroll-inputs | /payroll | partial | have |
| W5.6 | Calculation method registry | calculation_methods | payroll | /v1/calculation-methods | /payroll | partial | partial |
| W5.7 | Lifecycle (periods, groups, calendars, frequencies, off-cycle, corrections, reversals, final settlements) | pay_cycles, pay_runs, pay_run_lines, pay_periods | payroll | /v1/pay-cycles, /v1/pay-runs | /payroll | partial | have (final settlement partial) |
| W5.8 | Governance (prepare/modify/approve/pay/reverse, thresholds, separation of duties) | approvals | payroll | /v1/pay-run/* | /payroll, /waiting | partial | have (managers only for read per decision) |
| W5.9 | Payments (bank files, mobile money, cash/cheque, batches, failed handling, reconciliation) | payment_batches, payment_lines, bank_accounts | payroll | /v1/payment-batches, /v1/payment-files | /payments | partial | partial |
| W5.10 | Payslips (PDF, email, history, YTD) | payslips | payroll | /v1/payslips | /me, /payroll | partial | have |
| W5.11 | Reports (cost by dept/location/category, liabilities, overtime, trends, budget vs actual, statutory) | (derived) | payroll | /v1/reports/payroll-* | /reports | partial | have |
| W5.12 | Filing (honest per-country status; Gambia export first) | vat_filings | payroll | /v1/filings | /payroll | partial | partial |
| W5.13 | Agent operations (gather inputs, flag missing, prepare, calculate, explain, anomalies, reports, reconcile, monitor, draft filings) | agent_actions | agent | /v1/agent/* | /agents | partial | have (propose only) |
| W5.14 | Scenario suite as tests | — | — | — | — | partial | partial (factory vectors pass to cent) |
| W5.15 | Gambia pack (GRA PAYE, SSHFC NPF, holidays) | (pack data) | payroll | /v1/packs | /packs | partial | have (draft until signed) |
| W5.16 | Kenya/TZ/NG/GH/ZZ packs | — | — | — | — | — | missing (deferred; Gambia only now) |

### W6 Accounting and finance — owner accounting

| Spec | Topic | Tables | Service | Route | Screen | Test | Status |
|---|---|---|---|---|---|---|---|
| W6.1 | COA | accounts | accounting | /v1/accounts | /accounting | partial | have |
| W6.2 | Journals, journal lines with entity/cc/project codes | journals, journal_lines | accounting | /v1/journals | /accounting | partial | have |
| W6.3 | Invoices, bills, payments | invoices, bills, payments | accounting | /v1/invoices, /v1/bills, /v1/payments | /receivables, /payments | partial | have |
| W6.4 | Periods open/closed | periods | accounting | /v1/periods | /close | partial | partial (no reopen, fiscal calendar) |
| W6.5 | Parties, credit notes | parties, credit_notes | accounting | /v1/parties, /v1/credit-notes | /receivables | partial | have |
| W6.6 | Bank reconciliations, bank lines auto-match | bank_accounts, bank_lines, bank_reconciliations | accounting | /v1/bank, /v1/reconciliations | /statements | partial | have (basic) |
| W6.7 | Budgets | budgets, budget_lines | accounting | /v1/budgets | /accounting | partial | have |
| W6.8 | Fixed assets + straight-line depreciation + disposal | fixed_assets, depreciation_entries | accounting | /v1/assets | /accounting | partial | have |
| W6.9 | FX rates + revaluation | fx_rates, fx_revaluation_events | accounting | /v1/fx-rates, /v1/fx-revalue | /accounting | partial | have |
| W6.10 | Recurring journals | recurring_journals | accounting | /v1/recurring-journals | /accounting | partial | have |
| W6.11 | Opening balances | opening_balances | accounting | /v1/opening-balances | /accounting | partial | partial |
| W6.12 | Trial balance, GL, cash flow, AR/AP aging | (derived) | accounting | /v1/reports/trial-balance, /v1/reports/gl | /reports, /statements | partial | have |
| W6.13 | VAT tax codes (exclusive/inclusive/compound) | tax_codes | accounting | /v1/vat, /v1/tax-codes | /vat | partial | have |
| W6.14 | Maker-checker | (policy) | accounting | /v1/approvals | /waiting | partial | have |
| W6.15 | PO + goods receipt + three-way match | purchase_orders, goods_receipts | accounting | /v1/purchase-orders | /accounting | partial | have |
| W6.16 | Expense claims with VAT split | expense_claims, expense_lines | accounting | /v1/expenses | /accounting | partial | have |
| W6.17 | Inventory (FIFO/weighted avg) | inventory_items, stock_moves | accounting | /v1/inventory | /accounting | partial | have |
| W6.18 | Payment runs | payment_runs | accounting | /v1/payment-runs | /payments | partial | have |
| W6.19 | Intercompany loans | intercompany_loans | accounting | /v1/intercompany-loans | /accounting | partial | have |
| W6.20 | Saved reports, attachments, webhooks, import batches, backups, ops alerts | saved_reports, attachments, webhooks, import_batches, backup_runs, ops_alerts | accounting/platform | /v1/saved-reports, /v1/webhooks, /v1/imports, /v1/backups | /reports, /settings | partial | have (basic) |
| W6.21 | Multi-currency, consolidation depth | — | — | — | — | — | missing (per CAPABILITY_LIMITS) |

### W7 Rules, workflows, documents, packs, meta-model — owner platform

| Spec | Topic | Tables | Service | Route | Screen | Test | Status |
|---|---|---|---|---|---|---|---|
| W7.1 | Rules engine (versioned, dated, scoped, sandboxed) | rules, rule_versions | rules | /v1/rules | /rules | partial | have |
| W7.2 | Workflow engine | workflow_defs, workflow_instances, workflow_steps | meta | /v1/workflows | — | partial | partial |
| W7.3 | Document template engine | document_templates | meta | /v1/document-templates | — | partial | partial |
| W7.4 | Policy engine (agent limits) | policies | meta | /v1/policies | /settings | partial | have |
| W7.5 | Capability registry | capabilities | meta | /v1/capabilities | — | partial | have |
| W7.6 | Meta-model (object_defs, field_defs, custom objects) | object_defs, field_defs | meta | /v1/objects, /v1/fields | /records | partial | have |
| W7.7 | Country/industry packs | packs, pack_items | pack | /v1/packs | /packs | partial | have (6 packs; GH/ZZ self-serve) |
| W7.8 | Custom HR record types and approval chains | hr_custom_record_types | hr | /v1/hr-custom-record-types | /records | partial | have |
| W7.9 | Rule authoring UI with test runner | — | — | — | /rules | partial | partial (screen exists) |
| W7.10 | Workflow visual editor | — | — | — | — | — | missing |
| W7.11 | Document template visual editor | — | — | — | — | — | missing |
| W7.12 | Pack conformance harness | — | — | — | — | — | missing |

### W8 Agent and automation — owner agent

| Spec | Topic | Tables | Service | Route | Screen | Test | Status |
|---|---|---|---|---|---|---|---|
| W8.1 | Agent runtime (runs, tools, actions, approvals) | agent_runs, agent_actions, approvals | agent | /v1/agent/*, /v1/approvals | /agents, /waiting | partial | have |
| W8.2 | Risk levels (read, write_draft, write_direct) | (policy) | agent | /v1/agent/* | /agents | partial | have |
| W8.3 | Policy per tenant/module | policies | agent | /v1/policies | /settings | partial | have |
| W8.4 | Detectors (absence, late, contract expiry, permit expiry, missing docs, anomalies) | ops_alerts | agent | /v1/agents/today | /today | partial | have (urgent hourly, all daily) |
| W8.5 | Recurring jobs (new table + CRUD + due runner) | agent_recurring_jobs | agent | /v1/agents/recurring-jobs | /agents | partial | partial (no test evidence yet) |
| W8.6 | Today endpoint | (derived) | agent | /v1/agents/today | /today | partial | partial (no test evidence) |
| W8.7 | Background ticker (urgent hourly, all daily) | — | agent | — | — | partial | have |
| W8.8 | Agent HR/accounting/payroll action catalog | agent_actions | agent | /v1/agent/* | /agents | partial | have (381 actions) |
| W8.9 | Proactive monitors → ops_alerts | ops_alerts | agent | /v1/hr-monitors/run | /today | partial | have |
| W8.10 | Legislative monitoring (draft updates with tests, human publishes) | hr_country_rules | hr | /v1/hr-country-rules | /records | partial | partial |
| W8.11 | Undo/rollback where possible | agent_actions | agent | /v1/agent/actions/* | /agents | partial | partial |
| W8.12 | "Sources on answers" rule in agent prompt | — | agent | — | — | — | have |

### W9 Notifications and integrations — owner platform

| Spec | Topic | Tables | Service | Route | Screen | Test | Status |
|---|---|---|---|---|---|---|---|
| W9.1 | Email (Resend) | outbox | platform | /v1/notifications | — | partial | have |
| W9.2 | Trigger.dev jobs | — | platform | — | — | — | have (wired) |
| W9.3 | Webhooks delivery | webhooks | platform | /v1/webhooks | /settings | partial | have |
| W9.4 | CSV import | import_batches | platform | /v1/imports | /settings/import | partial | have |
| W9.5 | Tenant export | — | platform | /v1/export | /settings | partial | partial |
| W9.6 | Push (FCM) | device_tokens | platform | /v1/push | — | partial | missing (table has no tests) |
| W9.7 | Bank feeds | — | — | — | — | — | missing (deferred) |
| W9.8 | R2 storage (files) | attachments | platform | /v1/attachments | — | partial | have |
| W9.9 | SCIM/SSO | scim_*, tenant_sso | xenadmin | /v1/scim/*, /v1/sso/* | /settings/sso | partial | partial (tables missing tests) |

### W10 Web UX — owner web

| Spec | Topic | Tables | Service | Route | Screen | Test | Status |
|---|---|---|---|---|---|---|---|
| W10.1 | Design system (shadcn + Tailwind + tokens) | — | — | — | all | partial | partial |
| W10.2 | Data tables (TanStack) | — | — | — | all | partial | partial |
| W10.3 | Charts (Recharts) | — | — | — | /reports | partial | partial |
| W10.4 | Forms (RHF + Zod) | — | — | — | all | partial | partial |
| W10.5 | Date picker (DayPicker) | — | — | — | all | partial | partial |
| W10.6 | GenUI (AG-UI transport, registry) | — | — | — | /genui-preview | partial | partial |
| W10.7 | Screens for every resource with read surfaces | — | — | all | 37 pages | partial | partial (many write-only) |
| W10.8 | Empty/error/loading states | — | — | — | all | partial | partial |
| W10.9 | Toasts, confirm dialogs | — | — | — | all | partial | partial |
| W10.10 | Accessibility (keyboard, screen reader, focus) | — | — | — | all | partial | partial |
| W10.11 | i18n | — | — | — | all | partial | partial |
| W10.12 | Responsive | — | — | — | all | partial | partial |
| W10.13 | Money input bound to minor units (MoneyInput) | — | — | — | forms | partial | have (component exists) |
| W10.14 | Filing label clarified | — | — | — | /settings | partial | have |

### W11 Mobile app (modern, professional, complete) — owner web/mobile

| Spec | Topic | Tables | Service | Route | Screen | Test | Status |
|---|---|---|---|---|---|---|---|
| W11.1 | Native Android, Kotlin + Compose, Material 3 | — | — | — | ~50 screens | partial | partial |
| W11.2 | Light/dark theme, Flow styling | — | — | — | all | partial | partial |
| W11.3 | Bottom nav (Today/Waiting/Time/Pay/Me) + More hub | — | — | — | all | partial | partial |
| W11.4 | Offline punch queue with idempotency | — | — | /v1/clock-* | /me | partial | partial |
| W11.5 | Camera/gallery upload | — | — | /v1/attachments | /me | partial | partial |
| W11.6 | Share sheet for PDFs | — | — | /v1/payslips | /me | partial | partial |
| W11.7 | Native date picker | — | — | — | forms | partial | partial |
| W11.8 | Haptics, splash, adaptive icon | — | — | — | all | partial | partial |
| W11.9 | Role-aware navigation | — | — | — | all | partial | partial |
| W11.10 | Step-up MFA sheet | — | — | /v1/auth/mfa/* | all | partial | partial |
| W11.11 | Shared UI pieces (form fields, money input cents, select/confirm sheets, error/empty/loading, pull to refresh) | — | — | — | all | partial | partial |
| W11.12 | WorkManager retry | — | — | — | all | partial | partial |
| W11.13 | Local cache for lists | — | — | — | all | partial | partial |
| W11.14 | Accessibility (content descriptions, 48dp, dark mode, font scale) | — | — | — | all | partial | partial |
| W11.15 | Unit tests (mapping + offline queue), Compose UI tests | — | — | — | — | partial | partial |
| W11.16 | Parity table in docs/engineering/MOBILE-PARITY.md | — | — | — | — | partial | missing (file not present) |
| W11.17 | Company creation, members, employees edit, payroll/accounting depth, chat upgrades | — | — | all | — | partial | partial (gaps remain) |
| W11.18 | APK only (no Play Store AAB) per decision | — | — | — | — | — | recorded |

### W12 Quality and launch — owner platform

| Spec | Topic | Tables | Service | Route | Screen | Test | Status |
|---|---|---|---|---|---|---|---|
| W12.1 | Capability registry + tests | capabilities | meta | /v1/capabilities | — | partial | have |
| W12.2 | Route/contract checks | — | — | all | — | partial | have (TestRouteGateEvidence) |
| W12.3 | Screen check | — | — | — | all | partial | have (60/60 pass) |
| W12.4 | Migration lint | — | — | — | — | partial | have |
| W12.5 | No-skip gate | — | — | — | — | partial | have |
| W12.6 | golangci-lint, eslint, prettier, tsc | — | — | — | all | partial | partial |
| W12.7 | Go tests with Postgres | — | — | — | — | partial | partial (not run this turn) |
| W12.8 | Launch audit binary (CI) | — | — | all | — | partial | partial (blocked by memory locally) |
| W12.9 | Android build/test (CI) | — | — | — | — | partial | partial (not verified) |
| W12.10 | Security (pen test, backup/restore drill, SLO, oncall) | — | — | — | — | partial | partial |
| W12.11 | Docs (LAUNCH, RUNBOOK, trust package) | — | — | — | — | partial | have |

---

## 3. Cross-cutting gaps (from CAPABILITY_LIMITS and audits)

- Accounting depth: no multi-currency report blending, no period reopen, no
  full close checklist, no consolidation depth, no accounting agent runtime.
- Payroll: no final settlement on first-day exit, no public holiday payment-date
  adjustment, no per-worker country tax inside one tenant, no large-scale
  multi-country test (Gambia only now).
- HR: person and employment share one row (compatibility view); self-service
  partial; workforce planning partial; workflows as data partial.
- Mobile: company creation, members, employees edit, payroll/accounting depth,
  chat upgrades, MFA step-up, caching, tests remain.
- Config toggles without coverage: SENTRY_RELEASE, FLOW_MFA_REQUIRED_FOR_PRIVILEGED.
- Tables without tests (17): scim_tokens, scim_users, tenant_sso, sso_domains,
  scim_groups, scim_group_members, app_feature_flags, tenant_quotas, vat_filings,
  billing_events, tenant_billing, device_tokens, and others.
- Pack lines without tests (6): uk_paye_nonresident, gm_paye_nonresident,
  ke_housing_levy_nonresident, ke_paye_nonresident, ng_paye_nonresident,
  us_federal_tax_nonresident. (Kenya/UK/NG packs out of scope now but lines remain.)
- Screens without tests (13): /components, /growth, /hiring, /receivables,
  /rules, /settings/import, /settings/sso, /statements, /vat, /careers,
  /developers, /subprocessors, and one more.

---

## 4. Owners (named)

- hr: HR features, employee, leave, org.
- payroll: pay runs, packs, statutes, elements.
- accounting: journals, invoices, bills, accounts.
- platform: routes, tables, config, permissions, auth.
- agent: agent tools, detectors, policies.
- web: screens, portal, UI.
- product: scope and out-of-scope decisions.

---

## 5. What this matrix does not claim

- It does not claim any phase is complete.
- It does not claim Gambia payroll is signed (pack stays draft until accountant
  sign-off).
- It does not claim screens look right (none were viewed in a browser this turn).
- It does not claim a speedup or coverage improvement.

---

## 6. Next step

Bring this matrix and the baseline to the user. No code change until approval of
the next phase. Phase 1 (Foundation and identity) starts only after sign-off.