"use client";

import { useEffect, useState } from "react";
import { api, userActionFor, type FinalSettlementOutput } from "../../../lib/api";

function money(cents: number | undefined): string {
  return (Number(cents ?? 0) / 100).toLocaleString(undefined, {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
}

function toCents(v: string): number {
  const n = Number(v.replace(/,/g, ""));
  if (!Number.isFinite(n) || n < 0) return 0;
  return Math.round(n * 100);
}

// Final settlement calculator for a leaver: prorated pay to the last working
// day, plus unused leave. It is a calculator only; the pay run applies tax.
export default function SettlementPage() {
  const today = new Date().toISOString().slice(0, 10);
  const [start, setStart] = useState(today.slice(0, 8) + "01");
  const [end, setEnd] = useState(today);
  const [lastDay, setLastDay] = useState(today);
  const [base, setBase] = useState("");
  const [leaveDays, setLeaveDays] = useState("0");
  const [dailyRate, setDailyRate] = useState("");
  const [out, setOut] = useState<FinalSettlementOutput | null>(null);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState("");
  const [employees, setEmployees] = useState<any[]>([]);
  const [empId, setEmpId] = useState("");
  const [fromRecord, setFromRecord] = useState("");

  useEffect(() => {
    api
      .employees()
      .then((list) => setEmployees(Array.isArray(list) ? list : []))
      .catch(() => {});
  }, []);

  async function fillFromRecord() {
    if (!empId) return;
    setBusy(true);
    setErr("");
    setFromRecord("");
    try {
      const rec = await api.finalSettlementFor(empId, lastDay);
      setBase((rec.monthly_base_cents / 100).toFixed(2));
      setDailyRate((rec.daily_rate_cents / 100).toFixed(2));
      setLeaveDays((rec.unused_leave_days / 100).toFixed(2));
      setStart(rec.period_start);
      setEnd(rec.period_end);
      setOut(rec);
      setFromRecord(`Filled from the record of ${rec.employee_name} (${rec.pay_frequency} term).`);
    } catch (e: any) {
      setErr(userActionFor(e));
    } finally {
      setBusy(false);
    }
  }

  async function calc() {
    setBusy(true);
    setErr("");
    setOut(null);
    try {
      const res = await api.finalSettlementPreview({
        monthly_base_cents: toCents(base),
        period_start: start,
        period_end: end,
        last_day: lastDay,
        unused_leave_days: Math.max(0, Math.round(Number(leaveDays || "0") * 100)),
        daily_rate_cents: toCents(dailyRate),
      });
      setOut(res);
    } catch (e: any) {
      setErr(userActionFor(e));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="pane-inner">
      <div className="rec-head">
        <div>
          <span className="eyebrow">People</span>
          <h1>Final settlement</h1>
          <p>
            Estimate a leaver&apos;s last pay: prorated base pay to the last working day, plus the
            unused leave payout.
          </p>
        </div>
      </div>

      {err && (
        <p role="alert" className="form-error">
          {err}
        </p>
      )}

      <div className="row" style={{ gap: 12, flexWrap: "wrap", alignItems: "end" }}>
        <label htmlFor="fs-emp">Employee</label>
        <select id="fs-emp" value={empId} onChange={(e) => setEmpId(e.target.value)}>
          <option value="">Pick an employee</option>
          {employees.map((p) => (
            <option key={p.id} value={p.id}>
              {p.first_name} {p.last_name}
            </option>
          ))}
        </select>
        <button
          className="ghost btn-sm"
          disabled={busy || !empId}
          onClick={() => void fillFromRecord()}
        >
          Use employee record
        </button>
      </div>

      {fromRecord && (
        <p className="muted" role="status">
          {fromRecord}
        </p>
      )}

      <div className="row" style={{ gap: 12, flexWrap: "wrap", alignItems: "end" }}>
        <label htmlFor="fs-base">Monthly base pay</label>
        <input
          id="fs-base"
          inputMode="decimal"
          value={base}
          onChange={(e) => setBase(e.target.value)}
          placeholder="e.g. 3100.00"
        />
        <label htmlFor="fs-start">Period start</label>
        <input id="fs-start" type="date" value={start} onChange={(e) => setStart(e.target.value)} />
        <label htmlFor="fs-end">Period end</label>
        <input id="fs-end" type="date" value={end} onChange={(e) => setEnd(e.target.value)} />
        <label htmlFor="fs-last">Last working day</label>
        <input
          id="fs-last"
          type="date"
          value={lastDay}
          onChange={(e) => setLastDay(e.target.value)}
        />
        <label htmlFor="fs-leave">Unused leave (days)</label>
        <input
          id="fs-leave"
          inputMode="decimal"
          value={leaveDays}
          onChange={(e) => setLeaveDays(e.target.value)}
        />
        <label htmlFor="fs-rate">Daily rate for leave</label>
        <input
          id="fs-rate"
          inputMode="decimal"
          value={dailyRate}
          onChange={(e) => setDailyRate(e.target.value)}
          placeholder="e.g. 100.00"
        />
        <button className="primary btn-sm" disabled={busy} onClick={() => void calc()}>
          {busy ? "Working…" : "Calculate"}
        </button>
      </div>

      {out && (
        <div className="table-wrap" style={{ marginTop: 16 }}>
          <table>
            <caption className="muted" style={{ textAlign: "left", paddingBottom: 6 }}>
              Gross estimate (the pay run applies tax)
            </caption>
            <thead>
              <tr>
                <th scope="col">Item</th>
                <th scope="col">Value</th>
              </tr>
            </thead>
            <tbody>
              <tr>
                <td>Days in period</td>
                <td>{out.days_in_period}</td>
              </tr>
              <tr>
                <td>Days worked</td>
                <td>{out.days_worked}</td>
              </tr>
              <tr>
                <td>Prorated base pay</td>
                <td>{money(out.prorated_pay_cents)}</td>
              </tr>
              <tr>
                <td>Leave payout ({(out.unused_leave_days / 100).toFixed(2)} days)</td>
                <td>{money(out.leave_payout_cents)}</td>
              </tr>
              <tr>
                <td>
                  <b>Gross total</b>
                </td>
                <td>
                  <b>{money(out.gross_total_cents)}</b>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      )}

      <p className="muted" style={{ marginTop: 12 }}>
        Use these numbers in a final settlement pay run. This page reads and writes nothing.
      </p>
    </div>
  );
}
