"use client";

// Public landing page for the link in the verification email. The token is
// posted once to /v1/auth/verify. Works signed in or signed out.

import { Suspense, useEffect, useState } from "react";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { api, userActionFor } from "../../lib/api";

function VerifyEmailInner() {
  const params = useSearchParams();
  const tokenFromUrl = (params.get("token") ?? "").trim();
  const [state, setState] = useState<"working" | "ok" | "fail" | "no-token">("working");
  const [error, setError] = useState("");

  useEffect(() => {
    if (!tokenFromUrl) {
      setState("no-token");
      return;
    }
    let live = true;
    (async () => {
      try {
        await api.verifyEmail(tokenFromUrl);
        if (live) setState("ok");
      } catch (e: any) {
        if (!live) return;
        setError(userActionFor(e));
        setState("fail");
      }
    })();
    return () => {
      live = false;
    };
  }, [tokenFromUrl]);

  return (
    <main className="invite-shell">
      <div className="invite-top">
        <Link href="/" className="brand-lockup" style={{ textDecoration: "none" }}>
          <span className="brand-mark">F</span>
          <span className="brand-name">Xeem</span>
        </Link>
      </div>
      <section className="invite-card" aria-live="polite">
        <span className="eyebrow">Email check</span>
        {state === "working" && (
          <>
            <h1>Checking your link</h1>
            <p className="invite-sub">This takes a moment. Keep this page open.</p>
          </>
        )}
        {state === "ok" && (
          <>
            <h1>Your email is verified</h1>
            <p className="invite-sub">
              You can now get Xeem to do work for you. Sign in if you are not already.
            </p>
            <div className="invite-actions">
              <Link href="/home" className="primary">
                Open Xeem
              </Link>
              <Link href="/login" className="ghost">
                Sign in
              </Link>
            </div>
          </>
        )}
        {state === "fail" && (
          <>
            <h1>We could not check this link</h1>
            <p className="invite-sub">{error || "The link may be old or already used."}</p>
            <p className="invite-note">Sign in, then open Account and send a new link.</p>
            <div className="invite-actions">
              <Link href="/login" className="primary">
                Sign in
              </Link>
              <Link href="/" className="ghost">
                Xeem home
              </Link>
            </div>
          </>
        )}
        {state === "no-token" && (
          <>
            <h1>This link has no code</h1>
            <p className="invite-sub">
              Open the full link from your email, or sign in and send a new link from Account.
            </p>
            <div className="invite-actions">
              <Link href="/login" className="primary">
                Sign in
              </Link>
            </div>
          </>
        )}
      </section>
      <p className="invite-legal">
        Xeem only checks your email once. The code stops working after it is used or after 24 hours.
      </p>
    </main>
  );
}

export default function VerifyEmailPage() {
  return (
    <Suspense
      fallback={
        <main className="invite-shell">
          <section className="invite-card">
            <p className="muted" style={{ margin: 0 }}>
              Loading…
            </p>
          </section>
        </main>
      }
    >
      <VerifyEmailInner />
    </Suspense>
  );
}
