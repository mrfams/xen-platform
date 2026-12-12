"use client";

import { useEffect, useState } from "react";
import { api } from "../../../lib/api";
import { badgeClass, moneyFmt } from "../../../lib/ui";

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
    try {
      const out = await fn();
      setMsg(out?.status ? `${done}: ${out.status}` : done);
      load();
      if (selected) {
        const all = await api.payRuns();
        setSelected(all.find((r: any) => r.id === selected.id) ?? null);
      }
    }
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

  const lines: any[] = selected?.lines ?? [];
  const sum = (k: string) => lines.reduce((a, l) => a + (typeof l[k] === "number" ? l[k] : 0), 0);
  const totGross = sum("gross_cents");
  const totTax = sum("federal_tax_cents") + sum("fica_cents") + sum("state_tax_cents");
  const totNet = sum("net_cents");

  return (
    <div>
      <h1 style={{ marginTop: 0 }}>Payroll</h1>
      <p className="muted">Create a run, calculate with pack rules, approve, then post the journal. Payslip emails queue in the outbox.</p>
      {error && <div className="error">{error}</div>}
      {msg && <div className="ok" style={{ margin: "10px 0" }}>{msg}</div>}

      <div className="stat-grid" style={{ marginTop: 14 }}>
        <div className="stat"><div className="stat-k">Pay runs</div><div className="stat-v">{runs.length}</div></div>
        <div className="stat"><div className="stat-k">Selected gross</div><div className="stat-v">{moneyFmt(totGross)}</div></div>
        <div className="stat"><div className="stat-k">Selected tax (employee)</div><div className="stat-v">{moneyFmt(totTax)}</div></div>
        <div className="stat"><div className="stat-k">Selected net</div><div className="stat-v">{moneyFmt(totNet)}</div></div>
      </div>

      <div className="grid cols2" style={{ marginTop: 14, alignItems: "start" }}>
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
            <button className="primary" disabled={busy} style={{ marginTop: 14, width: "100%" }}>{busy ? "Working…" : "Create + calculate"}</button>
          </form>

          <h3 style={{ marginTop: 22 }}>Runs</h3>
          {runs.length === 0 && <p className="muted">No runs yet. Create the first one above.</p>}
          {runs.map((r) => (
            <div key={r.id} className="row spread" style={{ padding: "8px 0", borderBottom: "1px solid var(--line)" }}>
              <span>{r.label} <span className={`badge ${badgeClass(r.status)}`}>{r.status}</span></span>
              <button className="ghost btn-sm" onClick={async () => { try { const all = await api.payRuns(); setSelected(all.find((x: any) => x.id === r.id) ?? r); } catch {} }}>View</button>
            </div>
          ))}
        </section>

        <section className="card">
          <h3 style={{ marginTop: 0 }}>Detail</h3>
          {!selected && <div className="empty"><p style={{ margin: 0 }}>Select a run on the left, or create and calculate a new one.</p></div>}
          {selected && (
            <>
              <div className="row spread">
                <span><b>{selected.label}</b> <span className="muted">{selected.period_start} → {selected.period_end}</span></span>
                <span className={`badge ${badgeClass(selected.status)}`}>{selected.status}</span>
              </div>
              <div className="action-fields" style={{ marginTop: 10 }}>
                <div className="f-row"><span className="f-k">Pay date</span><span className="f-v">{selected.pay_date ?? "—"}</span></div>
                <div className="f-row"><span className="f-k">Employee lines</span><span className="f-v">{lines.length}</span></div>
                <div className="f-row"><span className="f-k">Gross total</span><span className="f-v">{moneyFmt(totGross)}</span></div>
                <div className="f-row"><span className="f-k">Net total</span><span className="f-v">{moneyFmt(totNet)}</span></div>
              </div>
              <div className="row" style={{ marginTop: 12 }}>
                <button className="ghost" disabled={busy} onClick={() => act(() => api.approvePayRun(selected.id), "approved")}>Approve</button>
                <button className="primary" disabled={busy} onClick={() => act(() => api.postPayRun(selected.id), "posted")}>Post journal + queue payslips</button>
              </div>
              <div className="table-wrap" style={{ marginTop: 14 }}>
                <table>
                  <thead><tr><th>Employee</th><th className="num">Gross</th><th className="num">Federal</th><th className="num">FICA</th><th className="num">Net</th></tr></thead>
                  <tbody>
                    {lines.map((l: any) => (
                      <tr key={l.employee_id}><td>{l.name}</td><td className="num">{moneyFmt(l.gross_cents)}</td><td className="num">{moneyFmt(l.federal_tax_cents)}</td><td className="num">{moneyFmt(l.fica_cents)}</td><td className="num"><b>{moneyFmt(l.net_cents)}</b></td></tr>
                    ))}
                    {lines.length === 0 && <tr><td colSpan={5} className="muted">Calculate to see lines.</td></tr>}
                  </tbody>
                </table>
              </div>
            </>
          )}
        </section>
      </div>
    </div>
  );
}
