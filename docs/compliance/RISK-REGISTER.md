# Xeem Risk Register

Version: 1.0-draft. Owner: CTO. Review: quarterly (next review 2027-03-31).
Scoring: Likelihood (1–5) x Impact (1–5). Treatment: mitigate, accept,
transfer, avoid.

| ID | Risk | L | I | Score | Treatment | Owner | Status / plan |
| --- | --- | --- | --- | --- | --- | --- | --- |
| R1 | Tenant data leak through missing isolation check | 3 | 5 | 15 | Mitigate | CTO | RLS + route gate tests; add DB cross-tenant fuzz (1.7/7.2) |
| R2 | Session token stolen via XSS | 2 | 5 | 10 | Mitigate | CTO | httpOnly cookies + CSRF + CSP done; pen test (1.11) pending |
| R3 | OIDC stub accepts forged SSO token | 3 | 4 | 12 | Mitigate | CTO | Replace with real OIDC PKCE (1.1) before enabling SSO |
| R4 | Auth brute force / credential stuffing | 3 | 4 | 12 | Mitigate | CTO | Redis limits + MFA for privileged roles; monitor spikes (2.5) |
| R5 | Vendor outage (Neon, LLM, R2) | 3 | 4 | 12 | Mitigate | CTO | Backups, restore drill, provider timeout handling (3.1, 3.10) |
| R6 | Payment error / duplicate payroll | 2 | 5 | 10 | Mitigate | CTO | Golden tests, approval flow, idempotent jobs (3.7) |
| R7 | Secret leak in git or logs | 2 | 5 | 10 | Mitigate | CTO | gitleaks blocking, Secret Manager, path-only logs |
| R8 | Insecure dependency / supply chain | 3 | 4 | 12 | Mitigate | CTO | govulncheck, npm audit blocking; add SBOM and image signing |
| R9 | No restore drill evidence | 4 | 4 | 16 | Mitigate | CTO | Schedule first Neon PITR drill (3.1) |
| R10 | Fraud risk: fake vendor / changed bank details | 2 | 4 | 8 | Mitigate | CTO | Bank-change approval flow exists; monitor + training |
| R11 | Compliance audit not started | 3 | 3 | 9 | Accept (D5) | CEO | Deferred until builds complete; policy docs drafted |
| R12 | Unclear data residency for Africa/UK customers | 3 | 3 | 9 | Mitigate | CTO | EU primary; add US + DR region (Phase 3); legal memo (4.11) |
| R13 | LLM cost overrun per tenant | 3 | 3 | 9 | Mitigate | CTO | Langfuse tracing added; add budget caps (2.2) |
| R14 | Mobile token storage / app tampering | 2 | 3 | 6 | Mitigate | CTO | Android review + release pipeline (6.8) |

## Method notes

- Residual risk is accepted by the CEO for score <= 9 and by the CEO + CTO
  for score > 9.
- Each row links to evidence in `docs/engineering/PRODUCTION-TODO.md`.
