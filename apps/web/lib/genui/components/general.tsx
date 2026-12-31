import * as React from "react";
import { useState } from "react";
import { registerComponent } from "../registry";
import { z } from "zod";
import { StatusBadge } from "./status-badge";
import { EmptyState } from "./empty-state";
import { ErrorState } from "./error-state";

export function Badge({ label, variant = "neutral" }: any) {
  return <StatusBadge status={variant}>{label}</StatusBadge>;
}
export function StatusIndicator({ status }: any) {
  return <span className="inline-block w-2.5 h-2.5 rounded-full bg-current" data-status={status} />;
}
export function Tabs({ tabs }: any) {
  const [active, setActive] = useState(0);
  return (
    <div>
      <div className="flex gap-1 border-b border-line mb-3">
        {tabs.map((t: any, i: number) => (
          <button
            key={i}
            className={`px-3 py-2 text-sm font-medium border-b-2 -mb-px transition ${i === active ? "border-accent text-accent" : "border-transparent text-muted hover:text-text"}`}
            onClick={() => setActive(i)}
          >
            {t.label}
          </button>
        ))}
      </div>
      <div>{tabs[active]?.children}</div>
    </div>
  );
}
export function Accordion({ items }: any) {
  return (
    <div className="flex flex-col gap-2">
      {(items ?? []).map((it: any, i: number) => (
        <details key={i} className="rounded-lg border border-line bg-surface p-3">
          <summary className="cursor-pointer font-medium text-text">{it.label}</summary>
          <div className="mt-2 text-sm text-muted">{it.children}</div>
        </details>
      ))}
    </div>
  );
}
export function Timeline({ items }: any) {
  return (
    <ul className="text-sm space-y-2 border-l-2 border-line pl-4">
      {(items ?? []).map((it: any, i: number) => (
        <li key={i} className="relative">
          <span className="absolute -left-[21px] top-1.5 w-2.5 h-2.5 rounded-full bg-accent" />
          <div className="font-medium text-text">{it.label ?? it.title}</div>
          {it.description && <div className="text-xs text-muted">{it.description}</div>}
        </li>
      ))}
    </ul>
  );
}
export function Progress({ value = 0, max = 100 }: any) {
  const pct = Math.min(100, (value / max) * 100);
  return (
    <div className="space-y-1">
      <div className="h-2 bg-surface-2 rounded-full overflow-hidden">
        <div
          className="h-full bg-accent rounded-full transition-all"
          style={{ width: `${pct}%` }}
        />
      </div>
      <div className="text-xs text-muted tabular-nums">
        {value} / {max}
      </div>
    </div>
  );
}
export function Carousel({ items }: any) {
  return (
    <div className="flex gap-3 overflow-x-auto pb-2">
      {(items ?? []).map((it: any, i: number) => (
        <div key={i} className="min-w-[200px] rounded-lg border border-line bg-surface p-3 text-sm">
          {it}
        </div>
      ))}
    </div>
  );
}
export function ActionMenu({ actions }: any) {
  return (
    <div className="flex gap-2 flex-wrap">
      {(actions ?? []).map((a: any, i: number) => (
        <button
          key={i}
          className="px-3 py-1.5 text-sm rounded-md border border-line bg-surface hover:bg-surface-2 transition"
        >
          {a.label ?? a.verb}
        </button>
      ))}
    </div>
  );
}
export function SearchableDropdown({ options, onSelect }: any) {
  const [q, setQ] = useState("");
  const filtered = (options ?? []).filter((o: any) =>
    (o.label ?? "").toLowerCase().includes(q.toLowerCase()),
  );
  return (
    <div className="space-y-2">
      <input
        className="border border-line-strong rounded-md px-3 py-2 text-sm bg-surface w-full focus:outline-none focus:ring-2 focus:ring-accent/30"
        placeholder="Search…"
        value={q}
        onChange={(e) => setQ(e.target.value)}
      />
      <div className="max-h-48 overflow-y-auto rounded-md border border-line">
        {filtered.map((o: any, i: number) => (
          <button
            key={i}
            className="block w-full text-left px-3 py-2 text-sm hover:bg-surface-2 border-b border-line last:border-0"
            onClick={() => onSelect?.(o)}
          >
            {o.label}
          </button>
        ))}
      </div>
    </div>
  );
}
export function Dialog({ title, children, open }: any) {
  if (open === false) return null;
  return (
    <div className="rounded-xl border border-line bg-surface p-5 shadow-md">
      <div className="font-semibold text-text mb-2">{title}</div>
      {children}
    </div>
  );
}
export function KeyValueList({ items }: any) {
  return (
    <dl className="divide-y divide-line">
      {(items ?? []).map((it: any, i: number) => (
        <div key={i} className="flex items-center justify-between py-2 text-sm">
          <dt className="text-muted">{it.label ?? it.key}</dt>
          <dd className="font-medium text-text">{it.value}</dd>
        </div>
      ))}
    </dl>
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
  "Badge",
  "StatusIndicator",
  "Tabs",
  "Accordion",
  "Timeline",
  "Progress",
  "Carousel",
  "ActionMenu",
  "SearchableDropdown",
  "Dialog",
  "KeyValueList",
  "EmptyState",
  "ErrorState",
];
const map: any = {
  Badge,
  StatusIndicator,
  Tabs,
  Accordion,
  Timeline,
  Progress,
  Carousel,
  ActionMenu,
  SearchableDropdown,
  Dialog,
  KeyValueList,
  EmptyState,
  ErrorState,
};
names.forEach((t) =>
  reg(t, (props: any) => {
    const C = map[t];
    return <C {...props} />;
  }),
);
