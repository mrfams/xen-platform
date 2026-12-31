"use client";

// Employee self-service portal: your record, leave, time entries, payslips,
// documents, team, and bank change request. Changes go through HR approval
// where the API requires it.
import { useEffect, useState } from "react";
import Link from "next/link";
import { API_URL, userActionFor, api } from "../../../lib/api";
import { badgeClass, moneyFmt } from "../../../lib/ui";

export default function MePage() {
  const [view, setView] = useState<any>(null);
  const [payslips, setPayslips] = useState<any[]>([]);
  const [leave, setLeave] = useState<any[]>([]);
  const [time, setTime] = useState<any[]>([]);
  const [team, setTeam] = useState<any[]>([]);
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");
  const [holder, setHolder] = useState("");
  const [routing, setRouting] = useState("");
  const [account, setAccount] = useState("");
  const [phone, setPhone] = useState("");
  const [emergency, setEmergency] = useState("");
  const [leaveKind, setLeaveKind] = useState("pto");
  const [leaveStart, setLeaveStart] = useState("");
  const [leaveEnd, setLeaveEnd] = useState("");
  const [workDate, setWorkDate] = useState(() => new Date().toISOString().slice(0, 10));
  const [workKind, setWorkKind] = useState("regular");
  const [hours, setHours] = useState("8");
  const [workNote, setWorkNote] = useState("");
  const [busy, setBusy] = useState(false);

  async function load() {
    try {
      const v = await api.meEmployee();
      setView(v);
      setPhone(v?.employee?.phone ?? "");
      setEmergency(v?.employee?.emergency_contact ?? "");
      setError("");
    } catch (e: any) {
      if (e?.status === 404) {
        setView({ employee: {}, _none: true });
        setError("");
      } else setError(userActionFor(e));
      return;
    }
    const [p, l, t, tm] = await Promise.all([
      api.mePayslips().catch(() => []),
      api.meLeave().catch(() => []),
      api.meTimeEntries().catch(() => []),
      api.team().catch(() => []),
    ]);
    setPayslips(p ?? []);
    setLeave(l ?? []);
    setTime(t ?? []);
    setTeam(tm ?? []);
  }
  useEffect(() => {
    void load();
  }, []);

  async function saveProfile(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError("");
    setMsg("");
    try {
      await api.meUpdate({ phone: phone.trim(), emergency_contact: emergency.trim() });
      setMsg("Contact details saved.");
      await load();
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy(false);
    }
  }

  async function requestLeave(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError("");
    setMsg("");
    try {
      await api.meRequestLeave({ kind: leaveKind, start_date: leaveStart, end_date: leaveEnd });
      setMsg("Leave request sent. Your manager will approve or reject it.");
      setLeaveStart("");
      setLeaveEnd("");
      await load();
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy(false);
    }
  }

  async function addTime(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError("");
    setMsg("");
    try {
      await api.meAddTimeEntry({
        work_date: workDate,
        kind: workKind,
        hours,
        note: workNote.trim(),
      });
      setMsg("Hours sent for approval.");
      setWorkNote("");
      await load();
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy(false);
    }
  }

  async function requestBankChange(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError("");
    setMsg("");
    try {
      const out = await api.createBankChangeRequest({
        account_holder: holder,
        routing_last4: routing.slice(-4),
        account_last4: account.slice(-4),
      });
      setMsg(`Bank change requested (${out.id ?? "pending"}). HR must approve before it applies.`);
      setHolder("");
      setRouting("");
      setAccount("");
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy(false);
    }
  }

  async function downloadPayslip(lineId: string, payDate: string) {
    setError("");
    try {
      const res = await fetch(`${API_URL}/v1/me/payslip/${encodeURIComponent(lineId)}/pdf`, {
        credentials: "include",
      });
      if (!res.ok) throw new Error(`Download failed (${res.status}).`);
      const blob = await res.blob();
      const url = URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = `payslip-${payDate || lineId}.pdf`;
      a.click();
      URL.revokeObjectURL(url);
    } catch (e: any) {
      setError(e?.message ?? "Download failed.");
    }
  }

  const emp = view?.employee ?? {};
  const bank = emp.bank ?? emp.terms?.bank ?? {};
  return (
    <div>
      <div className="rec-head">
        <div>
          <span className="eyebrow">People</span>
          <h1 style={{ marginTop: 0 }}>My record</h1>
          <p>Your pay, leave, time, documents, team, and bank details.</p>
        </div>
        <Link className="ghost btn-sm" href="/team">
          My team
        </Link>
      </div>
      <div className="error" style={{ display: error ? undefined : "none" }}>
        {error}
      </div>
      {msg && <div className="ok">{msg}</div>}
      {!view && !error && <p>Loading…</p>}
      {view?._none && (
        <div className="card">
          <h3 style={{ marginTop: 0 }}>No employee record is linked to this login yet</h3>
          <p style={{ margin: 0 }}>
            Ask your company admin to link your login to your employee record. Then your pay, leave,
            and bank details will show here.
          </p>
        </div>
      )}
      {view?._none && leave.length > 0 && (
        <div className="card">
          <h3>My leave</h3>
          {leave.map((r) => (
            <p key={r.id}>
              {r.kind}: {r.start_date} to {r.end_date}{" "}
              <span className={`badge ${badgeClass(r.status)}`}>{r.status}</span>
            </p>
          ))}
        </div>
      )}
      {view && !view._none && (
        <>
          <div className="grid cols2">
            <section className="card">
              <h3 style={{ marginTop: 0 }}>
                Personal record{" "}
                {emp.status && (
                  <span className={`badge ${badgeClass(emp.status)}`}>{emp.status}</span>
                )}
              </h3>
              <p style={{ margin: "4px 0" }}>
                <b>
                  {emp.first_name} {emp.last_name}
                </b>
              </p>
              <div className="action-fields">
                <div className="f-row">
                  <span className="f-k">Email</span>
                  <span className="f-v">{emp.email ?? "—"}</span>
                </div>
                <div className="f-row">
                  <span className="f-k">Job title</span>
                  <span className="f-v">{emp.job_title ?? "—"}</span>
                </div>
                <div className="f-row">
                  <span className="f-k">Start date</span>
                  <span className="f-v">{emp.start_date ?? "—"}</span>
                </div>
                <div className="f-row">
                  <span className="f-k">Pay</span>
                  <span className="f-v">
                    {emp.terms
                      ? `${moneyFmt(emp.terms.amount_cents ?? 0)} per ${emp.terms.pay_frequency ?? "period"}${emp.terms.kind ? ` (${emp.terms.kind})` : ""}`
                      : "No terms on file."}
                  </span>
                </div>
                <div className="f-row">
                  <span className="f-k">Bank (last 4)</span>
                  <span className="f-v">
                    {bank.account_last4 ? `•••• ${bank.account_last4}` : "No bank on file."}
                  </span>
                </div>
              </div>
            </section>
            <section className="card">
              <h3 style={{ marginTop: 0 }}>Leave balances</h3>
              {(view.leave_balances ?? []).length === 0 && (
                <p style={{ margin: "4px 0" }}>No balances this year.</p>
              )}
              {(view.leave_balances ?? []).map((b: any, i: number) => (
                <p key={i} style={{ margin: "4px 0" }}>
                  {b.kind}:{" "}
                  {b.days_left ??
                    b.balance_days ??
                    b.days ??
                    (b.available_hundredths != null ? b.available_hundredths / 100 : "—")}{" "}
                  day(s) left
                </p>
              ))}
              <h4 style={{ marginTop: 16 }}>Documents</h4>
              {(view.documents ?? []).length === 0 && (
                <p style={{ margin: "4px 0" }}>No documents.</p>
              )}
              {(view.documents ?? []).map((d: any, i: number) => (
                <p key={i} style={{ margin: "4px 0" }}>
                  {d.title ?? d.kind ?? "Document"}
                  {d.expiry_date ? ` — expires ${d.expiry_date}` : ""}
                </p>
              ))}
            </section>
          </div>

          <div className="grid cols2" style={{ marginTop: 16 }}>
            <section className="card">
              <h3 style={{ marginTop: 0 }}>Request leave</h3>
              <p className="muted">Your manager approves or rejects the request.</p>
              <form onSubmit={requestLeave}>
                <label>Kind</label>
                <select value={leaveKind} onChange={(e) => setLeaveKind(e.target.value)}>
                  <option value="pto">Paid time off</option>
                  <option value="sick">Sick leave</option>
                  <option value="unpaid">Unpaid leave</option>
                  <option value="other">Other</option>
                </select>
                <label>Start date</label>
                <input
                  type="date"
                  value={leaveStart}
                  onChange={(e) => setLeaveStart(e.target.value)}
                  required
                />
                <label>End date</label>
                <input
                  type="date"
                  value={leaveEnd}
                  onChange={(e) => setLeaveEnd(e.target.value)}
                  required
                />
                <button className="primary btn-sm" disabled={busy} style={{ marginTop: 12 }}>
                  Request leave
                </button>
              </form>
              <h4>My leave requests</h4>
              {leave.length === 0 ? (
                <p className="muted">No leave requests yet.</p>
              ) : (
                <div className="table-wrap">
                  <table>
                    <thead>
                      <tr>
                        <th>Kind</th>
                        <th>Dates</th>
                        <th>Status</th>
                      </tr>
                    </thead>
                    <tbody>
                      {leave.map((r: any) => (
                        <tr key={r.id}>
                          <td>{r.kind}</td>
                          <td>
                            {r.start_date} to {r.end_date}
                          </td>
                          <td>
                            <span className={`badge ${badgeClass(r.status)}`}>{r.status}</span>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
            </section>

            <section className="card">
              <h3 style={{ marginTop: 0 }}>Add my hours</h3>
              <p className="muted">Hours go to your manager for approval.</p>
              <form onSubmit={addTime}>
                <div className="grid cols2">
                  <div>
                    <label>Date</label>
                    <input
                      type="date"
                      value={workDate}
                      onChange={(e) => setWorkDate(e.target.value)}
                      required
                    />
                  </div>
                  <div>
                    <label>Hours</label>
                    <input
                      type="number"
                      step="0.25"
                      min="0.25"
                      max="24"
                      value={hours}
                      onChange={(e) => setHours(e.target.value)}
                      required
                    />
                  </div>
                </div>
                <label>Kind</label>
                <select value={workKind} onChange={(e) => setWorkKind(e.target.value)}>
                  <option value="regular">Regular</option>
                  <option value="overtime">Overtime</option>
                  <option value="training">Training</option>
                  <option value="other">Other</option>
                </select>
                <label>Note (optional)</label>
                <input value={workNote} onChange={(e) => setWorkNote(e.target.value)} />
                <button className="primary btn-sm" disabled={busy} style={{ marginTop: 12 }}>
                  Send hours
                </button>
              </form>
              <h4>Recent time entries</h4>
              {time.length === 0 ? (
                <p className="muted">No time entries yet.</p>
              ) : (
                <div className="table-wrap">
                  <table>
                    <thead>
                      <tr>
                        <th>Date</th>
                        <th>Hours</th>
                        <th>Kind</th>
                        <th>Note</th>
                      </tr>
                    </thead>
                    <tbody>
                      {time.slice(0, 12).map((t: any) => (
                        <tr key={t.id}>
                          <td>{t.work_date}</td>
                          <td>{t.hours}</td>
                          <td>{t.kind}</td>
                          <td>{t.note ?? ""}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
            </section>
          </div>

          <div className="grid cols2" style={{ marginTop: 16 }}>
            <section className="card">
              <h3 style={{ marginTop: 0 }}>Payslips</h3>
              {payslips.length === 0 ? (
                <p className="muted">No payslips yet.</p>
              ) : (
                <div className="table-wrap">
                  <table>
                    <thead>
                      <tr>
                        <th>Pay date</th>
                        <th>Period</th>
                        <th>Status</th>
                        <th></th>
                      </tr>
                    </thead>
                    <tbody>
                      {payslips.map((p: any) => (
                        <tr key={p.id}>
                          <td>{p.pay_date}</td>
                          <td>
                            {p.period_start} to {p.period_end}
                          </td>
                          <td>
                            <span className={`badge ${badgeClass(p.status)}`}>{p.status}</span>
                          </td>
                          <td>
                            <button
                              type="button"
                              className="ghost btn-sm"
                              onClick={() => downloadPayslip(p.line_id, p.pay_date)}
                            >
                              PDF
                            </button>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
              <h4 style={{ marginTop: 16 }}>My direct team</h4>
              {team.length === 0 ? (
                <p className="muted">No team members listed.</p>
              ) : (
                <p className="muted">{team.map((m: any) => m.name).join(", ")}</p>
              )}
            </section>

            <section className="card">
              <h3 style={{ marginTop: 0 }}>Update my contact details</h3>
              <form onSubmit={saveProfile}>
                <label>Phone</label>
                <input value={phone} onChange={(e) => setPhone(e.target.value)} />
                <label>Emergency contact</label>
                <input value={emergency} onChange={(e) => setEmergency(e.target.value)} />
                <button className="ghost btn-sm" disabled={busy} style={{ marginTop: 12 }}>
                  Save contact details
                </button>
              </form>
              <h3 style={{ marginTop: 20 }}>Request a bank change</h3>
              <p style={{ margin: "4px 0" }}>
                Flow keeps only the last 4 digits. HR approves the change first.
              </p>
              <form onSubmit={requestBankChange}>
                <label>Account holder</label>
                <input value={holder} onChange={(e) => setHolder(e.target.value)} required />
                <label>Routing (full number, only last 4 stored)</label>
                <input value={routing} onChange={(e) => setRouting(e.target.value)} required />
                <label>Account (full number, only last 4 stored)</label>
                <input value={account} onChange={(e) => setAccount(e.target.value)} required />
                <button className="primary" disabled={busy} style={{ marginTop: 14 }}>
                  {busy ? "Sending…" : "Request change"}
                </button>
              </form>
            </section>
          </div>
        </>
      )}
    </div>
  );
}
