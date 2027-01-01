# Capability Dashboard

Generated: 2027-01-01T17:42:26.427Z

## Summary

| State | Count |
|---|---|
| PROVEN | 567 |
| UNPROVEN | 935 |
| PARTIAL | 0 |
| STUB | 0 |
| MISSING | 103 |
| OUT_OF_SCOPE | 7 |

Total capabilities: 1612. Total gaps: 1038.

## By category

| Category | Total | PROVEN | UNPROVEN | PARTIAL | STUB | MISSING | OUT_OF_SCOPE |
|---|---|---|---|---|---|---|---|
| config | 23 | 11 | 10 | 0 | 0 | 2 | 0 |
| feature | 11 | 10 | 0 | 0 | 0 | 0 | 1 |
| field | 304 | 304 | 0 | 0 | 0 | 0 | 0 |
| integration | 5 | 0 | 0 | 0 | 0 | 0 | 5 |
| pack | 6 | 6 | 0 | 0 | 0 | 0 | 0 |
| pack_account | 96 | 96 | 0 | 0 | 0 | 0 | 0 |
| pack_element | 44 | 44 | 0 | 0 | 0 | 0 | 0 |
| pack_line | 37 | 31 | 0 | 0 | 0 | 6 | 0 |
| permission | 27 | 27 | 0 | 0 | 0 | 0 | 0 |
| route | 618 | 0 | 553 | 0 | 0 | 65 | 0 |
| screen | 60 | 38 | 8 | 0 | 0 | 13 | 1 |
| table | 381 | 0 | 364 | 0 | 0 | 17 | 0 |

## Country pack coverage

| Country | Pack | Status |
|---|---|---|
| US | installed | covered |
| GB | installed | covered |
| GM | installed | covered |
| KE | installed | covered |
| TZ | installed | covered |
| NG | installed | covered |
| GH | self-serve (no pack) | covered (rules as data) |
| ZZ | self-serve (no pack) | covered (rules as data) |

## Top gaps (blockers)

- FLOW_MFA_REQUIRED_FOR_PRIVILEGED (config) — n/a — owner: platform
- SENTRY_RELEASE (config) — n/a — owner: platform
- gm_paye_nonresident (pack_line) — n/a — owner: platform
- ke_housing_levy_nonresident (pack_line) — n/a — owner: platform
- ke_paye_nonresident (pack_line) — n/a — owner: platform
- ng_paye_nonresident (pack_line) — n/a — owner: platform
- uk_paye_nonresident (pack_line) — n/a — owner: platform
- us_federal_tax_nonresident (pack_line) — n/a — owner: accounting
- DELETE /scim/v2/Groups/{id} (route) — n/a — owner: platform
- DELETE /scim/v2/Users/{id} (route) — n/a — owner: platform
- DELETE /v1/agents/recurring-jobs/{id} (route) — n/a — owner: agent
- DELETE /v1/me/device-tokens/{token} (route) — n/a — owner: platform
- GET /scim/v2/Groups/{id} (route) — n/a — owner: platform
- GET /scim/v2/ResourceTypes (route) — n/a — owner: platform
- GET /v1/agents/recurring-jobs (route) — n/a — owner: agent
- GET /v1/agents/today (route) — n/a — owner: agent
- GET /v1/auth/saml/metadata (route) — n/a — owner: platform
- GET /v1/billing (route) — n/a — owner: accounting
- GET /v1/close/checklist (route) — n/a — owner: platform
- GET /v1/exports/party-statement.csv (route) — n/a — owner: platform
- GET /v1/exports/trial-balance-monthly.csv (route) — n/a — owner: platform
- GET /v1/exports/vat-filing.csv (route) — n/a — owner: platform
- GET /v1/fiscal-calendars (route) — n/a — owner: platform
- GET /v1/fiscal-calendars/{id}/periods (route) — n/a — owner: accounting
- GET /v1/holds (route) — n/a — owner: platform

## Gaps by severity

- blocker: 103
- major: 124
- minor: 811

Note: PROVEN requires real use + independent oracle + owner signoff. Unknown counts as fail. No evidence = not PROVEN.
