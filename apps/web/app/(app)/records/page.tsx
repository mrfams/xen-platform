"use client";

// Records: one read-only place to search everything Flow keeps.
// Export for your accountant. Nothing here changes a record.

import { useCallback, useEffect, useMemo, useState } from "react";
import Link from "next/link";
import { api, userActionFor } from "../../../lib/api";
import { badgeClass, moneyFmt } from "../../../lib/ui";
import { minorToPlain } from "../../../lib/money";
import { IconSearch } from "../../../lib/icons";

type TabId = "people" | "invoices" | "bills" | "payruns" | "journals";
type Row = Record<string, any>;
type Col = {
  label: string;
  money?: boolean;
  badge?: boolean;
  get: (r: Row) => any;
  link?: (r: Row) => string;
};

const TABS: { id: TabId; label: string; load: () => Promise<Row[]> }[] = [
  {
    id: "people",
    label: "People",
    load: async () => ((await api.employees("")) as any).items ?? [],
  },
  { id: "invoices", label: "Invoices", load: () => api.invoices() as Promise<Row[]> },
  { id: "bills", label: "Bills", load: () => api.bills() as Promise<Row[]> },
  { id: "payruns", label: "Pay runs", load: () => api.payRuns() as Promise<Row[]> },
  { id: "journals", label: "Journals", load: () => api.journals() as Promise<Row[]> },
];

function pick(r: Row, keys: string[]): any {
  for (const k of keys) {
    const v = r?.[k];
    if (v !== undefined && v !== null && v !== "") return v;
  }
  return "";
}

function personName(r: Row): string {
  return String(
    pick(r, ["name", "full_name", "display_name"]) ||
      `${r?.first_name ?? ""} ${r?.last_name ?? ""}`.trim() ||
      "—",
  );
}

const COLS: Record<TabId, Col[]> = {
  people: [
    { label: "Name", get: personName, link: (r) => (r.id ? `/employees/${r.id}` : "") },
    { label: "Email", get: (r) => pick(r, ["email", "work_email"]) || "—" },
    { label: "Job title", get: (r) => pick(r, ["job_title", "title", "position"]) || "—" },
    { label: "Status", get: (r) => pick(r, ["status", "employment_status"]) || "—", badge: true },
    {
      label: "Pay",
      get: (r) => r?.terms?.[0]?.amount_cents ?? r?.terms?.amount_cents,
      money: true,
    },
  ],
  invoices: [
    { label: "Number", get: (r) => pick(r, ["number", "invoice_number"]) || "—" },
    {
      label: "Customer",
      get: (r) =>
        pick(r, ["customer_name", "counterparty", "customer", "party_name", "buyer_name"]) || "—",
    },
    { label: "Status", get: (r) => pick(r, ["status"]) || "—", badge: true },
    { label: "Total", get: (r) => pick(r, ["total_cents", "amount_cents"]), money: true },
    { label: "Left", get: (r) => pick(r, ["remaining_cents", "total_cents"]), money: true },
    { label: "Due", get: (r) => String(pick(r, ["due_date", "date"]) || "—").slice(0, 10) },
  ],
  bills: [
    { label: "Number", get: (r) => pick(r, ["number", "bill_number"]) || "—" },
    {
      label: "Vendor",
      get: (r) => pick(r, ["counterparty", "vendor_name", "vendor", "party_name"]) || "—",
    },
    { label: "Status", get: (r) => pick(r, ["status"]) || "—", badge: true },
    { label: "Total", get: (r) => pick(r, ["total_cents", "amount_cents", "total"]), money: true },
    {
      label: "Due",
      get: (r) => String(pick(r, ["due_date", "issue_date", "date"]) || "—").slice(0, 10),
    },
  ],
  payruns: [
    { label: "Pay run", get: (r) => pick(r, ["number", "name", "id"]) || "—" },
    {
      label: "Period",
      get: (r) =>
        r.period ||
        (r.period_start
          ? `${String(r.period_start).slice(0, 10)} → ${String(r.period_end ?? "").slice(0, 10)}`
          : "—"),
    },
    { label: "Status", get: (r) => pick(r, ["status"]) || "—", badge: true },
    {
      label: "Total",
      get: (r) => pick(r, ["total_cents", "total_gross_cents", "gross_cents", "net_cents"]),
      money: true,
    },
  ],
  journals: [
    { label: "Number", get: (r) => pick(r, ["number", "journal_number", "reference"]) || "—" },
    {
      label: "Date",
      get: (r) =>
        String(pick(r, ["date", "journal_date", "posted_at", "entry_date"]) || "—").slice(0, 10),
    },
    { label: "Memo", get: (r) => pick(r, ["memo", "description", "narration"]) || "—" },
    { label: "Status", get: (r) => pick(r, ["status"]) || "—", badge: true },
  ],
};

