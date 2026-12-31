# Flow Release Policy and Environments (items 5.1 and 5.6)

Version: 1.0-draft, 2026-12-26. Owner: CTO.

## Environments

| Environment | Purpose | Data | Deploy trigger | Secrets |
| --- | --- | --- | --- | --- |
| Local | Developer laptop | Seed/test data only | manual | `.env` (never prod keys) |
| Staging | Pre-production proof, load tests, drills | Synthetic tenants (no real customer data) | push to `main` or tag `v*-rc*` | staging secret set; separate Neon DB + Upstash + Sentry project |
| Production | Customers | Real tenant data | signed tag `vX.Y.Z` with approval | production secret set; EU region |

- Each environment has its own database, Upstash Redis, Sentry project,
  Google OAuth client and Resend domain (or subdomain).
- Preview deploys per PR: optional when Cloud Run CI is set up; must not
  use production secrets. OPEN until CI deploy workflow exists.
- Production deploy comes from a Git tag built by CI (image tag = git SHA
  or `vX.Y.Z`). No direct pushes to production.

## Versioning

- Semantic versioning for the platform: `MAJOR.MINOR.PATCH`.
- Database migrations ship inside the release, forward-only.
- Changelog: keep `CHANGELOG.md` at repo root; each release adds a section
  with Added / Changed / Fixed / Security.

## Release checklist

1. CI green on `main` (vet, tests, audits, typechecks, migration lint,
   capability gates).
2. Tag `vX.Y.Z`; CI builds and pushes api/agent/web/admin images.
3. Apply Terraform with `image_tag = vX.Y.Z` in staging; run
   `tools/synthetic-check.mjs` and the launch checklist.
4. Approve production change (PR or change log entry with risk/rollback).
5. Apply Terraform with the tag in production; run the synthetic check and
   launch audit smoke on a synthetic tenant.
6. Monitor error rate, latency, and alerts for 30 minutes.
7. Update `CHANGELOG.md` and close the release ticket.

## Rollback criteria

Roll back the previous image tag when any of these is true for 10 minutes:
- API 5xx rate > 2% or p95 > 1s caused by the release;
- login or payroll posting fails;
- data corruption or tenant isolation issue;
- critical alert with customer impact.

Rollback steps are in `docs/engineering/RUNBOOK.md` and `RELIABILITY.md`.
Migrations are forward-only; the PR must include the rollback plan.

## Emergency change procedure

1. CTO declares SEV1/SEV2 and names the change.
2. Fix on a branch, minimal diff, tests for the failure if possible.
3. Deploy the fix image; record in the change log within 1 business day
   (who, what, why, approval, rollback).
4. Post-incident review within 5 business days.

## Change log

| Date | Version | Change | Approved by | Rollback plan |
| --- | --- | --- | --- | --- |
| (first release pending) |  |  |  |  |
