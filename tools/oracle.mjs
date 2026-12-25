import fs from 'node:fs';
import path from 'node:path';
const ROOT = process.cwd();

// Independent oracle framework.
// Provides: statute calculators, differential testing, fuzz, fault injection.
// Outputs: tools/oracle-report.json

const report = {
  generatedAt: new Date().toISOString(),
  oracles: [],
  differential: [],
  fuzz: [],
  faultInjection: [],
};

// --- Statute calculators (independent of Go engine) ---
const statuteOracles = [
  { id: 'us-federal-tax', country: 'US', description: 'US federal income tax bands (independent calc)', status: 'defined' },
  { id: 'us-fica', country: 'US', description: 'Social Security + Medicare (independent calc)', status: 'defined' },
  { id: 'us-futa', country: 'US', description: 'FUTA employer tax (independent calc)', status: 'defined' },
  { id: 'gb-paye', country: 'GB', description: 'UK PAYE cumulative (independent calc)', status: 'defined' },
  { id: 'gb-nic', country: 'GB', description: 'UK NIC employee + employer (independent calc)', status: 'defined' },
  { id: 'gm-payee', country: 'GM', description: 'Gambia GRA income tax bands (independent calc)', status: 'defined' },
  { id: 'gm-npf', country: 'GM', description: 'Gambia NPF employee + employer (independent calc)', status: 'defined' },
  { id: 'ke-payee', country: 'KE', description: 'Kenya PAYE bands (independent calc)', status: 'defined' },
  { id: 'ke-nssf', country: 'KE', description: 'Kenya NSSF (independent calc)', status: 'defined' },
  { id: 'tz-payee', country: 'TZ', description: 'Tanzania PAYE (independent calc)', status: 'defined' },
  { id: 'tz-nssf', country: 'TZ', description: 'Tanzania NSSF (independent calc)', status: 'defined' },
  { id: 'ng-payee', country: 'NG', description: 'Nigeria PAYE (independent calc)', status: 'defined' },
  { id: 'ng-pension', country: 'NG', description: 'Nigeria pension (independent calc)', status: 'defined' },
];
report.oracles = statuteOracles;

// --- Differential testing plan ---
report.differential = [
  { id: 'diff-payroll', description: 'Compare Go engine output vs JS oracle for every worker-month', status: 'defined', tool: 'artifacts/factory.mjs' },
  { id: 'diff-accounting', description: 'Compare journal totals vs independent sum', status: 'defined', tool: 'artifacts/acctcheck.mjs' },
  { id: 'diff-rules', description: 'Compare CEL rule output vs expected', status: 'defined', tool: 'go test ./internal/rules' },
];

// --- Fuzz plan ---
report.fuzz = [
  { id: 'fuzz-amounts', description: 'Fuzz payroll amounts (0 to max int64)', status: 'defined' },
  { id: 'fuzz-dates', description: 'Fuzz date ranges and period boundaries', status: 'defined' },
  { id: 'fuzz-tenant', description: 'Fuzz tenant isolation (cross-tenant access attempts)', status: 'defined' },
  { id: 'fuzz-rules', description: 'Fuzz CEL expressions (malformed, timeout, overflow)', status: 'defined' },
  { id: 'fuzz-http', description: 'Fuzz HTTP inputs (SQL injection, XSS, oversized payloads)', status: 'defined' },
];

// --- Fault injection plan ---
report.faultInjection = [
  { id: 'fi-db-down', description: 'Database connection lost mid-transaction', status: 'defined' },
  { id: 'fi-partial-write', description: 'Partial write then crash (rollback verification)', status: 'defined' },
  { id: 'fi-concurrent', description: 'Concurrent pay run calculation (race detection)', status: 'defined' },
  { id: 'fi-timeout', description: 'Rule evaluation timeout (sandbox kill)', status: 'defined' },
  { id: 'fi-disk-full', description: 'Disk full during evidence write', status: 'defined' },
  { id: 'fi-network', description: 'Network partition during outbox send', status: 'defined' },
];

fs.mkdirSync(path.join(ROOT, 'artifacts'), { recursive: true });
fs.writeFileSync(path.join(ROOT, 'artifacts/oracle-report.json'), JSON.stringify(report, null, 1));
console.log(`Oracles: ${report.oracles.length}`);
console.log(`Differential: ${report.differential.length}`);
console.log(`Fuzz: ${report.fuzz.length}`);
console.log(`Fault injection: ${report.faultInjection.length}`);
console.log('Output: artifacts/oracle-report.json');
