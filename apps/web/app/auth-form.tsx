"use client";

import { Suspense, useState } from "react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { userActionFor, api, saveSession, API_URL } from "../lib/api";

export default function AuthScreen({ mode }: { mode: "login" | "signup" }) {
  return (
    <Suspense
      fallback={
        <main className="center">
          <div className="card">
            <p className="muted">Loading…</p>
          </div>
        </main>
      }
    >
      <AuthInner mode={mode} />
    </Suspense>
  );
}

function AuthInner({ mode }: { mode: "login" | "signup" }) {
  const router = useRouter();
  const params = useSearchParams();
  const next = params.get("next") ?? "";
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [name, setName] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const qs = next ? `?next=${encodeURIComponent(next)}` : "";

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    setBusy(true);
    try {
      if (mode === "signup" && password !== confirmPassword) {
        setError("Passwords do not match.");
        setBusy(false);
        return;
      }
      const out =
        mode === "login"
          ? await api.login(email, password)
          : await api.signup({ name, email, password });
      saveSession(out);
      if (!out.tenant_id) {
        router.push("/organizations/new");
      } else if (
        next.startsWith("/") &&
        !next.startsWith("//") &&
        next !== "/" &&
        next !== "/login" &&
        next !== "/signup"
      ) {
        router.push(next);
      } else if (mode === "signup") {
        router.push("/onboarding");
      } else {
        router.push(localStorage.getItem("xeem_open_chat") === "1" ? "/chat" : "/home");
      }
    } catch (err: any) {
      if (err?.status === 429) {
        setError("Too many attempts. Please wait a moment and try again.");
      } else {
        setError(
          err?.status === 401 ? "Email or password is wrong. Try again." : userActionFor(err),
        );
      }
    } finally {
      setBusy(false);
    }
  }

  return (
    <main className="auth">
      <section className="auth-brand" aria-hidden>
        <div className="auth-logo">
          <span className="brand-mark">F</span>
          <span className="auth-logo-name">Xeem</span>
        </div>
        <div className="auth-pitch">
          <h1>
            Work done by agents.
            <br />
            Approved by people.
          </h1>
          <p>
            Payroll, people, money, and the books — one workspace. Xeem reads and drafts. It brings
            the result to you. Nothing changes without your OK.
          </p>
        </div>
        <ul className="auth-points">
          <li>
            <b>One inbox.</b> What waits for you, newest first.
          </li>
          <li>
            <b>One decision.</b> Review the result. Approve or reject.
          </li>
          <li>
            <b>One record.</b> Every action kept for the audit log.
          </li>
        </ul>
        <p className="auth-foot">HR · Payroll · Accounting</p>
      </section>

      <section className="auth-pane">
        <form className="auth-card" onSubmit={submit}>
          <div className="auth-mobile">
            <span className="brand-mark">F</span>
            <span style={{ fontWeight: 650, letterSpacing: "-0.02em" }}>Xeem</span>
          </div>
          <h2>{mode === "login" ? "Welcome back" : "Create your workspace"}</h2>
          {mode === "login" && (
            <p className="auth-sub">Sign in to see what Xeem has ready for you.</p>
          )}
          {/* Signup subtitle commented out to keep the form on one screen:
          <p className="auth-sub">Create your workspace. Only the name is required. You can add details later.</p>
          */}

          <div className="seg">
            <Link
              href={`/login${qs}`}
              className={mode === "login" ? "on" : ""}
              style={{ display: "grid", placeItems: "center", textDecoration: "none" }}
            >
              Log in
            </Link>
            <Link
              href={`/signup${qs}`}
              className={mode === "signup" ? "on" : ""}
              style={{ display: "grid", placeItems: "center", textDecoration: "none" }}
            >
              Sign up
            </Link>
          </div>

          {mode === "signup" && (
            <>
              <label htmlFor="auth-name">Full name</label>
              <input
                id="auth-name"
                value={name}
                onChange={(e) => setName(e.target.value)}
                required
                placeholder="Your full name"
                maxLength={120}
                autoComplete="name"
              />
            </>
          )}

          <label htmlFor="auth-email">Email</label>
          <input
            id="auth-email"
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            required
            placeholder="you@example.org"
            autoComplete="email"
          />
          <label htmlFor="auth-password">Password</label>
          <input
            id="auth-password"
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
            placeholder="At least 10 characters"
            autoComplete={mode === "login" ? "current-password" : "new-password"}
          />

          {mode === "signup" && (
            <>
              <label htmlFor="auth-confirm">Confirm password</label>
              <input
                id="auth-confirm"
                type="password"
                value={confirmPassword}
                onChange={(e) => setConfirmPassword(e.target.value)}
                required
                placeholder="Repeat your password"
                autoComplete="new-password"
              />
            </>
          )}

          {error && (
            <div className="error" role="alert" style={{ marginTop: 14 }}>
              {error}
            </div>
          )}
          {!error && params.get("error") && (
            <div className="error" role="alert" style={{ marginTop: 14 }}>
              {params.get("error") === "oidc_no_account"
                ? "No Xeem account exists for that email yet. Ask your admin to add you."
                : params.get("error")?.startsWith("sso_")
                  ? "SSO sign-in did not complete. Check your work email, or ask your admin to check the SSO settings."
                  : "Google sign-in failed. Try again or use your password."}
            </div>
          )}

          {mode === "login" && (
            <button
              type="button"
              className="ghost auth-submit"
              disabled={busy}
              onClick={() => {
                if (!email.trim()) {
                  setError("Enter your work email first, then choose SSO.");
                  return;
                }
                window.location.href = `${API_URL}/v1/auth/sso/start?email=${encodeURIComponent(email.trim())}&next=${encodeURIComponent(next || "/home")}`;
              }}
              style={{ display: "grid", placeItems: "center" }}
            >
              Sign in with SSO
            </button>
          )}

          {mode === "login" && process.env.NEXT_PUBLIC_GOOGLE_LOGIN === "1" && (
            <>
              <a
                className="ghost auth-submit"
                href={`${API_URL}/v1/auth/oidc/login?next=${encodeURIComponent(next || "/home")}`}
                style={{ display: "grid", placeItems: "center", textDecoration: "none" }}
              >
                Continue with Google
              </a>
              <p className="auth-note" style={{ textAlign: "center" }}>
                or use your email
              </p>
            </>
          )}

          <button className="primary auth-submit" disabled={busy}>
            {busy ? "Working…" : mode === "login" ? "Log in" : "Create account"}
          </button>
          <p className="auth-note">
            Xeem never approves its own work. Money and changes wait for a person to sign off.
          </p>
          <p className="auth-note" style={{ marginTop: 10 }}>
            <Link href="/">← Back to Xeem home</Link>
          </p>
        </form>
      </section>
    </main>
  );
}
