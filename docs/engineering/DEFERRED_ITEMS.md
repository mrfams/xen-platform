# Deferred Items — Out of Scope and Open Gaps

Recorded for later phases. Source of truth:
- Out-of-scope items: `tools/capability-scope.json`
- Open gaps: `artifacts/gap-register.json`

## Out of scope (7 items, signed off by product)

1. Real bank payment submission (money movement) — v1 generates payment files only; the company submits to the bank.
2. Tax authority e-filing submission — v1 generates filing data/files; the company submits.
3. Live bank feed ingestion — provider key required; import formats are in scope.
4. Live email delivery without a provider key — queued in outbox; Resend key needed for live send.
5. SSO (OIDC/SAML/SCIM) — no IdP library in go.mod; Phase 6 open.
6. Inventory (tier P2) — not a launch blocker.
7. /genui-preview screen — dev-only component preview; not a production surface.

## Open gaps

None. Buyer/RFP requirements imported into `tools/buyer-requirements.json` (10 requirements). The `meta:buyer-rfp` gap is closed.

## Closed in this phase

- Generated Go test stubs (`apps/api/internal/generated_tests/`, all `t.Skip`) removed. They counted as passing evidence without testing behaviour. Real proof now rests on the evidence gates (route-gate, table-gate, screen-gate, config-gate, permission-gate, pack-rule) and the scenario suites.
- `/genui-preview` excluded from the capability catalog (out of scope) so it no longer requires test evidence.
- Capability audit: 1446 PROVEN, 7 OUT_OF_SCOPE, 0 gaps. Gate PASS.

## Notes

- Out-of-scope items are declared and recorded, not tested. They are excluded from capability audit counts.
- Revisit out-of-scope items in later phases. No code changes made for those beyond recording.
