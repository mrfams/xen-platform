"use client";

import { Suspense, useEffect, useRef, useState } from "react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { api } from "../../../lib/api";
import { ActionCard } from "../../../lib/ui";
import { IconBot, IconCheck, IconPlus, IconSend, IconSpark, IconStop } from "../../../lib/icons";

export default function Chat() {
  return (
    <Suspense fallback={<div className="chat-shell"><div className="chat-empty-note">Loading chat…</div></div>}>
      <ChatInner />
    </Suspense>
  );
}

function firstLineTitle(body: string): string {
  const line = body.trim().split(/\r?\n/).find((l) => l.trim()) ?? "New conversation";
  const t = line.trim().replace(/\s+/g, " ");
  return t.length > 56 ? `${t.slice(0, 56).trimEnd()}…` : t;
}

function ChatInner() {
  const router = useRouter();
  const params = useSearchParams();
  const urlChat = params.get("c") ?? "";
  const urlDraft = params.get("draft") ?? "";
  const [convs, setConvs] = useState<any[]>([]);
  const [active, setActive] = useState(urlChat);
  const [messages, setMessages] = useState<any[]>([]);
  const [pending, setPending] = useState<any[]>([]);
  const [text, setText] = useState(urlDraft);
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState(false);
  const [started, setStarted] = useState(false);

  const bottom = useRef<HTMLDivElement>(null);
  const taRef = useRef<HTMLTextAreaElement>(null);
  const seq = useRef(0);

  function growTa() {
    const ta = taRef.current;
    if (!ta) return;
    ta.style.height = "auto";
    ta.style.height = `${Math.min(ta.scrollHeight, 180)}px`;
    ta.style.overflowY = ta.scrollHeight > 180 ? "auto" : "hidden";
  }
  useEffect(() => { growTa(); }, [text]);

    async function loadConversations() {
    try {
      const rows: any[] = await api.conversations();
      setConvs(rows);
      // Do not auto-open the last chat. Landing on Chat shows a clean
      // new-chat surface; a chat exists only after a first message.
      // The sidebar list and search palette open an old chat on purpose.
      if (!urlChat && !urlDraft) { setStarted(false); setActive(""); setMessages([]); }
      setError("");
    } catch (e: any) { setError(e?.message ?? "load failed"); }
  }
  useEffect(() => { loadConversations(); }, []);
  useEffect(() => { setActive(urlChat); if (urlChat) setStarted(true); }, [urlChat]);
  useEffect(() => { if (urlDraft) setText(urlDraft); }, [urlDraft]);

  useEffect(() => {
        const onOpen = (e: Event) => {
      const d = (e as CustomEvent).detail ?? {};
      // Shell sends id:"" for New chat (deferred creation); any truthy
      // id means the user picked a real chat on purpose.
      if (!d.id) {
        seq.current += 1;
        setBusy(false); setStarted(false); setActive("");
        setMessages([]); setError(""); setMsg("");
        setText(d.draft ?? "");
        return;
      }
      setActive(d.id);
      setStarted(true);
      if (d.draft) setText(d.draft);
    };
    window.addEventListener("flow-open-chat", onOpen);
    return () => window.removeEventListener("flow-open-chat", onOpen);
  }, []);

  useEffect(() => {
    if (!active) return;
    localStorage.setItem("flow_active_chat", active);
    setStarted(true);
    api.messages(active).then(setMessages).catch((e: any) => setError(e?.message ?? "load failed"));
    api.pendingActions().then(setPending).catch(() => {});
  }, [active]);
  useEffect(() => { if (messages.length > 0) bottom.current?.scrollIntoView({ behavior: "smooth" }); }, [messages, busy, pending]);
  useEffect(() => { taRef.current?.focus(); }, []);

  useEffect(() => {
    if (!active) { api.pendingActions().then(setPending).catch(() => {}); }
  }, []);

  function newChat() {
    setStarted(false);
    setActive("");
    setMessages([]);
    setError("");
    setMsg("");
    setText("");
    localStorage.removeItem("flow_active_chat");
    seq.current += 1;
    setBusy(false);
    router.push("/chat");
    taRef.current?.focus();
  }

  function stop() {
    seq.current += 1;
    setBusy(false);
    setMsg("Stopped waiting here. If a late reply arrives, reopen this chat to read it.");
  }

  async function send(e?: any) {
    e?.preventDefault();
    if (!text.trim() || busy) return;
    const body = text.trim();
    if (!active) {
      setBusy(true);
      setError(""); setMsg("");
      try {
        const c: any = await api.createConversation(firstLineTitle(body));
        setConvs((prev) => [c, ...prev]);
        localStorage.setItem("flow_active_chat", c.id);
        setStarted(true);
        setActive(c.id);
        router.push(`/chat?c=${c.id}`);
        await deliver(c.id, body);
      } catch (err: any) { setError(err?.message ?? "send failed"); }
      finally { setBusy(false); }
      return;
    }
    await deliver(active, body);
  }

  async function deliver(id: string, body: string) {
    const my = ++seq.current;
    setBusy(true); setError(""); setMsg(""); setText("");
    setMessages((prev) => [...prev, { role: "user", body }]);
    try {
      const out: any = await api.sendMessage(id, body);
      const reply = out?.message ?? out;
      setMessages((prev) => [...prev, reply]);
      if (out?.actions?.length) setMsg(`${out.actions.length} draft(s) prepared. Approve below.`);
      api.pendingActions().then(setPending).catch(() => {});
    } catch (err: any) {
      if (my === seq.current) setError(err?.message ?? "send failed");
    } finally {
      if (my === seq.current) setBusy(false);
    }
  }

  async function decide(id: string, approve: boolean) {
    try {
      await api.decideAction(id, approve);
      setMsg(approve ? "Approved and done." : "Rejected. Nothing changed.");
      setPending((prev) => prev.filter((a) => (a.action_id || a.id) !== id));
      if (active) api.messages(active).then(setMessages).catch(() => {});
    } catch (e: any) { setError(e?.message ?? "failed"); }
  }

  function onComposerKey(e: React.KeyboardEvent) {
    if (e.key === "Enter" && !e.shiftKey) { e.preventDefault(); void send(); }
  }

  const empty = messages.length === 0 && !busy;
  const isNewSurface = !started && messages.length === 0;
  const title = active ? (convs.find((c) => c.id === active)?.title || "") : "";

  return (
    <div className="chat-shell">
      <header className="chat-topbar">
        <span className="chat-topbar-title">{title || "New chat"}</span>
        <span style={{ flex: 1 }} />
        <Link className="ghost btn-sm" href="/today">Today</Link>
        <button className="icon-btn" onClick={newChat} disabled={busy} title="New chat" aria-label="New chat"><IconPlus /></button>
      </header>

      <div className="transcript chat-scroll">
        <div className="transcript-inner">
          {empty && (
            <>
              <div className="chat-welcome">
                <span className="welcome-mark"><IconSpark /></span>
                <h1 className="welcome-title">What should Flow do?</h1>
                <p className="muted welcome-sub">Ask for work, or teach the agent a rule in normal words — “Bonuses always need manager sign-off first.” It drafts first. You approve money moves here.</p>
              </div>
              {!isNewSurface && pending.length > 0 && (
                <div className="welcome-pending">
                  <span className="row" style={{ gap: 7, justifyContent: "center" }}><IconCheck width={15} height={15} /> {pending.length} waiting for you</span>
                  <Link href="/approvals">Open Approvals</Link>
                </div>
              )}
            </>
          )}
          {messages.map((m, i) => (
            m.role === "user" ? (
              <div key={m.id ?? i} className="msg-user"><div className="bubble">{m.body}</div></div>
            ) : (
              <div key={m.id ?? i} className="msg-agent">
                <div className="agent-head"><span className="agent-ava"><IconBot width={13} height={13} /></span> <span>Flow agent</span></div>
                {m.body && <div className="agent-body">{m.body}</div>}
                {Array.isArray(m.tool_calls) && m.tool_calls.length > 0 && (
                  <div style={{ display: "grid", gap: 8 }}>
                    {m.tool_calls.map((t: any, j: number) => (
                      <ActionCard key={j} a={t} onDecide={decide} />
                    ))}
                  </div>
                )}
              </div>
            )
          ))}
          {busy && (
            <div className="working"><span className="spinner" /> Agent is working. Reading your company data and drafting the reply…</div>
          )}
          <div ref={bottom} />
        </div>
      </div>

      <div className="chat-dock">
        <div className="dock-inner">
          {/* Approvals dock only inside a real chat, never on the new-chat
              surface. On the empty surface a single quiet link shows. */}
          {started && pending.length > 0 && (
            <div className="approval-dock">
              <div className="approval-dock-head">
                <span className="row" style={{ gap: 7 }}><IconCheck width={15} height={15} /> {pending.length} waiting for you</span>
                <Link href="/approvals" className="muted" style={{ fontSize: 12.5 }}>Open Approvals</Link>
              </div>
              {pending.slice(0, 3).map((a: any) => (
                <ActionCard key={a.action_id || a.id} a={a} onDecide={decide} />
              ))}
              {pending.length > 3 && <p className="muted" style={{ margin: 0, fontSize: 13 }}>And {pending.length - 3} more in Approvals.</p>}
            </div>
          )}
          {isNewSurface && pending.length > 0 && (
            <p className="dock-pending-hint"><IconCheck width={14} height={14} /> {pending.length} waiting for you · <Link href="/approvals">Open Approvals</Link></p>
          )}
          {error && <div className="composer-error">{error} <span className="muted">Your chats and drafts are safe. Try again, or open the page from the sidebar.</span></div>}
          {msg && <div className="ok" style={{ margin: "0 0 8px" }}>{msg}</div>}
          <form className="composer" onSubmit={send}>
            <textarea
              ref={taRef}
              rows={1}
              value={text}
              onChange={(e) => setText(e.target.value)}
              onKeyDown={onComposerKey}
              placeholder="Message the Flow agent…"
              aria-label="Message"
            />
            <div className="composer-bar">
              <span className="composer-hint">Enter to send · Shift+Enter for a new line</span>
              {busy ? (
                <button type="button" className="send-btn stop" onClick={stop} title="Stop waiting" aria-label="Stop"><IconStop width={16} height={16} /></button>
              ) : (
                <button type="submit" className="send-btn" disabled={!text.trim()} title="Send" aria-label="Send"><IconSend width={18} height={18} /></button>
              )}
            </div>
          </form>
          <p className="muted dock-note">Flow drafts first. Nothing moves money until you approve.</p>
        </div>
      </div>
    </div>
  );
}
