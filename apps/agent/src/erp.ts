import { config } from "./config.js";
import { ACTION_BY_ID, MODULES, type ErpAction } from "./catalog.js";
import { getCtx } from "./context.js";
import { makeTraceparent } from "./observability.js";

export type ErpResult = { ok: boolean; status: number; data: unknown; text: string };

export function searchActions(query: string, limit = 12): ErpAction[] {
  const q = query.toLowerCase().trim();
  if (!q) return [];
  const terms = q.split(/\s+/).filter(Boolean);
  const scored = ALL_SEARCHABLE.map((a) => {
    const hay =
      `${a.id} ${a.name} ${a.path} ${a.method} ${a.summary} ${a.description}`.toLowerCase();
    let score = 0;
    for (const t of terms) {
      if (hay.includes(t)) score += 2;
    }
    if (hay.includes(q)) score += 5;
    return { a, score };
  })
    .filter((s) => s.score > 0)
    .sort((x, y) => y.score - x.score);
  return scored.slice(0, limit).map((s) => s.a);
}

const ALL_SEARCHABLE = MODULES.flatMap((m) => m.actions);

export function loadModule(moduleId: string): {
  module: string;
  actions: ErpAction[];
  note: string;
} {
  const mod = MODULES.find((m) => m.id === moduleId);
  if (!mod)
    return {
      module: moduleId,
      actions: [],
      note: `Unknown module "${moduleId}". Known modules: ${MODULES.map((m) => m.id).join(", ")}.`,
    };
  return {
    module: mod.id,
    actions: mod.actions,
    note: `Loaded module ${mod.name}. You now see its ${mod.actions.length} actions. Call one with call_action using its id. Prefer reads first; writes ask the user or the safety judge depending on mode.`,
  };
}

function fillPath(path: string, params: Record<string, unknown>): string {
  return path.replace(/\{(\w+)\}/g, (_m, k) => {
    const v = params?.[k];
    if (v === undefined || v === null || v === "")
      throw new Error(
        `Missing required value "${k}" for ${path}. Read the target record first, then retry with a real id.`,
      );
    return encodeURIComponent(String(v));
  });
}

// Actions an agent must never run. A person does these in the web app.
// The API also enforces permissions, but ownership and organization deletion
// stay human-only even when the user has the right.
export function isBlockedAgentAction(method: string, path: string): boolean {
  const m = method.toUpperCase();
  const p = path.split("?")[0];
  if (p.startsWith("/v1/ownership/")) return true;
  if (p === "/v1/organizations" || p.startsWith("/v1/organizations/")) return true;
  if (m === "DELETE" && (p === "/v1/organization" || p.startsWith("/v1/organization/")))
    return true;
  if (p.startsWith("/v1/auth/") || p.startsWith("/v1/invite/")) return true;
  if (p === "/v1/invitations" || p.startsWith("/v1/invitations/")) return true;
  return false;
}

export async function callErpAction(
  actionId: string,
  args: Record<string, unknown>,
): Promise<ErpResult> {
  const action = ACTION_BY_ID.get(actionId);
  if (!action) {
    return {
      ok: false,
      status: 404,
      data: null,
      text: `Unknown action "${actionId}". Use search_actions or load_module first, then call by the exact id.`,
    };
  }
  if (isBlockedAgentAction(action.method, action.path)) {
    return {
      ok: false,
      status: 403,
      data: null,
      text: "The agent cannot do this action. Ownership transfer, organization deletion, account access, and organization switching are for a person in the web app. Tell the user to open Access or Organization settings.",
    };
  }
  const ctx = getCtx();
  const a = { ...((args ?? {}) as Record<string, unknown>) };
  const params: Record<string, unknown> = {};
  for (const p of action.params) {
    if (a[p] !== undefined) params[p] = a[p];
    delete a[p];
  }
  let filled: string;
  try {
    filled = fillPath(action.path, params);
  } catch (e: any) {
    return { ok: false, status: 400, data: null, text: String(e?.message ?? e) };
  }
  const isGet = action.method === "GET" || action.method === "HEAD";
  let url = `${config.apiUrl}${filled}`;
  let body: string | undefined;
  if (isGet) {
    const qs = new URLSearchParams();
    for (const [k, v] of Object.entries(a)) {
      if (v !== undefined && v !== null && v !== "") qs.set(k, String(v));
    }
    const s = qs.toString();
    if (s) url += `?${s}`;
  } else {
    body = JSON.stringify(a ?? {});
  }
  let res: Response;
  try {
    res = await fetch(url, {
      method: action.method,
      headers: {
        Authorization: `Bearer ${ctx.token}`,
        "Content-Type": "application/json",
        Accept: "application/json",
        Traceparent: makeTraceparent(ctx.traceId),
      },
      body,
      signal: AbortSignal.timeout(30000),
    });
  } catch {
    return {
      ok: false,
      status: 502,
      data: null,
      text: "The company server could not be reached. Try again.",
    };
  }
  const text = await res.text();
  let data: unknown = text;
  try {
    data = JSON.parse(text);
  } catch {
    /* keep text */
  }
  return { ok: res.ok, status: res.status, data, text };
}

export function plainActionLabel(
  actionId: string,
  args: Record<string, unknown>,
): { name: string; detail: string } {
  const action = ACTION_BY_ID.get(actionId);
  const name = action ? `${action.name} (${action.method} ${action.path})` : actionId;
  const bits: string[] = [];
  const interesting = [
    "amount_cents",
    "amount",
    "name",
    "title",
    "employee_id",
    "party_id",
    "invoice_id",
    "bill_id",
    "account_id",
    "period_id",
    "id",
    "status",
    "kind",
    "currency",
    "due_date",
    "date",
    "month",
    "quantity",
  ];
  for (const k of interesting) {
    const v = (args as any)?.[k];
    if (v !== undefined && v !== null && v !== "") {
      if (k.endsWith("_cents") && typeof v === "number")
        bits.push(`${k.replace("_cents", "")}: ${money(v)}`);
      else bits.push(`${k}: ${String(v).slice(0, 60)}`);
    }
  }
  const extra = Object.keys(args ?? {}).filter(
    (k) => !interesting.includes(k) && !action?.params.includes(k),
  );
  if (extra.length) bits.push(`${extra.length} more field(s)`);
  return { name, detail: bits.join(", ") };
}

function money(cents: number): string {
  const sign = cents < 0 ? "-" : "";
  const a = Math.abs(Math.round(cents));
  return `${sign}${Math.floor(a / 100)}.${String(a % 100).padStart(2, "0")}`;
}

export function describeAction(actionId: string, args: Record<string, unknown>): string {
  const action = ACTION_BY_ID.get(actionId);
  if (!action) return `Does "${actionId}".`;
  const parts = Object.entries(args ?? {})
    .slice(0, 12)
    .map(([k, v]) => {
      if (k.endsWith("_cents") && typeof v === "number")
        return `${k.replace(/_cents$/, "")} ${money(v)}`;
      if (typeof v === "string" && /^[0-9a-f-]{36}$/i.test(v)) return `${k} (a specific record)`;
      return `${k}: ${typeof v === "object" ? JSON.stringify(v).slice(0, 80) : String(v).slice(0, 80)}`;
    });
  return `${action.name} — ${action.method} ${action.path}${parts.length ? ` with ${parts.join(", ")}` : ""}. Risk: ${action.risk}.`;
}
