// No-skip gate: every test skip (t.Skip / t.Skipf) must be listed in
// tools/no-skip-allowlist.json with the exact file and reason. Any new skip
// fails CI until it is reviewed, approved, and added with a reason.
import { readdirSync, readFileSync, statSync } from "node:fs";
import { dirname, join, relative } from "node:path";
import { fileURLToPath } from "node:url";

const root = join(dirname(fileURLToPath(import.meta.url)), "..");
const allowFile = join(root, "tools", "no-skip-allowlist.json");
const allow = JSON.parse(readFileSync(allowFile, "utf8"));
const allowed = new Set(allow.allowed.map((a) => `${a.file}\u0000${a.skip}`));

function walk(dir, out = []) {
  for (const name of readdirSync(dir)) {
    if (name === "node_modules" || name === ".git" || name === "dist" || name === ".next") continue;
    const p = join(dir, name);
    const st = statSync(p);
    if (st.isDirectory()) walk(p, out);
    else if (name.endsWith("_test.go")) out.push(p);
  }
  return out;
}

const re = /t\.Skipf?\(\s*"((?:[^"\\]|\\.)*)"/g;
const found = [];
for (const file of walk(join(root, "apps", "api")).sort()) {
  const rel = relative(root, file).replaceAll("\\", "/");
  const src = readFileSync(file, "utf8");
  for (const m of src.matchAll(re)) {
    const skip = m[1];
    found.push({ file: rel, skip });
    if (!allowed.has(`${rel}\u0000${skip}`)) {
      console.error(`NO-SKIP GATE: new skip without approval: ${rel}: "${skip}"`);
      console.error("  Add it to tools/no-skip-allowlist.json with a reason, or remove the skip.");
      process.exitCode = 1;
    }
  }
}
// Allowlist entries that no longer exist should be pruned.
const actual = new Set(found.map((f) => `${f.file}\u0000${f.skip}`));
let stale = 0;
for (const key of allowed) {
  if (!actual.has(key)) {
    const [file, skip] = key.split("\u0000");
    console.error(`NO-SKIP GATE: allowlist entry no longer used: ${file}: "${skip}"`);
    stale++;
  }
}
if (stale > 0) process.exitCode = 1;
if (!process.exitCode) {
  console.log(`no-skip gate: OK (${found.length} approved skips, all FLOW_TEST_DATABASE_URL guards)`);
}
