# Unchecked Items (2026-12-15)

Items not verified or not completed this pass. Each needs a follow-up.

## Database and migrations
- Apply migration `0111_agent_recurring_jobs.sql` on a DB whose schema tracks tenants. Neon lacks the `tenants` table and `schema_migrations` has one empty row. Either fix Neon schema tracking or run on a fresh migration-based DB. Verify `agent_recurring_jobs` table exists with RLS after.
- Neon schema differs from canonical (`organizations` vs `tenants`). Reconcile or document.

## Builds and runtime
- Run the launch audit binary where memory is sufficient (CI). Local machine has ~600MB free and OOMs at compile. Record result.
- Verify the Android build on a machine with enough memory.
- Test live agent/LLM paths once a key exists (`ANTHROPIC_API_KEY` or OpenAI-compatible). Endpoint shape needs a real-key check (Anthropic native API differs).

## Owner items (not code)
- Android signing keys.
- Accountant sign-off on payroll numbers.
- Pen test.
- Backup/restore drill (Neon PITR) timed.
- Smoke suite on production.
- Env keys: Resend sender, Trigger.dev project, production DB URLs.

## Decisions still needed (owner)
- Read access to pay runs: managers only, or masked for plain members.
- Agent writability of payroll entities: human-only vs propose-only.
- Invoice send: same call (send flag) vs separate draft-then-send.
- Detector cadence for payroll/accounting findings.
- Accounting period creation: auto-create on setup vs admin creates.
- Payment file scheme default: pack default + prompt vs explicit setup.
- Tax-filing scope post-launch (actual submission to tax offices) — deferred by owner decision.
- Tax authority auto-registration/de-registration scope (Deel) — post-launch.
- Same-day/next-day pay (Gusto) — post-launch.
- EOR legal entities (Deel/Remote) — deferred.
- Guided benefits enrollment shop (bswift/Businessolver) — deferred.
- Live bank feeds (Xero) — deferred.

## Deeper platform-parity features not yet implemented
- Guided benefits enrollment shop.
- Country-specific field packs for 100+ countries (start Gambia, US, UK).
- Dynamic benefit eligibility groups.
- Life event processing for benefits.
- Period close sub-locks (A/P, A/R, payroll) before full close.
- FX revaluation as a period-close checklist task.
- Auto-run payroll option (Gusto AutoPilot) with human confirmation.
- Custom report builder with saved filters.
- Country tax rule defaulting by country for accounting (Workday transaction tax rules).
- Multi-book accounting if needed for statutory reporting.
- Bulk holiday auto-update of observance dates each year; country tags for filtering.
- Privacy sets for custom fields.
- Tax authority auto-registration/de-registration.
- Same-day/next-day pay.
- EOR legal entities.
- Live bank feeds.

## Checks not run
- No runtime or end-to-end tests run (per instruction). Unit tests for changed Go logic not run. Verify with `go test ./internal/app/` and `go test ./internal/httpapi/` after review.
- Web UI not visually reviewed (MoneyInput, filing label change).
- Cross-tenant scoping on join tables not verified.

## Known risks in this pass
- Bulk `RequireRole(manager)` inserted into every POST/PUT/PATCH/DELETE handler in `acct()`. Some of those endpoints may be intended for broader roles; review before release.
- `PermitInput` status now derived from expiry date; existing clients sending `status` will have it ignored (unknown field, no error).
- `ConfirmationInput` status removed; clients relying on `status: "paid"` with `paid_cents: 0` now get full payment automatically.
- `CreateEmployeeInput.Status` removed; clients sending it are ignored.
- `AddTimeEntry` no longer accepts status from the route; defaults to approved.
- Detector cadence changed: non-urgent findings now daily instead of hourly.