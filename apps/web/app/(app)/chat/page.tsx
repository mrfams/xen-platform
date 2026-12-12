"use client";

import { useEffect, useRef, useState } from "react";
import Link from "next/link";
import { api } from "../../../lib/api";

export default function Chat() {
  const [convs, setConvs] = useState<any[]>([]);
  const [active, setActive] = useState("");
  const [messages, setMessages] = useState<any[]>([]);
  const [text, setText] = useState("");
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState(false);
  const bottom = useRef<HTMLDivElement>(null);

  async function loadConversations() {
    try {
      const rows: any[] = await api.conversations();
      setConvs(rows);
      if (!active && rows.length) { setActive(rows[0].id); }
      setError("");
    } catch (e: any) { setError(e?.message ?? "load failed"); }
  }
  useEffect(() => { loadConversations(); }, []);
  useEffect(() => {
    if (!active) return;
    api.messages(active).then(setMessages).catch((e: any) => setError(e?.message ?? "load failed"));
  }, [active]);
  useEffect(() => { bottom.current?.scrollIntoView({ behavior: "smooth" }); }, [messages]);

  async function newChat() {
    setBusy(true); setError("");
    try {
      const c: any = await api.createConversation("New conversation");
      setConvs([c, ...convs]); setActive(c.id); setMessages([]);
    } catch (e: any) { setError(e?.message ?? "failed"); }
    finally { setBusy(false); }
  }

  async function send(e: any) {
    e.preventDefault();
    if (!text.trim() || busy) return;
    setBusy(true); setError(""); setMsg("");
    const body = text.trim();
    setText("");
    try {
      const out: any = await api.sendMessage(active, body);
      setMessages([...messages, { role: "user", body }, out.message]);
      if (out.actions?.length) setMsg(`${out.actions.length} draft(s) prepared. Approve them in the Approvals queue.`);
    } catch (e: any) { setError(e?.message ?? "send failed"); }
    finally { setBusy(false); }
  }

  async function decide(id: string, approve: boolean) {
    try {
      await api.decideAction(id, approve);
      setMsg(approve ? "Approved and done." : "Rejected.");
    } catch (e: any) { setError(e?.message ?? "failed"); }
  }

  return (
    <div>
      <h1 style={{ marginTop: 0 }}>Chat</h1>
      <p className="muted">Ask the agent to prepare work. It drafts first. You approve money moves in <Link href="/approvals">Approvals</Link>. Just tell it how your company works, in normal words. For example: “Bonuses always need manager sign-off first.” It learns, checks today’s work, and answers from memory and your documents.</p>
      {error && <div className="error">{error}</div>}
      {msg && <div className="ok" style={{ margin: "10px 0" }}>{msg}</div>}
      <div className="grid" style={{ gridTemplateColumns: "240px 1fr", alignItems: "start" }}>
        <section className="card">
          <button className="primary" disabled={busy} onClick={newChat} style={{ width: "100%" }}>New chat</button>
          <div style={{ marginTop: 12, display: "grid", gap: 6 }}>
            {convs.length === 0 ? <p className="muted">No chats yet.</p> : convs.map((c) => (
              <button key={c.id} className="ghost" onClick={() => setActive(c.id)} style={{ textAlign: "left", borderColor: c.id === active ? "var(--accent)" : undefined }}>{c.title}</button>
            ))}
          </div>
        </section>
        <section className="card">
          <div style={{ display: "grid", gap: 10, maxHeight: "55vh", overflowY: "auto" }}>
            {messages.length === 0 ? <p className="muted">No messages. Write below.</p> : messages.map((m, i) => (
              <div key={m.id ?? i} style={{ textAlign: m.role === "user" ? "right" : "left" }}>
                <div className="badge" style={{ marginBottom: 4 }}>{m.role}</div>
                <div style={{ background: m.role === "user" ? "var(--panel2)" : "var(--panel)", border: "1px solid var(--line)", borderRadius: 10, padding: "10px 12px", whiteSpace: "pre-wrap", textAlign: "left" }}>{m.body}</div>
                {Array.isArray(m.tool_calls) && m.tool_calls.length > 0 && (
                  <div style={{ marginTop: 6, display: "grid", gap: 6 }}>
                    {m.tool_calls.map((t: any, j: number) => (
                      <div key={j} className="card" style={{ padding: 10 }}>
                        <div className="row spread">
                          <span><b>{t.tool_key}</b> · {t.risk} · <span className="badge">{t.status}</span></span>
                          {t.status === "pending" && (
                            <span className="row">
                              <button className="primary" onClick={() => decide(t.action_id, true)}>Approve</button>
                              <button className="danger" onClick={() => decide(t.action_id, false)}>Reject</button>
                            </span>
                          )}
                        </div>
                      </div>
                    ))}
                  </div>
                )}
              </div>
            ))}
            <div ref={bottom} />
          </div>
          <form onSubmit={send} className="row" style={{ marginTop: 12, alignItems: "end" }}>
            <div style={{ flex: 1 }}>
              <label>Message</label>
              <textarea value={text} onChange={(e) => setText(e.target.value)} rows={3} placeholder="Ask, or tell the agent how your company works…" />
            </div>
            <button className="primary" type="submit" disabled={busy || !active}>{busy ? "Sending…" : "Send"}</button>
          </form>
        </section>
      </div>
    </div>
  );
}
