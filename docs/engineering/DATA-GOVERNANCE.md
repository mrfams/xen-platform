# Flow Data Governance (item 4.8)

Version: 1.0-draft, 2026-12-26. Owner: CTO.

## Data classification

| Class | Examples | Handling |
| --- | --- | --- |
| Restricted | Payroll, salary, bank details, tax IDs, SSN/NIN, health data, secrets | Encrypted at rest and in transit; access by permission + RLS; never in logs, tickets, or unapproved AI tools; masked in UI by permission (item 1.6) |
| Confidential | Customer business records, invoices, journals, employee names and contacts, uploaded files | Tenant isolation via RLS; role permissions; no public links; logs path only |
| Internal | Audit logs, feature flags, operational metrics, config | Staff only, least privilege |
| Public | Marketing site, policies, status page | No restrictions |

## Where data lives

- Neon Postgres (EU): all tenant data, audit logs, sessions.
- Cloudflare R2: uploaded files, tenant-scoped keys.
- Upstash Redis: rate-limit counters only (IP, tenant ID, path, counts).
- Langfuse: agent prompt and output text for observability. Restricted:
  do not enable for tenants with contract limits without approval.
- Sentry: error text, request ID, path; redaction rules applied; no bodies.

## Retention rules (as data)

| Data | Retention | Mechanism |
| --- | --- | --- |
| Active tenant data | While account is active | — |
| Deleted tenant (soft) | 30 days recoverable, then hard delete except records under legal retention | Tenant delete flow + scheduled cleanup |
| Financial records (invoices, journals, payroll, tax) | 6–7 years by market | Retained per contract and tax law; export before deletion |
| Audit log | 12 months minimum; hash chain preserved | Partition/archival plan (3.5) |
| Application logs | 90 days hot, 1 year cold | Cloud Logging + GCS sink |
| Session and token rows | Until expiry + 30 days | Cleanup job (OPEN) |
| Contact messages | 24 months | Manual/scheduled delete (OPEN) |
| Backups (PITR) | Neon PITR window per plan | Provider setting |

- Legal hold: if a dispute, investigation, or regulator request exists, the
  CTO marks affected data and suspends deletion until released.
- Customer export: `GET /v1/tenant/export` (admin role). Backups are not
  edited on export; they age out on the retention schedule.
- Enforcement: retention rules should be tested (tenant delete test with
  real DB) and audited quarterly. OPEN: automated cleanup jobs + tests.

## Data subject requests

How Flow answers access, correction, export and deletion requests is in
`docs/legal/DSR-PROCEDURE.md`. The public trust page is at `/trust`.
