#!/usr/bin/env node
// Production/staging synthetic check (items 2.6 and 5.5).
// Runs the golden smoke path against a target API with a synthetic tenant:
//   signup -> health -> me -> logout
// It is safe to run on staging at any time. On production, run only with a
// special synthetic key or during an approved test window.
//
// Usage:
//   SYNTHETIC_BASE_URL=https://api.staging.example node tools/synthetic-check.mjs
// Exit 0 = pass, 1 = fail. Prints one JSON line per step.
const BASE = (process.env.SYNTHETIC_BASE_URL || process.env.FLOW_API_URL || "http://localhost:8080").replace(/\/$/, "");
const stamp = `${Date.now()}-${Math.floor(Math.random() * 1e6)}`;
const email = `synthetic+${stamp}@example.test`;
const password = `Syn-${Math.random().toString(36).slice(2)}-${Date.now()}!`;
let failed = 0;

function log(step, ok, detail) {
  console.log(JSON.stringify({ step, ok, detail }));
  if (!ok) failed++;
}

async function call(method, path, body, token) {
  const headers = { "Content-Type": "application/json" };
  if (token) headers.Authorization = `Bearer ${token}`;
  const res = await fetch(`${BASE}${path}`, {
    method, headers, body: body === undefined ? undefined : JSON.stringify(body),
    signal: AbortSignal.timeout(15000),
  });
  const text = await res.text();
  let json = null;
  try { json = JSON.parse(text); } catch { /* keep null */ }
  return { status: res.status, json, text };
}

try {
  const health = await call("GET", "/healthz");
  log("healthz", health.status === 200, health.status);
  const ready = await call("GET", "/readyz");
  log("readyz", ready.status === 200, ready.status);

  const signup = await call("POST", "/v1/auth/signup", { name: "Synthetic Check", email, password });
  log("signup", signup.status === 201, signup.status);
  let token = signup.json?.token ?? "";
  const login = await call("POST", "/v1/auth/login", { email, password });
  log("login", login.status === 200, login.status);
  token = login.json?.token ?? token;
  if (token) {
    const me = await call("GET", "/v1/me", undefined, token);
    log("me", me.status === 200 && me.json?.user_id, me.status);
    const out = await call("POST", "/v1/auth/logout", {}, token);
    log("logout", out.status === 200, out.status);
  }
} catch (e) {
  log("exception", false, String(e?.message ?? e));
}
console.log(JSON.stringify({ ok: failed === 0, failed, at: new Date().toISOString() }));
process.exit(failed === 0 ? 0 : 1);
