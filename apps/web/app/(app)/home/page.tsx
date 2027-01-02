"use client";

// Home is a calm, centred canvas. It changes with what the person needs now:
// things that wait for a decision appear only when there are some. Chats
// appear only when the person has some. The full list is its own page.

import { useCallback, useEffect, useRef, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { agentApi, api, userActionFor, type AgentChat } from "../../../lib/api";
import {
  fetchWaiting,
  waitingHref,
  itemKindLabel,
  WAITING_EVENT,
  type WaitingItem,
} from "../../../lib/waiting";
import {
  IconAlert,
  IconBot,
  IconChevron,
  IconClock,
  IconList,
  IconPaperclip,
  IconSend,
  IconShield,
  IconSpark,
  IconScale,
  IconUnlock,
  IconCheck,
} from "../../../lib/icons";

const STARTERS = [
  "What needs my attention today?",
  "Show open bills and who to pay",
  "Run this month's payroll",
];

// A new company has no history yet. Do not offer reports or comparisons.
// Offer help to settle in: setup, first records, first questions.
const SETUP_STARTERS = ["Help me set up my company", "What should I do first?", "Add my people"];

type Mode = "ask" | "autonomous" | "full";
const MODES: { id: Mode; label: string; hint: string; icon: any }[] = [
  {
    id: "ask",
    label: "Ask before changes",
    hint: "Reads are free. Every change shows you a card first.",
    icon: IconShield,
  },
  { id: "autonomous", label: "Auto", hint: "Acts when clear. Asks when not.", icon: IconScale },
  { id: "full", label: "Full access", hint: "No questions. Flow just does it.", icon: IconUnlock },
];

// A company counts as settled when setup is marked done, all steps are
// decided, or there is no setup record at all (older accounts).
function isSettled(onb: any): boolean {
  if (!onb) return true;
  if (onb.status === "done_for_now") return true;
  return (
    Array.isArray(onb.steps) &&
    onb.steps.length > 0 &&
    onb.steps.every((s: any) => s?.state !== "pending")
  );
}

function whenShort(iso?: string): string {
  if (!iso) return "";
  const t = Date.parse(iso);
  if (!Number.isFinite(t)) return "";
  const s = Math.max(0, Math.floor((Date.now() - t) / 1000));
  if (s < 60) return "now";
  if (s < 3600) return `${Math.floor(s / 60)}m ago`;
  if (s < 86400) return `${Math.floor(s / 3600)}h ago`;
  if (s < 7 * 86400) return `${Math.floor(s / 86400)}d ago`;
  return new Date(t).toLocaleDateString(undefined, { month: "short", day: "numeric" });
}

function greetingFor(hour: number): string {
  if (hour < 12) return "Good morning";
  if (hour < 18) return "Good afternoon";
  return "Good evening";
}

function kindIcon(kind: WaitingItem["kind"]) {
  if (kind === "alert") return <IconAlert width={16} height={16} />;
  if (kind === "bill" || kind === "billpost") return <IconList width={16} height={16} />;
  return <IconShield width={16} height={16} />;
}

export default function HomePage() {
  const router = useRouter();
  const [waiting, setWaiting] = useState<WaitingItem[]>([]);
  const [chats, setChats] = useState<AgentChat[]>([]);
  const [name, setName] = useState("");
  const [setupDone, setSetupDone] = useState(true);
  const [emailVerified, setEmailVerified] = useState(true);
  const [verifyBusy, setVerifyBusy] = useState(false);
  const [verifyMsg, setVerifyMsg] = useState("");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [text, setText] = useState("");
  const [mode, setMode] = useState<Mode>("ask");
  const [modeMenuOpen, setModeMenuOpen] = useState(false);
  const [attached, setAttached] = useState<
    { id: string; name: string; size: number; uploading?: boolean; error?: string }[]
  >([]);
  const fileRef = useRef<HTMLInputElement>(null);
  const modeMenuRef = useRef<HTMLDivElement>(null);
  const [hour, setHour] = useState<number | null>(null);
  const [today, setToday] = useState("");
  const taRef = useRef<HTMLTextAreaElement>(null);

  useEffect(() => {
    setHour(new Date().getHours());
    setToday(
      new Date().toLocaleDateString(undefined, { weekday: "long", month: "long", day: "numeric" }),
    );
  }, []);

  const load = useCallback(async () => {
    setError("");
    try {
      const [w, cs, profile, onb] = await Promise.all([
        fetchWaiting().catch(() => {
          setError("Could not check what waits for you. Try again.");
          return [] as WaitingItem[];
        }),
        agentApi.listChats().catch(() => [] as AgentChat[]),
        api.meProfile().catch(() => null as any),
        agentApi.onboarding().catch(() => null as any),
      ]);
      setWaiting(w);
      setChats(cs);
      setName(
        String(profile?.name ?? "")
          .trim()
          .split(/\s+/)[0] ?? "",
      );
      setSetupDone(isSettled(onb));
      setEmailVerified(!profile || profile.email_verified !== false);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  useEffect(() => {
    try {
      const m = localStorage.getItem("flow_mode");
      if (m === "ask" || m === "autonomous" || m === "full") setMode(m as Mode);
    } catch {}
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

  useEffect(() => {
    const onChanged = () => void load();
    const onFocus = () => void load();
    window.addEventListener(WAITING_EVENT, onChanged);
    window.addEventListener("flow-chats-changed", onChanged);
    window.addEventListener("focus", onFocus);
    const t = setInterval(onFocus, 60000);
    return () => {
      window.removeEventListener(WAITING_EVENT, onChanged);
      window.removeEventListener("flow-chats-changed", onChanged);
      window.removeEventListener("focus", onFocus);
      clearInterval(t);
    };
  }, [load]);

  async function resendVerify() {
    setVerifyBusy(true);
    setVerifyMsg("");
    try {
      const r = await api.resendVerification();
      if (r.status === "already_verified") {
        setEmailVerified(true);
        setVerifyMsg("Your email is already verified.");
      } else {
        setVerifyMsg("New link sent. Check your inbox.");
      }
    } catch (e) {
      setVerifyMsg(userActionFor(e));
    } finally {
      setVerifyBusy(false);
    }
  }

  function persistLocal(m: Mode) {
    try {
      localStorage.setItem("flow_mode", m);
    } catch {}
  }

  function applyMode(next: Mode) {
    if (next === "full" && mode !== "full") {
      // confirm on home? skip; just set
    }
    setMode(next);
    persistLocal(next);
    setModeMenuOpen(false);
  }

  async function uploadFiles(files: FileList | File[]) {
    const list = Array.from(files);
    if (!list.length) return;
    // Create a chat first, then upload.
    try {
      const c = await agentApi.createChat({ title: "New conversation", mode, plan: false });
      const chatId = c.id;
      setAttached((prev) => [...prev]);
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
        } catch {
          setAttached((prev) =>
            prev.map((x) =>
              x.id === tmpId ? { ...x, uploading: false, error: "Upload failed" } : x,
            ),
          );
        }
      }
      localStorage.setItem("flow_active_chat", chatId);
      // navigate to chat with this chat
      const q = text.trim()
        ? `?c=${chatId}&draft=${encodeURIComponent(text.trim())}&send=1`
        : `?c=${chatId}`;
      router.push(`/chat${q}`);
    } catch {
      // ignore
    }
  }

  async function startTask(e?: React.FormEvent) {
    e?.preventDefault();
    const q = text.trim();
    const readyFiles = attached.filter((f) => !f.uploading && !f.error && !f.id.startsWith("tmp-"));
    if (!q && !readyFiles.length) return;
    if (readyFiles.length > 0) {
      // files already uploaded to a chat; navigate handled in uploadFiles
      return;
    }
    router.push(`/chat?draft=${encodeURIComponent(q)}&send=1`);
  }

  const shown = waiting.slice(0, 3);
  const recent = chats.slice(0, 4);

  return (
    <div className="home-canvas">
      <header className="home-hello">
        <span className="eyebrow">{today || "\u00a0"}</span>
        <h1>{hour === null ? "Hello" : `${greetingFor(hour)}${name ? `, ${name}` : ""}`}</h1>
        <p>
          {setupDone
            ? "Ask Flow to do something. Or check what waits for your decision."
            : "New company. Flow will help you set up first, step by step."}
        </p>
      </header>

      <form className="composer home-composer" onSubmit={startTask}>
        <textarea
          ref={taRef}
          rows={1}
          value={text}
          onChange={(e) => setText(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter" && !e.shiftKey) {
              e.preventDefault();
              void startTask();
            }
          }}
          placeholder="Tell Flow what to do…"
          aria-label="Tell Flow what to do"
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
              className="mode-btn"
              onClick={() => setModeMenuOpen((o) => !o)}
              aria-haspopup="menu"
              aria-expanded={modeMenuOpen}
              aria-label={`Access level: ${mode}`}
              title="Access level"
            >
              {(() => {
                const M = MODES.find((m) => m.id === mode) ?? MODES[0]!;
                const Icon = M.icon;
                return <Icon width={14} height={14} />;
              })()}
              <span>{MODES.find((m) => m.id === mode)?.label ?? "Ask before changes"}</span>
              <IconChevron width={12} height={12} />
            </button>
            {modeMenuOpen && (
              <div className="mode-menu" role="menu" aria-label="Access level">
                <div className="mode-menu-head">Access level</div>
                {MODES.map((m) => {
                  const selected = mode === m.id;
                  const Icon = m.icon;
                  return (
                    <button
                      key={m.id}
                      type="button"
                      className={`mode-option${selected ? " selected" : ""}`}
                      role="menuitemradio"
                      aria-checked={selected}
                      onClick={() => applyMode(m.id)}
                    >
                      <span className="mode-option-icon">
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
              </div>
            )}
          </div>
          <span className="composer-hint">Reads first. Changes wait for your OK.</span>
          <button
            type="submit"
            className="send-btn"
            disabled={!text.trim() && attached.length === 0}
            title="Send"
            aria-label="Send"
          >
            <IconSend width={17} height={17} />
          </button>
        </div>
      </form>

      {!emailVerified && (
        <div className="home-verify" role="status">
          <span className="home-verify-icon">
            <IconShield width={16} height={16} />
          </span>
          <span className="home-verify-main">
            <b>Check your email</b>
            <span>
              {verifyMsg || "Verify your email to keep your account safe. The link works once."}
            </span>
          </span>
          <button
            type="button"
            className="ghost btn-sm"
            disabled={verifyBusy}
            onClick={() => void resendVerify()}
          >
            {verifyBusy ? "Sending…" : "Send again"}
          </button>
        </div>
      )}

      <div className="starters home-starters">
        {(setupDone ? STARTERS : SETUP_STARTERS).map((s) => (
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

      {error && (
        <div className="error home-error" role="alert">
          {error}{" "}
          <button type="button" className="quiet btn-sm" onClick={() => void load()}>
            Try again
          </button>
        </div>
      )}

      {!loading && waiting.length > 0 && (
        <section className="home-wait" aria-label="Waiting for you">
          <div className="home-section-head">
            <div>
              <span className="eyebrow">Needs you</span>
              <h2>
                {waiting.length} {waiting.length === 1 ? "thing waits" : "things wait"} for you
              </h2>
            </div>
            <Link className="ghost btn-sm home-see-all" href="/waiting">
              Open Waiting
            </Link>
          </div>
          <div className="home-wait-list">
            {shown.map((it) => (
              <Link key={it.key} href={waitingHref(it.key)} className={`home-wait-row ${it.kind}`}>
                <span className="home-wait-icon">{kindIcon(it.kind)}</span>
                <span className="home-wait-main">
                  <span className="home-wait-title">{it.title}</span>
                  <span className="home-wait-desc">{it.desc}</span>
                  <span className="home-wait-meta">
                    {itemKindLabel(it.kind)}
                    {it.when ? ` · ${whenShort(it.when)}` : ""}
                  </span>
                </span>
                <IconChevron width={15} height={15} />
              </Link>
            ))}
          </div>
          {waiting.length > shown.length && (
            <Link className="home-more" href="/waiting">
              View all {waiting.length} →
            </Link>
          )}
        </section>
      )}

      {!loading && waiting.length === 0 && !error && (
        <div className="home-clear">
          <span className="home-clear-icon">
            <IconClock width={16} height={16} />
          </span>
          <span>
            {setupDone
              ? "All clear. Nothing waits for your decision."
              : "Nothing waits yet. A new company has no bills or pay runs. Finish setup first."}
          </span>
        </div>
      )}

      {recent.length > 0 && (
        <section className="home-recent" aria-label="Recent chats">
          <div className="home-section-head">
            <div>
              <span className="eyebrow">Recent chats</span>
            </div>
            <Link className="home-more-inline" href="/chat">
              New chat
            </Link>
          </div>
          <div className="home-recent-list">
            {recent.map((c) => (
              <Link key={c.id} href={`/chat?c=${c.id}`} className="home-recent-row">
                <span className="home-recent-icon">
                  <IconBot width={15} height={15} />
                </span>
                <span className="home-recent-title">{c.title || "New conversation"}</span>
                <span className="row-when">{whenShort(c.updated_at ?? c.created_at)}</span>
              </Link>
            ))}
          </div>
        </section>
      )}

      {!setupDone && (
        <Link href="/onboarding" className="home-setup">
          <span className="home-setup-icon">
            <IconSpark width={16} height={16} />
          </span>
          <span className="home-setup-main">
            <b>Finish setting up Flow</b>
            <span>Add your company details, country, and the parts you need.</span>
          </span>
          <IconChevron width={15} height={15} />
        </Link>
      )}
    </div>
  );
}
