// Screen check: proves every web page route responds over real HTTP.
//
// Usage:
//   node tools/screen-check.mjs            # starts `next start` on :3210
//   node tools/screen-check.mjs --base http://localhost:3000
//
// A route is OK when it returns 200, or a redirect (3xx). 5xx/404 fails.
// Writes tools/screen-gate-evidence.json for the capability gate.

import fs from 'node:fs';
import path from 'node:path';
import { spawn } from 'node:child_process';

const ROOT = process.cwd();
const args = process.argv.slice(2);
const baseArg = args.includes('--base') ? args[args.indexOf('--base') + 1] : null;
const port = 3210;
const base = baseArg || `http://127.0.0.1:${port}`;

function walk(dir, pred, out = []) {
  const abs = path.join(ROOT, dir);
  if (!fs.existsSync(abs)) return out;
  for (const ent of fs.readdirSync(abs, { withFileTypes: true })) {
    const rel = path.join(dir, ent.name);
    if (ent.isDirectory()) {
      if (ent.name === 'node_modules' || ent.name === '.next') continue;
      walk(rel, pred, out);
    } else if (pred(rel)) out.push(rel);
  }
  return out;
}

const routes = [];
for (const file of walk('apps/web/app', p => p.endsWith('page.tsx'))) {
  const rel = file.replace(/\\/g, '/').replace(/^apps\/web\/app/, '').replace(/\/page\.tsx$/, '') || '/';
  const route = rel.replace(/\/\([^)]*\)/g, '') || '/';
  if (!routes.includes(route)) routes.push(route);
}
routes.sort();
if (routes.length === 0) {
  console.error('no web pages found');
  process.exit(1);
}

let child = null;
if (!baseArg) {
  if (!fs.existsSync(path.join(ROOT, 'apps/web/.next/BUILD_ID'))) {
    console.error('apps/web/.next is not built. Run: npm run build:web');
    process.exit(1);
  }
  child = spawn('npm', ['--workspace', 'apps/web', 'run', 'start', '--', '-p', String(port), '-H', '127.0.0.1'], {
    cwd: ROOT, shell: true, stdio: 'ignore',
    env: { ...process.env, NODE_ENV: 'production' },
  });
  const stop = () => { try { child && child.kill(); } catch {} };
  process.on('exit', stop);
}

async function waitReady() {
  for (let i = 0; i < 60; i++) {
    try {
      const res = await fetch(base + '/login', { redirect: 'manual' });
      if (res.status < 500) return true;
    } catch {}
    await new Promise(r => setTimeout(r, 500));
  }
  return false;
}

const ready = await waitReady();
if (!ready) {
  console.error('web server did not become ready at ' + base);
  process.exit(1);
}

const concrete = r => r.replace(/\[[^\]]+\]/g, 'probe-id');
const results = [];
let failed = 0;
for (const route of routes) {
  let status = 0;
  let note = '';
  try {
    const res = await fetch(base + concrete(route), { redirect: 'manual' });
    status = res.status;
    await res.text().catch(() => {});
  } catch (e) {
    note = String(e.message || e);
  }
  const ok = (status >= 200 && status < 400);
  if (!ok) failed++;
  results.push({ route, status, ok, note });
  console.log(`${ok ? 'PASS' : 'FAIL'} ${String(status).padEnd(4)} ${route}${note ? ' ' + note : ''}`);
}

const report = {
  generatedAt: new Date().toISOString(),
  test: 'screen-check',
  base,
  screens: results,
};
fs.writeFileSync(path.join(ROOT, 'artifacts/screen-gate-evidence.json'), JSON.stringify(report, null, 1));
console.log(`\nSCREEN CHECK ${results.length} routes | PASS ${results.length - failed} | FAIL ${failed}`);
if (child) { try { child.kill(); } catch {} }
process.exit(failed > 0 ? 1 : 0);
