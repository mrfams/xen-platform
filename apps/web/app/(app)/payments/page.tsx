"use client";

import { useCallback, useEffect, useState } from "react";
import { api, userActionFor } from "../../../lib/api";
import { askConfirm } from "../../../lib/dialog";

function money(cents: number | undefined): string {
  return (Number(cents ?? 0) / 100).toLocaleString(undefined, {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
}

// Payment runs: the list, the bank file for each run, and the execute step.
// Maker-checker: the API refuses to let the creator execute their own run.
export default function PaymentsPage() {
  const [runs, setRuns] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState("");
  const [msg, setMsg] = useState("");
  const [err, setErr] = useState("");

  const load = useCallback(async () => {
    setLoading(true);
    setErr("");
    try {
      const rows = await api.paymentRuns();
      setRuns(Array.isArray(rows) ? rows : []);
    } catch (e: any) {
      setErr(userActionFor(e));
      setRuns([]);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  async function execute(id: string, number: string, total: number) {
    const ok = await askConfirm({
      title: `Pay ${number}?`,
      text: `This records a payment for each bill in the run, ${money(total)} in total, and posts the journals. It cannot be undone; a mistake needs a reversal.`,
      confirmLabel: "Pay the run",
      danger: true,
    });
    if (!ok) return;
    setBusy(id);
    setMsg("");
    setErr("");
    try {
      await api.executePaymentRun(id);
      setMsg("Payment run executed. Each bill is paid and the journals are posted.");
      await load();
    } catch (e: any) {
      setErr(userActionFor(e));
    } finally {
      setBusy("");
    }
  }

  return (
    <div className="pane-inner">
      <div className="rec-head">
        <div>
          <span className="eyebrow">Finance</span>
          <h1>Payment runs</h1>
          <p>
            Group the bills you want to pay, download the bank file, then record the payment. Flow
            never sends money by itself.
          </p>
        </div>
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
      {loading && runs.length === 0 && (
        <p className="muted" role="status">
          Loading payment runs…
        </p>
      )}
      {!loading && runs.length === 0 && (
        <p className="muted">No payment run yet. Create one from the bills you need to pay.</p>
      )}

      {runs.length > 0 && (
        <div className="table-wrap">
          <table>
            <caption className="muted" style={{ textAlign: "left", paddingBottom: 6 }}>
              Payment runs, newest first
            </caption>
            <thead>
              <tr>
                <th scope="col">Run</th>
                <th scope="col">Date</th>
                <th scope="col">Bank account</th>
                <th scope="col">Status</th>
                <th scope="col">Total</th>
                <th scope="col">Action</th>
              </tr>
            </thead>
            <tbody>
              {runs.map((r) => (
                <tr key={r.id}>
                  <td>
                    <b>{r.number}</b>
                  </td>
                  <td>{String(r.run_date ?? "").slice(0, 10)}</td>
                  <td>{r.bank_account_code || "—"}</td>
                  <td>{r.status}</td>
                  <td>{money(r.total_cents)}</td>
                  <td>
                    <span className="row" style={{ gap: 8 }}>
                      <a
                        className="ghost btn-sm"
                        style={{ textDecoration: "none" }}
                        href={api.paymentRunFileUrl(r.id)}
                      >
                        Bank file
                      </a>
                      {r.status === "draft" && (
                        <button
                          className="primary btn-sm"
                          disabled={busy !== ""}
                          onClick={() => void execute(r.id, r.number, r.total_cents)}
                        >
                          {busy === r.id ? "Paying…" : "Pay run"}
                        </button>
                      )}
                    </span>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      <p className="muted" style={{ marginTop: 12 }}>
        The bank file has one line per bill: bill number, vendor, amount in cents, and a reference.
        Check it against the run total before you upload it.
      </p>
    </div>
  );
}
