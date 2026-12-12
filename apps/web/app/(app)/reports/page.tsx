"use client";

import { useEffect, useState } from "react";
import { api } from "../../../lib/api";

function money(c: number) { return `$${(c / 100).toFixed(2)}`; }

export default function Reports() {
  const [tb, setTb] = useState<any>(null);
  const [pl, setPl] = useState<any>(null);
  const [bs, setBs] = useState<any>(null);
  const [error, setError] = useState("");
  const [asOf, setAsOf] = useState("2024-12-31");

  async function load() {
    try {
      setTb(await api.trialBalance(asOf));
      setPl(await api.pl(asOf));
      setBs(await api.balanceSheet(asOf));
      setError("");
    } catch (e: any) { setError(e?.message ?? "load failed"); }
  }
  useEffect(() => { load(); }, [asOf]);

  return (
    <div>
      <h1 style={{ marginTop: 0 }}>Reports</h1>
      <label style={{ maxWidth: 240 }}>As of</label>
      <input type="date" value={asOf} onChange={(e) => setAsOf(e.target.value)} style={{ maxWidth: 240 }} />
      {error && <div className="error">{error}</div>}
      <div className="grid cols3" style={{ marginTop: 14 }}>
        <section className="card"><h3 style={{ marginTop: 0 }}>P&amp;L</h3>
          <p>Revenue: <b>{pl ? money(pl.revenue_cents) : "—"}</b></p>
          <p>Expenses: <b>{pl ? money(pl.expense_cents) : "—"}</b></p>
          <p>Net: <b>{pl ? money(pl.net_cents) : "—"}</b></p>
        </section>
        <section className="card"><h3 style={{ marginTop: 0 }}>Balance sheet</h3>
          <p>Assets: <b>{bs ? money(bs.assets_cents) : "—"}</b></p>
          <p>Liabilities: <b>{bs ? money(bs.liabilities_cents) : "—"}</b></p>
          <p>Equity + retained: <b>{bs ? money(bs.equity_cents) : "—"}</b></p>
          <p>{bs?.balanced ? <span className="badge good">Balanced</span> : <span className="badge warn">Check</span>}</p>
        </section>
        <section className="card"><h3 style={{ marginTop: 0 }}>Trial balance</h3>
          <p>Debits: <b>{tb ? money(tb.total_debit_cents) : "—"}</b></p>
          <p>Credits: <b>{tb ? money(tb.total_credit_cents) : "—"}</b></p>
          <p>{tb?.balanced ? <span className="badge good">Balanced</span> : <span className="badge warn">Not balanced</span>}</p>
        </section>
      </div>
      <section className="card" style={{ marginTop: 14 }}>
        <h3 style={{ marginTop: 0 }}>Trial balance detail</h3>
        <table><thead><tr><th>Code</th><th>Name</th><th>Type</th><th className="num">Debit</th><th className="num">Credit</th></tr></thead>
        <tbody>{(tb?.rows ?? []).map((r: any) => <tr key={r.code}><td>{r.code}</td><td>{r.name}</td><td>{r.type}</td><td className="num">{money(r.debit_cents)}</td><td className="num">{money(r.credit_cents)}</td></tr>)}</tbody></table>
      </section>
    </div>
  );
}
