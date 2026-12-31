"use client";
import * as React from "react";
import { useState } from "react";
import { registerComponent } from "../registry";
import { z } from "zod";
import { StatusBadge } from "./status-badge";

function card(title: string, children: React.ReactNode) {
  return (
    <div className="rounded-xl border border-line bg-surface p-5 shadow-sm">
      <div className="text-sm font-semibold text-text mb-3 tracking-tight">{title}</div>
      {children}
    </div>
  );
}
const money = (v: any) =>
  typeof v === "number"
    ? "$" +
      (v / 100).toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })
    : v;

export function InvoiceCard({ number, customer, total, status }: any) {
  return card(
    "Invoice",
    <div className="space-y-1">
      <div className="flex items-center justify-between">
        <span className="font-medium text-text">{number}</span>
        {status && (
          <StatusBadge
            status={status === "paid" ? "success" : status === "overdue" ? "danger" : "warning"}
          >
            {status}
          </StatusBadge>
        )}
      </div>
      <div className="text-sm text-muted">{customer}</div>
      <div className="text-base font-semibold text-text tabular-nums">{money(total)}</div>
    </div>,
  );
}
export function InvoiceTable({ rows }: any) {
  const cols = rows?.length ? Object.keys(rows[0]) : [];
  return card(
    "Invoices",
    <div className="overflow-x-auto">
      <table className="w-full text-sm">
        <thead className="bg-surface-2">
          <tr>
            {cols.map((c: string) => (
              <th key={c} className="px-3 py-2 text-left font-semibold text-muted">
                {c}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {(rows ?? []).map((r: any, i: number) => (
            <tr key={i} className="border-t border-line">
              {cols.map((c: string) => (
                <td key={c} className="px-3 py-2 tabular-nums">
                  {typeof r?.[c] === "number" && /amount|total|balance/i.test(c)
                    ? money(r[c])
                    : String(r?.[c] ?? "")}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>,
  );
}
export function ExpenseSummary({ total, count, items }: any) {
  const [open, setOpen] = useState(false);
  return card(
    "Expenses",
    <div className="space-y-3">
      <div className="flex items-center justify-between">
        <button
          type="button"
          className="text-sm text-muted hover:text-text transition"
          onClick={() => setOpen((o) => !o)}
        >
          {count ?? items?.length ?? 0} items {open ? "▲" : "▼"}
        </button>
        <div className="text-base font-semibold text-text tabular-nums">{money(total)}</div>
      </div>
      {open && (
        <ul className="space-y-2 border-t border-line pt-3">
          {(items ?? []).map((it: any, i: number) => (
            <li key={i} className="flex items-center justify-between text-sm">
              <span className="text-muted">{it.label ?? it.name}</span>
              <span className="text-text tabular-nums">{money(it.amount ?? it.value)}</span>
            </li>
          ))}
        </ul>
      )}
    </div>,
  );
}
export function FinancialStatement({ title, rows }: any) {
  return card(
    title ?? "Financial statement",
    <div className="overflow-x-auto">
      <table className="w-full text-sm">
        <tbody>
          {(rows ?? []).map((r: any, i: number) => (
            <tr key={i} className="border-t border-line first:border-0">
              <td className="px-3 py-2 text-muted">{r?.label ?? r?.name}</td>
              <td className="px-3 py-2 text-right tabular-nums font-medium text-text">
                {typeof r?.value === "number" ? money(r.value) : r?.value}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>,
  );
}
export function RevenueExpenseChart({ data }: any) {
  return card(
    "Revenue vs expense",
    <ul className="space-y-2 text-sm">
      {(data ?? []).map((d: any, i: number) => (
        <li key={i} className="flex items-center justify-between">
          <span className="text-muted">{d.label ?? d.name}</span>
          <span className="text-text tabular-nums">{money(d.value ?? d.amount)}</span>
        </li>
      ))}
    </ul>,
  );
}
export function CashFlowChart({ data }: any) {
  return card(
    "Cash flow",
    <ul className="space-y-2 text-sm">
      {(data ?? []).map((d: any, i: number) => (
        <li key={i} className="flex items-center justify-between">
          <span className="text-muted">{d.label ?? d.name}</span>
          <span className="text-text tabular-nums">{money(d.value ?? d.amount)}</span>
        </li>
      ))}
    </ul>,
  );
}
export function AccountBalanceCard({ account, balance }: any) {
  return card(
    "Account balance",
    <div className="flex items-center justify-between">
      <span className="font-medium text-text">{account}</span>
      <span className="text-base font-semibold text-text tabular-nums">{money(balance)}</span>
    </div>,
  );
}
export function TransactionTable({ rows }: any) {
  const cols = rows?.length ? Object.keys(rows[0]) : [];
  return card(
    "Transactions",
    <div className="overflow-x-auto">
      <table className="w-full text-sm">
        <thead className="bg-surface-2">
          <tr>
            {cols.map((c: string) => (
              <th key={c} className="px-3 py-2 text-left font-semibold text-muted">
                {c}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {(rows ?? []).map((r: any, i: number) => (
            <tr key={i} className="border-t border-line">
              {cols.map((c: string) => (
                <td key={c} className="px-3 py-2 tabular-nums">
                  {typeof r?.[c] === "number" && /amount|total|balance/i.test(c)
                    ? money(r[c])
                    : String(r?.[c] ?? "")}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>,
  );
}
export function ReconciliationInterface({ bankLines, matches }: any) {
  return card(
    "Reconciliation",
    <div className="space-y-2 text-sm">
      <div className="flex items-center justify-between">
        <span className="text-muted">Bank lines</span>
        <span className="text-text font-medium">{(bankLines ?? []).length}</span>
      </div>
      <div className="flex items-center justify-between">
        <span className="text-muted">Matches</span>
        <span className="text-text font-medium">{matches}</span>
      </div>
    </div>,
  );
}
export function FinancialReportSummary({ title, totals }: any) {
  return card(
    title ?? "Financial report",
    <div className="space-y-2">
      {Object.entries(totals ?? {}).map(([k, v]) => (
        <div key={k} className="flex items-center justify-between text-sm">
          <span className="text-muted">{k}</span>
          <span className="text-text tabular-nums font-medium">
            {typeof v === "number" ? money(v) : String(v)}
          </span>
        </div>
      ))}
    </div>,
  );
}

const reg = (type: string, comp: any) =>
  registerComponent({
    type,
    title: type,
    description: type,
    propsSchema: z.record(z.string(), z.any()),
    component: comp,
  });
const names = [
  "InvoiceCard",
  "InvoiceTable",
  "ExpenseSummary",
  "FinancialStatement",
  "RevenueExpenseChart",
  "CashFlowChart",
  "AccountBalanceCard",
  "TransactionTable",
  "ReconciliationInterface",
  "FinancialReportSummary",
];
const map: any = {
  InvoiceCard,
  InvoiceTable,
  ExpenseSummary,
  FinancialStatement,
  RevenueExpenseChart,
  CashFlowChart,
  AccountBalanceCard,
  TransactionTable,
  ReconciliationInterface,
  FinancialReportSummary,
};
names.forEach((t) =>
  reg(t, (props: any) => {
    const C = map[t];
    return <C {...props} />;
  }),
);
