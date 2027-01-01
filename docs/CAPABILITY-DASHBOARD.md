# Capability Dashboard

Generated: 2027-01-01T18:54:41.978Z

## Summary

| State | Count |
|---|---|
| PROVEN | 567 |
| UNPROVEN | 1021 |
| PARTIAL | 0 |
| STUB | 0 |
| MISSING | 17 |
| OUT_OF_SCOPE | 7 |

Total capabilities: 1612. Total gaps: 1038.

## By category

| Category | Total | PROVEN | UNPROVEN | PARTIAL | STUB | MISSING | OUT_OF_SCOPE |
|---|---|---|---|---|---|---|---|
| config | 23 | 11 | 12 | 0 | 0 | 0 | 0 |
| feature | 11 | 10 | 0 | 0 | 0 | 0 | 1 |
| field | 304 | 304 | 0 | 0 | 0 | 0 | 0 |
| integration | 5 | 0 | 0 | 0 | 0 | 0 | 5 |
| pack | 6 | 6 | 0 | 0 | 0 | 0 | 0 |
| pack_account | 96 | 96 | 0 | 0 | 0 | 0 | 0 |
| pack_element | 44 | 44 | 0 | 0 | 0 | 0 | 0 |
| pack_line | 37 | 31 | 6 | 0 | 0 | 0 | 0 |
| permission | 27 | 27 | 0 | 0 | 0 | 0 | 0 |
| route | 618 | 0 | 618 | 0 | 0 | 0 | 0 |
| screen | 60 | 38 | 21 | 0 | 0 | 0 | 1 |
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

- agent_recurring_jobs (table) — n/a — owner: agent
- agent_usage (table) — n/a — owner: agent
- app_feature_flags (table) — n/a — owner: platform
- billing_events (table) — n/a — owner: accounting
- device_tokens (table) — n/a — owner: platform
- scim_group_members (table) — n/a — owner: platform
- scim_groups (table) — n/a — owner: platform
- scim_tokens (table) — n/a — owner: platform
- scim_users (table) — n/a — owner: platform
- sso_domains (table) — n/a — owner: platform
- tenant_billing (table) — n/a — owner: accounting
- tenant_purge_log (table) — n/a — owner: platform
- tenant_purge_requests (table) — n/a — owner: platform
- tenant_quotas (table) — n/a — owner: platform
- tenant_sso (table) — n/a — owner: platform
- vat_filings (table) — n/a — owner: platform
- worker_types (table) — n/a — owner: platform

## Gaps by severity

- blocker: 17
- major: 137
- minor: 884

Note: PROVEN requires real use + independent oracle + owner signoff. Unknown counts as fail. No evidence = not PROVEN.
