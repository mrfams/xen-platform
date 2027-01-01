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
  const [corrections, setCorrections] = useState<any[]>([]);
  const [rotations, setRotations] = useState<any[]>([]);
  const [coverage, setCoverage] = useState<any>(null);
  const [covFrom, setCovFrom] = useState("");
  const [covTo, setCovTo] = useState("");
  const [corrEmp, setCorrEmp] = useState("");
  const [corrDate, setCorrDate] = useState("");
  const [corrKind, setCorrKind] = useState("regular");
  const [corrHours, setCorrHours] = useState("");
  const [corrReason, setCorrReason] = useState("");
  const [from, setFrom] = useState("");
  const [to, setTo] = useState("");
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState("");

  async function load() {
    setError("");
    try {
      const [t, l, s, c, r] = await Promise.all([
        api.team(from, to),
        api.leaveRequests("", "pending").catch(() => []),
        hrApi.timesheets("", "submitted").catch(() => []),
        api.attendanceCorrections().catch(() => []),
        api.shiftRotations().catch(() => []),
      ]);
      setTeam(t ?? []);
      setCorrections(c ?? []);
      setRotations(r ?? []);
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

  async function createCorrection() {
    setError("");
    setMsg("");
    if (!corrEmp || !corrDate || !corrHours.trim() || corrReason.trim().length < 3) {
      setError("Pick a team member, date, hours, and a short reason.");
      return;
    }
    setBusy("corr-new");
    try {
      await api.createAttendanceCorrection({
        employee_id: corrEmp,
        work_date: corrDate,
        kind: corrKind,
        hours: corrHours.trim(),
        reason: corrReason.trim(),
      });
      setMsg("Correction request filed. Another manager must approve it.");
      setCorrDate("");
      setCorrHours("");
      setCorrReason("");
      await load();
    } catch (e: any) {
      setError(userActionFor(e));
    } finally {
      setBusy("");
    }
  }

  async function decideCorrection(id: string, approve: boolean) {
    setError("");
    setMsg("");
    setBusy(id);
    try {
      await api.decideAttendanceCorrection(id, approve);
      setMsg(approve ? "Correction approved and time entry updated." : "Correction rejected.");
      await load();
    } catch (e: any) {
      setError(userActionFor(e));
    } finally {
      setBusy("");
    }
  }

  async function loadCoverage() {
    setError("");
    try {
      const out = await api.rosterCoverage(covFrom, covTo);
      setCoverage(out);
    } catch (e: any) {
      setError(userActionFor(e));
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

      <section className="card" style={{ marginTop: 16 }}>
        <h3 style={{ marginTop: 0 }}>Attendance corrections</h3>
        <p className="muted" style={{ marginTop: 0 }}>
          Fix wrong hours or kind for a day. An approved correction updates the time entry that
          payroll reads. The person who files it cannot approve it.
        </p>
        <div className="row" style={{ flexWrap: "wrap", alignItems: "flex-end", gap: 10 }}>
          <label>
            Team member
            <select value={corrEmp} onChange={(e) => setCorrEmp(e.target.value)}>
              <option value="">Select…</option>
              {team.map((m) => (
                <option key={m.id} value={m.id}>
                  {m.name}
                </option>
              ))}
            </select>
          </label>
          <label>
            Work date
            <input
              className="input"
              type="date"
              value={corrDate}
              onChange={(e) => setCorrDate(e.target.value)}
            />
          </label>
          <label>
            Kind
            <select value={corrKind} onChange={(e) => setCorrKind(e.target.value)}>
              <option value="regular">Regular</option>
              <option value="overtime">Overtime</option>
              <option value="sick">Sick</option>
              <option value="holiday">Holiday</option>
            </select>
          </label>
          <label>
            Hours
            <input
              className="input"
              value={corrHours}
              onChange={(e) => setCorrHours(e.target.value)}
              placeholder="8"
              style={{ width: 90 }}
            />
          </label>
          <label style={{ flex: "1 1 220px" }}>
            Reason
            <input
              className="input"
              value={corrReason}
              onChange={(e) => setCorrReason(e.target.value)}
              placeholder="e.g. Forgot to clock out"
              style={{ width: "100%" }}
            />
          </label>
          <button
            type="button"
            className="primary btn-sm"
            disabled={busy !== ""}
            onClick={() => void createCorrection()}
          >
            File correction
          </button>
        </div>
        {corrections.length === 0 ? (
          <p className="muted" style={{ marginBottom: 0 }}>
            No attendance corrections yet.
          </p>
        ) : (
          <div className="table-wrap" style={{ marginTop: 12 }}>
            <table>
              <thead>
                <tr>
                  <th>Person</th>
                  <th>Date</th>
                  <th>Kind</th>
                  <th>Hours</th>
                  <th>Reason</th>
                  <th>Status</th>
                  <th />
                </tr>
              </thead>
              <tbody>
                {corrections.map((c) => (
                  <tr key={c.id}>
                    <td>{c.employee_name || teamName(c.employee_id)}</td>
                    <td>{c.work_date}</td>
                    <td>{c.kind}</td>
                    <td>{c.hours}</td>
                    <td>{c.reason || "—"}</td>
                    <td>
                      <span className={`badge ${badgeClass(c.status)}`}>{c.status}</span>
                    </td>
                    <td>
                      {c.status === "pending" ? (
                        <div style={{ display: "flex", gap: 6 }}>
                          <button
                            type="button"
                            className="primary btn-sm"
                            disabled={busy === c.id}
                            onClick={() => void decideCorrection(c.id, true)}
                          >
                            Approve
                          </button>
                          <button
                            type="button"
                            className="ghost btn-sm"
                            disabled={busy === c.id}
                            onClick={() => void decideCorrection(c.id, false)}
                          >
                            Reject
                          </button>
                        </div>
                      ) : (
                        "—"
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>

      <div className="grid cols2" style={{ marginTop: 16 }}>
        <section className="card">
          <h3 style={{ marginTop: 0 }}>Published rotations</h3>
          {rotations.length === 0 ? (
            <p className="muted">No published rotations yet.</p>
          ) : (
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Person</th>
                    <th>Template</th>
                    <th>Starts</th>
                    <th>Every (days)</th>
                  </tr>
                </thead>
                <tbody>
                  {rotations.map((r) => (
                    <tr key={r.id}>
                      <td>{r.employee_name || teamName(r.employee_id)}</td>
                      <td>{r.template_code || r.template_name || "—"}</td>
                      <td>{r.start_date}</td>
                      <td>{r.repeat_days}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </section>

        <section className="card">
          <h3 style={{ marginTop: 0 }}>Roster coverage gaps</h3>
          <div className="row" style={{ flexWrap: "wrap", alignItems: "flex-end", gap: 10 }}>
            <label>
              From
              <input
                className="input"
                type="date"
                value={covFrom}
                onChange={(e) => setCovFrom(e.target.value)}
              />
            </label>
            <label>
              To
              <input
                className="input"
                type="date"
                value={covTo}
                onChange={(e) => setCovTo(e.target.value)}
              />
            </label>
            <button type="button" className="primary btn-sm" onClick={() => void loadCoverage()}>
              Check coverage
            </button>
          </div>
          {coverage ? (
            <>
              {coverage.employees_without_shifts?.length ? (
                <p className="muted" style={{ marginTop: 10 }}>
                  No shift in range:{" "}
                  {coverage.employees_without_shifts.map((e: any) => e.name).join(", ")}
                </p>
              ) : (
                <p className="muted" style={{ marginTop: 10 }}>
                  Everyone has at least one shift in the range.
                </p>
              )}
              <div className="table-wrap" style={{ marginTop: 8 }}>
                <table>
                  <thead>
                    <tr>
                      <th>Date</th>
                      <th>Scheduled</th>
                      <th>Total</th>
                      <th>Gap</th>
                    </tr>
                  </thead>
                  <tbody>
                    {coverage.days
                      ?.filter((d: any) => Number(d.gap) > 0)
                      .map((d: any) => (
                        <tr key={d.work_date}>
                          <td>{d.work_date}</td>
                          <td>{d.scheduled}</td>
                          <td>{d.total}</td>
                          <td>{d.gap}</td>
                        </tr>
                      ))}
                  </tbody>
                </table>
              </div>
            </>
          ) : null}
        </section>
      </div>
    </div>
  );
}
