"use client";

import { Suspense, useState } from "react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { userActionFor, api, saveSession } from "../lib/api";

export default function AuthScreen({ mode }: { mode: "login" | "signup" }) {
  return (
    <Suspense fallback={<main className="center"><div className="card"><p className="muted">Loading…</p></div></main>}>
      <AuthInner mode={mode} />
    </Suspense>
  );
}

function AuthInner({ mode }: { mode: "login" | "signup" }) {
  const router = useRouter();
  const params = useSearchParams();
  const next = params.get("next") ?? "";
  const [company, setCompany] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [country, setCountry] = useState("");
  const [currency, setCurrency] = useState("");
  const [name, setName] = useState("");
  const [orgType, setOrgType] = useState("");
  const [location, setLocation] = useState("");
  const [timezone, setTimezone] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const qs = next ? `?next=${encodeURIComponent(next)}` : "";

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    setBusy(true);
    try {
      const out = mode === "login"
        ? await api.login(email, password)
        : await api.signup({ company_name: company, email, password, name, country, currency, org_type: orgType, timezone, location });
      saveSession(out);
      if (!out.tenant_id) {
        router.push("/organizations/new");
      } else if (next.startsWith("/") && !next.startsWith("//") && next !== "/" && next !== "/login" && next !== "/signup") {
        router.push(next);
      } else if (mode === "signup") {
        router.push("/onboarding");
      } else {
        router.push(localStorage.getItem("flow_open_chat") === "1" ? "/chat" : "/home");
      }
    } catch (err: any) {
      setError(err?.status === 401 ? "Email or password is wrong. Try again." : userActionFor(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <main className="auth">
      <section className="auth-brand" aria-hidden>
        <div className="auth-logo">
          <span className="brand-mark">F</span>
          <span className="auth-logo-name">Flow</span>
        </div>
        <div className="auth-pitch">
          <h1>Work done by agents.<br />Approved by people.</h1>
          <p>Payroll, people, money, and the books — one workspace. Flow reads and drafts. It brings the result to you. Nothing changes without your OK.</p>
        </div>
        <ul className="auth-points">
          <li><b>One inbox.</b> What waits for you, newest first.</li>
          <li><b>One decision.</b> Review the result. Approve or reject.</li>
          <li><b>One record.</b> Every action kept for the audit log.</li>
        </ul>
        <p className="auth-foot">HR · Payroll · Accounting</p>
      </section>

      <section className="auth-pane">
        <form className="auth-card" onSubmit={submit}>
          <div className="auth-mobile">
            <span className="brand-mark">F</span>
            <span style={{ fontWeight: 650, letterSpacing: "-0.02em" }}>Flow</span>
          </div>
          <h2>{mode === "login" ? "Welcome back" : "Create your workspace"}</h2>
          <p className="auth-sub">
            {mode === "login"
              ? "Sign in to see what Flow has ready for you."
              : "Create your workspace. Only the name is required. You can add details later."}
          </p>

          <div className="seg">
            <Link href={`/login${qs}`} className={mode === "login" ? "on" : ""} style={{ display: "grid", placeItems: "center", textDecoration: "none" }}>Log in</Link>
            <Link href={`/signup${qs}`} className={mode === "signup" ? "on" : ""} style={{ display: "grid", placeItems: "center", textDecoration: "none" }}>Sign up</Link>
          </div>

          {mode === "signup" && (
            <>
              <label htmlFor="auth-company">Organization name</label>
              <input id="auth-company" value={company} onChange={(e) => setCompany(e.target.value)} required placeholder="Acme Inc" />
              <div className="form-grid-2">
                <div>
                  <label htmlFor="auth-type">Type of organization</label>
                  <input id="auth-type" list="auth-type-list" value={orgType} onChange={(e) => setOrgType(e.target.value)} placeholder="Company, NGO, school…" maxLength={80} />
                  <datalist id="auth-type-list">
                    <option value="Company" /><option value="NGO" /><option value="School" /><option value="Charity" /><option value="Cooperative" /><option value="Government body" /><option value="Partnership" />
                  </datalist>
                </div>
                <div>
                  <label htmlFor="auth-name">Your name</label>
                  <input id="auth-name" value={name} onChange={(e) => setName(e.target.value)} placeholder="Optional" />
                </div>
              </div>
              <div className="form-grid-2">
                <div>
                  <label htmlFor="auth-country">Jurisdiction (country code)</label>
                  <input id="auth-country" list="auth-country-list" value={country} onChange={(e) => setCountry(e.target.value.toUpperCase())} placeholder="GM, US, GB…" maxLength={2} />
                  <datalist id="auth-country-list">
                    <option value="GM">Gambia</option><option value="US">United States</option><option value="GB">United Kingdom</option><option value="KE">Kenya</option><option value="TZ">Tanzania</option><option value="NG">Nigeria</option><option value="GH">Ghana</option><option value="ZA">South Africa</option><option value="CA">Canada</option><option value="AU">Australia</option><option value="DE">Germany</option><option value="FR">France</option><option value="IN">India</option><option value="AE">United Arab Emirates</option>
                  </datalist>
                </div>
                <div>
                  <label htmlFor="auth-currency">Default currency</label>
                  <input id="auth-currency" value={currency} onChange={(e) => setCurrency(e.target.value.toUpperCase())} placeholder="USD, GMD, GBP…" maxLength={3} />
                </div>
              </div>
              <div className="form-grid-2">
                <div>
                  <label htmlFor="auth-location">Location</label>
                  <input id="auth-location" value={location} onChange={(e) => setLocation(e.target.value)} placeholder="City or region" maxLength={200} />
                </div>
                <div>
                  <label htmlFor="auth-tz">Time zone</label>
                  <input id="auth-tz" list="auth-tz-list" value={timezone} onChange={(e) => setTimezone(e.target.value)} placeholder="Africa/Banjul" maxLength={64} />
                  <datalist id="auth-tz-list">
                    <option value="UTC" /><option value="Africa/Banjul" /><option value="Africa/Lagos" /><option value="Africa/Nairobi" /><option value="Africa/Dar_es_Salaam" /><option value="Africa/Johannesburg" /><option value="Europe/London" /><option value="Europe/Paris" /><option value="America/New_York" /><option value="America/Los_Angeles" /><option value="Asia/Dubai" /><option value="Asia/Singapore" /><option value="Australia/Sydney" />
                  </datalist>
                </div>
              </div>
            </>
          )}

          <label htmlFor="auth-email">Email</label>
          <input id="auth-email" type="email" value={email} onChange={(e) => setEmail(e.target.value)} required placeholder="you@example.org" autoComplete="email" />
          <label htmlFor="auth-password">Password</label>
          <input id="auth-password" type="password" value={password} onChange={(e) => setPassword(e.target.value)} required placeholder="At least 10 characters" autoComplete={mode === "login" ? "current-password" : "new-password"} />

          {error && <div className="error" role="alert" style={{ marginTop: 14 }}>{error}</div>}

          <button className="primary auth-submit" disabled={busy}>
            {busy ? "Working…" : mode === "login" ? "Log in" : "Create organisation"}
          </button>
          <p className="auth-note">
            Flow never approves its own work. Money and changes wait for a person to sign off.
          </p>
          <p className="auth-note" style={{ marginTop: 10 }}>
            <Link href="/">← Back to flow home</Link>
          </p>
        </form>
      </section>
    </main>
  );
}
