"use client";

import { useEffect, useState } from "react";
import { api } from "../../../lib/api";

function money(c: number) { return `$${(c / 100).toFixed(2)}`; }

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
      <h1 style={{ marginTop: 0 }}>Employees ({total})</h1>
      <div className="row"><input placeholder="Search name" value={q} onChange={(e) => setQ(e.target.value)} style={{ maxWidth: 320 }} /></div>
      {error && <div className="error">{error}</div>}
      {msg && <div className="ok">{msg}</div>}
      <div className="grid cols2" style={{ marginTop: 14 }}>
        <section className="card">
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
        <section className="card">
          <table>
            <thead><tr><th>Name</th><th>Email</th><th>Status</th><th>Salary</th><th>Bank</th></tr></thead>
            <tbody>
              {items.map((e) => (
                <tr key={e.id}><td>{e.first_name} {e.last_name}</td><td>{e.email}</td><td>{e.status}</td>
                <td className="num">{e.terms?.[0] ? money(e.terms[0].amount_cents) : "—"}</td><td>{e.bank_last4 ? "••••" + e.bank_last4 : "—"}</td></tr>
              ))}
              {items.length === 0 && <tr><td colSpan={5} className="muted">No employees yet.</td></tr>}
            </tbody>
          </table>
        </section>
      </div>
    </div>
  );
}
