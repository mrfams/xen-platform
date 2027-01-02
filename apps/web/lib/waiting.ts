import { agentApi, api, type AgentChat, type AgentPending } from "./api";
import { moneyFmt, humanKey } from "./ui";

// One list of what waits for a person. Home, the Waiting page, the sidebar
// count, and the detail view all read from here so they always agree.

export type WaitingKind = "bill" | "billpost" | "approval" | "alert";

export type WaitingBill = {
  id: string;
  number?: string;
  counterparty?: string;
  vendor_name?: string;
  status?: string;
  issue_date?: string;
  due_date?: string;
  currency?: string;
  subtotal_cents?: number;
  tax_cents?: number;
  total_cents?: number;
  total?: number;
  paid_cents?: number;
  remaining_cents?: number;
  journal_id?: string;
  lines?: any[];
};

export type WaitingItem = {
  key: string;
  kind: WaitingKind;
  title: string;
  desc: string;
  when?: string;
  bill?: WaitingBill;
  alertId?: string;
  chatId?: string;
  pending?: AgentPending;
};

type Alert = {
  id: string;
  kind?: string;
  message?: string;
  ref_id?: string;
  acknowledged?: boolean;
  created_at?: string;
};

export const WAITING_EVENT = "xeem-waiting-changed";

export function notifyWaitingChanged() {
  if (typeof window !== "undefined") window.dispatchEvent(new CustomEvent(WAITING_EVENT));
}

export function waitingKey(kind: WaitingKind, id: string): string {
  return `${kind}-${id}`;
}

export function waitingHref(key: string): string {
  return `/waiting/item?key=${encodeURIComponent(key)}`;
}

export function parseWaitingKey(raw: string): { kind: WaitingKind | ""; id: string } {
  let key = raw;
  try {
    key = decodeURIComponent(raw);
  } catch {
    /* keep raw */
  }
  const cut = key.indexOf("-");
  if (cut < 0) return { kind: "", id: key };
  const head = key.slice(0, cut);
  const id = key.slice(cut + 1);
  if (head === "bill" || head === "billpost" || head === "approval" || head === "alert")
    return { kind: head, id };
  return { kind: "", id: key };
}

export function billTitle(b: WaitingBill | null | undefined): string {
  return b?.number || "Bill";
}

export function billVendor(b: WaitingBill | null | undefined): string {
  return String(b?.counterparty ?? b?.vendor_name ?? "Vendor");
}

export function billTotal(b: WaitingBill | null | undefined): number {
  if (!b) return 0;
  if (typeof b.total_cents === "number") return b.total_cents;
  if (typeof b.total === "number") return b.total;
  return 0;
}

export function billNeedsPost(b: WaitingBill): boolean {
  return b.status === "approved" && !b.journal_id;
}

export function itemKindLabel(kind: WaitingKind): string {
  if (kind === "bill") return "Bill to approve";
  if (kind === "billpost") return "Ready to post";
  if (kind === "alert") return "Alert";
  return "Agent approval";
}

function whenMs(iso?: string): number {
  if (!iso) return 0;
  const t = Date.parse(iso);
  return Number.isFinite(t) ? t : 0;
}

export async function fetchWaiting(): Promise<WaitingItem[]> {
  const out: WaitingItem[] = [];

  const [billsRes, alertsRes, chatsRes] = await Promise.all([
    api.bills().catch(() => null as WaitingBill[] | null),
    api.opsAlerts().catch(() => null as Alert[] | null),
    agentApi.listChats().catch(() => null as AgentChat[] | null),
  ]);
  if (billsRes === null && alertsRes === null && chatsRes === null) {
    throw new Error("waiting-unavailable");
  }

  const bills = Array.isArray(billsRes) ? (billsRes as WaitingBill[]) : [];
  for (const b of bills) {
    if (b.status === "draft") {
      out.push({
        key: waitingKey("bill", b.id),
        kind: "bill",
        bill: b,
        title: `Approve bill ${billTitle(b)}`,
        desc: `${billVendor(b)} · ${moneyFmt(billTotal(b), b.currency)}${b.due_date ? ` · due ${String(b.due_date).slice(0, 10)}` : ""}`,
        when: b.issue_date ?? b.due_date,
      });
    } else if (billNeedsPost(b)) {
      out.push({
        key: waitingKey("billpost", b.id),
        kind: "billpost",
        bill: b,
        title: `Post bill ${billTitle(b)}`,
        desc: `${billVendor(b)} · ${moneyFmt(billTotal(b), b.currency)} · approved, ready for the ledger`,
        when: b.issue_date ?? b.due_date,
      });
    }
  }

  const alerts = Array.isArray(alertsRes) ? alertsRes : [];
  for (const a of alerts) {
    if (a?.acknowledged) continue;
    out.push({
      key: waitingKey("alert", a.id),
      kind: "alert",
      alertId: a.id,
      title: humanKey(String(a.kind ?? "alert").replace(/[._]/g, " ")),
      desc: a.message ?? "Xeem found something you should look at.",
      when: a.created_at,
    });
  }

  const chats = Array.isArray(chatsRes) ? chatsRes : [];
  if (chats.length) {
    const entries = await Promise.all(
      chats.slice(0, 24).map(async (c) => {
        try {
          return [c, await agentApi.pending(c.id)] as const;
        } catch {
          return [c, null] as const;
        }
      }),
    );
    for (const [c, p] of entries) {
      if (!p) continue;
      out.push({
        key: waitingKey("approval", c.id),
        kind: "approval",
        chatId: c.id,
        pending: p,
        title: c.title || "Agent approval",
        desc: p.description || "Xeem wants to change something and needs your OK.",
        when: c.updated_at ?? c.created_at,
      });
    }
  }

  out.sort((a, b) => whenMs(b.when) - whenMs(a.when));
  return out;
}
