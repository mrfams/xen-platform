"use client";

import { Suspense, useCallback, useEffect, useRef, useState } from "react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { agentApi, streamChatTurn, type AgentChat, type AgentPending } from "../../../lib/api";
import { humanKey } from "../../../lib/ui";
import { PlanCard, PlanFromText } from "../../../lib/cards";
import { Steps } from "../../../lib/timeline";
import { minorToPlain } from "../../../lib/money";
import { GenUIRenderer } from "../../../lib/genui";
import ArtifactPanel from "../../../lib/artifact";
import {
  IconBot,
  IconCheck,
  IconChevron,
  IconCopy,
  IconList,
  IconPaperclip,
  IconPlus,
  IconScale,
  IconSend,
  IconShield,
  IconSpark,
  IconStop,
  IconUnlock,
  IconX,
} from "../../../lib/icons";

function useIsWide() {
  const [wide, setWide] = useState(false);
  useEffect(() => {
    const mq = window.matchMedia("(min-width: 1024px)");
    const apply = () => setWide(mq.matches);
    apply();
    mq.addEventListener("change", apply);
    return () => mq.removeEventListener("change", apply);
  }, []);
  return wide;
}

export default function Chat() {
  return (
    <Suspense
      fallback={
        <div className="chat-shell">
          <div className="chat-empty-note">Loading chat…</div>
        </div>
      }
    >
      <ChatInner />
    </Suspense>
  );
}

function firstLineTitle(body: string): string {
  const line =
    body
      .trim()
      .split(/\r?\n/)
      .find((l) => l.trim()) ?? "New conversation";
  const t = line.trim().replace(/\s+/g, " ");
  return t.length > 56 ? `${t.slice(0, 56).trimEnd()}…` : t;
}

// Users never see raw error text. Full detail goes to the admin log only.
// This only maps a status to a short action the user can do.
function userAction(e: any): string {
  const status = e?.status;
  if (status === 401) return "Please sign in again.";
  if (status === 403) return "You do not have access to do that.";
  if (status === 404) return "That chat was not found.";
  return "Something went wrong. Try again.";
}

type Mode = "ask" | "autonomous" | "full";
type ModeIcon = typeof IconShield;
const MODES: { id: Mode; label: string; hint: string; icon: ModeIcon }[] = [
  {
    id: "ask",
    label: "Ask before changes",
    hint: "Reads are free. Every change shows you a card first.",
    icon: IconShield,
  },
  { id: "autonomous", label: "Auto", hint: "Acts when clear. Asks when not.", icon: IconScale },
  { id: "full", label: "Full access", hint: "No questions. Flow just does it.", icon: IconUnlock },
];

type Msg = {
  id?: string;
  role: string;
  body: string;
  tool_calls?: any[];
  streaming?: boolean;
  ui?: any;
};
type Attached = { id: string; name: string; size: number; uploading?: boolean; error?: string };

function fmtBytes(n: number): string {
  if (n < 1024) return `${n} B`;
  if (n < 1024 * 1024) return `${Math.round(n / 1024)} KB`;
  return `${(n / (1024 * 1024)).toFixed(1)} MB`;
}

