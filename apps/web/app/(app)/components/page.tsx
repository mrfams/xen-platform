"use client";

import { useCallback, useEffect, useState } from "react";
import { api } from "../../../lib/api";

export default function ComponentsPage() {
  const [list, setList] = useState<any[]>([]);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const [form, setForm] = useState<any>({
    employee_id: "",
    code: "",
    kind: "earning",
    calc_type: "fixed",
    amount_cents: 0,
    tax_treatment: "taxable",
  });

  const load = useCallback(async () => {
    try {
      const r = await api.payComponents(form.employee_id);
      setList(Array.isArray(r) ? r : []);
    } catch (e: any) {
      setErr(e?.message ?? String(e));
    }
  }, [form.employee_id]);

  useEffect(() => {
    load();
  }, [load]);

  const create = async () => {
    setBusy(true);
    setErr("");
    try {
      await api.createPayComponent(form);
      await load();
    } catch (e: any) {
      setErr(e?.message ?? String(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <div style={{ padding: 24 }}>
      <h1>Compensation components</h1>
      {err && <p style={{ color: "red" }}>{err}</p>}
      <div style={{ marginBottom: 16, display: "flex", gap: 8, flexWrap: "wrap" }}>
        <input
          placeholder="employee id"
          value={form.employee_id}
          onChange={(e) => setForm({ ...form, employee_id: e.target.value })}
        />
        <input
          placeholder="code"
          value={form.code}
          onChange={(e) => setForm({ ...form, code: e.target.value })}
        />
        <select value={form.kind} onChange={(e) => setForm({ ...form, kind: e.target.value })}>
          <option value="earning">earning</option>
          <option value="pretax">pretax</option>
          <option value="deduction">deduction</option>
          <option value="employer_cost">employer_cost</option>
        </select>
        <select
          value={form.calc_type}
          onChange={(e) => setForm({ ...form, calc_type: e.target.value })}
        >
          <option value="fixed">fixed</option>
          <option value="pct_gross">pct_gross</option>
          <option value="pct_base">pct_base</option>
        </select>
        <input
          type="number"
          placeholder="amount cents"
          value={form.amount_cents}
          onChange={(e) => setForm({ ...form, amount_cents: Number(e.target.value) })}
        />
        <button disabled={busy || !form.employee_id || !form.code} onClick={create}>
          Add
        </button>
      </div>
      <table style={{ width: "100%", borderCollapse: "collapse" }}>
        <thead>
          <tr>
            <th align="left">Code</th>
            <th align="left">Kind</th>
            <th align="left">Calc</th>
            <th align="left">Amount</th>
          </tr>
        </thead>
        <tbody>
          {list.map((c) => (
            <tr key={c.id}>
              <td>{c.code}</td>
              <td>{c.kind}</td>
              <td>{c.calc_type}</td>
              <td>{c.amount_cents}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
