"use client";

import { useEffect, useState } from "react";
import { api } from "../../../lib/api";
import { badgeClass, humanKey } from "../../../lib/ui";

export default function Flex() {
  const [rules, setRules] = useState<any[]>([]);
  const [objects, setObjects] = useState<any[]>([]);
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState(false);
  const [code, setCode] = useState("my_overtime_rate");
  const [expr, setExpr] = useState("gross_cents * 0.062");
  const [fieldKey, setFieldKey] = useState("shirt_size");
  const [fieldLabel, setFieldLabel] = useState("Shirt size");

  async function load() {
    try {
      setRules(await api.rules());
      setObjects(await api.metaObjects());
      setError("");
    } catch (e: any) { setError(e?.message ?? "load failed"); }
  }
  useEffect(() => { load(); }, []);

  async function testRule() {
    setError(""); setMsg(""); setBusy(true);
    try {
      await api.testRule(expr, [{ input: { gross_cents: 100000 }, expected: 6200 }]);
      setMsg("Rule test passed.");
    } catch (e: any) { setError(e?.message ?? "test failed"); }
    finally { setBusy(false); }
  }

  async function createRule() {
    setBusy(true); setError(""); setMsg("");
    try {
      await api.createRule({
        code, scope: "tenant", module: "payroll", expression: expr,
        params: {}, test_cases: [{ input: { gross_cents: 100000 }, expected: 6200 }],
      });
      setMsg("Rule drafted (needs approval).");
      load();
    } catch (e: any) { setError(e?.message ?? "failed"); }
    finally { setBusy(false); }
  }

  async function addField() {
    setBusy(true); setError(""); setMsg("");
    try {
      await api.addField({ object_key: "employee", key: fieldKey, label: fieldLabel, type: "text", required: false });
      setMsg("Custom field added — no code change, no deploy.");
      load();
    } catch (e: any) { setError(e?.message ?? "failed"); }
    finally { setBusy(false); }
  }

  return (
    <div>
      <h1 style={{ marginTop: 0 }}>Rules &amp; custom fields</h1>
      <p className="muted">Variation is data. Add a rule or a field here; core code never changes.</p>
      {error && <div className="error">{error}</div>}
      {msg && <div className="ok">{msg}</div>}
      <div className="grid cols2" style={{ marginTop: 12 }}>
        <section className="card">
          <h3 style={{ marginTop: 0 }}>Rules ({rules.length})</h3>
          {rules.map((r) => (
            <div key={r.id} style={{ borderBottom: "1px solid var(--line)", padding: "6px 0" }}>
              <b>{r.code}</b> · {r.module} · <span className={`badge ${badgeClass(r.status)}`}>{r.status}</span>
              <div className="muted" style={{ fontSize: 13 }}>{r.expression}</div>
            </div>
          ))}
          <h3>Draft a rule</h3>
          <label>Code</label><input value={code} onChange={(e) => setCode(e.target.value)} />
          <label>Expression</label><input value={expr} onChange={(e) => setExpr(e.target.value)} />
          <div className="row" style={{ marginTop: 12 }}>
            <button className="ghost" disabled={busy} onClick={testRule}>Test</button>
            <button className="primary" disabled={busy} onClick={createRule}>Save draft</button>
          </div>
        </section>
        <section className="card">
          <h3 style={{ marginTop: 0 }}>Objects &amp; fields</h3>
          {objects.map((o) => (
            <div key={o.key} style={{ borderBottom: "1px solid var(--line)", padding: "6px 0" }}>
              <b>{o.label}</b> {o.is_core && <span className="badge accent">core</span>}
              <div className="chip-row" style={{ marginTop: 6 }}>{(o.fields ?? []).map((f: any) => <span key={f.key} className="badge">{humanKey(f.key)}</span>)}{(o.fields ?? []).length === 0 && <span className="muted" style={{ fontSize: 13 }}>no fields</span>}</div>
            </div>
          ))}
          <h3>Add employee field</h3>
          <label>Key</label><input value={fieldKey} onChange={(e) => setFieldKey(e.target.value)} />
          <label>Label</label><input value={fieldLabel} onChange={(e) => setFieldLabel(e.target.value)} />
          <button className="primary" disabled={busy} onClick={addField} style={{ marginTop: 12 }}>Add field</button>
        </section>
      </div>
    </div>
  );
}
