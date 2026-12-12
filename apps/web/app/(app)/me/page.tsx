"use client";

import { useEffect, useState } from "react";
import { api, money } from "../../../lib/api";

// Employee portal: your record, documents, leave balances, and bank
// change request. Read-only; changes go through HR approval.
export default function MePage() {
  const [view, setView] = useState<any>(null);
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");
  const [holder, setHolder] = useState("");
  const [routing, setRouting] = useState("");
  const [account, setAccount] = useState("");
  const [busy, setBusy] = useState(false);

  async function load() {
    try {
      const v = await api.meEmployee();
      setView(v);
      setError("");
    } catch (e: any) {
      setError(e?.message ?? "load failed");
    }
  }
  useEffect(() => { load(); }, []);

  async function requestBankChange(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true); setError(""); setMsg("");
    try {
      const out = await api.createBankChangeRequest({
        account_holder: holder,
        routing_last4: routing.slice(-4),
        account_last4: account.slice(-4),
      });
      setMsg(`Bank change requested (${out.id ?? "pending"}). HR must approve before it applies.`);
      setHolder(""); setRouting(""); setAccount("");
    } catch (err: any) {
      setError(err?.message ?? "request failed");
    } finally { setBusy(false); }
  }

  const emp = view?.employee ?? {};
  const bank = emp.bank ?? emp.terms?.bank ?? {};
  return (
    <div>
      <h1 style={{ marginTop: 0 }}>My record</h1>
      <div className="error" style={{ display: error ? undefined : "none" }}>{error}</div>
      {msg && <div className="ok">{msg}</div>}
      {!view && !error && <p>Loading…</p>}
      {view && (
        <div className="grid cols2">
          <section className="card">
            <h3>Personal record</h3>
            <p style={{ margin: "4px 0" }}><b>{emp.first_name} {emp.last_name}</b></p>
            <p style={{ margin: "4px 0" }}>Email: {emp.email ?? "—"}</p>
            <p style={{ margin: "4px 0" }}>Job title: {emp.job_title ?? "—"}</p>
            <p style={{ margin: "4px 0" }}>Start date: {emp.start_date ?? "—"}</p>
            <h4>Pay terms</h4>
            {emp.terms ? (
              <p style={{ margin: "4px 0" }}>
                {money(emp.terms.amount_cents ?? 0)} per {emp.terms.pay_frequency ?? "period"}
                {emp.terms.kind ? ` (${emp.terms.kind})` : ""}
              </p>
            ) : <p style={{ margin: "4px 0" }}>No terms on file.</p>}
            <h4>Bank (last 4)</h4>
            <p style={{ margin: "4px 0" }}>{bank.account_last4 ? `•••• ${bank.account_last4}` : "No bank on file."}</p>
          </section>
          <section className="card">
            <h3>Leave balances</h3>
            {(view.leave_balances ?? []).length === 0 && <p style={{ margin: "4px 0" }}>No balances this year.</p>}
            {(view.leave_balances ?? []).map((b: any, i: number) => (
              <p key={i} style={{ margin: "4px 0" }}>{b.kind}: {b.days_left ?? b.balance_days ?? b.days ?? "—"} day(s) left</p>
            ))}
            <h4 style={{ marginTop: 16 }}>Documents</h4>
            {(view.documents ?? []).length === 0 && <p style={{ margin: "4px 0" }}>No documents.</p>}
            {(view.documents ?? []).map((d: any, i: number) => (
              <p key={i} style={{ margin: "4px 0" }}>{d.title ?? d.kind ?? "Document"}{d.expiry_date ? ` — expires ${d.expiry_date}` : ""}</p>
            ))}
          </section>
          <section className="card">
            <h3>Request a bank change</h3>
            <p style={{ margin: "4px 0" }}>Flow keeps only the last 4 digits. HR approves the change first.</p>
            <form onSubmit={requestBankChange}>
              <label>Account holder</label><input value={holder} onChange={(e) => setHolder(e.target.value)} required />
              <label>Routing (full number, only last 4 stored)</label><input value={routing} onChange={(e) => setRouting(e.target.value)} required />
              <label>Account (full number, only last 4 stored)</label><input value={account} onChange={(e) => setAccount(e.target.value)} required />
              <button className="primary" disabled={busy} style={{ marginTop: 14 }}>{busy ? "Sending…" : "Request change"}</button>
            </form>
          </section>
        </div>
      )}
    </div>
  );
}
