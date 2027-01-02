"use client";

// Public invitation landing page. Existing accounts sign in and join;
// new accounts are created only here, when the invitation is accepted.

import { useEffect, useState } from "react";
import Link from "next/link";
import { api, saveSession, token as storedToken, userActionFor } from "../../../lib/api";

export default function InviteClient({ token }: { token: string }) {
  const [preview, setPreview] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState("");
  const [signedIn, setSignedIn] = useState(false);
  const [meEmail, setMeEmail] = useState("");
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [busy, setBusy] = useState("");
  const [error, setError] = useState("");
  const [done, setDone] = useState("");

  useEffect(() => {
    let live = true;
    async function load() {
      try {
        const p = await api.invitePreview(token);
        if (!live) return;
        setPreview(p);
        setEmail(p.email ?? "");
        if (storedToken()) {
          try {
            const m = await api.me();
            if (!live) return;
            setSignedIn(true);
            setMeEmail(m.email ?? "");
          } catch {
            /* expired session */
          }
        }
      } catch (e: any) {
        if (live)
          setLoadError(
            e?.status === 404
              ? "This invitation link is not valid. Ask for a new invitation."
              : userActionFor(e),
          );
      } finally {
        if (live) setLoading(false);
      }
    }
    void load();
    return () => {
      live = false;
    };
  }, [token]);

  const nextPath = `/invite/${encodeURIComponent(token)}`;

  async function accept(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    setBusy("accept");
    try {
      const out = await api.acceptInvite(
        token,
        signedIn ? {} : { name: name.trim(), email: email.trim(), password },
      );
      if (out.token) saveSession(out);
      else if (out.tenant_id) localStorage.setItem("xeem_tenant", out.tenant_id);
      localStorage.removeItem("xeem_active_chat");
      setDone(
        out.new_account
          ? "Your account is ready. Taking you to your organization…"
          : "You joined the organization. Taking you there now…",
      );
      window.setTimeout(() => window.location.assign("/home"), 500);
    } catch (err: any) {
      if (err?.status === 409 && /already have a Xeem account/i.test(err?.message ?? "")) {
        setError("This email already has a Xeem account. Sign in to accept the invitation.");
      } else if (err?.status === 409 && /already a member/i.test(err?.message ?? "")) {
        setError("You are already a member of this organization.");
      } else {
        setError(userActionFor(err));
      }
      setBusy("");
    }
  }

  async function decline() {
    setError("");
    setBusy("decline");
    try {
      await api.declineInvite(token);
      setPreview((p: any) => ({ ...p, status: "declined" }));
      setDone("You declined the invitation. You can close this page.");
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }

  const status = preview?.status ?? "";
  const pending = status === "pending";
  const emailMismatch =
    signedIn && preview?.email && meEmail && preview.email.toLowerCase() !== meEmail.toLowerCase();

  return (
    <main className="invite-shell">
      <div className="invite-top">
        <Link href="/" className="brand-lockup" style={{ textDecoration: "none" }}>
          <span className="brand-mark">F</span>
          <span className="brand-name">Xeem</span>
        </Link>
      </div>
      <section className="invite-card" aria-live="polite">
        {loading ? (
          <p className="muted" style={{ margin: 0 }}>
            Loading your invitation…
          </p>
        ) : loadError ? (
          <>
            <span className="eyebrow">Invitation</span>
            <h1>We could not open this invitation</h1>
            <p className="invite-sub">{loadError}</p>
            <div className="invite-actions">
              <Link href="/login" className="ghost">
                Sign in
              </Link>
              <Link href="/" className="ghost">
                Go to Xeem home
              </Link>
            </div>
          </>
        ) : preview ? (
          <>
            <span className="eyebrow">Organization invitation</span>
            <h1>Join {preview.org_name}</h1>
            <p className="invite-sub">
              You were invited as <b>{preview.role_label}</b>
              {preview.org_type ? ` · ${preview.org_type}` : ""}.
              {preview.kind === "email" && preview.email ? (
                <>
                  {" "}
                  This invitation is for <b>{preview.email}</b>.
                </>
              ) : (
                " This is a shareable invitation link."
              )}
            </p>

            {error && (
              <div className="error" role="alert" style={{ marginBottom: 12 }}>
                {error}
              </div>
            )}
            {done && (
              <div className="result-banner" role="status" style={{ marginBottom: 12 }}>
                {done}
              </div>
            )}

            {!pending ? (
              <>
                <div className="invite-status">
                  {status === "accepted" || status === "exhausted"
                    ? "This invitation was already used."
                    : status === "declined"
                      ? "You declined this invitation."
                      : status === "revoked"
                        ? "This invitation was cancelled by an administrator."
                        : status === "expired"
                          ? "This invitation has expired."
                          : "This invitation is no longer active."}
                </div>
                <div className="invite-actions">
                  <Link href={storedToken() ? "/home" : "/login"} className="primary">
                    {storedToken() ? "Open Xeem" : "Sign in"}
                  </Link>
                  <Link href="/" className="ghost">
                    Xeem home
                  </Link>
                </div>
              </>
            ) : signedIn ? (
              emailMismatch ? (
                <>
                  <div className="invite-note">
                    You are signed in as <b>{meEmail}</b>. This invitation is for{" "}
                    <b>{preview.email}</b>. Sign in with that email to accept it.
                  </div>
                  <div className="invite-actions">
                    <Link href={`/login?next=${encodeURIComponent(nextPath)}`} className="primary">
                      Sign in with another account
                    </Link>
                  </div>
                </>
              ) : (
                <>
                  <div className="invite-note">
                    Signed in as <b>{meEmail || "your Xeem account"}</b>. Accept to join this
                    organization. Your account and other organizations stay the same.
                  </div>
                  <div className="invite-actions">
                    <button
                      type="button"
                      className="primary"
                      disabled={busy !== ""}
                      onClick={(e) => void accept(e as any)}
                    >
                      {busy === "accept" ? "Joining…" : "Accept invitation"}
                    </button>
                    <button
                      type="button"
                      className="ghost"
                      disabled={busy !== ""}
                      onClick={() => void decline()}
                    >
                      {busy === "decline" ? "Declining…" : "Decline"}
                    </button>
                  </div>
                </>
              )
            ) : preview.account_exists ? (
              <>
                <div className="invite-note">
                  This email already has a Xeem account. Sign in to that account to accept this
                  invitation. Xeem never creates a second account for the same email.
                </div>
                <div className="invite-actions">
                  <Link href={`/login?next=${encodeURIComponent(nextPath)}`} className="primary">
                    Sign in to accept
                  </Link>
                  <button
                    type="button"
                    className="ghost"
                    disabled={busy !== ""}
                    onClick={() => void decline()}
                  >
                    {busy === "decline" ? "Declining…" : "Decline"}
                  </button>
                </div>
              </>
            ) : (
              <form className="invite-form" onSubmit={accept}>
                <div>
                  <label htmlFor="inv-name">Your name</label>
                  <input
                    id="inv-name"
                    value={name}
                    onChange={(e) => setName(e.target.value)}
                    placeholder="Awa Jallow"
                    autoComplete="name"
                  />
                </div>
                <div>
                  <label htmlFor="inv-email">Email</label>
                  {preview.email ? (
                    <input
                      id="inv-email"
                      type="email"
                      value={preview.email}
                      readOnly
                      aria-readonly="true"
                    />
                  ) : (
                    <input
                      id="inv-email"
                      type="email"
                      value={email}
                      onChange={(e) => setEmail(e.target.value)}
                      placeholder="you@example.org"
                      required
                      autoComplete="email"
                    />
                  )}
                </div>
                <div>
                  <label htmlFor="inv-pass">Create a password</label>
                  <input
                    id="inv-pass"
                    type="password"
                    value={password}
                    onChange={(e) => setPassword(e.target.value)}
                    placeholder="At least 10 characters"
                    required
                    minLength={10}
                    autoComplete="new-password"
                  />
                </div>
                <p className="invite-note">
                  Create your Xeem account to join this organization. The person who invited you
                  will see your name and email in the member list.
                </p>
                <div className="invite-actions">
                  <button type="submit" className="primary" disabled={busy !== ""}>
                    {busy === "accept" ? "Joining…" : "Create account and join"}
                  </button>
                  <button
                    type="button"
                    className="ghost"
                    disabled={busy !== ""}
                    onClick={() => void decline()}
                  >
                    {busy === "decline" ? "Declining…" : "Decline"}
                  </button>
                </div>
              </form>
            )}

            {pending && !signedIn && !preview.account_exists && (
              <p className="invite-foot">
                Already have a Xeem account?{" "}
                <Link href={`/login?next=${encodeURIComponent(nextPath)}`}>Sign in</Link> to accept.
              </p>
            )}
            {pending && signedIn && (
              <p className="invite-foot">
                <Link href={`/login?next=${encodeURIComponent(nextPath)}`}>
                  Use another account
                </Link>
              </p>
            )}
          </>
        ) : null}
      </section>
      <p className="invite-legal">
        Xeem keeps each organization separate. Your personal account is not tied to one
        organization.
      </p>
    </main>
  );
}
