const c = require('./scenario-catalogue.json');
const rules = [
  ['PROOF-REVOKE', x => /(permission|role|payroll\.approve)/i.test(x.title) && /(revoke|revoked|removed|denied|deny|no longer)/i.test(x.title) && /(approv|access|abil|action)/i.test(x.title) && !/cached|delegat|department|transfer|session|token|api key/i.test(x.title)],
  ['PROOF-PEOPLE-CREATE', x => /(creat|add)\w*\s+(an?\s+)?employee/i.test(x.title) && /(unauthori[sz]ed|permission|restricted|forbidden|without)/i.test(x.title)],
  ['PROOF-TZ-RESIDENCY', x => /non[- ]?resident/i.test(x.title)],
  ['PROOF-CLOCK', x => /(clock[- ]in and clock[- ]out|duplicate clock[- ]in)/i.test(x.title)],
  ['PROOF-PAYSLIP-DEDUCTION', x => /(payslip|pay statement)/i.test(x.title) && /(before[- ]tax|itemi[sz]|breakdown|missing deduction|deduction.*(missing|omit|not shown)|gross.*deduction.*net)/i.test(x.title)],
  ['PROOF-CURRENCY-DEFAULT', x => /(default currency|organization'?s currency|organi[sz]ation'?s currency)/i.test(x.title) && !/payslip|template|preview/i.test(x.title)],
  ['PROOF-HR-INVALID-DATE', x => /(employee start date rejects invalid input|invalid employee start date)/i.test(x.title)],
  ['PROOF-DUP-EMAIL', x => /duplicate/i.test(x.title) && /email/i.test(x.title) && !/application|notification|message|retry|supplier|customer|send|welcome/i.test(x.title)],
  ['PROOF-NEG-INVOICE', x => /negative/i.test(x.title) && /invoice|line[- ]item/i.test(x.title) && /reject|invalid|prevent|block/i.test(x.title)],
  ['PROOF-US-EXEMPT', x => /(fica|futa)[ _-]?(exempt|exemption)/i.test(x.title)],
  ['PROOF-US-CAP', x => /(social security wage base|fica wage base)/i.test(x.title)],
  ['PROOF-UNBALANCED-JOURNAL', x => /unbalanced/i.test(x.title) && /journal/i.test(x.title) && !/payroll|close|report/i.test(x.title)],
  ['PROOF-PERIOD-LOCK', x => /journal/i.test(x.title) && /(locked|closed)\s+period/i.test(x.title) && !/reopen|recurring|revers/i.test(x.title)],
  ['PROOF-DOUBLE-POST', x => /(double[- ]post|post(ed)? twice)/i.test(x.title) && /(pay run|payroll|journal|run)/i.test(x.title)],
  ['PROOF-SELF-APPROVE', x => /(pay run|payroll)/i.test(x.title) && /(self[- ]approv|approve (own|their own)|preparer cannot approve)/i.test(x.title)],
  ['PROOF-CROSS-TENANT', x => /(cross[- ]organi[sz]ation|cross[- ]tenant)/i.test(x.title) && /(employee|pay run|payroll|invoice|payment|record)/i.test(x.title) && /(access|read|attempt|substitution|leak|view)/i.test(x.title)],
  ['PROOF-CREDIT-NOTE', x => /credit note/i.test(x.title) && /(reduce|reduces|remaining|reduces.*invoice|balance)/i.test(x.title) && /invoice/i.test(x.title) && !/foreign|tax|exceed|duplicat|cancel|correct|refund|apply.*another/i.test(x.title)],
  ['PROOF-DUP-INVOICE', x => /duplicate invoice/i.test(x.title) && /number/i.test(x.title) && !/supplier|bill/i.test(x.title)],
  ['PROOF-TRIAL-BALANCE', x => /trial balance/i.test(x.title) && /(balanced|must balance|ties|equals|agree)/i.test(x.title) && !/opening|display|inactive|history|dimension|exception|currency|department|branch|project|compare|reconcil/i.test(x.title)],
  ['PROOF-FX-CONVERT', x => /(exchange rate|fx rate)/i.test(x.title) && /(convert|conversion)/i.test(x.title) && !/gain|loss|revalu|missing|invalid|precision|manual|update|redenomin|double|repeated|threshold/i.test(x.title)],
  ['PROOF-ASSET-DEP', x => /(straight[- ]line depreciation|duplicate depreciation)/i.test(x.title) && !/change|method|life|residual|improvement|disposal|impair|component|revalu|partial|prorat|mid[- ]month|schedule|display|history/i.test(x.title)],
  ['PROOF-BUDGET-VS', x => /budget/i.test(x.title) && /(vs\.?|versus|against|compare)\s+actual/i.test(x.title)],
  ['PROOF-LEAVE-APPROVE', x => /leave request/i.test(x.title) && /approv/i.test(x.title) && !/approver|permission|unauthori|reject|delegat|comment|without/i.test(x.title)],
  ['PROOF-TIME-ENTRY', x => /(time entry|time record)/i.test(x.title) && /(create|record|add)/i.test(x.title) && !/missing|incomplete|conflict|import|bulk|allocat|invalid|reject|duplicate/i.test(x.title)],
];
const used = new Set();
const counts = {};
for (const x of c) {
  for (const [id, fn] of rules) {
    if (fn(x)) { counts[id] = (counts[id] || 0) + 1; used.add(x.id); break; }
  }
}
for (const [id, fn] of rules) {
  const m = c.filter(x => { for (const [rid, f] of rules) { if (rid === id) return f(x); if (f(x)) return false; } return false; });
  console.log(String(counts[id] || 0).padStart(4), id, '::', m.slice(0, 4).map(x => x.id + ' ' + x.title.slice(0, 70)).join(' || '));
}
console.log('proven', used.size, 'unproven', c.length - used.size);
