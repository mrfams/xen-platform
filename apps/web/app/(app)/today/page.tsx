"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { api, money } from "../../../lib/api";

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
        {findings.length === 0 ? <p className="muted">Nothing found. The agent checks bank details, pay terms, documents, leave, timesheets, journals and pay dates.</p> : (
          findings.map((f, i) => (
            <div key={i} className="row spread" style={{ borderBottom: "1px solid var(--line)", padding: "10px 0" }}>
              <span><b>{f.kind}</b> — {f.detail}</span>
              <span className="badge">{f.provenance ?? "detector"}</span>
            </div>
          ))
        )}
      </section>

      <h2>Waiting for you ({pending.length})</h2>
      <section className="card">
        {pending.length === 0 ? <p className="muted">No drafts wait for approval. <Link href="/chat">Ask the agent</Link> to prepare work.</p> : (
          pending.map((a) => (
            <div key={a.id} style={{ borderBottom: "1px solid var(--line)", padding: "12px 0" }}>
              <div className="row spread">
                <span><b>{a.tool_key}</b> · {a.risk} · <span className="badge">{a.status}</span></span>
                <span className="muted">{a.created_at}</span>
              </div>
              <pre style={{ whiteSpace: "pre-wrap", fontSize: 12, color: "var(--muted)", margin: "8px 0" }}>{JSON.stringify(a.payload, null, 2)}</pre>
              {typeof a.payload?.amount_cents === "number" && <p className="money">Amount: {money(a.payload.amount_cents)}</p>}
              {a.status === "pending" && (
                <div className="row">
                  <button className="primary" disabled={busy} onClick={() => decide(a.id, true)}>Approve</button>
                  <button className="danger" disabled={busy} onClick={() => decide(a.id, false)}>Reject</button>
                </div>
              )}
            </div>
          ))
        )}
      </section>

      <p className="muted" style={{ marginTop: 14 }}>
        Full queue: <Link href="/approvals">Approvals</Link> · Agent control: <Link href="/agents">Agents</Link>
      </p>
    </div>
  );
}
