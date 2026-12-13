"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { api, saveSession, ApiError } from "../lib/api";

export default function Home() {
  const router = useRouter();
  const [mode, setMode] = useState<"login" | "signup">("login");
  const [company, setCompany] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [name, setName] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    setBusy(true);
    try {
      const out = mode === "login"
        ? await api.login(email, password)
        : await api.signup(company, email, password, name);
      saveSession(out);
      router.push(localStorage.getItem("flow_open_chat") === "0" ? "/dashboard" : "/chat");
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Request failed");
    } finally {
      setBusy(false);
    }
  }

  return (
    <main className="center">
      <form className="card" onSubmit={submit}>
        <div className="row" style={{ gap: 10 }}>
          <span className="brand-mark">F</span>
          <div>
            <h1 style={{ margin: 0, fontSize: 20 }}>Flow</h1>
            <p className="muted" style={{ margin: 0, fontSize: 13 }}>Agentic ERP — HR &amp; payroll, accounting &amp; finance.</p>
          </div>
        </div>
        <div className="seg">
          <button type="button" className={mode === "login" ? "on" : ""} onClick={() => setMode("login")}>Log in</button>
          <button type="button" className={mode === "signup" ? "on" : ""} onClick={() => setMode("signup")}>Sign up</button>
        </div>
        {mode === "signup" && (
          <>
            <label>Company name</label>
            <input value={company} onChange={(e) => setCompany(e.target.value)} required placeholder="Acme Inc" />
            <label>Your name</label>
            <input value={name} onChange={(e) => setName(e.target.value)} placeholder="Optional" />
          </>
        )}
        <label>Email</label>
        <input type="email" value={email} onChange={(e) => setEmail(e.target.value)} required placeholder="you@company.com" />
        <label>Password</label>
        <input type="password" value={password} onChange={(e) => setPassword(e.target.value)} required placeholder="At least 10 characters" />
        {error && <div className="error">{error}</div>}
        <button className="primary" disabled={busy} style={{ width: "100%", marginTop: 16 }}>
          {busy ? "Working…" : mode === "login" ? "Log in" : "Create company"}
        </button>
        <p className="muted" style={{ fontSize: 13, marginTop: 12 }}>
          After sign-up, install the US pack from the dashboard to seed accounts, pay elements, and tax rules.
        </p>
      </form>
    </main>
  );
}
