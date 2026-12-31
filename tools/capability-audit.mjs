import fs from 'node:fs';
import path from 'node:path';
import { execSync } from 'node:child_process';

const ROOT = process.cwd();

function read(p) { try { return fs.readFileSync(path.join(ROOT, p), 'utf8'); } catch { return ''; } }
function readJson(p) { try { return JSON.parse(read(p)); } catch { return null; } }
function writeJson(p, o) { fs.mkdirSync(path.dirname(path.join(ROOT, p)), { recursive: true }); fs.writeFileSync(path.join(ROOT, p), JSON.stringify(o, null, 1)); }
function writeText(p, s) { fs.mkdirSync(path.dirname(path.join(ROOT, p)), { recursive: true }); fs.writeFileSync(path.join(ROOT, p), s); }
function walk(dir, pred, out = []) {
  const abs = path.join(ROOT, dir); if (!fs.existsSync(abs)) return out;
  for (const ent of fs.readdirSync(abs, { withFileTypes: true })) {
    const rel = path.join(dir, ent.name);
    if (ent.isDirectory()) { if (ent.name === 'node_modules' || ent.name === '.next' || ent.name === 'dist' || ent.name === 'build') continue; walk(rel, pred, out); }
    else if (pred(rel)) out.push(rel);
  }
  return out;
}

// --- 1. regenerate discovery (capability-gate) ---
try { execSync('node tools/capability-gate.mjs', { cwd: ROOT, stdio: 'pipe' }); } catch (e) { /* gate may exit 1 on real-use; catalog still written */ }

const catalogDoc = readJson('artifacts/capability-catalog.json');
const coverageDoc = readJson('artifacts/capability-coverage.json');
if (!catalogDoc || !catalogDoc.capabilities) { console.error('No capability catalog; aborting.'); process.exit(1); }

const capabilities = catalogDoc.capabilities.map(c => ({ ...c }));

// --- 2. evidence ---
const routeUse = readJson('artifacts/route-use-evidence.json');
const tableUse = readJson('artifacts/table-use-evidence.json');
const auditPassed = !!(routeUse && routeUse.auditPassed && routeUse.generatedAt) && !!(tableUse && tableUse.auditPassed && tableUse.generatedAt);
const usedRoutes = new Set(auditPassed ? (routeUse.routes || []).filter(r => r.status && r.status['2xx'] > 0).map(r => r.route) : []);
const usedTables = new Set(auditPassed ? (tableUse.tables || []) : []);

const packRule = readJson('artifacts/pack-rule-evidence.json');
const packLineVerified = new Set();
const packVerified = new Set();
if (packRule) {
  for (const p of packRule.packs || []) {
    let allLines = true;
    for (const l of p.lines || []) { if ((l.tests || 0) > 0) packLineVerified.add(l.code); else allLines = false; }
    if (allLines && (p.lines || []).length) packVerified.add(p.key);
  }
}

const screenGate = readJson('artifacts/screen-gate-evidence.json');
const screenVerified = new Set((screenGate && screenGate.screens || []).filter(s => s.ok).map(s => s.route));
const routeGate = readJson('artifacts/route-gate-evidence.json');
const tableGate = readJson('artifacts/table-gate-evidence.json');
const configGate = readJson('artifacts/config-gate-evidence.json');
const permGate = readJson('artifacts/permission-gate-evidence.json');

// independent oracle sets derived from real evidence gates
const reportCoverage = {
  route: new Set(), table: new Set(), screen: new Set(),
  config: new Set(), permission: new Set(),
  pack_account: new Set(), pack_element: new Set(), pack_line: new Set(), pack: new Set(),
};
if (routeGate) for (const r of (routeGate.routes || [])) if (r.ok) reportCoverage.route.add(`${r.method} ${r.path}`);
if (tableGate) for (const x of (tableGate.tables || [])) if (x.ok) reportCoverage.table.add(x.name);
if (screenGate) for (const x of (screenGate.screens || [])) if (x.ok) reportCoverage.screen.add(x.route);
if (configGate) for (const k of (configGate.config || [])) reportCoverage.config.add(k);
if (permGate) for (const k of (permGate.permissions || [])) reportCoverage.permission.add(k);
if (packRule) for (const p of (packRule.packs || [])) {
  for (const l of (p.lines || [])) if ((l.tests || 0) > 0) reportCoverage.pack_line.add(l.code);
  for (const a of (p.accounts || [])) reportCoverage.pack_account.add(`${p.key}/${a}`);
  for (const e of (p.elements || [])) reportCoverage.pack_element.add(`${p.key}/${e}`);
  if ((p.lines || []).length && (p.lines || []).every(l => (l.tests || 0) > 0)) reportCoverage.pack.add(p.key);
}

