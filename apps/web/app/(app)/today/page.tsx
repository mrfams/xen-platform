"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { api } from "../../../lib/api";
import { ActionCard } from "../../../lib/ui";
import { IconAlert, IconCheck } from "../../../lib/icons";

export default function Today() {
  const [findings, setFindings] = useState<any[]>([]);
  const [pending, setPending] = useState<any[]>([]);
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState(false);

  async function load() {
    try {
      const t: any = await api.today();
      setFindings(t.findings ?? []);
      setPending(t.pending ?? []);
      setError("");
    } catch (e: any) { setError(e?.message ?? "load failed"); }
  }
  useEffect(() => { load(); }, []);

  async function decide(id: string, approve: boolean) {
    setBusy(true); setError(""); setMsg("");
    try {
      const out: any = await api.decideAction(id, approve);
      setMsg(approve ? `Approved. Result: ${out.result_ref ?? "done"}` : "Rejected. Nothing changed.");
      load();
    } catch (e: any) { setError(e?.message ?? "failed"); }
    finally { setBusy(false); }
  }

  return (
    <div>
      <div className="row spread">
        <h1 style={{ margin: 0 }}>Today</h1>
        <button className="ghost" onClick={load}>Refresh</button>
      </div>
      <p className="muted">What the agent found, what it proposes, and what waits for you. Money moves only after you approve.</p>
      {error && <div className="error">{error}</div>}
      {msg && <div className="ok" style={{ margin: "10px 0" }}>{msg}</div>}

      <h2>Findings ({findings.length})</h2>
      <section className="card">
        {findings.length === 0 ? (
          <div className="row" style={{ gap: 12, alignItems: "flex-start" }}>
            <span className="finding-icon ok"><IconCheck /></span>
            <span>
              <b>All clear for now.</b>
              <span className="muted" style={{ display: "block" }}>The agent checks bank details, pay terms, documents, leave, timesheets, journals and pay dates.</span>
            </span>
          </div>
        ) : (
          findings.map((f, i) => {
            const ok = ["ok", "info", "good"].includes(String(f.severity || f.level || "").toLowerCase());
            return (
              <div key={i} className="finding-row">
                <span className={`finding-icon${ok ? " ok" : ""}`}>{ok ? <IconCheck /> : <IconAlert />}</span>
                <span style={{ flex: 1, minWidth: 0 }}>
                  <b>{f.title || f.kind}</b>
                  {f.detail && <span style={{ display: "block" }}>{f.detail}</span>}
                </span>
                <span className="badge">{f.provenance ?? "detector"}</span>
              </div>
            );
          })
        )}
      </section>

      <h2 style={{ marginTop: 22 }}>Waiting for you ({pending.length})</h2>
      {pending.length === 0 ? (
        <div className="empty">
          <p style={{ margin: "0 0 10px" }}>No drafts wait for approval.</p>
          <Link href="/chat"><button className="primary btn-sm" type="button">Ask the agent</button></Link>
        </div>
      ) : (
        <div style={{ display: "grid", gap: 10 }}>
          {pending.map((a) => <ActionCard key={a.id} a={a} busy={busy} onDecide={decide} />)}
        </div>
      )}

      <p className="muted" style={{ marginTop: 14 }}>
        Full queue: <Link href="/approvals">Approvals</Link> · Agent control: <Link href="/agents">Agents</Link>
      </p>
    </div>
  );
}
