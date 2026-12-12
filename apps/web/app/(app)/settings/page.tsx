"use client";

import { useEffect, useState } from "react";
import { api } from "../../../lib/api";
import { useTheme, type ThemeMode } from "../../../lib/theme";

export default function Settings() {
  const { mode, setMode } = useTheme();
  const [docs, setDocs] = useState<any[]>([]);
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState(false);
  const [form, setForm] = useState({ title: "", source_kind: "text", source_url: "", body: "" });
  const [query, setQuery] = useState("");
  const [results, setResults] = useState<any[]>([]);

  async function load() {
    try { setDocs(await api.knowledge()); setError(""); }
    catch (e: any) { setError(e?.message ?? "load failed"); }
  }
  useEffect(() => { load(); }, []);

  async function add(e: any) {
    e.preventDefault();
    setBusy(true); setError(""); setMsg("");
    try { await api.createKnowledge(form); setMsg("Document saved."); setForm({ title: "", source_kind: "text", source_url: "", body: "" }); load(); }
    catch (e2: any) { setError(e2?.message ?? "failed"); }
    finally { setBusy(false); }
  }

  async function search() {
    try {
      const res = await fetch(`/v1/agents/knowledge/search?q=${encodeURIComponent(query)}`, { headers: { Authorization: `Bearer ${localStorage.getItem("flow_token") ?? ""}` } });
      const j = await res.json();
      setResults(Array.isArray(j) ? j : []);
    } catch (e: any) { setError(e?.message ?? "search failed"); }
  }

  return (
    <div>
      <h1 style={{ marginTop: 0 }}>Settings</h1>
      <p className="muted">Knowledge documents feed the agent. Search returns short excerpts, never whole files.</p>
      {error && <div className="error">{error}</div>}
      {msg && <div className="ok" style={{ margin: "10px 0" }}>{msg}</div>}

      <section className="card" style={{ marginTop: 14 }}>
        <h3 style={{ marginTop: 0 }}>Appearance</h3>
        <p className="muted">Light, dark, or your system setting. Saved on this device.</p>
        <div className="theme-opts" style={{ maxWidth: 520, marginTop: 10 }}>
          {(["light", "dark", "system"] as ThemeMode[]).map((m) => (
            <button key={m} type="button" className={`theme-opt ${mode === m ? "on" : ""}`} onClick={() => setMode(m)}>
              <span className="theme-swatch">
                <span className={m === "light" ? "sw-light-a" : m === "dark" ? "sw-dark-a" : "sw-sys-a"} />
                <span className={m === "light" ? "sw-light-b" : m === "dark" ? "sw-dark-b" : "sw-sys-b"} />
                <span className={m === "light" ? "sw-light-c" : m === "dark" ? "sw-dark-c" : "sw-sys-c"} />
              </span>
              {m === "light" ? "Light" : m === "dark" ? "Dark" : "System"}
            </button>
          ))}
        </div>
      </section>

      <div className="grid cols2">
        <section className="card">
          <h3 style={{ marginTop: 0 }}>Add knowledge document</h3>
          <form onSubmit={add} style={{ display: "grid", gap: 8 }}>
            <div><label>Title</label><input required value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} /></div>
            <div><label>Kind</label><select value={form.source_kind} onChange={(e) => setForm({ ...form, source_kind: e.target.value })}><option value="text">text</option><option value="url">url</option></select></div>
            {form.source_kind === "url" && <div><label>URL</label><input value={form.source_url} onChange={(e) => setForm({ ...form, source_url: e.target.value })} /></div>}
            <div><label>Body</label><textarea rows={6} value={form.body} onChange={(e) => setForm({ ...form, body: e.target.value })} /></div>
            <button className="primary" disabled={busy} type="submit">Save document</button>
          </form>
        </section>
        <section className="card">
          <h3 style={{ marginTop: 0 }}>Search knowledge</h3>
          <div className="row">
            <input value={query} onChange={(e) => setQuery(e.target.value)} placeholder="Search words…" style={{ flex: 1 }} />
            <button className="ghost" onClick={search}>Search</button>
          </div>
          {results.map((r, i) => (
            <div key={r.id ?? i} style={{ borderBottom: "1px solid var(--line)", padding: "8px 0" }}>
              <b>{r.title}</b><p className="muted" style={{ whiteSpace: "pre-wrap" }}>{r.excerpt}</p>
            </div>
          ))}
          <h3>Documents ({docs.length})</h3>
          {docs.length === 0 ? <p className="muted">No documents yet.</p> : docs.map((d) => (
            <div key={d.id} className="row spread" style={{ padding: "6px 0", borderBottom: "1px solid var(--line)" }}>
              <span>{d.title} <span className="badge">{d.source_kind}</span></span>
              <button className="danger" disabled={busy} onClick={async () => { try { await api.deleteKnowledge(d.id); load(); } catch (e: any) { setError(e?.message ?? "failed"); } }}>Delete</button>
            </div>
          ))}
        </section>
      </div>

      <section className="card" style={{ marginTop: 14 }}>
        <h3 style={{ marginTop: 0 }}>Packs & rules</h3>
        <p>Country packs are data. Install US or UK pack, then adjust rules with zero code change. Open <a href="/flex">Rules &amp; fields</a> or <a href="/dashboard">Dashboard</a> to install packs.</p>
      </section>
    </div>
  );
}