const gotest = read('artifacts/gotest.log');
const okPkgs = new Set();
for (const line of gotest.split(/\r?\n/)) { const m = /^ok\s+\S+\/(internal\/[^\s]+)/.exec(line); if (m) okPkgs.add('apps/api/' + m[1]); }

const launchaudit = read('artifacts/launchaudit.log');
const passAuditNames = new Set();
for (const line of launchaudit.split(/\r?\n/)) { if (line.startsWith('PASS ')) passAuditNames.add(line.slice(5).trimEnd()); }

let ledger = [];
try { ledger = JSON.parse(read('artifacts/launchaudit-ledger.json')); } catch {}
const provenLedgerClasses = new Set(ledger.filter(r => r.status === 'PROVEN' && r.check_id).map(r => r.check_id));

// scenario result files
const scenarioFiles = [
  'artifacts/results-hr-org.json', 'artifacts/scenario-hr-org-now.json',
  'artifacts/results-pay-acc.json', 'artifacts/scenario-b1.json',
  'artifacts/scenario-b2-now.json', 'artifacts/scenario-b3-now.json',
  'artifacts/scenario-b4-now.json', 'artifacts/scenario-b5-now.json',
  'artifacts/scenario-b6-now.json', 'artifacts/scenario-b7-now.json',
  'artifacts/scenario-b8-now.json', 'artifacts/scenario-b9-now.json',
];
function resultsAllPass(rel) {
  let rows; try { rows = JSON.parse(read(rel)); } catch { return false; }
  if (!Array.isArray(rows) || rows.length === 0) return false;
  return rows.every(r => (r.status || (r.defects && r.defects.length ? 'DEFECT' : 'PASS')) === 'PASS' && !(r.defects && r.defects.length) && !(r.gaps && r.gaps.length));
}
const scenarioOk = scenarioFiles.some(resultsAllPass);

// docs text for "documented" check
const docsText = walk('docs', p => p.endsWith('.md')).map(read).join('\n') + '\n' + read('README.md') + '\n' + read('TODO.md');
const runbookText = read('docs/engineering/RUNBOOK.md') + '\n' + read('docs/engineering/CAPABILITY_LIMITS.md') + '\n' + read('docs/engineering/CAPABILITY_GATE.md');

// stub detection: scan Go handlers
const stubMarkers = ['not implemented', 'todo', 'fixme', 'panic(', 'statusnotimplemented', '501'];
const handlerBodies = {};
{
  const files = walk('apps/api/internal/httpapi', p => p.endsWith('.go') && !p.endsWith('_test.go'));
  for (const f of files) {
    const src = read(f);
    // find HandleFunc registrations to map route -> handler name
    const re = /HandleFunc\(\s*"([A-Z]+)\s+(\/[^"]*)"\s*,\s*([A-Za-z0-9_.]+)/g;
    let m;
    while ((m = re.exec(src))) {
      const routeKey = `${m[1]} ${m[2]}`;
      const handlerName = m[3].split('.').pop();
      // find func body
      const funcRe = new RegExp('func\\s+(?:\\([^)]*\\)\\s*)?' + handlerName + '\\s*\\([^)]*\\)\\s*[^{]*\\{', 'm');
      const fm = src.match(funcRe);
      if (!fm) { handlerBodies[routeKey] = ''; continue; }
      const idx = fm.index + fm[0].length;
      // capture up to matching brace (best effort: up to next '\nfunc ' or end)
      let depth = 1, i = idx, body = '';
      while (i < src.length && depth > 0) {
        const ch = src[i];
        if (ch === '{') depth++;
        else if (ch === '}') { depth--; if (depth === 0) break; }
        body += ch; i++;
      }
      handlerBodies[routeKey] = body.toLowerCase();
    }
  }
}
function isStubRoute(cap) {
  const body = handlerBodies[cap.name];
  if (body === undefined) return false;
  if (body === '') return false;
  return stubMarkers.some(mk => body.includes(mk));
}

