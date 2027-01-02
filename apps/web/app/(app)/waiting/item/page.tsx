"use client";

// One waiting item: the brief in the centre, and the full result in a
// closable, resizable, expandable panel on the right. The panel only opens
// for things that have details to decide on.

import { Suspense, useCallback, useEffect, useMemo, useRef, useState } from "react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import {
  agentApi,
  api,
  streamChatTurn,
  userActionFor,
  type AgentPending,
} from "../../../../lib/api";
import {
  fetchWaiting,
  parseWaitingKey,
  waitingHref,
  waitingKey,
  notifyWaitingChanged,
  WAITING_EVENT,
  billTitle,
  billVendor,
  billTotal,
  billNeedsPost,
  type WaitingItem,
  type WaitingBill,
} from "../../../../lib/waiting";
import { humanKey, moneyFmt } from "../../../../lib/ui";
import { Steps } from "../../../../lib/timeline";
import ArtifactPanel from "../../../../lib/artifact";
import { IconAlert, IconBot, IconCheck, IconList, IconSend } from "../../../../lib/icons";

type Msg = { id?: string; role: string; body: string; tool_calls?: any[] };
type Thread = { messages: Msg[]; pending: AgentPending | null } | null;

const MONEY_BIG = /total|amount|net|gross|salary|pay/i;

function whenFull(iso?: string): string {
  if (!iso) return "";
  const t = Date.parse(iso);
  if (!Number.isFinite(t)) return String(iso).slice(0, 10);
  return new Date(t).toLocaleString(undefined, { dateStyle: "medium", timeStyle: "short" });
}

function fieldValue(k: string, v: any): string {
  if (typeof v === "number" && k.endsWith("_cents")) return moneyFmt(v);
  if (typeof v === "boolean") return v ? "Yes" : "No";
  if (typeof v === "object" && v !== null) return JSON.stringify(v).slice(0, 120);
  return String(v);
}

function billStatusLabel(b: WaitingBill): string {
  if (b.status === "draft") return "Needs your approval";
  if (b.journal_id) return "Posted to the ledger";
  if (b.status === "approved") return "Approved, not posted";
  if (b.status === "partial") return "Partly paid";
  if (b.status === "paid") return "Paid";
  if (b.status === "void") return "Void";
  return humanKey(b.status ?? "Bill");
}

function qtyNum(q: any): number {
  const n = parseFloat(String(q?.quantity ?? "1"));
  return Number.isFinite(n) ? n : 1;
}

export default function WaitingDetailPage() {
  return (
    <Suspense
      fallback={
        <div className="wait-detail">
          <div className="wait-center">
            <div className="rec-empty">Loading the item…</div>
          </div>
        </div>
      }
    >
      <WaitingDetailInner />
    </Suspense>
  );
}

