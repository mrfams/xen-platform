# Remaining Work Todo (post-HR-audit)

Date: 2026-12-15. Items agreed from the HR audit and parity plan.
Work items here are the ones still open. Each ends only when its check passes.

## Code changes (I will do)

- [ ] Apply migration `0111_agent_recurring_jobs.sql` on a DB whose schema tracks tenants. Neon lacks the `tenants` table and `schema_migrations` has one empty row, so either fix Neon schema tracking or run on a fresh migration-based DB. Verify the `agent_recurring_jobs` table exists with RLS after.
- [ ] Address HR audit control gaps in Go (business logic in Go only):
  - [ ] `CreateEmployee`: add role check (admin/owner only).
  - [ ] `CreateTerm`: add role check.
  - [ ] `SetLeaveBalance`: add guard.
  - [ ] `CreateLeave`: add guard.
  - [ ] `CreateRecognition`: add `noAgent` marker.
  - [ ] `CreateGoalFull`: add `noAgent` marker.
  - [ ] Remove `Status` from create inputs (status is system-managed).
- [ ] Run the launch audit binary where memory is sufficient (CI). Local machine has ~600MB free and OOMs at compile. Record result.
- [ ] Verify the Android build on a machine with enough memory.
- [ ] Test live agent/LLM paths once a key exists (`ANTHROPIC_API_KEY` or OpenAI-compatible). Endpoint shape needs a real-key check (Anthropic native API differs).
- [ ] Fix country-scoped rule lookup and per-worker tax profile proof (Phase 0 items, if not already proven). Gambia entity proof and multi-entity per-worker country tax stay Phase 7.

## Owner items (not code; need you)

- [ ] Android signing keys.
- [ ] Accountant sign-off on payroll numbers.
- [ ] Pen test.
- [ ] Backup/restore drill (Neon PITR) timed.
- [ ] Smoke suite on production.
- [ ] Env keys: Resend sender, Trigger.dev project, production DB URLs.

## Blockers recorded

- Local RAM ~600MB; launch audit and Android build fail to compile. Run in CI.
- `.env` is not readable; only `DATABASE_URL_UNPOOLED` is in the environment. Production keys not set.
- Neon schema differs from canonical (`organizations` vs `tenants`); migration 0111 not applied there.

## Payroll and accounting (from 2026-12-15 audit)

### Code changes (I will do)

- [ ] Add `RequireRole` to payroll write/read routes in `pay()`: create cycle (admin), create adjustment (manager), create run (manager), calculate (manager), read runs (manager or masked amounts).
- [ ] Audit accounting `acct()` routes for missing role checks; add manager/admin as appropriate.
- [ ] Decide and document agent writability for payroll entities (enrollments, garnishments, components, employments, adjustments, cycles, calendars, leave types, structure targets, approval limits, retention): either `noAgent` (human-only) or route through agent draft actions.
- [ ] Add `noAgent` to payroll admin settings: `UpsertCalendar`, `SetAttribute`, `UpsertLeaveType`, `AssignStructureToTarget`, `SetApprovalLimits`, `SetRetention`, `CreateCycle`.
- [ ] Remove user-set `Status` from `ConfirmationInput`, `PermitInput`, `PensionEnrollmentInput`, and the onboarding-steps/time-entries routes; default system-set.
- [ ] Guard `PayrollInputInput.AutoApprove` so only system sources may auto-approve; verify and document.
- [ ] Make `CreateInvoice` send flag explicit in web: separate "save draft" and "send" actions with clear labels.
- [ ] Consistent money input components (major units <-> cents) across HR, payroll, accounting.
- [ ] Require pickers (not free text) for account codes, tax codes, party IDs, PO line IDs, component codes, employee IDs in web forms.
- [ ] Run detectors daily for non-urgent findings (overdue invoice, period-close reminder); keep hourly for urgent (unbalanced journal).
- [ ] Prompt or default-create first accounting period on tenant setup.
- [ ] Set `payment_file_format` from country pack on install; prompt in setup wizard.
- [ ] Label filing surfaces clearly ("VAT return" vs "Payroll tax filing"); state "recorded locally" plainly.
- [ ] Add per-user rate limits on write endpoints (pay runs, invoices, bills, journals).
- [ ] Verify cross-tenant scoping on all join tables (party, PO, PO line, tax code).
- [ ] Fix country-scoped rule lookup and per-worker tax profile proof (Phase 0), if not already proven.

### Owner items (not code; need you)

- [ ] Decide read access to pay runs: managers only, or masked for plain members.
- [ ] Decide agent writability of payroll entities: human-only vs propose-only.
- [ ] Decide invoice send: same call (send flag) vs separate draft-then-send.
- [ ] Decide detector cadence for payroll/accounting findings.
- [ ] Decide accounting period creation: auto-create on setup vs admin creates.
- [ ] Decide payment file scheme default: pack default + prompt vs explicit setup.
- [ ] Confirm tax-filing scope post-launch (actual submission to tax offices) — deferred by owner decision.

## Platform parity gaps (from 2026-12-15 comparison)

### Code changes (I will do)

- [ ] Bulk holiday auto-update of observance dates each year (like BambooHR global holidays); keep custom holidays manual.
- [ ] Privacy sets for custom fields (Deel-style): control who sees each field by role/group.
- [ ] Country-specific field packs for more countries (Workday/SAP style): start with Gambia, US, UK; long-term 100+.
- [ ] Dynamic benefit eligibility groups (Workday): assign employees to benefit groups by criteria.
- [ ] Life event processing for benefits (Dynamics 365): hire, marriage, birth, etc.
- [ ] Period close sub-locks (NetSuite): lock A/P, A/R, payroll separately before full close.
- [ ] FX revaluation as a period-close checklist task (NetSuite).
- [ ] Auto-run payroll option (Gusto AutoPilot) with human confirmation one day before.
- [ ] Custom report builder with saved filters (NetSuite/Sage Intacct).
- [ ] Country tax rule defaulting by country for accounting (Workday transaction tax rules).
- [ ] Multi-book accounting if needed for statutory reporting (NetSuite).
- [ ] Bulk holiday auto-update and country tags for filtering (BambooHR).

### Owner items (not code; need you)

- [ ] Decide tax authority auto-registration/de-registration scope (Deel) — post-launch.
- [ ] Decide same-day/next-day pay (Gusto) — post-launch.
- [ ] Decide EOR legal entities (Deel/Remote) — deferred.
- [ ] Decide guided benefits enrollment shop (bswift/Businessolver) — deferred.
- [ ] Decide live bank feeds (Xero) — deferred.

## Exit checks

- Migration 0111 applied and table present with RLS.
- HR control-gap fixes pass `go test ./internal/app/` and `go test ./internal/httpapi/`.
- Launch audit binary runs to completion in CI with result recorded.
- Android build succeeds on a sufficient-memory machine.
</content>