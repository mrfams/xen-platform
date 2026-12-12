"use client";

import { useEffect, useState } from "react";
import { api } from "../../../lib/api";

function money(c: number) { return `$${(c / 100).toFixed(2)}`; }

export default function Payroll() {
  const [runs, setRuns] = useState<any[]>([]);
  const [selected, setSelected] = useState<any>(null);
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState(false);
  const [label, setLabel] = useState("January 2024");
  const [ps, setPs] = useState("2024-01-01");
  const [pe, setPe] = useState("2024-01-31");
  const [payDate, setPayDate] = useState("2024-01-31");
  const [groups, setGroups] = useState<any[]>([]);
  const [groupId, setGroupId] = useState("");
  useEffect(() => { api.payGroups().then(setGroups).catch(() => setGroups([])); }, []);

  async function load() {
    try { setRuns(await api.payRuns()); setError(""); }
    catch (e: any) { setError(e?.message ?? "load failed"); }
  }
  useEffect(() => { load(); }, []);

  async function act(fn: () => Promise<any>, done: string) {
    setBusy(true); setError(""); setMsg("");
    try { const out = await fn(); setMsg(out?.status ? `${done}: ${out.status}` : done); load(); if (selected) { const { api: a } = await import("../../../lib/api"); setSelected(await a.payRuns().then(async (rs: any[]) => rs.find((r: any) => r.id === selected.id) ?? null)); } }
    catch (e: any) { setError(e?.message ?? "failed"); }
    finally { setBusy(false); }
  }

  async function createAndCalc(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true); setError(""); setMsg("");
    try {
      const body: any = { label, period_start: ps, period_end: pe, pay_date: payDate };
      if (groupId) body.pay_group_id = groupId;
      const created: any = await api.createPayRun(body);
      const calc: any = await api.calculatePayRun(created.id);
      setSelected(calc);
      setMsg(`Calculated: ${calc.lines?.length ?? 0} employee lines.`);
      load();
    } catch (err: any) { setError(err?.message ?? "failed"); }
    finally { setBusy(false); }
  }

  return (
    <div>
      <h1 style={{ marginTop: 0 }}>Payroll</h1>
      <p className="muted">Create a run, calculate with pack rules, approve, then post the journal. Payslip emails queue in the outbox.</p>
      {error && <div className="error">{error}</div>}
      {msg && <div className="ok">{msg}</div>}
      <div className="grid cols2" style={{ marginTop: 12 }}>
        <section className="card">
          <h3 style={{ marginTop: 0 }}>New pay run</h3>
          <form onSubmit={createAndCalc}>
            <label>Label</label><input value={label} onChange={(e) => setLabel(e.target.value)} />
            <label>Period start</label><input type="date" value={ps} onChange={(e) => setPs(e.target.value)} />
            <label>Period end</label><input type="date" value={pe} onChange={(e) => setPe(e.target.value)} />
            <label>Pay date</label><input type="date" value={payDate} onChange={(e) => setPayDate(e.target.value)} />
            <label>Pay group (all staff if blank)</label>
            <select value={groupId} onChange={(e) => setGroupId(e.target.value)}>
              <option value="">All staff</option>
              {groups.map((g) => <option key={g.id} value={g.id}>{g.name ?? g.code ?? g.id}</option>)}
            </select>
            <button className="primary" disabled={busy} style={{ marginTop: 14 }}>{busy ? "Working…" : "Create + calculate"}</button>
          </form>
          <h3>Runs</h3>
          {runs.map((r) => (
            <div key={r.id} className="row spread" style={{ padding: "6px 0", borderBottom: "1px solid var(--line)" }}>
              <span>{r.label} <span className="badge">{r.status}</span></span>
              <button className="ghost" onClick={async () => { try { const { api: a } = await import("../../../lib/api"); const all = await a.payRuns(); setSelected(all.find((x: any) => x.id === r.id) ?? r); } catch {} }}>View</button>
            </div>
          ))}
          {runs.length === 0 && <p className="muted">No runs yet.</p>}
        </section>
        <section className="card">
          <h3 style={{ marginTop: 0 }}>Detail</h3>
          {!selected && <p className="muted">Select or calculate a run.</p>}
          {selected && (
            <>
              <p><b>{selected.label}</b> · {selected.period_start} → {selected.period_end} · <span className="badge">{selected.status}</span></p>
              <div className="row">
                <button className="primary" disabled={busy} onClick={() => act(() => api.approvePayRun(selected.id), "approved")}>Approve</button>
                <button className="primary" disabled={busy} onClick={() => act(() => api.postPayRun(selected.id), "posted")}>Post journal + queue payslips</button>
              </div>
              <table style={{ marginTop: 12 }}>
                <thead><tr><th>Employee</th><th className="num">Gross</th><th className="num">Federal</th><th className="num">FICA</th><th className="num">Net</th></tr></thead>
                <tbody>
                  {(selected.lines ?? []).map((l: any) => (
                    <tr key={l.employee_id}><td>{l.name}</td><td className="num">{money(l.gross_cents)}</td><td className="num">{money(l.federal_tax_cents)}</td><td className="num">{money(l.fica_cents)}</td><td className="num"><b>{money(l.net_cents)}</b></td></tr>
                  ))}
                  {(!selected.lines || selected.lines.length === 0) && <tr><td colSpan={5} className="muted">Calculate to see lines.</td></tr>}
                </tbody>
              </table>
            </>
          )}
        </section>
      </div>
    </div>
  );
}
