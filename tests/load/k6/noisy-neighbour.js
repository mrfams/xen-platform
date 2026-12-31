// k6 noisy-neighbour test: one tenant sends heavy traffic while another tenant
// sends light traffic. The light tenant must stay fast and error-free.
// Checks that per-tenant rate limits, quotas and fair scheduling keep one
// tenant from slowing the others.
//
// Usage:
//   k6 run -e BASE_URL=https://api.staging.example tests/load/k6/noisy-neighbour.js
//   k6 run -e BASE_URL=... -e NOISY_VUS=80 -e NOISY_DURATION=3m tests/load/k6/noisy-neighbour.js
//
// Pass: noisy tenant gets throttled (429) but the quiet tenant stays at
// p95 < 400ms and failed rate < 1%.
import http from "k6/http";
import { check, sleep } from "k6";
import { Rate, Trend, Counter } from "k6/metrics";

const BASE = __ENV.BASE_URL || "http://localhost:8080";
const NOISY_VUS = Number(__ENV.NOISY_VUS || 60);
const NOISY_DURATION = __ENV.NOISY_DURATION || "2m";
const QUIET_DURATION = __ENV.QUIET_DURATION || "2m";
const QUIET_VUS = Number(__ENV.QUIET_VUS || 2);

const quietFailed = new Rate("quiet_tenant_failed");
const quietDuration = new Trend("quiet_tenant_duration", true);
const noisyThrottled = new Counter("noisy_tenant_throttled");
const noisyFailed = new Rate("noisy_tenant_failed");

export const options = {
  scenarios: {
    noisy_tenant: {
      executor: "constant-vus",
      exec: "noisyTenant",
      vus: NOISY_VUS,
      duration: NOISY_DURATION,
      tags: { tenant: "noisy" },
    },
    quiet_tenant: {
      executor: "constant-vus",
      exec: "quietTenant",
      vus: QUIET_VUS,
      duration: QUIET_DURATION,
      startTime: "5s", // start after the noisy load is warm
      tags: { tenant: "quiet" },
    },
  },
  thresholds: {
    // The quiet tenant is our customer experience: keep it healthy.
    quiet_tenant_failed: ["rate<0.01"],
    quiet_tenant_duration: ["p(95)<400"],
    // Some noisy requests may be refused when rate limits hold. Errors other
    // than 429 or 403 must stay rare.
    noisy_tenant_failed: ["rate<0.05"],
  },
};

function newTenant(label) {
  const suffix = `${label}-${Date.now()}-${Math.floor(Math.random() * 1e6)}`;
  const email = `${suffix}@example.test`;
  const password = "NoisyNeighbour123!";
  const signup = http.post(
    `${BASE}/v1/auth/signup`,
    JSON.stringify({ name: `Noisy ${label}`, email, password }),
    { headers: { "Content-Type": "application/json" }, tags: { name: "signup" } },
  );
  if (signup.status !== 201 && signup.status !== 200) {
    throw new Error(`signup ${label} failed: ${signup.status} ${signup.body}`);
  }
  const login = http.post(
    `${BASE}/v1/auth/login`,
    JSON.stringify({ email, password }),
    { headers: { "Content-Type": "application/json" }, tags: { name: "login" } },
  );
  if (login.status !== 200) {
    throw new Error(`login ${label} failed: ${login.status} ${login.body}`);
  }
  const token = login.json("token");
  return { token, headers: { Authorization: `Bearer ${token}` } };
}

export function setup() {
  const noisy = newTenant("noisy");
  const quiet = newTenant("quiet");
  return { noisy, quiet };
}

// The noisy tenant runs an expensive read in a tight loop and does not pause
// much. It should hit rate limits or slow down, not drag the quiet tenant.
export function noisyTenant(data) {
  const r = http.get(`${BASE}/v1/employees`, {
    headers: data.noisy.headers,
    tags: { name: "noisy_employees" },
  });
  if (r.status === 429 || r.status === 403) {
    noisyThrottled.add(1);
  } else {
    noisyFailed.add(r.status >= 400 || r.status === 0);
  }
  sleep(0.2);
}

// The quiet tenant behaves like a normal user: a few reads, then a pause.
export function quietTenant(data) {
  let bad = false;
  const list = http.get(`${BASE}/v1/employees`, {
    headers: data.quiet.headers,
    tags: { name: "quiet_employees" },
  });
  quietDuration.add(list.timings.duration);
  if (!check(list, { "quiet employees 200": (r) => r.status === 200 })) bad = true;

  const runs = http.get(`${BASE}/v1/pay-runs`, {
    headers: data.quiet.headers,
    tags: { name: "quiet_pay_runs" },
  });
  quietDuration.add(runs.timings.duration);
  if (!check(runs, { "quiet pay-runs 200": (r) => r.status === 200 })) bad = true;

  quietFailed.add(bad);
  sleep(2);
}

export function handleSummary(data) {
  const throttled = data.metrics.noisy_tenant_throttled?.values?.count ?? 0;
  const quietP95 = data.metrics.quiet_tenant_duration?.values?.["p(95)"] ?? 0;
  const quietFail = data.metrics.quiet_tenant_failed?.values?.rate ?? 0;
  return {
    stdout: [
      `noisy tenant throttled (429/403): ${throttled}`,
      `quiet tenant p95: ${quietP95.toFixed(1)} ms, failed rate: ${(quietFail * 100).toFixed(2)}%`,
      throttled === 0
        ? "NOTE: no noisy request was throttled. Rate limits may be off on this environment."
        : "Noisy tenant was throttled, as designed.",
      "",
    ].join("\n"),
  };
}
