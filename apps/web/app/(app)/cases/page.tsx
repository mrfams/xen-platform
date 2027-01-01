"use client";

// Sensitive HR cases: restricted access, events, and an access log on every read.
import { useEffect, useState } from "react";
import { api, hrApi, userActionFor } from "../../../lib/api";
import { badgeClass } from "../../../lib/ui";

export default function CasesPage() {
  const [employees, setEmployees] = useState<any[]>([]);
  const [cases, setCases] = useState<any[]>([]);
  const [selected, setSelected] = useState<any>(null);
  const [accessLog, setAccessLog] = useState<any[]>([]);
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState("");

  const [kind, setKind] = useState("grievance");
  const [title, setTitle] = useState("");
  const [detail, setDetail] = useState("");
  const [employeeId, setEmployeeId] = useState("");
  const [dueOn, setDueOn] = useState("");
  const [priority, setPriority] = useState("normal");
  const [eventKind, setEventKind] = useState("note");
  const [eventBody, setEventBody] = useState("");
  const [outcome, setOutcome] = useState("resolved");
  const [closeNote, setCloseNote] = useState("");

  async function load() {
    setError("");
    try {
      const [e, c] = await Promise.all([
        api.employees().catch(() => ({ items: [] })),
        hrApi.cases().catch(() => []),
      ]);
      setEmployees(e?.items ?? e ?? []);
      setCases(c ?? []);
    } catch (err: any) {
      setError(userActionFor(err));
    }
  }
  useEffect(() => {
    void load();
  }, []);

  async function openCase(id: string) {
    setError("");
    try {
      const [detail, log] = await Promise.all([hrApi.caseDetail(id), hrApi.caseAccessLog(id)]);
      setSelected(detail);
      setAccessLog(log ?? []);
    } catch (err: any) {
      setError(userActionFor(err));
    }
  }

  async function run(key: string, fn: () => Promise<unknown>, ok: string) {
    setBusy(key);
    setError("");
    setMsg("");
    try {
      await fn();
      setMsg(ok);
      await load();
      if (selected?.id) await openCase(selected.id);
    } catch (e: any) {
      setError(userActionFor(e));
    } finally {
      setBusy("");
    }
  }

  return (
    <div className="page">
      <div className="page-head">
        <h1 className="page-title">HR cases</h1>
        <p className="muted">
          Restricted records. Every read is logged. The agent cannot read case data.
        </p>
      </div>
      {error ? <div className="alert error">{error}</div> : null}
      {msg ? <div className="alert success">{msg}</div> : null}

      <div className="grid cols2">
        <section className="card">
          <h3 style={{ marginTop: 0 }}>Open a case</h3>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              void run(
                "create",
                async () => {
                  await hrApi.createCase({
                    kind,
                    title: title.trim(),
                    detail: detail.trim(),
                    employee_id: employeeId,
                    due_on: dueOn,
                    priority,
                  });
                  setTitle("");
                  setDetail("");
                  setDueOn("");
                },
                "Case opened.",
              );
            }}
            style={{ display: "grid", gap: 8 }}
          >
            <label>
              Kind
              <select value={kind} onChange={(e) => setKind(e.target.value)}>
                <option value="grievance">Grievance</option>
                <option value="disciplinary">Disciplinary</option>
                <option value="investigation">Investigation</option>
                <option value="incident">Incident</option>
                <option value="appeal">Appeal</option>
                <option value="absence">Absence</option>
              </select>
            </label>
            <label>
              Title
              <input
                className="input"
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                required
              />
            </label>
            <label>
              Detail
              <textarea
                className="input"
                value={detail}
                onChange={(e) => setDetail(e.target.value)}
                rows={3}
              />
            </label>
            <label>
              Employee
              <select value={employeeId} onChange={(e) => setEmployeeId(e.target.value)}>
                <option value="">None / general</option>
                {employees.map((e) => (
                  <option key={e.id} value={e.id}>
                    {e.first_name} {e.last_name}
                  </option>
                ))}
              </select>
            </label>
            <div className="row" style={{ gap: 8, flexWrap: "wrap" }}>
              <label>
                Due
                <input
                  className="input"
                  type="date"
                  value={dueOn}
                  onChange={(e) => setDueOn(e.target.value)}
                />
              </label>
              <label>
                Priority
                <select value={priority} onChange={(e) => setPriority(e.target.value)}>
                  <option value="low">Low</option>
                  <option value="normal">Normal</option>
                  <option value="high">High</option>
                </select>
              </label>
            </div>
            <button className="primary btn-sm" type="submit" disabled={busy !== ""}>
              Open case
            </button>
          </form>
        </section>

        <section className="card">
          <h3 style={{ marginTop: 0 }}>Cases</h3>
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Title</th>
                  <th>Kind</th>
                  <th>Status</th>
                  <th />
                </tr>
              </thead>
              <tbody>
                {cases.map((c) => (
                  <tr key={c.id}>
                    <td>{c.title}</td>
                    <td>{c.kind}</td>
                    <td>
                      <span className={`badge ${badgeClass(c.status)}`}>{c.status}</span>
                    </td>
                    <td>
                      <button
                        type="button"
                        className="ghost btn-sm"
                        onClick={() => void openCase(c.id)}
                      >
                        Open
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>
      </div>

      {selected ? (
        <div className="card" style={{ marginTop: 16 }}>
          <h3 style={{ marginTop: 0 }}>{selected.title}</h3>
          <p className="muted">
            {selected.kind} · {selected.status}
            {selected.employee_name ? ` · ${selected.employee_name}` : ""}
          </p>
          {selected.detail ? <p>{selected.detail}</p> : null}

          <h4>Events</h4>
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>When</th>
                  <th>Kind</th>
                  <th>Body</th>
                </tr>
              </thead>
              <tbody>
                {(selected.events ?? []).map((ev: any) => (
                  <tr key={ev.id}>
                    <td>{ev.created_at}</td>
                    <td>{ev.kind}</td>
                    <td>{ev.body}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          <form
            onSubmit={(e) => {
              e.preventDefault();
              void run(
                "event",
                async () => {
                  await hrApi.addCaseEvent(selected.id, {
                    kind: eventKind,
                    body: eventBody.trim(),
                  });
                  setEventBody("");
                },
                "Event added.",
              );
            }}
            className="row"
            style={{ flexWrap: "wrap", gap: 8, alignItems: "flex-end", marginTop: 10 }}
          >
            <label>
              Kind
              <select value={eventKind} onChange={(e) => setEventKind(e.target.value)}>
                <option value="note">Note</option>
                <option value="action">Action</option>
                <option value="decision">Decision</option>
              </select>
            </label>
            <label style={{ flex: "1 1 260px" }}>
              Body
              <input
                className="input"
                value={eventBody}
                onChange={(e) => setEventBody(e.target.value)}
                style={{ width: "100%" }}
              />
            </label>
            <button className="primary btn-sm" type="submit" disabled={busy !== ""}>
              Add event
            </button>
          </form>

          {selected.status !== "closed" ? (
            <form
              onSubmit={(e) => {
                e.preventDefault();
                void run(
                  "close",
                  async () => {
                    await hrApi.closeCase(selected.id, outcome, closeNote.trim());
                    setCloseNote("");
                  },
                  "Case closed.",
                );
              }}
              className="row"
              style={{ flexWrap: "wrap", gap: 8, alignItems: "flex-end", marginTop: 12 }}
            >
              <label>
                Outcome
                <select value={outcome} onChange={(e) => setOutcome(e.target.value)}>
                  <option value="resolved">Resolved</option>
                  <option value="dismissed">Dismissed</option>
                  <option value="withdrawn">Withdrawn</option>
                </select>
              </label>
              <label style={{ flex: "1 1 260px" }}>
                Note
                <input
                  className="input"
                  value={closeNote}
                  onChange={(e) => setCloseNote(e.target.value)}
                  style={{ width: "100%" }}
                />
              </label>
              <button className="ghost btn-sm" type="submit" disabled={busy !== ""}>
                Close case
              </button>
            </form>
          ) : null}

          <h4 style={{ marginTop: 16 }}>Access log</h4>
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>When</th>
                  <th>Actor</th>
                  <th>Action</th>
                </tr>
              </thead>
              <tbody>
                {accessLog.map((a) => (
                  <tr key={a.id}>
                    <td>{a.created_at}</td>
                    <td>{a.actor_id || a.actor_type || "—"}</td>
                    <td>{a.action}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      ) : null}
    </div>
  );
}
