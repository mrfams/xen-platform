"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { api } from "../../../lib/api";
import { ActionCard } from "../../../lib/ui";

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
      setMsg(approve ? "Approved and executed." : "Rejected. Nothing changed.");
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
      <div className="row spread" style={{ alignItems: "flex-start" }}>
        <div>
          <h1 style={{ margin: "0 0 4px" }}>Approvals queue ({items.length})</h1>
          <p className="muted" style={{ margin: 0 }}>Agent writes are drafts until you approve. Policy caps block over-limit actions.</p>
        </div>
        <button className="primary" disabled={busy} onClick={proposeDraftPayroll}>Agent: draft a pay run</button>
      </div>
      {error && <div className="error">{error}</div>}
      {msg && <div className="ok" style={{ margin: "10px 0" }}>{msg}</div>}
      {items.length === 0 ? (
        <div className="empty" style={{ marginTop: 16 }}>
          <p style={{ margin: "0 0 10px" }}>Queue is empty. Nothing waits for your approval.</p>
          <Link href="/chat"><button className="primary btn-sm" type="button">Ask the agent</button></Link>
        </div>
      ) : (
        <div style={{ display: "grid", gap: 10, marginTop: 16 }}>
          {items.map((a) => <ActionCard key={a.id} a={a} busy={busy} onDecide={decide} />)}
        </div>
      )}
    </div>
  );
}
