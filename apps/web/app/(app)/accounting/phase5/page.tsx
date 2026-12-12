"use client";

import { useEffect, useState } from "react";
import { api, money } from "../../../../lib/api";
import { badgeClass, moneyFmt, PayloadFields } from "../../../../lib/ui";

function m(c: number) { return `$${money(c)}`; }

// Phase 5 accounting: VAT return + tax codes, purchasing (PO/GRN/3-way),
// expense claims, inventory + COGS, payment runs, FX revaluation,
// asset disposal, fiscal calendars and year-end close.
export default function AccountingPhase5() {
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState(false);
  const [vat, setVat] = useState<any[]>([]);
  const [taxCodes, setTaxCodes] = useState<any[]>([]);
  const [expenses, setExpenses] = useState<any[]>([]);
  const [payRuns, setPayRuns] = useState<any[]>([]);
  const [entities, setEntities] = useState<any[]>([]);
  const [results, setResults] = useState<Record<string, any>>({});
  const [itemId, setItemId] = useState("");

  const [tcCode, setTcCode] = useState("VAT20");
  const [tcRate, setTcRate] = useState("2000");
  const [tcOut, setTcOut] = useState("2100");
  const [tcIn, setTcIn] = useState("1150");
  const [computeCode, setComputeCode] = useState("VAT20");
  const [computeAmt, setComputeAmt] = useState("100000");
  const [computeIncl, setComputeIncl] = useState(false);

  const [poNum, setPoNum] = useState("PO-1001");
  const [poVendor, setPoVendor] = useState("Supplier Ltd");
  const [poDate, setPoDate] = useState("2024-02-01");
  const [poDesc, setPoDesc] = useState("Widgets");
  const [poQty, setPoQty] = useState("100");
  const [poUnit, setPoUnit] = useState("500");
  const [poId, setPoId] = useState("");
  const [poLines, setPoLines] = useState<any[]>([]);
  const [matchRows, setMatchRows] = useState<any[]>([]);
  const [grnNum, setGrnNum] = useState("GRN-1");
  const [grnQty, setGrnQty] = useState("60");

  const [expNum, setExpNum] = useState("EXP-1");
  const [expName, setExpName] = useState("");
  const [expDate, setExpDate] = useState("2024-02-10");
  const [expNet, setExpNet] = useState("10000");
  const [expTaxCode, setExpTaxCode] = useState("");

  const [itemCode, setItemCode] = useState("WIDGET");
  const [itemMethod, setItemMethod] = useState("fifo");
  const [receiptQty, setReceiptQty] = useState("10");
  const [receiptUnit, setReceiptUnit] = useState("100");
  const [issueQty, setIssueQty] = useState("5");
  const [valuation, setValuation] = useState<any>(null);

  const [prNum, setPrNum] = useState("PR-1");
  const [prDate, setPrDate] = useState("2024-02-15");
  const [prBill, setPrBill] = useState("");
  const [prAmt, setPrAmt] = useState("0");

  const [fxDate, setFxDate] = useState("2024-02-29");
  const [fxAcct, setFxAcct] = useState("1100");
  const [fxAmt, setFxAmt] = useState("100000");
  const [fxOld, setFxOld] = useState("800000");
  const [fxNew, setFxNew] = useState("900000");

  async function load() {
    try {
      const [t, v, e, p, en] = await Promise.all([
        api.taxCodes().catch(() => []),
        api.vatReturn().catch(() => []),
        api.expenses().catch(() => []),
        api.paymentRuns().catch(() => []),
        api.entities().catch(() => []),
      ]);
      setTaxCodes(Array.isArray(t) ? t : []);
      setVat(Array.isArray(v) ? v : (v as any)?.rows ?? []);
      setExpenses(Array.isArray(e) ? e : []);
      setPayRuns(Array.isArray(p) ? p : []);
      setEntities(Array.isArray(en) ? en : []);
      setError("");
    } catch (err: any) { setError(err?.message ?? "load failed"); }
  }
  useEffect(() => { load(); }, []);

  async function run(key: string, fn: () => Promise<any>, ok: string) {
    setBusy(true); setError(""); setMsg("");
    try {
      const out = await fn();
      setMsg(ok);
      if (key) setResults((r) => ({ ...r, [key]: out }));
      load();
      return out;
    } catch (e: any) {
      setError(e?.message ?? "failed");
      return null;
    } finally { setBusy(false); }
  }

  return (
    <div>
      <h1 style={{ marginTop: 0 }}>Accounting — VAT, purchasing, inventory</h1>
      <div className="row spread">
        <span className="muted">Phase 5 add-ons: tax codes, purchasing, inventory, payment runs, FX revaluation. Every figure comes from the journals.</span>
        <a href="/accounting"><button className="ghost">Accounting</button></a>
      </div>
      {error && <div className="error">{error}</div>}
      {msg && <div className="ok">{msg}</div>}
      <div className="grid cols2" style={{ marginTop: 12 }}>
        <section className="card">
          <h3 style={{ marginTop: 0 }}>Tax codes ({taxCodes.length})</h3>
          {taxCodes.map((t) => (
            <div key={t.id ?? t.code} style={{ padding: "4px 0" }}>
              <b>{t.code}</b> {t.name} — {t.rate_bps} bps{t.reverse_charge ? " (reverse charge)" : ""}
            </div>
          ))}
          <form onSubmit={(e) => { e.preventDefault(); run("taxcode", () => api.createTaxCode({
            code: tcCode, rate_bps: parseInt(tcRate || "0", 10),
            output_account_code: tcOut, input_account_code: tcIn,
          }), "Tax code saved."); }}>
            <label>Code</label><input value={tcCode} onChange={(e) => setTcCode(e.target.value)} />
            <label>Rate bps (2000 = 20%)</label><input value={tcRate} onChange={(e) => setTcRate(e.target.value)} />
            <label>Output / input account</label><input value={tcOut} onChange={(e) => setTcOut(e.target.value)} /><input value={tcIn} onChange={(e) => setTcIn(e.target.value)} />
            <button className="primary" disabled={busy}>Save tax code</button>
          </form>
          <form style={{ marginTop: 12 }} onSubmit={(e) => { e.preventDefault(); run("compute", () => api.computeTax({
            tax_code_code: computeCode, amount_cents: parseInt(computeAmt || "0", 10), inclusive: computeIncl,
          }), "Computed."); }}>
            <label>Compute on amount (cents)</label><input value={computeAmt} onChange={(e) => setComputeAmt(e.target.value)} />
            <label>Tax code</label><input value={computeCode} onChange={(e) => setComputeCode(e.target.value)} />
            <label><input type="checkbox" checked={computeIncl} onChange={(e) => setComputeIncl(e.target.checked)} /> Amount already includes tax</label>
            <button className="primary" disabled={busy}>Compute tax</button>
          </form>
          {results.compute && <PayloadFields payload={typeof results.compute === "object" ? results.compute : { result: results.compute }} />}
          <h3 style={{ marginTop: 20 }}>VAT return</h3>
          {(vat as any[]).map((r: any, i: number) => (
            <div key={i} style={{ padding: "4px 0" }}>
              <b>{r.tax_code_code || r.code}</b> — output {m(r.output_tax_cents ?? r.output_cents ?? 0)},
              input {m(r.input_tax_cents ?? r.input_cents ?? 0)}, net {m(r.net_cents ?? 0)}
            </div>
          ))}
          {vat.length === 0 && <p className="muted">No VAT lines yet.</p>}
        </section>

        <section className="card">
          <h3 style={{ marginTop: 0 }}>Purchasing: PO → goods receipt → bill</h3>
          <form onSubmit={(e) => { e.preventDefault(); run("po", () => api.createPO({
            number: poNum, vendor_name: poVendor, issue_date: poDate,
            lines: [{ description: poDesc, quantity: poQty, unit_cents: parseInt(poUnit || "0", 10) * 100 }],
          }), "Purchase order created.").then((out: any) => {
            if (out?.id) { setPoId(out.id); api.poLines(out.id).then(setPoLines).catch(() => {}); }
          }); }}>
            <label>PO number / vendor / date</label>
            <input value={poNum} onChange={(e) => setPoNum(e.target.value)} />
            <input value={poVendor} onChange={(e) => setPoVendor(e.target.value)} />
            <input type="date" value={poDate} onChange={(e) => setPoDate(e.target.value)} />
            <label>Line: description / qty / unit price ($)</label>
            <input value={poDesc} onChange={(e) => setPoDesc(e.target.value)} />
            <input value={poQty} onChange={(e) => setPoQty(e.target.value)} />
            <input value={poUnit} onChange={(e) => setPoUnit(e.target.value)} />
            <button className="primary" disabled={busy}>Create PO</button>
          </form>
          {poLines.map((l: any) => (
            <div key={l.id} style={{ padding: "4px 0" }}>{l.description} — ordered {l.quantity_hundredths}, received {l.received_hundredths}</div>
          ))}
          <form style={{ marginTop: 12 }} onSubmit={(e) => { e.preventDefault(); const line = poLines[0]; if (!line) { setError("Create a PO first."); return; }
            run("grn", () => api.createGRN({
              number: grnNum, purchase_order_id: poId, receipt_date: poDate,
              lines: [{ po_line_id: line.id, quantity: grnQty }],
            }), "Goods receipt posted.").then(() => api.threeWayMatch(poId).then(setMatchRows).catch(() => {})); }}>
            <label>GRN number / quantity received</label>
            <input value={grnNum} onChange={(e) => setGrnNum(e.target.value)} />
            <input value={grnQty} onChange={(e) => setGrnQty(e.target.value)} />
            <button className="primary" disabled={busy}>Post receipt</button>
          </form>
          <button style={{ marginTop: 8 }} disabled={!poId || busy} onClick={() => run("", () => api.threeWayMatch(poId).then((r) => { setMatchRows(r as any[]); return r; }), "Three-way match loaded.")}>Run three-way match</button>
          {matchRows.map((r: any, i: number) => (
            <div key={r.po_line_id ?? i} style={{ padding: "4px 0" }}>
              {r.description}: ordered {r.ordered_hundredths}, received {r.received_hundredths}, billed {r.billed_hundredths}, diff {r.diff_hundredths} ({m(r.diff_cents ?? 0)})
            </div>
          ))}
        </section>

        <section className="card">
          <h3 style={{ marginTop: 0 }}>Expense claims ({expenses.length})</h3>
          {expenses.slice(0, 10).map((e: any) => (
            <div key={e.id} style={{ padding: "4px 0" }}>
              <b>{e.number}</b> — {moneyFmt(e.total_cents ?? 0)} · <span className={`badge ${badgeClass(e.status)}`}>{e.status}</span>{" "}
              {e.status === "draft" && <button className="btn-sm" onClick={() => run("", () => api.approveExpense(e.id), "Expense approved.")}>Approve</button>}{" "}
              {e.status === "approved" && <button className="btn-sm" onClick={() => run("", () => api.payExpense(e.id, {}), "Expense paid.")}>Pay</button>}
            </div>
          ))}
          <form style={{ marginTop: 12 }} onSubmit={(e) => { e.preventDefault(); run("exp", () => api.createExpense({
            number: expNum, claimant_name: expName, claim_date: expDate,
            lines: [{ description: "Claim", net_cents: parseInt(expNet || "0", 10), tax_code_code: expTaxCode }],
          }), "Expense claim saved."); }}>
            <label>Number / claimant / date</label>
            <input value={expNum} onChange={(e) => setExpNum(e.target.value)} />
            <input value={expName} onChange={(e) => setExpName(e.target.value)} />
            <input type="date" value={expDate} onChange={(e) => setExpDate(e.target.value)} />
            <label>Net cents / tax code (blank = none)</label>
            <input value={expNet} onChange={(e) => setExpNet(e.target.value)} />
            <input value={expTaxCode} onChange={(e) => setExpTaxCode(e.target.value)} />
            <button className="primary" disabled={busy}>Save claim</button>
          </form>
          <h3 style={{ marginTop: 20 }}>Payment runs ({payRuns.length})</h3>
          {payRuns.slice(0, 10).map((p: any) => (
            <div key={p.id} style={{ padding: "4px 0" }}>
              <b>{p.number}</b> — {moneyFmt(p.total_cents ?? 0)} · <span className={`badge ${badgeClass(p.status)}`}>{p.status}</span>{" "}
              {p.status === "draft" && <button className="btn-sm" onClick={() => run("", () => api.executePaymentRun(p.id), "Payment run executed.")}>Execute</button>}
            </div>
          ))}
          <form style={{ marginTop: 12 }} onSubmit={(e) => { e.preventDefault(); run("payrun", () => api.createPaymentRun({
            number: prNum, run_date: prDate, lines: [{ bill_id: prBill, amount_cents: parseInt(prAmt || "0", 10) }],
          }), "Payment run drafted."); }}>
            <label>Number / date</label>
            <input value={prNum} onChange={(e) => setPrNum(e.target.value)} />
            <input type="date" value={prDate} onChange={(e) => setPrDate(e.target.value)} />
            <label>Bill id / amount cents</label>
            <input value={prBill} onChange={(e) => setPrBill(e.target.value)} />
            <input value={prAmt} onChange={(e) => setPrAmt(e.target.value)} />
            <button className="primary" disabled={busy}>Draft payment run</button>
          </form>
        </section>

        <section className="card">
          <h3 style={{ marginTop: 0 }}>Inventory</h3>
          <p className="muted">Receipts and issues move valuation. Post COGS to journal the cost of issues.</p>
          <label>Item code / method</label>
          <input value={itemCode} onChange={(e) => setItemCode(e.target.value)} />
          <select value={itemMethod} onChange={(e) => setItemMethod(e.target.value)}>
            <option value="fifo">FIFO</option>
            <option value="weighted_avg">Weighted average</option>
          </select>
          <label>Receipt qty / unit cents</label>
          <input value={receiptQty} onChange={(e) => setReceiptQty(e.target.value)} />
          <input value={receiptUnit} onChange={(e) => setReceiptUnit(e.target.value)} />
          <label>Issue qty</label>
          <input value={issueQty} onChange={(e) => setIssueQty(e.target.value)} />
          <div className="row" style={{ marginTop: 8 }}>
            <button className="btn-sm" disabled={busy} onClick={() => run("item", () => api.createInventoryItem({ code: itemCode, valuation_method: itemMethod }).then((out: any) => { if (out?.id) setItemId(out.id); return out; }), "Item saved.")}>Create item</button>
            <button className="btn-sm" disabled={busy} onClick={() => run("move", () => api.recordStockMove({ item_code: itemCode, kind: "receipt", quantity: receiptQty, unit_cents: parseInt(receiptUnit || "0", 10) }), "Receipt posted.")}>Receipt</button>
            <button className="btn-sm" disabled={busy} onClick={() => run("move", () => api.recordStockMove({ item_code: itemCode, kind: "issue", quantity: issueQty, unit_cents: 0 }), "Issue posted.")}>Issue</button>
            <button className="btn-sm" disabled={busy} onClick={() => { if (!itemId) { setError("Create the item first."); return; } run("val", () => api.inventoryValuation(itemId).then((v) => { setValuation(v); return v; }), "Valuation loaded.").then(() => run("cogs", () => api.postCOGS(itemId, {}), "COGS posted.")); }}>Value + post COGS</button>
          </div>
          {results.item && <PayloadFields payload={typeof results.item === "object" ? results.item : { result: results.item }} />}
          {results.move && <PayloadFields payload={typeof results.move === "object" ? results.move : { result: results.move }} />}
          {results.cogs && <PayloadFields payload={typeof results.cogs === "object" ? results.cogs : { result: results.cogs }} />}
          <h3 style={{ marginTop: 20 }}>FX revaluation</h3>
          <form onSubmit={(e) => { e.preventDefault(); run("fx", () => api.fxRevalue({
            event_date: fxDate, account_code: fxAcct,
            foreign_amount_cents: parseInt(fxAmt || "0", 10),
            old_rate_micros: parseInt(fxOld || "0", 10), new_rate_micros: parseInt(fxNew || "0", 10),
          }), "Revalued."); }}>
            <label>Date / account / foreign cents</label>
            <input type="date" value={fxDate} onChange={(e) => setFxDate(e.target.value)} />
            <input value={fxAcct} onChange={(e) => setFxAcct(e.target.value)} />
            <input value={fxAmt} onChange={(e) => setFxAmt(e.target.value)} />
            <label>Old rate micros / new rate micros</label>
            <input value={fxOld} onChange={(e) => setFxOld(e.target.value)} />
            <input value={fxNew} onChange={(e) => setFxNew(e.target.value)} />
            <button className="primary" disabled={busy}>Revalue</button>
          </form>
          {results.fx && <PayloadFields payload={typeof results.fx === "object" ? results.fx : { result: results.fx }} />}
          <h3 style={{ marginTop: 20 }}>Entities ({entities.length})</h3>
          {entities.map((en: any) => <div key={en.id ?? en.code} style={{ padding: "4px 0" }}>{en.code ?? en.id} — {en.name ?? ""}</div>)}
          {entities.length === 0 && <p className="muted">No entities yet. Dimension reports live on the Reports page.</p>}
        </section>
      </div>
    </div>
  );
}
