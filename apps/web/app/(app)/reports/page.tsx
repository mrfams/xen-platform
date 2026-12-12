"use client";

import { useEffect, useState } from "react";
import { api, money } from "../../../lib/api";
import { moneyFmt } from "../../../lib/ui";

function m(c: number) { return `$${money(c)}`; }

export default function Reports() {
  const [tb, setTb] = useState<any>(null);
  const [pl, setPl] = useState<any>(null);
  const [bs, setBs] = useState<any>(null);
  const [aging, setAging] = useState<any>(null);
  const [cf, setCf] = useState<any>(null);
  const [gl, setGl] = useState<any>(null);
  const [glAccount, setGlAccount] = useState("1010");
  const [glFrom, setGlFrom] = useState("2024-01-01");
  const [glTo, setGlTo] = useState("2024-12-31");
  const [error, setError] = useState("");
  const [asOf, setAsOf] = useState("2024-12-31");

  async function load() {
    try {
      const [t, p, b, a, c] = await Promise.all([
        api.trialBalance(asOf), api.pl(asOf), api.balanceSheet(asOf), api.aging(asOf),
        api.cashFlow("2000-01-01", asOf),
      ]);
      setTb(t); setPl(p); setBs(b); setAging(a); setCf(c);
      setError("");
    } catch (e: any) { setError(e?.message ?? "load failed"); }
  }
  useEffect(() => { load(); }, [asOf]);

  async function loadGL() {
    try {
      setGl(await api.generalLedger(glAccount, glFrom, glTo));
      setError("");
    } catch (e: any) { setError(e?.message ?? "load failed"); }
  }
  useEffect(() => { loadGL(); }, []);

  const buckets = ["current", "1-30", "31-60", "61-90", "90+"];

  return (
    <div>
      <h1 style={{ marginTop: 0 }}>Reports</h1>
      <label style={{ maxWidth: 240 }}>As of</label>
      <input type="date" value={asOf} onChange={(e) => setAsOf(e.target.value)} style={{ maxWidth: 240 }} />
      {error && <div className="error">{error}</div>}
      <div className="grid cols3" style={{ marginTop: 14 }}>
        <section className="card"><h3 style={{ marginTop: 0 }}>P&amp;L</h3>
          <p>Revenue: <b>{pl ? m(pl.revenue_cents) : "—"}</b></p>
          <p>Expenses: <b>{pl ? m(pl.expense_cents) : "—"}</b></p>
          <p>Net: <b>{pl ? m(pl.net_cents) : "—"}</b></p>
        </section>
        <section className="card"><h3 style={{ marginTop: 0 }}>Balance sheet</h3>
          <p>Assets: <b>{bs ? m(bs.assets_cents) : "—"}</b></p>
          <p>Liabilities: <b>{bs ? m(bs.liabilities_cents) : "—"}</b></p>
          <p>Equity + retained: <b>{bs ? m(bs.equity_cents) : "—"}</b></p>
          <p>{bs?.balanced ? <span className="badge good">Balanced</span> : <span className="badge warn">Check</span>}</p>
        </section>
        <section className="card"><h3 style={{ marginTop: 0 }}>Trial balance</h3>
          <p>Debits: <b>{tb ? m(tb.total_debit_cents) : "—"}</b></p>
          <p>Credits: <b>{tb ? m(tb.total_credit_cents) : "—"}</b></p>
          <p>{tb?.balanced ? <span className="badge good">Balanced</span> : <span className="badge warn">Not balanced</span>}</p>
        </section>
      </div>

      <div className="grid cols3" style={{ marginTop: 14 }}>
        <section className="card"><h3 style={{ marginTop: 0 }}>Cash flow</h3>
          <p>Operating: <b>{cf ? m(cf.operating_cents) : "—"}</b></p>
          <p>Investing: <b>{cf ? m(cf.investing_cents) : "—"}</b></p>
          <p>Financing: <b>{cf ? m(cf.financing_cents) : "—"}</b></p>
          <p>Other: <b>{cf ? m(cf.other_cents) : "—"}</b></p>
          <p>Opening: <b>{cf ? m(cf.opening_cents) : "—"}</b> · Closing: <b>{cf ? m(cf.closing_cents) : "—"}</b></p>
          <p className="muted">Split by journal source. Closing = opening + net cash change.</p>
        </section>
        <section className="card"><h3 style={{ marginTop: 0 }}>AR aging</h3>
          {buckets.map((b) => <p key={b}>{b}: <b>{aging?.ar?.[b] !== undefined ? m(aging.ar[b]) : "$0.00"}</b></p>)}
        </section>
        <section className="card"><h3 style={{ marginTop: 0 }}>AP aging</h3>
          {buckets.map((b) => <p key={b}>{b}: <b>{aging?.ap?.[b] !== undefined ? m(aging.ap[b]) : "$0.00"}</b></p>)}
        </section>
      </div>

      <section className="card" style={{ marginTop: 14 }}>
        <h3 style={{ marginTop: 0 }}>General ledger</h3>
        <div className="row" style={{ alignItems: "flex-end" }}>
          <div style={{ maxWidth: 140, flex: "1 1 140px" }}><label>Account</label><input value={glAccount} onChange={(e) => setGlAccount(e.target.value)} /></div>
          <div style={{ maxWidth: 160, flex: "1 1 160px" }}><label>From</label><input type="date" value={glFrom} onChange={(e) => setGlFrom(e.target.value)} /></div>
          <div style={{ maxWidth: 160, flex: "1 1 160px" }}><label>To</label><input type="date" value={glTo} onChange={(e) => setGlTo(e.target.value)} /></div>
          <button className="btn-sm" onClick={loadGL}>Run</button>
        </div>
        {gl && <p className="muted">Opening balance: {moneyFmt(gl.opening_cents)}</p>}
        <div className="table-wrap"><table><thead><tr><th>Date</th><th>Journal</th><th>Memo</th><th className="num">Debit</th><th className="num">Credit</th><th className="num">Running</th></tr></thead>
        <tbody>{(gl?.lines ?? []).map((l: any, i: number) => <tr key={i}><td>{l.date}</td><td>{l.journal_number}</td><td>{l.memo}</td><td className="num">{moneyFmt(l.debit_cents)}</td><td className="num">{moneyFmt(l.credit_cents)}</td><td className="num">{moneyFmt(l.running_cents)}</td></tr>)}</tbody></table></div>
        {(gl?.lines ?? []).length === 0 && <p className="muted">No ledger lines for this account in range.</p>}
      </section>

      <section className="card" style={{ marginTop: 14 }}>
        <h3 style={{ marginTop: 0 }}>Trial balance detail</h3>
        <div className="table-wrap"><table><thead><tr><th>Code</th><th>Name</th><th>Type</th><th className="num">Debit</th><th className="num">Credit</th></tr></thead>
        <tbody>{(tb?.rows ?? []).map((r: any) => <tr key={r.code}><td>{r.code}</td><td>{r.name}</td><td>{r.type}</td><td className="num">{moneyFmt(r.debit_cents)}</td><td className="num">{moneyFmt(r.credit_cents)}</td></tr>)}</tbody></table></div>
      </section>
    </div>
  );
}
