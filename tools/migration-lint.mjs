#!/usr/bin/env node
// Migration safety lint (item 3.3).
// Flags lock-heavy or destructive DDL in new SQL migrations. Existing
// migrations are grandfathered in tools/migration-lint-baseline.json.
//
// Usage:
//   node tools/migration-lint.mjs            # check (CI)
//   node tools/migration-lint.mjs --init     # write/refresh baseline
import { readdirSync, readFileSync, writeFileSync, existsSync } from "node:fs";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";

const root = join(dirname(fileURLToPath(import.meta.url)), "..");
const dir = join(root, "apps", "api", "internal", "migrations");
const baselinePath = join(root, "tools", "migration-lint-baseline.json");

const rules = [
  { id: "index-no-concurrently", re: /\bcreate\s+(?:unique\s+)?index\b(?!\s+concurrently)/i, msg: "CREATE INDEX without CONCURRENTLY locks writes on a large table" },
  { id: "add-not-null-no-default", re: /alter\s+table[\s\S]{0,200}?\badd\s+(?:column\s+)?[a-z_][a-z0-9_]*\s+[^;,]*\bnot\s+null\b(?![^;,]*\bdefault\b)/i, msg: "ADD COLUMN NOT NULL without DEFAULT rewrites/locks the table" },
  { id: "alter-column-type", re: /\balter\s+(?:table\s+\S+\s+)?alter\s+(?:column\s+)?\S+\s+(?:set\s+data\s+)?type\b/i, msg: "ALTER COLUMN TYPE can rewrite the whole table" },
  { id: "drop-column", re: /\bdrop\s+column\b/i, msg: "DROP COLUMN is destructive; use expand/contract over two releases" },
  { id: "drop-table", re: /\bdrop\s+table\b/i, msg: "DROP TABLE is destructive; confirm backup and contract step" },
  { id: "rename", re: /\brename\s+(?:column|to)\b/i, msg: "RENAME breaks running old code; deploy expand/contract instead" },
  { id: "lock-table", re: /\block\s+table\b/i, msg: "Explicit LOCK TABLE blocks traffic" },
  { id: "truncate", re: /\btruncate\b/i, msg: "TRUNCATE is destructive" },
];

function stripComments(sql) {
  return sql.replace(/--[^\n]*/g, "").replace(/\/\*[\s\S]*?\*\//g, "");
}

const files = readdirSync(dir).filter((f) => f.endsWith(".sql")).sort();
const baseline = existsSync(baselinePath) ? JSON.parse(readFileSync(baselinePath, "utf8")) : { files: [] };
const exempt = new Set(baseline.files ?? []);
const init = process.argv.includes("--init");

const hits = [];
for (const f of files) {
  const sql = stripComments(readFileSync(join(dir, f), "utf8"));
  for (const rule of rules) {
    if (rule.re.test(sql)) hits.push({ file: f, rule: rule.id, msg: rule.msg });
  }
}

if (init) {
  const all = [...new Set([...exempt, ...hits.map((h) => h.file)])].sort();
  writeFileSync(baselinePath, JSON.stringify({ note: "Legacy migrations grandfathered for tools/migration-lint.mjs. Do not add new files here.", files: all }, null, 2) + "\n");
  console.log(`migration-lint: baseline written with ${all.length} legacy files`);
  process.exit(0);
}

const bad = hits.filter((h) => !exempt.has(h.file));
if (bad.length) {
  console.error("migration-lint: unsafe DDL in new migrations:");
  for (const h of bad) console.error(`  ${h.file}: [${h.rule}] ${h.msg}`);
  process.exit(1);
}
const legacy = hits.filter((h) => exempt.has(h.file)).length;
console.log(`migration-lint: OK (${files.length} migrations, ${legacy} legacy warnings grandfathered)`);
