# Contributing

## Layout
- `apps/api` — Go backend (HR, payroll, accounting, audit).
- `apps/web` — Next.js user app.
- `apps/admin` — Next.js admin app.
- `apps/agent` — agent service.
- `apps/android` — Android client.
- `tools/` — dev and CI scripts.
- `artifacts/` — generated reports and logs (gitignored).
- `docs/` — documentation.

## Setup
- Go 1.27, Node 22.
- Postgres 16 for API tests.
- Copy `.env.example` to `.env` and fill values.

## Common commands
- `npm run build:api` — build Go.
- `npm run build:web` / `npm run build:admin` — build frontends.
- `npm run test:api` — Go tests.
- `npm run test:platform` — run all 8 test platform steps.
- `npm run check:capabilities` — capability gate.
- `npm run migrate` — run DB migrations.

## Migrations
- Add files in `apps/api/internal/migrations/` with the next number.
- Never edit an applied migration; add a new one.

## Generated tests
- `npm run gen:tests` regenerates `apps/api/internal/generated_tests/`.
- Regenerate after adding capabilities.

## Artifacts
- Generated files go in `artifacts/` (gitignored). Do not commit them.
