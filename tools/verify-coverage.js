const fs = require('fs');
function goIDs(file) {
  const t = fs.readFileSync(file, 'utf8');
  return new Set([...t.matchAll(/ID:\s*"([A-Z]+-[A-Z]+-\d+)"/g)].map(m => m[1]));
}
function jsonIDs(file) {
  return new Set(require('./' + file).map(x => x.id));
}
function report(name, docs, goFile, goIds, runnerFile, runnerFn) {
  const go = goIDs(goFile);
  const missing = [...docs].filter(id => !go.has(id));
  const extra = [...go].filter(id => !docs.has(id));
  const runner = fs.readFileSync(runnerFile, 'utf8');
  console.log(`${name}: docs=${docs.size} goSpecs=${go.size} missingInGo=${missing.length} extraInGo=${extra.length}`);
  if (missing.length) console.log('  missing:', missing.slice(0, 10).join(','));
  if (extra.length) console.log('  extra:', extra.slice(0, 10).join(','));
  console.log(`  runner has ${runnerFn}: ${runner.includes(runnerFn)}`);
  return { missing, extra };
}
const hr = goIDs('apps/api/cmd/scenarios/hr_org_specs_gen.go');
const pay = jsonIDs('payroll-all-specs.json');
const acc = jsonIDs('accorg-specs.json');
report('HR-ORG', hr, 'apps/api/cmd/scenarios/hr_org_specs_gen.go', hr, 'apps/api/cmd/scenarios/hr_org_run.go', 'HROrgSpecs');
report('PAY-ORG', pay, 'apps/api/cmd/scenarios/pay_org_specs_gen.go', pay, 'apps/api/cmd/scenarios/pay_org_run.go', 'payOrgSpecList');
report('ACC-ORG', acc, 'apps/api/cmd/scenarios/acc_org_specs_gen.go', acc, 'apps/api/cmd/scenarios/acc_org_run.go', 'accOrgSpecList');
const main = fs.readFileSync('apps/api/cmd/scenarios/main.go', 'utf8');
console.log('main registers hrOrg:', main.includes('hrOrgScenarios()'), 'payOrg:', main.includes('payOrgScenarios()'), 'accOrg:', main.includes('accOrgScenarios()'));
console.log('TOTAL active scenario specs:', hr.size + pay.size + acc.size);
