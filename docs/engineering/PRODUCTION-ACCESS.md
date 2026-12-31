# Production Access and Segregation of Duties (item 4.6)

Version: 1.0-draft, 2026-12-26. Owner: CTO.

## Who can do what

| Action | Owner (CEO/CTO) | Engineer | Support | Auditor / customer |
| --- | --- | --- | --- | --- |
| Deploy to production | CTO (approver: CEO for SEV1 changes) | No | No | No |
| Apply Terraform / IAM | CTO only | No | No | No |
| Read Secrets (Secret Manager) | CTO only; Cloud Run service accounts read only their own secrets | No | No | No |
| Rotate keys | CTO | No | No | No |
| Read production database | Break-glass only (CTO), logged and time-boxed | No | No | No |
| Read customer data through app | CTO only with customer approval or legal need | No | With customer's owner approval | Scoped to their tenant |
| Suspend/delete tenant | CTO with CEO notice | No | No | Own tenant only (delete requires confirm) |
| Read audit log | CTO | No | No | Own tenant admin |
| Edit policies / risk register | CTO | No | No | No |

## Rules

- No shared accounts. Every person uses their own named identity.
- Google Cloud access uses Google Workspace SSO with MFA enforced.
- GitHub organization requires 2FA and branch protection on `main`.
- Production database access uses a break-glass Neon role. The CTO asks
  the CEO in writing, opens a ticket with purpose and time limit, and
  rotates the password after use. Use `tools/backup-drill.mjs` style
  read-only queries when possible.
- Code changes deploy only through CI-built images from tagged commits.
  No direct push to production. Emergency changes: deploy, then record in
  the change log within 1 business day.
- Segregation: the person who writes a change does not approve their own
  production release when a second person is available; until then, the
  CEO reviews the change list for tag releases.
- Xen Admin staff: least privilege roles, MFA required, activity in its
  hash-chained audit log.

## Break-glass log

| Date | Person | Reason | Approved by | Duration | Secrets rotated |
| --- | --- | --- | --- | --- | --- |
| (empty) |  |  |  |  |  |
