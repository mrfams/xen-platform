"use client";

import { useEffect, useState } from "react";
import { api, money } from "../../../lib/api";
import { badgeClass, moneyFmt } from "../../../lib/ui";

function m(c: number) { return `$${money(c)}`; }

export default function Accounting() {
  const [accounts, setAccounts] = useState<any[]>([]);
  const [journals, setJournals] = useState<any[]>([]);
  const [invoices, setInvoices] = useState<any[]>([]);
  const [bills, setBills] = useState<any[]>([]);
  const [creditNotes, setCreditNotes] = useState<any[]>([]);
  const [parties, setParties] = useState<any[]>([]);
  const [recs, setRecs] = useState<any[]>([]);
  const [assets, setAssets] = useState<any[]>([]);
  const [recurring, setRecurring] = useState<any[]>([]);
  const [periods, setPeriods] = useState<any[]>([]);
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState(false);

  // journal form
  const [date, setDate] = useState("2024-01-31");
  const [memo, setMemo] = useState("Manual entry");
  const [acctD, setAcctD] = useState("5010");
  const [acctC, setAcctC] = useState("2010");
  const [amtDollars, setAmtDollars] = useState("100");

  // invoice form
  const [invNum, setInvNum] = useState("INV-1001");
  const [invCustomer, setInvCustomer] = useState("Acme Co");
  const [invIssue, setInvIssue] = useState("2024-02-01");
  const [invDue, setInvDue] = useState("2024-03-01");
  const [invAmount, setInvAmount] = useState("1000");
  const [invTax, setInvTax] = useState("0");

  // bill form
  const [billNum, setBillNum] = useState("BILL-2001");
  const [billVendor, setBillVendor] = useState("Supplier Ltd");
  const [billIssue, setBillIssue] = useState("2024-02-05");
  const [billDue, setBillDue] = useState("2024-03-05");
  const [billAmount, setBillAmount] = useState("400");
  const [billTax, setBillTax] = useState("0");
  const [billAcct, setBillAcct] = useState("5030");

  // credit note form
  const [cnNum, setCnNum] = useState("CN-3001");
  const [cnInvoice, setCnInvoice] = useState("");
  const [cnAmount, setCnAmount] = useState("100");

  // party form
  const [partyKind, setPartyKind] = useState("customer");
  const [partyName, setPartyName] = useState("");
  const [partyEmail, setPartyEmail] = useState("");

  // bank rec form
  const [bankCode, setBankCode] = useState("1010");
  const [stmtDate, setStmtDate] = useState("2024-02-29");
  const [stmtBalance, setStmtBalance] = useState("0");
  const [bankLinesText, setBankLinesText] = useState("");

  // budget form
  const [budgetName, setBudgetName] = useState("2024 Budget");
  const [budgetYear, setBudgetYear] = useState("2024");
  const [budgetAcct, setBudgetAcct] = useState("5010");
  const [budgetMonth, setBudgetMonth] = useState("2");
  const [budgetAmount, setBudgetAmount] = useState("5000");
  const [budgetId, setBudgetId] = useState("");
  const [budgetRows, setBudgetRows] = useState<any[]>([]);

  // asset form
  const [assetName, setAssetName] = useState("Laptop");
  const [assetCost, setAssetCost] = useState("6000");
  const [assetSalvage, setAssetSalvage] = useState("0");
  const [assetLife, setAssetLife] = useState("36");
  const [assetDate, setAssetDate] = useState("2024-01-01");
  const [depMonth, setDepMonth] = useState("2024-02");

  // fx form
  const [fxBase, setFxBase] = useState("USD");
  const [fxQuote, setFxQuote] = useState("EUR");
  const [fxRate, setFxRate] = useState("920000");
  const [fxDate, setFxDate] = useState("2024-02-01");
  const [fxAmount, setFxAmount] = useState("10000");
  const [fxResult, setFxResult] = useState("");

  // opening form
  const [openDate, setOpenDate] = useState("2024-01-01");
  const [openLines, setOpenLines] = useState("1010:500000\n5030:-5000");

  // recurring form
  const [recName, setRecName] = useState("Monthly rent");
  const [recNext, setRecNext] = useState("2024-03-01");
  const [recAmount, setRecAmount] = useState("1500");

  // period form
  const [periodLabel, setPeriodLabel] = useState("2024-01");
  const [periodStart, setPeriodStart] = useState("2024-01-01");
  const [periodEnd, setPeriodEnd] = useState("2024-01-31");
  const [checks, setChecks] = useState<any[]>([]);

  // payment form
  const [payInvoice, setPayInvoice] = useState("");
  const [payBill, setPayBill] = useState("");
  const [payAmount, setPayAmount] = useState("0");
  const [payDate, setPayDate] = useState("2024-02-10");

  async function load() {
    try {
      const [a, j, inv, bl, cn, pt, rc, as, rr, pd] = await Promise.all([
        api.accounts(), api.journals(), api.invoices(), api.bills(), api.creditNotes(),
        api.parties(), api.bankReconciliations(), api.fixedAssets(), api.recurringJournals(), api.periods(),
      ]);
      setAccounts(a); setJournals(j); setInvoices(inv); setBills(bl); setCreditNotes(cn);
      setParties(pt); setRecs(rc); setAssets(as); setRecurring(rr); setPeriods(pd);
      setError("");
    } catch (e: any) { setError(e?.message ?? "load failed"); }
  }
  useEffect(() => { load(); }, []);

  async function run(fn: () => Promise<any>, okMsg: string) {
    setBusy(true); setError(""); setMsg("");
    try {
      const out = await fn();
      if (okMsg) setMsg(okMsg);
      return out;
    } catch (e: any) {
      setError(e?.message ?? "failed");
      return null;
    } finally { setBusy(false); }
  }

  function dollarsToCents(s: string): number {
    const n = parseInt(s.replace(/[^0-9]/g, ""), 10);
    return isNaN(n) ? 0 : n * 100;
  }

  async function postJournal(e: React.FormEvent) {
    e.preventDefault();
    const cents = dollarsToCents(amtDollars);
    const out = await run(() => api.createJournal({
      date, memo, idempotency_key: `manual:${Date.now()}`,
      lines: [
        { account_code: acctD, debit_cents: cents, credit_cents: 0 },
        { account_code: acctC, debit_cents: 0, credit_cents: cents },
      ],
    }), "");
    if (out) { setMsg(`Posted journal ${out.number}.`); load(); }
  }

  async function createInvoice(e: React.FormEvent) {
    e.preventDefault();
    const out = await run(() => api.createInvoice({
      number: invNum, customer_name: invCustomer, issue_date: invIssue, due_date: invDue, send: true,
      lines: [{ description: "Service", quantity: "1", unit_cents: dollarsToCents(invAmount), tax_cents: dollarsToCents(invTax) }],
    }), "");
    if (out) { setMsg(`Created invoice ${invNum}.`); load(); }
  }

  async function createBill(e: React.FormEvent) {
    e.preventDefault();
    const out = await run(() => api.createBill({
      number: billNum, vendor_name: billVendor, issue_date: billIssue, due_date: billDue,
      lines: [{ description: "Expense", quantity: "1", unit_cents: dollarsToCents(billAmount), tax_cents: dollarsToCents(billTax), account_code: billAcct }],
    }), "");
    if (out) { setMsg(`Created bill ${billNum} (draft). Approve then post.`); load(); }
  }

  async function createCreditNote(e: React.FormEvent) {
    e.preventDefault();
    const out = await run(() => api.createCreditNote({
      number: cnNum, invoice_id: cnInvoice, customer_name: "", issue: true,
      lines: [{ description: "Credit", quantity: "1", unit_cents: dollarsToCents(cnAmount), tax_cents: 0 }],
    }), "");
    if (out) { setMsg(`Issued credit note ${cnNum}.`); load(); }
  }

  async function createParty(e: React.FormEvent) {
    e.preventDefault();
    const out = await run(() => api.createParty({ kind: partyKind, name: partyName, email: partyEmail }), "");
    if (out) { setMsg(`Added party ${partyName}.`); load(); }
  }

  async function createReconciliation(e: React.FormEvent) {
    e.preventDefault();
    const lines = bankLinesText.split("\n").filter((l) => l.trim()).map((l) => {
      const parts = l.split(",").map((p) => p.trim());
      return { txn_date: parts[0] ?? stmtDate, description: parts[1] ?? "", amount_cents: parseInt((parts[2] ?? "0").replace(/[^0-9-]/g, ""), 10) || 0 };
    });
    const out = await run(() => api.createReconciliation({
      bank_account_code: bankCode, statement_date: stmtDate,
      statement_balance_cents: dollarsToCents(stmtBalance), lines,
    }), "");
    if (out) { setMsg("Created bank reconciliation. Match lines below."); load(); }
  }

  async function createBudget(e: React.FormEvent) {
    e.preventDefault();
    const out: any = await run(() => api.createBudget({
      name: budgetName, year: parseInt(budgetYear, 10) || 2024,
      lines: [{ account_code: budgetAcct, month: parseInt(budgetMonth, 10) || 1, amount_cents: dollarsToCents(budgetAmount) }],
    }), "");
    if (out) { setBudgetId(out.id); setMsg(`Created budget ${budgetName}.`); load(); }
  }

  async function showBudget() {
    if (!budgetId) return;
    const rows = await run(() => api.budgetVsActual(budgetId), "");
    if (rows) setBudgetRows(rows);
  }

  async function createAsset(e: React.FormEvent) {
    e.preventDefault();
    const out = await run(() => api.createAsset({
      name: assetName, cost_cents: dollarsToCents(assetCost), salvage_cents: dollarsToCents(assetSalvage),
      useful_life_months: parseInt(assetLife, 10) || 12, acquired_date: assetDate,
    }), "");
    if (out) { setMsg(`Created asset ${assetName} at ${m(out.cost_cents)}.`); load(); }
  }

  async function setFx(e: React.FormEvent) {
    e.preventDefault();
    await run(() => api.setFXRate({
      base_currency: fxBase, quote_currency: fxQuote,
      rate_micros: parseInt(fxRate, 10) || 0, effective_date: fxDate,
    }), `Set ${fxBase}/${fxQuote} rate.`);
  }

  async function convertFx() {
    const out: any = await run(() => api.convertCents(fxAmount, fxBase, fxQuote, fxDate), "");
    if (out) setFxResult(`${fxAmount} → ${out.converted_cents} cents at rate ${out.rate_micros}`);
  }

  async function setOpening(e: React.FormEvent) {
    e.preventDefault();
    const items = openLines.split("\n").filter((l) => l.trim()).map((l) => {
      const [code, bal] = l.split(":").map((p) => p.trim());
      return { account_code: code, balance_cents: parseInt((bal ?? "0").replace(/[^0-9-]/g, ""), 10) || 0 };
    });
    const out = await run(() => api.setOpeningBalances({ as_of_date: openDate, items }), "");
    if (out) { setMsg(`Posted opening balances journal ${out.journal_id}.`); load(); }
  }

  async function createRecurring(e: React.FormEvent) {
    e.preventDefault();
    const cents = dollarsToCents(recAmount);
    const out = await run(() => api.createRecurring({
      name: recName, memo: recName, frequency: "monthly", next_date: recNext, active: true,
      lines: [
        { account_code: "5030", debit_cents: cents, credit_cents: 0 },
        { account_code: "2010", debit_cents: 0, credit_cents: cents },
      ],
    }), "");
    if (out) { setMsg(`Created recurring journal ${recName}.`); load(); }
  }

  async function createPeriod(e: React.FormEvent) {
    e.preventDefault();
    await run(() => api.createPeriod({ label: periodLabel, start_date: periodStart, end_date: periodEnd }), `Created period ${periodLabel}.`);
    load();
  }

  async function runChecklist(id: string, lock: boolean) {
    const out: any = await run(() => api.periodChecklist(id, lock, false), lock ? "Period lock attempted." : "Checklist loaded.");
    if (out) setChecks(out.checks ?? []);
  }

  async function recordPayment(e: React.FormEvent) {
    e.preventDefault();
    const body: any = { amount_cents: dollarsToCents(payAmount), date: payDate, method: "bank" };
    if (payBill) body.bill_id = payBill;
    else body.invoice_id = payInvoice;
    await run(() => api.recordPayment(body), "Payment recorded.");
    load();
  }

  return (
    <div>
      <div className="row spread">
        <h1 style={{ margin: 0 }}>Accounting</h1>
        <div className="row">
          <a href="/accounting/phase5"><button className="ghost">Phase 5: VAT &amp; inventory</button></a>
          <a href="/reports"><button className="ghost">Reports</button></a>
        </div>
      </div>
      <div className="tabbar">
        {["Ledger", "Sales", "Bills", "Bank & budgets", "Assets & FX", "Periods"].map((t) => (
          <button key={t} className="btn-sm" onClick={() => document.getElementById(`acct-${t.toLowerCase().replace(/[^a-z]+/g, "-")}`)?.scrollIntoView({ behavior: "smooth" })}>{t}</button>
        ))}
      </div>
      <p className="muted">Double-entry ledger. Every post must balance. Account codes come from your chart and mapping rules — edit the rule to change them.</p>
      {error && <div className="error">{error}</div>}
      {msg && <div className="ok">{msg}</div>}

      <div className="grid cols2" style={{ marginTop: 12 }}>
        <section className="card" id="acct-ledger" style={{ scrollMarginTop: 110 }}>
          <h3 style={{ marginTop: 0 }}>Chart of accounts ({accounts.length})</h3>
          <div className="table-wrap"><table><thead><tr><th>Code</th><th>Name</th><th>Type</th></tr></thead>
          <tbody>{accounts.map((a) => <tr key={a.id}><td>{a.code}</td><td>{a.name}</td><td>{a.type}</td></tr>)}
          {accounts.length === 0 && <tr><td colSpan={3} className="muted">Install the US pack first.</td></tr>}</tbody></table></div>

          <h3 style={{ marginTop: 20 }}>Post a journal</h3>
          <form onSubmit={postJournal}>
            <label>Date</label><input type="date" value={date} onChange={(e) => setDate(e.target.value)} />
            <label>Memo</label><input value={memo} onChange={(e) => setMemo(e.target.value)} />
            <label>Debit account</label><input value={acctD} onChange={(e) => setAcctD(e.target.value)} />
            <label>Credit account</label><input value={acctC} onChange={(e) => setAcctC(e.target.value)} />
            <label>Amount ($)</label><input value={amtDollars} onChange={(e) => setAmtDollars(e.target.value)} />
            <button className="primary" disabled={busy}>{busy ? "Posting…" : "Post journal"}</button>
          </form>
        </section>

        <section className="card">
          <h3 style={{ marginTop: 0 }}>Journals</h3>
          {journals.slice(0, 12).map((j) => (
            <div key={j.id} style={{ borderBottom: "1px solid var(--line)", padding: "8px 0" }}>
              <b>{j.number}</b> · {j.date} · <span className={`badge ${badgeClass(j.status)}`}>{j.status}</span> · <span className="num">{moneyFmt(j.total_debit_cents)}</span>
              <div className="muted">{(j.lines ?? []).map((l: any) => `${l.account_code}: D ${moneyFmt(l.debit_cents)} / C ${moneyFmt(l.credit_cents)}`).join(" · ")}</div>
            </div>
          ))}
          {journals.length === 0 && <p className="muted">No journals yet.</p>}
        </section>
      </div>

      <div className="grid cols2" style={{ marginTop: 12 }}>
        <section className="card" id="acct-sales" style={{ scrollMarginTop: 110 }}>
          <h3 style={{ marginTop: 0 }}>Invoices ({invoices.length})</h3>
          <div className="table-wrap"><table><thead><tr><th>Number</th><th>Customer</th><th>Status</th><th className="num">Total</th><th className="num">Remaining</th><th></th></tr></thead>
          <tbody>{invoices.map((i) => (
            <tr key={i.id}><td>{i.number}</td><td>{i.counterparty}</td><td><span className={`badge ${badgeClass(i.status)}`}>{i.status}</span></td><td className="num">{moneyFmt(i.total_cents)}</td><td className="num">{moneyFmt(i.remaining_cents)}</td>
            <td>{i.status !== "void" && i.status !== "paid" && <button className="btn-sm" onClick={() => run(() => api.voidInvoice(i.id), "Invoice voided.").then(() => load())}>Void</button>}</td></tr>
          ))}</tbody></table></div>
          <form onSubmit={createInvoice} style={{ marginTop: 12 }}>
            <label>Number</label><input value={invNum} onChange={(e) => setInvNum(e.target.value)} />
            <label>Customer</label><input value={invCustomer} onChange={(e) => setInvCustomer(e.target.value)} />
            <label>Issue / due</label><input type="date" value={invIssue} onChange={(e) => setInvIssue(e.target.value)} /><input type="date" value={invDue} onChange={(e) => setInvDue(e.target.value)} />
            <label>Amount ($) / tax ($)</label><input value={invAmount} onChange={(e) => setInvAmount(e.target.value)} /><input value={invTax} onChange={(e) => setInvTax(e.target.value)} />
            <button className="primary" disabled={busy}>Create and send</button>
          </form>
        </section>

        <section className="card" id="acct-bills" style={{ scrollMarginTop: 110 }}>
          <h3 style={{ marginTop: 0 }}>Bills ({bills.length})</h3>
          <div className="table-wrap"><table><thead><tr><th>Number</th><th>Vendor</th><th>Status</th><th className="num">Total</th><th></th></tr></thead>
          <tbody>{bills.map((b) => (
            <tr key={b.id}><td>{b.number}</td><td>{b.counterparty}</td><td><span className={`badge ${badgeClass(b.status)}`}>{b.status}</span></td><td className="num">{moneyFmt(b.total_cents)}</td>
            <td>
              {b.status === "draft" && <button className="btn-sm" onClick={() => run(() => api.approveBill(b.id), "Bill approved.").then(() => load())}>Approve</button>}
              {(b.status === "draft" || b.status === "approved") && <button className="btn-sm" onClick={() => run(() => api.postBill(b.id), "Bill posted.").then(() => load())}>Post</button>}
            </td></tr>
          ))}</tbody></table></div>
          <form onSubmit={createBill} style={{ marginTop: 12 }}>
            <label>Number</label><input value={billNum} onChange={(e) => setBillNum(e.target.value)} />
            <label>Vendor</label><input value={billVendor} onChange={(e) => setBillVendor(e.target.value)} />
            <label>Issue / due</label><input type="date" value={billIssue} onChange={(e) => setBillIssue(e.target.value)} /><input type="date" value={billDue} onChange={(e) => setBillDue(e.target.value)} />
            <label>Amount ($) / tax ($) / expense account</label>
            <input value={billAmount} onChange={(e) => setBillAmount(e.target.value)} />
            <input value={billTax} onChange={(e) => setBillTax(e.target.value)} />
            <input value={billAcct} onChange={(e) => setBillAcct(e.target.value)} />
            <button className="primary" disabled={busy}>Create bill (draft)</button>
          </form>
        </section>
      </div>

      <div className="grid cols2" style={{ marginTop: 12 }}>
        <section className="card">
          <h3 style={{ marginTop: 0 }}>Payments</h3>
          <form onSubmit={recordPayment}>
            <label>Pay invoice id (or leave blank for bill)</label><input value={payInvoice} onChange={(e) => setPayInvoice(e.target.value)} />
            <label>Pay bill id</label><input value={payBill} onChange={(e) => setPayBill(e.target.value)} />
            <label>Amount ($) and date</label><input value={payAmount} onChange={(e) => setPayAmount(e.target.value)} /><input type="date" value={payDate} onChange={(e) => setPayDate(e.target.value)} />
            <button className="primary" disabled={busy}>Record payment</button>
          </form>
          <h3 style={{ marginTop: 20 }}>Credit notes ({creditNotes.length})</h3>
          <div className="table-wrap"><table><thead><tr><th>Number</th><th>Customer</th><th>Status</th><th className="num">Total</th></tr></thead>
          <tbody>{creditNotes.map((c) => <tr key={c.id}><td>{c.number}</td><td>{c.counterparty}</td><td><span className={`badge ${badgeClass(c.status)}`}>{c.status}</span></td><td className="num">{moneyFmt(c.total_cents)}</td></tr>)}</tbody></table></div>
          <form onSubmit={createCreditNote} style={{ marginTop: 12 }}>
            <label>Number</label><input value={cnNum} onChange={(e) => setCnNum(e.target.value)} />
            <label>Invoice id (optional)</label><input value={cnInvoice} onChange={(e) => setCnInvoice(e.target.value)} />
            <label>Amount ($)</label><input value={cnAmount} onChange={(e) => setCnAmount(e.target.value)} />
            <button className="primary" disabled={busy}>Issue credit note</button>
          </form>
        </section>

        <section className="card">
          <h3 style={{ marginTop: 0 }}>Parties (customers &amp; vendors)</h3>
          <div className="table-wrap"><table><thead><tr><th>Kind</th><th>Name</th><th>Email</th></tr></thead>
          <tbody>{parties.map((p) => <tr key={p.id}><td>{p.kind}</td><td>{p.name}</td><td>{p.email}</td></tr>)}</tbody></table></div>
          <form onSubmit={createParty} style={{ marginTop: 12 }}>
            <label>Kind</label>
            <select value={partyKind} onChange={(e) => setPartyKind(e.target.value)}><option value="customer">customer</option><option value="vendor">vendor</option></select>
            <label>Name</label><input value={partyName} onChange={(e) => setPartyName(e.target.value)} />
            <label>Email</label><input value={partyEmail} onChange={(e) => setPartyEmail(e.target.value)} />
            <button className="primary" disabled={busy}>Add party</button>
          </form>
        </section>
      </div>

      <div className="grid cols2" style={{ marginTop: 12 }}>
        <section className="card" id="acct-bank-budgets" style={{ scrollMarginTop: 110 }}>
          <h3 style={{ marginTop: 0 }}>Bank reconciliation ({recs.length})</h3>
          {recs.map((r) => (
            <div key={r.id} style={{ borderBottom: "1px solid var(--line)", padding: "6px 0" }}>
              <b>{r.bank_account_code}</b> · {r.statement_date} · stmt {moneyFmt(r.statement_balance_cents)} · matched {r.matched_lines}/{r.total_lines} · diff {moneyFmt(r.unmatched_cents)} {r.reconciled ? "· ✓ reconciled" : ""}
            </div>
          ))}
          <form onSubmit={createReconciliation} style={{ marginTop: 12 }}>
            <label>Bank account code</label><input value={bankCode} onChange={(e) => setBankCode(e.target.value)} />
            <label>Statement date / balance ($)</label><input type="date" value={stmtDate} onChange={(e) => setStmtDate(e.target.value)} /><input value={stmtBalance} onChange={(e) => setStmtBalance(e.target.value)} />
            <label>Statement lines (date, description, cents per line)</label>
            <textarea rows={4} value={bankLinesText} onChange={(e) => setBankLinesText(e.target.value)} placeholder={"2024-02-10, Invoice payment, 100000"} />
            <button className="primary" disabled={busy}>Create reconciliation</button>
          </form>
        </section>

        <section className="card">
          <h3 style={{ marginTop: 0 }}>Budgets</h3>
          {budgetId && <p className="muted">Budget id: {budgetId}</p>}
          <form onSubmit={createBudget}>
            <label>Name / year</label><input value={budgetName} onChange={(e) => setBudgetName(e.target.value)} /><input value={budgetYear} onChange={(e) => setBudgetYear(e.target.value)} />
            <label>Account / month / amount ($)</label>
            <input value={budgetAcct} onChange={(e) => setBudgetAcct(e.target.value)} />
            <input value={budgetMonth} onChange={(e) => setBudgetMonth(e.target.value)} />
            <input value={budgetAmount} onChange={(e) => setBudgetAmount(e.target.value)} />
            <button className="primary" disabled={busy}>Create budget</button>
          </form>
          <button className="btn-sm" style={{ marginTop: 8 }} onClick={showBudget}>Show budget vs actual</button>
          {budgetRows.length > 0 && (
            <div className="table-wrap"><table style={{ marginTop: 8 }}><thead><tr><th>Account</th><th>Month</th><th>Budget</th><th>Actual</th><th>Variance</th></tr></thead>
            <tbody>{budgetRows.map((r, i) => <tr key={i}><td>{r.account_code}</td><td>{r.month}</td><td>{moneyFmt(r.budget_cents)}</td><td>{moneyFmt(r.actual_cents)}</td><td>{moneyFmt(r.variance_cents)}</td></tr>)}</tbody></table></div>
          )}
        </section>
      </div>

      <div className="grid cols2" style={{ marginTop: 12 }}>
        <section className="card" id="acct-assets-fx" style={{ scrollMarginTop: 110 }}>
          <h3 style={{ marginTop: 0 }}>Fixed assets ({assets.length})</h3>
                    <div className="table-wrap"><table><thead><tr><th>Name</th><th>Cost</th><th>Monthly</th><th>Book value</th><th></th></tr></thead>
          <tbody>{assets.map((a) => (
            <tr key={a.id}><td>{a.name}</td><td>{moneyFmt(a.cost_cents)}</td><td>{moneyFmt(a.monthly_cents)}</td><td>{moneyFmt(a.book_value_cents)}</td>
            <td><button className="btn-sm" onClick={() => run(() => api.depreciateAsset(a.id, depMonth), "Depreciation posted.").then(() => load())}>Depreciate {depMonth}</button></td></tr>
          ))}</tbody></table></div>
          <form onSubmit={createAsset} style={{ marginTop: 12 }}>
            <label>Name / cost ($) / salvage ($)</label>
            <input value={assetName} onChange={(e) => setAssetName(e.target.value)} />
            <input value={assetCost} onChange={(e) => setAssetCost(e.target.value)} />
            <input value={assetSalvage} onChange={(e) => setAssetSalvage(e.target.value)} />
            <label>Life (months) / acquired</label><input value={assetLife} onChange={(e) => setAssetLife(e.target.value)} /><input type="date" value={assetDate} onChange={(e) => setAssetDate(e.target.value)} />
            <label>Depreciation month (YYYY-MM)</label><input value={depMonth} onChange={(e) => setDepMonth(e.target.value)} />
            <button className="primary" disabled={busy}>Create asset</button>
          </form>
        </section>

        <section className="card">
          <h3 style={{ marginTop: 0 }}>FX rates</h3>
          <form onSubmit={setFx}>
            <label>From / to</label><input value={fxBase} onChange={(e) => setFxBase(e.target.value)} /><input value={fxQuote} onChange={(e) => setFxQuote(e.target.value)} />
            <label>Rate micros (1.0 = 1000000) / date</label><input value={fxRate} onChange={(e) => setFxRate(e.target.value)} /><input type="date" value={fxDate} onChange={(e) => setFxDate(e.target.value)} />
            <button className="primary" disabled={busy}>Save rate</button>
          </form>
          <label style={{ marginTop: 12 }}>Convert cents</label><input value={fxAmount} onChange={(e) => setFxAmount(e.target.value)} />
          <button className="btn-sm" onClick={convertFx}>Convert</button>
          {fxResult && <p className="muted">{fxResult}</p>}
          <h3 style={{ marginTop: 20 }}>Opening balances</h3>
          <form onSubmit={setOpening}>
            <label>As of</label><input type="date" value={openDate} onChange={(e) => setOpenDate(e.target.value)} />
            <label>Lines: code:balance_cents (credit is negative)</label>
            <textarea rows={3} value={openLines} onChange={(e) => setOpenLines(e.target.value)} />
            <button className="primary" disabled={busy}>Post opening balances</button>
          </form>
        </section>
      </div>

      <div className="grid cols2" style={{ marginTop: 12 }}>
        <section className="card" id="acct-periods" style={{ scrollMarginTop: 110 }}>
          <h3 style={{ marginTop: 0 }}>Recurring journals ({recurring.length})</h3>
          {recurring.map((r) => <div key={r.id} style={{ padding: "4px 0" }}><b>{r.name}</b> · next {r.next_date} · {r.frequency}</div>)}
          <form onSubmit={createRecurring} style={{ marginTop: 12 }}>
            <label>Name / next date / amount ($)</label>
            <input value={recName} onChange={(e) => setRecName(e.target.value)} />
            <input type="date" value={recNext} onChange={(e) => setRecNext(e.target.value)} />
            <input value={recAmount} onChange={(e) => setRecAmount(e.target.value)} />
            <button className="primary" disabled={busy}>Create template (Dr 5030 / Cr 2010)</button>
          </form>
          <button className="btn-sm" style={{ marginTop: 8 }} onClick={() => run(() => api.runDueRecurring(), "Due recurring posted.").then(() => load())}>Run due now</button>
        </section>

        <section className="card">
          <h3 style={{ marginTop: 0 }}>Periods &amp; close ({periods.length})</h3>
          {periods.map((p) => (
            <div key={p.id} style={{ borderBottom: "1px solid var(--line)", padding: "6px 0" }}>
              <b>{p.label}</b> · {p.start_date} → {p.end_date} · <span className={`badge ${badgeClass(p.status)}`}>{p.status}</span>{" "}
              <button className="btn-sm" onClick={() => runChecklist(p.id, false)}>Checklist</button>{" "}
              {p.status === "open" && <button className="btn-sm" onClick={() => runChecklist(p.id, true)}>Lock if green</button>}
            </div>
          ))}
          {checks.length > 0 && (
            <div style={{ marginTop: 8 }}>
              {checks.map((c, i) => <div key={i}>{c.ok ? "✓" : "✗"} {c.label} — <span className="muted">{c.detail}</span></div>)}
            </div>
          )}
          <form onSubmit={createPeriod} style={{ marginTop: 12 }}>
            <label>Label / start / end</label>
            <input value={periodLabel} onChange={(e) => setPeriodLabel(e.target.value)} />
            <input type="date" value={periodStart} onChange={(e) => setPeriodStart(e.target.value)} />
            <input type="date" value={periodEnd} onChange={(e) => setPeriodEnd(e.target.value)} />
            <button className="primary" disabled={busy}>Create period</button>
          </form>
        </section>
      </div>
    </div>
  );
}
