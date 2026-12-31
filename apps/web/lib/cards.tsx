"use client";

// Chat cards: the agent prepares, the person approves, and every
// number comes from the server (tool results, stored records).
// Nothing here computes money from model text.

import { useState } from "react";
import { badgeClass, moneyFmt, prettyTool } from "./ui";
import { IconCheck, IconList, IconPaperclip } from "./icons";

type Row = Record<string, any>;

function isObj(v: any): v is Record<string, any> {
  return typeof v === "object" && v !== null && !Array.isArray(v);
}

function parseToolResult(raw: any): any {
  if (typeof raw !== "string") return raw ?? null;
  const s = raw.trim();
  if (!s.startsWith("{") && !s.startsWith("[")) return null;
  try {
    return JSON.parse(s);
  } catch {
    return null;
  }
}

const TEXT_COLS = [
  "name",
  "description",
  "label",
  "number",
  "customer",
  "vendor",
  "status",
  "date",
  "memo",
  "code",
  "account_code",
  "employee",
  "title",
];
const MONEY_COLS = [
  "total_cents",
  "net_cents",
  "gross_cents",
  "amount_cents",
  "balance_cents",
  "remaining_cents",
  "paid_cents",
  "debit_cents",
  "credit_cents",
  "tax_cents",
  "cost_cents",
  "revenue_cents",
  "expense_cents",
];

function colsOf(rows: Row[]): { keys: string[]; money: Set<string> } {
  const pick = rows.slice(0, 8);
  const text = TEXT_COLS.filter((k) => pick.some((r) => typeof r[k] === "string" && r[k] !== ""));
  const money = MONEY_COLS.filter((k) => pick.some((r) => typeof r[k] === "number"));
  const keys = [...text, ...money];
  return {
    keys: keys.length ? keys : Object.keys(pick[0] ?? {}).slice(0, 4),
    money: new Set(money),
  };
}