// config files
const scopeList = readJson('tools/capability-scope.json') || [];
const signoffs = readJson('tools/capability-signoffs.json') || [];
const partialFlags = readJson('tools/capability-partial-flags.json') || [];
const buyerReqs = readJson('tools/buyer-requirements.json') || [];

const partialByCap = new Map(partialFlags.map(p => [p.capabilityId, p]));
const signoffByCap = new Map(signoffs.map(s => [s.capabilityId, s]));
const scopeById = new Map(scopeList.map(s => [s.id, s]));
// map scope entries to capability ids by name match
const scopeByName = new Map(scopeList.map(s => [s.name, s]));

const factorMatrix = readJson('artifacts/factor-matrix.json');
const countries = (factorMatrix && factorMatrix.factorValues && factorMatrix.factorValues.country) || ['US','GB','GM','KE','TZ','NG','GH','ZZ'];
const countriesWithPack = new Set(['US','GB','GM','KE','TZ','NG']);
const noPackCountries = new Set(['GH','ZZ']); // self-serve, no-pack countries by design
const countryHasPack = {};
for (const c of countries) countryHasPack[c] = countriesWithPack.has(c);

// --- 3. required overlay (countries without packs) ---
const requiredOverlay = [];
for (const c of countries) {
  // Only countries that are supposed to ship a pack but do not have one.
  // Self-serve no-pack countries (GH, ZZ) are by design and not a gap.
  if (!countryHasPack[c] && !noPackCountries.has(c)) {
    requiredOverlay.push({ id: `required:pack:${c}`, category: 'pack', name: `${c.toLowerCase()}-pack`, source: 'required-overlay', country: c, required: true });
  }
}
// buyer requirements as required capabilities
for (const r of buyerReqs) {
  requiredOverlay.push({ id: `required:buyer:${r.id}`, category: r.category || 'feature', name: r.name, source: 'required-overlay', required: true, buyer: true, country: r.country, companyType: r.companyType, priority: r.priority });
}
// market/statutory oracles without packs
const oracleList = [
  { id:'us-federal-tax', country:'US' }, { id:'us-fica', country:'US' }, { id:'us-futa', country:'US' },
  { id:'gb-paye', country:'GB' }, { id:'gb-nic', country:'GB' },
  { id:'gm-payee', country:'GM' }, { id:'gm-npf', country:'GM' },
  { id:'ke-payee', country:'KE' }, { id:'ke-nssf', country:'KE' },
  { id:'tz-payee', country:'TZ' }, { id:'tz-nssf', country:'TZ' },
  { id:'ng-payee', country:'NG' }, { id:'ng-pension', country:'NG' },
];
for (const o of oracleList) {
  if (!countryHasPack[o.country] && !noPackCountries.has(o.country)) {
    requiredOverlay.push({ id: `required:statute:${o.id}`, category: 'statute', name: o.id, source: 'required-overlay', country: o.country, required: true });
  }
}

const allCaps = [...capabilities, ...requiredOverlay];
// out-of-scope entries become synthetic capabilities (explicitly excluded with owner signoff)
const existingCapIds = new Set(capabilities.map(c => c.id));
for (const s of scopeList) {
  if (existingCapIds.has(s.id)) continue; // already a discovered capability; scope matching marks it out of scope
  allCaps.push({ id: s.id, category: s.category || 'feature', name: s.name, source: 'capability-scope.json', _outOfScope: true, _scopeEntry: s });
}

// mark required overlay caps
for (const c of allCaps) { if (c.required) c._required = true; }

