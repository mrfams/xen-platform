# Xeem Customer Trust Package (item 4.10)

Version: 1.0-draft, 2026-12-26. Owner: CTO.

## What we share with customers (under NDA where needed)

- Public security page (`/security`), subprocessors page, privacy policy,
  terms, cookie policy, SLA template (`docs/legal/`).
- Architecture summary (below) and data flow map.
- Security questionnaire answers: CAIQ-lite/SIG-lite style (below).
- Pen test summary/attestation letter: once the annual test exists
  (item 1.11).
- SOC 2 Type I report, then Type II, when available (deferred D5).
- Uptime and SLO summary (`docs/engineering/SLO.md`).
- Incident and breach notification process (`docs/engineering/ONCALL.md`).

## Architecture summary

- Browser -> Next.js web -> Go API (Cloud Run, EU region).
- API -> Neon Postgres (forced row-level security per tenant).
- API -> agent service -> LLM providers; agent writes only through API with
  the user's token and role.
- Files: Cloudflare R2, tenant-scoped keys, private.
- Secrets: Google Secret Manager. Rate limits: Upstash Redis.
- Auth: password (Argon2id) + TOTP MFA + Google/OIDC; httpOnly session
  cookies with CSRF protection; scoped, hashed API keys.

## Questionnaire answers (short form)

| Question | Answer |
| --- | --- |
| Encryption in transit / at rest | TLS 1.2+ and HSTS; Neon, R2, Secret Manager encryption at rest |
| Tenant isolation | Forced Postgres RLS; tenant ID from verified session only; service-layer permission matrix |
| SSO / MFA | Google/OIDC sign-in; TOTP MFA required for privileged roles in production; SAML/SCIM open (1.2/1.3) |
| Access control | Least privilege, named accounts, SSO to cloud with MFA, quarterly access reviews |
| Audit logging | Hash-chained audit log; request logs with request/trace ID; admin log |
| Backups | Neon PITR (15 min RPO target); monthly restore drill; R2 versioning |
| Incident response | Severity levels, on-call, 72h regulatory / prompt customer notice, post-incident reviews |
| Subprocessors | Listed publicly; DPAs before processing; yearly review |
| Vulnerability management | govulncheck, npm audit (high blocks CI), gitleaks, annual pen test (open) |
| Secure development | PR review, CI gates, forward-only migrations with lint, threat model |
| AI data use | No training on workspace data; provider DPAs; agent cannot bypass API permissions or approval |
| Data location | EU primary (Google Cloud europe-west1); US/DR region planned Phase 3 |
| Certifications | SOC 2 Type I planned (deferred by owner until builds complete); ISO 27001 with it |
| Data subject requests | Support via contact form; export endpoint for admins |
| Pen test | Scheduled (item 1.11); summary letter shared once done |
| Uptime target | 99.9% API (SLO), SLA tiers in `docs/legal/SLA.md` |

## Trust portal plan

Host a `/trust` page later with the security page, subprocessors, and a
request form for questionnaires and reports. OPEN: build trust page and
connect compliance tool (deferred D5).
