export const API_URL = process.env.NEXT_PUBLIC_API_URL ?? "";

export class ApiError extends Error {
  status: number;
  code: string;
  constructor(status: number, code: string, message: string) {
    super(message);
    this.status = status;
    this.code = code;
  }
}

async function request<T>(path: string, init?: RequestInit, token?: string): Promise<T> {
  const headers: Record<string, string> = { "Content-Type": "application/json" };
  const t = token ?? (typeof window !== "undefined" ? localStorage.getItem("flow_token") ?? "" : "");
  if (t) headers.Authorization = `Bearer ${t}`;
  const res = await fetch(`${API_URL}${path}`, { ...init, headers: { ...headers, ...(init?.headers ?? {}) } });
  const body = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new ApiError(res.status, body?.error?.code ?? "error", body?.error?.message ?? res.statusText);
  }
  return body as T;
}

export type AuthOut = {
  token: string; refresh: string; user_id: string; email: string;
  tenant_id: string; role: string; expires_at: string;
};

export const api = {
  signup: (company_name: string, email: string, password: string, name?: string) =>
    request<AuthOut>("/v1/auth/signup", { method: "POST", body: JSON.stringify({ company_name, email, password, name }) }),
  login: (email: string, password: string) =>
    request<AuthOut>("/v1/auth/login", { method: "POST", body: JSON.stringify({ email, password }) }),
  me: () => request<{ user_id: string; tenant_id: string; role: string }>("/v1/me"),
  tenants: () => request<Array<{ tenant_id: string; name: string; role: string }>>("/v1/tenants"),
  installUSPack: () => request("/v1/packs/us/install", { method: "POST", body: "{}" }),
  employees: (q = "") => request<{ items: any[]; total: number }>(`/v1/employees?q=${encodeURIComponent(q)}`),
  createEmployee: (b: unknown) => request("/v1/employees", { method: "POST", body: JSON.stringify(b) }),
  createTerm: (b: unknown) => request("/v1/employees/terms", { method: "POST", body: JSON.stringify(b) }),
  payRuns: () => request<any[]>("/v1/pay-runs"),
  createPayRun: (b: unknown) => request("/v1/pay-runs", { method: "POST", body: JSON.stringify(b) }),
  calculatePayRun: (id: string) => request(`/v1/pay-runs/${id}/calculate`, { method: "POST", body: "{}" }),
  approvePayRun: (id: string) => request(`/v1/pay-runs/${id}/approve`, { method: "POST", body: "{}" }),
  postPayRun: (id: string) => request(`/v1/pay-runs/${id}/post`, { method: "POST", body: "{}" }),
  accounts: () => request<any[]>("/v1/accounts"),
  journals: () => request<any[]>("/v1/journals"),
  createJournal: (b: unknown) => request("/v1/journals", { method: "POST", body: JSON.stringify(b) }),
  trialBalance: (asOf?: string) => request<any>(`/v1/reports/trial-balance${asOf ? `?as_of=${asOf}` : ""}`),
  pl: (asOf?: string) => request<any>(`/v1/reports/pl${asOf ? `?as_of=${asOf}` : ""}`),
  balanceSheet: (asOf?: string) => request<any>(`/v1/reports/balance-sheet${asOf ? `?as_of=${asOf}` : ""}`),
  rules: () => request<any[]>("/v1/rules"),
  createRule: (b: unknown) => request("/v1/rules", { method: "POST", body: JSON.stringify(b) }),
  testRule: (expression: string, cases: unknown) =>
    request("/v1/rules/test", { method: "POST", body: JSON.stringify({ expression, cases }) }),
  metaObjects: () => request<any[]>("/v1/meta/objects"),
  addField: (b: unknown) => request("/v1/meta/fields", { method: "POST", body: JSON.stringify(b) }),
  pendingActions: () => request<any[]>("/v1/agents/actions/pending"),
  proposeAction: (b: unknown) => request("/v1/agents/actions", { method: "POST", body: JSON.stringify(b) }),
  decideAction: (id: string, approve: boolean) =>
    request(`/v1/agents/actions/${id}/decide`, { method: "POST", body: JSON.stringify({ approve }) }),
  detectors: () => request<any[]>("/v1/agents/detectors"),
  createInvoice: (b: unknown) => request("/v1/invoices", { method: "POST", body: JSON.stringify(b) }),
  createBill: (b: unknown) => request("/v1/bills", { method: "POST", body: JSON.stringify(b) }),
  recordPayment: (b: unknown) => request("/v1/payments", { method: "POST", body: JSON.stringify(b) }),
  capabilities: () => request<any[]>("/v1/capabilities"),
};

export function saveSession(out: AuthOut) {
  localStorage.setItem("flow_token", out.token);
  localStorage.setItem("flow_refresh", out.refresh);
  localStorage.setItem("flow_tenant", out.tenant_id);
}

export function clearSession() {
  localStorage.removeItem("flow_token");
  localStorage.removeItem("flow_refresh");
  localStorage.removeItem("flow_tenant");
}

export function token(): string {
  return typeof window === "undefined" ? "" : localStorage.getItem("flow_token") ?? "";
}
