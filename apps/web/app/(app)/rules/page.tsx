"use client";

import { useCallback, useEffect, useState } from "react";
import { api } from "../../../lib/api";

export default function RulesPage() {
  const [rules, setRules] = useState<any[]>([]);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const [code, setCode] = useState("");
  const [expr, setExpr] = useState("");
  const [country, setCountry] = useState("");
  const [dept, setDept] = useState("");
  const [creating, setCreating] = useState(false);

  const load = useCallback(async () => {
    setErr("");
    try {
      const r = await api.rules();
      setRules(Array.isArray(r) ? r : []);
    } catch (e: any) {
      setErr(e?.message ?? String(e));
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const approve = async (id: string) => {
    setBusy(true);
    try {
      await api.approveRule(id);
      await load();
    } catch (e: any) {
      setErr(e?.message ?? String(e));
    } finally {
      setBusy(false);
    }
  };

  const createOverride = async () => {
    setCreating(true);
    setErr("");
    try {
      await api.createRule({
        code,
        expression: expr,
        country: country || undefined,
        department_id: dept || undefined,
        scope: "tenant",
      });
      setCode("");
      setExpr("");
      setCountry("");
      setDept("");
      await load();
    } catch (e: any) {
      setErr(e?.message ?? String(e));
    } finally {
      setCreating(false);
    }
  };

  const deactivate = async (id: string) => {
    setBusy(true);
    try {
      await api.deactivateRule(id);
      await load();
    } catch (e: any) {
      setErr(e?.message ?? String(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <div style={{ padding: 24 }}>
      <h1>Rules</h1>
      <div style={{ marginBottom: 16, padding: 12, border: "1px solid #ddd" }}>
        <h3>Create tenant override</h3>
        <input placeholder="code" value={code} onChange={(e) => setCode(e.target.value)} />
        <input
          placeholder="expression"
          value={expr}
          onChange={(e) => setExpr(e.target.value)}
          style={{ width: 300 }}
        />
        <input
          placeholder="country (optional)"
          value={country}
          onChange={(e) => setCountry(e.target.value)}
        />
        <input
          placeholder="department id (optional)"
          value={dept}
          onChange={(e) => setDept(e.target.value)}
        />
        <button disabled={creating || !code || !expr} onClick={createOverride}>
          Create draft
        </button>
      </div>
      {err && <p style={{ color: "red" }}>{err}</p>}
      <table style={{ width: "100%", borderCollapse: "collapse" }}>
        <thead>
          <tr>
            <th align="left">Code</th>
            <th align="left">Status</th>
            <th align="left">Country</th>
            <th align="left">Actions</th>
          </tr>
        </thead>
        <tbody>
          {rules.map((r) => (
            <tr key={r.id}>
              <td>{r.code}</td>
              <td>{r.status}</td>
              <td>{r.country || "-"}</td>
              <td>
                {r.status === "draft" && (
                  <button disabled={busy} onClick={() => approve(r.id)}>
                    Approve
                  </button>
                )}
                {r.status === "approved" && (
                  <button disabled={busy} onClick={() => deactivate(r.id)}>
                    Deactivate
                  </button>
                )}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
