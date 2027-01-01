"use client";

// Accounting hub: invoices, bills, journals, payments, and the chart of
// accounts in one place. Read lists, open a document, and take the actions a
// person is allowed to take (create, pay, post, reverse).

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { api, userActionFor } from "../../../lib/api";
import { askConfirm } from "../../../lib/dialog";
import { formatMoney } from "../../../lib/money";
import { badgeClass } from "../../../lib/ui";
import { MoneyInput } from "../../../components/MoneyInput";

type TabId =
  | "invoices"
  | "bills"
  | "journals"
  | "payments"
  | "accounts"
  | "budgets"
  | "purchaseOrders"
  | "inventory"
  | "recurringInvoices"
  | "dunning"
  | "assets"
  | "loans"
  | "expenses"
  | "paymentRuns"
  | "imports";

const TABS: { id: TabId; label: string }[] = [
  { id: "invoices", label: "Invoices" },
  { id: "bills", label: "Bills" },
  { id: "journals", label: "Journals" },
  { id: "payments", label: "Payments" },
  { id: "accounts", label: "Chart of accounts" },
  { id: "budgets", label: "Budgets" },
  { id: "purchaseOrders", label: "Purchase orders" },
  { id: "inventory", label: "Inventory" },
  { id: "recurringInvoices", label: "Recurring invoices" },
  { id: "dunning", label: "Dunning levels" },
  { id: "assets", label: "Fixed assets" },
  { id: "loans", label: "Intercompany loans" },
  { id: "expenses", label: "Expenses" },
  { id: "paymentRuns", label: "Payment runs" },
  { id: "imports", label: "Imports" },
];

const ACCOUNT_TYPES = ["asset", "liability", "equity", "income", "expense"];

type ExtraCol = { label: string; key: string; money?: boolean; badge?: boolean };
type ExtraTab = { load: () => Promise<any[]>; cols: ExtraCol[] };

const EXTRA_TABS: Partial<Record<TabId, ExtraTab>> = {
  budgets: {
    load: () => api.budgets(),
    cols: [
      { label: "Name", key: "name" },
      { label: "Year", key: "year" },
      { label: "Status", key: "status", badge: true },
      { label: "Lines", key: "lines" },
      { label: "Planned", key: "planned_cents", money: true },
    ],
  },
  purchaseOrders: {
    load: () => api.purchaseOrders(),
    cols: [
      { label: "Number", key: "number" },
      { label: "Vendor", key: "vendor_name" },
      { label: "Issued", key: "issue_date" },
      { label: "Status", key: "status", badge: true },
      { label: "Lines", key: "lines" },
    ],
  },
  inventory: {
    load: () => api.inventoryItems(),
    cols: [
      { label: "Code", key: "code" },
      { label: "Name", key: "name" },
      { label: "Valuation", key: "valuation_method", badge: true },
      { label: "Unit", key: "unit" },
      { label: "Active", key: "active" },
    ],
  },
  recurringInvoices: {
    load: () => api.recurringInvoices(),
    cols: [
      { label: "Code", key: "code" },
      { label: "Customer", key: "customer_name" },
      { label: "Frequency", key: "frequency", badge: true },
      { label: "Next date", key: "next_date" },
      { label: "Last run", key: "last_run_date" },
      { label: "Active", key: "active" },
    ],
  },
  dunning: {
    load: () => api.dunningLevels(),
    cols: [
      { label: "Code", key: "code" },
      { label: "Level", key: "level" },
      { label: "Min days overdue", key: "min_days_overdue" },
      { label: "Message", key: "message" },
    ],
  },
  assets: {
    load: () => api.fixedAssets(),
    cols: [
      { label: "Name", key: "name" },
      { label: "Cost", key: "cost_cents", money: true },
      { label: "Book value", key: "book_value_cents", money: true },
      { label: "Life (months)", key: "useful_life_months" },
      { label: "Status", key: "status", badge: true },
    ],
  },
  loans: {
    load: () => api.intercompanyLoans(),
    cols: [
      { label: "Code", key: "code" },
      { label: "Lender", key: "lender_entity_code" },
      { label: "Borrower", key: "borrower_entity_code" },
      { label: "Principal", key: "principal_cents", money: true },
      { label: "Rate (bps)", key: "rate_bps" },
      { label: "Start", key: "start_date" },
      { label: "Status", key: "status", badge: true },
    ],
  },
  expenses: {
    load: () => api.expenses(),
    cols: [
      { label: "Number", key: "number" },
      { label: "Claimant", key: "claimant_name" },
      { label: "Date", key: "claim_date" },
      { label: "Status", key: "status", badge: true },
      { label: "Total", key: "total_cents", money: true },
    ],
  },
  paymentRuns: {
    load: () => api.paymentRuns(),
    cols: [
      { label: "Number", key: "number" },
      { label: "Status", key: "status", badge: true },
      { label: "Run date", key: "run_date" },
      { label: "Bank account", key: "bank_account_code" },
      { label: "Total", key: "total_cents", money: true },
    ],
  },
  imports: {
    load: () => api.imports(),
    cols: [
      { label: "Kind", key: "kind" },
      { label: "Status", key: "status", badge: true },
      { label: "Rows", key: "total_rows" },
      { label: "OK", key: "ok_rows" },
      { label: "Errors", key: "error_rows" },
      { label: "Created", key: "created_at" },
    ],
  },
};

