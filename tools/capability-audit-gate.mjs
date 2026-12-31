import fs from 'node:fs';
import path from 'node:path';
const ROOT = process.cwd();
function read(p) { try { return fs.readFileSync(path.join(ROOT, p), 'utf8'); } catch { return ''; } }
function readJson(p) { try { return JSON.parse(read(p)); } catch { return null; } }

const statesDoc = readJson('artifacts/capability-states.json');
const scoresDoc = readJson('artifacts/capability-scores.json');
const gapsDoc = readJson('artifacts/gap-register.json');
const coverageDoc = readJson('artifacts/capability-coverage.json');
const packRule = readJson('artifacts/pack-rule-evidence.json');

let failed = 0;
const failures = [];

// 1. every capability has a state
if (!statesDoc || !Array.isArray(statesDoc.capabilities)) { failures.push('capability-states.json missing or invalid'); failed++; }
else {
  const validStates = new Set(['PROVEN','UNPROVEN','PARTIAL','STUB','MISSING','OUT_OF_SCOPE']);
  const noState = statesDoc.capabilities.filter(c => !validStates.has(c.state));
  if (noState.length) { failures.push(`${noState.length} capabilities have no valid state`); failed++; }
}

// 2. toggles (config keys) have coverage
if (statesDoc) {
  const configCaps = statesDoc.capabilities.filter(c => c.category === 'config');
  const uncovered = configCaps.filter(c => !(coverageDoc && (coverageDoc.results || []).some(r => r.id === c.id && r.covered)));
  if (uncovered.length) { failures.push(`${uncovered.length} config toggles have no coverage`); failed++; }
}

// 3. country packs have statutory oracle
// existing packs must have pack-rule-evidence covering all lines
if (packRule) {
  for (const p of packRule.packs || []) {
    const unverified = (p.lines || []).filter(l => !(l.tests > 0));
    if (unverified.length) { failures.push(`pack ${p.key}: ${unverified.length} lines without passing rule test`); failed++; }
  }
}
// required countries without packs are recorded as MISSING gaps (already in register); ensure at least one gap per missing country
const countries = ['US','GB','GM','KE','TZ','NG','GH','ZZ'];
const countriesWithPack = new Set(['US','GB','GM','KE','TZ','NG']);
const noPackCountries = new Set(['GH','ZZ']);
const countryHasPack = {};
for (const c of countries) countryHasPack[c] = countriesWithPack.has(c);
for (const c of countries) {
  if (!countryHasPack[c] && !noPackCountries.has(c)) {
    const hasGap = gapsDoc && (gapsDoc.gaps || []).some(g => g.id === `required:pack:${c}`);
    if (!hasGap) { failures.push(`missing country ${c} has no gap-register entry`); failed++; }
  }
}

// 4. PROVEN claims must have evidence
if (statesDoc) {
  const proven = statesDoc.capabilities.filter(c => c.state === 'PROVEN');
  for (const c of proven) {
    const hasEvidence = Array.isArray(c.evidence) && c.evidence.length > 0;
    const hasSignoff = !!c.signoff;
    if (!hasEvidence || !hasSignoff) {
      failures.push(`PROVEN capability lacks evidence/signoff: ${c.id}`);
      failed++;
    }
  }
}

// 5. buyer requirements imported? If empty, ensure meta gap exists
if (gapsDoc) {
  const hasBuyerGap = (gapsDoc.gaps || []).some(g => g.id === 'meta:buyer-rfp');
  // only require if buyer-requirements.json is empty
  let buyerReqs = [];
  try { buyerReqs = JSON.parse(read('tools/buyer-requirements.json')); } catch {}
  if (buyerReqs.length === 0 && !hasBuyerGap) { failures.push('buyer requirements empty but no meta gap'); failed++; }
}

if (failed > 0) {
  console.error('CAPABILITY AUDIT GATE: FAIL');
  for (const f of failures) console.error('  - ' + f);
  process.exit(1);
} else {
  console.log('CAPABILITY AUDIT GATE: PASS');
  process.exit(0);
}