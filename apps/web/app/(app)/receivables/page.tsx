"use client";

import { useCallback, useEffect, useState } from "react";
import { api, userActionFor } from "../../../lib/api";
import { askConfirm, askReason } from "../../../lib/dialog";

function money(cents: number | undefined): string {
  return (Number(cents ?? 0) / 100).toLocaleString(undefined, {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
}

// Open invoices with their holds and write-off actions, plus every held
// document. A hold stops chasing and paying; a write-off books the remaining
// balance as bad debt and closes the invoice.
export default function ReceivablesPage() {
  const [invoices, setInvoices] = useState<any[]>([]);
  const [holds, setHolds] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState("");
  const [msg, setMsg] = useState("");
  const [err, setErr] = useState("");

  const load = useCallback(async () => {
    setLoading(true);
    setErr("");
    try {
      const [inv, h] = await Promise.all([api.invoices(), api.holds()]);
      setInvoices(Array.isArray(inv) ? inv : []);
      setHolds(Array.isArray(h) ? h : []);
    } catch (e: any) {
      setErr(userActionFor(e));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  const heldInvoice = new Set(holds.filter((h) => h.kind === "invoice").map((h) => h.id));
  const heldBill = new Set(holds.filter((h) => h.kind === "bill").map((h) => h.id));
  const open = invoices.filter((i) => ["sent", "partial", "overdue"].includes(i.status));

  async function withBusy(id: string, fn: () => Promise<void>) {
    setBusy(id);
    setMsg("");
    setErr("");
    try {
      await fn();
    } catch (e: any) {
      setErr(userActionFor(e));
    } finally {
      setBusy("");
    }
  }

  async function hold(inv: any) {
    const reason = await askReason({
      title: `Hold invoice ${inv.number}?`,
      text: "A held invoice is left out of dunning and payment promises until you release it. The money stays on the books.",
      confirmLabel: "Hold invoice",
    });
    if (reason === null) return;
    await withBusy(inv.id, async () => {
      await api.holdInvoice(inv.id, reason);
      setMsg(`Invoice ${inv.number} is on hold.`);
      await load();
    });
  }

  async function release(kind: string, id: string, number: string) {
    const ok = await askConfirm({
      title: `Release ${number}?`,
      text:
        kind === "invoice"
          ? "The invoice will be chased again by dunning."
          : "The bill can be paid by a payment run again.",
      confirmLabel: "Release",
    });
    if (!ok) return;
    await withBusy(id, async () => {
      if (kind === "invoice") await api.releaseInvoiceHold(id);
      else await api.releaseBillHold(id);
      setMsg(`${number} released.`);
      await load();
    });
  }

  async function writeOff(inv: any) {
    const reason = await askReason({
      title: `Write off invoice ${inv.number}?`,
      text: `This books the remaining ${money(inv.remaining_cents)} as bad debt and closes the invoice. It cannot be undone; a mistake needs a reversal journal.`,
      confirmLabel: "Write off",
      danger: true,
      minLength: 3,
    });
    if (reason === null) return;
    await withBusy(inv.id, async () => {
      const out = await api.writeOffInvoice(inv.id, reason);
      setMsg(`Invoice ${inv.number} written off: ${money(out.amount_cents)}.`);
      await load();
    });
  }

  return (
    <div className="pane-inner">
      <div className="rec-head">
        <div>
          <span className="eyebrow">Finance</span>
          <h1>Invoices &amp; holds</h1>
          <p>
            Hold an invoice a customer disputes, write off a balance that will not be paid, and see
            every held invoice and bill in one place.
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
      {loading && open.length === 0 && (
        <p className="muted" role="status">
          Loading invoices…
        </p>
      )}
      {!loading && open.length === 0 && (
        <p className="muted">No open invoice. Nothing to chase, hold or write off.</p>
      )}

      {open.length > 0 && (
        <div className="table-wrap">
          <table>
            <caption className="muted" style={{ textAlign: "left", paddingBottom: 6 }}>
              Open invoices
            </caption>
            <thead>
              <tr>
                <th scope="col">Invoice</th>
                <th scope="col">Customer</th>
                <th scope="col">Due</th>
                <th scope="col">Status</th>
                <th scope="col">Remaining</th>
                <th scope="col">Action</th>
              </tr>
            </thead>
            <tbody>
              {open.map((i) => {
                const isHeld = heldInvoice.has(i.id);
                return (
                  <tr key={i.id}>
                    <td>
                      <b>{i.number}</b>
                    </td>
                    <td>{i.counterparty}</td>
                    <td>{String(i.due_date ?? "").slice(0, 10)}</td>
                    <td>{isHeld ? "on hold" : i.status}</td>
                    <td>{money(i.remaining_cents)}</td>
                    <td>
                      <span className="row" style={{ gap: 8, flexWrap: "wrap" }}>
                        {isHeld ? (
                          <button
                            className="ghost btn-sm"
                            disabled={busy !== ""}
                            onClick={() => void release("invoice", i.id, i.number)}
                          >
                            Release
                          </button>
                        ) : (
                          <button
                            className="ghost btn-sm"
                            disabled={busy !== ""}
                            onClick={() => void hold(i)}
                          >
                            Hold
                          </button>
                        )}
                        {!isHeld && Number(i.remaining_cents) > 0 && (
                          <button
                            className="ghost btn-sm"
                            disabled={busy !== ""}
                            onClick={() => void writeOff(i)}
                          >
                            Write off
                          </button>
                        )}
                      </span>
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}

      <h2 style={{ marginTop: 24 }}>On hold</h2>
      {holds.length === 0 && <p className="muted">No invoice or bill is on hold.</p>}
      {holds.length > 0 && (
        <div className="table-wrap">
          <table>
            <caption className="muted" style={{ textAlign: "left", paddingBottom: 6 }}>
              Documents on hold, newest first
            </caption>
            <thead>
              <tr>
                <th scope="col">Kind</th>
                <th scope="col">Number</th>
                <th scope="col">Party</th>
                <th scope="col">Reason</th>
                <th scope="col">Held</th>
                <th scope="col">Action</th>
              </tr>
            </thead>
            <tbody>
              {holds.map((h) => (
                <tr key={`${h.kind}-${h.id}`}>
                  <td>{h.kind === "invoice" ? "Invoice" : "Bill"}</td>
                  <td>
                    <b>{h.number}</b>
                  </td>
                  <td>{h.party}</td>
                  <td>{h.reason}</td>
                  <td>{String(h.held_at ?? "").slice(0, 10)}</td>
                  <td>
                    <button
                      className="ghost btn-sm"
                      disabled={busy !== ""}
                      onClick={() => void release(h.kind, h.id, h.number)}
                    >
                      Release
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {heldBill.size > 0 && (
        <p className="muted" style={{ marginTop: 8 }}>
          {heldBill.size} bill{heldBill.size === 1 ? "" : "s"} on hold cannot be paid by a payment
          run.
        </p>
      )}
    </div>
  );
}