function WaitingDetailInner() {
  const router = useRouter();
  const search = useSearchParams();
  const rawKey = search.get("key") ?? "";
  const parsed = useMemo(() => parseWaitingKey(rawKey), [rawKey]);
  const key = rawKey ? `${parsed.kind}-${parsed.id}` : "";

  const [items, setItems] = useState<WaitingItem[]>([]);
  const [bill, setBill] = useState<WaitingBill | null>(null);
  const [thread, setThread] = useState<Thread>(null);
  const [loading, setLoading] = useState(true);
  const [threadLoading, setThreadLoading] = useState(false);
  const [busy, setBusy] = useState("");
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [done, setDone] = useState<"" | "approved" | "posted" | "seen" | "agreed" | "rejected">("");
  const [panelOpen, setPanelOpen] = useState(true);
  const [text, setText] = useState("");
  const taRef = useRef<HTMLTextAreaElement>(null);
  const itemRef = useRef<WaitingItem | null>(null);

  const item = useMemo(() => items.find((i) => i.key === key) ?? null, [items, key]);
  const kind = parsed.kind;
  const id = parsed.id;
  const alertRef = useRef<{ title: string; desc: string; when?: string } | null>(null);

  const load = useCallback(async () => {
    setError("");
    if (!kind || !id) {
      setLoading(false);
      return;
    }
    try {
      const list = await fetchWaiting();
      setItems(list);
      const found = list.find((i) => i.key === key) ?? null;
      if (found) {
        itemRef.current = found;
        if (found.kind === "alert")
          alertRef.current = { title: found.title, desc: found.desc, when: found.when };
      }
      const cur = found ?? itemRef.current;
      if (kind === "bill" || kind === "billpost") {
        try {
          const fresh = await api.bill(id);
          if (fresh && fresh.id) setBill(fresh as WaitingBill);
          else if (cur?.bill) setBill(cur.bill);
        } catch {
          if (cur?.bill) setBill(cur.bill);
        }
      }
    } catch {
      setError("Could not load this item. Try again.");
    } finally {
      setLoading(false);
    }
  }, [key, kind, id]);

  useEffect(() => {
    itemRef.current = null;
    setBill(null);
    setThread(null);
    setDone("");
    setNotice("");
    setError("");
    setPanelOpen(true);
    setLoading(true);
    void load();
  }, [key, load]);

  useEffect(() => {
    const onChanged = () => void load();
    window.addEventListener(WAITING_EVENT, onChanged);
    return () => window.removeEventListener(WAITING_EVENT, onChanged);
  }, [load]);

  const chatId = item?.chatId ?? (kind === "approval" ? id : "");
  useEffect(() => {
    if (!chatId) return;
    let live = true;
    setThreadLoading(true);
    agentApi
      .getChat(chatId)
      .then((out) => {
        if (live) setThread({ messages: out.messages ?? [], pending: out.pending ?? null });
      })
      .catch(() => {
        if (live) setThread(null);
      })
      .finally(() => {
        if (live) setThreadLoading(false);
      });
    return () => {
      live = false;
    };
  }, [chatId]);

  const pending = kind === "approval" ? (thread?.pending ?? item?.pending ?? null) : null;
  const pendingArgs = (pending?.args?.args ?? {}) as Record<string, any>;
  const pendingFields = Object.entries(pendingArgs).filter(
    ([, v]) => v !== null && v !== undefined && v !== "",
  );

  async function refreshThread() {
    if (!chatId) return;
    try {
      const out = await agentApi.getChat(chatId);
      setThread({ messages: out.messages ?? [], pending: out.pending ?? null });
    } catch {
      /* keep what we have */
    }
  }

  async function act(kindOfAction: "approve" | "post" | "seen" | "agree" | "reject") {
    if (busy) return;
    setBusy(kindOfAction);
    setError("");
    setNotice("");
    try {
      if (kindOfAction === "approve" && bill) {
        await api.approveBill(bill.id);
        notifyWaitingChanged();
        try {
          const fresh = await api.bill(bill.id);
          if (fresh?.id) setBill(fresh as WaitingBill);
        } catch {
          /* old data is fine */
        }
        setNotice(`Bill ${billTitle(bill)} approved. Next, post it to the ledger.`);
        // The same bill now waits as "ready to post".
        const nextKey = waitingKey("billpost", bill.id);
        router.replace(waitingHref(nextKey));
        return;
      }
      if (kindOfAction === "post" && bill) {
        await api.postBill(bill.id);
        setDone("posted");
        setNotice(`Bill ${billTitle(bill)} posted to the ledger. It is in the audit log.`);
        notifyWaitingChanged();
        try {
          const fresh = await api.bill(bill.id);
          if (fresh?.id) setBill(fresh as WaitingBill);
        } catch {
          /* keep */
        }
        await load();
        return;
      }
      if (kindOfAction === "seen" && (item?.alertId ?? id)) {
        await api.ackAlert(item?.alertId ?? id);
        setDone("seen");
        setNotice("Alert marked as seen.");
        setPanelOpen(false);
        notifyWaitingChanged();
        await load();
        return;
      }
      if ((kindOfAction === "agree" || kindOfAction === "reject") && chatId) {
        await streamChatTurn(
          `/v1/agent/chats/${chatId}/resume`,
          {
            decision:
              kindOfAction === "agree"
                ? { type: "approve" }
                : { type: "reject", message: "Rejected here. Nothing changed." },
          },
          { onError: () => setError("Something went wrong. Try again.") },
        );
        setDone(kindOfAction === "agree" ? "agreed" : "rejected");
        setNotice(
          kindOfAction === "agree"
            ? "Approved. The change runs now and is in the audit log."
            : "Rejected. Nothing changed.",
        );
        setPanelOpen(false);
        notifyWaitingChanged();
        await refreshThread();
        await load();
        return;
      }
    } catch (e: any) {
      setError(userActionFor(e));
    } finally {
      setBusy("");
    }
  }

  function askToChange() {
    if (kind === "bill" || kind === "billpost") {
      router.push(
        `/chat?draft=${encodeURIComponent(`Change bill ${bill ? billTitle(bill) : ""}: `)}`,
      );
    } else if (kind === "approval" && chatId) {
      router.push(`/chat?c=${chatId}`);
    } else {
      router.push(
        `/chat?draft=${encodeURIComponent(item?.title ? `About "${item.title}": ` : "")}`,
      );
    }
    taRef.current?.blur();
  }

  function askAbout(e?: React.FormEvent) {
    e?.preventDefault();
    const q = text.trim();
    if (!q) return;
    const prefix =
      kind === "bill" || kind === "billpost" ? `About bill ${bill ? billTitle(bill) : ""}: ` : "";
    if (kind === "approval" && chatId) {
      router.push(`/chat?c=${chatId}&draft=${encodeURIComponent(q)}`);
    } else {
      router.push(`/chat?draft=${encodeURIComponent(prefix + q)}`);
    }
  }

  const alertData = alertRef.current;
  const isBill = kind === "bill" || kind === "billpost";
  const doneTitle =
    done === "posted" && bill
      ? `Bill ${billTitle(bill)} posted`
      : done === "seen"
        ? (alertData?.title ?? "Alert")
        : done === "agreed"
          ? "Approved"
          : done === "rejected"
            ? "Rejected"
            : "";
  const title = item?.title || doneTitle || "";

  const showPanel =
    panelOpen &&
    !loading &&
    (isBill || kind === "alert" || kind === "approval") &&
    Boolean(
      (isBill && bill) || kind === "alert" || (kind === "approval" && (pending || thread || item)),
    );

  const headerBadge =
    done === "posted"
      ? "Done"
      : done === "seen"
        ? "Done"
        : done === "agreed"
          ? "Approved"
          : done === "rejected"
            ? "Rejected"
            : kind === "bill"
              ? "Bill"
              : kind === "billpost"
                ? "Ready to post"
                : kind === "alert"
                  ? "Alert"
                  : "Needs your OK";

  const alertTitle = item?.title ?? alertData?.title ?? "Alert";
  const alertDesc = item?.desc ?? alertData?.desc ?? "";
  const alertWhen = item?.when ?? alertData?.when;

  // ---- panel body ----
  let panelBody: React.ReactNode = null;
  if (isBill && bill) {
    const canApprove = kind === "bill" && bill.status === "draft" && !done;
    const canPost = kind === "billpost" && billNeedsPost(bill) && !done;
    const lines: any[] = Array.isArray(bill.lines) ? bill.lines : [];
    panelBody = (
      <>
        <div className="bill-sheet">
          <div className="bill-sheet-head">
            <div>
              <span className="eyebrow">Bill</span>
              <h2 className="bill-vendor">{billVendor(bill)}</h2>
              <p className="bill-number">{billTitle(bill)}</p>
            </div>
            <span className={`badge ${done === "posted" || bill.journal_id ? "good" : "accent"}`}>
              {done === "posted" ? "Posted" : billStatusLabel(bill)}
            </span>
          </div>
          <div className="bill-meta-grid">
            <div>
              <span className="bill-k">Issued</span>
              <span className="bill-v">
                {bill.issue_date ? String(bill.issue_date).slice(0, 10) : "—"}
              </span>
            </div>
            <div>
              <span className="bill-k">Due</span>
              <span className="bill-v">
                {bill.due_date ? String(bill.due_date).slice(0, 10) : "—"}
              </span>
            </div>
            <div>
              <span className="bill-k">Currency</span>
              <span className="bill-v">{bill.currency || "USD"}</span>
            </div>
            <div>
              <span className="bill-k">Status</span>
              <span className="bill-v">
                {bill.journal_id ? "Posted" : humanKey(bill.status ?? "—")}
              </span>
            </div>
          </div>
        </div>

        {lines.length > 0 && (
          <div className="bill-lines">
            <div className="bill-lines-head">
              <span>Description</span>
              <span>Qty</span>
              <span>Unit</span>
              <span>Total</span>
            </div>
            {lines.map((l, i) => {
              const q = qtyNum(l);
              const unit = Number(l.unit_cents ?? 0);
              const lineTotal = Math.round(q * unit) + Number(l.tax_cents ?? 0);
              return (
                <div key={i} className="bill-line">
                  <span className="bill-line-desc">{String(l.description ?? "Line")}</span>
                  <span>{String(l.quantity ?? "1")}</span>
                  <span className="money">{moneyFmt(unit, bill?.currency)}</span>
                  <span className="money">{moneyFmt(lineTotal, bill?.currency)}</span>
                </div>
              );
            })}
          </div>
        )}

        <div className="result-fields">
          <div className="result-field">
            <span className="result-k">Subtotal</span>
            <span className="result-v">{moneyFmt(bill.subtotal_cents ?? 0, bill?.currency)}</span>
          </div>
          <div className="result-field">
            <span className="result-k">Tax</span>
            <span className="result-v">{moneyFmt(bill.tax_cents ?? 0, bill?.currency)}</span>
          </div>
          <div className="result-field bill-total-row">
            <span className="result-k">Total</span>
            <span className="result-v big">{moneyFmt(billTotal(bill), bill?.currency)}</span>
          </div>
          {typeof bill.paid_cents === "number" && bill.paid_cents > 0 && (
            <div className="result-field">
              <span className="result-k">Paid</span>
              <span className="result-v">{moneyFmt(bill.paid_cents, bill?.currency)}</span>
            </div>
          )}
          {typeof bill.remaining_cents === "number" && bill.remaining_cents !== billTotal(bill) && (
            <div className="result-field">
              <span className="result-k">Left to pay</span>
              <span className="result-v">{moneyFmt(bill.remaining_cents, bill?.currency)}</span>
            </div>
          )}
          {bill.journal_id && (
            <div className="result-field">
              <span className="result-k">Journal entry</span>
              <span className="result-v">In the ledger</span>
            </div>
          )}
        </div>

        {done === "posted" ? (
          <div className="result-banner">
            Posted. The journal entry is in the ledger and in the audit log.
          </div>
        ) : (
          <div className="result-actions">
            {canApprove && (
              <button
                type="button"
                className="primary"
                disabled={Boolean(busy)}
                onClick={() => void act("approve")}
              >
                {busy === "approve" ? "Approving…" : "Approve bill"}
              </button>
            )}
            {canPost && (
              <button
                type="button"
                className="primary"
                disabled={Boolean(busy)}
                onClick={() => void act("post")}
              >
                {busy === "post" ? "Posting…" : "Post to ledger"}
              </button>
            )}
            <button type="button" className="ghost" onClick={askToChange}>
              Ask Xeem to change this
            </button>
          </div>
        )}
        <p className="result-note">
          {done === "posted"
            ? "Posting writes the journal entry and keeps a record in the audit log."
            : canApprove
              ? "Approve marks the bill approved. Then you can post it to the ledger. Nothing changes until you approve."
              : "Posting writes the journal entry and keeps a record in the audit log."}
        </p>
      </>
    );
  } else if (kind === "alert") {
    panelBody = (
      <>
        <h2 className="result-title">{alertTitle}</h2>
        <p className="result-desc">{alertDesc}</p>
        {alertWhen && <p className="result-note">Found {whenFull(alertWhen)}</p>}
        {done === "seen" ? (
          <div className="result-banner">Marked as seen.</div>
        ) : (
          <div className="result-actions">
            <button
              type="button"
              className="primary"
              disabled={Boolean(busy)}
              onClick={() => void act("seen")}
            >
              {busy === "seen" ? "Saving…" : "Mark as seen"}
            </button>
          </div>
        )}
        <p className="result-note">Marking an alert as seen does not change any money or record.</p>
      </>
    );
  } else if (kind === "approval") {
    panelBody = pending ? (
      <>
        <h2 className="result-title">
          {pending.name
            ? humanKey(String(pending.name).replace(/[._]/g, " "))
            : title || "Agent change"}
        </h2>
        <p className="result-desc">
          {pending.description ||
            "Review this change, then approve or reject. Nothing runs until you approve."}
        </p>
        {pendingFields.length > 0 && (
          <div className="result-fields">
            {pendingFields.slice(0, 12).map(([k, v]) => {
              const isMoney = k.endsWith("_cents") && typeof v === "number";
              const big = isMoney && MONEY_BIG.test(k);
              return (
                <div key={k} className="result-field">
                  <span className="result-k">
                    {humanKey(k.replace(/_cents$/, "").replace(/_id$/, ""))}
                  </span>
                  <span className={`result-v${big ? " big" : ""}`}>{fieldValue(k, v)}</span>
                </div>
              );
            })}
          </div>
        )}
        <div className="result-actions">
          <div className="row">
            <button
              type="button"
              className="primary"
              disabled={Boolean(busy)}
              onClick={() => void act("agree")}
            >
              {busy === "agree" ? "Approving…" : "Approve"}
            </button>
            <button
              type="button"
              className="ghost"
              disabled={Boolean(busy)}
              onClick={() => void act("reject")}
            >
              {busy === "reject" ? "Rejecting…" : "Reject"}
            </button>
          </div>
          {chatId && (
            <Link className="ghost" href={`/chat?c=${chatId}`} style={{ textAlign: "center" }}>
              Open in chat to edit
            </Link>
          )}
        </div>
        <p className="result-note">
          Approve runs the change now and writes it to the audit log. Reject changes nothing.
        </p>
      </>
    ) : done === "agreed" ? (
      <>
        <div className="result-banner">Approved. The change ran. It is in the audit log.</div>
        {chatId && (
          <Link className="ghost" href={`/chat?c=${chatId}`} style={{ textAlign: "center" }}>
            Open in chat
          </Link>
        )}
      </>
    ) : done === "rejected" ? (
      <>
        <div className="result-banner info">Rejected. Nothing changed.</div>
        {chatId && (
          <Link className="ghost" href={`/chat?c=${chatId}`} style={{ textAlign: "center" }}>
            Open in chat
          </Link>
        )}
      </>
    ) : (
      <p className="result-desc">This approval is done or no longer waits.</p>
    );
  }

  return (
    <div className="wait-detail">
      <section className="wait-center" aria-label="Brief">
        <header className="thread-top">
          <Link className="ghost btn-sm" href="/waiting">
            ← Waiting
          </Link>
          <span className="thread-top-title">{title || "Waiting item"}</span>
          {headerBadge && (
            <span className={`badge ${done ? "good" : kind === "alert" ? "warn" : "accent"}`}>
              {headerBadge}
            </span>
          )}
          <span className="spacer" />
          {!panelOpen && !loading && (
            <button type="button" className="ghost btn-sm" onClick={() => setPanelOpen(true)}>
              {isBill ? "Show invoice" : kind === "alert" ? "Show alert" : "Review change"}
            </button>
          )}
          {(kind === "approval" || done === "agreed" || done === "rejected") && chatId && (
            <Link className="ghost btn-sm" href={`/chat?c=${chatId}`}>
              Open in chat
            </Link>
          )}
        </header>

        <div className="thread-scroll">
          <div className="thread-inner">
            {notice && <div className="result-banner">{notice}</div>}
            {error && (
              <div className="error" role="alert">
                {error}
              </div>
            )}

            {loading ? (
              <p className="muted">Loading the item…</p>
            ) : !item && !done ? (
              <div className="wait-gone">
                <span className="wait-clear-icon">
                  <IconCheck width={18} height={18} />
                </span>
                <h2>This is no longer waiting</h2>
                <p>It may be done already, or someone else took care of it.</p>
                <div className="row">
                  <Link
                    className="primary"
                    href="/waiting"
                    style={{ padding: "8px 16px", borderRadius: 11, fontWeight: 560 }}
                  >
                    Back to Waiting
                  </Link>
                  <Link className="ghost" href="/home">
                    Go to Home
                  </Link>
                </div>
              </div>
            ) : isBill && bill ? (
              <div className="msg-agent">
                <div className="agent-head">
                  <span className="agent-ava">
                    <IconList width={13} height={13} />
                  </span>
                  <span>Xeem agent</span>
                </div>
                <div className="brief">
                  <span className="brief-title">
                    {done === "posted"
                      ? `Bill ${billTitle(bill)} is posted`
                      : kind === "bill"
                        ? `Bill ${billTitle(bill)} is ready for your OK`
                        : `Bill ${billTitle(bill)} is approved and ready to post`}
                  </span>
                  <p className="brief-line">
                    From {billVendor(bill)}. Total {moneyFmt(billTotal(bill), bill?.currency)}
                    {bill.due_date ? `, due ${String(bill.due_date).slice(0, 10)}` : ""}.
                  </p>
                  <p className="brief-line">
                    {done === "posted"
                      ? "The journal entry is in the ledger. Nothing else is needed."
                      : kind === "bill"
                        ? "Open the invoice in the panel. Check the lines and totals, then approve. Nothing changes until you approve."
                        : "Open the invoice in the panel. Post writes the journal entry. It stays in the audit log."}
                  </p>
                </div>
              </div>
            ) : kind === "alert" ? (
              <div className="msg-agent">
                <div className="agent-head">
                  <span className="agent-ava">
                    <IconAlert width={13} height={13} />
                  </span>
                  <span>Xeem watch</span>
                </div>
                <p className="agent-body" style={{ margin: 0 }}>
                  {alertDesc}
                </p>
                {alertWhen && (
                  <p className="muted" style={{ fontSize: 12, margin: 0 }}>
                    {whenFull(alertWhen)}
                  </p>
                )}
              </div>
            ) : kind === "approval" ? (
              threadLoading && !thread ? (
                <p className="muted">Loading the thread…</p>
              ) : thread ? (
                <>
                  {thread.messages.length === 0 && (
                    <p className="muted">No messages in this thread yet.</p>
                  )}
                  {thread.messages.map((m, i) =>
                    m.role === "user" ? (
                      <div key={m.id ?? i} className="msg-user">
                        <div className="bubble">{m.body}</div>
                      </div>
                    ) : (
                      <div key={m.id ?? i} className="msg-agent">
                        <div className="agent-head">
                          <span className="agent-ava">
                            <IconBot width={13} height={13} />
                          </span>
                          <span>Xeem agent</span>
                        </div>
                        {m.body && <div className="agent-body">{m.body}</div>}
                        {Array.isArray(m.tool_calls) && m.tool_calls.length > 0 && (
                          <Steps
                            tools={m.tool_calls.map((t: any) => ({
                              name: t.name,
                              live: Boolean(t.live) && t.result === undefined,
                            }))}
                          />
                        )}
                      </div>
                    ),
                  )}
                  {thread.pending && (
                    <div className="result-banner info">
                      Xeem waits for your OK. Review the change in the panel
                      {panelOpen ? "." : ", then open it again."}
                    </div>
                  )}
                </>
              ) : (
                <>
                  <p className="muted">This thread could not be loaded.</p>
                  {chatId && <Link href={`/chat?c=${chatId}`}>Open it in chat</Link>}
                </>
              )
            ) : (
              <p className="muted">Nothing to show.</p>
            )}
          </div>
        </div>

        <div className="thread-composer">
          <div className="dock-inner">
            <form className="composer" onSubmit={askAbout}>
              <textarea
                ref={taRef}
                rows={1}
                value={text}
                onChange={(e) => setText(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === "Enter" && !e.shiftKey) {
                    e.preventDefault();
                    askAbout();
                  }
                }}
                placeholder={
                  kind === "approval" && chatId
                    ? "Message Xeem about this…"
                    : "Ask Xeem about this…"
                }
                aria-label="Ask Xeem about this"
              />
              <div className="composer-bar">
                <span className="composer-hint" style={{ display: "block" }}>
                  Goes to chat. Nothing changes without your OK.
                </span>
                <button
                  type="submit"
                  className="send-btn"
                  disabled={!text.trim()}
                  title="Send"
                  aria-label="Send"
                >
                  <IconSend width={17} height={17} />
                </button>
              </div>
            </form>
            <p className="thread-note">
              Xeem never approves its own work. Every approval is kept in the audit log.
            </p>
          </div>
        </div>
      </section>

      {showPanel && (
        <ArtifactPanel
          id={kind || "item"}
          eyebrow={isBill ? "Bill" : kind === "alert" ? "Alert" : "Approval"}
          title={isBill && bill ? `Bill ${billTitle(bill)}` : kind === "alert" ? alertTitle : title}
          onClose={() => setPanelOpen(false)}
          wideLabel="Back to brief"
        >
          <div className="artifact-content">{panelBody}</div>
        </ArtifactPanel>
      )}
    </div>
  );
}
