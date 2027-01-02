"use client";

// Waiting: one page for everything that needs a person.
// It only has rows when something really waits. Click a row to open it.

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import {
  fetchWaiting,
  waitingHref,
  itemKindLabel,
  WAITING_EVENT,
  type WaitingItem,
} from "../../../lib/waiting";
import {
  IconAlert,
  IconCheck,
  IconChevron,
  IconClock,
  IconList,
  IconShield,
} from "../../../lib/icons";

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

function kindIcon(kind: WaitingItem["kind"]) {
  if (kind === "alert") return <IconAlert width={16} height={16} />;
  if (kind === "bill" || kind === "billpost") return <IconList width={16} height={16} />;
  return <IconShield width={16} height={16} />;
}

export default function WaitingPage() {
  const router = useRouter();
  const [items, setItems] = useState<WaitingItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  const load = useCallback(async () => {
    setError("");
    try {
      setItems(await fetchWaiting());
    } catch {
      setError("Could not load what waits for you. Try again.");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  useEffect(() => {
    const onChanged = () => void load();
    window.addEventListener(WAITING_EVENT, onChanged);
    window.addEventListener("focus", onChanged);
    return () => {
      window.removeEventListener(WAITING_EVENT, onChanged);
      window.removeEventListener("focus", onChanged);
    };
  }, [load]);

  return (
    <div className="wait-page">
      <div className="rec-head">
        <div>
          <span className="eyebrow">Needs you</span>
          <h1>Waiting for you</h1>
          <p>
            Bills to approve, approved bills to post, alerts, and agent changes that need your OK.
            Each one shows a brief and the full details beside it.
          </p>
        </div>
        <div className="row">
          <button
            type="button"
            className="ghost btn-sm"
            onClick={() => void load()}
            disabled={loading}
          >
            {loading ? "Checking…" : "Refresh"}
          </button>
        </div>
      </div>

      {error && (
        <div className="error" role="alert" style={{ marginBottom: 14 }}>
          {error}{" "}
          <button type="button" className="quiet btn-sm" onClick={() => void load()}>
            Try again
          </button>
        </div>
      )}

      {loading ? (
        <div className="rec-card wait-empty">
          <div className="rec-empty">Checking what waits for you…</div>
        </div>
      ) : items.length === 0 ? (
        <div className="rec-card wait-empty">
          <div className="wait-clear">
            <span className="wait-clear-icon">
              <IconCheck width={20} height={20} />
            </span>
            <b>All clear</b>
            <p>
              Nothing waits for your decision right now. When Xeem prepares a bill, finds an alert,
              or needs your OK for a change, it will show here.
            </p>
            <div className="row" style={{ justifyContent: "center" }}>
              <Link className="ghost btn-sm" href="/home">
                Go to Home
              </Link>
              <button type="button" className="ghost btn-sm" onClick={() => router.push("/chat")}>
                Ask Xeem to do something
              </button>
            </div>
          </div>
        </div>
      ) : (
        <div className="wait-list" role="list">
          {items.map((it) => (
            <Link
              key={it.key}
              href={waitingHref(it.key)}
              className={`wait-row ${it.kind}`}
              role="listitem"
            >
              <span className="wait-row-icon">{kindIcon(it.kind)}</span>
              <span className="wait-row-main">
                <span className="wait-row-title">{it.title}</span>
                <span className="wait-row-desc">{it.desc}</span>
              </span>
              <span className="wait-row-side">
                <span className={`badge ${it.kind === "alert" ? "warn" : "accent"}`}>
                  {itemKindLabel(it.kind)}
                </span>
                {it.when && <span className="row-when">{whenShort(it.when)}</span>}
              </span>
              <IconChevron width={15} height={15} className="wait-row-chev" />
            </Link>
          ))}
        </div>
      )}

      {!loading && items.length > 0 && (
        <p className="rec-foot">
          <IconClock width={12} height={12} style={{ verticalAlign: "-2px", marginRight: 4 }} />
          This list updates as soon as you approve, post, or mark something done.
        </p>
      )}
    </div>
  );
}
