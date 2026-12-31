"use client";

import { useEffect, useRef, useState } from "react";

// ---------- promise helpers ----------
// A page can ask a question with one await, without keeping dialog state for
// every action: `if (!(await askConfirm({...}))) return;`

export type AskBase = {
  title: string;
  text: string;
  confirmLabel?: string;
  danger?: boolean;
};

/** One free-text field: a code, a number, a short answer. */
export type InputField = {
  label: string;
  defaultValue?: string;
  minLength?: number;
  maxLength?: number;
  /** Digits only (a code, a percent). */
  numeric?: boolean;
  /** Highest allowed value when numeric. */
  max?: number;
};

export type AskRequest =
  | ({ kind: "confirm"; requireText?: string } & AskBase)
  | ({ kind: "reason"; minLength?: number } & AskBase)
  | ({ kind: "text"; input: InputField } & AskBase);

/** True when the typed value is allowed by the field rules. */
export function inputAllows(value: string, f: InputField): boolean {
  const s = value.trim();
  if (s.length < (f.minLength ?? 1)) return false;
  if (s.length > (f.maxLength ?? 2000)) return false;
  if (f.numeric && !/^\d+$/.test(s)) return false;
  if (f.numeric && f.max !== undefined && Number(s) > f.max) return false;
  return true;
}

type Host = (req: AskRequest) => Promise<string | null>;
let host: Host | null = null;

/** Asked only when a <DialogHost /> is mounted; otherwise the answer is "no". */
export function askConfirm(opts: AskBase & { requireText?: string }): Promise<boolean> {
  if (!host) return Promise.resolve(false);
  return host({ kind: "confirm", ...opts }).then((v) => v !== null);
}

/** Resolves the typed reason, or null when the person cancels. */
export function askReason(opts: AskBase & { minLength?: number }): Promise<string | null> {
  if (!host) return Promise.resolve(null);
  return host({ kind: "reason", ...opts });
}

/**
 * Resolves a short typed value (a code, a number), or null on cancel. When
 * the app shell is not on the page, the answer is null: the caller then falls
 * back to its own message instead of acting on a guess.
 */
export function askText(opts: AskBase & { input: InputField }): Promise<string | null> {
  if (!host) return Promise.resolve(null);
  return host({ kind: "text", ...opts });
}

/** Mount once per app page. Draws whatever a page asked for. */
export function DialogHost() {
  const [req, setReq] = useState<AskRequest | null>(null);
  const resolveRef = useRef<((v: string | null) => void) | null>(null);

  useEffect(() => {
    host = (r) =>
      new Promise<string | null>((resolve) => {
        resolveRef.current = resolve;
        setReq(r);
      });
    return () => {
      host = null;
    };
  }, []);

  function finish(value: string | null) {
    const resolve = resolveRef.current;
    resolveRef.current = null;
    setReq(null);
    resolve?.(value);
  }

  return (
    <ConfirmDialog
      open={req !== null}
      title={req?.title ?? ""}
      text={req?.text ?? ""}
      confirmLabel={req?.confirmLabel}
      danger={req?.danger}
      requireText={req?.kind === "confirm" ? req.requireText : undefined}
      requireReason={req?.kind === "reason"}
      input={req?.kind === "text" ? req.input : undefined}
      onCancel={() => finish(null)}
      onConfirm={(value) => finish(req && req.kind !== "confirm" ? value : "ok")}
    />
  );
}

export type ConfirmDialogProps = {
  open: boolean;
  title: string;
  text: string;
  /** Button label for the action. Default "Confirm". */
  confirmLabel?: string;
  /** Use the danger colour for the confirm button. */
  danger?: boolean;
  /** When set, the person must type this exact word to confirm. */
  requireText?: string;
  /** When true, show a reason box and require at least 5 characters. */
  requireReason?: boolean;
  /** When set, show one text field with these rules. */
  input?: InputField;
  /** Show progress and block a second click. */
  busy?: boolean;
  onCancel: () => void;
  onConfirm: (reason: string) => void;
};

