"use client";

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { api, userActionFor, type CloseChecklist } from "../../../lib/api";
import ConfirmDialog from "../../../lib/dialog";

function money(cents: number | undefined): string {
  const v = Number(cents ?? 0) / 100;
  return v.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}

function pct(v: number | null | undefined): string {
  if (v === null || v === undefined) return "new";
  const sign = v > 0 ? "+" : "";
  return `${sign}${v.toFixed(1)}%`;
}

// Month-end close: what still needs a person, the month against the one
// before, the locked months, and a helper to add a full year of periods.
// It only reads until a person confirms a lock or reopen.
export default function ClosePage() {
  const today = new Date().toISOString().slice(0, 10);
  const monthStart = today.slice(0, 8) + "01";
  const [asOf, setAsOf] = useState(today);
  const [cmpFrom, setCmpFrom] = useState(monthStart);
  const [cmpTo, setCmpTo] = useState(today);
  const [genStart, setGenStart] = useState(monthStart);
  const [data, setData] = useState<CloseChecklist | null>(null);
  const [pl, setPl] = useState<any>(null);
  const [periods, setPeriods] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState("");
  const [msg, setMsg] = useState("");
  const [err, setErr] = useState("");
  const [lockAnywayFor, setLockAnywayFor] = useState<{ id: string; label: string } | null>(null);
  const [reopenFor, setReopenFor] = useState<{ id: string; label: string } | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    setErr("");
    try {
      const [check, list] = await Promise.all([api.closeChecklist(asOf), api.periods()]);
      setData(check);
      setPeriods(Array.isArray(list) ? list : []);
    } catch (e: any) {
      setErr(userActionFor(e));
      setData(null);
    } finally {
      setLoading(false);
    }
  }, [asOf]);

  useEffect(() => {
    void load();
  }, [load]);

  async function showCompare() {
    setBusy("pl");
    setErr("");
    try {
      setPl(await api.plRange(cmpFrom, cmpTo));
    } catch (e: any) {
      setErr(userActionFor(e));
      setPl(null);
    } finally {
      setBusy("");
    }
  }

  async function lock(id: string, force: boolean) {
    setBusy(id);
    setMsg("");
    setErr("");
    try {
      const out = await api.periodChecklist(id, true, force);
      const checks: Array<{ label: string; ok: boolean }> = Array.isArray(out?.checks)
        ? out.checks
        : [];
      const failed = checks.filter((c) => !c.ok);
      if (failed.length > 0 && !force) {
        setMsg(
          `Not locked yet. ${failed.map((f) => f.label).join("; ")}. Fix them, or lock anyway if you accept the risk.`,
        );
      } else {
        setMsg("Period locked. No changes can be posted into that month now.");
      }
      await load();
    } catch (e: any) {
      setErr(userActionFor(e));
    } finally {
      setBusy("");
    }
  }

  async function reopen(id: string, reason: string) {
    setBusy(id);
    setMsg("");
    setErr("");
    try {
      await api.reopenPeriod(id, reason);
      setMsg("Period reopened. Post the correction, then lock the month again.");
      await load();
    } catch (e: any) {
      setErr(userActionFor(e));
    } finally {
      setBusy("");
    }
  }

  async function addYear() {
    const first = new Date(`${genStart}T00:00:00Z`);
    if (!Number.isFinite(first.getTime())) {
      setErr("Pick the first day of a month.");
      return;
    }
    setBusy("gen");
    setMsg("");
    setErr("");
    let added = 0;
    let failed = 0;
    for (let i = 0; i < 12; i++) {
      const start = new Date(Date.UTC(first.getUTCFullYear(), first.getUTCMonth() + i, 1));
      const end = new Date(Date.UTC(start.getUTCFullYear(), start.getUTCMonth() + 1, 0));
      const label = start.toLocaleDateString("en-GB", {
        month: "short",
        year: "numeric",
        timeZone: "UTC",
      });
      try {
        await api.createPeriod({
          label,
          start_date: start.toISOString().slice(0, 10),
          end_date: end.toISOString().slice(0, 10),
        });
        added++;
      } catch {
        failed++;
      }
    }
    setBusy("");
    setMsg(
      `Added ${added} monthly periods${failed ? `. ${failed} already existed or overlapped.` : "."}`,
    );
    await load();
  }

  const locked = periods.filter((p) => p.status !== "open");

  return (
    <div className="pane-inner">
      <div className="rec-head">
        <div>
          <span className="eyebrow">Accounting</span>
          <h1>Month-end close</h1>
          <p>
            Check what is still open, then lock the period. A locked month stops new postings, so
            reports stay stable.
          </p>
        </div>
      </div>

      <div className="row" style={{ gap: 10, alignItems: "end", marginBottom: 12 }}>
        <label htmlFor="close-date">Close as of</label>
        <input id="close-date" type="date" value={asOf} onChange={(e) => setAsOf(e.target.value)} />
        <button className="ghost btn-sm" onClick={() => void load()} disabled={loading}>
          Refresh
        </button>
      </div>

      {err && (
        <p role="alert" className="form-error">
          {err}
        </p>
      )}
      {msg && (
        <p className="muted" role="status">
          {msg}
        </p>
      )}
      {loading && !data && (
        <p className="muted" role="status">
          Checking your books…
        </p>
      )}

      {data && (
        <>
          <div className="result-banner" style={{ marginBottom: 16 }}>
            {data.ready
              ? "Everything checks out. You can lock the month."
              : `${data.attention} ${data.attention === 1 ? "item needs" : "items need"} a person before you lock.`}
          </div>

          <div className="table-wrap">
            <table>
              <caption className="muted" style={{ textAlign: "left", paddingBottom: 6 }}>
                What still needs a person before you lock the month
              </caption>
              <thead>
                <tr>
                  <th scope="col">Check</th>
                  <th scope="col">State</th>
                  <th scope="col">What it means</th>
                  <th scope="col">
                    <span className="muted">Action</span>
                  </th>
                </tr>
              </thead>
              <tbody>
                {data.items.map((it) => (
                  <tr key={it.key}>
                    <td>
                      <b>{it.label}</b>
                    </td>
                    <td>
                      <span className={`badge ${it.status === "ok" ? "good" : "bad"}`}>
                        {it.status === "ok" ? "OK" : `${it.count}`}
                      </span>
                    </td>
                    <td className="muted">{it.detail}</td>
                    <td>
                      {it.fix_href ? (
                        <Link className="btn-sm ghost" href={it.fix_href}>
                          {it.fix ?? "Open"}
                        </Link>
                      ) : null}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          <h3 style={{ marginTop: 24 }}>This period against the one before</h3>
          <div className="row" style={{ gap: 10, alignItems: "end", marginBottom: 8 }}>
            <label htmlFor="cmp-from">From</label>
            <input
              id="cmp-from"
              type="date"
              value={cmpFrom}
              onChange={(e) => setCmpFrom(e.target.value)}
            />
            <label htmlFor="cmp-to">To</label>
            <input
              id="cmp-to"
              type="date"
              value={cmpTo}
              onChange={(e) => setCmpTo(e.target.value)}
            />
            <button
              className="ghost btn-sm"
              onClick={() => void showCompare()}
              disabled={busy !== ""}
            >
              Show
            </button>
          </div>
          {pl && (
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th scope="col">Line</th>
                    <th scope="col">
                      {pl.from} to {pl.to}
                    </th>
                    <th scope="col">
                      {pl.previous?.from} to {pl.previous?.to}
                    </th>
                    <th scope="col">Change</th>
                  </tr>
                </thead>
                <tbody>
                  <tr>
                    <td>Revenue</td>
                    <td>{money(pl.revenue_cents)}</td>
                    <td>{money(pl.previous?.revenue_cents)}</td>
                    <td>
                      {money(pl.change?.revenue?.change_cents)} (
                      {pct(pl.change?.revenue?.change_percent)})
                    </td>
                  </tr>
                  <tr>
                    <td>Expense</td>
                    <td>{money(pl.expense_cents)}</td>
                    <td>{money(pl.previous?.expense_cents)}</td>
                    <td>
                      {money(pl.change?.expense?.change_cents)} (
                      {pct(pl.change?.expense?.change_percent)})
                    </td>
                  </tr>
                  <tr>
                    <td>
                      <b>Net</b>
                    </td>
                    <td>
                      <b>{money(pl.net_cents)}</b>
                    </td>
                    <td>
                      <b>{money(pl.previous?.net_cents)}</b>
                    </td>
                    <td>
                      <b>
                        {money(pl.change?.net?.change_cents)} ({pct(pl.change?.net?.change_percent)}
                        )
                      </b>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          )}
          {!pl && (
            <p className="muted">
              Pick a date range, then Show. The earlier window is the same length, just before.
            </p>
          )}

          <h3 style={{ marginTop: 24 }}>Periods to lock</h3>
          {data.open_periods.length === 0 ? (
            <p className="muted">No ended period is still open. Nothing to lock.</p>
          ) : (
            data.open_periods.map((p) => (
              <div key={p.id} className="settings-row">
                <div className="settings-row-text">
                  <b>{p.label}</b>
                  <p>Ended {p.end_date}. Locking stops new postings in that month.</p>
                </div>
                <span className="row" style={{ gap: 8 }}>
                  <button
                    className="primary btn-sm"
                    disabled={busy !== ""}
                    onClick={() => void lock(p.id, false)}
                  >
                    {busy === p.id ? "Locking…" : "Lock period"}
                  </button>
                  <button
                    className="ghost btn-sm"
                    disabled={busy !== ""}
                    onClick={() => setLockAnywayFor({ id: p.id, label: p.label })}
                  >
                    Lock anyway
                  </button>
                </span>
              </div>
            ))
          )}

          <h3 style={{ marginTop: 24 }}>Locked periods</h3>
          {locked.length === 0 ? (
            <p className="muted">No locked period yet.</p>
          ) : (
            locked.map((p) => (
              <div key={p.id} className="settings-row">
                <div className="settings-row-text">
                  <b>{p.label}</b>
                  <p>
                    {p.start_date} to {p.end_date} · {p.status}
                  </p>
                </div>
                <button
                  className="ghost btn-sm"
                  disabled={busy !== ""}
                  onClick={() => setReopenFor({ id: p.id, label: p.label })}
                >
                  {busy === p.id ? "Reopening…" : "Reopen with a reason"}
                </button>
              </div>
            ))
          )}

          <h3 style={{ marginTop: 24 }}>Add a full year of periods</h3>
          <p className="muted" style={{ marginTop: 0 }}>
            Pick the first day of the first month. Flow adds 12 monthly periods and skips any that
            already exist.
          </p>
          <div className="row" style={{ gap: 10, alignItems: "end" }}>
            <label htmlFor="gen-start">First month starts</label>
            <input
              id="gen-start"
              type="date"
              value={genStart}
              onChange={(e) => setGenStart(e.target.value)}
            />
            <button className="ghost btn-sm" disabled={busy !== ""} onClick={() => void addYear()}>
              Add 12 monthly periods
            </button>
          </div>

          <p className="muted" style={{ marginTop: 12 }}>
            Locking and reopening are approval actions: Flow asks for a fresh authenticator code,
            and the change goes into the audit log with your reason.
          </p>

          <ConfirmDialog
            open={lockAnywayFor !== null}
            title={`Lock ${lockAnywayFor?.label ?? "this period"} anyway?`}
            text="Open items stay open. Reports for that month stop changing, so post the correction in the next open month instead."
            confirmLabel="Lock anyway"
            danger
            busy={busy !== ""}
            onCancel={() => setLockAnywayFor(null)}
            onConfirm={() => {
              const id = lockAnywayFor?.id;
              setLockAnywayFor(null);
              if (id) void lock(id, true);
            }}
          />
          <ConfirmDialog
            open={reopenFor !== null}
            title={`Reopen ${reopenFor?.label ?? "this period"}?`}
            text="Postings into a closed month can change reports that were already sent. The reason is saved in the audit log."
            confirmLabel="Reopen period"
            requireReason
            busy={busy !== ""}
            onCancel={() => setReopenFor(null)}
            onConfirm={(reason) => {
              const id = reopenFor?.id;
              setReopenFor(null);
              if (id) void reopen(id, reason);
            }}
          />
        </>
      )}
    </div>
  );
}
