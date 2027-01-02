# Xeem Runbook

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
3. Create Trigger.dev project. Set `TRIGGER_SECRET_KEY`. Set
   `XEEM_INTERNAL_SECRET` (32+ chars, required in production). Point its jobs
   at `POST /internal/outbox/process` with header
   `X-Xeem-Internal-Secret: <XEEM_INTERNAL_SECRET>`. The endpoint returns 503
   when the secret is not set, and 401 when the header is wrong.
   Production secrets live in Secret Manager; see `docs/engineering/SECRETS.md`.
4. Build containers from the repo root (GitHub Actions or local):
   `docker build -f apps/api/Dockerfile -t xeem-api .`
   `docker build -f apps/agent/Dockerfile -t xeem-agent .`
   `docker build -f apps/web/Dockerfile --build-arg NEXT_PUBLIC_API_URL=... -t xeem-web .`
   `docker build -f apps/admin/Dockerfile --build-arg NEXT_PUBLIC_ADMIN_API_URL=... -t xeem-admin .`
5. Deploy with Terraform in `infra/envs/prod` (Cloud Run, EU region) after
   pushing images to Artifact Registry. See `infra/README.md`.
   Set in Secret Manager before the first deploy: `DATABASE_URL`, `JWT_SECRET`,
   `XEEM_INTERNAL_SECRET`, `UPSTASH_REDIS_REST_URL`, `UPSTASH_REDIS_REST_TOKEN`,
   `RESEND_API_KEY`, `TRIGGER_SECRET_KEY`, `SENTRY_DSN`, AI provider keys,
   R2 keys, `SENTRY_DSN_AGENT`, `LANGFUSE_PUBLIC_KEY`, `LANGFUSE_SECRET_KEY`.
   For Google sign-in also set `XEEM_OIDC_ISSUER`, `XEEM_OIDC_CLIENT_ID`,
   `XEEM_OIDC_CLIENT_SECRET`, `XEEM_OIDC_REDIRECT_URL` and set
   `NEXT_PUBLIC_GOOGLE_LOGIN=1` at web build time.
6. Run `npm run migrate` against Neon once (separate job, direct URL).
7. Launch checklist: signup → install pack → employee → term → pay run →
   calculate → approve → post (journal balanced) → payslip queued →
   invoice → payment → trial balance balanced.
8. Backups: Neon PITR on. Drill a restore once and time it (steps below).
9. Rollback: redeploy previous image tag with Terraform (`image_tag` variable);
   migrations are forward-fix only with a written rollback plan.

### Production config rules (fail closed)

`ENV=production` refuses to start when `JWT_SECRET` or `XEEM_INTERNAL_SECRET`
is shorter than 32 chars, when `UPSTASH_REDIS_REST_URL` /
`UPSTASH_REDIS_REST_TOKEN` are missing, or when `APP_URL` /
`CORS_ALLOWED_ORIGINS` contain `*`, `localhost`, or `127.0.0.1`.

### Sessions and cookies

The API sets httpOnly `xeem_token` (15 min) and `xeem_refresh` (7 days, path
`/v1/auth`) cookies plus a readable `xeem_csrf` cookie. Browser writes carry
`X-CSRF-Token`. Bearer-token clients (mobile, scripts) are unchanged. Web and
API must share the same site (e.g. `app.example.com` and `api.example.com`).

### Company pause, close, restore

1. An owner can pause or close the company in Settings > Company, or call
   `POST /v1/tenant/suspend` and `DELETE /v1/tenant` (step-up MFA, owner only).
2. A paused or closed company keeps every row. Sign-in and all company routes
   stop at once. The person lands on `/restore`.
3. `POST /v1/organizations/{id}/restore` (owner of that company) opens it
   again for 30 days after closing (`deleted_at` + 30 days).
4. After 30 days the company is out of the self-serve window. Support must run
   a full export (item 4.7) before any purge, and record the request.