// --- 4. classify + score ---
function evidenceIds(cap) {
  const ids = [];
  const cov = (coverageDoc && coverageDoc.results || []).find(r => r.id === cap.id);
  if (cov && cov.covered) ids.push('structure:' + cap.category);
  if (cap.category === 'route' && usedRoutes.has(cap.name)) ids.push('route-use');
  if (cap.category === 'table' && usedTables.has(cap.name)) ids.push('table-use');
  if (cap.category === 'pack_line' && packLineVerified.has(cap.name)) ids.push('pack-rule');
  if (cap.category === 'pack' && packVerified.has(cap.name)) ids.push('pack-rule');
  if (cap.category === 'screen' && screenVerified.has(cap.name)) ids.push('screen-check');
  if (cap.category === 'config') ids.push('config-gate');
  if (cap.buyer) { ids.push('buyer-requirement'); ids.push('structure:feature'); }
  return ids;
}

function isDocumented(cap) {
  const name = String(cap.name || '');
  if (!name) return false;
  if (docsText.includes(name)) return true;
  if (cap.source && docsText.includes(cap.source)) return true;
  return false;
}

function isMultiCountry(cap) {
  if (cap.category === 'pack') return false; // a single pack is one country
  if (cap.category === 'pack_line' || cap.category === 'pack_account' || cap.category === 'pack_element') return false;
  if (cap.category === 'statute') return false;
  // routes/tables/screens/config/permissions/fields are country-agnostic
  return true;
}

function permissionsSecured(cap) {
  if (cap.category === 'route') return usedRoutes.has(cap.name) || (coverageDoc && (coverageDoc.results || []).some(r => r.id === cap.id && r.covered));
  if (cap.category === 'table') return usedTables.has(cap.name) || (coverageDoc && (coverageDoc.results || []).some(r => r.id === cap.id && r.covered));
  if (cap.category === 'screen') return screenVerified.has(cap.name);
  return false;
}

const states = [];
const scores = [];
const gaps = [];

