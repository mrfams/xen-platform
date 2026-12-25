import fs from 'node:fs';
import path from 'node:path';
const ROOT = process.cwd();

// Factor dimensions for test profile generation.
const FACTORS = {
  country: ['US', 'GB', 'GM', 'KE', 'TZ', 'NG', 'GH', 'ZZ'],
  companyType: ['clinic', 'firm', 'staffless', 'churn', 'contractor-heavy', 'multi-entity', 'zero-tax'],
  workerType: ['salary', 'hourly', 'contractor', 'expat', 'on-call', 'intern', 'temporary'],
  payFrequency: ['weekly', 'biweekly', 'semimonthly', 'monthly'],
  permissionLevel: ['owner', 'admin', 'manager', 'member', 'viewer', 'agent'],
  packInstalled: [true, false],
  entityCount: [1, 2, 3],
  currency: ['USD', 'GBP', 'GMD', 'KES', 'TZS', 'NGN', 'GHS'],
};

function cartesian(factors, keys) {
  if (keys.length === 0) return [{}];
  const [head, ...rest] = keys;
  const sub = cartesian(factors, rest);
  const out = [];
  for (const v of factors[head]) {
    for (const s of sub) out.push({ [head]: v, ...s });
  }
  return out;
}

const keys = Object.keys(FACTORS);
const allProfiles = cartesian(FACTORS, keys);

// Deduplicate: country must match currency, packInstalled must be consistent.
const valid = allProfiles.filter(p => {
  const countryCurrency = { US:'USD', GB:'GBP', GM:'GMD', KE:'KES', TZ:'TZS', NG:'NGN', GH:'GHS', ZZ:'USD' };
  if (countryCurrency[p.country] && countryCurrency[p.country] !== p.currency) return false;
  // no-pack countries don't have a pack
  const hasPack = ['US','GB','GM','KE','TZ','NG'].includes(p.country);
  if (p.packInstalled && !hasPack) return false;
  if (!p.packInstalled && hasPack && p.companyType !== 'staffless') return false;
  return true;
});

// Cap to a manageable set for CI (full matrix is huge).
const MAX = 200;
const profiles = valid.slice(0, MAX);

const matrix = {
  generatedAt: new Date().toISOString(),
  factorDimensions: Object.keys(FACTORS),
  factorValues: FACTORS,
  totalCombinations: allProfiles.length,
  validCombinations: valid.length,
  selectedProfiles: profiles.length,
  profiles: profiles.map((p, i) => ({ id: `profile-${i}`, ...p })),
};

fs.mkdirSync(path.join(ROOT, 'artifacts'), { recursive: true });
fs.writeFileSync(path.join(ROOT, 'artifacts/factor-matrix.json'), JSON.stringify(matrix, null, 1));
console.log(`Factor matrix: ${Object.keys(FACTORS).length} dimensions`);
console.log(`Total combinations: ${allProfiles.length}`);
console.log(`Valid combinations: ${valid.length}`);
console.log(`Selected profiles: ${profiles.length}`);
console.log('Output: artifacts/factor-matrix.json');
