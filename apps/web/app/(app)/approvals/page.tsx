"use client";

import { useEffect, useState } from "react";
import { api } from "../../../lib/api";

export default function Approvals() {
  const [items, setItems] = useState<any[]>([]);
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState(false);

  async function load() {
    try { setItems(await api.pendingActions()); setError(""); }
    catch (e: any) { setError(e?.message ?? "load failed"); }
  }
  useEffect(() => { load(); }, []);

  async function decide(id: string, approve: boolean) {
    setBusy(true); setError(""); setMsg("");
    try {
      await api.decideAction(id, approve);
      setMsg(approve ? "Approved and executed." : "Rejected.");
      load();
    } catch (e: any) { setError(e?.message ?? "failed"); }
    finally { setBusy(false); }
  }

  async function proposeDraftPayroll() {
    setBusy(true); setError(""); setMsg("");
    try {
      const run: any = await api.createPayRun({ label: "Agent draft", period_start: "2024-01-01", period_end: "2024-01-31", pay_date: "2024-01-31" });
      const out: any = await api.proposeAction({ tool_key: "payroll.draft_run", payload: { pay_run_id: run.id } });
      setMsg(`Agent action ${out.id} created (${out.status}).`);
      load();
    } catch (e: any) { setError(e?.message ?? "failed"); }
    finally { setBusy(false); }
  }

  return (
    <div>
      <h1 style={{ marginTop: 0 }}>Approvals queue</h1>
      <p className="muted">Agent writes are drafts until you approve. Policy caps block over-limit actions.</p>
      <button className="primary" disabled={busy} onClick={proposeDraftPayroll}>Agent: draft a pay run</button>
      {error && <div className="error">{error}</div>}
      {msg && <div className="ok">{msg}</div>}
      <section className="card" style={{ marginTop: 14 }}>
        {items.length === 0 ? <p className="muted">Queue is empty.</p> : items.map((a) => (
          <div key={a.id} style={{ borderBottom: "1px solid var(--line)", padding: "10px 0" }}>
            <div className="row spread">
              <span><b>{a.tool_key}</b> · {a.risk} · <span className="badge">{a.status}</span></span>
              <span className="muted">{a.created_at}</span>
            </div>
            <pre style={{ whiteSpace: "pre-wrap", fontSize: 12, color: "var(--muted)" }}>{JSON.stringify(a.payload, null, 2)}</pre>
            {a.status === "pending" && (
              <div className="row">
                <button className="primary" disabled={busy} onClick={() => decide(a.id, true)}>Approve</button>
                <button className="danger" disabled={busy} onClick={() => decide(a.id, false)}>Reject</button>
              </div>
            )}
          </div>
        ))}
      </section>
    </div>
  );
}
