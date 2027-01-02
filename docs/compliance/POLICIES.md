# Xeem Policy Set

Version: 1.0-draft. Effective date: on owner signature.
Owner: CTO (policy owner), with the CEO/founder as approver.
Review: yearly, or after any major incident or architecture change.
Acceptance record: owner signs the table at the end of this file.

## 1. Information Security Policy

- Xeem protects customer data with a risk-based program covering
  confidentiality, integrity, and availability.
- Scope: API (`apps/api`), agent (`apps/agent`), web (`apps/web`), admin
  (`apps/admin`, "Xen Admin"), Android (`apps/android`), and cloud
  infrastructure (`infra/`).
- Security roles: CTO owns the program; every engineer owns security in
  their changes; all staff must report suspected incidents within 1 hour.
- Exceptions must be written, time-boxed, and approved by the CTO.
- Violations are handled under the acceptable use policy.

## 2. Access Control Policy

- Least privilege: no shared accounts; production access is named.
- Production cloud access uses Google Cloud IAM with SSO and MFA. GitHub
  organization access requires 2FA. Database admin access is break-glass
  only and logged.
- Tenant data isolation is enforced by Postgres row-level security (RLS),
  forced on every tenant table; tenant ID comes only from the verified
  session, never from a request header.
- Application roles use the permission matrix in `apps/api`. Privileged
  roles (owner, admin, payroll_admin, security_admin) require MFA
  (`XEEM_MFA_REQUIRED_FOR_PRIVILEGED=true` in production).
- Access reviews run quarterly (item 4.5). Leavers lose access within
  24 hours; joiners get access only after approval.
- Sessions: httpOnly, Secure, SameSite=Lax cookies; 15-minute access,
  7-day rotating refresh with reuse detection; password change and
  "sign out everywhere" revoke all sessions.
- API keys are hashed at rest, scoped (read/write/admin), and revocable.

## 3. Change Management Policy

- All changes go through a pull request and required CI checks (vet,
  govulncheck, tests, gitleaks, npm audit, web/agent builds, capability
  gates) on protected `main`.
- Production deploys use tagged images built by CI; no direct push to prod.
- Database migrations are forward-only, backward-compatible
  (expand/contract), and reviewed for lock-heavy DDL.
- Emergency changes are allowed to restore service, then recorded in the
  change log within 1 business day.
- Rollback uses the previous image tag; migrations have a written rollback
  plan per change.

## 4. Incident Response Policy

- Severity: SEV1 customer data breach or full outage; SEV2 major feature
  down or partial data issue; SEV3 degraded or minor; SEV4 internal only.
- On-call engineer acknowledges SEV1/SEV2 within 15 minutes, opens an
  incident channel, and informs the CTO.
- Breach notification: regulator within 72 hours where GDPR/UK GDPR
  applies; affected customers without undue delay.
- Post-incident review within 5 business days with actions and owners.
- Runbooks: deploy, rollback, restore, incident, tenant suspension,
  offboarding, key rotation, data breach (in `docs/engineering/RUNBOOK.md`
  and `docs/engineering/SECRETS.md`).

## 5. Vendor Management Policy

- Every subprocessor is listed in `VENDOR-REGISTER.md` with purpose,
  criticality, data categories, DPA status, and security report status.
- Critical vendors must have a DPA and a current SOC 2 or ISO 27001 report
  (or completed security questionnaire) before production use.
- Vendor reviews happen yearly and after any vendor incident.
- The public subprocessor list is published on the trust page.
- No customer data goes to a vendor outside the approved register.

## 6. Acceptable Use Policy

- Company systems are for business use; incidental personal use is allowed
  if lawful and not harmful.
- Never share credentials, store secrets in code, or use production data in
  development.
- Customer data is confidential: no copying to personal devices or
  unapproved tools, no use in public AI services outside contracted
  providers with data-processing terms.
- Report lost devices or suspected compromise within 1 hour.

## 7. Backup and Disaster Recovery Policy

- Neon Postgres point-in-time recovery is enabled; daily snapshots are
  retained per plan. RPO target: 15 minutes. RTO target: 4 hours for v1.
- A restore drill runs monthly: restore to a fresh database, verify row
  counts and checksums, record timing.
- Cloudflare R2 stores files with versioning; object lifecycle rules match
  the retention policy.
- Infrastructure is defined in Terraform and can be recreated in a new
  region; DR region (US + secondary EU) is added in Phase 3.

## 8. Data Retention and Deletion Policy

- Customer data is kept while the account is active and for the period in
  the customer contract / tax law (commonly 6–7 years for financial
  records in target markets).
- Audit logs are kept at least 12 months. Application logs are hot for 90
  days and archived for 1 year.
- Tenant deletion is a soft delete first; hard deletion follows the
  signed retention schedule, including backups.
- Data export is available to tenant admins (`GET /v1/tenant/export`).

## 9. Encryption Policy

- Data in transit: TLS 1.2+ everywhere (HSTS on web and API).
- Data at rest: database encryption by Neon; R2 server-side encryption;
  secret manager encryption for secrets.
- Passwords: Argon2id. Session, refresh, reset, invitation, and API tokens
  are stored only as hashes. TOTP secrets and recovery codes are protected.

## 10. Secure SDLC Policy

- Security requirements are part of design; new features get a threat
  review for auth, tenant isolation, uploads, and payments.
- Code review is required on every pull request. Automated gates:
  `go vet`, `govulncheck`, `gitleaks`, `npm audit --audit-level=high`,
  unit/golden tests, route authz matrix, capability gates.
- Dependencies are pinned and updated; high vulnerabilities block release.
- Secrets never enter git; local `.env` is gitignored; production uses
  Secret Manager.
- External penetration test before first enterprise sale and yearly after.

## 11. HR Security Policy

- Background checks where lawful and permitted by role.
- Security and privacy awareness training at onboarding and yearly.
- Confidentiality agreements for all staff and contractors.
- Disciplinary process for policy violations; offboarding checklist
  revokes all access on the last day.

## Owner acceptance

| Document | Owner | Date | Version |
| --- | --- | --- | --- |
| Xeem Policy Set v1.0-draft | (pending signature) | (pending) | 1.0-draft |
