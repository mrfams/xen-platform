"use client";

import { useEffect, useRef, useState } from "react";
import Link from "next/link";
import { api } from "../../../lib/api";
import { ActionCard } from "../../../lib/ui";
import { IconPlus, IconSearch, IconSend, IconStop } from "../../../lib/icons";

const STARTERS = [
  "Run payroll for January 2024",
  "Who is missing bank details?",
  "Show open bills and who to pay",
  "What is waiting for my approval?",
];

export default function Chat() {
  const [convs, setConvs] = useState<any[]>([]);
  const [active, setActive] = useState("");
  const [messages, setMessages] = useState<any[]>([]);
  const [text, setText] = useState("");
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState(false);
  const [filter, setFilter] = useState("");
  const bottom = useRef<HTMLDivElement>(null);
  const seq = useRef(0);

  async function loadConversations() {
    try {
      const rows: any[] = await api.conversations();
      setConvs(rows);
      if (!active && rows.length) setActive(rows[0].id);
      setError("");
    } catch (e: any) { setError(e?.message ?? "load failed"); }
  }
  useEffect(() => { loadConversations(); }, []);
  useEffect(() => {
    if (!active) return;
    api.messages(active).then(setMessages).catch((e: any) => setError(e?.message ?? "load failed"));
  }, [active]);
  useEffect(() => { bottom.current?.scrollIntoView({ behavior: "smooth" }); }, [messages, busy]);

  async function newChat() {
    setBusy(true); setError("");
    try {
      const c: any = await api.createConversation("New conversation");
      setConvs((prev) => [c, ...prev]); setActive(c.id); setMessages([]);
    } catch (e: any) { setError(e?.message ?? "failed"); }
    finally { setBusy(false); }
  }

  function stop() {
    seq.current += 1;
    setBusy(false);
    setMsg("Stopped waiting here. If a late reply arrives, reopen this chat to read it.");
  }

  async function send(e: any) {
    e.preventDefault();
    if (!text.trim() || busy || !active) return;
    const my = ++seq.current;
    setBusy(true); setError(""); setMsg("");
    const body = text.trim();
    setText("");
    setMessages((prev) => [...prev, { role: "user", body }]);
    try {
      const out: any = await api.sendMessage(active, body);
      const reply = out?.message ?? out;
      setMessages((prev) => [...prev, reply]);
      if (out?.actions?.length) setMsg(`${out.actions.length} draft(s) prepared. Approve them below or in Approvals.`);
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
      if (active) api.messages(active).then(setMessages).catch(() => {});
    } catch (e: any) { setError(e?.message ?? "failed"); }
  }

  const shown = convs.filter((c) => String(c.title || "").toLowerCase().includes(filter.trim().toLowerCase()));

  return (
    <div>
      <h1 style={{ marginTop: 0 }}>Chat</h1>
      <p className="muted" style={{ maxWidth: 760 }}>
        Ask the agent to prepare work. It drafts first. You approve money moves here or in{" "}
        <Link href="/approvals">Approvals</Link>. Tell it how your company works, in normal words.
        For example: “Bonuses always need manager sign-off first.” It learns, checks today’s work, and answers from memory and your documents.
      </p>
      {error && <div className="error">{error}</div>}
      {msg && <div className="ok" style={{ margin: "10px 0" }}>{msg}</div>}

      <div className="chat-layout">
        <section className="card chat-list">
          <button className="primary" disabled={busy} onClick={newChat} style={{ width: "100%" }}>
            <span className="row" style={{ justifyContent: "center", gap: 7 }}><IconPlus /> New chat</span>
          </button>
          <div className="row" style={{ marginTop: 10 }}>
            <span style={{ color: "var(--faint)", display: "flex" }}><IconSearch /></span>
            <input value={filter} onChange={(e) => setFilter(e.target.value)} placeholder="Search chats" aria-label="Search chats" style={{ border: 0, padding: "6px 2px", boxShadow: "none" }} />
          </div>
          <div className="chat-list-body" style={{ marginTop: 8 }}>
            {shown.length === 0 ? <p className="muted" style={{ padding: "4px 8px" }}>No chats yet.</p> : shown.map((c) => (
              <button key={c.id} className={`chat-row${c.id === active ? " active" : ""}`} onClick={() => setActive(c.id)} title={c.title}>{c.title}</button>
            ))}
          </div>
        </section>

        <section className="card chat-pane">
          <div className="transcript">
            <div className="transcript-inner">
              {messages.length === 0 && !busy && (
                <div className="empty">
                  <p style={{ margin: "0 0 6px", fontWeight: 600, color: "var(--text)" }}>Start a conversation</p>
                  <p style={{ margin: 0 }}>Ask for work, or teach the agent a rule in normal words. Pick a starter below, or type your own.</p>
                </div>
              )}
              {messages.map((m, i) => (
                m.role === "user" ? (
                  <div key={m.id ?? i} className="msg-user"><div className="bubble">{m.body}</div></div>
                ) : (
                  <div key={m.id ?? i} className="msg-agent">
                    <div className="agent-head"><span className="agent-ava">F</span> Flow agent</div>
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

          <div className="composer-wrap">
            {messages.length === 0 && !busy && (
              <div className="starters">
                {STARTERS.map((s) => (
                  <button key={s} type="button" className="starter" onClick={() => setText(s)}>{s}</button>
                ))}
              </div>
            )}
            <form className="composer" onSubmit={send}>
              <input
                value={text}
                onChange={(e) => setText(e.target.value)}
                placeholder={active ? "Message Flow agent…  (Enter to send)" : "Start a new chat first"}
                aria-label="Message"
                disabled={!active}
              />
              {busy ? (
                <button type="button" className="send-btn stop" onClick={stop} title="Stop waiting" aria-label="Stop"><IconStop /></button>
              ) : (
                <button type="submit" className="send-btn" disabled={!text.trim() || !active} title="Send" aria-label="Send"><IconSend /></button>
              )}
            </form>
            <p className="muted" style={{ fontSize: 12, margin: "8px 2px 0" }}>The agent drafts first. Nothing moves money until you approve.</p>
          </div>
        </section>
      </div>
    </div>
  );
}