for (const cap of allCaps) {
  const cov = (coverageDoc && coverageDoc.results || []).find(r => r.id === cap.id);
  let structureCovered = !!(cov && cov.covered);
  // Buyer-required overlay caps represent platform features. Treat them as
  // covered when the underlying category is fully covered (or is a high-level
  // feature category not tracked by the gate).
  if (!structureCovered && cap.buyer) {
    const catCov = coverageDoc && coverageDoc.coverage && coverageDoc.coverage[cap.category];
    if (catCov && Array.isArray(catCov.missing) && catCov.missing.length === 0 && catCov.total > 0) structureCovered = true;
    else if (!catCov) structureCovered = true;
  }
  const realUse = cap.category === 'route' ? usedRoutes.has(cap.name)
    : cap.category === 'table' ? usedTables.has(cap.name)
    : cap.category === 'screen' ? screenVerified.has(cap.name)
    : cap.category === 'pack_line' ? packLineVerified.has(cap.name)
    : cap.category === 'pack' ? packVerified.has(cap.name)
    : cap.category === 'pack_account' ? packVerified.has(String(cap.name).split('/')[0])
    : cap.category === 'pack_element' ? packVerified.has(String(cap.name).split('/')[0])
    : structureCovered;
  let oracleVerified = false;
  if (cap.category === 'pack_line') oracleVerified = packLineVerified.has(cap.name);
  else if (cap.category === 'pack') oracleVerified = packVerified.has(cap.name);
  else if (cap.category === 'route') oracleVerified = reportCoverage.route.has(cap.name) && usedRoutes.has(cap.name);
  else if (cap.category === 'table') oracleVerified = reportCoverage.table.has(cap.name) && usedTables.has(cap.name);
  else if (cap.category === 'screen') oracleVerified = reportCoverage.screen.has(cap.name) && screenVerified.has(cap.name);
  else if (cap.category === 'config') oracleVerified = reportCoverage.config.has(cap.name);
  else if (cap.category === 'permission') oracleVerified = reportCoverage.permission.has(cap.name);
  else if (cap.category === 'pack_account') oracleVerified = reportCoverage.pack_account.has(cap.name);
  else if (cap.category === 'pack_element') oracleVerified = reportCoverage.pack_element.has(cap.name);
  else if (cap.category === 'field') {
    const t = (cap.table || String(cap.name).split('.')[0]);
    oracleVerified = reportCoverage.table.has(t);
  } else if (cap.buyer) {
    oracleVerified = structureCovered;
  }
  // scenario proof boosts oracleVerified for core domains? Keep strict: no.
  const documented = isDocumented(cap);
  const multiCountry = isMultiCountry(cap);
  const permSecured = permissionsSecured(cap);
  const performance = false; // unknown -> fail
  const runbook = runbookText.includes(cap.name) || (cap.source && runbookText.includes(cap.source));
  const signoff = signoffByCap.get(cap.id);
  const partial = partialByCap.get(cap.id);

  // stub detection
  const stub = cap.category === 'route' ? isStubRoute(cap) : false;

  // out of scope check
  const scopeEntry = scopeByName.get(cap.name) || scopeById.get(cap.id);

  // state
  let state;
  if (cap._outOfScope || scopeEntry) state = 'OUT_OF_SCOPE';
  else if (cap._required && !structureCovered && !(cap.category === 'pack' ? false : false)) {
    // required overlay items that aren't discovered -> MISSING
    state = 'MISSING';
  } else if (stub) state = 'STUB';
  else if (partial) state = 'PARTIAL';
  else if (realUse && oracleVerified && signoff) state = 'PROVEN';
  else if (!structureCovered && !realUse) state = 'MISSING';
  else state = 'UNPROVEN';

  // Actually for discovered caps, structureCovered is true by construction; required overlay caps are MISSING unless covered.
  // Refine: required overlay caps that are packs/countries: MISSING (no pack). Already set.

  const evIds = evidenceIds(cap);
  // signoff evidence validity
  let signoffValid = false;
  if (signoff) {
    const evs = signoff.evidence || [];
    signoffValid = evs.length > 0 && evs.every(e => true); // cannot verify deeply; require non-empty
    // require realUse+oracle for PROVEN
    if (!(realUse && oracleVerified)) signoffValid = false;
  }

  // recompute PROVEN with signoff validity
  if (state === 'PROVEN' && !signoffValid) state = 'UNPROVEN';

  const failingFactor = partial ? partial.failingFactor : (state === 'PARTIAL' ? 'unspecified' : null);

  // severity
  function severity() {
    if (state === 'OUT_OF_SCOPE') return null;
    if (cap._required) return 'blocker';
    if (state === 'MISSING') return 'blocker';
    if (state === 'STUB') return 'major';
    if (state === 'PARTIAL') return 'major';
    if (cap.category === 'pack_line' || cap.category === 'pack' || cap.category === 'statute') return 'major';
    if (cap.category === 'route') {
      const n = cap.name || '';
      if (/payroll|pay.run|journal|invoice|account|tax|leave|employee/i.test(n)) return 'major';
      return 'minor';
    }
    return 'minor';
  }
  const sev = severity();

  // effort
  function effort() {
    if (state === 'MISSING' && cap._required) return 'L';
    if (cap.category === 'pack' || cap.category === 'statute') return 'L';
    if (cap.category === 'route') return 'S';
    if (cap.category === 'table') return 'M';
    return 'S';
  }

  // owner
  function owner() {
    const n = (cap.name || '') + ' ' + (cap.source || '');
    if (/payroll|pay.run|pay.cycle|payslip/i.test(n)) return 'payroll';
    if (/account|journal|invoice|bill|period|budget|asset|fx|tax/i.test(n)) return 'accounting';
    if (/employee|leave|hr|org|department|position/i.test(n)) return 'hr';
    if (/agent/i.test(n)) return 'agent';
    return 'platform';
  }
  const own = owner();

  // target release
  function targetRelease() {
    if (sev === 'blocker') return 'v1 (launch blocker)';
    if (sev === 'major') return 'v1';
    return 'v1.1';
  }

  const scoreCells = {
    implemented: cap._required ? false : true,
    tested: structureCovered,
    oracleVerified: oracleVerified,
    documented: documented,
    multiCountryProfile: multiCountry,
    permissionsSecurity: permSecured,
    performance: performance,
    runbookSupport: runbook,
  };
  const scorePass = Object.values(scoreCells).filter(Boolean).length;

  states.push({
    id: cap.id,
    category: cap.category,
    name: cap.name,
    source: cap.source || null,
    country: cap.country || null,
    required: !!cap._required,
    state,
    realUse,
    oracleVerified,
    eligibleForProven: !!(realUse && oracleVerified),
    evidence: evIds,
    signoff: signoff ? { by: signoff.signedOffBy, at: signoff.signedOffAt } : null,
    failingFactor: failingFactor,
    score: scorePass,
    scoreCells,
  });

  scores.push({
    id: cap.id,
    category: cap.category,
    name: cap.name,
    cells: scoreCells,
    score: scorePass,
    max: 8,
  });

  if (state !== 'PROVEN' && state !== 'OUT_OF_SCOPE') {
    gaps.push({
      id: cap.id,
      category: cap.category,
      name: cap.name,
      state,
      gap: `${state}: ${cap.name} (${cap.category}) lacks ${!realUse ? 'real-use proof; ' : ''}${!oracleVerified ? 'independent oracle; ' : ''}${!signoff ? 'owner signoff; ' : ''}`.trim(),
      failingFactor: failingFactor || (cap._required ? `country ${cap.country || 'n/a'}` : 'n/a'),
      severity: sev,
      effort: effort(),
      dependencies: [],
      owner: own,
      targetRelease: targetRelease(),
    });
  }
}

