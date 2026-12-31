// k6 load test: signup -> login -> list employees -> pay run list -> logout.
// Usage:
//   k6 run -e BASE_URL=https://api.staging.example tests/load/k6/api.js
// Small org baseline (10 tenants, 10-100 users): p95 < 300ms, 0 errors.
// Mid tier (10,000 tenants simulated): raise VUS via -e VUS=200, -e DURATION=15m.
import http from "k6/http";
import { check, sleep } from "k6";
import { Trend, Rate } from "k6/metrics";

const BASE = __ENV.BASE_URL || "http://localhost:8080";
const VUS = Number(__ENV.VUS || 20);
const DURATION = __ENV.DURATION || "2m";

const loginLatency = new Trend("login_latency", true);
const apiErrors = new Rate("api_errors");

export const options = {
  scenarios: {
    steady: { executor: "constant-vus", vus: VUS, duration: DURATION },
  },
  thresholds: {
    http_req_failed: ["rate<0.01"],
    http_req_duration: ["p(95)<300"],
    api_errors: ["rate<0.01"],
  },
};

export default function () {
  const suffix = `${__VU}-${__ITER}-${Date.now()}`;
  const email = `load+${suffix}@example.test`;
  const password = "LoadTestPass123!";

  const signup = http.post(
    `${BASE}/v1/auth/signup`,
    JSON.stringify({ name: "Load User", email, password }),
    { headers: { "Content-Type": "application/json" } },
  );
  check(signup, { "signup 201": (r) => r.status === 201 });
  if (signup.status !== 201) { apiErrors.add(1); sleep(1); return; }

  const login = http.post(
    `${BASE}/v1/auth/login`,
    JSON.stringify({ email, password }),
    { headers: { "Content-Type": "application/json" } },
  );
  loginLatency.add(login.timings.duration);
  check(login, { "login 200": (r) => r.status === 200 });
  if (login.status !== 200) { apiErrors.add(1); sleep(1); return; }
  const token = login.json("token");
  const headers = { headers: { Authorization: `Bearer ${token}` } };

  const list = http.get(`${BASE}/v1/employees`, headers);
  check(list, { "employees 200": (r) => r.status === 200 });
  if (list.status !== 200) apiErrors.add(1);

  const pays = http.get(`${BASE}/v1/pay-runs`, headers);
  check(pays, { "pay-runs 200": (r) => r.status === 200 });
  if (pays.status !== 200) apiErrors.add(1);

  const out = http.post(`${BASE}/v1/auth/logout`, "{}", headers);
  check(out, { "logout 200": (r) => r.status === 200 });
  sleep(1);
}
