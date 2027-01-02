# Xeem Reliability, Backups, and Drills (Phase 3 docs)

Version: 1.0-draft, 2026-12-26. Owner: CTO.

## Backup and restore (3.1)

- Database: Neon Postgres with point-in-time recovery (PITR). Target RPO:
  15 minutes. Target RTO: 4 hours for v1 (first drill decides the real
  number).
- Files: Cloudflare R2 bucket with versioning on. Lost objects are restored
  from the previous version within the object retention window.
- Drill tool: `tools/backup-drill.mjs`.
  1. Open a Neon branch from a chosen timestamp (PITR).
  2. Create an empty target database or branch.
  3. Run:
     `SOURCE_DATABASE_URL=<branch> TARGET_DATABASE_URL=<empty> node tools/backup-drill.mjs`
  4. It dumps, restores, compares row counts for 12 key tables, writes
     `docs/engineering/drills/restore-drill-YYYY-MM-DD.json`, and prints
     timing.
  5. Also run the launch checklist for one tenant on the restored copy.
  6. Delete the dump file in `artifacts/` after the drill.
- Monthly: repeat the drill and keep the JSON record. Any mismatch fails
  the drill.
- Cleanup: `tools/backup-drill.mjs` needs `pg_dump`, `pg_restore`, `psql`.

## Deploy and rollback drill (3.2)

1. Build and push image tag `A` to Artifact Registry.
2. Apply Terraform with `image_tag = A`; run `tools/synthetic-check.mjs`
   and the launch checklist on staging.
3. Build and push `B`; apply; run the checks again.
4. Roll back: apply Terraform with `image_tag = A`; run the checks.
5. Record both timings in `docs/engineering/drills/deploy-rollback-*.md`.

Database migrations are forward-only. Each risky migration gets a written
rollback plan (usually a compensating forward migration) in the PR.

## Migration safety (3.3)

- `tools/migration-lint.mjs` runs in CI and blocks unsafe DDL in new
  migrations: `CREATE INDEX` without `CONCURRENTLY`, `ADD COLUMN NOT NULL`
  without `DEFAULT`, `ALTER COLUMN TYPE`, `DROP`, `RENAME`, `TRUNCATE`,
  `LOCK TABLE`.
- Use expand/contract: add nullable column/index, deploy code, backfill,
  then contract in a later release.
- Legacy 54 migrations are grandfathered in
  `tools/migration-lint-baseline.json`. Do not add new files there.
- OPEN: timed migration run on a production-sized clone.

## Database scale settings (3.5)

Read from env by `db.New` (defaults in brackets, hard caps applied):

| Setting | Default | Cap | Purpose |
| --- | --- | --- | --- |
| `DB_MAX_CONNS` | 10 | 1–100 | Pool size per API replica |
| `DB_STATEMENT_TIMEOUT_MS` | 15000 | 0.1–600s | Per-session statement cap |
| `DB_LOCK_TIMEOUT_MS` | 5000 | 0.1–60s | Lock wait cap |
| `DB_IDLE_IN_TX_TIMEOUT_MS` | 30000 | 1–600s | Idle transaction cap |

All three timeouts are set as Postgres session parameters on every
connection, so a stuck query, lock, or transaction is cancelled by the
database. Tests: `apps/api/internal/db/db_test.go`.
Open: indexes review, partition/archival for `audit_log`, `agent_runs`,
`outbox`, `messages`, read replica, Neon pooler sizing.

## File storage (3.9)

- Production requires R2: the agent refuses to start and refuses writes
  when `ENV=production` and R2 keys are missing (`uploads.ts`,
  `storage.ts`).
- Keys are tenant-scoped: `<tenant_id>/<user_id>/<file_id>/<safe_name>`.
- Upload checks (`validateUpload`): size 1 byte–25 MB, allow-list of
  document/image/Office/ZIP MIME types, block-list of executable/script/
  HTML/SVG extensions, EICAR virus test string rejected.
- Files are private. The agent reads them server-side; no public URLs.
- OPEN: signed short-lived download URLs, real antivirus scanning service
  (ClamAV or cloud scanning), retention/delete sweep.

## Load and capacity (3.4)

- Scripts: `tests/load/k6/api.js`; plan in `tests/load/README.md`.
- Capacity budget table: to be filled after the first load run on staging.
- OPEN: full run and report; soak test; 100k-tenant data shape test.

## Chaos and DR drills (3.10)

Checklist to run on staging, one dependency at a time:

| Drill | Action | Expected behaviour |
| --- | --- | --- |
| DB down | Stop Neon branch or block port | `/readyz` 503, API returns 5xx with generic error, Sentry event, alert fires, no crash loop |
| Redis down | Use wrong Upstash token | Rate limiter logs warning and allows traffic (fail open); auth still limited by edge if configured |
| AI provider timeout | Set bad provider key or block egress | Agent replies with plain error, no writes happen, Sentry event |
| R2 down | Use wrong R2 keys | Upload fails with plain error, no local disk fallback in prod |
| Worker crash | Kill agent process | Cloud Run restarts it; chats resume; outbox worker resumes on restart |
| Graceful shutdown | Send SIGTERM under load | In-flight requests finish within 15s; new requests go to other replicas |

Record each drill in `docs/engineering/drills/`.

## Dedicated tenant path (3.11)

For a customer that needs its own database or region:

1. Tenant rows live behind `tenant_id` in every table and RLS. A dedicated
   database is a schema-compatible copy.
2. Export the tenant with `GET /v1/tenant/export` (or a direct SQL dump
   filtered by `tenant_id` across tables with RLS set to that tenant).
3. Load into the dedicated database (same migrations), set the API
   `DATABASE_URL` for a dedicated API deployment in the chosen region.
4. Route the tenant's API host (for example `acme.api.xeem.example`) to the
   dedicated service via a gateway or separate domain. The web app sets
   `NEXT_PUBLIC_API_URL` per customer deployment or a tenant-to-URL map.
5. Keep the shared database as system of record? No: cut over with a short
   write freeze, verify row counts with `tools/backup-drill.mjs` logic, then
   move the tenant.
Open: implement routing map and test on staging.

## Observability of SLIs

See `docs/engineering/SLO.md` and `docs/engineering/OBSERVABILITY.md`.
