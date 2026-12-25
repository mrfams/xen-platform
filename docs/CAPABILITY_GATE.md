# Capability Gate

The gate proves that every capability the product exposes has at least one
passing test. It is not a hand-written checklist.

## What it derives from the system

`node tools/capability-gate.mjs` builds `tools/capability-catalog.json` from
the source itself:

| Category | Source | Meaning |
|---|---|---|
| `route` | `HandleFunc("METHOD /path")` in `apps/api/internal/httpapi` | Every HTTP endpoint the API serves. |
| `permission` | `PermissionCatalog` in `apps/api/internal/app/permissions.go` | Every grantable action. |
| `table` | `create table` in `apps/api/internal/**/*.sql` | Every stored object. |
| `pack` | `apps/api/internal/pack/packs/**/*.json` | Every country pack. |
| `pack_line` | `lines[].code` in each pack | Every statutory / pay rule line. |
| `pack_account` | `accounts[]` in each pack | Every seeded account. |
| `pack_element` | `pay_elements[]` in each pack | Every pay element. |
| `config` | env keys read in `apps/api/internal/config/config.go` | Every runtime setting. |
| `screen` | `apps/web/app/**/page.tsx` | Every web screen. |

## Two levels of coverage

**1. Structure coverage.** The capability exists and has an existence or
smoke test. Only passing evidence counts:

- Go unit tests in packages reported `ok` by `go test ./...`
  (`tools/gotest.log`).
- Launch-audit checks whose line is `PASS <name>` in
  `tools/launchaudit.log`.
- Scenario check classes marked `PROVEN` in
  `tools/launchaudit-ledger.json`.

This level proves a route is registered and rejects anonymous calls, a table
exists and has RLS, a pack loads and its rule tests pass. It does NOT prove
the business behaviour. The output now says so.

**2. Real use coverage.** The capability was really used inside a passing
value check:

- `used_route`: the passing launch audit called the route through the real
  HTTP router and got a 2xx result. The audit check around that call asserted
  exact values (cents, statuses, rows).
- `used_table`: a SQL statement executed during a passing audit check read or
  wrote the table (recorded by the `db` query observer).

Evidence files: `tools/route-use-evidence.json` and
`tools/table-use-evidence.json`, written by `cmd/launchaudit` only when every
audit check passed. The gate also writes `tools/launch-readiness.json` with
`launchReady` and the full missing lists, grouped by source file for routes.

The gate exits 1 if any structure capability has no test OR any route/table is
missing from real use. It writes `tools/capability-coverage.json` with the
evidence ID for each capability and the real-use result.

## Run it

```bash
cd apps/api
GOMAXPROCS=1 GOGC=10 GOMEMLIMIT=1200MiB ../../tools/go/bin/go.exe test ./... -count=1 \
  > ../../tools/gotest.log 2>&1; echo $?
../../tools/launchaudit.exe > ../../tools/launchaudit.log 2>&1; echo $?
cd ../..
node tools/capability-gate.mjs
```

`npm run check:capabilities` runs only the gate using the latest logs.

## Adding a capability

1. Add the route, permission, table, pack line, config, or screen to the code.
2. Add a test that checks its exact behaviour and value.
3. Re-run unit tests and the launch audit, then re-run the gate. CI fails if
   the new capability has no test.

## Data-driven tests that feed the gate

These tests derive their cases from the system and write JSON evidence reports
to `tools/` only when every case passes:

| Test | Proves | Report |
|---|---|---|
| `httpapi.TestRouteGateEvidence` | Every registered route matches its method pattern, and every non-public route returns 401 without a token. | `route-gate-evidence.json` |
| `app.TestPermissionCatalogEvidence` | Every permission key is valid, unique, in the owner bundle, and role bundles are safe. | `permission-gate-evidence.json` |
| `pack.TestPackEvidence` | Every pack line passes its own test cases in the independent rule calculator; accounts and pay elements are complete and unique; line account codes exist. | `pack-rule-evidence.json` |
| `config.TestConfigEvidence` | Every runtime setting reads from the environment, applies overrides, and rejects unsafe production values. | `config-gate-evidence.json` |
| `migrations.TestSchemaEvidence` | Every migration table exists in PostgreSQL; every tenant table has forced RLS and a policy. Needs `FLOW_TEST_DATABASE_URL`. | `table-gate-evidence.json` |
| `xenadmin.TestAdminSchemaEvidence` | Every Xen Admin table exists in the `xen_admin` schema. Needs `FLOW_TEST_DATABASE_URL`. | `admin-table-gate-evidence.json` |
| `tools/screen-check.mjs` | Every web page route responds over real HTTP (2xx/3xx). | `screen-gate-evidence.json` |

## Current result (2026-12-24)

Structure coverage: all nine categories at 100%: 518 routes, 27 permissions,
631 tables, 6 packs, 31 pack lines, 96 pack accounts, 44 pay elements,
11 config settings, 38 screens. This is structure coverage, not proof.

Real use coverage from the passing launch audit (35 checks):

| Item | Covered | Total | Missing |
|---|---|---|---|
| used_route | 292 | 518 | 226 |
| used_table | 151 | 631 | 480 |

`launchReady` is false. Missing routes are grouped by source file in
`tools/launch-readiness.json` (largest: `httpapi.go` 86, `hr_development_routes.go`
23, `hr_intelligence_routes.go` 21, `hr_rivals_routes.go` 19,
`hr_reads_routes.go` 16, `phase6_routes.go` 11). A large part of the
missing tables are not referenced by any non-test Go source file at all.

Earlier the gate found one real launch blocker: 300+ tenant tables created by
capability migrations had `tenant_id` but no row-level security. Migration
`0076_enforce_rls_all_tenant_tables.sql` fixed it.

`tools/screen-check.mjs` is also a required CI step. A new page, route,
permission, table, pack line, config key, or pack must ship with a test that
feeds the gate, or CI fails.

