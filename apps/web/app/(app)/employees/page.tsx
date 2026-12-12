"use client";

import { useEffect, useState } from "react";
import { api } from "../../../lib/api";
import { badgeClass, moneyFmt } from "../../../lib/ui";

export default function Employees() {
  const [items, setItems] = useState<any[]>([]);
  const [total, setTotal] = useState(0);
  const [q, setQ] = useState("");
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");
  const [first, setFirst] = useState("");
  const [last, setLast] = useState("");
  const [email, setEmail] = useState("");
  const [start, setStart] = useState("2024-01-01");
  const [salary, setSalary] = useState("60000");
  const [busy, setBusy] = useState(false);

  async function load() {
    try {
      const out = await api.employees(q);
      setItems(out.items ?? []);
      setTotal(out.total ?? 0);
      setError("");
    } catch (e: any) { setError(e?.message ?? "load failed"); }
  }
  useEffect(() => { load(); }, [q]);

  async function create(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true); setError(""); setMsg("");
    try {
      const emp: any = await api.createEmployee({ first_name: first, last_name: last, email, start_date: start, custom_fields: {} });
      await api.createTerm({ employee_id: emp.id, kind: "salary", amount_cents: Math.round(parseFloat(salary || "0") * 100), pay_frequency: "monthly", effective_from: start });
      setMsg("Employee added with salary term.");
      setFirst(""); setLast(""); setEmail("");
      load();
    } catch (err: any) { setError(err?.message ?? "create failed"); }
    finally { setBusy(false); }
  }

  return (
    <div>
      <div className="row spread" style={{ alignItems: "flex-start" }}>
        <div>
          <h1 style={{ margin: "0 0 4px" }}>Employees ({total})</h1>
          <p className="muted" style={{ margin: 0 }}>People, pay terms, and bank details. Salary is hidden from staff who must not see pay.</p>
        </div>
        <input placeholder="Search name" value={q} onChange={(e) => setQ(e.target.value)} style={{ maxWidth: 260 }} aria-label="Search employees" />
      </div>
      {error && <div className="error">{error}</div>}
      {msg && <div className="ok" style={{ margin: "10px 0" }}>{msg}</div>}

      <section className="card" style={{ marginTop: 14 }}>
        <div className="table-wrap">
          <table>
            <thead><tr><th>Name</th><th>Email</th><th>Status</th><th className="num">Salary</th><th>Bank</th></tr></thead>
            <tbody>
              {items.map((e) => (
                <tr key={e.id}>
                  <td><b>{e.first_name} {e.last_name}</b></td>
                  <td>{e.email ?? "—"}</td>
                  <td><span className={`badge ${badgeClass(e.status)}`}>{e.status ?? "—"}</span></td>
                  <td className="num">{e.terms?.[0] ? moneyFmt(e.terms[0].amount_cents) : "—"}</td>
                  <td>{e.bank_last4 ? "••••" + e.bank_last4 : "—"}</td>
                </tr>
              ))}
              {items.length === 0 && <tr><td colSpan={5} className="muted">No employees yet. Add the first one below.</td></tr>}
            </tbody>
          </table>
        </div>
      </section>

      <section className="card" style={{ marginTop: 14, maxWidth: 520 }}>
        <h3 style={{ marginTop: 0 }}>Add employee</h3>
        <form onSubmit={create}>
          <label>First name</label><input value={first} onChange={(e) => setFirst(e.target.value)} required />
          <label>Last name</label><input value={last} onChange={(e) => setLast(e.target.value)} required />
          <label>Email</label><input type="email" value={email} onChange={(e) => setEmail(e.target.value)} />
          <label>Start date</label><input type="date" value={start} onChange={(e) => setStart(e.target.value)} />
          <label>Annual salary (USD)</label><input inputMode="decimal" value={salary} onChange={(e) => setSalary(e.target.value)} />
          <button className="primary" disabled={busy} style={{ marginTop: 14 }}>{busy ? "Saving…" : "Add employee"}</button>
        </form>
      </section>
    </div>
  );
}
