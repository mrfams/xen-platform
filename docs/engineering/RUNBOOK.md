# Flow Runbook

## Local (no keys)

1. Start local Postgres on 127.0.0.1:5433 (see README).
2. `cp .env.example .env`, set `DATABASE_URL`.
3. `npm install && npm run migrate`
4. `npm run dev:api`, the agent service (`cd apps/agent && npm
   install && npm run build && node dist/server.js`, port 8199),
   and `npm run dev:web`
5. Sign up, install US pack, add employees, run payroll.

Health checks: Go `GET /healthz` on port 8080. Agent
`GET /healthz` on port 8199. Agent setup: `GET /v1/agent/config`.

## Production (Phase G gate)

1. Create Neon project. Set `DATABASE_URL` (pooled) and
   `DATABASE_URL_UNPOOLED` (direct) in the host env. Never in git.
2. Verify Resend domain (SPF/DKIM). Set `RESEND_API_KEY`, `EMAIL_FROM`.
3. Create Trigger.dev project. Set `TRIGGER_SECRET_KEY`. Point its jobs at
   `POST /internal/outbox/process` with the shared-secret header.
4. Start the three programs as normal programs (no Docker):
   Go API (`go build -o flow-api ./cmd/api`, then `./flow-api`),
   agent service (`cd apps/agent && npm run build && node
   dist/server.js`), web app (`cd apps/web && npm run build &&
   npm start`). Set `NEXT_PUBLIC_API_URL` and
   `NEXT_PUBLIC_AGENT_URL` before the web build. Full steps:
   `docs/LAUNCH.md`.
5. Run `npm run migrate` against Neon once.
6. Launch checklist: signup → install pack → employee → term → pay run →
   calculate → approve → post (journal balanced) → payslip queued →
   invoice → payment → trial balance balanced.
7. Backups: Neon PITR on. Drill a restore once and time it.
8. Rollback: redeploy previous API image; migrations are forward-fix only.

## Money rules

- All amounts are integer cents. No float stores money.
- Payroll math lives in `internal/money` + pack rules. Tests are golden cases.
- The LLM proposes tool calls. Go validates and calculates. Policy gates writes.

## Keys deferred

Building and testing use local Postgres and the outbox. No external key is
required until the Phase G production gate above.
