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
  IconSend,
  IconShield,
  IconSpark,
} from "../../../lib/icons";

const STARTERS = [
  "What needs my attention today?",
  "Show open bills and who to pay",
  "Run this month's payroll",
];

// A new company has no history yet. Do not offer reports or comparisons.
// Offer help to settle in: setup, first records, first questions.
const SETUP_STARTERS = ["Help me set up my company", "What should I do first?", "Add my people"];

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

  function startTask(e?: React.FormEvent) {
    e?.preventDefault();
    const q = text.trim();
    if (!q) return;
    router.push(`/chat?draft=${encodeURIComponent(q)}&send=1`);
  }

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
              startTask();
            }
          }}
          placeholder="Tell Flow what to do…"
          aria-label="Tell Flow what to do"
        />
        <div className="composer-bar">
          <span className="composer-hint">Reads first. Changes wait for your OK.</span>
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
