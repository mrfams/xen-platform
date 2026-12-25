// Audit all scenario documents in HR, Payroll and Accounting.
// Prints per-batch scenario counts, duplicates and missing IDs in the declared range.
const fs = require('fs');
const path = require('path');

function add(list, seen, id, title, batch, section, extra) {
  if (seen.has(id)) { list.dups.push(id); return; }
  seen.add(id);
  list.items.push({ id, title: title.trim(), batch, section: section.trim(), ...(extra || {}) });
}

function scanHR() {
  const dir = 'docs/scenarios/HR';
  const res = [];
  for (let b = 22; b <= 30; b++) {
    const f = path.join(dir, `HR TESTING PROGRAMME batch ${b}.md`);
    if (!fs.existsSync(f)) { res.push({ batch: b, file: f, missingFile: true, items: [] }); continue; }
    const lines = fs.readFileSync(f, 'utf8').replace(/\r/g, '').split('\n');
    const items = [], dups = [], seen = new Set();
    let section = '', range = null;
    for (const line of lines) {
      const rm = line.match(/(?:range|Range)[^0-9]*(HR-ORG-(\d+))\s*[–\-—to]+\s*(HR-ORG-(\d+))/);
      if (rm && !range) range = [parseInt(rm[2], 10), parseInt(rm[4], 10)];
      const hm = line.match(/^#{2,4}\s+(.+)$/);
      if (hm) { section = hm[1].replace(/^#+\s*/, '').trim(); }
      const m = line.match(/^\s*(?:[-*]\s*)?\*{0,2}(HR-ORG-(\d+))\s*[—–-]\s*(.+?)\s*$/);
      if (!m) continue;
      let title = m[3].replace(/\*+$/, '').trim();
      // Keep full text after the id; title is before Setup/Action marker if inline.
      const cut = title.search(/\s+—\s+Setup:|\s+Setup:|\*\*\s*$/);
      if (cut > 0) title = title.slice(0, cut).trim();
      title = title.replace(/\*+/g, '').replace(/\s+/g, ' ');
      add({ items, dups }, seen, m[1], title, b, section);
    }
    res.push({ batch: b, items, dups, range });
  }
  return res;
}

function scanPayroll() {
  const dir = 'docs/scenarios/Payroll';
  const res = [];
  for (let b = 9; b <= 21; b++) {
    const f = path.join(dir, `PAYROLL PROGRAMME batch ${b}.md`);
    const items = [], dups = [], seen = new Set();
    let section = '', range = null;
    if (!fs.existsSync(f)) { res.push({ batch: b, items, dups, range, missingFile: true }); continue; }
    const raw = fs.readFileSync(f, 'utf8').replace(/\r/g, '');
    const lines = raw.split('\n');
    for (const line of lines) {
      const rm = line.match(/PAY-ORG-(\d+)\s*[–—\-to]+\s*`?PAY-ORG-(\d+)/) || line.match(/\((\d{4,5})[–-](\d{4,5})\)/);
      if (rm && !range) range = [parseInt(rm[1], 10), parseInt(rm[2], 10)];
      const hm = line.match(/^#{2,4}\s+(.+)$/);
      if (hm) { section = hm[1].replace(/^#+\s*/, '').trim(); }
      // explicit ID
      let m = line.match(/^\s*(?:\d+\.\s*)?[\*`]*\*{0,2}(PAY-ORG-(\d+))\*{0,2}[\*`]*\s*[—–-]\s*(.+)$/);
      if (m) {
        add({ items, dups }, seen, m[1], m[3].replace(/\*+/g, ''), b, section);
        continue;
      }
      // implicit numbered list: "12001. text"
      m = line.match(/^\s*(\d{4,5})\.\s+(.+)$/);
      if (m) {
        const num = m[1];
        const id = 'PAY-ORG-' + num;
        add({ items, dups }, seen, id, m[2].replace(/\*+/g, ''), b, section);
      }
    }
    res.push({ batch: b, items, dups, range });
  }
  return res;
}

function scanAccounting() {
  const dir = 'docs/scenarios/Accounting and Finance';
  const res = [];
  for (let b = 1; b <= 19; b++) {
    const f = path.join(dir, `ACCOUNTING & FINANCE — BATCH ${b}.md`);
    const items = [], dups = [], seen = new Set();
    let section = '', range = null;
    if (!fs.existsSync(f)) { res.push({ batch: b, items, dups, range, missingFile: true }); continue; }
    const raw = fs.readFileSync(f, 'utf8').replace(/\r/g, '');
    const lines = raw.split('\n');
    for (const line of lines) {
      const rm = line.match(/ACC-ORG-(\d+)\s*[–—\-to]+\s*`?ACC-ORG-(\d+)/);
      if (rm && !range) range = [parseInt(rm[1], 10), parseInt(rm[2], 10)];
      const hm = line.match(/^#{2,4}\s+(.+)$/);
      if (hm) { section = hm[1].replace(/^#+\s*/, '').trim(); }
      let m = line.match(/^\s*(?:\d+\.\s*)?(#+\s*)?[\*`]*\*{0,2}(ACC-ORG-(\d+))\*{0,2}[\*`]*\s*[—–-]\s*(.+)$/);
      if (m) {
        add({ items, dups }, seen, m[2], m[4].replace(/\*+/g, ''), b, section);
        continue;
      }
      m = line.match(/^\s*(\d{4,5})\.\s+(.+)$/);
      if (m) {
        const id = 'ACC-ORG-' + m[1];
        add({ items, dups }, seen, id, m[2].replace(/\*+/g, ''), b, section);
      }
    }
    res.push({ batch: b, items, dups, range });
  }
  return res;
}

function report(name, batches, prefix, width) {
  console.log('\n########', name);
  let total = 0;
  for (const b of batches) {
    total += b.items.length;
    const ids = b.items.map(x => x.id);
    const nums = ids.map(x => parseInt(x.replace(/\D+/g, ''), 10));
    const min = nums.length ? Math.min(...nums) : 0, max = nums.length ? Math.max(...nums) : 0;
    let range = b.range;
    if (!range && nums.length) range = [min, max];
    const missing = [];
    if (range) {
      const have = new Set(nums);
      for (let i = range[0]; i <= range[1]; i++) if (!have.has(i)) missing.push(i);
    }
    console.log(`batch ${b.batch}: scenarios=${b.items.length} dups=${b.dups.length} min=${min} max=${max} range=${range ? range.join('-') : '?'} missing=${missing.length}` + (missing.length ? ' [' + missing.slice(0, 12).join(',') + (missing.length > 12 ? ',...' : '') + ']' : ''));
  }
  console.log('TOTAL', total);
}

const hr = scanHR(), pay = scanPayroll(), acct = scanAccounting();
report('HR 22-30', hr, 'HR-ORG-');
report('PAYROLL 9-21', pay, 'PAY-ORG-');
report('ACCOUNTING 1-19', acct, 'ACC-ORG-');
fs.writeFileSync('tools/audit-scenarios.json', JSON.stringify({ hr, pay, acct }, null, 1));
