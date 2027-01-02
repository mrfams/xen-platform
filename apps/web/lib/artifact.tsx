"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { IconExpand, IconShrink, IconX } from "./icons";

// The right-side panel for a result, a bill, a document, or a decision.
// It works like Claude's artifact panel:
// - the user can close it at any time and keep the page under it
// - drag the left edge to make it wider
// - expand it to take the whole area, then come back to the brief or chat
// - Escape closes it (or steps out of expanded first)

const MIN_W = 320;

export default function ArtifactPanel({
  id,
  eyebrow,
  title,
  onClose,
  children,
  wideLabel = "Back to brief",
  className = "",
}: {
  id: string;
  eyebrow: string;
  title?: string;
  onClose: () => void;
  children: React.ReactNode;
  wideLabel?: string;
  className?: string;
}) {
  const panelRef = useRef<HTMLElement>(null);
  const [expanded, setExpanded] = useState(false);
  const [width, setWidth] = useState(0);
  const drag = useRef<{ startX: number; startW: number; right: number; last: number } | null>(null);

  // Restore the last width the user picked for this kind of panel.
  useEffect(() => {
    try {
      const saved = Number(localStorage.getItem(`xeem_artifact_w:${id}`));
      if (Number.isFinite(saved) && saved >= MIN_W && saved <= 1400) setWidth(saved);
    } catch {
      /* ignore storage */
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key !== "Escape" || e.defaultPrevented) return;
      const t = e.target as HTMLElement | null;
      const tag = t?.tagName;
      if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT" || t?.isContentEditable) return;
      if (panelRef.current && t && panelRef.current.contains(t) && tag === "BUTTON") return;
      if (expanded) {
        setExpanded(false);
        return;
      }
      onClose();
    };
    document.addEventListener("keydown", onKey);
    return () => document.removeEventListener("keydown", onKey);
  }, [expanded, onClose]);

  const onResizeStart = useCallback(
    (e: React.PointerEvent) => {
      if (expanded || !panelRef.current) return;
      e.preventDefault();
      const rect = panelRef.current.getBoundingClientRect();
      drag.current = { startX: e.clientX, startW: rect.width, right: rect.right, last: rect.width };
      const panel = panelRef.current;
      const parentW = panel.parentElement?.clientWidth ?? window.innerWidth;
      const maxW = Math.max(MIN_W, Math.min(parentW - 300, window.innerWidth - 280));
      const move = (ev: PointerEvent) => {
        if (!drag.current) return;
        const next = Math.min(
          maxW,
          Math.max(MIN_W, Math.round(drag.current.startW + (drag.current.startX - ev.clientX))),
        );
        drag.current.last = next;
        setWidth(next);
      };
      const up = () => {
        const w = drag.current ? drag.current.last : panel.getBoundingClientRect().width;
        drag.current = null;
        window.removeEventListener("pointermove", move);
        window.removeEventListener("pointerup", up);
        document.body.classList.remove("resizing-panel");
        try {
          localStorage.setItem(`xeem_artifact_w:${id}`, String(Math.round(w)));
        } catch {
          /* ignore */
        }
      };
      document.body.classList.add("resizing-panel");
      window.addEventListener("pointermove", move);
      window.addEventListener("pointerup", up);
    },
    [expanded, id],
  );

  const style: React.CSSProperties =
    width && !expanded ? { ["--artifact-w" as any]: `${width}px` } : {};

  return (
    <aside
      ref={panelRef}
      className={`artifact${expanded ? " expanded" : ""}${className ? ` ${className}` : ""}`}
      style={style}
      aria-label="Details panel"
      tabIndex={-1}
    >
      {!expanded && (
        <div
          className="artifact-resize"
          role="separator"
          aria-orientation="vertical"
          aria-label="Drag to resize panel"
          onPointerDown={onResizeStart}
          onDoubleClick={() => {
            setWidth(0);
            try {
              localStorage.removeItem(`xeem_artifact_w:${id}`);
            } catch {
              /* ignore */
            }
          }}
          title="Drag to resize. Double-click to reset."
        />
      )}
      <header className="artifact-top">
        <div className="artifact-heading">
          <span className="result-eyebrow">{eyebrow}</span>
          {title && <span className="artifact-title">{title}</span>}
        </div>
        <div className="artifact-tools">
          <button
            type="button"
            className="result-close"
            onClick={() => setExpanded((v) => !v)}
            title={expanded ? wideLabel : "Expand to full width"}
            aria-label={expanded ? wideLabel : "Expand panel"}
            aria-pressed={expanded}
          >
            {expanded ? (
              <IconShrink width={14} height={14} />
            ) : (
              <IconExpand width={14} height={14} />
            )}
            <span>{expanded ? wideLabel : "Expand"}</span>
          </button>
          <button
            type="button"
            className="result-close"
            onClick={onClose}
            title="Close panel (Esc)"
            aria-label="Close panel"
          >
            <IconX width={14} height={14} />
            <span>Close</span>
          </button>
        </div>
      </header>
      <div className="artifact-body">{children}</div>
    </aside>
  );
}
