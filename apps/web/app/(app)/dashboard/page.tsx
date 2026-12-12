"use client";

import { useEffect, useState } from "react";
import { api } from "../../../lib/api";
import { badgeClass, humanKey } from "../../../lib/ui";

export default function Dashboard() {
  const [msg, setMsg] = useState("");
  const [error, setError] = useState("");
  const [findings, setFindings] = useState<any[]>([]);
  const [caps, setCaps] = useState<any[]>([]);
  const [pending, setPending] = useState(0);
  const [busy, setBusy] = useState(false);

  async function load() {
    try {
      const [f, c] = await Promise.all([api.detectors(), api.capabilities()]);
      setFindings(Array.isArray(f) ? f : []);
      setCaps(Array.isArray(c) ? c : []);
      try { const p = await api.pendingActions(); setPending(Array.isArray(p) ? p.length : 0); } catch {}
      setError("");
    } catch (e: any) {
      setError(e?.message ?? "load failed");
    }
  }
  useEffect(() => { load(); }, []);

  async function installPack(kind: "us" | "uk" | "gm") {
    setBusy(true); setMsg(""); setError("");
    try {
      if (kind === "us") await api.installUSPack();
      else if (kind === "uk") await api.installUKPack();
      else await api.installGMPack();
      const label = kind === "us" ? "US" : kind === "uk" ? "UK" : "Gambia";
      setMsg(`${label} pack installed: accounts, pay elements, tax rules, payslip template, agent policies.`);
      load();
    } catch (e: any) {
      setError(e?.message ?? "install failed");
    } finally { setBusy(false); }
  }

  return (
    <div>
      <div className="row spread">
        <h1 style={{ margin: 0 }}>Dashboard</h1>
        <button className="ghost btn-sm" onClick={load}>Refresh</button>
      </div>
      <p className="muted">The agent detects work. You approve it. Money math is tested code, never the model.</p>
      {error && <div className="error">{error}</div>}
      {msg && <div className="ok" style={{ margin: "10px 0" }}>{msg}</div>}

      <div className="stat-grid" style={{ marginTop: 14 }}>
        <div className="stat"><div className="stat-k">Findings</div><div className="stat-v">{findings.length}</div></div>
        <div className="stat"><div className="stat-k">Waiting for you</div><div className="stat-v">{pending}</div></div>
        <div className="stat"><div className="stat-k">Capabilities</div><div className="stat-v">{caps.length}</div></div>
      </div>

      <div className="grid cols2" style={{ marginTop: 14 }}>
        <section className="card">
          <h3 style={{ marginTop: 0 }}>Setup</h3>
          <p className="muted">Install a country starter pack once per company. Packs are data — accounts, tax rules, and policies, no code change.</p>
          <div className="row">
            <button className="primary btn-sm" disabled={busy} onClick={() => installPack("us")}>{busy ? "Installing…" : "Install US pack"}</button>
            <button className="ghost btn-sm" disabled={busy} onClick={() => installPack("uk")}>Install UK pack</button>
            <button className="ghost btn-sm" disabled={busy} onClick={() => installPack("gm")}>Install Gambia pack</button>
          </div>
          <p className="muted" style={{ marginTop: 10 }}>Other country?           <a href="/flex">Add your own rules and fields</a> under Rules &amp; fields — no deploy needed.</p>
        </section>
        <section className="card">
          <h3 style={{ marginTop: 0 }}>Agent detectors ({findings.length})</h3>
          {findings.length === 0 ? <p className="muted">No findings. Add employees and bank details, then refresh.</p> : findings.map((f: any, i: number) => (
            <div key={i} className="finding-row">
              <div className="finding-icon" aria-hidden="true">!</div>
              <div>
                <b>{humanKey(f.kind || "Finding")}</b>
                <div className="muted">{f.detail}</div>
              </div>
              {f.severity && <span className={`badge ${badgeClass(f.severity)}`}>{f.severity}</span>}
            </div>
          ))}
        </section>
      </div>

      <section className="card" style={{ marginTop: 14 }}>
        <h3 style={{ marginTop: 0 }}>Capabilities ({caps.length})</h3>
        {caps.length === 0 ? <p className="muted">Install a pack to register capabilities.</p> : (
          <div className="table-wrap"><table><thead><tr><th>Module</th><th>Capability</th><th>Description</th><th>Test</th></tr></thead>
          <tbody>{caps.map((c: any, i: number) => <tr key={i}><td>{c.module}</td><td>{c.capability}</td><td>{c.description}</td><td className="muted">{c.test_ref}</td></tr>)}</tbody></table></div>
        )}
      </section>
    </div>
  );
}