function ChatInner() {
  const router = useRouter();
  const params = useSearchParams();
  const wide = useIsWide();
  const urlChat = params.get("c") ?? "";
  const urlDraft = params.get("draft") ?? "";
  const wantSend = params.get("send") === "1";

  const [convs, setConvs] = useState<AgentChat[]>([]);
  const [active, setActive] = useState(urlChat);
  const [messages, setMessages] = useState<Msg[]>([]);
  const [text, setText] = useState(urlDraft);
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState(false);
  const [, setStarted] = useState(false);

  const [mode, setMode] = useState<Mode>("ask");
  const [plan, setPlan] = useState(false);
  const [anyReady, setAnyReady] = useState(true);
  const [setupDone, setSetupDone] = useState(true);
  const [pending, setPending] = useState<AgentPending | null>(null);
  const [editMode, setEditMode] = useState(false);
  const [editText, setEditText] = useState("");
  const [attached, setAttached] = useState<Attached[]>([]);
  const [modeMenuOpen, setModeMenuOpen] = useState(false);
  const [fullConfirmOpen, setFullConfirmOpen] = useState(false);
  const [panelOpen, setPanelOpen] = useState(true);

  const bottom = useRef<HTMLDivElement>(null);
  const taRef = useRef<HTMLTextAreaElement>(null);
  const fileRef = useRef<HTMLInputElement>(null);
  const modeMenuRef = useRef<HTMLDivElement>(null);
  const abortRef = useRef<AbortController | null>(null);
  const seq = useRef(0);
  const sendingFor = useRef("");
  const draftKey = active || "new";
  const modeInitFor = useRef("");
  const autoSent = useRef(false);

  const saveDraft = useCallback(
    (v: string) => {
      try {
        localStorage.setItem(`flow_draft:${draftKey}`, v);
      } catch {}
    },
    [draftKey],
  );

  useEffect(() => {
    try {
      setText(localStorage.getItem(`flow_draft:${draftKey}`) ?? "");
    } catch {
      setText("");
    }
  }, [draftKey]);

  useEffect(() => {
    agentApi
      .config()
      .then((c) => {
        setAnyReady(c.anyReady);
      })
      .catch(() => {
        setAnyReady(false);
      });
  }, []);

  useEffect(() => {
    const onRenamed = (e: Event) => {
      const d = (e as CustomEvent).detail ?? {};
      if (d.id && d.title)
        setConvs((prev) => prev.map((c) => (c.id === d.id ? { ...c, title: d.title } : c)));
    };
    const onCreated = () => {
      loadConversations();
    };
    window.addEventListener("flow-chat-renamed", onRenamed);
    window.addEventListener("flow-chats-changed", onCreated);
    return () => {
      window.removeEventListener("flow-chat-renamed", onRenamed);
      window.removeEventListener("flow-chats-changed", onCreated);
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  useEffect(() => {
    if (!modeMenuOpen) return;
    const onDown = (e: MouseEvent) => {
      if (modeMenuRef.current && !modeMenuRef.current.contains(e.target as Node))
        setModeMenuOpen(false);
    };
    document.addEventListener("mousedown", onDown);
    return () => document.removeEventListener("mousedown", onDown);
  }, [modeMenuOpen]);

  function growTa() {
    const ta = taRef.current;
    if (!ta) return;
    ta.style.height = "auto";
    ta.style.height = `${Math.min(ta.scrollHeight, 180)}px`;
    ta.style.overflowY = ta.scrollHeight > 180 ? "auto" : "hidden";
  }
  useEffect(() => {
    growTa();
  }, [text]);

  const loadConversations = useCallback(async () => {
    try {
      const rows = await agentApi.listChats();
      setConvs(rows);
      setError("");
      return rows;
    } catch (e: any) {
      console.warn("[flow] admin-log:", e?.status ?? "", e?.message ?? e);
      setError(userAction(e));
      return [] as AgentChat[];
    }
  }, []);

  useEffect(() => {
    void loadConversations();
  }, [loadConversations]);
  useEffect(() => {
    agentApi
      .onboarding()
      .then((o: any) => {
        const done =
          !o ||
          o.status === "done_for_now" ||
          (Array.isArray(o.steps) &&
            o.steps.length > 0 &&
            o.steps.every((s: any) => s?.state !== "pending"));
        setSetupDone(Boolean(done));
      })
      .catch(() => {});
  }, []);
  useEffect(() => {
    setActive(urlChat);
    if (urlChat) setStarted(true);
  }, [urlChat]);
  useEffect(() => {
    if (urlDraft) setText(urlDraft);
  }, [urlDraft]);

  // Home composer sends ?draft=...&send=1. Send it once, after the text is set.
  useEffect(() => {
    if (!wantSend || autoSent.current) return;
    if (!text.trim() || busy) return;
    autoSent.current = true;
    const t = setTimeout(() => {
      void send();
    }, 300);
    return () => clearTimeout(t);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [wantSend, text, busy]);

  useEffect(() => {
    const onOpen = (e: Event) => {
      const d = (e as CustomEvent).detail ?? {};
      if (!d.id) {
        seq.current += 1;
        abortRef.current?.abort();
        setBusy(false);
        setStarted(false);
        setActive("");
        setMessages([]);
        setError("");
        setMsg("");
        setPending(null);
        setAttached([]);
        setPanelOpen(true);
        setText(d.draft ?? "");
        const savedMode = (() => {
          try {
            return localStorage.getItem("flow_mode") ?? "";
          } catch {
            return "";
          }
        })();
        if (savedMode === "ask" || savedMode === "autonomous" || savedMode === "full")
          setMode(savedMode as Mode);
        const savedPlan = (() => {
          try {
            return localStorage.getItem("flow_plan") === "1";
          } catch {
            return false;
          }
        })();
        setPlan(savedPlan);
        modeInitFor.current = "";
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
    agentApi
      .getChat(active)
      .then((out) => {
        if (sendingFor.current === active) return;
        setMessages(
          (out.messages ?? []).map((m: any) => {
            const tc = Array.isArray(m.tool_calls) ? m.tool_calls : [];
            const uiEntry = tc.find((t: any) => t && t.name === "__ui");
            const ui = uiEntry?.ui ?? uiEntry?.result?.ui ?? uiEntry?.result ?? null;
            const tool_calls = tc.filter((t: any) => !(t && t.name === "__ui"));
            return { id: m.id, role: m.role, body: m.body, tool_calls, ui };
          }),
        );
        setPending(out.pending ?? null);
        if (out.pending) setPanelOpen(true);
        setAttached((out.files ?? []).map((f: any) => ({ id: f.id, name: f.name, size: f.size })));
        if (out.chat) {
          setMode((out.chat.mode as Mode) || "ask");
          setPlan(Boolean(out.chat.plan));
          modeInitFor.current = active;
        }
        setError("");
      })
      .catch((e: any) => {
        console.warn("[flow] admin-log:", e?.status ?? "", e?.message ?? e);
        setError(userAction(e));
      });
  }, [active]);

  useEffect(() => {
    if (messages.length > 0) bottom.current?.scrollIntoView({ behavior: "smooth" });
  }, [messages, busy]);
  useEffect(() => {
    taRef.current?.focus();
  }, []);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.shiftKey && e.key.toLowerCase() === "m") {
        e.preventDefault();
        cycleMode();
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [mode]);

  function persistLocal(m: Mode, p: boolean) {
    try {
      localStorage.setItem("flow_mode", m);
      localStorage.setItem("flow_plan", p ? "1" : "0");
    } catch {}
  }

  function cycleMode() {
    const order: Mode[] = ["ask", "autonomous", "full"];
    const next = order[(order.indexOf(mode) + 1) % order.length]!;
    applyMode(next, plan);
  }

  function applyMode(next: Mode, nextPlan: boolean) {
    if (next === "full" && mode !== "full") {
      setFullConfirmOpen(true);
      return;
    }
    setMode(next);
    setPlan(nextPlan);
    persistLocal(next, nextPlan);
    if (active) agentApi.patchChat(active, { mode: next, plan: nextPlan }).catch(() => {});
    setModeMenuOpen(false);
  }

  async function ensureChat(title: string): Promise<AgentChat> {
    if (active) {
      const found = convs.find((c) => c.id === active);
      if (found) return found;
      return { id: active, title, mode, plan, model: "" } as AgentChat;
    }
    const c = await agentApi.createChat({ title, mode, plan });
    setConvs((prev) => [c, ...prev]);
    localStorage.setItem("flow_active_chat", c.id);
    setStarted(true);
    setActive(c.id);
    router.push(`/chat?c=${c.id}`);
    window.dispatchEvent(new CustomEvent("flow-chats-changed"));
    return c;
  }

  function newChat() {
    seq.current += 1;
    abortRef.current?.abort();
    setBusy(false);
    setStarted(false);
    setActive("");
    setMessages([]);
    setError("");
    setMsg("");
    setPending(null);
    setAttached([]);
    setPanelOpen(true);
    setText("");
    try {
      localStorage.removeItem("flow_active_chat");
    } catch {}
    router.push("/chat");
    taRef.current?.focus();
  }

  function stop() {
    seq.current += 1;
    abortRef.current?.abort();
    setBusy(false);
    setMessages((prev) => prev.map((m) => (m.streaming ? { ...m, streaming: false } : m)));
    setMsg(
      "Stopped waiting here. If a reply already finished on the server, reopen this chat to read it.",
    );
  }

  async function uploadFiles(files: FileList | File[]) {
    if (!files.length) return;
    const list = Array.from(files);
    let chatId = active;
    try {
      if (!chatId) {
        const c = await agentApi.createChat({ title: "New conversation", mode, plan });
        chatId = c.id;
        setConvs((prev) => [c, ...prev]);
        localStorage.setItem("flow_active_chat", c.id);
        setStarted(true);
        setActive(c.id);
        router.push(`/chat?c=${c.id}`);
        window.dispatchEvent(new CustomEvent("flow-chats-changed"));
      }
      setError("");
      for (const f of list) {
        const tmpId = `tmp-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`;
        setAttached((prev) => [
          ...prev,
          { id: tmpId, name: f.name, size: f.size, uploading: true },
        ]);
        try {
          const saved = await agentApi.uploadFile(chatId, f);
          setAttached((prev) =>
            prev.map((x) =>
              x.id === tmpId ? { id: saved.id, name: saved.name, size: saved.size } : x,
            ),
          );
        } catch (e: any) {
          console.warn("[flow] admin-log:", e?.status ?? "", e?.message ?? e);
          setAttached((prev) =>
            prev.map((x) =>
              x.id === tmpId ? { ...x, uploading: false, error: userAction(e) } : x,
            ),
          );
        }
      }
    } catch (e: any) {
      console.warn("[flow] admin-log:", e?.status ?? "", e?.message ?? e);
      setError(userAction(e));
    }
  }

  async function send(e?: any, overrideBody?: string) {
    e?.preventDefault();
    const body = (overrideBody ?? text).trim();
    const readyFiles = attached.filter((f) => !f.uploading && !f.error && !f.id.startsWith("tmp-"));
    if ((!body && !readyFiles.length) || busy) return;
    const my = ++seq.current;
    const ctrl = new AbortController();
    abortRef.current = ctrl;
    setBusy(true);
    setError("");
    setMsg("");
    sendingFor.current = active;
    try {
      localStorage.removeItem(`flow_draft:${draftKey}`);
    } catch {}
    setText("");

    let chatId = active;
    try {
      if (!chatId) {
        const c = await ensureChat(
          firstLineTitle(body || readyFiles.map((f) => f.name).join(", ")),
        );
        chatId = c.id;
      }
      const label = body || `I attached ${readyFiles.length} file(s).`;
      setAttached([]);
      setMessages((prev) => [...prev, { role: "user", body: label }]);
      const streamId = `stream-${my}`;
      const liveTools = (c: { name: string; args?: any; result?: any; live?: boolean }) => {
        setMessages((prev) =>
          prev.map((m) => {
            if (m.id !== streamId) return m;
            const tc = [...(m.tool_calls ?? [])];
            const at = tc.findIndex((x: any) => x.name === c.name && x.result === undefined);
            if (c.result !== undefined) {
              if (at >= 0) tc[at] = { ...tc[at], result: c.result };
              else tc.push({ name: c.name, result: c.result });
            } else tc.push({ name: c.name, args: c.args, live: true });
            return { ...m, tool_calls: tc };
          }),
        );
      };
      setMessages((prev) => [
        ...prev,
        { id: streamId, role: "assistant", body: "", streaming: true },
      ]);

      await streamChatTurn(
        `/v1/agent/chats/${chatId}/messages`,
        { text: body, fileIds: readyFiles.map((f) => f.id), mode, plan },
        {
          signal: ctrl.signal,
          onToken: (t) => {
            setMessages((prev) =>
              prev.map((m) => (m.id === streamId ? { ...m, body: m.body + t } : m)),
            );
          },
          onToolCall: (c) => liveTools({ name: c.name, args: c.args }),
          onToolResult: (r) => liveTools({ name: r.name, result: r.result }),
          onUi: (u) => {
            setMessages((prev) =>
              prev.map((m) => (m.id === streamId ? { ...m, ui: u.components ?? u } : m)),
            );
          },
          onPending: (p) => {
            setPending(p);
            setEditMode(false);
            setPanelOpen(true);
          },
          onMessage: (m) => {
            setMessages((prev) => {
              const cur = prev.find((x) => x.id === streamId);
              const keep: any = {};
              if (cur && (cur.tool_calls ?? []).length) keep.tool_calls = cur.tool_calls;
              if (cur && cur.ui) keep.ui = cur.ui;
              const without = prev.filter((x) => x.id !== streamId);
              return [...without, { id: m.id, role: m.role, body: m.body, ...keep }];
            });
          },
          onError: () => {
            if (my === seq.current) setError("Something went wrong. Try again.");
          },
          onDone: (p) => {
            if (!p) {
              setPending(null);
              setPanelOpen(false);
            }
          },
        },
      );
      if (my === seq.current) {
        setMessages((prev) =>
          prev.map((m) => (m.id === streamId ? { ...m, streaming: false } : m)),
        );
        if (sendingFor.current === chatId) sendingFor.current = "";
        loadConversations();
        window.dispatchEvent(new CustomEvent("flow-chats-changed"));
      }
    } catch (err: any) {
      if (err?.name === "AbortError") {
        /* stop() already explained */
      } else if (my === seq.current) {
        console.warn("[flow] admin-log:", err?.status ?? "", err?.message ?? err);
        setError(userAction(err));
      }
      setMessages((prev) => prev.filter((m) => !(m as Msg).streaming));
    } finally {
      if (my === seq.current) setBusy(false);
    }
  }

  async function decide(decision: { type: string; message?: string; editedAction?: any }) {
    if (!active || busy) return;
    const my = ++seq.current;
    const ctrl = new AbortController();
    abortRef.current = ctrl;
    setBusy(true);
    setError("");
    setMsg("");
    setPending(null);
    setEditMode(false);
    setPanelOpen(false);
    const streamId = `resume-${my}`;
    setMessages((prev) => [
      ...prev,
      { id: streamId, role: "assistant", body: "", streaming: true },
    ]);
    try {
      await streamChatTurn(
        `/v1/agent/chats/${active}/resume`,
        { decision, mode, plan },
        {
          signal: ctrl.signal,
          onToken: (t) =>
            setMessages((prev) =>
              prev.map((m) => (m.id === streamId ? { ...m, body: m.body + t } : m)),
            ),
          onPending: (p) => {
            setPending(p);
            setEditMode(false);
            setPanelOpen(true);
          },
          onMessage: (m) =>
            setMessages((prev) => [
              ...prev.filter((x) => x.id !== streamId),
              { id: m.id, role: m.role, body: m.body },
            ]),
          onError: () => {
            if (my === seq.current) setError("Something went wrong. Try again.");
          },
          onDone: (p) => {
            if (!p) {
              setPending(null);
              setPanelOpen(false);
            }
          },
        },
      );
      if (my === seq.current)
        setMessages((prev) =>
          prev.map((m) => (m.id === streamId ? { ...m, streaming: false } : m)),
        );
    } catch (err: any) {
      if (err?.name !== "AbortError" && my === seq.current) {
        console.warn("[flow] admin-log:", err?.status ?? "", err?.message ?? err);
        setError(userAction(err));
      }
      setMessages((prev) => prev.filter((m) => !(m as Msg).streaming));
    } finally {
      if (my === seq.current) setBusy(false);
    }
  }

  function onComposerKey(e: React.KeyboardEvent) {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault();
      void send();
    }
  }

  function startEdit() {
    if (!pending) return;
    const a = pending.args?.args ?? {};
    setEditText(JSON.stringify(a, null, 2));
    setEditMode(true);
  }

  function submitEdit() {
    if (!pending) return;
    let parsed: any;
    try {
      parsed = JSON.parse(editText);
    } catch {
      setError("The edited fields are not valid JSON. Fix them, or cancel.");
      return;
    }
    setError("");
    void decide({
      type: "edit",
      editedAction: {
        name: pending.name ?? "call_action",
        args: { action_id: pending.args?.action_id ?? "", args: parsed },
      },
    });
  }

  const empty = messages.length === 0 && !busy && !pending;
  const title = active ? convs.find((c) => c.id === active)?.title || "" : "";
  const modeMeta = MODES.find((m) => m.id === mode) ?? MODES[0]!;
  const pendingArgs = pending?.args?.args ?? {};
  const pendingFields = Object.entries(pendingArgs).filter(
    ([, v]) => v !== null && v !== undefined && v !== "",
  );
  const canSend =
    Boolean(
      text.trim() || attached.some((f) => !f.uploading && !f.error && !f.id.startsWith("tmp-")),
    ) && !busy;

  const pendingCard = pending ? (
    <div className="ask-card" role="alertdialog" aria-label="Approval needed">
      <div className="ask-card-head">
        <span className="ask-card-icon">
          <IconShield width={18} height={18} />
        </span>
        <div style={{ minWidth: 0 }}>
          <b>Flow wants to change something</b>
          <p className="muted ask-card-desc">
            {pending.description ||
              "Review this change, then approve, edit, or reject. Nothing runs until you approve."}
          </p>
        </div>
      </div>
      {pendingFields.length > 0 && !editMode && (
        <div className="action-fields" style={{ marginTop: 8 }}>
          {pendingFields.slice(0, 10).map(([k, v]) => (
            <div key={k} className="f-row">
              <span className="f-k">{humanKey(k.replace(/_cents$/, "").replace(/_id$/, ""))}</span>
              <span className="f-v">
                {typeof v === "object"
                  ? JSON.stringify(v).slice(0, 80)
                  : k.endsWith("_cents") && typeof v === "number"
                    ? `${minorToPlain(v)}`
                    : String(v)}
              </span>
            </div>
          ))}
        </div>
      )}
      {editMode && (
        <div style={{ marginTop: 10 }}>
          <label htmlFor="ask-edit">Fields to change before it runs (JSON)</label>
          <textarea
            id="ask-edit"
            className="ask-edit-area"
            rows={6}
            value={editText}
            onChange={(e) => setEditText(e.target.value)}
          />
          <p className="muted" style={{ fontSize: 12.5, margin: "6px 0 0" }}>
            Money fields ending in _cents are integer cents. Example: 12500 means 125.00.
          </p>
        </div>
      )}
      <div className="row ask-card-actions">
        <button
          type="button"
          className="primary btn-sm"
          disabled={busy}
          onClick={() => void decide({ type: "approve" })}
        >
          Approve
        </button>
        {editMode ? (
          <>
            <button type="button" className="ghost btn-sm" disabled={busy} onClick={submitEdit}>
              Run with these fields
            </button>
            <button
              type="button"
              className="ghost btn-sm"
              disabled={busy}
              onClick={() => setEditMode(false)}
            >
              Back
            </button>
          </>
        ) : (
          <button type="button" className="ghost btn-sm" disabled={busy} onClick={startEdit}>
            Edit
          </button>
        )}
        <button
          type="button"
          className="danger btn-sm"
          disabled={busy}
          onClick={() =>
            void decide({ type: "reject", message: "Rejected in chat. Nothing changed." })
          }
        >
          Reject
        </button>
      </div>
    </div>
  ) : null;

  return (
    <div className="chat-shell">
      <div className="chat-center">
        <header className="chat-topbar">
          <span className="chat-topbar-title">{title || "New chat"}</span>
          <span style={{ flex: 1 }} />
          {pending && wide && !panelOpen && (
            <button type="button" className="ghost btn-sm" onClick={() => setPanelOpen(true)}>
              Review change
            </button>
          )}
          {plan && <span className="badge warn">Plan mode</span>}
          {mode === "full" && <span className="badge bad">Full access</span>}
          <Link className="ghost btn-sm" href="/home">
            Home
          </Link>
          <button
            className="icon-btn"
            onClick={newChat}
            disabled={busy}
            title="New chat"
            aria-label="New chat"
          >
            <IconPlus />
          </button>
        </header>

        <div className="transcript chat-scroll">
          <div className="transcript-inner">
            {empty && (
              <div className="chat-welcome">
                <span className="welcome-mark">
                  <IconSpark />
                </span>
                <h1 className="welcome-title">
                  {setupDone ? "What should Flow do?" : "Let us set up your company first"}
                </h1>
                <p className="muted welcome-sub">
                  {setupDone
                    ? "Ask in normal words. Flow searches its five areas — Finance, Payroll, People, Stock and buying, Company setup — reads first, then acts. Changes ask you first in Ask mode."
                    : "Your company is new. Flow will help you add the company, country money, pay rhythm and books first. There is no history yet, so Flow will not ask about changes from last month. Say hello to start."}
                </p>
                {!anyReady && (
                  <p className="muted welcome-sub" style={{ fontSize: 13 }}>
                    Flow is not ready to reply yet on this server. Your chats and files are saved.
                    Nothing changes until Flow is ready. Please try again later.
                  </p>
                )}
                <div className="starters" style={{ justifyContent: "center", marginTop: 6 }}>
                  {(setupDone
                    ? [
                        "Run this month's payroll",
                        "Show open bills and who to pay",
                        "What needs my attention today?",
                      ]
                    : ["Help me set up my company", "What should I do first?", "Add my people"]
                  ).map((s) => (
                    <button
                      key={s}
                      type="button"
                      className="starter"
                      onClick={() => {
                        setText(s);
                        taRef.current?.focus();
                      }}
                    >
                      {s}
                    </button>
                  ))}
                </div>
              </div>
            )}
            {messages.map((m, i) =>
              m.role === "user" ? (
                <div key={m.id ?? i} className="msg-user">
                  <div className="bubble">{m.body}</div>
                </div>
              ) : (
                <div key={m.id ?? i} className="msg-agent">
                  <div className="agent-head">
                    <span className="agent-ava">
                      <IconBot width={13} height={13} />
                    </span>{" "}
                    <span>Flow agent</span>
                  </div>
                  {m.body ? (
                    <div className="agent-body">{m.body}</div>
                  ) : m.streaming ? (
                    <div className="agent-body muted">Thinking…</div>
                  ) : null}
                  {m.ui && (
                    <div className="mt-2">
                      <GenUIRenderer
                        payload={m.ui}
                        onAction={(a) =>
                          void send(undefined, JSON.stringify({ type: "ui_action", action: a }))
                        }
                      />
                    </div>
                  )}
                  {Array.isArray(m.tool_calls) && m.tool_calls.length > 0 && (
                    <Steps
                      tools={m.tool_calls.map((t: any) => ({
                        name: t.name,
                        live: Boolean(t.live) && t.result === undefined,
                      }))}
                    />
                  )}
                  {plan &&
                    !m.streaming &&
                    m.role === "assistant" &&
                    (() => {
                      const steps = PlanFromText(m.body);
                      return steps && steps.length > 1 ? <PlanCard steps={steps} /> : null;
                    })()}
                  {!m.streaming && m.body && (
                    <div className="msg-actions">
                      <button
                        type="button"
                        className="msg-action"
                        onClick={() => {
                          try {
                            navigator.clipboard?.writeText(m.body);
                          } catch {}
                        }}
                      >
                        <IconCopy width={13} height={13} /> Copy
                      </button>
                    </div>
                  )}
                </div>
              ),
            )}

            {pending && !wide && pendingCard}
            {pending && wide && !panelOpen && (
              <div className="chat-pending-bar">
                <span>
                  <IconShield width={15} height={15} /> Flow waits for your OK.
                </span>
                <button type="button" className="primary btn-sm" onClick={() => setPanelOpen(true)}>
                  Review change
                </button>
              </div>
            )}

            {busy && !pending && (
              <div className="working">
                <span className="spinner" /> Agent is working…
              </div>
            )}
            <div ref={bottom} />
          </div>
        </div>

        <div className="chat-dock">
          <div className="dock-inner">
            {error && <div className="composer-error">{error}</div>}
            {msg && (
              <div className="ok" style={{ margin: "0 0 8px" }}>
                {msg}
              </div>
            )}
            {attached.length > 0 && (
              <div className="file-chips">
                {attached.map((f) => (
                  <span key={f.id} className="file-chip">
                    <span className="file-chip-name">{f.name}</span>
                    <span className="muted">
                      {f.uploading ? "uploading…" : f.error ? f.error : fmtBytes(f.size)}
                    </span>
                    <button
                      type="button"
                      className="icon-btn file-chip-x"
                      aria-label={`Remove ${f.name}`}
                      onClick={() => setAttached((prev) => prev.filter((x) => x.id !== f.id))}
                    >
                      <IconX width={13} height={13} />
                    </button>
                  </span>
                ))}
              </div>
            )}
            <form className="composer" onSubmit={send}>
              <textarea
                ref={taRef}
                rows={1}
                value={text}
                onChange={(e) => {
                  setText(e.target.value);
                  saveDraft(e.target.value);
                }}
                onKeyDown={onComposerKey}
                placeholder="Message the Flow agent…"
                aria-label="Message"
              />
              <div className="composer-bar">
                <input
                  ref={fileRef}
                  type="file"
                  multiple
                  style={{ display: "none" }}
                  onChange={(e) => {
                    if (e.target.files) void uploadFiles(e.target.files);
                    e.target.value = "";
                  }}
                />
                <button
                  type="button"
                  className="icon-btn composer-attach"
                  title="Attach a file"
                  aria-label="Attach a file"
                  onClick={() => fileRef.current?.click()}
                >
                  <IconPaperclip width={17} height={17} />
                </button>
                <div className="mode-wrap" ref={modeMenuRef}>
                  <button
                    type="button"
                    className={`mode-btn${mode === "full" && !plan ? " danger-mode" : ""}`}
                    onClick={() => setModeMenuOpen((o) => !o)}
                    aria-haspopup="menu"
                    aria-expanded={modeMenuOpen}
                    aria-label={`Access level: ${plan ? "Plan" : modeMeta.label}. Change access level`}
                    title="Access level (Ctrl+Shift+M cycles)"
                  >
                    {plan ? (
                      <IconList width={14} height={14} />
                    ) : (
                      <modeMeta.icon width={14} height={14} />
                    )}
                    <span>{plan ? "Plan" : modeMeta.label}</span>
                    <IconChevron width={12} height={12} />
                  </button>
                  {modeMenuOpen && (
                    <div className="mode-menu" role="menu" aria-label="Access level">
                      <div className="mode-menu-head">Access level</div>
                      {MODES.map((m) => {
                        const selected = mode === m.id && !plan;
                        const Icon = m.icon;
                        return (
                          <button
                            key={m.id}
                            type="button"
                            className={`mode-option${selected ? " selected" : ""}${m.id === "full" ? " danger-row" : ""}`}
                            role="menuitemradio"
                            aria-checked={selected}
                            onClick={() => applyMode(m.id, false)}
                          >
                            <span
                              className={`mode-option-icon${m.id === "full" ? " danger-icon" : ""}`}
                            >
                              <Icon width={17} height={17} />
                            </span>
                            <span className="mode-option-text">
                              <b>{m.label}</b>
                              <span className="muted mode-hint">{m.hint}</span>
                            </span>
                            {selected && (
                              <span className="mode-option-check">
                                <IconCheck width={15} height={15} />
                              </span>
                            )}
                          </button>
                        );
                      })}
                      <div className="pop-sep" />
                      <div className="mode-plan-row">
                        <span className="mode-option-icon">
                          <IconList width={17} height={17} />
                        </span>
                        <span className="mode-option-text">
                          <b>Plan mode</b>
                          <span className="muted mode-hint">
                            Read only. Flow writes a plan and changes nothing.
                          </span>
                        </span>
                        <button
                          type="button"
                          className={`mode-switch${plan ? " on" : ""}`}
                          role="switch"
                          aria-checked={plan}
                          aria-label="Plan mode"
                          onClick={() => applyMode(mode, !plan)}
                        >
                          <span />
                        </button>
                      </div>
                      <p className="muted mode-foot">
                        Reads are always free. Changes follow this level.
                        {mode === "full" && !plan
                          ? " Full access is on: no confirmation cards."
                          : ""}
                      </p>
                    </div>
                  )}
                </div>
                <span className="composer-hint">Enter to send · Shift+Enter new line</span>
                {busy ? (
                  <button
                    type="button"
                    className="send-btn stop"
                    onClick={stop}
                    title="Stop waiting"
                    aria-label="Stop"
                  >
                    <IconStop width={16} height={16} />
                  </button>
                ) : (
                  <button
                    type="submit"
                    className="send-btn"
                    disabled={!canSend}
                    title="Send"
                    aria-label="Send"
                  >
                    <IconSend width={18} height={18} />
                  </button>
                )}
              </div>
            </form>
            <p className="muted dock-note">
              Flow reads first. Changes follow the mode you picked.
              {mode === "full" ? " Full access is on: no confirmation cards." : ""}
            </p>
          </div>
        </div>
      </div>

      {pending && wide && panelOpen && pendingCard && (
        <ArtifactPanel
          id="chat-approval"
          eyebrow="Approval"
          title={
            pending.name
              ? humanKey(String(pending.name).replace(/[._]/g, " "))
              : "Change waiting for you"
          }
          onClose={() => setPanelOpen(false)}
          wideLabel="Back to chat"
        >
          <div className="artifact-content">{pendingCard}</div>
        </ArtifactPanel>
      )}

      {fullConfirmOpen && (
        <div className="modal-overlay" onClick={() => setFullConfirmOpen(false)}>
          <div
            className="modal-card"
            role="alertdialog"
            aria-modal="true"
            aria-labelledby="full-title"
            aria-describedby="full-desc"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="modal-icon danger">
              <IconShield width={20} height={20} />
            </div>
            <h2 id="full-title">Turn on Full access?</h2>
            <p id="full-desc" className="modal-text">
              Flow will do the change straight away. It will not ask you and will not check first. A
              wrong pay run, payment, or journal can go in before you see it.
            </p>
            <p className="muted modal-note">
              Flow keeps a record of every change, so you can see what ran and when. You can switch
              back any time with Ctrl+Shift+M.
            </p>
            <div className="modal-actions">
              <button type="button" className="ghost" onClick={() => setFullConfirmOpen(false)}>
                Keep my mode
              </button>
              <button
                type="button"
                className="danger"
                onClick={() => {
                  setFullConfirmOpen(false);
                  setMode("full");
                  setPlan(false);
                  persistLocal("full", false);
                  if (active)
                    agentApi.patchChat(active, { mode: "full", plan: false }).catch(() => {});
                  setModeMenuOpen(false);
                }}
              >
                Turn on Full access
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
