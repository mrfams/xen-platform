## What changed

Describe the change in one or two plain sentences.

## Why

Link the issue or plan item (for example `PRODUCTION-TODO.md` item 1.4).

## Risk and rollback

- Risk: low / medium / high
- Rollback: revert commit / previous image tag / feature flag name
- Migrations: none, or describe expand/contract safety (`node tools/migration-lint.mjs`)

## Security checklist

- [ ] No secrets, tokens, or personal data in code, logs, or tests
- [ ] Auth and tenant isolation checked for new routes (tenant from session only)
- [ ] Input validation and size limits on new endpoints
- [ ] Dependencies checked (`npm audit`, `govulncheck` pass in CI)

## Tests

- [ ] New or changed logic has a test
- [ ] CI checks pass
- [ ] Docs updated (RUNBOOK / PRODUCTION-TODO / compliance docs if relevant)

## Screenshots (if UI changed)

Add before/after images or write "not viewed".