function today(): string {
  return new Date().toISOString().slice(0, 10);
}

function plusDays(days: number): string {
  const d = new Date();
  d.setDate(d.getDate() + days);
  return d.toISOString().slice(0, 10);
}

function Badge({ value }: { value: any }) {
  if (!value) return <>—</>;
  return <span className={`badge ${badgeClass(String(value))}`}>{String(value)}</span>;
}

export default function AccountingPage() {
  const [tab, setTab] = useState<TabId>("invoices");
  const [invoices, setInvoices] = useState<any[]>([]);
  const [bills, setBills] = useState<any[]>([]);
  const [journals, setJournals] = useState<any[]>([]);
  const [payments, setPayments] = useState<any[]>([]);
  const [accounts, setAccounts] = useState<any[]>([]);
  const [extraRows, setExtraRows] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState("");
  const [q, setQ] = useState("");
  const [statusFilter, setStatusFilter] = useState("");
  const [detail, setDetail] = useState<{ kind: string; data: any } | null>(null);
  const [showCreate, setShowCreate] = useState(false);

  // New invoice form
  const [invNumber, setInvNumber] = useState("");
  const [invCustomer, setInvCustomer] = useState("");
  const [invEmail, setInvEmail] = useState("");
  const [invIssue, setInvIssue] = useState(today());
  const [invDue, setInvDue] = useState(plusDays(30));
  const [invMemo, setInvMemo] = useState("");
  const [invDesc, setInvDesc] = useState("");
  const [invAccount, setInvAccount] = useState("4000");
  const [invUnit, setInvUnit] = useState(0);
  const [invTax, setInvTax] = useState(0);
  const [invSend, setInvSend] = useState(false);

  // New bill form
  const [billNumber, setBillNumber] = useState("");
  const [billVendor, setBillVendor] = useState("");
  const [billIssue, setBillIssue] = useState(today());
  const [billDue, setBillDue] = useState(plusDays(30));
  const [billMemo, setBillMemo] = useState("");
  const [billDesc, setBillDesc] = useState("");
  const [billAccount, setBillAccount] = useState("6000");
  const [billUnit, setBillUnit] = useState(0);
  const [billTax, setBillTax] = useState(0);

  // New journal form
  const [jDate, setJDate] = useState(today());
  const [jMemo, setJMemo] = useState("");
  const [jDebit, setJDebit] = useState("");
  const [jCredit, setJCredit] = useState("");
  const [jAmount, setJAmount] = useState(0);

  // New account form
  const [accCode, setAccCode] = useState("");
  const [accName, setAccName] = useState("");
  const [accType, setAccType] = useState("expense");
  const [accNormal, setAccNormal] = useState("debit");

  // Payment form
  const [payAmount, setPayAmount] = useState(0);
  const [payDate, setPayDate] = useState(today());
  const [payMethod, setPayMethod] = useState("bank");
  const [payBank, setPayBank] = useState("");

  const load = useCallback(async () => {
    setLoading(true);
    setError("");
    try {
      if (tab === "invoices") setInvoices(await api.invoices());
      else if (tab === "bills") setBills(await api.bills());
      else if (tab === "journals") setJournals(await api.journals());
      else if (tab === "payments") setPayments(await api.payments());
      else if (EXTRA_TABS[tab]) setExtraRows(await EXTRA_TABS[tab]!.load());
      else setAccounts(await api.accounts());
    } catch (e: any) {
      setError(userActionFor(e));
    } finally {
      setLoading(false);
    }
  }, [tab]);

  useEffect(() => {
    setDetail(null);
    setShowCreate(false);
    setQ("");
    setStatusFilter("");
    void load();
  }, [load]);

  async function withBusy(fn: () => Promise<void>) {
    setBusy("working");
    setError("");
    setMsg("");
    try {
      await fn();
    } catch (e: any) {
      setError(userActionFor(e));
    } finally {
      setBusy("");
    }
  }

  async function openInvoice(id: string) {
    setDetail({ kind: "invoice", data: invoices.find((i) => i.id === id) ?? null });
    try {
      const full = await api.invoice(id);
      setDetail({ kind: "invoice", data: full });
      setPayAmount(Number(full.remaining_cents ?? 0));
      setPayDate(today());
      setPayMethod("bank");
      setPayBank("");
    } catch (e: any) {
      setError(userActionFor(e));
    }
  }

  async function openBill(id: string) {
    setDetail({ kind: "bill", data: bills.find((b) => b.id === id) ?? null });
    try {
      const full = await api.bill(id);
      setDetail({ kind: "bill", data: full });
      setPayAmount(Number(full.remaining_cents ?? 0));
      setPayDate(today());
      setPayMethod("bank");
      setPayBank("");
    } catch (e: any) {
      setError(userActionFor(e));
    }
  }

  async function submitPayment(docKind: "invoice" | "bill") {
    if (!detail?.data?.id) return;
    await withBusy(async () => {
      const body: Record<string, any> = {
        amount_cents: payAmount,
        date: payDate,
        method: payMethod,
        bank_account_code: payBank,
      };
      if (docKind === "invoice") body.invoice_id = detail.data.id;
      else body.bill_id = detail.data.id;
      await api.recordPayment(body);
      setMsg(`Payment recorded on ${detail.data.number}.`);
      const id = detail.data.id;
      await load();
      if (docKind === "invoice") await openInvoice(id);
      else await openBill(id);
    });
  }

  async function voidInvoice() {
    if (!detail?.data?.id) return;
    const ok = await askConfirm({
      title: `Void invoice ${detail.data.number}?`,
      text: "A void invoice keeps its history and cannot be used again. Invoices with payments or credits cannot be voided.",
      confirmLabel: "Void invoice",
      danger: true,
    });
    if (!ok) return;
    await withBusy(async () => {
      await api.voidInvoice(detail.data.id);
      setMsg(`Invoice ${detail.data.number} voided.`);
      setDetail(null);
      await load();
    });
  }

  async function approveBill() {
    if (!detail?.data?.id) return;
    await withBusy(async () => {
      await api.approveBill(detail.data.id);
      setMsg(`Bill ${detail.data.number} approved.`);
      const id = detail.data.id;
      await load();
      await openBill(id);
    });
  }

  async function postBill() {
    if (!detail?.data?.id) return;
    const ok = await askConfirm({
      title: `Post bill ${detail.data.number}?`,
      text: "Posting writes the payable journal for this bill. It can be reversed later with a compensating entry.",
      confirmLabel: "Post bill",
    });
    if (!ok) return;
    await withBusy(async () => {
      await api.postBill(detail.data.id);
      setMsg(`Bill ${detail.data.number} posted.`);
      const id = detail.data.id;
      await load();
      await openBill(id);
    });
  }

  async function reverseJournal(journal: any) {
    const ok = await askConfirm({
      title: `Reverse journal ${journal.number}?`,
      text: "A mirror journal is posted and both entries are marked reversed. Nothing is deleted.",
      confirmLabel: "Reverse journal",
      danger: true,
    });
    if (!ok) return;
    await withBusy(async () => {
      await api.reverseJournal(journal.id);
      setMsg(`Journal ${journal.number} reversed.`);
      setDetail(null);
      await load();
    });
  }

  async function createInvoice() {
    if (!invNumber.trim() || !invCustomer.trim() || !invDesc.trim()) {
      setError("Number, customer, and a line description are required.");
      return;
    }
    await withBusy(async () => {
      const res: any = await api.createInvoice({
        number: invNumber.trim(),
        customer_name: invCustomer.trim(),
        customer_email: invEmail.trim(),
        issue_date: invIssue,
        due_date: invDue,
        memo: invMemo.trim(),
        send: invSend,
        lines: [
          {
            description: invDesc.trim(),
            quantity: "1",
            unit_cents: invUnit,
            tax_cents: invTax,
            account_code: invAccount.trim(),
          },
        ],
      });
      setMsg(`Invoice ${invNumber.trim()} created.`);
      setShowCreate(false);
      setInvNumber("");
      setInvCustomer("");
      setInvEmail("");
      setInvMemo("");
      setInvDesc("");
      setInvUnit(0);
      setInvTax(0);
      setInvSend(false);
      await load();
      if (res?.id) await openInvoice(res.id);
    });
  }

  async function createBill() {
    if (!billNumber.trim() || !billVendor.trim() || !billDesc.trim()) {
      setError("Number, vendor, and a line description are required.");
      return;
    }
    await withBusy(async () => {
      const res: any = await api.createBill({
        number: billNumber.trim(),
        vendor_name: billVendor.trim(),
        issue_date: billIssue,
        due_date: billDue,
        memo: billMemo.trim(),
        lines: [
          {
            description: billDesc.trim(),
            quantity: "1",
            unit_cents: billUnit,
            tax_cents: billTax,
            account_code: billAccount.trim(),
          },
        ],
      });
      setMsg(`Bill ${billNumber.trim()} created.`);
      setShowCreate(false);
      setBillNumber("");
      setBillVendor("");
      setBillMemo("");
      setBillDesc("");
      setBillUnit(0);
      setBillTax(0);
      await load();
      if (res?.id) await openBill(res.id);
    });
  }

  async function createJournal() {
    if (!jDate || !jDebit.trim() || !jCredit.trim() || jAmount <= 0 || jDebit === jCredit) {
      setError("Pick a date, two different accounts, and a positive amount.");
      return;
    }
    await withBusy(async () => {
      const res: any = await api.createJournal({
        date: jDate,
        memo: jMemo.trim(),
        lines: [
          { account_code: jDebit.trim(), debit_cents: jAmount },
          { account_code: jCredit.trim(), credit_cents: jAmount },
        ],
      });
      setMsg(`Journal ${res?.number ?? ""} posted.`);
      setShowCreate(false);
      setJMemo("");
      setJDebit("");
      setJCredit("");
      setJAmount(0);
      await load();
    });
  }

  async function createAccount() {
    if (!accCode.trim() || !accName.trim()) {
      setError("Code and name are required.");
      return;
    }
    await withBusy(async () => {
      await api.createAccount({
        code: accCode.trim(),
        name: accName.trim(),
        type: accType,
        normal: accNormal,
      });
      setMsg(`Account ${accCode.trim()} created.`);
      setShowCreate(false);
      setAccCode("");
      setAccName("");
      await load();
    });
  }

  const needle = q.trim().toLowerCase();
  const match = (row: any) => !needle || JSON.stringify(row).toLowerCase().includes(needle);
  const shownInvoices = invoices.filter(
    (r) => match(r) && (!statusFilter || r.status === statusFilter),
  );
  const shownBills = bills.filter((r) => match(r) && (!statusFilter || r.status === statusFilter));
  const shownJournals = journals.filter(match);
  const shownPayments = payments.filter(
    (r) => match(r) && (!statusFilter || r.kind === statusFilter),
  );
  const shownAccounts = accounts.filter(match);
  const shownExtra = extraRows.filter(match);

  const counts: Record<TabId, number> = {
    invoices: shownInvoices.length,
    bills: shownBills.length,
    journals: shownJournals.length,
    payments: shownPayments.length,
    accounts: shownAccounts.length,
    budgets: tab === "budgets" ? shownExtra.length : 0,
    purchaseOrders: tab === "purchaseOrders" ? shownExtra.length : 0,
    inventory: tab === "inventory" ? shownExtra.length : 0,
    recurringInvoices: tab === "recurringInvoices" ? shownExtra.length : 0,
    dunning: tab === "dunning" ? shownExtra.length : 0,
    assets: tab === "assets" ? shownExtra.length : 0,
    loans: tab === "loans" ? shownExtra.length : 0,
    expenses: tab === "expenses" ? shownExtra.length : 0,
    paymentRuns: tab === "paymentRuns" ? shownExtra.length : 0,
    imports: tab === "imports" ? shownExtra.length : 0,
  };
  const createLabel =
    tab === "invoices"
      ? "New invoice"
      : tab === "bills"
        ? "New bill"
        : tab === "journals"
          ? "New journal"
          : tab === "accounts"
            ? "New account"
            : "";

  return (
    <div>
      <div className="rec-head">
        <div>
          <span className="eyebrow">Finance</span>
          <h1 style={{ marginTop: 0 }}>Accounting</h1>
          <p>
            Invoices, bills, journals, payments, and the chart of accounts. Pick a row to see
            details and act.
          </p>
        </div>
        <Link className="ghost btn-sm" href="/records">
          Records
        </Link>
      </div>

      <div className="acc-tabs" role="tablist" aria-label="Accounting sections">
        {TABS.map((t) => (
          <button
            key={t.id}
            type="button"
            role="tab"
            aria-selected={tab === t.id}
            className={`acc-tab${tab === t.id ? " on" : ""}`}
            onClick={() => setTab(t.id)}
          >
            {t.label}
          </button>
        ))}
      </div>

      {error ? (
        <div className="error" role="alert">
          {error}
        </div>
      ) : null}
      {msg ? <div className="ok">{msg}</div> : null}

      <div className="rec-bar">
        <label className="rec-search">
          <input
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder={`Search ${TABS.find((t) => t.id === tab)?.label.toLowerCase()}…`}
            aria-label="Search accounting"
          />
        </label>
        {(tab === "invoices" || tab === "bills" || tab === "accounts") && (
          <select
            aria-label="Filter"
            value={statusFilter}
            onChange={(e) => setStatusFilter(e.target.value)}
          >
            <option value="">
              {tab === "accounts" ? "All types" : tab === "bills" ? "All statuses" : "All statuses"}
            </option>
            {(tab === "invoices"
              ? ["draft", "sent", "partial", "paid", "overdue", "void"]
              : tab === "bills"
                ? ["draft", "approved", "posted", "partial", "paid", "void"]
                : ACCOUNT_TYPES
            ).map((s) => (
              <option key={s} value={s}>
                {s}
              </option>
            ))}
          </select>
        )}
        {tab === "payments" && (
          <select
            aria-label="Filter payments"
            value={statusFilter}
            onChange={(e) => setStatusFilter(e.target.value)}
          >
            <option value="">All payments</option>
            <option value="invoice_payment">Invoice payments</option>
            <option value="bill_payment">Bill payments</option>
            <option value="write_off">Write-offs</option>
          </select>
        )}
        <span className="spacer" />
        {createLabel ? (
          <button type="button" className="primary btn-sm" onClick={() => setShowCreate((v) => !v)}>
            {showCreate ? "Close" : createLabel}
          </button>
        ) : null}
        {tab === "recurringInvoices" && (
          <button
            type="button"
            className="primary btn-sm"
            onClick={async () => {
              setError("");
              setMsg("");
              try {
                await api.runDueRecurringInvoices();
                setMsg("Due recurring invoices processed.");
                await load();
              } catch (e: any) {
                setError(userActionFor(e));
              }
            }}
          >
            Run due
          </button>
        )}
        {tab === "dunning" && (
          <button
            type="button"
            className="primary btn-sm"
            onClick={async () => {
              setError("");
              setMsg("");
              try {
                const today = new Date().toISOString().slice(0, 10);
                const r = await api.runDunning(today, true);
                setMsg(`Dunning dry run: ${r.queued} queued, ${r.skipped} skipped.`);
              } catch (e: any) {
                setError(userActionFor(e));
              }
            }}
          >
            Run dunning (dry)
          </button>
        )}
        <button
          type="button"
          className="ghost btn-sm"
          onClick={() => void load()}
          disabled={loading}
        >
          {loading ? "Loading…" : "Refresh"}
        </button>
      </div>

      {showCreate && (
        <section className="card" style={{ marginBottom: 16 }}>
          {tab === "invoices" && (
            <>
              <h2 style={{ marginTop: 0 }}>New invoice</h2>
              <div className="row" style={{ flexWrap: "wrap", alignItems: "flex-end", gap: 10 }}>
                <label>
                  Number
                  <input
                    className="input"
                    value={invNumber}
                    onChange={(e) => setInvNumber(e.target.value)}
                    placeholder="INV-0001"
                  />
                </label>
                <label>
                  Customer
                  <input
                    className="input"
                    value={invCustomer}
                    onChange={(e) => setInvCustomer(e.target.value)}
                    placeholder="Customer name"
                  />
                </label>
                <label>
                  Email
                  <input
                    className="input"
                    type="email"
                    value={invEmail}
                    onChange={(e) => setInvEmail(e.target.value)}
                    placeholder="billing@example.com"
                  />
                </label>
                <label>
                  Issue date
                  <input
                    className="input"
                    type="date"
                    value={invIssue}
                    onChange={(e) => setInvIssue(e.target.value)}
                  />
                </label>
                <label>
                  Due date
                  <input
                    className="input"
                    type="date"
                    value={invDue}
                    onChange={(e) => setInvDue(e.target.value)}
                  />
                </label>
              </div>
              <div className="row" style={{ flexWrap: "wrap", alignItems: "flex-end", gap: 10 }}>
                <label>
                  Description
                  <input
                    className="input"
                    value={invDesc}
                    onChange={(e) => setInvDesc(e.target.value)}
                    placeholder="Service or goods"
                  />
                </label>
                <label>
                  Income account
                  <input
                    className="input"
                    value={invAccount}
                    onChange={(e) => setInvAccount(e.target.value)}
                    placeholder="4000"
                  />
                </label>
                <label>
                  Unit price
                  <MoneyInput value={invUnit} onChange={setInvUnit} placeholder="0.00" />
                </label>
                <label>
                  Tax
                  <MoneyInput value={invTax} onChange={setInvTax} placeholder="0.00" />
                </label>
                <label>
                  Memo
                  <input
                    className="input"
                    value={invMemo}
                    onChange={(e) => setInvMemo(e.target.value)}
                    placeholder="Optional note"
                  />
                </label>
              </div>
              <label style={{ display: "flex", gap: 6, alignItems: "center" }}>
                <input
                  type="checkbox"
                  checked={invSend}
                  onChange={(e) => setInvSend(e.target.checked)}
                />
                Send now (posts to the ledger)
              </label>
              <div style={{ marginTop: 12 }}>
                <button
                  type="button"
                  className="primary btn-sm"
                  disabled={busy !== ""}
                  onClick={() => void createInvoice()}
                >
                  Create invoice
                </button>
              </div>
            </>
          )}

          {tab === "bills" && (
            <>
              <h2 style={{ marginTop: 0 }}>New bill</h2>
              <div className="row" style={{ flexWrap: "wrap", alignItems: "flex-end", gap: 10 }}>
                <label>
                  Number
                  <input
                    className="input"
                    value={billNumber}
                    onChange={(e) => setBillNumber(e.target.value)}
                    placeholder="BILL-0001"
                  />
                </label>
                <label>
                  Vendor
                  <input
                    className="input"
                    value={billVendor}
                    onChange={(e) => setBillVendor(e.target.value)}
                    placeholder="Vendor name"
                  />
                </label>
                <label>
                  Issue date
                  <input
                    className="input"
                    type="date"
                    value={billIssue}
                    onChange={(e) => setBillIssue(e.target.value)}
                  />
                </label>
                <label>
                  Due date
                  <input
                    className="input"
                    type="date"
                    value={billDue}
                    onChange={(e) => setBillDue(e.target.value)}
                  />
                </label>
              </div>
              <div className="row" style={{ flexWrap: "wrap", alignItems: "flex-end", gap: 10 }}>
                <label>
                  Description
                  <input
                    className="input"
                    value={billDesc}
                    onChange={(e) => setBillDesc(e.target.value)}
                    placeholder="What the bill is for"
                  />
                </label>
                <label>
                  Expense account
                  <input
                    className="input"
                    value={billAccount}
                    onChange={(e) => setBillAccount(e.target.value)}
                    placeholder="6000"
                  />
                </label>
                <label>
                  Unit price
                  <MoneyInput value={billUnit} onChange={setBillUnit} placeholder="0.00" />
                </label>
                <label>
                  Tax
                  <MoneyInput value={billTax} onChange={setBillTax} placeholder="0.00" />
                </label>
                <label>
                  Memo
                  <input
                    className="input"
                    value={billMemo}
                    onChange={(e) => setBillMemo(e.target.value)}
                    placeholder="Optional note"
                  />
                </label>
              </div>
              <div style={{ marginTop: 12 }}>
                <button
                  type="button"
                  className="primary btn-sm"
                  disabled={busy !== ""}
                  onClick={() => void createBill()}
                >
                  Create bill
                </button>
              </div>
            </>
          )}

          {tab === "journals" && (
            <>
              <h2 style={{ marginTop: 0 }}>New journal</h2>
              <div className="row" style={{ flexWrap: "wrap", alignItems: "flex-end", gap: 10 }}>
                <label>
                  Date
                  <input
                    className="input"
                    type="date"
                    value={jDate}
                    onChange={(e) => setJDate(e.target.value)}
                  />
                </label>
                <label>
                  Memo
                  <input
                    className="input"
                    value={jMemo}
                    onChange={(e) => setJMemo(e.target.value)}
                    placeholder="What this journal records"
                  />
                </label>
                <label>
                  Debit account
                  <input
                    className="input"
                    value={jDebit}
                    onChange={(e) => setJDebit(e.target.value)}
                    placeholder="e.g. 6100"
                  />
                </label>
                <label>
                  Credit account
                  <input
                    className="input"
                    value={jCredit}
                    onChange={(e) => setJCredit(e.target.value)}
                    placeholder="e.g. 1010"
                  />
                </label>
                <label>
                  Amount
                  <MoneyInput value={jAmount} onChange={setJAmount} placeholder="0.00" />
                </label>
              </div>
              <div style={{ marginTop: 12 }}>
                <button
                  type="button"
                  className="primary btn-sm"
                  disabled={busy !== ""}
                  onClick={() => void createJournal()}
                >
                  Post journal
                </button>
              </div>
            </>
          )}

          {tab === "accounts" && (
            <>
              <h2 style={{ marginTop: 0 }}>New account</h2>
              <div className="row" style={{ flexWrap: "wrap", alignItems: "flex-end", gap: 10 }}>
                <label>
                  Code
                  <input
                    className="input"
                    value={accCode}
                    onChange={(e) => setAccCode(e.target.value)}
                    placeholder="e.g. 6500"
                  />
                </label>
                <label>
                  Name
                  <input
                    className="input"
                    value={accName}
                    onChange={(e) => setAccName(e.target.value)}
                    placeholder="Account name"
                  />
                </label>
                <label>
                  Type
                  <select value={accType} onChange={(e) => setAccType(e.target.value)}>
                    {ACCOUNT_TYPES.map((t) => (
                      <option key={t} value={t}>
                        {t}
                      </option>
                    ))}
                  </select>
                </label>
                <label>
                  Normal balance
                  <select value={accNormal} onChange={(e) => setAccNormal(e.target.value)}>
                    <option value="debit">debit</option>
                    <option value="credit">credit</option>
                  </select>
                </label>
              </div>
              <div style={{ marginTop: 12 }}>
                <button
                  type="button"
                  className="primary btn-sm"
                  disabled={busy !== ""}
                  onClick={() => void createAccount()}
                >
                  Create account
                </button>
              </div>
            </>
          )}
        </section>
      )}

      {detail && (
        <section className="card" style={{ marginBottom: 16 }}>
          <div
            style={{
              display: "flex",
              justifyContent: "space-between",
              alignItems: "start",
              gap: 12,
              flexWrap: "wrap",
            }}
          >
            <div>
              <span className="eyebrow">{detail.kind}</span>
              <h2 style={{ margin: "0 0 4px" }}>
                {detail.data?.number ?? "Document"}{" "}
                {detail.data?.counterparty ? `· ${detail.data.counterparty}` : ""}
              </h2>
              <p className="muted" style={{ margin: 0 }}>
                {detail.kind === "journal"
                  ? `Date ${detail.data?.date}`
                  : `Issued ${detail.data?.issue_date} · Due ${detail.data?.due_date}`}
              </p>
            </div>
            <div style={{ display: "flex", gap: 8, alignItems: "center", flexWrap: "wrap" }}>
              <Badge value={detail.data?.status} />
              {detail.kind === "invoice" && detail.data?.status !== "void" && (
                <button
                  type="button"
                  className="ghost btn-sm"
                  onClick={() => void voidInvoice()}
                  disabled={busy !== ""}
                >
                  Void
                </button>
              )}
              {detail.kind === "bill" && detail.data?.status === "draft" && (
                <button
                  type="button"
                  className="ghost btn-sm"
                  onClick={() => void approveBill()}
                  disabled={busy !== ""}
                >
                  Approve
                </button>
              )}
              {detail.kind === "bill" &&
                !detail.data?.journal_id &&
                detail.data?.status !== "void" && (
                  <button
                    type="button"
                    className="ghost btn-sm"
                    onClick={() => void postBill()}
                    disabled={busy !== ""}
                  >
                    Post
                  </button>
                )}
              {detail.kind === "journal" && detail.data?.status !== "reversed" && (
                <button
                  type="button"
                  className="ghost btn-sm"
                  onClick={() => void reverseJournal(detail.data)}
                  disabled={busy !== ""}
                >
                  Reverse
                </button>
              )}
              <button type="button" className="ghost btn-sm" onClick={() => setDetail(null)}>
                Close
              </button>
            </div>
          </div>

          {detail.kind !== "journal" && (
            <div style={{ display: "flex", gap: 16, flexWrap: "wrap", marginTop: 12 }}>
              <div>
                <span className="eyebrow">Total</span>
                {formatMoney(detail.data?.total_cents ?? 0, detail.data?.currency)}
              </div>
              <div>
                <span className="eyebrow">Paid</span>
                {formatMoney(detail.data?.paid_cents ?? 0, detail.data?.currency)}
              </div>
              <div>
                <span className="eyebrow">Remaining</span>
                {formatMoney(detail.data?.remaining_cents ?? 0, detail.data?.currency)}
              </div>
              {detail.data?.journal_id ? (
                <div>
                  <span className="eyebrow">Journal</span>
                  <span className="muted">{detail.data.journal_id.slice(0, 8)}…</span>
                </div>
              ) : null}
            </div>
          )}

          {Array.isArray(detail.data?.lines) && detail.data.lines.length > 0 && (
            <div className="table-wrap" style={{ marginTop: 12 }}>
              <table>
                <thead>
                  <tr>
                    {detail.kind === "journal" ? (
                      <>
                        <th>Account</th>
                        <th>Memo</th>
                        <th className="num">Debit</th>
                        <th className="num">Credit</th>
                      </>
                    ) : (
                      <>
                        <th>Description</th>
                        <th className="num">Qty</th>
                        <th className="num">Unit</th>
                        <th className="num">Tax</th>
                        <th>Account</th>
                      </>
                    )}
                  </tr>
                </thead>
                <tbody>
                  {detail.kind === "journal"
                    ? detail.data.lines.map((l: any, i: number) => (
                        <tr key={i}>
                          <td>{l.account_code || l.account || "—"}</td>
                          <td>{l.memo || "—"}</td>
                          <td className="num money">
                            {l.debit_cents ? formatMoney(l.debit_cents) : "—"}
                          </td>
                          <td className="num money">
                            {l.credit_cents ? formatMoney(l.credit_cents) : "—"}
                          </td>
                        </tr>
                      ))
                    : detail.data.lines.map((l: any, i: number) => (
                        <tr key={i}>
                          <td>{l.description || "—"}</td>
                          <td className="num">{l.quantity ?? "1"}</td>
                          <td className="num money">
                            {formatMoney(l.unit_cents ?? 0, detail.data?.currency)}
                          </td>
                          <td className="num money">
                            {formatMoney(l.tax_cents ?? 0, detail.data?.currency)}
                          </td>
                          <td>{l.account_code || "—"}</td>
                        </tr>
                      ))}
                </tbody>
              </table>
            </div>
          )}

          {(detail.kind === "invoice" || detail.kind === "bill") &&
            Number(detail.data?.remaining_cents ?? 0) > 0 &&
            detail.data?.status !== "void" && (
              <div style={{ marginTop: 14, borderTop: "1px solid var(--line)", paddingTop: 12 }}>
                <h3 style={{ marginTop: 0 }}>Record payment</h3>
                <div className="row" style={{ flexWrap: "wrap", alignItems: "flex-end", gap: 10 }}>
                  <label>
                    Amount
                    <MoneyInput
                      value={payAmount}
                      onChange={setPayAmount}
                      currency={detail.data?.currency}
                    />
                  </label>
                  <label>
                    Date
                    <input
                      className="input"
                      type="date"
                      value={payDate}
                      onChange={(e) => setPayDate(e.target.value)}
                    />
                  </label>
                  <label>
                    Method
                    <select value={payMethod} onChange={(e) => setPayMethod(e.target.value)}>
                      <option value="bank">Bank transfer</option>
                      <option value="cash">Cash</option>
                      <option value="cheque">Cheque</option>
                      <option value="card">Card</option>
                      <option value="mobile_money">Mobile money</option>
                    </select>
                  </label>
                  <label>
                    Bank account code
                    <input
                      className="input"
                      value={payBank}
                      onChange={(e) => setPayBank(e.target.value)}
                      placeholder="Default cash account"
                    />
                  </label>
                  <button
                    type="button"
                    className="primary btn-sm"
                    disabled={busy !== "" || payAmount <= 0}
                    onClick={() => void submitPayment(detail.kind as "invoice" | "bill")}
                  >
                    Record payment
                  </button>
                </div>
              </div>
            )}
        </section>
      )}

      <div className="rec-card card">
        {loading ? (
          <p className="muted" style={{ margin: 0 }}>
            Loading accounting…
          </p>
        ) : (
          <div className="table-wrap">
            {tab === "invoices" && (
              <table>
                <thead>
                  <tr>
                    <th>Number</th>
                    <th>Customer</th>
                    <th>Issued</th>
                    <th>Due</th>
                    <th>Status</th>
                    <th className="num">Total</th>
                    <th className="num">Remaining</th>
                  </tr>
                </thead>
                <tbody>
                  {shownInvoices.length === 0 ? (
                    <tr>
                      <td colSpan={7} className="muted">
                        No invoices found. Create one above or ask Flow.
                      </td>
                    </tr>
                  ) : (
                    shownInvoices.map((r) => (
                      <tr
                        key={r.id}
                        onClick={() => void openInvoice(r.id)}
                        style={{ cursor: "pointer" }}
                      >
                        <td>{r.number}</td>
                        <td>{r.counterparty || "—"}</td>
                        <td>{r.issue_date}</td>
                        <td>{r.due_date}</td>
                        <td>
                          <Badge value={r.status} />
                        </td>
                        <td className="num money">{formatMoney(r.total_cents, r.currency)}</td>
                        <td className="num money">{formatMoney(r.remaining_cents, r.currency)}</td>
                      </tr>
                    ))
                  )}
                </tbody>
              </table>
            )}

            {tab === "bills" && (
              <table>
                <thead>
                  <tr>
                    <th>Number</th>
                    <th>Vendor</th>
                    <th>Issued</th>
                    <th>Due</th>
                    <th>Status</th>
                    <th className="num">Total</th>
                    <th className="num">Remaining</th>
                  </tr>
                </thead>
                <tbody>
                  {shownBills.length === 0 ? (
                    <tr>
                      <td colSpan={7} className="muted">
                        No bills found. Create one above or ask Flow.
                      </td>
                    </tr>
                  ) : (
                    shownBills.map((r) => (
                      <tr
                        key={r.id}
                        onClick={() => void openBill(r.id)}
                        style={{ cursor: "pointer" }}
                      >
                        <td>{r.number}</td>
                        <td>{r.counterparty || "—"}</td>
                        <td>{r.issue_date}</td>
                        <td>{r.due_date}</td>
                        <td>
                          <Badge value={r.status} />
                        </td>
                        <td className="num money">{formatMoney(r.total_cents, r.currency)}</td>
                        <td className="num money">{formatMoney(r.remaining_cents, r.currency)}</td>
                      </tr>
                    ))
                  )}
                </tbody>
              </table>
            )}

            {tab === "journals" && (
              <table>
                <thead>
                  <tr>
                    <th>Number</th>
                    <th>Date</th>
                    <th>Memo</th>
                    <th>Status</th>
                    <th className="num">Debits</th>
                    <th className="num">Lines</th>
                  </tr>
                </thead>
                <tbody>
                  {shownJournals.length === 0 ? (
                    <tr>
                      <td colSpan={6} className="muted">
                        No journals yet.
                      </td>
                    </tr>
                  ) : (
                    shownJournals.map((j) => (
                      <tr
                        key={j.id}
                        onClick={() => setDetail({ kind: "journal", data: j })}
                        style={{ cursor: "pointer" }}
                      >
                        <td>{j.number}</td>
                        <td>{j.date}</td>
                        <td>{j.memo || "—"}</td>
                        <td>
                          <Badge value={j.status} />
                        </td>
                        <td className="num money">{formatMoney(j.total_debit_cents ?? 0)}</td>
                        <td className="num">{j.lines?.length ?? 0}</td>
                      </tr>
                    ))
                  )}
                </tbody>
              </table>
            )}

            {tab === "payments" && (
              <table>
                <thead>
                  <tr>
                    <th>Date</th>
                    <th>Kind</th>
                    <th>Document</th>
                    <th>Counterparty</th>
                    <th>Method</th>
                    <th className="num">Amount</th>
                  </tr>
                </thead>
                <tbody>
                  {shownPayments.length === 0 ? (
                    <tr>
                      <td colSpan={6} className="muted">
                        No payments recorded yet.
                      </td>
                    </tr>
                  ) : (
                    shownPayments.map((p) => (
                      <tr key={p.id}>
                        <td>{p.paid_date}</td>
                        <td>
                          <Badge value={p.kind} />
                        </td>
                        <td>{p.document_number || "—"}</td>
                        <td>{p.counterparty || "—"}</td>
                        <td>{p.method || "—"}</td>
                        <td className="num money">{formatMoney(p.amount_cents)}</td>
                      </tr>
                    ))
                  )}
                </tbody>
              </table>
            )}

            {tab === "accounts" && (
              <table>
                <thead>
                  <tr>
                    <th>Code</th>
                    <th>Name</th>
                    <th>Type</th>
                    <th>Normal</th>
                    <th>Active</th>
                  </tr>
                </thead>
                <tbody>
                  {shownAccounts
                    .filter((a) => !statusFilter || a.type === statusFilter)
                    .map((a) => (
                      <tr key={a.id}>
                        <td>{a.code}</td>
                        <td>{a.name}</td>
                        <td>
                          <Badge value={a.type} />
                        </td>
                        <td>{a.normal}</td>
                        <td>{a.active ? "Yes" : "No"}</td>
                      </tr>
                    ))}
                  {shownAccounts.filter((a) => !statusFilter || a.type === statusFilter).length ===
                    0 && (
                    <tr>
                      <td colSpan={5} className="muted">
                        No accounts found.
                      </td>
                    </tr>
                  )}
                </tbody>
              </table>
            )}

            {EXTRA_TABS[tab] && (
              <table>
                <thead>
                  <tr>
                    {EXTRA_TABS[tab]!.cols.map((c) => (
                      <th key={c.key} className={c.money ? "num" : undefined}>
                        {c.label}
                      </th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {shownExtra.length === 0 ? (
                    <tr>
                      <td colSpan={EXTRA_TABS[tab]!.cols.length} className="muted">
                        Nothing here yet.
                      </td>
                    </tr>
                  ) : (
                    shownExtra.map((r, i) => (
                      <tr key={String(r.id ?? i)}>
                        {EXTRA_TABS[tab]!.cols.map((c) => {
                          const v = r[c.key];
                          if (c.money)
                            return (
                              <td key={c.key} className="num money">
                                {typeof v === "number" ? formatMoney(v) : "—"}
                              </td>
                            );
                          if (c.badge)
                            return (
                              <td key={c.key}>
                                <Badge value={v} />
                              </td>
                            );
                          if (typeof v === "boolean")
                            return <td key={c.key}>{v ? "Yes" : "No"}</td>;
                          return (
                            <td key={c.key}>
                              {v === null || v === undefined || v === "" ? "—" : String(v)}
                            </td>
                          );
                        })}
                      </tr>
                    ))
                  )}
                </tbody>
              </table>
            )}
          </div>
        )}
      </div>

      <p className="rec-foot">
        Showing {counts[tab]} row{counts[tab] === 1 ? "" : "s"}. Person actions only: Flow never
        posts or pays on its own.
      </p>
    </div>
  );
}
