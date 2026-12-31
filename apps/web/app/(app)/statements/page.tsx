"use client";

import { useEffect, useState } from "react";
import { api, userActionFor, type PartyStatement } from "../../../lib/api";

function money(cents: number | undefined): string {
  return (Number(cents ?? 0) / 100).toLocaleString(undefined, {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
}

// A statement for one customer: opening balance, every invoice, payment and
// credit note in the range, then the closing balance. Read only.
export default function StatementsPage() {
  const today = new Date().toISOString().slice(0, 10);
  const [customers, setCustomers] = useState<any[]>([]);
  const [partyId, setPartyId] = useState("");
  const [from, setFrom] = useState(today.slice(0, 8) + "01");
  const [to, setTo] = useState(today);
  const [data, setData] = useState<PartyStatement | null>(null);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState("");
  const [dun, setDun] = useState<{ queued: number; skipped: number; dry_run: boolean } | null>(
    null,
  );
  const [dunBusy, setDunBusy] = useState("");
  const [dunErr, setDunErr] = useState("");

  useEffect(() => {
    api
      .parties()
      .then((list) => {
        const rows = (Array.isArray(list) ? list : []).filter(
          (p: any) => (p.kind ?? "customer") !== "vendor",
        );
        setCustomers(rows);
        if (rows.length > 0) setPartyId(rows[0].id);
      })
      .catch((e) => setErr(userActionFor(e)));
  }, []);

  async function build() {
    if (!partyId) return;
    setBusy(true);
    setErr("");
    try {
      setData(await api.partyStatement(partyId, from, to));
    } catch (e: any) {
      setErr(userActionFor(e));
      setData(null);
    } finally {
      setBusy(false);
    }
  }

  async function runDunning(dryRun: boolean) {
    setDunBusy(dryRun ? "dry" : "send");
    setDunErr("");
    try {
      const out = await api.runDunning(today, dryRun);
      setDun({ queued: out.queued, skipped: out.skipped, dry_run: out.dry_run });
    } catch (e: any) {
      setDunErr(userActionFor(e));
    } finally {
      setDunBusy("");
    }
  }

  return (
    <div className="pane-inner">
      <div className="rec-head">
        <div>
          <span className="eyebrow">Finance</span>
          <h1>Customer statement</h1>
          <p>
            Send a customer their balance: opening, every invoice, payment and credit note, then the
            closing balance.
          </p>
        </div>
      </div>

      {err && (
        <p role="alert" className="form-error">
          {err}
        </p>
      )}

      <div
        className="row"
        style={{ gap: 10, alignItems: "end", marginBottom: 12, flexWrap: "wrap" }}
      >
        <label htmlFor="stmt-party">Customer</label>
        <select id="stmt-party" value={partyId} onChange={(e) => setPartyId(e.target.value)}>
          {customers.length === 0 && <option value="">No customers yet</option>}
          {customers.map((p) => (
            <option key={p.id} value={p.id}>
              {p.name}
            </option>
          ))}
        </select>
        <label htmlFor="stmt-from">From</label>
        <input id="stmt-from" type="date" value={from} onChange={(e) => setFrom(e.target.value)} />
        <label htmlFor="stmt-to">To</label>
        <input id="stmt-to" type="date" value={to} onChange={(e) => setTo(e.target.value)} />
        <button className="primary btn-sm" onClick={() => void build()} disabled={busy || !partyId}>
          {busy ? "Building…" : "Show statement"}
        </button>
      </div>

      {data && (
        <>
          <div className="settings-row">
            <div className="settings-row-text">
              <b>{data.party_name}</b>
              <p>
                {data.from} to {data.to} · {data.currency}
                {data.email ? ` · ${data.email}` : ""}
              </p>
            </div>
            <a
              className="ghost btn-sm"
              style={{ textDecoration: "none" }}
              href={api.partyStatementCsvUrl(data.party_id, data.from, data.to)}
            >
              Download CSV
            </a>
          </div>

          <div className="table-wrap">
            <table>
              <caption className="muted" style={{ textAlign: "left", paddingBottom: 6 }}>
                Opening balance {money(data.opening_cents)} {data.currency}
              </caption>
              <thead>
                <tr>
                  <th scope="col">Date</th>
                  <th scope="col">Kind</th>
                  <th scope="col">Number</th>
                  <th scope="col">Due</th>
                  <th scope="col">Debit</th>
                  <th scope="col">Credit</th>
                  <th scope="col">Balance</th>
                </tr>
              </thead>
              <tbody>
                {data.lines.length === 0 && (
                  <tr>
                    <td colSpan={7} className="muted">
                      No movement in this range.
                    </td>
                  </tr>
                )}
                {data.lines.map((l, i) => (
                  <tr key={`${l.kind}-${l.number}-${i}`}>
                    <td>{l.date}</td>
                    <td>
                      {l.kind === "invoice"
                        ? "Invoice"
                        : l.kind === "payment"
                          ? "Payment"
                          : "Credit note"}
                    </td>
                    <td>{l.number}</td>
                    <td>{l.due_date ?? ""}</td>
                    <td>{l.debit_cents ? money(l.debit_cents) : ""}</td>
                    <td>{l.credit_cents ? money(l.credit_cents) : ""}</td>
                    <td>{money(l.balance_cents)}</td>
                  </tr>
                ))}
              </tbody>
              <tfoot>
                <tr>
                  <td colSpan={4}>
                    <b>Closing balance</b>
                  </td>
                  <td>
                    <b>{money(data.total_debit_cents)}</b>
                  </td>
                  <td>
                    <b>{money(data.total_credit_cents)}</b>
                  </td>
                  <td>
                    <b>{money(data.closing_cents)}</b>
                  </td>
                </tr>
              </tfoot>
            </table>
          </div>
          <p className="muted" style={{ marginTop: 10 }}>
            A positive closing balance means the customer owes this amount. Amounts are in{" "}
            {data.currency}.
          </p>
        </>
      )}

      <div className="card" style={{ marginTop: 24 }}>
        <h3 style={{ marginTop: 0 }}>Overdue reminders</h3>
        <p className="muted" style={{ marginTop: 0 }}>
          Send one reminder per overdue invoice, at the level whose waiting time has passed. Check
          with a dry run first. The same invoice is never reminded twice on the same day.
        </p>
        {dunErr && (
          <p role="alert" className="form-error">
            {dunErr}
          </p>
        )}
        {dun && (
          <p className="muted" role="status">
            {dun.dry_run
              ? `Dry run: ${dun.queued} reminder${dun.queued === 1 ? "" : "s"} would be sent, ${dun.skipped} skipped.`
              : `${dun.queued} reminder${dun.queued === 1 ? "" : "s"} queued, ${dun.skipped} skipped.`}
          </p>
        )}
        <div className="row" style={{ gap: 8 }}>
          <button
            className="ghost btn-sm"
            disabled={dunBusy !== ""}
            onClick={() => void runDunning(true)}
          >
            {dunBusy === "dry" ? "Checking…" : "Dry run"}
          </button>
          <button
            className="primary btn-sm"
            disabled={dunBusy !== ""}
            onClick={() => void runDunning(false)}
          >
            {dunBusy === "send" ? "Sending…" : "Send reminders"}
          </button>
        </div>
      </div>
    </div>
  );
}
