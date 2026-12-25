const fs = require('fs');
const path = require('path');

function sections(file, idRe, implicitRe) {
  const t = fs.readFileSync(file, 'utf8').replace(/\r/g, '');
  const lines = t.split('\n');
  let cur = '(none)', counts = {};
  const ids = [];
  for (const line of lines) {
    const hm = line.match(/^#{2,4}\s+(.+)$/);
    if (hm) {
      const s = hm[1].replace(/`/g, '').trim();
      if (!/^(Scenario IDs|Scenarios|Batch range|IDs|Range)/i.test(s) && !/^PAYROLL PROGRAMME|^ACCOUNTING/i.test(s)) cur = s;
      continue;
    }
    let m = line.match(idRe);
    if (!m && implicitRe) m = line.match(implicitRe);
    if (m) {
      counts[cur] = (counts[cur] || 0) + 1;
      ids.push(m[1]);
    }
  }
  return { lines: lines.length, ids, counts };
}

console.log('===== PAYROLL 5-21');
for (let b = 5; b <= 21; b++) {
  const f = `docs/scenarios/Payroll/PAYROLL PROGRAMME batch ${b}.md`;
  const r = sections(f,
    /^\s*(?:\d+\.\s*)?[\*`]*\*{0,2}PAY-ORG-(\d+)\*{0,2}[\*`]*\s*[—–-]/,
    /^\s*(\d{4,5})\.\s+\S/);
  console.log(`\n## PAY batch ${b}: ${r.ids.length} scenarios, ${Object.keys(r.counts).length} secs`);
  for (const [s, n] of Object.entries(r.counts)) console.log(`   ${n}  ${s}`);
}

console.log('\n===== ACCOUNTING 1-19');
for (let b = 1; b <= 19; b++) {
  const f = `docs/scenarios/Accounting and Finance/ACCOUNTING & FINANCE — BATCH ${b}.md`;
  const r = sections(f,
    /^\s*(?:\d+\.\s*)?(?:###?\s*)?[\*`]*\*{0,2}ACC-ORG-(\d+)\*{0,2}[\*`]*\s*[—–-]/,
    /^\s*(\d{4,5})\.\s+\S/);
  console.log(`\n## ACC batch ${b}: ${r.ids.length} scenarios, ${Object.keys(r.counts).length} secs`);
  for (const [s, n] of Object.entries(r.counts)) console.log(`   ${n}  ${s}`);
}
