import fs from "fs";
const BASE = process.env.API_URL || "http://localhost:8080";
const stamp = Date.now().toString(36);
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
let checks = 0;
const failures = [];
const notes = [];
const stats = { orgs: 0, employees: 0, payRuns: 0, invoices: 0, journals: 0 };
async function req(method, path, token, body) {
  for (let attempt = 0; attempt < 4; attempt++) {
    const headers = {};
    if (token) headers.Authorization = "Bearer " + token;
    if (body !== undefined) headers["Content-Type"] = "application/json";
    const res = await fetch(BASE + path, { method, headers, body: body !== undefined ? JSON.stringify(body) : undefined });
    const text = await res.text();
    let json = null;
    try { json = text ? JSON.parse(text) : null; } catch { json = { raw: text }; }
    if (res.status === 429) { await sleep(700); continue; }
    return { status: res.status, json, text };
  }
  return { status: 429, json: null, text: "rate limited" };
}
const ok2 = (r) => r.status >= 200 && r.status < 300;
function check(scenario, category, name, cond, expected, actual, severity = "medium") {
  checks++;
  if (!cond) failures.push({ scenario, category, name, expected: expected === undefined ? "" : String(expected).slice(0, 500), actual: actual === undefined ? "" : String(actual).slice(0, 500), severity });
  return !!cond;
}
function note(scenario, category, text) { notes.push({ scenario, category, text }); }
const countries = [
  { code: "US", pack: "us", country: "US", currency: "USD", baseAnnual: 6000000, expected: { gross: 500000, federal: 43467, fica: 38250, net: 418283, employer: 41250 } },
  { code: "UK", pack: "uk", country: "GB", currency: "GBP", baseAnnual: 12000000, expected: { gross: 1000000, federal: 295267, fica: 43198, net: 661535 } },
  { code: "GM", pack: "gm", country: "GM", currency: "GMD", baseAnnual: 600000000, expected: { gross: 50000000, federal: 12383270, fica: 2500000, net: 35116730, employer: 7500000 } },
  { code: "KE", pack: "ke", country: "KE", currency: "KES", baseAnnual: 120000000, expected: { gross: 10000000, federal: 1930835, pretax: 1025000, net: 7044165, employer: 755000 } },
  { code: "TZ", pack: "tz", country: "TZ", currency: "TZS", baseAnnual: 2400000000, expected: { gross: 200000000, federal: 36800000, state: 6000000, net: 137200000, employer: 34000000 } },
  { code: "NG", pack: "ng", country: "NG", currency: "NGN", baseAnnual: 1200000000, expected: { gross: 100000000, federal: 14810000, state: 2500000, pretax: 8000000, net: 74690000, employer: 11000000 } },
];
const orgs = [];
async function createEmployee(token, tag, data) { const r = await req("POST", "/v1/employees", token, data); if (ok2(r) && r.json?.id) stats.employees++; return r; }
async function addTerm(token, empId, kind, amount, freq, from, fte = "1", hours = "80") { return req("POST", "/v1/employees/terms", token, { employee_id: empId, kind, amount_cents: amount, hours_per_period: hours, fte, pay_frequency: freq, effective_from: from }); }
async function createRun(token, label, ps, pe, pay) { const r = await req("POST", "/v1/pay-runs", token, { label, period_start: ps, period_end: pe, pay_date: pay }); if (ok2(r)) stats.payRuns++; return r; }
async function approveAndPost(adminTok, ownerId, runId) { const a = await req("POST", `/v1/pay-runs/${runId}/approve`, adminTok, { second_approver_id: ownerId }); const p = await req("POST", `/v1/pay-runs/${runId}/post`, adminTok, {}); return { a, p }; }
async function runCountry(cfg) {
  const tag = `${cfg.code}-${stamp}`;
  const sc = (name) => `${cfg.code}:${name}`;
  const su = await req("POST", "/v1/auth/signup", null, { email: `sc-${cfg.code.toLowerCase()}-${stamp}@example.com`, password: "DemoPass123!", name: `${cfg.code} Owner` });
  check(sc("signup"), "setup", "signup succeeds", ok2(su) && !!su.json?.token, "200/201 with token", `${su.status} ${su.text.slice(0, 160)}`, "high");
  if (!ok2(su) || !su.json?.token) return;
  const owner = su.json.token, ownerId = su.json.user_id;
  const org = await req("POST", "/v1/organizations", owner, { name: `${cfg.code} Scenario Co ${stamp}`, org_type: "company", country: cfg.country, currency: cfg.currency, timezone: "UTC" });
  check(sc("org"), "setup", "create organization", ok2(org) && !!org.json?.id, "201 id", `${org.status} ${org.text.slice(0, 160)}`, "high");
  if (!ok2(org)) return;
  stats.orgs++;
  const tenantId = org.json.id;
  const pack = await req("POST", `/v1/packs/${cfg.pack}/install`, owner, {});
  check(sc("pack"), "setup", `install ${cfg.pack} pack`, ok2(pack), "200", `${pack.status} ${pack.text.slice(0, 160)}`, "high");
  const mk = async (label, data, term) => {
    const r = await createEmployee(owner, label, data);
    check(sc(`emp:${label}`), "hr", `create employee ${label}`, ok2(r) && !!r.json?.id, "201", `${r.status} ${r.text.slice(0, 160)}`, "high");
    if (!ok2(r) || !r.json?.id) return null;
    if (term) { const t = await addTerm(owner, r.json.id, term.kind || "salary", term.amount, term.freq || "monthly", term.from || "2026-01-01", term.fte || "1", term.hours || "80"); check(sc(`term:${label}`), "payroll", `add term ${label}`, ok2(t), "201", `${t.status} ${t.text.slice(0, 160)}`, "high"); }
    return r.json.id;
  };
  const base = await mk("base", { first_name: "Base", last_name: "Worker", email: `base-${tag}@example.com`, job_title: "Engineer", start_date: "2026-01-01", status: "active" }, { amount: cfg.baseAnnual });
  const low = await mk("low", { first_name: "Low", last_name: "Worker", email: `low-${tag}@example.com`, job_title: "Assistant", start_date: "2026-01-01" }, { amount: Math.round(cfg.baseAnnual / 10) });
  const high = await mk("high", { first_name: "High", last_name: "Worker", email: `high-${tag}@example.com`, job_title: "Director", start_date: "2026-01-01" }, { amount: cfg.baseAnnual * 5 });
  const part = await mk("part", { first_name: "Part", last_name: "Worker", email: `part-${tag}@example.com`, job_title: "Analyst", start_date: "2026-01-01" }, { amount: cfg.baseAnnual, fte: "0.5" });
  const midStart = await mk("midstart", { first_name: "Mid", last_name: "Start", email: `midstart-${tag}@example.com`, job_title: "Worker", start_date: "2026-01-15" }, { amount: cfg.baseAnnual, from: "2026-01-15" });
  const midExit = await mk("midexit", { first_name: "Mid", last_name: "Exit", email: `midexit-${tag}@example.com`, job_title: "Worker", start_date: "2025-01-01" }, { amount: cfg.baseAnnual, from: "2025-01-01" });
  if (midExit) { const tr = await req("POST", `/v1/employees/${midExit}/terminate`, owner, { end_date: "2026-01-10" }); check(sc("terminate-midexit"), "hr", "terminate mid-month employee", ok2(tr), "200", `${tr.status} ${tr.text.slice(0, 160)}`, "high"); }
  const hourly = await mk("hourly", { first_name: "Hourly", last_name: "Worker", email: `hourly-${tag}@example.com`, job_title: "Support", start_date: "2026-01-01" }, { kind: "hourly", amount: 2500, hours: "80", freq: "monthly" });
  const contractor = await mk("contractor", { first_name: "Contract", last_name: "Worker", email: `contractor-${tag}@example.com`, job_title: "Consultant", worker_type: "contractor", start_date: "2026-01-01" }, { amount: cfg.baseAnnual });
  const nonCitizen = await mk("noncitizen", { first_name: "Non", last_name: "Citizen", email: `noncitizen-${tag}@example.com`, job_title: "Engineer", nationality: "Non-citizen", work_permit_ref: "WP-001", work_permit_expiry: "2027-01-01", start_date: "2026-01-01" }, { amount: cfg.baseAnnual }, { strict: true });
  const future = await mk("future", { first_name: "Future", last_name: "Hire", email: `future-${tag}@example.com`, job_title: "Worker", start_date: "2026-03-01" }, { amount: cfg.baseAnnual, from: "2026-03-01" });
  const termBefore = await mk("termbefore", { first_name: "Old", last_name: "Worker", email: `termbefore-${tag}@example.com`, job_title: "Worker", start_date: "2025-01-01" }, { amount: cfg.baseAnnual, from: "2025-01-01" });
  if (termBefore) await req("POST", `/v1/employees/${termBefore}/terminate`, owner, { end_date: "2025-12-31" });
  const noTerm = await mk("noterm", { first_name: "No", last_name: "Term", email: `noterm-${tag}@example.com`, job_title: "Worker", start_date: "2026-01-01" }, null);
  const taxEmps = {};
  for (const [key, flags] of Object.entries({ fed: { fed_exempt: true }, fica: { fica_exempt: true }, state: { state_exempt: true }, futa: { futa_exempt: true }, all: { fed_exempt: true, fica_exempt: true, state_exempt: true, futa_exempt: true } })) {
    const id = await mk(`tax-${key}`, { first_name: "Tax", last_name: key, email: `tax-${key}-${tag}@example.com`, job_title: "Worker", start_date: "2026-01-01" }, { amount: cfg.baseAnnual });
    if (id) { taxEmps[key] = id; const tp = await req("POST", `/v1/employees/${id}/tax-profile`, owner, flags); check(sc(`taxprofile:${key}`), "payroll", `set tax profile ${key}`, ok2(tp), "200", `${tp.status} ${tp.text.slice(0, 160)}`, "high"); }
  }
  const invAdmin = await req("POST", "/v1/invitations", owner, { email: `admin-${tag}@example.com`, role: "admin" });
  check(sc("invite-admin"), "access", "invite second admin", ok2(invAdmin) && !!invAdmin.json?.invite_url, "201 invite_url", `${invAdmin.status} ${invAdmin.text.slice(0, 160)}`, "high");
  let adminTok = "", adminId = "";
  if (ok2(invAdmin) && invAdmin.json?.invite_url) { const tok = invAdmin.json.invite_url.split("/invite/")[1]; const acc = await req("POST", `/v1/invite/${tok}/accept`, null, { name: "Second Admin", email: `admin-${tag}@example.com`, password: "DemoPass123!" }); check(sc("accept-admin"), "access", "accept admin invite", ok2(acc) && !!acc.json?.token, "200 token", `${acc.status} ${acc.text.slice(0, 160)}`, "high"); adminTok = acc.json?.token || ""; adminId = acc.json?.user_id || ""; }
  const invEmp = await req("POST", "/v1/invitations", owner, { email: `employee-${tag}@example.com`, role: "employee" });
  let empTok = "", empUserId = "";
  if (ok2(invEmp) && invEmp.json?.invite_url) { const tok = invEmp.json.invite_url.split("/invite/")[1]; const acc = await req("POST", `/v1/invite/${tok}/accept`, null, { name: "Base Worker", email: `employee-${tag}@example.com`, password: "DemoPass123!" }); check(sc("accept-employee"), "access", "accept employee invite", ok2(acc) && !!acc.json?.token, "200 token", `${acc.status} ${acc.text.slice(0, 160)}`, "high"); empTok = acc.json?.token || ""; empUserId = acc.json?.user_id || ""; if (base && empUserId) { const link = await req("POST", `/v1/memberships/${empUserId}/link-employee`, owner, { employee_id: base }); check(sc("link-employee"), "access", "link login to employee", ok2(link), "200", `${link.status} ${link.text.slice(0, 160)}`, "high"); } }
  const jan = await createRun(owner, `${tag} Jan`, "2026-01-01", "2026-01-31", "2026-02-01");
  check(sc("jan-create"), "payroll", "create January run", ok2(jan) && !!jan.json?.id, "201 id", `${jan.status} ${jan.text.slice(0, 160)}`, "high");
  if (ok2(jan) && jan.json?.id) {
    const runId = jan.json.id;
    const calc = await req("POST", `/v1/pay-runs/${runId}/calculate`, owner, {});
    check(sc("jan-calc"), "payroll", "calculate January run", ok2(calc) && Array.isArray(calc.json?.lines), "200 lines", `${calc.status} ${calc.text.slice(0, 200)}`, "high");
    const lines = calc.json?.lines || [];
    const byEmp = Object.fromEntries(lines.map((l) => [l.employee_id, l]));
    const expectedIncluded = [base, low, high, part, midStart, midExit, hourly, contractor, nonCitizen, ...Object.values(taxEmps)].filter(Boolean);
    check(sc("jan-linecount"), "payroll", "January line count matches employed workers", lines.length === expectedIncluded.length, expectedIncluded.length, `${lines.length} (${lines.map((l) => l.name).join(", ")})`, "high");
    check(sc("jan-exclude-future"), "payroll", "future hire excluded from January", !future || !byEmp[future], "absent", future && byEmp[future] ? "present" : "absent", "high");
    check(sc("jan-exclude-termbefore"), "payroll", "terminated-before-period excluded", !termBefore || !byEmp[termBefore], "absent", termBefore && byEmp[termBefore] ? "present" : "absent", "high");
    if (noTerm && byEmp[noTerm]) check(sc("jan-noterm"), "payroll", "employee with no salary term is not paid", false, "absent or flagged", `present gross=${byEmp[noTerm].gross_cents}`, "medium");
    for (const l of lines) {
      const nm = l.name || l.employee_id;
      check(sc(`line:${nm}:gross`), "payroll", `${nm} gross non-negative`, Number(l.gross_cents) >= 0, ">=0", l.gross_cents, "high");
      check(sc(`line:${nm}:net`), "payroll", `${nm} net non-negative`, Number(l.net_cents) >= 0, ">=0", l.net_cents, "high");
      check(sc(`line:${nm}:net<=gross`), "payroll", `${nm} net not above gross`, Number(l.net_cents) <= Number(l.gross_cents), "<=gross", `${l.net_cents} > ${l.gross_cents}`, "high");
      for (const f of ["federal_tax_cents", "state_tax_cents", "fica_cents", "other_deductions_cents", "garnishment_cents", "employer_cost_cents"]) check(sc(`line:${nm}:${f}`), "payroll", `${nm} ${f} non-negative`, Number(l[f] || 0) >= 0, ">=0", l[f], "high");
      check(sc(`line:${nm}:id`), "payroll", `${nm} has payslip line id`, !!l.line_id, "line_id", l.line_id, "medium");
    }
    const b = base && byEmp[base];
    if (b) {  for (const [field, key] of [["gross_cents", "gross"], ["federal_tax_cents", "federal"], ["fica_cents", "fica"], ["state_tax_cents", "state"], ["pretax_cents", "pretax"], ["net_cents", "net"], ["employer_cost_cents", "employer"]]) { if (cfg.expected[key] !== undefined) check(sc(`golden:${key}`), "payroll", `${cfg.code} base ${key} matches sign-off`, Number(b[field]) === cfg.expected[key], cfg.expected[key], b[field], "high"); } }
    if (part && byEmp[part] && b) check(sc("part-time"), "payroll", "half-time gross is about half", Math.abs(Number(byEmp[part].gross_cents) - Number(b.gross_cents) / 2) <= 2, Number(b.gross_cents) / 2, byEmp[part].gross_cents, "high");
    if (midStart && byEmp[midStart] && b) check(sc("midstart"), "payroll", "mid-month start is prorated", Number(byEmp[midStart].gross_cents) > 0 && Number(byEmp[midStart].gross_cents) < Number(b.gross_cents), `0 < gross < ${b.gross_cents}`, byEmp[midStart].gross_cents, "high");
    if (midExit && byEmp[midExit] && b) check(sc("midexit"), "payroll", "mid-month exit is prorated", Number(byEmp[midExit].gross_cents) > 0 && Number(byEmp[midExit].gross_cents) < Number(b.gross_cents), `0 < gross < ${b.gross_cents}`, byEmp[midExit].gross_cents, "high");
    if (hourly && byEmp[hourly]) check(sc("hourly"), "payroll", "hourly worker gross = rate x hours", Number(byEmp[hourly].gross_cents) === 200000, 200000, byEmp[hourly].gross_cents, "high");
    if (nonCitizen && byEmp[nonCitizen] && b) { const same = Number(byEmp[nonCitizen].federal_tax_cents) === Number(b.federal_tax_cents) && Number(byEmp[nonCitizen].fica_cents) === Number(b.fica_cents) && Number(byEmp[nonCitizen].net_cents) === Number(b.net_cents); check(sc("noncitizen-tax"), "tax", "non-citizen worker gets a different tax result", !same, "different tax/net from citizen", `same as citizen (fed=${byEmp[nonCitizen].federal_tax_cents}, fica=${byEmp[nonCitizen].fica_cents})`, "high"); }
    if (contractor && byEmp[contractor] && b) { const sameTax = Number(byEmp[contractor].federal_tax_cents) === Number(b.federal_tax_cents) && Number(byEmp[contractor].fica_cents) === Number(b.fica_cents); check(sc("contractor-tax"), "tax", "contractor is not taxed like an employee", !sameTax, "different tax treatment", `same tax as employee (fed=${byEmp[contractor].federal_tax_cents}, fica=${byEmp[contractor].fica_cents})`, "high"); }
    if (cfg.code === "US") {
      if (taxEmps.fed && byEmp[taxEmps.fed]) check(sc("tax-fed"), "tax", "fed_exempt zeroes federal tax", Number(byEmp[taxEmps.fed].federal_tax_cents) === 0, 0, byEmp[taxEmps.fed].federal_tax_cents, "high");
      if (taxEmps.fica && byEmp[taxEmps.fica]) check(sc("tax-fica"), "tax", "fica_exempt zeroes FICA", Number(byEmp[taxEmps.fica].fica_cents) === 0, 0, byEmp[taxEmps.fica].fica_cents, "high");
      if (taxEmps.all && byEmp[taxEmps.all]) check(sc("tax-all"), "tax", "all-exempt zeroes all taxes", Number(byEmp[taxEmps.all].federal_tax_cents) === 0 && Number(byEmp[taxEmps.all].fica_cents) === 0, "0/0", `${byEmp[taxEmps.all].federal_tax_cents}/${byEmp[taxEmps.all].fica_cents}`, "high");
      if (taxEmps.futa && byEmp[taxEmps.futa] && b) check(sc("tax-futa"), "tax", "futa_exempt changes employer cost", Number(byEmp[taxEmps.futa].employer_cost_cents) !== Number(b.employer_cost_cents), `!= ${b.employer_cost_cents}`, byEmp[taxEmps.futa].employer_cost_cents, "medium");
    }
    const totals = calc.json?.totals || {};
    if (Object.keys(totals).length) { for (const [field, key] of [["gross_cents", "gross_cents"], ["net_cents", "net_cents"], ["federal_tax_cents", "federal_tax_cents"], ["fica_cents", "fica_cents"], ["employer_cost_cents", "employer_cost_cents"]]) { const sum = lines.reduce((a, l) => a + Number(l[field] || 0), 0); if (totals[key] !== undefined) check(sc(`totals:${key}`), "payroll", `run total ${key} equals sum of lines`, Number(totals[key]) === sum, sum, totals[key], "high"); } }
    const selfApprove = await req("POST", `/v1/pay-runs/${runId}/approve`, owner, {});
    check(sc("self-approve"), "payroll", "preparer cannot approve own run", selfApprove.status >= 400, "4xx", selfApprove.status, "high");
    if (adminTok) { const ap = await req("POST", `/v1/pay-runs/${runId}/approve`, adminTok, { second_approver_id: ownerId }); check(sc("approve"), "payroll", "second admin approves run", ok2(ap), "200", `${ap.status} ${ap.text.slice(0, 160)}`, "high"); const post = await req("POST", `/v1/pay-runs/${runId}/post`, adminTok, {}); check(sc("post"), "payroll", "post approved run", ok2(post), "200", `${post.status} ${post.text.slice(0, 160)}`, "high"); const slips = await req("GET", `/v1/pay-runs/${runId}/payslips`, owner); check(sc("payslips"), "payroll", "payslips count equals lines", ok2(slips) && Array.isArray(slips.json) && slips.json.length === lines.length, lines.length, Array.isArray(slips.json) ? slips.json.length : slips.text.slice(0, 120), "high"); const post2 = await req("POST", `/v1/pay-runs/${runId}/post`, adminTok, {}); check(sc("post-twice"), "payroll", "double post is blocked", post2.status >= 400, "4xx", post2.status, "high"); }
    if (empTok) {
      const empRun = await req("GET", `/v1/pay-runs/${runId}`, empTok);
      const leak = ok2(empRun) && Array.isArray(empRun.json?.lines) && empRun.json.lines.length > 1;
      check(sc("employee-payrun-leak"), "access", "employee cannot read all pay lines in a run", !leak, "403 or own line only", leak ? `200 with ${empRun.json.lines.length} lines` : empRun.status, "high");
      const empRuns = await req("GET", "/v1/pay-runs", empTok);
      check(sc("employee-payrun-list"), "access", "employee cannot list all pay runs", empRuns.status >= 400, "403", empRuns.status, "high");
      const otherEmp = high || low;
      if (otherEmp) { const other = await req("GET", `/v1/employees/${otherEmp}`, empTok); const hasTerms = ok2(other) && Array.isArray(other.json?.terms) && other.json.terms.length > 0; check(sc("employee-other-salary"), "access", "employee cannot see another worker's salary terms", !hasTerms, "no terms", hasTerms ? JSON.stringify(other.json.terms).slice(0, 160) : other.status, "high"); }
      const selfSalary = await req("PATCH", "/v1/me/employee", empTok, { salary: "99999999" });
      check(sc("self-salary"), "access", "employee cannot edit own salary", selfSalary.status >= 400, "4xx", selfSalary.status, "high");
      const selfPhone = await req("PATCH", "/v1/me/employee", empTok, { phone: "555-0100" });
      check(sc("self-phone"), "access", "employee can edit own phone", ok2(selfPhone), "200", selfPhone.status, "medium");
      const selfTerm = await req("POST", "/v1/employees/terms", empTok, { employee_id: base, kind: "salary", amount_cents: 99999999, fte: "1", pay_frequency: "monthly", effective_from: "2026-01-01" });
      check(sc("self-term"), "access", "employee cannot create own salary term", selfTerm.status >= 400, "4xx", selfTerm.status, "high");
      const pcSalary = await req("POST", "/v1/profile-changes", empTok, { employee_id: base, field: "salary", new_value: "99999999" });
      check(sc("profile-salary"), "access", "employee cannot request salary profile change", pcSalary.status >= 400, "4xx", pcSalary.status, "high");
      const pcTitle = await req("POST", "/v1/profile-changes", empTok, { employee_id: base, field: "job_title", new_value: "CEO" });
      check(sc("profile-title"), "hr", "employee cannot request job title profile change", pcTitle.status === 403, "403", `${pcTitle.status} ${pcTitle.text.slice(0, 120)}`, "medium");
    }
  }
  const feb = await createRun(owner, `${tag} Feb`, "2026-02-01", "2026-02-28", "2026-03-01");
  if (ok2(feb) && feb.json?.id) {
    const calc = await req("POST", `/v1/pay-runs/${feb.json.id}/calculate`, owner, {});
    const lines = calc.json?.lines || [];
    const byEmp = Object.fromEntries(lines.map((l) => [l.employee_id, l]));
    check(sc("feb-calc"), "payroll", "calculate February run", ok2(calc) && Array.isArray(calc.json?.lines), "200 lines", `${calc.status} ${calc.text.slice(0, 160)}`, "high");
    check(sc("feb-exclude-midexit"), "payroll", "employee who exited in January is excluded from February", !midExit || !byEmp[midExit], "absent", midExit && byEmp[midExit] ? "present" : "absent", "high");
    check(sc("feb-exclude-future"), "payroll", "future hire excluded from February", !future || !byEmp[future], "absent", future && byEmp[future] ? "present" : "absent", "high");
    check(sc("feb-include-midstart"), "payroll", "mid-month starter is included in February", !midStart || !!byEmp[midStart], "present", midStart && byEmp[midStart] ? "present" : "absent", "high");
    if (adminTok) await approveAndPost(adminTok, ownerId, feb.json.id);
  }
  const weekly = await mk("weekly", { first_name: "Weekly", last_name: "Worker", email: `weekly-${tag}@example.com`, job_title: "Worker", start_date: "2026-01-01" }, { amount: cfg.baseAnnual, freq: "weekly" });
  if (weekly) {
    const wr = await createRun(owner, `${tag} Weekly`, "2026-01-01", "2026-01-07", "2026-01-08");
    if (ok2(wr) && wr.json?.id) {
      const calc = await req("POST", `/v1/pay-runs/${wr.json.id}/calculate`, owner, {});
      const line = (calc.json?.lines || []).find((l) => l.employee_id === weekly);
      check(sc("weekly-line"), "payroll", "weekly worker appears in weekly run", !!line, "line present", line ? "present" : `missing (${calc.status} ${calc.text.slice(0, 120)})`, "high");
      if (line) { const want = Math.round(cfg.baseAnnual / 52); check(sc("weekly-gross"), "payroll", "weekly gross is annual / 52", Math.abs(Number(line.gross_cents) - want) <= 2, want, line.gross_cents, "high"); }
    }
  }
  if (base) {
    for (const adj of [{ employee_id: base, code: "BONUS", kind: "earning", amount_cents: 100000, effective_date: "2026-03-01", note: "Scenario bonus" }, { employee_id: base, code: "PENSION", kind: "pretax", amount_cents: 20000, effective_date: "2026-03-01", note: "Scenario pretax" }, { employee_id: base, code: "LOAN", kind: "deduction", amount_cents: 5000, effective_date: "2026-03-01", note: "Scenario deduction" }]) {
      const ar = await req("POST", "/v1/pay-adjustments", owner, adj); check(sc(`adj:${adj.code}`), "payroll", `create pay adjustment ${adj.code}`, ok2(ar), "201", `${ar.status} ${ar.text.slice(0, 160)}`, "medium");
    }
    const mar = await createRun(owner, `${tag} Mar`, "2026-03-01", "2026-03-31", "2026-04-01");
    if (ok2(mar) && mar.json?.id) {
      const calc = await req("POST", `/v1/pay-runs/${mar.json.id}/calculate`, owner, {});
      const line = (calc.json?.lines || []).find((l) => l.employee_id === base);
      const baseGross = cfg.expected.gross;
      check(sc("adj-gross"), "payroll", "bonus increases gross pay", !!line && Number(line.gross_cents) === baseGross + 100000, baseGross + 100000, line?.gross_cents, "high");
      if (line) { check(sc("adj-pretax"), "payroll", "pretax adjustment is recorded", Number(line.pretax_cents) >= 20000, ">=20000", line.pretax_cents, "medium"); check(sc("adj-net"), "payroll", "net pay stays below gross after adjustments", Number(line.net_cents) > 0 && Number(line.net_cents) < Number(line.gross_cents), "0 < net < gross", `${line.net_cents}/${line.gross_cents}`, "high"); }
      if (adminTok) await approveAndPost(adminTok, ownerId, mar.json.id);
    }
  }
  const badEmp = await createEmployee(owner, "bad", { first_name: "", last_name: "NoName", email: `bad-${tag}@example.com`, start_date: "2026-01-01" });
  check(sc("bad-emp-name"), "hr", "employee with empty first name is rejected", badEmp.status >= 400, "4xx", badEmp.status, "high");
  const dupEmp = await createEmployee(owner, "dup", { first_name: "Dup", last_name: "Email", email: `base-${tag}@example.com`, start_date: "2026-01-01" });
  check(sc("dup-email"), "hr", "duplicate employee email is flagged as possible duplicate", dupEmp.status === 201 && dupEmp.json?.possible_duplicate === true, "201 possible_duplicate", `${dupEmp.status} ${JSON.stringify(dupEmp.json).slice(0,120)}`, "medium");
  if (base) {
    const negTerm = await addTerm(owner, base, "salary", -100000, "monthly", "2026-04-01");
    check(sc("neg-salary"), "payroll", "negative salary term is rejected", negTerm.status >= 400, "4xx", negTerm.status, "high");
    const badDate = await createEmployee(owner, "baddate", { first_name: "Bad", last_name: "Date", email: `baddate-${tag}@example.com`, start_date: "not-a-date" });
    check(sc("bad-start-date"), "hr", "invalid start date is rejected", badDate.status >= 400, "4xx", badDate.status, "medium");
    const badLeave = await req("POST", "/v1/leave-requests", owner, { employee_id: base, kind: "annual", start_date: "2026-02-10", end_date: "2026-02-01" });
    check(sc("bad-leave"), "hr", "leave with end before start is rejected", badLeave.status >= 400, "4xx", badLeave.status, "medium");
    const leave = await req("POST", "/v1/leave-requests", owner, { employee_id: base, kind: "annual", start_date: "2026-02-02", end_date: "2026-02-04" });
    check(sc("leave-create"), "hr", "create leave request", ok2(leave) && !!leave.json?.id, "201 id", `${leave.status} ${leave.text.slice(0, 160)}`, "medium");
    if (ok2(leave) && leave.json?.id) { const dec = await req("POST", `/v1/leave-requests/${leave.json.id}/decide`, owner, { approve: true }); check(sc("leave-approve"), "hr", "approve leave request", ok2(dec), "200", `${dec.status} ${dec.text.slice(0, 160)}`, "medium"); }
    const te = await req("POST", "/v1/time-entries", owner, { employee_id: base, work_date: "2026-02-03", kind: "work", hours: "8", note: "Scenario" });
    check(sc("time-entry"), "hr", "create time entry", ok2(te), "201", `${te.status} ${te.text.slice(0, 160)}`, "medium");
    const badStatus = await req("POST", `/v1/employees/${base}/status`, owner, { status: "terminated", reason: "test" });
    check(sc("bad-status"), "hr", "status endpoint rejects terminated move", badStatus.status >= 400, "4xx", badStatus.status, "medium");
    const pc = await req("POST", "/v1/profile-changes", owner, { employee_id: base, field: "job_title", new_value: "Senior Engineer" });
    check(sc("profile-change-create"), "hr", "manager creates profile change", ok2(pc) && !!pc.json?.id, "201 id", `${pc.status} ${pc.text.slice(0, 160)}`, "medium");
    if (ok2(pc) && pc.json?.id) { const dec = await req("POST", `/v1/profile-changes/${pc.json.id}/decide`, owner, { approve: true }); check(sc("profile-change-approve"), "hr", "owner-created profile change is already applied", dec.status === 409, "409 not pending", `${dec.status} ${dec.text.slice(0, 160)}`, "medium"); const emp = await req("GET", `/v1/employees/${base}`, owner); check(sc("profile-change-applied"), "hr", "approved job title is applied", emp.json?.job_title === "Senior Engineer", "Senior Engineer", emp.json?.job_title, "medium"); }
  }
  const acct = await req("GET", "/v1/accounts", owner);
  const codes = (acct.json || []).map((a) => a.code);
  check(sc("accounts"), "accounting", "chart of accounts exists", ok2(acct) && codes.length >= 5, ">=5 accounts", `${acct.status} ${codes.length}`, "high");
  const party = await req("POST", "/v1/parties", owner, { kind: "customer", name: `Customer ${tag}`, email: `cust-${tag}@example.com` });
  check(sc("party"), "accounting", "create customer party", ok2(party), "201", `${party.status} ${party.text.slice(0, 160)}`, "medium");
  const inv = await req("POST", "/v1/invoices", owner, { number: `INV-${tag}-1`, customer_name: `Customer ${tag}`, issue_date: "2026-02-01", due_date: "2026-03-01", send: true, lines: [{ description: "Service", quantity: "1", unit_cents: 100000, tax_cents: 8000 }] });
  check(sc("invoice"), "accounting", "create and send invoice with tax", ok2(inv) && !!inv.json?.id, "201 id", `${inv.status} ${inv.text.slice(0, 180)}`, "high");
  if (ok2(inv) && inv.json?.id) {
    stats.invoices++;
    const invId = inv.json.id;
    const pay = await req("POST", "/v1/payments", owner, { invoice_id: invId, amount_cents: 108000, date: "2026-02-10", method: "bank" });
    check(sc("invoice-pay"), "accounting", "pay invoice including tax", ok2(pay), "201", `${pay.status} ${pay.text.slice(0, 160)}`, "high");
    const over = await req("POST", "/v1/payments", owner, { invoice_id: invId, amount_cents: 1, date: "2026-02-11", method: "bank" });
    check(sc("invoice-overpay"), "accounting", "overpayment is blocked", over.status >= 400, "4xx", over.status, "high");
    const invList = await req("GET", "/v1/invoices", owner);
    const row = (invList.json || []).find((x) => x.id === invId);
    check(sc("invoice-paid"), "accounting", "invoice shows paid after full payment", row && Number(row.remaining_cents) === 0, "remaining 0", row ? row.remaining_cents : "missing", "high");
  }
  const inv2 = await req("POST", "/v1/invoices", owner, { number: `INV-${tag}-2`, customer_name: `Customer ${tag}`, issue_date: "2026-02-01", due_date: "2026-03-01", send: true, lines: [{ description: "Service", quantity: "1", unit_cents: 50000, tax_cents: 0 }] });
  if (ok2(inv2) && inv2.json?.id) {
    const cn = await req("POST", "/v1/credit-notes", owner, { number: `CN-${tag}-1`, invoice_id: inv2.json.id, issue: true, lines: [{ description: "Discount", quantity: "1", unit_cents: 10000, tax_cents: 0 }] });
    check(sc("credit-note"), "accounting", "issue credit note", ok2(cn), "201", `${cn.status} ${cn.text.slice(0, 160)}`, "high");
    const invs = await req("GET", "/v1/invoices", owner);
    const row = (invs.json || []).find((x) => x.id === inv2.json.id);
    check(sc("credit-note-remaining"), "accounting", "credit note reduces invoice remaining", row && Number(row.remaining_cents) === 40000, 40000, row?.remaining_cents, "high");
    const over = await req("POST", "/v1/payments", owner, { invoice_id: inv2.json.id, amount_cents: 999999, date: "2026-02-16", method: "bank" });
    check(sc("credit-overpay"), "accounting", "overpayment after credit note is blocked", over.status >= 400, "4xx", over.status, "high");
  }
  const dupInv = await req("POST", "/v1/invoices", owner, { number: `INV-${tag}-1`, customer_name: `Customer ${tag}`, issue_date: "2026-02-01", due_date: "2026-03-01", lines: [{ description: "Dup", quantity: "1", unit_cents: 1000, tax_cents: 0 }] });
  check(sc("dup-invoice"), "accounting", "duplicate invoice number is rejected", dupInv.status >= 400, "4xx", dupInv.status, "medium");
  const negInv = await req("POST", "/v1/invoices", owner, { number: `INV-${tag}-NEG`, customer_name: `Customer ${tag}`, issue_date: "2026-02-01", due_date: "2026-03-01", lines: [{ description: "Negative", quantity: "1", unit_cents: -5000, tax_cents: 0 }] });
  check(sc("neg-invoice"), "accounting", "negative invoice line is rejected", negInv.status >= 400, "4xx", negInv.status, "high");
  const bill = await req("POST", "/v1/bills", owner, { number: `BILL-${tag}-1`, vendor_name: "Supplier", issue_date: "2026-02-05", due_date: "2026-03-05", lines: [{ description: "Rent", quantity: "1", unit_cents: 40000, tax_cents: 0, account_code: "5030" }] });
  check(sc("bill"), "accounting", "create bill draft", ok2(bill) && !!bill.json?.id, "201 id", `${bill.status} ${bill.text.slice(0, 160)}`, "high");
  if (ok2(bill) && bill.json?.id) {
    const ap = await req("POST", `/v1/bills/${bill.json.id}/approve`, owner, {});
    check(sc("bill-approve"), "accounting", "approve bill", ok2(ap), "200", `${ap.status} ${ap.text.slice(0, 160)}`, "high");
    const po = await req("POST", `/v1/bills/${bill.json.id}/post`, owner, {});
    check(sc("bill-post"), "accounting", "post bill", ok2(po), "200", `${po.status} ${po.text.slice(0, 160)}`, "high");
    const bp = await req("POST", "/v1/payments", owner, { bill_id: bill.json.id, amount_cents: 40000, date: "2026-02-15", method: "bank" });
    check(sc("bill-pay"), "accounting", "pay bill", ok2(bp), "201", `${bp.status} ${bp.text.slice(0, 160)}`, "high");
  }
  const badJ = await req("POST", "/v1/journals", owner, { date: "2026-02-20", memo: "Unbalanced", lines: [{ account_code: "1010", debit_cents: 1000, credit_cents: 0 }, { account_code: "4010", debit_cents: 0, credit_cents: 500 }] });
  check(sc("unbalanced-journal"), "accounting", "unbalanced journal is rejected", badJ.status >= 400, "4xx", badJ.status, "high");
  const goodJ = await req("POST", "/v1/journals", owner, { date: "2026-02-20", memo: "Balanced", lines: [{ account_code: "1010", debit_cents: 1000, credit_cents: 0 }, { account_code: "4010", debit_cents: 0, credit_cents: 1000 }] });
  check(sc("balanced-journal"), "accounting", "balanced journal posts", ok2(goodJ), "201", `${goodJ.status} ${goodJ.text.slice(0, 160)}`, "high");
  if (ok2(goodJ)) stats.journals++;
  const tb = await req("GET", "/v1/reports/trial-balance?as_of=2026-12-31", owner);
  check(sc("trial-balance"), "accounting", "trial balance is balanced", ok2(tb) && tb.json?.balanced === true, "balanced true", `${tb.status} ${tb.text.slice(0, 160)}`, "high");
  const pl = await req("GET", "/v1/reports/pl?from=2026-01-01&to=2026-12-31", owner);
  check(sc("pl"), "accounting", "profit and loss report loads", ok2(pl), "200", `${pl.status} ${pl.text.slice(0, 160)}`, "medium");
  const bs = await req("GET", "/v1/reports/balance-sheet?as_of=2026-12-31", owner);
  check(sc("balance-sheet"), "accounting", "balance sheet loads", ok2(bs), "200", `${bs.status} ${bs.text.slice(0, 160)}`, "medium");
  const period = await req("POST", "/v1/periods", owner, { label: "2026-02", start_date: "2026-02-01", end_date: "2026-02-28" });
  check(sc("period"), "accounting", "create accounting period", ok2(period), "200/201", `${period.status} ${period.text.slice(0, 160)}`, "medium");
  const periods = await req("GET", "/v1/periods", owner);
  const prow = (periods.json || []).find((p) => p.label === "2026-02");
  if (prow) {
    const lock = await req("POST", `/v1/periods/${prow.id}/checklist`, owner, { lock: true, force: true });
    check(sc("period-lock"), "accounting", "lock accounting period", ok2(lock), "200", `${lock.status} ${lock.text.slice(0, 160)}`, "medium");
    const lockedJ = await req("POST", "/v1/journals", owner, { date: "2026-02-21", memo: "After lock", lines: [{ account_code: "1010", debit_cents: 500, credit_cents: 0 }, { account_code: "4010", debit_cents: 0, credit_cents: 500 }] });
    check(sc("locked-journal"), "accounting", "journal in locked period is rejected", lockedJ.status >= 400, "4xx", lockedJ.status, "high");
  }
  const fx = await req("POST", "/v1/fx-rates", owner, { base_currency: cfg.currency, quote_currency: "EUR", rate_micros: 920000, effective_date: "2026-02-01" });
  check(sc("fx-rate"), "accounting", "set FX rate", ok2(fx), "200/201", `${fx.status} ${fx.text.slice(0, 160)}`, "medium");
  const conv = await req("GET", `/v1/fx-rates/convert?amount_cents=10000&from=${cfg.currency}&to=EUR&date=2026-02-01`, owner);
  check(sc("fx-convert"), "accounting", "FX conversion returns expected amount", ok2(conv) && Number(conv.json?.converted_cents) === 9200, 9200, conv.json?.converted_cents ?? conv.text.slice(0, 120), "medium");
  const assetPeriod = await req("POST", "/v1/periods", owner, { label: "2026-03", start_date: "2026-03-01", end_date: "2026-03-31" });
  check(sc("asset-period"), "accounting", "create asset accounting period", ok2(assetPeriod), "200/201", `${assetPeriod.status} ${assetPeriod.text.slice(0, 160)}`, "medium");
  const asset = await req("POST", "/v1/fixed-assets", owner, { name: "Laptop", cost_cents: 600000, salvage_cents: 0, useful_life_months: 36, acquired_date: "2026-03-01" });
  check(sc("asset"), "accounting", "create fixed asset", ok2(asset) && !!asset.json?.id, "201 id", `${asset.status} ${asset.text.slice(0, 160)}`, "medium");
  if (ok2(asset) && asset.json?.id) {
    check(sc("asset-monthly"), "accounting", "asset monthly depreciation is integer cents", Number(asset.json.monthly_cents) === 16666, 16666, asset.json.monthly_cents, "medium");
    const dep = await req("POST", `/v1/fixed-assets/${asset.json.id}/depreciate`, owner, { period_month: "2026-03" });
    check(sc("asset-dep"), "accounting", "post depreciation", ok2(dep), "200/201", `${dep.status} ${dep.text.slice(0, 160)}`, "medium");
    const dep2 = await req("POST", `/v1/fixed-assets/${asset.json.id}/depreciate`, owner, { period_month: "2026-03" });
    check(sc("asset-dep-dup"), "accounting", "duplicate depreciation is blocked", dep2.status === 409, 409, dep2.status, "medium");
  }
  const budget = await req("POST", "/v1/budgets", owner, { name: `Budget ${tag}`, year: 2026, lines: [{ account_code: "5030", month: 2, amount_cents: 50000 }] });
  check(sc("budget"), "accounting", "create budget", ok2(budget) && !!budget.json?.id, "201 id", `${budget.status} ${budget.text.slice(0, 160)}`, "medium");
  if (ok2(budget) && budget.json?.id) {
    const vs = await req("GET", `/v1/budgets/${budget.json.id}/vs-actual`, owner);
    check(sc("budget-vs"), "accounting", "budget vs actual returns rows", ok2(vs) && Array.isArray(vs.json) && vs.json.length >= 1, "rows", `${vs.status} ${vs.text.slice(0, 160)}`, "medium");
  }
  orgs.push({ cfg, owner, ownerId, tenantId, adminTok, empTok, base, janRun: jan.json?.id, tag });
  note(sc("done"), "summary", `Completed ${cfg.code} scenarios`);
}
for (const cfg of countries) { try { await runCountry(cfg); } catch (e) { check(`${cfg.code}:crash`, "crash", "country scenario crashed", false, "no crash", String(e?.stack || e).slice(0, 400), "critical"); } }
if (orgs.length >= 2) {
  const a = orgs[0], b = orgs[orgs.length - 1];
  if (a.janRun) { const r = await req("GET", `/v1/pay-runs/${a.janRun}`, b.owner); check(`${b.cfg.code}:isolation-run`, "isolation", "other organization cannot read pay run", r.status === 404 || r.status === 403, "403/404", r.status, "critical"); }
  if (a.base) { const r = await req("GET", `/v1/employees/${a.base}`, b.owner); check(`${b.cfg.code}:isolation-employee`, "isolation", "other organization cannot read employee", r.status === 404 || r.status === 403, "403/404", r.status, "critical"); }
}
const byCat = {};
for (const f of failures) { byCat[f.category] = byCat[f.category] || []; byCat[f.category].push(f); }
const severityOrder = { critical: 0, high: 1, medium: 2, low: 3 };
const lines = [];
lines.push("# Xeem Scenario Test Report");
lines.push("");
lines.push(`Date: ${new Date().toISOString().slice(0, 10)}`);
lines.push("");
lines.push("## Scope");
lines.push("");
lines.push("Black-box API scenarios against the local Xeem API and Postgres.");
lines.push(`Countries: ${countries.map((c) => c.code).join(", ")}.`);
lines.push(`Created: ${stats.orgs} organizations, ${stats.employees} employees, ${stats.payRuns} pay runs, ${stats.invoices} invoices, ${stats.journals} journals.`);
lines.push("");
lines.push("## Result");
lines.push("");
lines.push(`- Checks run: **${checks}**`);
lines.push(`- Failed checks: **${failures.length}**`);
lines.push(`- Passed checks: **${checks - failures.length}**`);
lines.push("");
if (failures.length === 0) lines.push("No failed checks in this run.");
else {
  lines.push("## Problems found");
  lines.push("");
  lines.push("Grouped by area. Each item is a real failed check from this run.");
  lines.push("");
  for (const cat of Object.keys(byCat).sort()) {
    lines.push(`### ${cat} (${byCat[cat].length})`);
    lines.push("");
    for (const f of byCat[cat].sort((x, y) => (severityOrder[x.severity] ?? 9) - (severityOrder[y.severity] ?? 9))) {
      lines.push(`- **[${f.severity}] ${f.scenario} — ${f.name}**`);
      lines.push(`  - Expected: ${f.expected || "(see name)"}`);
      lines.push(`  - Actual: ${f.actual || "(empty)"}`);
    }
    lines.push("");
  }
}
lines.push("## Scenario coverage");
lines.push("");
lines.push("- Setup: signup, pack install for US, UK, GM, KE, TZ, NG.");
lines.push("- HR: employee create, duplicate email, empty name, invalid date, terms, termination, status move, leave request, leave approval, invalid leave range, time entry, profile change request and approval.");
lines.push("- Payroll: monthly run, mid-month start, mid-month exit, future hire exclusion, terminated-before exclusion, no-term employee, part-time FTE, hourly worker, contractor, non-citizen, tax profile exemptions (fed/FICA/state/FUTA/all), weekly run, bonus/pretax/deduction adjustments, payslips, totals, self-approval block, second approver, post, double-post block.");
lines.push("- Access: employee read of pay runs and other employee salary, self salary edit, self phone edit, self term creation, self profile change, cross-organization isolation.");
lines.push("- Accounting: chart of accounts, party, invoice with tax, full payment, overpayment, credit note, duplicate invoice, negative invoice line, bill approve/post/pay, unbalanced journal, balanced journal, trial balance, P&L, balance sheet, period lock, FX rate and conversion, fixed asset depreciation and duplicate block, budget vs actual.");
lines.push("");
lines.push("## Notes");
lines.push("");
lines.push("- Exact tax numbers are checked against the signed-off test sheet for each country. A mismatch can be a pack issue or a sign-off drift.");
lines.push("- The non-citizen and contractor checks test whether the system changes tax treatment. A failure means the current model has no separate tax residency or contractor tax rule.");
lines.push("- The employee pay-run checks test data privacy. A failure means an employee role can see other workers' pay.");
lines.push("");
lines.push("Raw results: `tools/xeem-scenario-results.json`.");
fs.writeFileSync("docs/XEEM-SCENARIO-REPORT.md", lines.join("\n"));
fs.writeFileSync("tools/xeem-scenario-results.json", JSON.stringify({ date: new Date().toISOString(), checks, failures, notes, stats }, null, 2));
console.log(`SCENARIO CHECKS: ${checks}, FAILURES: ${failures.length}`);
console.log("By category:", Object.fromEntries(Object.entries(byCat).map(([k, v]) => [k, v.length])));
console.log("Report: docs/XEEM-SCENARIO-REPORT.md");
process.exitCode = failures.length ? 1 : 0;
