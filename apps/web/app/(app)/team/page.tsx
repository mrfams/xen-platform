"use client";

// Manager self-service: team list, pending leave approvals, and submitted
// timesheets. The API limits managers to their own reporting line; admins
// see the whole company.
import { useEffect, useState } from "react";
import Link from "next/link";
import { api, hrApi, userActionFor } from "../../../lib/api";
import { askReason } from "../../../lib/dialog";
import { badgeClass, moneyFmt } from "../../../lib/ui";

export default function TeamPage() {
  const [team, setTeam] = useState<any[]>([]);
  const [leave, setLeave] = useState<any[]>([]);
  const [sheets, setSheets] = useState<any[]>([]);
  const [from, setFrom] = useState("");
  const [to, setTo] = useState("");
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState("");

  async function load() {
    setError("");
    try {
      const [t, l, s] = await Promise.all([
        api.team(from, to),
        api.leaveRequests("", "pending").catch(() => []),
        hrApi.timesheets("", "submitted").catch(() => []),
      ]);
      setTeam(t ?? []);
      setLeave(l ?? []);
      setSheets(s ?? []);
    } catch (e: any) {
      setError(userActionFor(e));
    }
  }
  useEffect(() => {
    void load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  async function decideLeave(id: string, approve: boolean) {
    setBusy(id);
    setError("");
    setMsg("");
    try {
      await api.decideLeave(id, approve);
      setMsg(approve ? "Leave approved." : "Leave rejected.");
      await load();
    } catch (e: any) {
      setError(userActionFor(e));
    } finally {
      setBusy("");
    }
  }

  async function decideSheet(id: string, approve: boolean) {
    setBusy(id);
    setError("");
    setMsg("");
    try {
      if (approve) await hrApi.approveTimesheet(id);
      else {
        const reason = await askReason({
          title: "Reject this timesheet?",
          text: "The person sees the reason and can fix and resubmit the sheet.",
          confirmLabel: "Reject timesheet",
          danger: true,
        });
        if (!reason) {
          setBusy("");
          return;
        }
        await hrApi.rejectTimesheet(id, reason);
      }
      setMsg(approve ? "Timesheet approved." : "Timesheet rejected.");
      await load();
    } catch (e: any) {
      setError(userActionFor(e));
    } finally {
      setBusy("");
    }
  }

  const teamIds = new Set(team.map((m) => m.id));
  const teamName = (id: string) => team.find((m) => m.id === id)?.name ?? "Team member";
  const leaveRows = leave.filter((r) => teamIds.has(r.employee_id));
  const sheetRows = sheets.filter((s) => teamIds.has(s.employee_id));

  return (
    <div>
      <div className="rec-head">
        <div>
          <span className="eyebrow">People</span>
          <h1 style={{ marginTop: 0 }}>My team</h1>
          <p>Review leave requests, submitted timesheets, and pay cost for your team.</p>
        </div>
        <Link className="ghost btn-sm" href="/me">
          My record
        </Link>
      </div>
      {error ? (
        <div className="error" role="alert">
          {error}
        </div>
      ) : null}
      {msg ? <div className="ok">{msg}</div> : null}

      <div className="card">
        <h3 style={{ marginTop: 0 }}>Team and pay cost</h3>
        <div style={{ display: "flex", gap: 12, alignItems: "end", flexWrap: "wrap" }}>
          <label>
            From{" "}
            <input
              className="input"
              type="date"
              value={from}
              onChange={(e) => setFrom(e.target.value)}
            />
          </label>
          <label>
            To{" "}
            <input
              className="input"
              type="date"
              value={to}
              onChange={(e) => setTo(e.target.value)}
            />
          </label>
          <button type="button" className="ghost btn-sm" onClick={() => void load()}>
            Refresh
          </button>
        </div>
        {team.length === 0 ? (
          <p className="muted">
            No team members. Ask an admin to link employee records to manager assignments (employee
            manager field).
          </p>
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Name</th>
                  <th>Job title</th>
                  <th>Status</th>
                  <th>Pay cost</th>
                </tr>
              </thead>
              <tbody>
                {team.map((m) => (
                  <tr key={m.id}>
                    <td>{m.name}</td>
                    <td>{m.job_title ?? "—"}</td>
                    <td>
                      <span className={`badge ${badgeClass(m.status)}`}>{m.status}</span>
                    </td>
                    <td>{from && to ? moneyFmt(m.gross_cents ?? 0) : "Set a date range"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      <div className="grid cols2" style={{ marginTop: 16 }}>
        <section className="card">
          <h3 style={{ marginTop: 0 }}>Leave requests waiting</h3>
          {leaveRows.length === 0 ? (
            <p className="muted">No pending leave requests for your team.</p>
          ) : (
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Person</th>
                    <th>Kind</th>
                    <th>Dates</th>
                    <th>Action</th>
                  </tr>
                </thead>
                <tbody>
                  {leaveRows.map((r) => (
                    <tr key={r.id}>
                      <td>{teamName(r.employee_id)}</td>
                      <td>{r.kind}</td>
                      <td>
                        {r.start_date} to {r.end_date}
                      </td>
                      <td style={{ display: "flex", gap: 6 }}>
                        <button
                          type="button"
                          className="primary btn-sm"
                          disabled={busy === r.id}
                          onClick={() => decideLeave(r.id, true)}
                        >
                          Approve
                        </button>
                        <button
                          type="button"
                          className="ghost btn-sm"
                          disabled={busy === r.id}
                          onClick={() => decideLeave(r.id, false)}
                        >
                          Reject
                        </button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </section>

        <section className="card">
          <h3 style={{ marginTop: 0 }}>Timesheets waiting</h3>
          {sheetRows.length === 0 ? (
            <p className="muted">No submitted timesheets for your team.</p>
          ) : (
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Person</th>
                    <th>Period</th>
                    <th>Regular / OT</th>
                    <th>Action</th>
                  </tr>
                </thead>
                <tbody>
                  {sheetRows.map((s) => (
                    <tr key={s.id}>
                      <td>{s.employee_name || teamName(s.employee_id)}</td>
                      <td>
                        {s.period_start} to {s.period_end}
                      </td>
                      <td>
                        {((s.regular_hundredths ?? 0) / 100).toFixed(2)} /{" "}
                        {((s.overtime_hundredths ?? 0) / 100).toFixed(2)} h
                      </td>
                      <td style={{ display: "flex", gap: 6 }}>
                        <button
                          type="button"
                          className="primary btn-sm"
                          disabled={busy === s.id}
                          onClick={() => decideSheet(s.id, true)}
                        >
                          Approve
                        </button>
                        <button
                          type="button"
                          className="ghost btn-sm"
                          disabled={busy === s.id}
                          onClick={() => decideSheet(s.id, false)}
                        >
                          Reject
                        </button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </section>
      </div>
    </div>
  );
}
