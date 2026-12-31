"use client";
import * as React from "react";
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

export function PayrollSummary({ gross, tax, deductions, net, employerCost }: any) {
  const rows = [
    { label: "Gross pay", value: money(gross), bold: false },
    { label: "Tax withheld", value: money(tax), bold: false },
    { label: "Deductions", value: money(deductions), bold: false },
    { label: "Net pay", value: money(net), bold: true },
    { label: "Employer cost", value: money(employerCost), bold: false },
  ];
  return card(
    "Payroll summary",
    <div className="space-y-2">
      {rows.map((r) => (
        <div key={r.label} className="flex items-center justify-between text-sm">
          <span className={r.bold ? "font-medium text-text" : "text-muted"}>{r.label}</span>
          <span
            className={r.bold ? "font-semibold text-text tabular-nums" : "text-text tabular-nums"}
          >
            {r.value}
          </span>
        </div>
      ))}
    </div>,
  );
}
export function SalaryBreakdown({ items }: any) {
  return card(
    "Salary breakdown",
    <ul className="space-y-2">
      {(items ?? []).map((i: any, k: number) => (
        <li key={k} className="flex items-center justify-between text-sm">
          <span className="text-muted">{i.label}</span>
          <span className="text-text tabular-nums font-medium">{money(i.amount)}</span>
        </li>
      ))}
    </ul>,
  );
}
export function PayrollTable({ rows }: any) {
  const cols = rows?.length ? Object.keys(rows[0]) : [];
  return card(
    "Payroll table",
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
                  {typeof r?.[c] === "number" && /cents|amount|cost|pay/i.test(c)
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
export function PayslipCard({ employee, net, downloadUrl }: any) {
  return card(
    "Payslip",
    <div className="flex items-center justify-between gap-3">
      <div>
        <div className="font-medium text-text">{employee}</div>
        <div className="text-sm text-muted mt-1">
          Net pay <span className="font-semibold text-text tabular-nums">{money(net)}</span>
        </div>
      </div>
      {downloadUrl && (
        <a className="text-sm font-medium text-accent hover:underline" href={downloadUrl}>
          Download
        </a>
      )}
    </div>,
  );
}
export function TaxDeductionBreakdown({ items }: any) {
  return card(
    "Tax & deductions",
    <ul className="space-y-2">
      {(items ?? []).map((i: any, k: number) => (
        <li key={k} className="flex items-center justify-between text-sm">
          <span className="text-muted">{i.label}</span>
          <span className="text-text tabular-nums">{money(i.amount)}</span>
        </li>
      ))}
    </ul>,
  );
}
export function PayrollApprovalCard({ runTotals, anomalies }: any) {
  return card(
    "Payroll approval",
    <div className="space-y-3">
      <div className="grid grid-cols-2 gap-2 text-sm">
        {Object.entries(runTotals ?? {}).map(([k, v]) => (
          <div key={k} className="rounded-md bg-surface-2 p-2">
            <div className="text-xs text-muted">{k}</div>
            <div className="font-medium text-text tabular-nums">
              {typeof v === "number" ? money(v) : String(v)}
            </div>
          </div>
        ))}
      </div>
      {anomalies && (
        <div className="text-xs text-warn bg-warn-bg border border-warn/30 rounded-md p-2">
          {anomalies}
        </div>
      )}
    </div>,
  );
}
export function PayrollPeriodSummary({ period, total }: any) {
  return card(
    "Payroll period",
    <div className="flex items-center justify-between">
      <span className="text-sm text-muted">{period}</span>
      <span className="text-base font-semibold text-text tabular-nums">{money(total)}</span>
    </div>,
  );
}
export function PaymentBatchStatus({ status, counts, totals }: any) {
  return card(
    "Payment batch",
    <div className="space-y-2 text-sm">
      <div className="flex items-center gap-2">
        <span className="text-muted">Status</span>
        <StatusBadge
          status={status === "paid" ? "success" : status === "failed" ? "danger" : "warning"}
        >
          {status}
        </StatusBadge>
      </div>
      <div className="text-muted">
        Counts: <span className="text-text">{counts}</span>
      </div>
      <div className="text-muted">
        Totals:{" "}
        <span className="text-text tabular-nums">
          {typeof totals === "number" ? money(totals) : totals}
        </span>
      </div>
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
[
  "PayrollSummary",
  "SalaryBreakdown",
  "PayrollTable",
  "PayslipCard",
  "TaxDeductionBreakdown",
  "PayrollApprovalCard",
  "PayrollPeriodSummary",
  "PaymentBatchStatus",
].forEach((t) =>
  reg(t, (props: any) => {
    const map: any = {
      PayrollSummary,
      SalaryBreakdown,
      PayrollTable,
      PayslipCard,
      TaxDeductionBreakdown,
      PayrollApprovalCard,
      PayrollPeriodSummary,
      PaymentBatchStatus,
    };
    const C = map[t];
    return <C {...props} />;
  }),
);
