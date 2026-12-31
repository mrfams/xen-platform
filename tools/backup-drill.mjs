#!/usr/bin/env node
// Backup restore drill (item 3.1).
// Dumps a source database (a Neon branch or PITR target) with pg_dump,
// restores it into an EMPTY target database, then compares row counts for
// key tables and prints a JSON report with timing (RTO) and timestamps.
//
// Requirements: pg_dump and psql on PATH.
// Usage:
//   SOURCE_DATABASE_URL=postgres://... TARGET_DATABASE_URL=postgres://... \
//     node tools/backup-drill.mjs
//   Add --dry-run to only check tools and env.
import { spawnSync } from "node:child_process";
import { writeFileSync, mkdirSync } from "node:fs";
import { join } from "node:path";

const source = process.env.SOURCE_DATABASE_URL || "";
const target = process.env.TARGET_DATABASE_URL || "";
const dry = process.argv.includes("--dry-run");

function have(cmd) {
  const r = spawnSync(cmd, ["--version"], { encoding: "utf8" });
  return r.status === 0 ? (r.stdout || "").split("\n")[0] : null;
}

const pgDump = have("pg_dump");
const psql = have("psql");
if (dry || !pgDump || !psql || !source || !target) {
  const report = {
    ok: Boolean(pgDump && psql && source && target),
    dryRun: dry,
    pg_dump: pgDump,
    psql,
    source_set: Boolean(source),
    target_set: Boolean(target),
    note: "Install PostgreSQL client tools and set SOURCE_DATABASE_URL and TARGET_DATABASE_URL (target must be an empty database).",
  };
  console.log(JSON.stringify(report, null, 2));
  process.exit(report.ok ? 0 : 1);
}
if (source === target) {
  console.error("source and target must be different databases");
  process.exit(1);
}

const started = Date.now();
const dumpFile = join(process.cwd(), "artifacts", `restore-drill-${Date.now()}.dump`);
mkdirSync(join(process.cwd(), "artifacts"), { recursive: true });

const dump = spawnSync("pg_dump", ["--format=custom", "--no-owner", "--file", dumpFile, source], { encoding: "utf8" });
if (dump.status !== 0) {
  console.error(JSON.stringify({ ok: false, step: "pg_dump", error: dump.stderr?.slice(0, 800) }));
  process.exit(1);
}
const restoreStart = Date.now();
const restore = spawnSync("psql", [target, "-v", "ON_ERROR_STOP=1", "-c", `\\restrict ${dumpFile}`], { encoding: "utf8" });
// Use pg_restore for custom format.
const pgRestore = spawnSync("pg_restore", ["--no-owner", "--no-privileges", "--dbname", target, dumpFile], { encoding: "utf8" });
if (pgRestore.status !== 0) {
  console.error(JSON.stringify({ ok: false, step: "pg_restore", error: pgRestore.stderr?.slice(0, 800), psql: restore.stderr?.slice(0, 300) }));
  process.exit(1);
}
const restoreMs = Date.now() - restoreStart;

const tables = [
  "tenants", "users", "memberships", "employees", "pay_runs", "accounts",
  "journals", "journal_lines", "invoices", "bills", "audit_log", "sessions",
];
function counts(url) {
  const out = {};
  for (const t of tables) {
    const r = spawnSync("psql", [url, "-t", "-A", "-c", `select count(*) from ${t}`], { encoding: "utf8" });
    out[t] = r.status === 0 ? Number((r.stdout || "0").trim()) : null;
  }
  return out;
}
const before = counts(source);
const after = counts(target);
const mismatches = tables.filter((t) => before[t] !== after[t]);
const ok = mismatches.length === 0;
const totalMs = Date.now() - started;
const report = {
  ok,
  at: new Date().toISOString(),
  dumpBytes: Number(spawnSync("node", ["-e", `console.log(require('fs').statSync(${JSON.stringify(dumpFile)}).size)`], { encoding: "utf8" }).stdout.trim()),
  restoreMs,
  totalMs,
  tables: Object.fromEntries(tables.map((t) => [t, { source: before[t], target: after[t], match: before[t] === after[t] }])),
  mismatches,
  note: "Record restoreMs as RTO for this data size. Delete the dump file after the drill.",
};
console.log(JSON.stringify(report, null, 2));
const reportPath = join(process.cwd(), "docs", "engineering", "drills");
mkdirSync(reportPath, { recursive: true });
writeFileSync(join(reportPath, `restore-drill-${new Date().toISOString().slice(0, 10)}.json`), JSON.stringify(report, null, 2) + "\n");
process.exit(ok ? 0 : 1);
