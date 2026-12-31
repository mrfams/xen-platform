"use client";

import { Fragment, useCallback, useEffect, useState } from "react";
import { api, userActionFor, type VatFiling } from "../../../lib/api";
import { askConfirm, askReason } from "../../../lib/dialog";

function money(cents: number | undefined): string {
  return (Number(cents ?? 0) / 100).toLocaleString(undefined, {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
}

// VAT returns: save a draft from the VAT report for a range, then file it with
// the tax office reference. A filed return keeps its numbers for good.
export default function VatPage() {
  const today = new Date().toISOString().slice(0, 10);
  const [from, setFrom] = useState(today.slice(0, 8) + "01");
  const [to, setTo] = useState(today);
  const [note, setNote] = useState("");
  const [list, setList] = useState<VatFiling[]>([]);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState("");
  const [msg, setMsg] = useState("");
  const [err, setErr] = useState("");
  const [open, setOpen] = useState<string>("");

  const load = useCallback(async () => {
    setLoading(true);
    setErr("");
    try {
      const rows = await api.vatFilings();
      setList(Array.isArray(rows) ? rows : []);
    } catch (e: any) {
      setErr(userActionFor(e));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  async function createDraft() {
    setBusy("create");
    setMsg("");
    setErr("");
    try {
      const v = await api.createVatFiling(from, to, note);
      setMsg(`Draft VAT return saved for ${v.from} to ${v.to}.`);
      setNote("");
      await load();
    } catch (e: any) {
      setErr(userActionFor(e));
    } finally {
      setBusy("");
    }
  }

  async function fileReturn(v: VatFiling) {
    const ok = await askConfirm({
      title: `File VAT return for ${v.from} to ${v.to}?`,
      text: `Net VAT to pay: ${money(v.net_cents)}. A filed return keeps its numbers and cannot be changed.`,
      confirmLabel: "Continue",
    });
    if (!ok) return;
    const ref = await askReason({
      title: "Tax office reference",
      text: "Enter the receipt or filing id from the tax office. It is saved with the return.",
      confirmLabel: "Mark as filed",
      minLength: 3,
    });
    if (ref === null) return;
    setBusy(v.id);
    setMsg("");
    setErr("");
    try {
      await api.fileVatFiling(v.id, ref);
      setMsg(`VAT return for ${v.from} to ${v.to} is filed.`);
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
          <h1>VAT returns</h1>
          <p>
            Save the VAT report for a period as a draft, file it with the tax office reference, and
            keep the numbers that were filed.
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

      <div
        className="row"
        style={{ gap: 10, alignItems: "end", flexWrap: "wrap", marginBottom: 12 }}
      >
        <label htmlFor="vat-from">From</label>
        <input id="vat-from" type="date" value={from} onChange={(e) => setFrom(e.target.value)} />
        <label htmlFor="vat-to">To</label>
        <input id="vat-to" type="date" value={to} onChange={(e) => setTo(e.target.value)} />
        <label htmlFor="vat-note">Note</label>
        <input
          id="vat-note"
          value={note}
          onChange={(e) => setNote(e.target.value)}
          placeholder="optional"
        />
        <button
          className="primary btn-sm"
          disabled={busy !== ""}
          onClick={() => void createDraft()}
        >
          {busy === "create" ? "Saving…" : "Save draft"}
        </button>
      </div>

      {loading && list.length === 0 && (
        <p className="muted" role="status">
          Loading VAT returns…
        </p>
      )}
      {!loading && list.length === 0 && (
        <p className="muted">No VAT return yet. Pick a period and save a draft.</p>
      )}

      {list.length > 0 && (
        <div className="table-wrap">
          <table>
            <caption className="muted" style={{ textAlign: "left", paddingBottom: 6 }}>
              VAT returns, newest period first
            </caption>
            <thead>
              <tr>
                <th scope="col">Period</th>
                <th scope="col">Status</th>
                <th scope="col">Output VAT</th>
                <th scope="col">Input VAT</th>
                <th scope="col">Net</th>
                <th scope="col">Reference</th>
                <th scope="col">Action</th>
              </tr>
            </thead>
            <tbody>
              {list.map((v) => (
                <Fragment key={v.id}>
                  <tr>
                    <td>
                      <b>
                        {v.from} to {v.to}
                      </b>
                      {v.note ? <div className="muted small">{v.note}</div> : null}
                    </td>
                    <td>{v.status}</td>
                    <td>{money(v.output_cents)}</td>
                    <td>{money(v.input_cents)}</td>
                    <td>{money(v.net_cents)}</td>
                    <td>{v.reference || "—"}</td>
                    <td>
                      <span className="row" style={{ gap: 8 }}>
                        <button
                          className="ghost btn-sm"
                          onClick={() => setOpen(open === v.id ? "" : v.id)}
                        >
                          {open === v.id ? "Hide rows" : "Rows"}
                        </button>
                        <a
                          className="ghost btn-sm"
                          style={{ textDecoration: "none" }}
                          href={api.vatFilingCsvUrl(v.id)}
                        >
                          CSV
                        </a>
                        {v.status === "draft" && (
                          <button
                            className="primary btn-sm"
                            disabled={busy !== ""}
                            onClick={() => void fileReturn(v)}
                          >
                            Mark as filed
                          </button>
                        )}
                      </span>
                    </td>
                  </tr>
                  {open === v.id && (
                    <tr>
                      <td colSpan={7}>
                        <table>
                          <thead>
                            <tr>
                              <th scope="col">Tax code</th>
                              <th scope="col">Output VAT</th>
                              <th scope="col">Input VAT</th>
                              <th scope="col">Net</th>
                            </tr>
                          </thead>
                          <tbody>
                            {v.rows.length === 0 && (
                              <tr>
                                <td colSpan={4} className="muted">
                                  No tax movement in this period.
                                </td>
                              </tr>
                            )}
                            {v.rows.map((r, i) => (
                              <tr key={`${r.tax_code_code}-${i}`}>
                                <td>{r.tax_code_code || "(no code)"}</td>
                                <td>{money(r.output_tax_cents)}</td>
                                <td>{money(r.input_tax_cents)}</td>
                                <td>{money(r.net_cents)}</td>
                              </tr>
                            ))}
                          </tbody>
                        </table>
                      </td>
                    </tr>
                  )}
                </Fragment>
              ))}
            </tbody>
          </table>
        </div>
      )}

      <p className="muted" style={{ marginTop: 12 }}>
        Net is output VAT minus input VAT. A negative net means a refund is due. The report counts
        sent invoices and posted bills in the period.
      </p>
    </div>
  );
}
