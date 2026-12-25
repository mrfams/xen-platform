// Build the complete scenario catalogue for the launch audit.
// Sources: three generated spec JSON files plus the legacy b1..b9 Go scenario files.
const fs = require('fs');
const path = require('path');

const out = [];
const seen = new Set();
function add(module, id, title, section, batch, sec, source) {
  if (seen.has(id)) return;
  seen.add(id);
  out.push({ id, module, title: String(title || '').trim(), section: String(section || '').trim(), batch: batch || 0, sec: sec || '', source });
}

function unquote(s) {
  return s.replace(/\\"/g, '"').replace(/\\n/g, ' ').replace(/\\\\/g, '\\');
}

// HR-ORG specs live in the generated Go file (15,000 entries). hr_specs.json
// is older and has only 14,600, so the Go file is the catalogue source of truth.
const hrGo = fs.readFileSync('apps/api/cmd/scenarios/hr_org_specs_gen.go', 'utf8');
const hrRe = /\{ID:\s*"(HR-ORG-\d+)",\s*Title:\s*"((?:[^"\\]|\\.)*)",\s*Section:\s*"((?:[^"\\]|\\.)*)",\s*Batch:\s*(\d+)/g;
let hm;
while ((hm = hrRe.exec(hrGo))) add('HR', hm[1], unquote(hm[2]), unquote(hm[3]), parseInt(hm[4], 10), '', 'HR-ORG');
const pay = JSON.parse(fs.readFileSync('tools/payroll-all-specs.json', 'utf8'));
for (const s of pay) add('PAY', s.id, s.title, s.section, s.batch, s.sec, 'PAY-ORG');
const acc = JSON.parse(fs.readFileSync('tools/accorg-specs.json', 'utf8'));
for (const s of acc) add('ACC', s.id, s.title, s.section, s.batch, s.sec, 'ACC-ORG');

const dir = 'apps/api/cmd/scenarios';
const files = fs.readdirSync(dir).filter(f => /^b\d.*\.go$/.test(f)).sort();
for (const f of files) {
  const raw = fs.readFileSync(path.join(dir, f), 'utf8');
  // {"ID", "Title", ...} at the start of a scenario or spec literal.
  const re = /\{"([A-Z][A-Z0-9]*-\d+)",\s*"((?:[^"\\]|\\.)*)"(?:,\s*"((?:[^"\\]|\\.)*)")?/g;
  let m;
  while ((m = re.exec(raw))) {
    const id = m[1];
    const title = unquote(m[2]);
    let section = '';
    if (/specs_gen\.go$/.test(f) && m[3] !== undefined) section = unquote(m[3]);
    let module = 'OPS';
    if (/^HR-/.test(id)) module = 'HR';
    else if (/^PAY-/.test(id)) module = 'PAY';
    else if (/^(ACC|AP|AR|AG|CASE|CASH|BANK|EXP|TAX|XAP|CLOSE|COMP|LIFE|INT|EXT|COM|ORG)-/.test(id)) {
      // Accounting-side legacy scenarios.
      module = /^(COMP|LIFE|OPS|COM|ORG)-/.test(id) ? 'HR' : 'ACC';
    }
    add(module, id, title, section, 0, '', f.replace(/\.go$/, ''));
  }
}

fs.writeFileSync('tools/scenario-catalogue.json', JSON.stringify(out, null, 1));
const byMod = {};
for (const x of out) byMod[x.module] = (byMod[x.module] || 0) + 1;
console.log('catalogue entries:', out.length, byMod);
