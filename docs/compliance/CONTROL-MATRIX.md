# Xeem Control Matrix (SOC 2 TSC mapping)

Version: 1.0-draft. Owner: CTO.
Legend: DONE = implemented and unit/CI tested; PARTIAL = code done, live
proof or external process needed; OPEN = not done.

| Control | TSC | Description | Evidence source | Status |
| --- | --- | --- | --- | --- |
| C-01 | CC1 | Security policies owned and reviewed yearly | `docs/compliance/POLICIES.md` | DRAFT (needs owner sign) |
| C-02 | CC1 | Risk assessment yearly + per change | `RISK-REGISTER.md` | DRAFT |
| C-03 | CC2 | Security awareness training | HR process | OPEN |
| C-04 | CC3 | Threat model and risk mitigation | `THREAT-MODEL.md` | DRAFT |
| C-05 | CC4 | Monitoring of controls | Phase 4.9 compliance tool | OPEN (deferred D5) |
| C-06 | CC5 | Control deficiencies tracked | Risk register | DRAFT |
| C-07 | CC6.A1 | Logical access provisioning / removal | Access review (4.5) | OPEN |
| C-08 | CC6.1 | Least privilege roles + granular permissions | `apps/api` permission matrix, route tests | PARTIAL (fuzz 1.7 pending) |
| C-09 | CC6.1 | MFA for privileged roles in production | `config.MFARequiredForPrivileged`, `isPrivilegedRole` | DONE (unit); live proof pending |
| C-10 | CC6.1 | Tenant isolation with forced RLS | migrations, `db.WithTenant`, route gate test | DONE (unit); DB fuzz pending |
| C-11 | CC6.2 | Unique user IDs, no shared accounts | schema, IAM policy | PARTIAL |
| C-12 | CC6.3 | Session revocation, rotation, reuse detection | `app.Refresh`, `RevokeAllSessions`, `ChangePassword` | DONE (code); live test pending |
| C-13 | CC6.6 | HTTP hardening: CSP, HSTS, CORS, body limits | `main.go`, `next.config.ts`, tests | DONE (unit) |
| C-14 | CC6.6 | Rate limiting across replicas | `internal/ratelimit` + Upstash, config requires in prod | DONE (unit); staging 2-replica test pending |
| C-15 | CC6.6 | Internal endpoint authentication | `requireInternalSecret`, `main_test.go` | DONE (tests pass) |
| C-16 | CC6.7 | Encryption in transit | Cloud Run TLS, HSTS, DB SSL | PARTIAL (needs deploy proof) |
| C-17 | CC6.7 | Encryption at rest | Neon, R2, Secret Manager | PARTIAL (vendor docs) |
| C-18 | CC6.8 | Malware protection for uploads | 3.9 virus scan | OPEN |
| C-19 | CC7.1 | Vulnerability scans | govulncheck, npm audit blocking, gitleaks | DONE (CI config) |
| C-20 | CC7.2 | Error tracking and alerting | Sentry code (API/agent/web), 2.5 alerts | PARTIAL (code done, keys needed) |
| C-21 | CC7.3 | Incident response plan and drills | `POLICIES.md` §4, runbooks | PARTIAL (drill pending) |
| C-22 | CC7.4 | Post-incident reviews | Template in runbook | OPEN |
| C-23 | CC8.1 | Change management via PR + CI + protected main | `.github/workflows/ci.yml` | PARTIAL (branch protection needs setup) |
| C-24 | CC8.1 | Separate dev/staging/prod environments | Phase 5.1 | OPEN |
| C-25 | CC8.1 | Migration safety | forward-only + lint script | PARTIAL |
| C-26 | A1.1 | Capacity planning and load tests | `tests/load` k6 scripts | OPEN (scripts drafted, runs pending) |
| C-27 | A1.2 | Backup and restore drills | `RUNBOOK.md`, monthly drill | OPEN (drill pending) |
| C-28 | A1.3 | Failure handling and DR | graceful shutdown, timeouts, chaos drills | PARTIAL |
| C-29 | C1.1 | Data classification and handling | `POLICIES.md` §6, §8 | DRAFT |
| C-30 | C1.2 | Data retention and disposal | `POLICIES.md` §8, tenant delete flow | PARTIAL |
| C-31 | P1–P8 | Privacy notice, DPA, subprocessors, DSAR | legal pages + `VENDOR-REGISTER.md` | PARTIAL |
| C-32 | CC6.1 | Audit logging with tamper evidence | hash-chain migrations 0085, audit log export | PARTIAL |
| C-33 | CC7.2 | LLM observability and cost tracking | Langfuse code in agent (`observability.ts`) | PARTIAL (keys needed) |
| C-34 | CC6.1 | Secrets management and rotation | `SECRETS.md`, Secret Manager, prod fail-closed config | PARTIAL (rotation drill pending) |
| C-35 | CC6.6 | Penetration test yearly | 1.11 | OPEN |