export function TableCard({ title, rows }: { title: string; rows: Row[] }) {
  const { keys, money } = colsOf(rows);
  const shown = rows.slice(0, 12);
  return (
    <div className="chat-card">
      <div className="chat-card-head">
        <span className="chat-card-icon">
          <IconList width={16} height={16} />
        </span>
        <b>{title}</b>
        <span className="badge">{rows.length} rows</span>
      </div>
      <div className="table-wrap">
        <table>
          <thead>
            <tr>
              {keys.map((k) => (
                <th key={k} className={money.has(k) ? "num" : undefined}>
                  {k.replace(/_cents$/, "").replace(/_/g, " ")}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {shown.map((r, i) => (
              <tr key={i}>
                {keys.map((k) => {
                  const v = r[k];
                  if (money.has(k) && typeof v === "number")
                    return (
                      <td key={k} className="num">
                        {moneyFmt(v)}
                      </td>
                    );
                  if (k === "status" && typeof v === "string")
                    return (
                      <td key={k}>
                        <span className={`badge ${badgeClass(v)}`}>{v}</span>
                      </td>
                    );
                  return (
                    <td key={k}>{v === null || v === undefined || v === "" ? "—" : String(v)}</td>
                  );
                })}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {rows.length > shown.length && (
        <p className="muted chat-card-foot">
          Showing first {shown.length} of {rows.length}. Ask Flow for the full list in Books.
        </p>
      )}
    </div>
  );
}

export function KpiCard({
  title,
  items,
}: {
  title: string;
  items: { label: string; cents?: number; text?: string }[];
}) {
  return (
    <div className="chat-card">
      <div className="chat-card-head">
        <span className="chat-card-icon">
          <IconCheck width={16} height={16} />
        </span>
        <b>{title}</b>
      </div>
      <div className="stat-grid" style={{ marginTop: 4 }}>
        {items.map((it, i) => (
          <div key={i} className="stat">
            <div className="stat-k">{it.label}</div>
            <div className="stat-v">
              {typeof it.cents === "number" ? moneyFmt(it.cents) : (it.text ?? "—")}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}

export function PlanCard({ steps }: { steps: string[] }) {
  return (
    <div className="chat-card plan-card">
      <div className="chat-card-head">
        <span className="chat-card-icon">
          <IconList width={16} height={16} />
        </span>
        <b>Plan</b>
        <span className="badge warn">Nothing has changed yet</span>
      </div>
      <ol className="plan-list">
        {steps.map((s, i) => (
          <li key={i}>{s}</li>
        ))}
      </ol>
      <p className="muted chat-card-foot">Tell Flow to go ahead, or change the plan in words.</p>
    </div>
  );
}

export function DocCard({ title, body }: { title: string; body: string }) {
  const [open, setOpen] = useState(false);
  return (
    <div className="chat-card">
      <div className="chat-card-head">
        <span className="chat-card-icon">
          <IconPaperclip width={16} height={16} />
        </span>
        <b>{title}</b>
        <button
          className="ghost btn-sm"
          type="button"
          onClick={() => setOpen((o) => !o)}
          aria-expanded={open}
        >
          {open ? "Hide" : "Show"}
        </button>
        <button
          className="ghost btn-sm"
          type="button"
          onClick={() => {
            try {
              navigator.clipboard?.writeText(body);
            } catch {}
          }}
        >
          Copy
        </button>
      </div>
      {open && <pre className="doc-preview">{body}</pre>}
    </div>
  );
}

export function ExceptionCard({ title, detail }: { title: string; detail: string }) {
  return (
    <div className="chat-card exception-card">
      <div className="chat-card-head">
        <span className="chat-card-icon warn">
          <IconList width={16} height={16} />
        </span>
        <b>{title}</b>
        <span className="badge warn">Needs attention</span>
      </div>
      <p className="muted" style={{ margin: "4px 0 0" }}>
        {detail}
      </p>
    </div>
  );
}

function num(v: any): number | undefined {
  return typeof v === "number" && Number.isFinite(v) ? v : undefined;
}

function rowsFrom(v: any): Row[] | null {
  if (Array.isArray(v) && v.length && v.every((x) => isObj(x))) return v as Row[];
  if (isObj(v)) {
    for (const k of ["items", "rows", "lines", "data", "results"]) {
      if (Array.isArray(v[k]) && v[k].length && v[k].every((x: any) => isObj(x)))
        return v[k] as Row[];
    }
  }
  return null;
}

function kpiItems(v: Row): { label: string; cents?: number; text?: string }[] {
  const out: { label: string; cents?: number; text?: string }[] = [];
  const pairs: [string, string][] = [
    ["total_cents", "Total"],
    ["net_cents", "Net"],
    ["gross_cents", "Gross"],
    ["revenue_cents", "Revenue"],
    ["expense_cents", "Expenses"],
    ["amount_cents", "Amount"],
    ["balance_cents", "Balance"],
    ["remaining_cents", "Remaining"],
    ["total_debit_cents", "Debits"],
    ["total_credit_cents", "Credits"],
    ["operating_cents", "Operating"],
    ["investing_cents", "Investing"],
    ["financing_cents", "Financing"],
  ];
  for (const [k, label] of pairs) {
    const c = num(v[k]);
    if (c !== undefined) out.push({ label, cents: c });
  }
  if (typeof v.balanced === "boolean")
    out.push({ label: "Balanced", text: v.balanced ? "Yes" : "Check" });
  if (typeof v.status === "string") out.push({ label: "Status", text: v.status });
  if (typeof v.number === "string") out.push({ label: "Number", text: v.number });
  return out.slice(0, 4);
}

// One tool call in the transcript. `result` is the tool's own JSON
// (full, from the tool event) or the stored truncated text for old
// messages. Truncated text never becomes a card with empty cells:
// it shows a plain line instead.
export function ToolCard({ name, result, live }: { name: string; result?: any; live?: boolean }) {
  const parsed = parseToolResult(result);

  if (parsed && typeof parsed === "object") {
    const rows = rowsFrom(parsed);
    const kpis = isObj(parsed) && !Array.isArray(parsed) ? kpiItems(parsed) : [];
    if (rows && rows.length <= 200) return <TableCard title={prettyTool(name)} rows={rows} />;
    if (kpis.length) return <KpiCard title={prettyTool(name)} items={kpis} />;
    if (isObj(parsed) && typeof parsed.content === "string")
      return <DocCard title={prettyTool(name)} body={parsed.content} />;
  }

  const rawText = typeof result === "string" ? result : result ? JSON.stringify(result) : "";
  const truncated = rawText.length >= 490;
  return (
    <div className="tool-line">
      <span className="tool-line-name">{prettyTool(name)}</span>
      {rawText ? (
        <span className="muted tool-line-text">
          {rawText.slice(0, 160)}
          {rawText.length > 160 ? "…" : ""}
        </span>
      ) : null}
      {live && <span className="badge accent">running</span>}
      {truncated && (
        <span className="muted">Long result was cut off here. The full record is in Books.</span>
      )}
    </div>
  );
}

export function PlanFromText(body: string): string[] | null {
  if (!body) return null;
  const lines = body
    .split(/\r?\n/)
    .map((l) => l.trim())
    .filter(Boolean);
  const numbered = lines.filter((l) => /^\d+[.)]\s+/.test(l) || /^[-*]\s+/.test(l));
  if (numbered.length >= 2 && numbered.length <= 12) {
    return numbered.map((l) => l.replace(/^\d+[.)]\s+/, "").replace(/^[-*]\s+/, ""));
  }
  return null;
}
