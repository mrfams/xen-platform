"use client";

import { useEffect, useState } from "react";
import { api } from "../../../lib/api";

function money(c: number) { return `$${(c / 100).toFixed(2)}`; }

export default function Accounting() {
  const [accounts, setAccounts] = useState<any[]>([]);
  const [journals, setJournals] = useState<any[]>([]);
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState(false);
  const [date, setDate] = useState("2024-01-31");
  const [memo, setMemo] = useState("Manual entry");

  async function load() {
    try {
      setAccounts(await api.accounts());
      setJournals(await api.journals());
      setError("");
    } catch (e: any) { setError(e?.message ?? "load failed"); }
  }
  useEffect(() => { load(); }, []);

  async function postBalanced(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true); setError(""); setMsg("");
    try {
      const out: any = await api.createJournal({
        date, memo, idempotency_key: `manual:${Date.now()}`,
        lines: [
          { account_code: "5010", debit_cents: 10000, credit_cents: 0 },
          { account_code: "2010", debit_cents: 0, credit_cents: 10000 },
        ],
      });
      setMsg(`Posted journal ${out.number}.`);
      load();
    } catch (err: any) { setError(err?.message ?? "post failed"); }
    finally { setBusy(false); }
  }

  return (
    <div>
      <h1 style={{ marginTop: 0 }}>Accounting</h1>
      <p className="muted">Double-entry. Debits must equal credits or the post is rejected.</p>
      {error && <div className="error">{error}</div>}
      {msg && <div className="ok">{msg}</div>}
      <div className="grid cols2" style={{ marginTop: 12 }}>
        <section className="card">
          <h3 style={{ marginTop: 0 }}>Chart of accounts ({accounts.length})</h3>
          <table><thead><tr><th>Code</th><th>Name</th><th>Type</th></tr></thead>
          <tbody>{accounts.map((a) => <tr key={a.id}><td>{a.code}</td><td>{a.name}</td><td>{a.type}</td></tr>)}
          {accounts.length === 0 && <tr><td colSpan={3} className="muted">Install the US pack first.</td></tr>}</tbody></table>
          <h3 style={{ marginTop: 18 }}>Post a balanced journal ($100)</h3>
          <form onSubmit={postBalanced}>
            <label>Date</label><input type="date" value={date} onChange={(e) => setDate(e.target.value)} />
            <label>Memo</label><input value={memo} onChange={(e) => setMemo(e.target.value)} />
            <p className="muted">Dr 5010 Wages $100 / Cr 2010 AP $100</p>
            <button className="primary" disabled={busy}>{busy ? "Posting…" : "Post journal"}</button>
          </form>
        </section>
        <section className="card">
          <h3 style={{ marginTop: 0 }}>Journals</h3>
          {journals.map((j) => (
            <div key={j.id} style={{ borderBottom: "1px solid var(--line)", padding: "8px 0" }}>
              <b>{j.number}</b> · {j.date} · <span className="badge">{j.status}</span> · <span className="num">{money(j.total_debit_cents)}</span>
              <div className="muted">{(j.lines ?? []).map((l: any) => `${l.account_code}: D ${money(l.debit_cents)} / C ${money(l.credit_cents)}`).join(" · ")}</div>
            </div>
          ))}
          {journals.length === 0 && <p className="muted">No journals yet.</p>}
        </section>
      </div>
    </div>
  );
}
