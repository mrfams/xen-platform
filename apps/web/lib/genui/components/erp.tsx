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

export function ToolStatusCard({ steps }: any) {
  return card(
    "Agent progress",
    <ul className="space-y-2">
      {(steps ?? []).map((s: any, i: number) => (
        <li key={i} className="flex items-center gap-3 text-sm">
          <span
            className={
              s.status === "done"
                ? "text-good"
                : s.status === "error"
                  ? "text-bad"
                  : "text-accent animate-pulse"
            }
          >
            {s.status === "done" ? "✓" : s.status === "error" ? "✗" : "●"}
          </span>
          <span className="text-text">{s.label}</span>
          {s.detail && <span className="text-xs text-muted ml-auto">{s.detail}</span>}
        </li>
      ))}
    </ul>,
  );
}

export function DiffView({ changes }: any) {
  return card(
    "Changes",
    <div className="space-y-2">
      {(changes ?? []).map((c: any, i: number) => (
        <div key={i} className="rounded-lg border border-line bg-surface-2 p-3 text-sm">
          <div className="font-medium text-text mb-1">{c.field}</div>
          <div className="flex items-center gap-2">
            <span className="text-bad line-through tabular-nums">{c.from}</span>
            <span className="text-muted">→</span>
            <span className="text-good font-medium tabular-nums">{c.to}</span>
          </div>
        </div>
      ))}
    </div>,
  );
}

export function ApprovalCard({
  title,
  description,
  changes,
  risk = "change",
  onApprove,
  onReject,
  onEdit,
}: any) {
  const riskVariant = risk === "destructive" ? "danger" : risk === "change" ? "warning" : "info";
  return (
    <div className="rounded-xl border border-line bg-surface p-5 shadow-sm space-y-3">
      <div className="flex items-center justify-between">
        <div className="font-semibold text-text">{title ?? "Approval needed"}</div>
        <StatusBadge status={riskVariant}>{risk}</StatusBadge>
      </div>
      {description && <p className="text-sm text-muted">{description}</p>}
      {changes && <DiffView changes={changes} />}
      <div className="flex gap-2 justify-end pt-2">
        <button
          type="button"
          className="px-3 py-1.5 text-sm rounded-lg border border-line bg-surface hover:bg-surface-2"
          onClick={onEdit}
        >
          Edit
        </button>
        <button
          type="button"
          className="px-3 py-1.5 text-sm rounded-lg border border-line bg-surface hover:bg-surface-2"
          onClick={onReject}
        >
          Reject
        </button>
        <button
          type="button"
          className="px-3 py-1.5 text-sm rounded-lg bg-accent text-white font-medium hover:opacity-90"
          onClick={onApprove}
        >
          Approve
        </button>
      </div>
    </div>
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
reg("ToolStatusCard", ToolStatusCard);
reg("DiffView", DiffView);
reg("ApprovalCard", ApprovalCard);
