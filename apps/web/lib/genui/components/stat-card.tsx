"use client";
import * as React from "react";
import { cn } from "../../utils";
import { registerComponent } from "../registry";
import { z } from "zod";

export function StatCard({
  label,
  value,
  delta,
  trend,
  status,
}: {
  label: string;
  value: string | number;
  delta?: string;
  trend?: "up" | "down" | "flat";
  status?: "success" | "warning" | "danger" | "info" | "neutral";
}) {
  const color =
    status === "danger"
      ? "text-bad"
      : status === "warning"
        ? "text-warn"
        : status === "success"
          ? "text-good"
          : "text-text";
  return (
    <div className="rounded-xl border border-line bg-surface p-5 shadow-sm hover:shadow-md transition-shadow">
      <div className="text-xs font-semibold text-muted uppercase tracking-wide">{label}</div>
      <div className={cn("text-2xl font-semibold mt-2 tabular-nums", color)}>{value}</div>
      {delta && (
        <div className="text-xs text-muted mt-2 flex items-center gap-1">
          {trend === "up" ? "▲" : trend === "down" ? "▼" : "•"} {delta}
        </div>
      )}
    </div>
  );
}

export function StatCardGroup({ items }: { items: any[] }) {
  return (
    <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3">
      {items.map((it, i) => (
        <StatCard key={i} {...it} />
      ))}
    </div>
  );
}

registerComponent({
  type: "StatCard",
  title: "Stat card",
  description: "Single metric",
  propsSchema: z.object({
    label: z.string(),
    value: z.union([z.string(), z.number()]),
    delta: z.string().optional(),
    trend: z.string().optional(),
    status: z.string().optional(),
  }),
  component: StatCard,
});
registerComponent({
  type: "StatCardGroup",
  title: "Stat card group",
  description: "Grid of stat cards",
  propsSchema: z.object({ items: z.array(z.any()) }),
  component: StatCardGroup,
});
