const c = require('./scenario-catalogue.json');
const subjects = [
  ['permission', /permission|authori[sz]ation|unauthori[sz]ed|forbidden|role\b|access control|who (may|can)|only .* (may|can)|entitled|privilege/i],
  ['isolation', /tenant|cross.organi[sz]|another organi[sz]|isolation|boundary/i],
  ['currency_fx', /currency|exchange rate|foreign exchange|\bfx\b|revaluation/i],
  ['payslip', /payslip|pay statement/i],
  ['tax_statutory', /\btax\b|paye|fica|futa|social security|\bnic\b|nssf|shif|nhif|pension|levy|statutory|withholding|contribution|remittance/i],
  ['time_leave', /\bleave\b|absence|attendance|timesheet|clock.?in|clock.?out|shift|roster|holiday|work schedule|overtime/i],
  ['payroll_inputs', /pay adjustment|adjustment|reimburs|expense claim|commission|equity|bonus|allowance|garnishment|loan/i],
  ['payroll_run', /pay run|payroll run|pay cycle|pay period|net pay|gross pay|salary|\bwage|payroll calculat|payroll amount|payment date|off.cycle|final settlement/i],
  ['invoice_ar', /invoice|customer|receivable|credit note|debit note|dunning|collection|statement of account/i],
  ['ap_bill', /supplier|\bbill\b|vendor|purchase order|payable|goods receipt|three.way/i],
  ['bank_payment', /\bbank\b|payment|receipt|disburs|reconcil|payout|refund|cash\b|petty cash/i],
  ['journal_gl', /journal|ledger|trial balance|double.entry|posting|chart of accounts|account balance|general ledger/i],
  ['close_period', /period close|month.end|year.end|closing|fiscal|close.*period|period.*close|lock.*period/i],
  ['fixed_asset', /fixed asset|depreciation|impairment|disposal|capitali[sz]|asset register/i],
  ['reporting', /report|financial statement|dashboard|analytics|budget|forecast|balance sheet|income statement|cash flow/i],
  ['filing', /filing|tax authority|statutory return|submission|revenue authority/i],
  ['agent_ai', /\bagent\b|\bai\b|assistant|automat|malicious instruction|prompt|machine learning/i],
  ['integration', /integration|\bapi\b|webhook|bank feed|\bimport\b|\bexport\b|\bsync|external system|interface/i],
  ['resilience', /concurren|simultaneous|race condition|retry|timeout|idempoten|backup|restore|failover|outage|crash|rollback|partial failure|recovery|interrupt|resilien/i],
  ['audit_trail', /\baudit\b|history|version|traceab|provenance|reconstruct|lineage/i],
  ['privacy_security', /privacy|secur|encrypt|breach|consent|retention|right to erasure|data subject|access log|tamper/i],
  ['notification', /notification|reminder|\bemail\b|\bsms\b|letter|correspondence|message/i],
  ['recruitment_hr', /recruit|candidate|applicant|succession|performance|appraisal|probation|onboard|offboard|terminat|rehire|hire\b|transfer|promotion|employment change|identity|employee record|employee data|workforce/i],
  ['org_structure', /legal entit|department|position|\bteam\b|branch|location|reporting line|headcount|organi[sz]ational unit|organi[sz]ation structure|subsidiar|org chart/i],
  ['employee_hr', /employee|worker|\bperson\b|people record|staff member|contractor|volunteer|trustee/i],
];
const actions = [
  ['reject', /reject|invalid|refuse|must fail|must not|prevent|block|negative|missing|required|duplicate|exceed|over.?limit|out of range|malformed|incorrect format|blank|empty|zero|unauthori[sz]ed|forbidden|denied|not permitted|cannot|can't|disallow/i],
  ['approve', /approv|sign.?off|segregation|self.approv|two.person|second approv|reviewer/i],
  ['post_lock', /\bpost(ed|ing)?\b|lock|closed period|reopen|\bclose\b|closing/i],
  ['calculate', /calculat|compute|deriv|determin|assess|round|prorat|\bcap\b|capping|threshold|band|formula|accru|allocat|convert/i],
  ['report', /report|statement|summar|reconcil|\btie\b|reconcil|disclose|present/i],
  ['pay', /\bpay\b|payment|disburse|receipt|settle|collect|refund/i],
  ['lifecycle', /creat|add\b|insert|update|edit|chang|delet|terminat|start\b|end\b|transfer|renew|cancel|void|archiv|restore|merge|split|assign|set\b|configure|maintain/i],
];
function cls(x) {
  const h = (x.title + ' ' + x.section).toLowerCase();
  let subj = 'general_other';
  for (const [k, re] of subjects) if (re.test(h)) { subj = k; break; }
  let act = 'behaviour';
  for (const [k, re] of actions) if (re.test(h)) { act = k; break; }
  return { subj, act };
}
const map = new Map();
for (const x of c) {
  const { subj, act } = cls(x);
  const key = x.module + '|' + subj + '|' + act;
  if (!map.has(key)) map.set(key, []);
  map.get(key).push(x);
}
console.log('classes', map.size);
const arr = [...map.entries()].sort((a, b) => b[1].length - a[1].length);
for (const [k, v] of arr.slice(0, 25)) console.log(v.length, k, '::', v[0].title.slice(0, 80));
const byMod = {};
for (const [k, v] of arr) { const m = k.split('|')[0]; byMod[m] = (byMod[m] || 0) + v.length; }
console.log(byMod);
