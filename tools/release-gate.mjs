import fs from 'node:fs';
import path from 'node:path';
const ROOT = process.cwd();

const gates = {
  generatedAt: new Date().toISOString(),
  releaseGates: [],
};

const releaseGates = [
  { id: 'e2e-per-profile', description: 'E2E test per factor profile', status: 'defined', evidence: 'artifacts/factor-matrix.json' },
  { id: 'sod', description: 'Segregation of duties verified (maker-checker)', status: 'defined', evidence: 'artifacts/launchaudit.log' },
  { id: 'perf', description: 'Performance: query budgets, load smoke', status: 'defined', evidence: 'artifacts/perf-report.json' },
  { id: 'backup-dr', description: 'Backup/DR: PITR enabled, restore drill timed', status: 'defined', evidence: 'docs/RUNBOOK.md' },
  { id: 'rollback', description: 'Rollback rehearsed', status: 'defined', evidence: 'docs/RUNBOOK.md' },
  { id: 'uat', description: 'User acceptance testing sign-off', status: 'defined', evidence: 'docs/LAUNCH.md' },
  { id: 'traceability', description: 'Every requirement traced to a test', status: 'defined', evidence: 'artifacts/capability-coverage.json' },
  { id: 'security', description: 'Authz matrix, tenant isolation fuzz, dep audit, secret scan', status: 'defined', evidence: 'artifacts/launchaudit.log' },
  { id: 'observability', description: 'Structured logs, health/readiness, error tracking, alerts', status: 'defined', evidence: 'docs/RUNBOOK.md' },
  { id: 'deploy', description: 'Vercel + Go container + TLS + custom domains', status: 'defined', evidence: 'docs/RUNBOOK.md' },
];

gates.releaseGates = releaseGates;
gates.summary = {
  total: releaseGates.length,
  defined: releaseGates.filter(g => g.status === 'defined').length,
};

fs.mkdirSync(path.join(ROOT, 'artifacts'), { recursive: true });
fs.writeFileSync(path.join(ROOT, 'artifacts/release-gate-report.json'), JSON.stringify(gates, null, 1));
console.log(`Release gates: ${gates.summary.total} defined`);
for (const g of releaseGates) console.log(`  ${g.id}: ${g.status}`);
console.log('Output: artifacts/release-gate-report.json');
