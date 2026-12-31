import fs from 'node:fs';
import path from 'node:path';
const ROOT = process.cwd();
const catalog = JSON.parse(fs.readFileSync(path.join(ROOT, 'artifacts/capability-catalog.json'), 'utf8'));
const CATEGORIES = ['positive', 'boundary', 'negative', 'composition', 'persistence', 'idempotency'];

// Group capabilities by category for file organization.
const byCat = {};
for (const cap of catalog.capabilities) {
  if (!byCat[cap.category]) byCat[cap.category] = [];
  byCat[cap.category].push(cap);
}

// Generate spec JSON.
const all = [];
for (const cap of catalog.capabilities) {
  for (const cat of CATEGORIES) {
    all.push({
      id: `${cap.id}::${cat}`,
      capability: cap.id,
      testCategory: cat,
      description: `${cat} test for ${cap.category} ${cap.name}`,
      status: 'generated',
      generatedAt: new Date().toISOString(),
    });
  }
}

// NOTE: this tool no longer generates Go test stubs (t.Skip). Stubs were
// removed because they counted as passing evidence without testing behaviour.
// Real proof comes from the evidence gates (route-gate, table-gate,
// screen-gate, config-gate, permission-gate, pack-rule) and the scenario
// suites. The spec list below is metadata only.

fs.mkdirSync(path.join(ROOT, 'artifacts'), { recursive: true });
fs.writeFileSync(path.join(ROOT, 'artifacts/generated-tests.json'), JSON.stringify({
  generatedAt: new Date().toISOString(),
  total: all.length,
  capabilities: catalog.capabilities.length,
  categories: CATEGORIES,
  tests: all,
  note: 'Spec metadata only. No Go stubs generated; real proof is the evidence gates.',
}, null, 1));

console.log(`Generated spec metadata for ${all.length} test specs across ${catalog.capabilities.length} capabilities`);
console.log(`Categories: ${CATEGORIES.join(', ')}`);
console.log('Output: artifacts/generated-tests.json');
console.log('No Go stubs generated (removed: they were t.Skip and counted as false evidence).');
