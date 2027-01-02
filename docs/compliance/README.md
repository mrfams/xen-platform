# Xeem compliance pack (Phase 4, in-repo)

Status: DRAFTS for owner review and signature. Do not treat as audited.
Compliance tooling (Vanta/Drata) and the external auditor are deferred by
owner decision D5 until build phases are complete. These files record the
controls, owners, and evidence sources now so the SOC 2 Type I audit can
start quickly later.

Scope (D1): Security, Availability, Confidentiality.
Trust Services Criteria: CC1–CC9 + A1 + C1.

Files:
- `POLICIES.md` — information security, access control, change management,
  incident response, vendor management, acceptable use, backup/DR, data
  retention, encryption, secure SDLC, HR security.
- `THREAT-MODEL.md` — STRIDE threat model (item 1.12).
- `RISK-REGISTER.md` — risk assessment and treatment.
- `VENDOR-REGISTER.md` — subprocessor register.
- `CONTROL-MATRIX.md` — controls mapped to TSC criteria and evidence.

Owner actions still open:
1. Review and sign each policy (name + date) in `POLICIES.md`.
2. Fill in vendor DPA/security-report dates in `VENDOR-REGISTER.md`.
3. Run first quarterly access review (item 4.5).
4. Connect compliance tool and auditor after build phases (item 4.9).
