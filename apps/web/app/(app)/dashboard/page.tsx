"use client";

import { useEffect, useState } from "react";
import { api } from "../../../lib/api";

export default function Dashboard() {
  const [msg, setMsg] = useState("");
  const [error, setError] = useState("");
  const [findings, setFindings] = useState<any[]>([]);
  const [caps, setCaps] = useState<any[]>([]);
  const [busy, setBusy] = useState(false);

  async function load() {
    try {
      setFindings(await api.detectors());
      setCaps(await api.capabilities());
      setError("");
    } catch (e: any) {
      setError(e?.message ?? "load failed");
    }
  }
  useEffect(() => { load(); }, []);

  async function install() {
    setBusy(true); setMsg(""); setError("");
    try {
      await api.installUSPack();
      setMsg("US pack installed: accounts, pay elements, federal/FICA/FUTA rules, payslip template, agent policies.");
      load();
    } catch (e: any) {
      setError(e?.message ?? "install failed");
    } finally { setBusy(false); }
  }

  return (
    <div>
      <div className="row spread">
        <h1 style={{ margin: 0 }}>Dashboard</h1>
        <button className="ghost" onClick={load}>Refresh</button>
      </div>
      <p className="muted">The agent detects work. You approve it. Money math is tested code, never the model.</p>
      {error && <div className="error">{error}</div>}
      {msg && <div className="ok" style={{ margin: "10px 0" }}>{msg}</div>}
      <div className="grid cols2" style={{ marginTop: 16 }}>
        <section className="card">
          <h3 style={{ marginTop: 0 }}>Setup</h3>
          <p>Install the US starter pack once per company.</p>
          <button className="primary" disabled={busy} onClick={install}>{busy ? "Installing…" : "Install US pack"}</button>
        </section>
        <section className="card">
          <h3 style={{ marginTop: 0 }}>Agent detectors ({findings.length})</h3>
          {findings.length === 0 ? <p className="muted">No findings. Add employees and bank details, then refresh.</p> : (
            <ul>{findings.map((f, i) => <li key={i}><b>{f.kind}</b> — {f.detail}</li>)}</ul>
          )}
        </section>
      </div>
      <section className="card" style={{ marginTop: 14 }}>
        <h3 style={{ marginTop: 0 }}>Capabilities ({caps.length})</h3>
        {caps.length === 0 ? <p className="muted">Install the pack to register capabilities.</p> : (
          <table><thead><tr><th>Module</th><th>Capability</th><th>Description</th><th>Test</th></tr></thead>
          <tbody>{caps.map((c, i) => <tr key={i}><td>{c.module}</td><td>{c.capability}</td><td>{c.description}</td><td>{c.test_ref}</td></tr>)}</tbody></table>
        )}
      </section>
    </div>
  );
}
