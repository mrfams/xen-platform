"use client";

import { useEffect, useState } from "react";
import { api } from "../../../lib/api";
import { badgeClass, prettyTool, riskClass } from "../../../lib/ui";

export default function AgentsPage() {
  const [tools, setTools] = useState<any[]>([]);
  const [runs, setRuns] = useState<any[]>([]);
  const [identities, setIdentities] = useState<any[]>([]);
  const [policies, setPolicies] = useState<any[]>([]);
  const [memories, setMemories] = useState<any[]>([]);
  const [gaps, setGaps] = useState<any[]>([]);
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState(false);
  const [newName, setNewName] = useState("");
  const [policyForm, setPolicyForm] = useState({ tool_key: "", risk: "write_draft", amount_cap_cents: "", enabled: true });
  const [memForm, setMemForm] = useState({ kind: "preference", subject: "", body: "" });
  const [gapForm, setGapForm] = useState({ capability: "", detail: "", kind: "configure" });

  async function load() {
    try {
      setTools(await api.tools());
      setRuns(await api.agentRuns());
      setIdentities(await api.identities());
      setPolicies(await api.policies());
      setMemories(await api.memories());
      setGaps(await api.gaps());
      setError("");
    } catch (e: any) { setError(e?.message ?? "load failed"); }
  }
  useEffect(() => { load(); }, []);

  async function run(fn: () => Promise<any>, okText: string) {
    setBusy(true); setError(""); setMsg("");
    try { await fn(); setMsg(okText); load(); }
    catch (e: any) { setError(e?.message ?? "failed"); }
    finally { setBusy(false); }
  }

  return (
    <div>
      <div className="row spread">
        <h1 style={{ margin: 0 }}>Agents</h1>
        <button className="ghost" onClick={load}>Refresh</button>
      </div>
      <p className="muted">Agent runs, memory, kill switch, and tool policies. Draft first. Humans approve money.</p>
      {error && <div className="error">{error}</div>}
      {msg && <div className="ok" style={{ margin: "10px 0" }}>{msg}</div>}

      <div className="grid cols2" style={{ marginTop: 14 }}>
        <section className="card">
          <h3 style={{ marginTop: 0 }}>Identities & kill switch ({identities.length})</h3>
          {identities.length === 0 ? <p className="muted">No agent identities.</p> : identities.map((a) => (
            <div key={a.id} className="row spread" style={{ borderBottom: "1px solid var(--line)", padding: "8px 0" }}>
              <span><b>{a.name}</b> · {a.role} · <span className={`badge ${a.enabled ? "good" : "bad"}`}>{a.enabled ? "enabled" : "disabled"}</span></span>
              <button className="ghost" disabled={busy} onClick={() => run(() => api.killSwitch(a.id, !a.enabled), a.enabled ? "Agent disabled." : "Agent enabled.")}>{a.enabled ? "Disable" : "Enable"}</button>
            </div>
          ))}
          <div className="row" style={{ marginTop: 10 }}>
            <input value={newName} onChange={(e) => setNewName(e.target.value)} placeholder="New agent name" style={{ flex: 1 }} />
            <button className="primary" disabled={busy || !newName.trim()} onClick={() => run(() => api.proposeAction({ tool_key: "memory.write", payload: { kind: "fact", body: `Agent created: ${newName}` } }), "Saved. (Identity creation is via the API.)")}>Create note</button>
          </div>
        </section>

        <section className="card">
          <h3 style={{ marginTop: 0 }}>Recent runs ({runs.length})</h3>
          {runs.length === 0 ? <p className="muted">No runs yet. Chat creates a run.</p> : (
            <table><thead><tr><th>Goal</th><th>Status</th><th>When</th></tr></thead>
            <tbody>{runs.slice(0, 10).map((r) => <tr key={r.id}><td>{r.goal}</td><td><span className={`badge ${badgeClass(r.status)}`}>{r.status}</span></td><td className="muted">{r.created_at}</td></tr>)}</tbody></table>
          )}
        </section>
      </div>

      <section className="card" style={{ marginTop: 14 }}>
        <h3 style={{ marginTop: 0 }}>Tools ({tools.length})</h3>
        <div className="chip-row">
          {tools.map((t) => <span key={t.key} className={`badge ${riskClass(t.risk)}`}>{prettyTool(t.key)} · {t.risk}</span>)}
        </div>
      </section>

      <div className="grid cols2" style={{ marginTop: 14 }}>
        <section className="card">
          <h3 style={{ marginTop: 0 }}>Policies</h3>
          <p className="muted">Latest row per tool wins. Amount cap blocks bigger drafts.</p>
          {policies.map((p) => (
            <div key={p.id} className="row spread" style={{ padding: "6px 0", borderBottom: "1px solid var(--line)" }}>
              <span><b>{prettyTool(p.tool_key)}</b> · <span className={`badge ${riskClass(p.risk)}`}>{p.risk}</span> · cap {p.amount_cap_cents ?? "—"} · <span className={`badge ${p.enabled ? "good" : "bad"}`}>{p.enabled ? "on" : "off"}</span></span>
            </div>
          ))}
          <div style={{ display: "grid", gap: 8, marginTop: 10 }}>
            <select value={policyForm.tool_key} onChange={(e) => setPolicyForm({ ...policyForm, tool_key: e.target.value })}>
              <option value="">Choose tool…</option>
              {tools.map((t) => <option key={t.key} value={t.key}>{t.key}</option>)}
            </select>
            <select value={policyForm.risk} onChange={(e) => setPolicyForm({ ...policyForm, risk: e.target.value })}>
              <option value="read">read</option><option value="write_draft">write_draft</option><option value="write_direct">write_direct</option>
            </select>
            <input inputMode="numeric" value={policyForm.amount_cap_cents} onChange={(e) => setPolicyForm({ ...policyForm, amount_cap_cents: e.target.value })} placeholder="Amount cap in cents (blank = none)" />
            <label className="row"><input type="checkbox" checked={policyForm.enabled} onChange={(e) => setPolicyForm({ ...policyForm, enabled: e.target.checked })} style={{ width: "auto" }} /> Enabled</label>
            <button className="primary" disabled={busy || !policyForm.tool_key} onClick={() => run(() => api.setPolicy({ tool_key: policyForm.tool_key, risk: policyForm.risk, amount_cap_cents: policyForm.amount_cap_cents === "" ? null : Number(policyForm.amount_cap_cents), enabled: policyForm.enabled }), "Policy saved.")}>Save policy</button>
          </div>
        </section>

        <section className="card">
          <h3 style={{ marginTop: 0 }}>Memory ({memories.length})</h3>
          {memories.length === 0 ? <p className="muted">No memories yet. Tell the agent how your company works in Chat, in normal words, and it will learn.</p> : memories.map((m) => (
            <div key={m.id} className="row spread" style={{ padding: "8px 0", borderBottom: "1px solid var(--line)" }}>
              <span><span className="badge">{m.kind}</span> {m.body}{m.subject ? <span className="muted"> ({m.subject})</span> : null}</span>
              <button className="danger" disabled={busy} onClick={() => run(() => api.deleteMemory(m.id), "Memory deleted.")}>Delete</button>
            </div>
          ))}
          <div style={{ display: "grid", gap: 8, marginTop: 10 }}>
            <select value={memForm.kind} onChange={(e) => setMemForm({ ...memForm, kind: e.target.value })}>
              <option value="preference">preference</option><option value="correction">correction</option><option value="fact">fact</option>
            </select>
            <input value={memForm.subject} onChange={(e) => setMemForm({ ...memForm, subject: e.target.value })} placeholder="Subject (optional)" />
            <textarea value={memForm.body} onChange={(e) => setMemForm({ ...memForm, body: e.target.value })} rows={2} placeholder="What should the agent remember?" />
            <button className="primary" disabled={busy || !memForm.body.trim()} onClick={() => run(() => api.createMemory(memForm), "Memory saved.")}>Save memory</button>
          </div>
          <h3 style={{ marginTop: 18 }}>Gap log ({gaps.length})</h3>
          {gaps.map((g) => <p key={g.id} style={{ margin: "4px 0" }}><span className="badge">{g.kind}</span> {g.detail}</p>)}
          <div style={{ display: "grid", gap: 8, marginTop: 10 }}>
            <input value={gapForm.capability} onChange={(e) => setGapForm({ ...gapForm, capability: e.target.value })} placeholder="Capability (optional)" />
            <input value={gapForm.detail} onChange={(e) => setGapForm({ ...gapForm, detail: e.target.value })} placeholder="What is missing?" />
            <select value={gapForm.kind} onChange={(e) => setGapForm({ ...gapForm, kind: e.target.value })}>
              <option value="configure">configure</option><option value="compose">compose</option><option value="extend">extend</option><option value="core_bug">core bug</option>
            </select>
            <button className="primary" disabled={busy || !gapForm.detail.trim()} onClick={() => run(() => api.logGap(gapForm), "Gap logged.")}>Log gap</button>
          </div>
        </section>
      </div>
    </div>
  );
}