// ConfirmDialog replaces window.confirm and window.prompt for actions that
// change money, access, or a company state. It keeps focus inside the dialog,
// closes on Escape, and says what will happen before the button is pressed.
export default function ConfirmDialog({
  open,
  title,
  text,
  confirmLabel = "Confirm",
  danger = false,
  requireText,
  requireReason = false,
  input,
  busy = false,
  onCancel,
  onConfirm,
}: ConfirmDialogProps) {
  const [typed, setTyped] = useState("");
  const [reason, setReason] = useState("");
  const [field, setField] = useState("");
  const cardRef = useRef<HTMLDivElement>(null);
  const firstRef = useRef<HTMLElement | null>(null);

  // Reset the fields each time the dialog opens, and move focus into it.
  useEffect(() => {
    if (!open) return;
    setTyped("");
    setReason("");
    setField(input?.defaultValue ?? "");
    const t = window.setTimeout(() => {
      (firstRef.current ?? cardRef.current)?.focus();
    }, 0);
    return () => window.clearTimeout(t);
  }, [open, input?.defaultValue]);

  // Escape closes; Tab stays inside the card.
  useEffect(() => {
    if (!open) return;
    function onKey(e: KeyboardEvent) {
      if (e.key === "Escape") {
        e.preventDefault();
        if (!busy) onCancel();
        return;
      }
      if (e.key !== "Tab") return;
      const card = cardRef.current;
      if (!card) return;
      const items = Array.from(
        card.querySelectorAll<HTMLElement>(
          'button, [href], input, select, textarea, [tabindex]:not([tabindex="-1"])',
        ),
      ).filter((el) => !el.hasAttribute("disabled"));
      if (items.length === 0) return;
      const first = items[0];
      const last = items[items.length - 1];
      if (e.shiftKey && document.activeElement === first) {
        e.preventDefault();
        last.focus();
      } else if (!e.shiftKey && document.activeElement === last) {
        e.preventDefault();
        first.focus();
      }
    }
    document.addEventListener("keydown", onKey);
    return () => document.removeEventListener("keydown", onKey);
  }, [open, onCancel, busy]);

  if (!open) return null;

  const textOK = !requireText || typed.trim() === requireText;
  const reasonOK = !requireReason || reason.trim().length >= 5;
  const fieldOK = !input || inputAllows(field, input);
  const ready = textOK && reasonOK && fieldOK && !busy;
  // The caller gets whichever field was shown; "ok" means a plain confirm.
  const value = input ? field.trim() : reason.trim();

  return (
    <div
      className="modal-overlay"
      onClick={() => {
        if (!busy) onCancel();
      }}
    >
      <div
        ref={cardRef}
        className="modal-card"
        tabIndex={-1}
        role="alertdialog"
        aria-modal="true"
        aria-labelledby="confirm-title"
        aria-describedby="confirm-text"
        onClick={(e) => e.stopPropagation()}
      >
        <h2 id="confirm-title">{title}</h2>
        <p id="confirm-text" className="modal-text">
          {text}
        </p>

        {requireText && (
          <label style={{ display: "block", marginTop: 12 }}>
            Type {requireText} to confirm
            <input
              ref={(el) => {
                firstRef.current = el;
              }}
              value={typed}
              onChange={(e) => setTyped(e.target.value)}
              autoComplete="off"
              aria-required="true"
              disabled={busy}
            />
          </label>
        )}

        {requireReason && (
          <label style={{ display: "block", marginTop: 12 }}>
            Reason (at least 5 characters, saved in the audit log)
            <textarea
              ref={(el) => {
                firstRef.current = el;
              }}
              value={reason}
              onChange={(e) => setReason(e.target.value)}
              rows={3}
              aria-required="true"
              disabled={busy}
            />
          </label>
        )}

        {input && (
          <label style={{ display: "block", marginTop: 12 }}>
            {input.label}
            <input
              ref={(el) => {
                firstRef.current = el;
              }}
              value={field}
              onChange={(e) => setField(e.target.value)}
              inputMode={input.numeric ? "numeric" : undefined}
              pattern={input.numeric ? "[0-9]*" : undefined}
              autoComplete="off"
              aria-required="true"
              disabled={busy}
            />
          </label>
        )}

        <div className="modal-actions">
          <button type="button" className="ghost" onClick={onCancel} disabled={busy}>
            Cancel
          </button>
          <button
            type="button"
            className={danger ? "danger" : "primary"}
            onClick={() => onConfirm(value)}
            disabled={!ready}
          >
            {busy ? "Working…" : confirmLabel}
          </button>
        </div>
      </div>
    </div>
  );
}
