import { money } from "./api";

export function moneyFmt(cents: number | null | undefined): string {
  if (typeof cents !== "number" || !Number.isFinite(cents)) return "—";
  return `$${money(cents)}`;
}

export function humanKey(s: string): string {
  const t = String(s || "")
    .replace(/_/g, " ")
    .trim();
  return t ? t.charAt(0).toUpperCase() + t.slice(1) : t;
}

const TITLES: Record<string, string> = {
  "payroll.draft_run": "Draft pay run",
  "payroll.calculate_run": "Calculate pay run",
  "payroll.post_run": "Post pay run",
  "payroll.approve_run": "Approve pay run",
  "invoice.create": "Create invoice",
  "invoice.send": "Send invoice",
  "invoice.void": "Void invoice",
  "bill.create": "Create bill",
  "bill.approve": "Approve bill",
  "bill.post": "Post bill",
  "payment.record": "Record payment",
  "journal.create": "Post journal",
  "employee.create": "Create employee",
  "memory.write": "Save memory",
  "memories.write": "Save memory",
  "expense.create": "Create expense claim",
  "expense.approve": "Approve expense claim",
  "expense.pay": "Pay expense claim",
  "po.create": "Create purchase order",
  "grn.create": "Record goods receipt",
  "bank.record": "Record bank line",
  "credit_note.create": "Create credit note",
  "asset.create": "Create asset",
};

export function prettyTool(key?: string): string {
  const k = String(key || "action");
  if (TITLES[k]) return TITLES[k];
  const parts = k.split(".");
  const last = humanKey(parts[parts.length - 1].replace(/_run$/, " run"));
  return parts.length > 1
    ? `${humanKey(parts[0])}: ${last.charAt(0).toLowerCase()}${last.slice(1)}`
    : last;
}

export function badgeClass(status?: string): string {
  const s = String(status || "").toLowerCase();
  if (
    [
      "approved",
      "posted",
      "paid",
      "sent",
      "active",
      "enabled",
      "completed",
      "done",
      "reconciled",
      "balanced",
      "ok",
    ].includes(s)
  )
    return "good";
  if (["pending", "draft", "open", "warning", "warn"].includes(s)) return "warn";
  if (["rejected", "failed", "error", "void", "voided", "disabled", "blocked"].includes(s))
    return "bad";
  return "";
}

export function riskClass(risk?: string): string {
  const r = String(risk || "").toLowerCase();
  if (r.includes("direct")) return "bad";
  if (r.includes("draft") || r.includes("write")) return "warn";
  return "good";
}

function fmtVal(k: string, v: any): string {
  if (v === null || v === undefined || v === "") return "—";
  if (typeof v === "boolean") return v ? "Yes" : "No";
  if (k.endsWith("_cents") && typeof v === "number") return moneyFmt(v);
  if (typeof v === "number") return v.toLocaleString();
  if (Array.isArray(v)) {
    if (!v.length) return "—";
    if (v.every((x) => x === null || typeof x !== "object"))
      return v.length <= 3 ? v.map((x) => String(x)).join(", ") : `${v.length} items`;
    return k === "lines" ? `${v.length} lines` : `${v.length} items`;
  }
  if (typeof v === "object") return "—";
  const s = String(v);
  if (/^[0-9a-f-]{24,}$/i.test(s) && s.length > 20) return s.slice(0, 8) + "…";
  return s.length > 90 ? s.slice(0, 90) + "…" : s;
}

export function PayloadFields({ payload }: { payload: any }) {
  if (!payload || typeof payload !== "object") return null;
  const rows = Object.entries(payload).filter(([, v]) => v !== null && v !== undefined && v !== "");
  if (!rows.length) return null;
  return (
    <div className="action-fields">
      {rows.slice(0, 6).map(([k, v]) => (
        <div key={k} className="f-row">
          <span className="f-k">{humanKey(k.replace(/_cents$/, "").replace(/_id$/, ""))}</span>
          <span className="f-v">{fmtVal(k, v)}</span>
        </div>
      ))}
    </div>
  );
}

export function ActionCard({
  a,
  busy,
  onDecide,
}: {
  a: any;
  busy?: boolean;
  onDecide?: (id: string, approve: boolean) => void;
}) {
  const id = a.action_id || a.id;
  const pending = String(a.status || "").toLowerCase() === "pending";
  return (
    <div className="action-card">
      <div className="row spread">
        <span className="action-title">{prettyTool(a.tool_key || a.tool)}</span>
        <span className="row" style={{ gap: 6 }}>
          {a.risk && <span className={`badge ${riskClass(a.risk)}`}>{a.risk}</span>}
          {a.status && <span className={`badge ${badgeClass(a.status)}`}>{a.status}</span>}
        </span>
      </div>
      <PayloadFields payload={a.payload} />
      {a.created_at && (
        <div className="muted" style={{ fontSize: 12 }}>
          {String(a.created_at).replace("T", " ").slice(0, 16)}
        </div>
      )}
      {pending && onDecide && id && (
        <div className="row">
          <button className="primary btn-sm" disabled={busy} onClick={() => onDecide(id, true)}>
            Approve
          </button>
          <button className="danger btn-sm" disabled={busy} onClick={() => onDecide(id, false)}>
            Reject
          </button>
        </div>
      )}
    </div>
  );
}