5. Purge is two-person and not automated. The daily retention run reports
   `tenants_due_for_purge`. Confirm the export first. Then a company owner
   requests the purge (`POST /v1/organizations/{id}/purge` with
   `confirm: "PURGE"` and a reason) and a different owner approves
   (`POST /v1/organizations/{id}/purge/{req}/approve`). The tenant row is
   hard-deleted, and one row stays in `tenant_purge_log`.

**Large tables and indexes.** Migrations run in one transaction, so new
migrations do not use plain `CREATE INDEX`. Two indexes were left out on
purpose: `tenants_status_idx`, `tenants_deleted_at_idx` (0097) and
`invoices_held_idx`, `bills_held_idx` (0098). When those tables are large, a
DBA adds them one at a time, outside a transaction:
`create index concurrently if not exists ...` then `analyze <table>;`.

### Restore drill (item 3.1)

1. Pick a Neon branch or PITR timestamp. Restore into a new branch/database.
2. Point a temporary API instance at the restored URL.
3. Verify: `schema_migrations` count, row counts for `tenants`, `users`,
   `employees`, `journal_lines`; trial balance for one tenant ties.
4. Record restore time and data-loss window (RTO/RPO) in
   `docs/engineering/drills/`.

### Rollback drill (item 3.2)

1. Deploy tag N to staging; run the launch checklist.
2. Deploy tag N+1; confirm the checklist still passes.
3. Roll back to tag N with the previous image tag; confirm the checklist.
4. Record timings.

### Deploy and release (items 3.2, 5.6)

1. Merge to main after CI is green. Build images tagged with the release tag
   (for example `v1.0.0`).
2. Run `npm run migrate` from a separate job with `DATABASE_URL_UNPOOLED`.
3. Apply Terraform in `infra/envs/prod` with the new image tag.
4. Watch `/healthz`, `/readyz`, error rate and the smoke flow for 15 minutes.
5. Record the tag and changes in `CHANGELOG.md`. Full policy: `RELEASE.md`.

### Backup verification (items 3.1, 3.10)

1. Neon PITR is on and retains at least 7 days.
2. Each month run `node tools/backup-drill.mjs` against a fresh Neon branch
   with `SOURCE_DATABASE_URL` and `TARGET_DATABASE_URL` set.
3. Check the report in `docs/engineering/drills/`: row counts match for the
   12 tables and the restore time is within the RTO in `RELIABILITY.md`.
4. Delete the drill branch after you record the result.

### Tenant offboarding (item 4.7)

1. The owner exports company data (`GET /v1/export` JSON or the Settings
   export button) and saves it.
2. If the company should stop at once, the owner pauses it. To end it, the
   owner closes it (`DELETE /v1/tenant`). The restore window is 30 days.
3. After 30 days, follow the two-person purge steps above.
4. Data subject requests follow `docs/legal/DSR-PROCEDURE.md`.

### Key rotation

See `docs/engineering/SECRETS.md`. Rotate `JWT_SECRET`, `XEEM_FIELD_KEY`,
`XEEM_INTERNAL_SECRET`, database passwords, API provider keys, R2 keys and
signing secrets on the schedule in that file. Record each drill in the file.

### Incident quick steps (item 2.8)

1. Acknowledge alert; open incident channel; assign severity (see
   `docs/compliance/POLICIES.md` §4).
2. Contain: use tenant suspend (`/v1/tenant/suspend`) or disable a feature
   flag; rotate keys per `SECRETS.md` if leaked.
3. Communicate: status page and affected customers.
4. Recover: rollback image or restore backup.
5. Post-incident review within 5 business days.

## Money rules

- All amounts are integer cents. No float stores money.
- Payroll math lives in `internal/money` + pack rules. Tests are golden cases.
- The LLM proposes tool calls. Go validates and calculates. Policy gates writes.

## Capability audit

Run `node tools/capability-audit.mjs` to classify, score, and build the gap
register, dashboard, and roadmap. Gate: `node tools/capability-audit-gate.mjs`.
See `docs/engineering/CAPABILITY_RUNBOOK.md`.

## Keys deferred

Building and testing use local Postgres and the outbox. No external key is
required until the Phase G production gate above.
