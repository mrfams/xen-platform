# Xeem API reference

Generated from the Go router (606 routes). Do not edit by hand: run
`node tools/gen-api-reference.mjs` after `node tools/gen-openapi-routes.mjs`.

The live OpenAPI document is at `GET /openapi.json`. Auth, scopes, errors and the
typed TypeScript client are described in `docs/engineering/API-CLIENT.md`.
All routes under `/v1` need a session cookie or `Authorization: Bearer xeem_sk_...`
unless the group says Public. Agent API keys cannot post, approve or pay money.

## Route index

- [API /v1/agent](#api-v1-agent) (4)
- [API /v1/ap-policies](#api-v1-ap-policies) (1)
- [API /v1/api-keys](#api-v1-api-keys) (3)
- [API /v1/arrangements](#api-v1-arrangements) (2)
- [API /v1/assets](#api-v1-assets) (3)
- [API /v1/attachments](#api-v1-attachments) (2)
- [API /v1/attendance-rules](#api-v1-attendance-rules) (1)
- [API /v1/audit-log](#api-v1-audit-log) (1)
- [API /v1/audit-report.csv](#api-v1-audit-report-csv) (1)
- [API /v1/bank-accounts](#api-v1-bank-accounts) (2)
- [API /v1/bank-change-requests](#api-v1-bank-change-requests) (3)
- [API /v1/bank-import-rules](#api-v1-bank-import-rules) (1)
- [API /v1/bank-imports](#api-v1-bank-imports) (3)
- [API /v1/bank-reconciliations](#api-v1-bank-reconciliations) (3)
- [API /v1/benefit-enrollments](#api-v1-benefit-enrollments) (3)
- [API /v1/benefit-plans](#api-v1-benefit-plans) (2)
- [API /v1/budgets](#api-v1-budgets) (5)
- [API /v1/candidates](#api-v1-candidates) (8)
- [API /v1/capabilities](#api-v1-capabilities) (1)
- [API /v1/changes](#api-v1-changes) (4)
- [API /v1/classifications](#api-v1-classifications) (2)
- [API /v1/close](#api-v1-close) (1)
- [API /v1/contact](#api-v1-contact) (1)
- [API /v1/contract-amendments](#api-v1-contract-amendments) (1)
- [API /v1/contract-types](#api-v1-contract-types) (2)
- [API /v1/contracts](#api-v1-contracts) (6)
- [API /v1/cost-centers](#api-v1-cost-centers) (2)
- [API /v1/course-enrolments](#api-v1-course-enrolments) (4)
- [API /v1/course-requirements](#api-v1-course-requirements) (2)
- [API /v1/courses](#api-v1-courses) (2)
- [API /v1/credit-notes](#api-v1-credit-notes) (3)
- [API /v1/deferred-revenue](#api-v1-deferred-revenue) (3)
- [API /v1/departments](#api-v1-departments) (3)
- [API /v1/doc-templates](#api-v1-doc-templates) (3)
- [API /v1/documents](#api-v1-documents) (3)
- [API /v1/dunning](#api-v1-dunning) (1)
- [API /v1/dunning-levels](#api-v1-dunning-levels) (1)
- [API /v1/employee-loans](#api-v1-employee-loans) (3)
- [API /v1/employee-referrals](#api-v1-employee-referrals) (3)
- [API /v1/employee-skills](#api-v1-employee-skills) (3)
- [API /v1/employments](#api-v1-employments) (1)
- [API /v1/engagement-surveys](#api-v1-engagement-surveys) (3)
- [API /v1/entities](#api-v1-entities) (3)
- [API /v1/equity-events](#api-v1-equity-events) (2)
- [API /v1/expenses](#api-v1-expenses) (4)
- [API /v1/feature-flags](#api-v1-feature-flags) (3)
- [API /v1/fiscal-calendars](#api-v1-fiscal-calendars) (6)
- [API /v1/fixed-assets](#api-v1-fixed-assets) (3)
- [API /v1/flex-balance](#api-v1-flex-balance) (1)
- [API /v1/flex-entries](#api-v1-flex-entries) (1)
- [API /v1/foundation](#api-v1-foundation) (1)
- [API /v1/fx](#api-v1-fx) (1)
- [API /v1/fx-rates](#api-v1-fx-rates) (2)
- [API /v1/garnishments](#api-v1-garnishments) (3)
- [API /v1/goals](#api-v1-goals) (5)
- [API /v1/goods-receipts](#api-v1-goods-receipts) (1)
- [API /v1/headcount-plans](#api-v1-headcount-plans) (2)
- [API /v1/health](#api-v1-health) (1)
- [API /v1/holds](#api-v1-holds) (1)
- [API /v1/holidays](#api-v1-holidays) (3)
- [API /v1/hr-case-access-log](#api-v1-hr-case-access-log) (1)
- [API /v1/hr-cases](#api-v1-hr-cases) (5)
- [API /v1/hr-country-rules](#api-v1-hr-country-rules) (5)
- [API /v1/hr-custom-record-types](#api-v1-hr-custom-record-types) (2)
- [API /v1/hr-custom-records](#api-v1-hr-custom-records) (4)
- [API /v1/hr-monitors](#api-v1-hr-monitors) (1)
- [API /v1/hr-sensitive-reads](#api-v1-hr-sensitive-reads) (1)
- [API /v1/imports](#api-v1-imports) (2)
- [API /v1/intercompany-loans](#api-v1-intercompany-loans) (2)
- [API /v1/interviews](#api-v1-interviews) (1)
- [API /v1/inventory](#api-v1-inventory) (5)
- [API /v1/invitations](#api-v1-invitations) (6)
- [API /v1/invite](#api-v1-invite) (3)
- [API /v1/jobs](#api-v1-jobs) (2)
- [API /v1/leave-accrual](#api-v1-leave-accrual) (1)
- [API /v1/leave-adjustments](#api-v1-leave-adjustments) (1)
- [API /v1/leave-balances](#api-v1-leave-balances) (2)
- [API /v1/leave-types](#api-v1-leave-types) (2)
- [API /v1/locations](#api-v1-locations) (3)
- [API /v1/me](#api-v1-me) (14)
- [API /v1/members](#api-v1-members) (5)
- [API /v1/memberships](#api-v1-memberships) (1)
- [API /v1/meta](#api-v1-meta) (2)
- [API /v1/module-permissions](#api-v1-module-permissions) (2)
- [API /v1/notifications](#api-v1-notifications) (3)
- [API /v1/offboarding](#api-v1-offboarding) (5)
- [API /v1/offboarding-tasks](#api-v1-offboarding-tasks) (2)
- [API /v1/offers](#api-v1-offers) (7)
- [API /v1/onboarding-steps](#api-v1-onboarding-steps) (2)
- [API /v1/opening-balances](#api-v1-opening-balances) (2)
- [API /v1/ops](#api-v1-ops) (5)
- [API /v1/org](#api-v1-org) (6)
- [API /v1/org-chart](#api-v1-org-chart) (1)
- [API /v1/organization](#api-v1-organization) (3)
- [API /v1/organizations](#api-v1-organizations) (6)
- [API /v1/outbox](#api-v1-outbox) (1)
- [API /v1/ownership](#api-v1-ownership) (4)
- [API /v1/packs](#api-v1-packs) (6)
- [API /v1/parties](#api-v1-parties) (3)
- [API /v1/pay-adjustments](#api-v1-pay-adjustments) (2)
- [API /v1/pay-components](#api-v1-pay-components) (2)
- [API /v1/pay-cycles](#api-v1-pay-cycles) (3)
- [API /v1/pay-groups](#api-v1-pay-groups) (2)
- [API /v1/payment-runs](#api-v1-payment-runs) (4)
- [API /v1/payslips](#api-v1-payslips) (1)
- [API /v1/pension-enrollments](#api-v1-pension-enrollments) (3)
- [API /v1/pension-schemes](#api-v1-pension-schemes) (2)
- [API /v1/performance-criteria](#api-v1-performance-criteria) (2)
- [API /v1/performance-cycles](#api-v1-performance-cycles) (4)
- [API /v1/performance-reviews](#api-v1-performance-reviews) (4)
- [API /v1/periods](#api-v1-periods) (5)
- [API /v1/permits](#api-v1-permits) (1)
- [API /v1/policies](#api-v1-policies) (9)
- [API /v1/positions](#api-v1-positions) (2)
- [API /v1/profile-changes](#api-v1-profile-changes) (3)
- [API /v1/projects](#api-v1-projects) (2)
- [API /v1/purchase-orders](#api-v1-purchase-orders) (3)
- [API /v1/quotas](#api-v1-quotas) (2)
- [API /v1/raise-proposals](#api-v1-raise-proposals) (3)
- [API /v1/recognitions](#api-v1-recognitions) (2)
- [API /v1/recurring-invoices](#api-v1-recurring-invoices) (2)
- [API /v1/recurring-journals](#api-v1-recurring-journals) (3)
- [API /v1/reference](#api-v1-reference) (1)
- [API /v1/rules](#api-v1-rules) (4)
- [API /v1/salary-bands](#api-v1-salary-bands) (2)
- [API /v1/saved-reports](#api-v1-saved-reports) (2)
- [API /v1/scim](#api-v1-scim) (3)
- [API /v1/shift-requests](#api-v1-shift-requests) (3)
- [API /v1/shift-rotations](#api-v1-shift-rotations) (1)
- [API /v1/shift-templates](#api-v1-shift-templates) (1)
- [API /v1/shifts](#api-v1-shifts) (2)
- [API /v1/statutory-leave-kinds](#api-v1-statutory-leave-kinds) (2)
- [API /v1/surveys](#api-v1-surveys) (4)
- [API /v1/talent-pool-members](#api-v1-talent-pool-members) (1)
- [API /v1/talent-pools](#api-v1-talent-pools) (3)
- [API /v1/tax](#api-v1-tax) (1)
- [API /v1/tax-codes](#api-v1-tax-codes) (2)
- [API /v1/teams](#api-v1-teams) (3)
- [API /v1/tenant](#api-v1-tenant) (4)
- [API /v1/tenants](#api-v1-tenants) (1)
- [API /v1/time-rules](#api-v1-time-rules) (2)
- [API /v1/timesheet-lines](#api-v1-timesheet-lines) (1)
- [API /v1/timesheets](#api-v1-timesheets) (9)
- [API /v1/training](#api-v1-training) (2)
- [API /v1/webhooks](#api-v1-webhooks) (5)
- [API /v1/workflow-templates](#api-v1-workflow-templates) (1)
- [API /v1/workflows](#api-v1-workflows) (2)
- [Accounting](#accounting) (27)
- [Auth and SSO](#auth-and-sso) (27)
- [Connectors, billing and MCP](#connectors-billing-and-mcp) (7)
- [Payroll](#payroll) (58)
- [People and time](#people-and-time) (28)
- [Reports and exports](#reports-and-exports) (38)
- [SCIM 2.0](#scim-2-0) (14)
- [System](#system) (1)

## API /v1/agent

| Method | Path                              |
| ------ | --------------------------------- |
| GET    | `/v1/agent/hr/contracts-expiring` |
| GET    | `/v1/agent/hr/headcount`          |
| GET    | `/v1/agent/hr/pipeline`           |
| GET    | `/v1/agent/hr/policies-due`       |

## API /v1/ap-policies

| Method | Path              |
| ------ | ----------------- |
| POST   | `/v1/ap-policies` |

## API /v1/api-keys

| Method | Path                       |
| ------ | -------------------------- |
| GET    | `/v1/api-keys`             |
| POST   | `/v1/api-keys`             |
| POST   | `/v1/api-keys/{id}/revoke` |

## API /v1/arrangements

| Method | Path               |
| ------ | ------------------ |
| GET    | `/v1/arrangements` |
| POST   | `/v1/arrangements` |

## API /v1/assets

| Method | Path                      |
| ------ | ------------------------- |
| GET    | `/v1/assets/register`     |
| POST   | `/v1/assets/components`   |
| POST   | `/v1/assets/{id}/dispose` |

## API /v1/attachments

| Method | Path              |
| ------ | ----------------- |
| GET    | `/v1/attachments` |
| POST   | `/v1/attachments` |

## API /v1/attendance-rules

| Method | Path                   |
| ------ | ---------------------- |
| POST   | `/v1/attendance-rules` |

## API /v1/audit-log

| Method | Path            |
| ------ | --------------- |
| GET    | `/v1/audit-log` |

## API /v1/audit-report.csv

| Method | Path                   |
| ------ | ---------------------- |
| GET    | `/v1/audit-report.csv` |

## API /v1/bank-accounts

| Method | Path                |
| ------ | ------------------- |
| GET    | `/v1/bank-accounts` |
| POST   | `/v1/bank-accounts` |

## API /v1/bank-change-requests

| Method | Path                                   |
| ------ | -------------------------------------- |
| GET    | `/v1/bank-change-requests`             |
| POST   | `/v1/bank-change-requests`             |
| POST   | `/v1/bank-change-requests/{id}/decide` |

## API /v1/bank-import-rules

| Method | Path                    |
| ------ | ----------------------- |
| POST   | `/v1/bank-import-rules` |

## API /v1/bank-imports

| Method | Path                         |
| ------ | ---------------------------- |
| GET    | `/v1/bank-imports/unmatched` |
| POST   | `/v1/bank-imports`           |
| POST   | `/v1/bank-imports/csv`       |

## API /v1/bank-reconciliations

| Method | Path                                                 |
| ------ | ---------------------------------------------------- |
| GET    | `/v1/bank-reconciliations/{id}`                      |
| POST   | `/v1/bank-reconciliations`                           |
| POST   | `/v1/bank-reconciliations/{id}/lines/{lineId}/match` |

## API /v1/benefit-enrollments

| Method | Path                               |
| ------ | ---------------------------------- |
| GET    | `/v1/benefit-enrollments`          |
| POST   | `/v1/benefit-enrollments`          |
| POST   | `/v1/benefit-enrollments/{id}/end` |

## API /v1/benefit-plans

| Method | Path                |
| ------ | ------------------- |
| GET    | `/v1/benefit-plans` |
| POST   | `/v1/benefit-plans` |

## API /v1/budgets

| Method | Path                                |
| ------ | ----------------------------------- |
| GET    | `/v1/budgets/{id}/vs-actual`        |
| GET    | `/v1/budgets/{id}/vs-actual-dim`    |
| POST   | `/v1/budgets`                       |
| POST   | `/v1/budgets/dimensions`            |
| POST   | `/v1/budgets/{id}/rolling-forecast` |

## API /v1/candidates

| Method | Path                             |
| ------ | -------------------------------- |
| GET    | `/v1/candidates`                 |
| GET    | `/v1/candidates/{id}/summary`    |
| POST   | `/v1/candidates`                 |
| POST   | `/v1/candidates/{id}/hire`       |
| POST   | `/v1/candidates/{id}/interviews` |
| POST   | `/v1/candidates/{id}/references` |
| POST   | `/v1/candidates/{id}/scorecards` |
| POST   | `/v1/candidates/{id}/stage`      |

## API /v1/capabilities

| Method | Path               |
| ------ | ------------------ |
| GET    | `/v1/capabilities` |

## API /v1/changes

| Method | Path                      |
| ------ | ------------------------- |
| GET    | `/v1/changes`             |
| POST   | `/v1/changes`             |
| POST   | `/v1/changes/apply-due`   |
| POST   | `/v1/changes/{id}/decide` |

## API /v1/classifications

| Method | Path                  |
| ------ | --------------------- |
| GET    | `/v1/classifications` |
| POST   | `/v1/classifications` |

## API /v1/close

| Method | Path                  |
| ------ | --------------------- |
| GET    | `/v1/close/checklist` |

## API /v1/contact

| Method | Path          |
| ------ | ------------- |
| POST   | `/v1/contact` |

## API /v1/contract-amendments

| Method | Path                                  |
| ------ | ------------------------------------- |
| POST   | `/v1/contract-amendments/{id}/decide` |

## API /v1/contract-types

| Method | Path                 |
| ------ | -------------------- |
| GET    | `/v1/contract-types` |
| POST   | `/v1/contract-types` |

## API /v1/contracts

| Method | Path                       |
| ------ | -------------------------- |
| GET    | `/v1/contracts`            |
| GET    | `/v1/contracts/{id}`       |
| POST   | `/v1/contracts`            |
| POST   | `/v1/contracts/{id}/amend` |
| POST   | `/v1/contracts/{id}/end`   |
| POST   | `/v1/contracts/{id}/renew` |

## API /v1/cost-centers

| Method | Path               |
| ------ | ------------------ |
| GET    | `/v1/cost-centers` |
| POST   | `/v1/cost-centers` |

## API /v1/course-enrolments

| Method | Path                                  |
| ------ | ------------------------------------- |
| GET    | `/v1/course-enrolments`               |
| POST   | `/v1/course-enrolments`               |
| POST   | `/v1/course-enrolments/{id}/complete` |
| POST   | `/v1/course-enrolments/{id}/start`    |

## API /v1/course-requirements

| Method | Path                      |
| ------ | ------------------------- |
| GET    | `/v1/course-requirements` |
| POST   | `/v1/course-requirements` |

## API /v1/courses

| Method | Path          |
| ------ | ------------- |
| GET    | `/v1/courses` |
| POST   | `/v1/courses` |

## API /v1/credit-notes

| Method | Path                          |
| ------ | ----------------------------- |
| GET    | `/v1/credit-notes`            |
| POST   | `/v1/credit-notes`            |
| POST   | `/v1/credit-notes/{id}/issue` |

## API /v1/deferred-revenue

| Method | Path                            |
| ------ | ------------------------------- |
| GET    | `/v1/deferred-revenue`          |
| POST   | `/v1/deferred-revenue`          |
| POST   | `/v1/deferred-revenue/post-due` |

## API /v1/departments

| Method | Path                        |
| ------ | --------------------------- |
| GET    | `/v1/departments`           |
| PATCH  | `/v1/departments/{id}/meta` |
| POST   | `/v1/departments`           |

## API /v1/doc-templates

| Method | Path                              |
| ------ | --------------------------------- |
| GET    | `/v1/doc-templates`               |
| POST   | `/v1/doc-templates`               |
| POST   | `/v1/doc-templates/{code}/render` |

## API /v1/documents

| Method | Path                          |
| ------ | ----------------------------- |
| GET    | `/v1/documents`               |
| PATCH  | `/v1/documents/{id}/esign`    |
| POST   | `/v1/documents/{id}/versions` |

## API /v1/dunning

| Method | Path              |
| ------ | ----------------- |
| POST   | `/v1/dunning/run` |

## API /v1/dunning-levels

| Method | Path                 |
| ------ | -------------------- |
| POST   | `/v1/dunning-levels` |

## API /v1/employee-loans

| Method | Path                              |
| ------ | --------------------------------- |
| GET    | `/v1/employee-loans`              |
| GET    | `/v1/employee-loans/{id}/balance` |
| POST   | `/v1/employee-loans`              |

## API /v1/employee-referrals

| Method | Path                                 |
| ------ | ------------------------------------ |
| GET    | `/v1/employee-referrals`             |
| POST   | `/v1/employee-referrals`             |
| POST   | `/v1/employee-referrals/{id}/status` |

## API /v1/employee-skills

| Method | Path                           |
| ------ | ------------------------------ |
| GET    | `/v1/employee-skills`          |
| GET    | `/v1/employee-skills/expiring` |
| POST   | `/v1/employee-skills`          |

## API /v1/employments

| Method | Path              |
| ------ | ----------------- |
| GET    | `/v1/employments` |

## API /v1/engagement-surveys

| Method | Path                                  |
| ------ | ------------------------------------- |
| GET    | `/v1/engagement-surveys/{id}/report`  |
| POST   | `/v1/engagement-surveys`              |
| POST   | `/v1/engagement-surveys/{id}/respond` |

## API /v1/entities

| Method | Path                |
| ------ | ------------------- |
| GET    | `/v1/entities`      |
| PATCH  | `/v1/entities/{id}` |
| POST   | `/v1/entities`      |

## API /v1/equity-events

| Method | Path                |
| ------ | ------------------- |
| GET    | `/v1/equity-events` |
| POST   | `/v1/equity-events` |

## API /v1/expenses

| Method | Path                        |
| ------ | --------------------------- |
| GET    | `/v1/expenses`              |
| POST   | `/v1/expenses`              |
| POST   | `/v1/expenses/{id}/approve` |
| POST   | `/v1/expenses/{id}/pay`     |

## API /v1/feature-flags

| Method | Path                      |
| ------ | ------------------------- |
| GET    | `/v1/feature-flags`       |
| GET    | `/v1/feature-flags/{key}` |
| POST   | `/v1/feature-flags`       |

## API /v1/fiscal-calendars

| Method | Path                                         |
| ------ | -------------------------------------------- |
| GET    | `/v1/fiscal-calendars`                       |
| GET    | `/v1/fiscal-calendars/{id}/periods`          |
| PATCH  | `/v1/fiscal-calendars/{id}`                  |
| POST   | `/v1/fiscal-calendars`                       |
| POST   | `/v1/fiscal-calendars/{id}/generate-periods` |
| POST   | `/v1/fiscal-calendars/{id}/year-end-close`   |

## API /v1/fixed-assets

| Method | Path                               |
| ------ | ---------------------------------- |
| GET    | `/v1/fixed-assets`                 |
| POST   | `/v1/fixed-assets`                 |
| POST   | `/v1/fixed-assets/{id}/depreciate` |

## API /v1/flex-balance

| Method | Path               |
| ------ | ------------------ |
| GET    | `/v1/flex-balance` |

## API /v1/flex-entries

| Method | Path               |
| ------ | ------------------ |
| POST   | `/v1/flex-entries` |

## API /v1/foundation

| Method | Path                      |
| ------ | ------------------------- |
| POST   | `/v1/foundation/defaults` |

## API /v1/fx

| Method | Path             |
| ------ | ---------------- |
| POST   | `/v1/fx/revalue` |

## API /v1/fx-rates

| Method | Path                   |
| ------ | ---------------------- |
| GET    | `/v1/fx-rates/convert` |
| POST   | `/v1/fx-rates`         |

## API /v1/garnishments

| Method | Path                        |
| ------ | --------------------------- |
| GET    | `/v1/garnishments`          |
| POST   | `/v1/garnishments`          |
| POST   | `/v1/garnishments/{id}/end` |

## API /v1/goals

| Method | Path                      |
| ------ | ------------------------- |
| GET    | `/v1/goals`               |
| GET    | `/v1/goals/full`          |
| POST   | `/v1/goals`               |
| POST   | `/v1/goals/full`          |
| POST   | `/v1/goals/{id}/progress` |

## API /v1/goods-receipts

| Method | Path                 |
| ------ | -------------------- |
| POST   | `/v1/goods-receipts` |

## API /v1/headcount-plans

| Method | Path                  |
| ------ | --------------------- |
| GET    | `/v1/headcount-plans` |
| POST   | `/v1/headcount-plans` |

## API /v1/health

| Method | Path         |
| ------ | ------------ |
| GET    | `/v1/health` |

## API /v1/holds

| Method | Path        |
| ------ | ----------- |
| GET    | `/v1/holds` |

## API /v1/holidays

| Method | Path                  |
| ------ | --------------------- |
| GET    | `/v1/holidays`        |
| GET    | `/v1/holidays/entity` |
| POST   | `/v1/holidays`        |

## API /v1/hr-case-access-log

| Method | Path                     |
| ------ | ------------------------ |
| GET    | `/v1/hr-case-access-log` |

## API /v1/hr-cases

| Method | Path                       |
| ------ | -------------------------- |
| GET    | `/v1/hr-cases`             |
| GET    | `/v1/hr-cases/{id}`        |
| POST   | `/v1/hr-cases`             |
| POST   | `/v1/hr-cases/{id}/close`  |
| POST   | `/v1/hr-cases/{id}/events` |

## API /v1/hr-country-rules

| Method | Path                                |
| ------ | ----------------------------------- |
| GET    | `/v1/hr-country-rules`              |
| GET    | `/v1/hr-country-rules/applicable`   |
| POST   | `/v1/hr-country-rules`              |
| POST   | `/v1/hr-country-rules/{id}/publish` |
| POST   | `/v1/hr-country-rules/{id}/sign`    |

## API /v1/hr-custom-record-types

| Method | Path                         |
| ------ | ---------------------------- |
| GET    | `/v1/hr-custom-record-types` |
| POST   | `/v1/hr-custom-record-types` |

## API /v1/hr-custom-records

| Method | Path                                |
| ------ | ----------------------------------- |
| GET    | `/v1/hr-custom-records`             |
| POST   | `/v1/hr-custom-records`             |
| POST   | `/v1/hr-custom-records/{id}/decide` |
| POST   | `/v1/hr-custom-records/{id}/submit` |

## API /v1/hr-monitors

| Method | Path                  |
| ------ | --------------------- |
| POST   | `/v1/hr-monitors/run` |

## API /v1/hr-sensitive-reads

| Method | Path                     |
| ------ | ------------------------ |
| GET    | `/v1/hr-sensitive-reads` |

## API /v1/imports

| Method | Path                           |
| ------ | ------------------------------ |
| GET    | `/v1/imports/{batchID}/errors` |
| POST   | `/v1/imports/csv`              |

## API /v1/intercompany-loans

| Method | Path                                          |
| ------ | --------------------------------------------- |
| POST   | `/v1/intercompany-loans`                      |
| POST   | `/v1/intercompany-loans/{id}/accrue-interest` |

## API /v1/interviews

| Method | Path             |
| ------ | ---------------- |
| GET    | `/v1/interviews` |

## API /v1/inventory

| Method | Path                                 |
| ------ | ------------------------------------ |
| GET    | `/v1/inventory/items/{id}/moves`     |
| GET    | `/v1/inventory/items/{id}/valuation` |
| POST   | `/v1/inventory/items`                |
| POST   | `/v1/inventory/items/{id}/post-cogs` |
| POST   | `/v1/inventory/moves`                |

## API /v1/invitations

| Method | Path                          |
| ------ | ----------------------------- |
| DELETE | `/v1/invitations/{id}`        |
| GET    | `/v1/invitations`             |
| POST   | `/v1/invitations`             |
| POST   | `/v1/invitations/bulk`        |
| POST   | `/v1/invitations/{id}/resend` |
| POST   | `/v1/invitations/{id}/revoke` |

## API /v1/invite

| Method | Path                         |
| ------ | ---------------------------- |
| GET    | `/v1/invite/{token}`         |
| POST   | `/v1/invite/{token}/accept`  |
| POST   | `/v1/invite/{token}/decline` |

## API /v1/jobs

| Method | Path       |
| ------ | ---------- |
| GET    | `/v1/jobs` |
| POST   | `/v1/jobs` |

## API /v1/leave-accrual

| Method | Path                |
| ------ | ------------------- |
| POST   | `/v1/leave-accrual` |

## API /v1/leave-adjustments

| Method | Path                    |
| ------ | ----------------------- |
| POST   | `/v1/leave-adjustments` |

## API /v1/leave-balances

| Method | Path                 |
| ------ | -------------------- |
| GET    | `/v1/leave-balances` |
| POST   | `/v1/leave-balances` |

## API /v1/leave-types

| Method | Path              |
| ------ | ----------------- |
| GET    | `/v1/leave-types` |
| POST   | `/v1/leave-types` |

## API /v1/locations

| Method | Path                 |
| ------ | -------------------- |
| DELETE | `/v1/locations/{id}` |
| GET    | `/v1/locations`      |
| POST   | `/v1/locations`      |

## API /v1/me

| Method | Path                           |
| ------ | ------------------------------ |
| DELETE | `/v1/me/device-tokens/{token}` |
| GET    | `/v1/me`                       |
| GET    | `/v1/me/employee`              |
| GET    | `/v1/me/leave-requests`        |
| GET    | `/v1/me/payslip/{lineID}/pdf`  |
| GET    | `/v1/me/payslips`              |
| GET    | `/v1/me/profile`               |
| GET    | `/v1/me/team`                  |
| GET    | `/v1/me/time-entries`          |
| PATCH  | `/v1/me/employee`              |
| POST   | `/v1/me/device-tokens`         |
| POST   | `/v1/me/device-tokens/test`    |
| POST   | `/v1/me/leave-requests`        |
| POST   | `/v1/me/time-entries`          |

## API /v1/members

| Method | Path                           |
| ------ | ------------------------------ |
| DELETE | `/v1/members/{userID}`         |
| GET    | `/v1/members`                  |
| PATCH  | `/v1/members/{userID}`         |
| POST   | `/v1/members/{userID}/restore` |
| POST   | `/v1/members/{userID}/suspend` |

## API /v1/memberships

| Method | Path                                     |
| ------ | ---------------------------------------- |
| POST   | `/v1/memberships/{userID}/link-employee` |

## API /v1/meta

| Method | Path               |
| ------ | ------------------ |
| GET    | `/v1/meta/objects` |
| POST   | `/v1/meta/fields`  |

## API /v1/module-permissions

| Method | Path                     |
| ------ | ------------------------ |
| GET    | `/v1/module-permissions` |
| POST   | `/v1/module-permissions` |

## API /v1/notifications

| Method | Path                          |
| ------ | ----------------------------- |
| GET    | `/v1/notifications`           |
| POST   | `/v1/notifications/read-all`  |
| POST   | `/v1/notifications/{id}/read` |

## API /v1/offboarding

| Method | Path                            |
| ------ | ------------------------------- |
| GET    | `/v1/offboarding`               |
| GET    | `/v1/offboarding/{id}`          |
| POST   | `/v1/offboarding`               |
| POST   | `/v1/offboarding/{id}/cancel`   |
| POST   | `/v1/offboarding/{id}/complete` |

## API /v1/offboarding-tasks

| Method | Path                               |
| ------ | ---------------------------------- |
| POST   | `/v1/offboarding-tasks/{id}/done`  |
| POST   | `/v1/offboarding-tasks/{id}/waive` |

## API /v1/offers

| Method | Path                                 |
| ------ | ------------------------------------ |
| GET    | `/v1/offers`                         |
| GET    | `/v1/offers/{id}`                    |
| POST   | `/v1/offers`                         |
| POST   | `/v1/offers/{id}/candidate-decision` |
| POST   | `/v1/offers/{id}/decide`             |
| POST   | `/v1/offers/{id}/hire`               |
| POST   | `/v1/offers/{id}/send`               |

## API /v1/onboarding-steps

| Method | Path                   |
| ------ | ---------------------- |
| GET    | `/v1/onboarding-steps` |
| POST   | `/v1/onboarding-steps` |

## API /v1/opening-balances

| Method | Path                   |
| ------ | ---------------------- |
| GET    | `/v1/opening-balances` |
| POST   | `/v1/opening-balances` |

## API /v1/ops

| Method | Path                       |
| ------ | -------------------------- |
| GET    | `/v1/ops/alerts`           |
| GET    | `/v1/ops/backups`          |
| GET    | `/v1/ops/launch-readiness` |
| POST   | `/v1/ops/alerts/{id}/ack`  |
| POST   | `/v1/ops/backups`          |

## API /v1/org

| Method | Path                  |
| ------ | --------------------- |
| DELETE | `/v1/org/roles/{key}` |
| GET    | `/v1/org/assignments` |
| GET    | `/v1/org/roles`       |
| PATCH  | `/v1/org/roles/{key}` |
| POST   | `/v1/org/assignments` |
| POST   | `/v1/org/roles`       |

## API /v1/org-chart

| Method | Path            |
| ------ | --------------- |
| GET    | `/v1/org-chart` |

## API /v1/organization

| Method | Path                         |
| ------ | ---------------------------- |
| GET    | `/v1/organization`           |
| GET    | `/v1/organization/structure` |
| PATCH  | `/v1/organization`           |

## API /v1/organizations

| Method | Path                                         |
| ------ | -------------------------------------------- |
| GET    | `/v1/organizations`                          |
| GET    | `/v1/organizations/{id}/purge`               |
| POST   | `/v1/organizations`                          |
| POST   | `/v1/organizations/{id}/purge`               |
| POST   | `/v1/organizations/{id}/purge/{req}/approve` |
| POST   | `/v1/organizations/{id}/restore`             |

## API /v1/outbox

| Method | Path                 |
| ------ | -------------------- |
| GET    | `/v1/outbox/pending` |

## API /v1/ownership

| Method | Path                                  |
| ------ | ------------------------------------- |
| GET    | `/v1/ownership/transfers`             |
| POST   | `/v1/ownership/transfers`             |
| POST   | `/v1/ownership/transfers/{id}/accept` |
| POST   | `/v1/ownership/transfers/{id}/cancel` |

## API /v1/packs

| Method | Path                   |
| ------ | ---------------------- |
| POST   | `/v1/packs/gm/install` |
| POST   | `/v1/packs/ke/install` |
| POST   | `/v1/packs/ng/install` |
| POST   | `/v1/packs/tz/install` |
| POST   | `/v1/packs/uk/install` |
| POST   | `/v1/packs/us/install` |

## API /v1/parties

| Method | Path                         |
| ------ | ---------------------------- |
| GET    | `/v1/parties`                |
| GET    | `/v1/parties/{id}/statement` |
| POST   | `/v1/parties`                |

## API /v1/pay-adjustments

| Method | Path                  |
| ------ | --------------------- |
| GET    | `/v1/pay-adjustments` |
| POST   | `/v1/pay-adjustments` |

## API /v1/pay-components

| Method | Path                 |
| ------ | -------------------- |
| GET    | `/v1/pay-components` |
| POST   | `/v1/pay-components` |

## API /v1/pay-cycles

| Method | Path                     |
| ------ | ------------------------ |
| GET    | `/v1/pay-cycles`         |
| GET    | `/v1/pay-cycles/preview` |
| POST   | `/v1/pay-cycles`         |

## API /v1/pay-groups

| Method | Path             |
| ------ | ---------------- |
| GET    | `/v1/pay-groups` |
| POST   | `/v1/pay-groups` |

## API /v1/payment-runs

| Method | Path                             |
| ------ | -------------------------------- |
| GET    | `/v1/payment-runs`               |
| GET    | `/v1/payment-runs/{id}/file.csv` |
| POST   | `/v1/payment-runs`               |
| POST   | `/v1/payment-runs/{id}/execute`  |

## API /v1/payslips

| Method | Path                |
| ------ | ------------------- |
| GET    | `/v1/payslips/{id}` |

## API /v1/pension-enrollments

| Method | Path                                   |
| ------ | -------------------------------------- |
| GET    | `/v1/pension-enrollments`              |
| POST   | `/v1/pension-enrollments`              |
| POST   | `/v1/pension-enrollments/{id}/opt-out` |

## API /v1/pension-schemes

| Method | Path                  |
| ------ | --------------------- |
| GET    | `/v1/pension-schemes` |
| POST   | `/v1/pension-schemes` |

## API /v1/performance-criteria

| Method | Path                       |
| ------ | -------------------------- |
| GET    | `/v1/performance-criteria` |
| POST   | `/v1/performance-criteria` |

## API /v1/performance-cycles

| Method | Path                                      |
| ------ | ----------------------------------------- |
| GET    | `/v1/performance-cycles`                  |
| GET    | `/v1/performance-cycles/{id}/calibration` |
| POST   | `/v1/performance-cycles`                  |
| POST   | `/v1/performance-cycles/{id}/close`       |

## API /v1/performance-reviews

| Method | Path                                  |
| ------ | ------------------------------------- |
| GET    | `/v1/performance-reviews`             |
| POST   | `/v1/performance-reviews`             |
| POST   | `/v1/performance-reviews/form`        |
| POST   | `/v1/performance-reviews/{id}/decide` |

## API /v1/periods

| Method | Path                         |
| ------ | ---------------------------- |
| GET    | `/v1/periods`                |
| POST   | `/v1/periods`                |
| POST   | `/v1/periods/{id}/checklist` |
| POST   | `/v1/periods/{id}/lock`      |
| POST   | `/v1/periods/{id}/reopen`    |

## API /v1/permits

| Method | Path          |
| ------ | ------------- |
| GET    | `/v1/permits` |

## API /v1/policies

| Method | Path                                           |
| ------ | ---------------------------------------------- |
| GET    | `/v1/policies`                                 |
| GET    | `/v1/policies/{id}/applicable`                 |
| GET    | `/v1/policies/{id}/report`                     |
| GET    | `/v1/policies/{id}/versions`                   |
| POST   | `/v1/policies`                                 |
| POST   | `/v1/policies/{id}/acknowledge`                |
| POST   | `/v1/policies/{id}/versions`                   |
| POST   | `/v1/policies/{id}/versions/{vid}/acknowledge` |
| POST   | `/v1/policies/{id}/versions/{vid}/publish`     |

## API /v1/positions

| Method | Path            |
| ------ | --------------- |
| GET    | `/v1/positions` |
| POST   | `/v1/positions` |

## API /v1/profile-changes

| Method | Path                              |
| ------ | --------------------------------- |
| GET    | `/v1/profile-changes`             |
| POST   | `/v1/profile-changes`             |
| POST   | `/v1/profile-changes/{id}/decide` |

## API /v1/projects

| Method | Path           |
| ------ | -------------- |
| GET    | `/v1/projects` |
| POST   | `/v1/projects` |

## API /v1/purchase-orders

| Method | Path                                       |
| ------ | ------------------------------------------ |
| GET    | `/v1/purchase-orders/{id}/lines`           |
| GET    | `/v1/purchase-orders/{id}/three-way-match` |
| POST   | `/v1/purchase-orders`                      |

## API /v1/quotas

| Method | Path         |
| ------ | ------------ |
| GET    | `/v1/quotas` |
| PUT    | `/v1/quotas` |

## API /v1/raise-proposals

| Method | Path                             |
| ------ | -------------------------------- |
| GET    | `/v1/raise-proposals`            |
| POST   | `/v1/raise-proposals`            |
| POST   | `/v1/raise-proposals/{id}/apply` |

## API /v1/recognitions

| Method | Path               |
| ------ | ------------------ |
| GET    | `/v1/recognitions` |
| POST   | `/v1/recognitions` |

## API /v1/recurring-invoices

| Method | Path                             |
| ------ | -------------------------------- |
| POST   | `/v1/recurring-invoices`         |
| POST   | `/v1/recurring-invoices/run-due` |

## API /v1/recurring-journals

| Method | Path                             |
| ------ | -------------------------------- |
| GET    | `/v1/recurring-journals`         |
| POST   | `/v1/recurring-journals`         |
| POST   | `/v1/recurring-journals/run-due` |

## API /v1/reference

| Method | Path            |
| ------ | --------------- |
| GET    | `/v1/reference` |

## API /v1/rules

| Method | Path                     |
| ------ | ------------------------ |
| GET    | `/v1/rules`              |
| POST   | `/v1/rules`              |
| POST   | `/v1/rules/test`         |
| POST   | `/v1/rules/{id}/approve` |

## API /v1/salary-bands

| Method | Path               |
| ------ | ------------------ |
| GET    | `/v1/salary-bands` |
| POST   | `/v1/salary-bands` |

## API /v1/saved-reports

| Method | Path                |
| ------ | ------------------- |
| GET    | `/v1/saved-reports` |
| POST   | `/v1/saved-reports` |

## API /v1/scim

| Method | Path                          |
| ------ | ----------------------------- |
| GET    | `/v1/scim/tokens`             |
| POST   | `/v1/scim/tokens`             |
| POST   | `/v1/scim/tokens/{id}/revoke` |

## API /v1/shift-requests

| Method | Path                             |
| ------ | -------------------------------- |
| GET    | `/v1/shift-requests`             |
| POST   | `/v1/shift-requests`             |
| POST   | `/v1/shift-requests/{id}/decide` |

## API /v1/shift-rotations

| Method | Path                          |
| ------ | ----------------------------- |
| POST   | `/v1/shift-rotations/publish` |

## API /v1/shift-templates

| Method | Path                  |
| ------ | --------------------- |
| POST   | `/v1/shift-templates` |

## API /v1/shifts

| Method | Path         |
| ------ | ------------ |
| GET    | `/v1/shifts` |
| POST   | `/v1/shifts` |

## API /v1/statutory-leave-kinds

| Method | Path                        |
| ------ | --------------------------- |
| GET    | `/v1/statutory-leave-kinds` |
| POST   | `/v1/statutory-leave-kinds` |

## API /v1/surveys

| Method | Path                       |
| ------ | -------------------------- |
| GET    | `/v1/surveys`              |
| GET    | `/v1/surveys/{id}/report`  |
| POST   | `/v1/surveys`              |
| POST   | `/v1/surveys/{id}/respond` |

## API /v1/talent-pool-members

| Method | Path                      |
| ------ | ------------------------- |
| GET    | `/v1/talent-pool-members` |

## API /v1/talent-pools

| Method | Path                            |
| ------ | ------------------------------- |
| GET    | `/v1/talent-pools`              |
| POST   | `/v1/talent-pools`              |
| POST   | `/v1/talent-pools/{id}/members` |

## API /v1/tax

| Method | Path              |
| ------ | ----------------- |
| POST   | `/v1/tax/compute` |

## API /v1/tax-codes

| Method | Path            |
| ------ | --------------- |
| GET    | `/v1/tax-codes` |
| POST   | `/v1/tax-codes` |

## API /v1/teams

| Method | Path             |
| ------ | ---------------- |
| DELETE | `/v1/teams/{id}` |
| GET    | `/v1/teams`      |
| POST   | `/v1/teams`      |

## API /v1/tenant

| Method | Path                   |
| ------ | ---------------------- |
| DELETE | `/v1/tenant`           |
| GET    | `/v1/tenant/export`    |
| GET    | `/v1/tenant/lifecycle` |
| POST   | `/v1/tenant/suspend`   |

## API /v1/tenants

| Method | Path          |
| ------ | ------------- |
| GET    | `/v1/tenants` |

## API /v1/time-rules

| Method | Path             |
| ------ | ---------------- |
| GET    | `/v1/time-rules` |
| POST   | `/v1/time-rules` |

## API /v1/timesheet-lines

| Method | Path                       |
| ------ | -------------------------- |
| DELETE | `/v1/timesheet-lines/{id}` |

## API /v1/timesheets

| Method | Path                          |
| ------ | ----------------------------- |
| GET    | `/v1/timesheets`              |
| GET    | `/v1/timesheets/{id}`         |
| POST   | `/v1/timesheets/build`        |
| POST   | `/v1/timesheets/{id}/approve` |
| POST   | `/v1/timesheets/{id}/lines`   |
| POST   | `/v1/timesheets/{id}/lock`    |
| POST   | `/v1/timesheets/{id}/reject`  |
| POST   | `/v1/timesheets/{id}/reopen`  |
| POST   | `/v1/timesheets/{id}/submit`  |

## API /v1/training

| Method | Path                          |
| ------ | ----------------------------- |
| POST   | `/v1/training/apply`          |
| POST   | `/v1/training/enrol-required` |

## API /v1/webhooks

| Method | Path                                  |
| ------ | ------------------------------------- |
| GET    | `/v1/webhooks`                        |
| GET    | `/v1/webhooks/deliveries`             |
| POST   | `/v1/webhooks`                        |
| POST   | `/v1/webhooks/deliveries/{id}/replay` |
| POST   | `/v1/webhooks/{event}/test`           |

## API /v1/workflow-templates

| Method | Path                     |
| ------ | ------------------------ |
| POST   | `/v1/workflow-templates` |

## API /v1/workflows

| Method | Path                  |
| ------ | --------------------- |
| GET    | `/v1/workflows`       |
| POST   | `/v1/workflows/start` |

## Accounting

| Method | Path                            |
| ------ | ------------------------------- |
| GET    | `/v1/accounts`                  |
| GET    | `/v1/bills`                     |
| GET    | `/v1/bills/duplicates`          |
| GET    | `/v1/bills/{id}`                |
| GET    | `/v1/invoices`                  |
| GET    | `/v1/journals`                  |
| GET    | `/v1/vat-filings`               |
| POST   | `/v1/accounts`                  |
| POST   | `/v1/bills`                     |
| POST   | `/v1/bills/capture`             |
| POST   | `/v1/bills/{id}/approve`        |
| POST   | `/v1/bills/{id}/approve-policy` |
| POST   | `/v1/bills/{id}/hold`           |
| POST   | `/v1/bills/{id}/post`           |
| POST   | `/v1/bills/{id}/release`        |
| POST   | `/v1/invoices`                  |
| POST   | `/v1/invoices/send-with-limit`  |
| POST   | `/v1/invoices/{id}/e-invoice`   |
| POST   | `/v1/invoices/{id}/hold`        |
| POST   | `/v1/invoices/{id}/release`     |
| POST   | `/v1/invoices/{id}/void`        |
| POST   | `/v1/invoices/{id}/write-off`   |
| POST   | `/v1/journals`                  |
| POST   | `/v1/journals/{id}/reverse`     |
| POST   | `/v1/payments`                  |
| POST   | `/v1/vat-filings`               |
| POST   | `/v1/vat-filings/{id}/file`     |

## Auth and SSO

| Method | Path                     |
| ------ | ------------------------ |
| GET    | `/v1/auth/mfa/status`    |
| GET    | `/v1/auth/oidc/callback` |
| GET    | `/v1/auth/oidc/login`    |
| GET    | `/v1/auth/saml/metadata` |
| GET    | `/v1/auth/sso/callback`  |
| GET    | `/v1/auth/sso/resolve`   |
| GET    | `/v1/auth/sso/start`     |
| GET    | `/v1/sso/config`         |
| POST   | `/v1/auth/forgot`        |
| POST   | `/v1/auth/login`         |
| POST   | `/v1/auth/logout`        |
| POST   | `/v1/auth/mfa/confirm`   |
| POST   | `/v1/auth/mfa/disable`   |
| POST   | `/v1/auth/mfa/enroll`    |
| POST   | `/v1/auth/mfa/verify`    |
| POST   | `/v1/auth/oidc`          |
| POST   | `/v1/auth/password`      |
| POST   | `/v1/auth/refresh`       |
| POST   | `/v1/auth/reset`         |
| POST   | `/v1/auth/revoke-all`    |
| POST   | `/v1/auth/signup`        |
| POST   | `/v1/auth/sso/saml/acs`  |
| POST   | `/v1/auth/switch-org`    |
| POST   | `/v1/auth/verify`        |
| POST   | `/v1/auth/verify-email`  |
| POST   | `/v1/oauth/token`        |
| PUT    | `/v1/sso/config`         |

## Connectors, billing and MCP

| Method | Path                                        |
| ------ | ------------------------------------------- |
| GET    | `/v1/billing`                               |
| GET    | `/v1/connectors`                            |
| POST   | `/v1/connectors/slack/test`                 |
| POST   | `/v1/connectors/stripe/webhook/{tenant_id}` |
| POST   | `/v1/connectors/{kind}/sync`                |
| POST   | `/v1/mcp`                                   |
| PUT    | `/v1/connectors/{kind}`                     |

## Payroll

| Method | Path                                         |
| ------ | -------------------------------------------- |
| GET    | `/v1/pay-runs`                               |
| GET    | `/v1/pay-runs/{id}`                          |
| GET    | `/v1/pay-runs/{id}/anomalies`                |
| GET    | `/v1/pay-runs/{id}/bank-file`                |
| GET    | `/v1/pay-runs/{id}/payment-batch`            |
| GET    | `/v1/pay-runs/{id}/payment-confirmations`    |
| GET    | `/v1/pay-runs/{id}/payment-failures`         |
| GET    | `/v1/pay-runs/{id}/payslips`                 |
| GET    | `/v1/pay-runs/{id}/payslips/{lineID}/pdf`    |
| GET    | `/v1/pay-runs/{id}/pension-file`             |
| GET    | `/v1/pay-runs/{id}/reconciliation`           |
| GET    | `/v1/payroll/approval-limits`                |
| GET    | `/v1/payroll/attributes`                     |
| GET    | `/v1/payroll/calendars`                      |
| GET    | `/v1/payroll/calendars/upcoming`             |
| GET    | `/v1/payroll/components/definitions`         |
| GET    | `/v1/payroll/employees/{id}/employments`     |
| GET    | `/v1/payroll/filing-calendar`                |
| GET    | `/v1/payroll/filing-prep`                    |
| GET    | `/v1/payroll/filing-status`                  |
| GET    | `/v1/payroll/final-settlement`               |
| GET    | `/v1/payroll/inputs`                         |
| GET    | `/v1/payroll/leave-types`                    |
| GET    | `/v1/payroll/obligations`                    |
| GET    | `/v1/payroll/permits`                        |
| GET    | `/v1/payroll/remittance`                     |
| GET    | `/v1/payroll/retention`                      |
| GET    | `/v1/payroll/tax-export`                     |
| GET    | `/v1/payroll/year-end`                       |
| POST   | `/v1/pay-runs`                               |
| POST   | `/v1/pay-runs/{id}/accrue`                   |
| POST   | `/v1/pay-runs/{id}/approve`                  |
| POST   | `/v1/pay-runs/{id}/calculate`                |
| POST   | `/v1/pay-runs/{id}/correct`                  |
| POST   | `/v1/pay-runs/{id}/payment-batch/approve`    |
| POST   | `/v1/pay-runs/{id}/payment-batch/void`       |
| POST   | `/v1/pay-runs/{id}/payment-confirmations`    |
| POST   | `/v1/pay-runs/{id}/payment-failures/resolve` |
| POST   | `/v1/pay-runs/{id}/post`                     |
| POST   | `/v1/pay-runs/{id}/void`                     |
| POST   | `/v1/payroll/approval-limits`                |
| POST   | `/v1/payroll/arrears`                        |
| POST   | `/v1/payroll/arrears/preview`                |
| POST   | `/v1/payroll/attributes`                     |
| POST   | `/v1/payroll/calendars`                      |
| POST   | `/v1/payroll/compensation/structures`        |
| POST   | `/v1/payroll/component-overrides`            |
| POST   | `/v1/payroll/components/definitions`         |
| POST   | `/v1/payroll/employments`                    |
| POST   | `/v1/payroll/filing-prep`                    |
| POST   | `/v1/payroll/filing-prep/{id}/submit-local`  |
| POST   | `/v1/payroll/final-settlement/preview`       |
| POST   | `/v1/payroll/inputs`                         |
| POST   | `/v1/payroll/inputs/{id}/approve`            |
| POST   | `/v1/payroll/leave-types`                    |
| POST   | `/v1/payroll/permits`                        |
| POST   | `/v1/payroll/retention`                      |
| POST   | `/v1/payroll/structure-targets`              |

## People and time

| Method | Path                                |
| ------ | ----------------------------------- |
| GET    | `/v1/clock/punches`                 |
| GET    | `/v1/clock/punches-stamped`         |
| GET    | `/v1/employees`                     |
| GET    | `/v1/employees/{id}`                |
| GET    | `/v1/employees/{id}/certificate`    |
| GET    | `/v1/employees/{id}/profile`        |
| GET    | `/v1/employees/{id}/role-history`   |
| GET    | `/v1/employees/{id}/status-history` |
| GET    | `/v1/employees/{id}/tax-profile`    |
| GET    | `/v1/leave-requests`                |
| GET    | `/v1/time-entries`                  |
| PATCH  | `/v1/employees/{id}/custom-fields`  |
| PATCH  | `/v1/employees/{id}/fields`         |
| PATCH  | `/v1/employees/{id}/record`         |
| POST   | `/v1/clock/in`                      |
| POST   | `/v1/clock/out`                     |
| POST   | `/v1/employees`                     |
| POST   | `/v1/employees/terms`               |
| POST   | `/v1/employees/{id}/bank`           |
| POST   | `/v1/employees/{id}/documents`      |
| POST   | `/v1/employees/{id}/pay-group`      |
| POST   | `/v1/employees/{id}/status`         |
| POST   | `/v1/employees/{id}/tax-profile`    |
| POST   | `/v1/employees/{id}/terminate`      |
| POST   | `/v1/leave-requests`                |
| POST   | `/v1/leave-requests/{id}/decide`    |
| POST   | `/v1/time-entries`                  |
| POST   | `/v1/time-entries/{id}/decide`      |

## Reports and exports

| Method | Path                                    |
| ------ | --------------------------------------- |
| GET    | `/v1/exports/employees.csv`             |
| GET    | `/v1/exports/party-statement.csv`       |
| GET    | `/v1/exports/trial-balance-monthly.csv` |
| GET    | `/v1/exports/trial-balance.csv`         |
| GET    | `/v1/exports/vat-filing.csv`            |
| GET    | `/v1/reports/absence`                   |
| GET    | `/v1/reports/aging`                     |
| GET    | `/v1/reports/allowance-breakdown`       |
| GET    | `/v1/reports/balance-sheet`             |
| GET    | `/v1/reports/balance-sheet-prior-year`  |
| GET    | `/v1/reports/bank-reconciliations`      |
| GET    | `/v1/reports/budget-vs-actual`          |
| GET    | `/v1/reports/cash-flow`                 |
| GET    | `/v1/reports/cashflow-forecast`         |
| GET    | `/v1/reports/contractor-totals`         |
| GET    | `/v1/reports/department-cost`           |
| GET    | `/v1/reports/dunning`                   |
| GET    | `/v1/reports/garnishment-remittance`    |
| GET    | `/v1/reports/general-ledger`            |
| GET    | `/v1/reports/headcount`                 |
| GET    | `/v1/reports/hr`                        |
| GET    | `/v1/reports/hr-intelligence`           |
| GET    | `/v1/reports/new-hires`                 |
| GET    | `/v1/reports/overtime-cost`             |
| GET    | `/v1/reports/payroll-cost`              |
| GET    | `/v1/reports/payroll-cost/category`     |
| GET    | `/v1/reports/payroll-cost/department`   |
| GET    | `/v1/reports/payroll-cost/location`     |
| GET    | `/v1/reports/payroll-trend`             |
| GET    | `/v1/reports/pl`                        |
| GET    | `/v1/reports/pl-by-dimension`           |
| GET    | `/v1/reports/pl-prior-year`             |
| GET    | `/v1/reports/salary-distribution`       |
| GET    | `/v1/reports/tax-remittance`            |
| GET    | `/v1/reports/trial-balance`             |
| GET    | `/v1/reports/vat-return`                |
| POST   | `/v1/reports/consolidate`               |
| POST   | `/v1/reports/consolidated-tb`           |

## SCIM 2.0

| Method | Path                             |
| ------ | -------------------------------- |
| DELETE | `/scim/v2/Groups/{id}`           |
| DELETE | `/scim/v2/Users/{id}`            |
| GET    | `/scim/v2/Groups`                |
| GET    | `/scim/v2/Groups/{id}`           |
| GET    | `/scim/v2/ResourceTypes`         |
| GET    | `/scim/v2/ServiceProviderConfig` |
| GET    | `/scim/v2/Users`                 |
| GET    | `/scim/v2/Users/{id}`            |
| PATCH  | `/scim/v2/Groups/{id}`           |
| PATCH  | `/scim/v2/Users/{id}`            |
| POST   | `/scim/v2/Groups`                |
| POST   | `/scim/v2/Users`                 |
| PUT    | `/scim/v2/Groups/{id}`           |
| PUT    | `/scim/v2/Users/{id}`            |

## System

| Method | Path            |
| ------ | --------------- |
| GET    | `/openapi.json` |