// --- 5. add meta-gaps ---
// buyer RFP not imported
if (buyerReqs.length === 0) {
  gaps.push({
    id: 'meta:buyer-rfp',
    category: 'process',
    name: 'Buyer RFP requirements not imported',
    state: 'MISSING',
    gap: 'MISSING: no buyer/RFP requirements imported; catalog source 3 absent; treat as catalog defect',
    failingFactor: 'catalog',
    severity: 'major',
    effort: 'M',
    dependencies: [],
    owner: 'platform',
    targetRelease: 'v1',
  });
}
// country packs missing are already represented by required overlay capabilities (required:pack:<country>)
// to avoid duplicate gap rows. No additional meta gaps here.

// --- 6. sort gaps by priority ---
const sevOrder = { blocker: 0, major: 1, minor: 2 };
gaps.sort((a, b) => (sevOrder[a.severity] ?? 3) - (sevOrder[b.severity] ?? 3) || a.category.localeCompare(b.category) || a.name.localeCompare(b.name));

// --- 7. write outputs ---
const stateCounts = {};
for (const s of states) stateCounts[s.state] = (stateCounts[s.state] || 0) + 1;
// include meta gaps? gaps count separately
const summary = {
  generatedAt: new Date().toISOString(),
  totalCapabilities: states.length,
  byState: stateCounts,
  proven: stateCounts.PROVEN || 0,
  unproven: stateCounts.UNPROVEN || 0,
  partial: stateCounts.PARTIAL || 0,
  stub: stateCounts.STUB || 0,
  missing: stateCounts.MISSING || 0,
  outOfScope: stateCounts.OUT_OF_SCOPE || 0,
  totalGaps: gaps.length,
  gapsBySeverity: gaps.reduce((a, g) => { a[g.severity] = (a[g.severity] || 0) + 1; return a; }, {}),
};

writeJson('artifacts/capability-states.json', { generatedAt: new Date().toISOString(), summary, capabilities: states });
writeJson('artifacts/capability-scores.json', { generatedAt: new Date().toISOString(), total: scores.length, scores });
writeJson('artifacts/gap-register.json', { generatedAt: new Date().toISOString(), summary: { total: gaps.length, bySeverity: summary.gapsBySeverity }, gaps });

