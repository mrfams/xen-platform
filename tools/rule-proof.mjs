import fs from 'node:fs';
import path from 'node:path';
const ROOT = process.cwd();

const report = {
  generatedAt: new Date().toISOString(),
  traceAssertions: [],
  sandboxChecks: [],
  ruleCoverage: {},
};

report.traceAssertions = [
  { id: 'trace-eval', description: 'Every rule evaluation emits a trace with inputs, outputs, and duration', status: 'defined' },
  { id: 'trace-version', description: 'Trace records the exact rule version used', status: 'defined' },
  { id: 'trace-scope', description: 'Trace records which scope level matched', status: 'defined' },
  { id: 'trace-determinism', description: 'Same inputs produce identical trace', status: 'defined' },
  { id: 'trace-audit', description: 'Trace is persisted to audit_log for every payroll calc', status: 'defined' },
];

report.sandboxChecks = [
  { id: 'sandbox-no-io', description: 'CEL expressions cannot perform I/O', status: 'defined' },
  { id: 'sandbox-timeout', description: 'Expression exceeding timeout is killed', status: 'defined' },
  { id: 'sandbox-memory', description: 'Expression exceeding memory limit is killed', status: 'defined' },
  { id: 'sandbox-no-globals', description: 'No access to global functions beyond allowlist', status: 'defined' },
  { id: 'sandbox-typed', description: 'All inputs and outputs are typed', status: 'defined' },
  { id: 'sandbox-deterministic', description: 'No random or time-dependent functions', status: 'defined' },
];

// Read rule test evidence if available
let ruleEvidence = {};
try { ruleEvidence = JSON.parse(fs.readFileSync(path.join(ROOT, 'artifacts/pack-rule-evidence.json'), 'utf8')); } catch {}
report.ruleCoverage = {
  packsTested: (ruleEvidence.packs || []).length,
  linesTested: (ruleEvidence.packs || []).reduce((n, p) => n + (p.lines || []).length, 0),
  source: 'artifacts/pack-rule-evidence.json',
};

fs.mkdirSync(path.join(ROOT, 'artifacts'), { recursive: true });
fs.writeFileSync(path.join(ROOT, 'artifacts/rule-proof-report.json'), JSON.stringify(report, null, 1));
console.log(`Trace assertions: ${report.traceAssertions.length}`);
console.log(`Sandbox checks: ${report.sandboxChecks.length}`);
console.log(`Rule coverage: ${report.ruleCoverage.linesTested} lines across ${report.ruleCoverage.packsTested} packs`);
console.log('Output: artifacts/rule-proof-report.json');