export default function RecordsPage() {
  const [tab, setTab] = useState<TabId>("people");
  const [rows, setRows] = useState<Row[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [q, setQ] = useState("");

  const load = useCallback(async (id: TabId) => {
    setLoading(true);
    setError("");
    try {
      const t = TABS.find((x) => x.id === id);
      if (!t) return;
      const data = await t.load();
      setRows(Array.isArray(data) ? data : []);
    } catch (e: any) {
      setRows([]);
      setError(userActionFor(e));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load(tab);
  }, [tab, load]);

  const cols = COLS[tab];
  const shown = useMemo(() => {
    const needle = q.trim().toLowerCase();
    if (!needle) return rows;
    return rows.filter(
      (r) =>
        cols.some((c) =>
          String(c.get(r) ?? "")
            .toLowerCase()
            .includes(needle),
        ) || JSON.stringify(r).toLowerCase().includes(needle),
    );
  }, [rows, q, cols]);

  function exportCsv() {
    const head = cols.map((c) => c.label);
    const lines = [
      head,
      ...shown.map((r) =>
        cols.map((c) => {
          const v = c.get(r);
          return c.money && typeof v === "number" ? minorToPlain(v, r?.currency) : String(v ?? "");
        }),
      ),
    ];
    const csv = lines
      .map((l) => l.map((cell) => `"${String(cell).replace(/"/g, '""')}"`).join(","))
      .join("\r\n");
    const blob = new Blob(["\ufeff" + csv], { type: "text/csv;charset=utf-8" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `flow-${tab}.csv`;
    document.body.appendChild(a);
    a.click();
    a.remove();
    URL.revokeObjectURL(url);
  }

  const tabLabel = TABS.find((t) => t.id === tab)?.label.toLowerCase() ?? "records";

  return (
    <div>
      <div className="rec-head">
        <div>
          <span className="eyebrow">Read-only</span>
          <h1>Records</h1>
          <p>
            Everything Flow keeps, in one place. Search, look things up, and export for your
            accountant. This page never changes a record.
          </p>
        </div>
        <Link className="ghost btn-sm" href="/settings/import">
          Import or export
        </Link>
      </div>

      <div className="rec-tabs" role="tablist" aria-label="Record kinds">
        {TABS.map((t) => (
          <button
            key={t.id}
            type="button"
            role="tab"
            aria-selected={tab === t.id}
            className={`rec-tab${tab === t.id ? " on" : ""}`}
            onClick={() => {
              setTab(t.id);
              setQ("");
            }}
          >
            {t.label}
          </button>
        ))}
      </div>

      <div className="rec-bar">
        <label className="rec-search">
          <IconSearch width={15} height={15} />
          <input
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder={`Search ${tabLabel}…`}
            aria-label="Search records"
          />
        </label>
        <span className="spacer" />
        <button type="button" className="ghost btn-sm" onClick={exportCsv} disabled={!shown.length}>
          Export CSV
        </button>
        <button
          type="button"
          className="ghost btn-sm"
          onClick={() => void load(tab)}
          disabled={loading}
        >
          {loading ? "Loading…" : "Refresh"}
        </button>
      </div>

      {error && (
        <div className="error" role="alert">
          {error}
        </div>
      )}

      <div className="rec-card">
        {loading ? (
          <div className="rec-empty">Loading records…</div>
        ) : shown.length === 0 ? (
          <div className="rec-empty">
            <b>{rows.length === 0 ? "Nothing here yet" : "No matches"}</b>
            {rows.length === 0
              ? "Records appear here when Flow saves them. Try another tab."
              : "Try fewer words."}
          </div>
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  {cols.map((c) => (
                    <th key={c.label} className={c.money ? "num" : undefined}>
                      {c.label}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {shown.map((r, i) => (
                  <tr key={String(r.id ?? i)}>
                    {cols.map((c) => {
                      const v = c.get(r);
                      if (c.money)
                        return (
                          <td key={c.label} className="num money">
                            {typeof v === "number" ? moneyFmt(v) : "—"}
                          </td>
                        );
                      if (c.badge)
                        return (
                          <td key={c.label}>
                            {v ? (
                              <span className={`badge ${badgeClass(String(v))}`}>{String(v)}</span>
                            ) : (
                              "—"
                            )}
                          </td>
                        );
                      const href = c.link?.(r);
                      if (href && v)
                        return (
                          <td key={c.label}>
                            <Link href={href}>{String(v)}</Link>
                          </td>
                        );
                      return <td key={c.label}>{String(v || "—")}</td>;
                    })}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      <p className="rec-foot">
        Showing {shown.length} of {rows.length}. Read-only. To change a record, ask Flow in chat or
        open Home.
      </p>
    </div>
  );
}