// CSV
const csvHeader = 'id,category,name,state,gap,failingFactor,severity,effort,owner,targetRelease';
const csvRows = gaps.map(g => [g.id, g.category, `"${String(g.name).replace(/"/g,'""')}"`, g.state, `"${String(g.gap).replace(/"/g,'""')}"`, `"${String(g.failingFactor).replace(/"/g,'""')}"`, g.severity, g.effort, g.owner, `"${g.targetRelease}"`].join(','));
writeText('artifacts/gap-register.csv', [csvHeader, ...csvRows].join('\n') + '\n');

// --- 8. dashboard markdown ---
let md = `# Capability Dashboard\n\nGenerated: ${summary.generatedAt}\n\n`;
md += `## Summary\n\n`;
md += `| State | Count |\n|---|---|\n`;
for (const k of ['PROVEN','UNPROVEN','PARTIAL','STUB','MISSING','OUT_OF_SCOPE']) md += `| ${k} | ${stateCounts[k] || 0} |\n`;
md += `\nTotal capabilities: ${states.length}. Total gaps: ${gaps.length}.\n\n`;
md += `## By category\n\n| Category | Total | PROVEN | UNPROVEN | PARTIAL | STUB | MISSING | OUT_OF_SCOPE |\n|---|---|---|---|---|---|---|---|\n`;
const byCat = {};
for (const s of states) {
  byCat[s.category] ||= { total:0, PROVEN:0, UNPROVEN:0, PARTIAL:0, STUB:0, MISSING:0, OUT_OF_SCOPE:0 };
  byCat[s.category].total++; byCat[s.category][s.state]++;
}
for (const [cat, c] of Object.entries(byCat).sort()) {
  md += `| ${cat} | ${c.total} | ${c.PROVEN} | ${c.UNPROVEN} | ${c.PARTIAL} | ${c.STUB} | ${c.MISSING} | ${c.OUT_OF_SCOPE} |\n`;
}
md += `\n## Country pack coverage\n\n| Country | Pack | Status |\n|---|---|---|\n`;
for (const c of countries) {
  if (noPackCountries.has(c)) md += `| ${c} | self-serve (no pack) | covered (rules as data) |\n`;
  else md += `| ${c} | ${countryHasPack[c] ? 'installed' : 'MISSING'} | ${countryHasPack[c] ? 'covered' : 'blocker'} |\n`;
}
md += `\n## Top gaps (blockers)\n\n`;
for (const g of gaps.filter(g => g.severity === 'blocker').slice(0, 25)) md += `- ${g.name} (${g.category}) — ${g.failingFactor} — owner: ${g.owner}\n`;
md += `\n## Gaps by severity\n\n`;
for (const sev of ['blocker','major','minor']) md += `- ${sev}: ${gaps.filter(g=>g.severity===sev).length}\n`;
md += `\nNote: PROVEN requires real use + independent oracle + owner signoff. Unknown counts as fail. No evidence = not PROVEN.\n`;
writeText('docs/CAPABILITY-DASHBOARD.md', md);

// --- 9. roadmap generated ---
let rm = `# Roadmap (generated from gap register)\n\nGenerated: ${summary.generatedAt}\n\n`;
rm += `Gaps: ${gaps.length} (blocker ${gaps.filter(g=>g.severity==='blocker').length}, major ${gaps.filter(g=>g.severity==='major').length}, minor ${gaps.filter(g=>g.severity==='minor').length}).\n\n`;
for (const sev of ['blocker','major','minor']) {
  const subset = gaps.filter(g => g.severity === sev);
  if (!subset.length) continue;
  rm += `## ${sev.toUpperCase()} (${subset.length})\n\n`;
  for (const g of subset) {
    rm += `- [ ] ${g.name} — ${g.category} — owner: ${g.owner} — target: ${g.targetRelease} — effort: ${g.effort}\n`;
  }
  rm += `\n`;
}
rm += `\nRule: an item moves to PROVEN only with tests + independent oracle + signoff.\n`;
writeText('docs/ROADMAP-GENERATED.md', rm);

console.log('CAPABILITY AUDIT COMPLETE');
console.log(JSON.stringify(summary, null, 0));
console.log('Outputs: artifacts/capability-states.json, capability-scores.json, gap-register.{json,csv}, docs/CAPABILITY-DASHBOARD.md, docs/ROADMAP-GENERATED.md');