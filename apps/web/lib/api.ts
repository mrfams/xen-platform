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

// The session lives in httpOnly cookies set by the API. The page never reads
// or stores the session token. A readable CSRF cookie is echoed in a header
// for state-changing requests (double-submit check on the API).
function csrfHeaders(): Record<string, string> {
  if (typeof document === "undefined") return {};
  const m = document.cookie.match(/(?:^|;\s*)flow_csrf=([^;]+)/);
  return m ? { "X-CSRF-Token": decodeURIComponent(m[1]) } : {};
}

// W3C traceparent header so traces from the browser, API, and agent link.
function traceHeaders(): Record<string, string> {
  const hex = (n: number) =>
    Array.from({ length: n }, () => Math.floor(Math.random() * 16).toString(16)).join("");
  return { Traceparent: `00-${hex(32)}-${hex(16)}-01` };
}

let refreshing: Promise<boolean> | null = null;

// Rotate the session using the httpOnly refresh cookie. The API detects
// reuse of an old refresh token and revokes the whole session family.
export function refreshSession(): Promise<boolean> {
  if (refreshing) return refreshing;
  refreshing = (async () => {
    try {
      const res = await fetch(`${API_URL}/v1/auth/refresh`, {
        method: "POST",
        credentials: "include",
        headers: { "Content-Type": "application/json", ...csrfHeaders() },
        body: "{}",
      });
      return res.ok;
    } catch {
      return false;
    } finally {
      refreshing = null;
    }
  })();
  return refreshing;
}

function send(path: string, init?: RequestInit, token?: string): Promise<Response> {
  const method = (init?.method ?? "GET").toUpperCase();
  const headers: Record<string, string> = {
    "Content-Type": "application/json",
    ...traceHeaders(),
    ...(method === "GET" || method === "HEAD" ? {} : csrfHeaders()),
  };
  if (token) headers.Authorization = `Bearer ${token}`;
  return fetch(`${API_URL}${path}`, {
    ...init,
    credentials: "include",
    headers: { ...headers, ...(init?.headers ?? {}) },
  });
}

async function request<T>(path: string, init?: RequestInit, token?: string): Promise<T> {
  let res = await send(path, init, token);
  if (res.status === 401 && !token && !path.startsWith("/v1/auth/")) {
    if (await refreshSession()) res = await send(path, init, token);
  }
  // Step-up: the API asks for a fresh authenticator code on exports, key
  // changes and destructive actions. Ask once, then retry with X-MFA-Code.
  if (res.status === 403) {
    const peek = await res
      .clone()
      .json()
      .catch(() => null);
    if (peek?.error?.code === "mfa_step_up_required" && typeof window !== "undefined") {
      const { askText } = await import("./dialog");
      const code = await askText({
        title: "Confirm it is you",
        text: "This action needs a fresh code from your authenticator app. Nothing has changed yet.",
        confirmLabel: "Continue",
        input: { label: "6-digit code", numeric: true, minLength: 6, maxLength: 6 },
      });
      if (code) {
        const headers = {
          ...((init?.headers as Record<string, string>) ?? {}),
          "X-MFA-Code": code,
        };
        res = await send(path, { ...init, headers }, token);
      }
    }
  }
  const body = await res.json().catch(() => ({}));
  if (!res.ok) {
    handle401(res.status);
    const serverText = typeof body?.error === "string" ? body.error : body?.error?.message;
    const fallback =
      res.status === 401 ? "Please sign in again." : res.statusText || "Something went wrong.";
    throw new ApiError(res.status, body?.error?.code ?? "error", serverText ?? fallback);
  }
  return (body === null ? [] : body) as T;
}

export type QuotaView = {
  limits: { max_members: number; max_employees: number; max_agent_runs_month: number };
  usage: { members: number; employees: number; agent_runs_month: number };
};

export type VatFiling = {
  id: string;
  from: string;
  to: string;
  status: "draft" | "filed";
  rows: {
    tax_code_code: string;
    output_tax_cents: number;
    input_tax_cents: number;
    net_cents: number;
  }[];
  output_cents: number;
  input_cents: number;
  net_cents: number;
  reference?: string;
  note?: string;
  filed_at?: string;
  created_at: string;
};

export type FinalSettlementInput = {
  monthly_base_cents: number;
  period_start: string;
  period_end: string;
  last_day: string;
  unused_leave_days: number;
  daily_rate_cents: number;
};

export type FinalSettlementOutput = {
  days_in_period: number;
  days_worked: number;
  prorated_pay_cents: number;
  leave_payout_cents: number;
  gross_total_cents: number;
  unused_leave_days: number;
};

export type FinalSettlementRecord = FinalSettlementOutput & {
  employee_id: string;
  employee_name: string;
  pay_frequency: string;
  term_amount_cents: number;
  monthly_base_cents: number;
  daily_rate_cents: number;
  period_start: string;
  period_end: string;
  last_day: string;
};

export type StatementLine = {
  date: string;
  kind: string;
  number: string;
  due_date?: string;
  debit_cents: number;
  credit_cents: number;
  balance_cents: number;
};

export type PartyStatement = {
  party_id: string;
  party_name: string;
  email?: string;
  currency: string;
  from: string;
  to: string;
  opening_cents: number;
  lines: StatementLine[];
  total_debit_cents: number;
  total_credit_cents: number;
  closing_cents: number;
  generated_at: string;
};

export type CloseItem = {
  key: string;
  label: string;
  detail: string;
  count: number;
  status: "ok" | "attention";
  fix?: string;
  fix_href?: string;
};

export type CloseChecklist = {
  as_of: string;
  items: CloseItem[];
  attention: number;
  ready: boolean;
  open_periods: Array<{ id: string; label: string; end_date: string }>;
};

export type TenantLifecycle = {
  status: string;
  changed_at: string;
  deleted_at: string | null;
  restore_until: string | null;
  can_restore: boolean;
  purge_due_at: string | null;
  restore_window: string;
};

export type AuthOut = {
  token: string;
  refresh: string;
  user_id: string;
  email: string;
  tenant_id: string;
  role: string;
  expires_at: string;
  joined?: boolean;
  new_account?: boolean;
};

export type Org = {
  id: string;
  name: string;
  slug: string;
  org_type: string;
  country: string;
  currency: string;
  timezone: string;
  location: string;
  legal_name: string;
  registration_number: string;
  tax_id: string;
  address: string;
  custom_fields: { label: string; value: string }[];
  created_at?: string;
};
export type MeOut = {
  user_id: string;
  tenant_id: string;
  role: string;
  role_rank: number;
  actor: string;
  permissions: string[];
  email?: string;
  name?: string;
  organization?: Org;
};
export type PermDef = { key: string; group: string; label: string; description: string };
export type RoleOut = {
  key: string;
  name: string;
  description: string;
  rank: number;
  is_system: boolean;
  permissions: string[];
  member_count: number;
};
export type InvitationOut = {
  id: string;
  email?: string;
  kind: string;
  role_key: string;
  role_label: string;
  status: string;
  max_uses: number;
  uses: number;
  expires_at: string;
  created_at: string;
  invited_by_name?: string;
  invite_url?: string;
};

export type AgentPending = {
  type: string;
  tool_call_id?: string;
  name?: string;
  args?: { action_id?: string; args?: Record<string, unknown> };
  description?: string;
};
export type AgentChat = {
  id: string;
  title: string;
  mode: string;
  plan: boolean;
  model: string;
  created_at?: string;
  updated_at?: string;
};
export type AgentConfig = {
  defaultModel: string;
  models: { id: string; label: string }[];
  judgeModel: string;
  judgeReady: boolean;
  providers: string[];
  anyReady: boolean;
  storage: string;
  modules: { id: string; name: string; blurb: string; count: number }[];
};

export const agentApi = {
  recurringJobs: () => request<any[]>("/v1/agents/recurring-jobs"),
  createRecurringJob: (b: { name: string; goal: string; schedule: string }) =>
    request<any>("/v1/agents/recurring-jobs", { method: "POST", body: JSON.stringify(b) }),
  setRecurringJobEnabled: (id: string, enabled: boolean) =>
    request(`/v1/agents/recurring-jobs/${encodeURIComponent(id)}`, {
      method: "PATCH",
      body: JSON.stringify({ enabled }),
    }),
  deleteRecurringJob: (id: string) =>
    request(`/v1/agents/recurring-jobs/${encodeURIComponent(id)}`, { method: "DELETE" }),
  runRecurringJob: (id: string) =>
    request(`/v1/agents/recurring-jobs/${encodeURIComponent(id)}/run`, {
      method: "POST",
      body: "{}",
    }),
  config: () => request<AgentConfig>("/v1/agent/config"),
  modules: () => request<{ modules: AgentConfig["modules"] }>("/v1/agent/modules"),
  listChats: async () => (await request<{ chats: AgentChat[] }>("/v1/agent/chats")).chats,
  createChat: async (b: { title?: string; mode?: string; plan?: boolean; model?: string }) =>
    (
      await request<{ chat: AgentChat }>("/v1/agent/chats", {
        method: "POST",
        body: JSON.stringify(b),
      })
    ).chat,
  getChat: (id: string) =>
    request<{ chat: AgentChat; messages: any[]; pending: AgentPending | null; files: any[] }>(
      `/v1/agent/chats/${id}`,
    ),
  patchChat: async (
    id: string,
    b: { title?: string; mode?: string; plan?: boolean; model?: string },
  ) =>
    (
      await request<{ chat: AgentChat }>(`/v1/agent/chats/${id}`, {
        method: "PATCH",
        body: JSON.stringify(b),
      })
    ).chat,
  deleteChat: (id: string) => request(`/v1/agent/chats/${id}`, { method: "DELETE" }),
  pending: async (id: string) =>
    (await request<{ pending: AgentPending | null }>(`/v1/agent/chats/${id}/pending`)).pending,
  uploadFile: async (chatId: string, file: File) => {
    const fd = new FormData();
    fd.append("file", file);
    const res = await fetch(`${API_URL}/v1/agent/chats/${chatId}/files`, {
      method: "POST",
      credentials: "include",
      headers: { ...csrfHeaders(), ...traceHeaders() },
      body: fd,
    });
    const body = await res.json().catch(() => ({}));
    if (!res.ok) {
      handle401(res.status);
      throw new ApiError(
        res.status,
        body?.error?.code ?? "error",
        typeof body?.error === "string"
          ? body.error
          : (body?.error?.message ??
              (res.status === 401
                ? "Please sign in again."
                : res.statusText || "Something went wrong.")),
      );
    }
    return body?.file ?? body;
  },
  listFiles: async (chatId: string) =>
    (await request<{ files: any[] }>(`/v1/agent/chats/${chatId}/files`)).files,
  memories: async () => (await request<{ memories: any[] }>("/v1/agent/memory")).memories,
  createMemory: (body: string) =>
    request("/v1/agent/memory", { method: "POST", body: JSON.stringify({ body }) }),
  deleteMemory: (id: string) => request(`/v1/agent/memory/${id}`, { method: "DELETE" }),
  knowledge: async () => (await request<{ knowledge: any[] }>("/v1/agent/knowledge")).knowledge,
  createKnowledge: (title: string, body: string) =>
    request("/v1/agent/knowledge", { method: "POST", body: JSON.stringify({ title, body }) }),
  deleteKnowledge: (id: string) => request(`/v1/agent/knowledge/${id}`, { method: "DELETE" }),
  onboarding: async () => (await request<{ onboarding: any }>("/v1/agent/onboarding")).onboarding,
  onboardingAnswers: async (answers: Record<string, string>) =>
    (
      await request<any>("/v1/agent/onboarding/answers", {
        method: "POST",
        body: JSON.stringify({ answers }),
      })
    ).onboarding,
  onboardingStep: async (id: string, decision: "approve" | "skip") =>
    request<any>(`/v1/agent/onboarding/steps/${id}/decide`, {
      method: "POST",
      body: JSON.stringify({ decision }),
    }),
  onboardingFinish: async () =>
    (await request<any>("/v1/agent/onboarding/finish", { method: "POST", body: "{}" })).onboarding,
  onboardingLaterDone: async (id: string) =>
    (await request<any>(`/v1/agent/onboarding/later/${id}/done`, { method: "POST", body: "{}" }))
      .onboarding,
};

/**
 * Stream one chat turn or one resume over Server-Sent Events.
 * Calls onToken for each text piece, onPending when the agent stops
 * to ask, onMessage for the saved final reply, onError, onDone.
 */
export async function streamChatTurn(
  path: string,
  payload: unknown,
  handlers: {
    onToken?: (t: string) => void;
    onToolCall?: (c: { name: string; args?: any }) => void;
    onToolResult?: (r: { name: string; result?: any }) => void;
    onPending?: (p: AgentPending) => void;
    onUi?: (u: any) => void;
    onMessage?: (m: { id: string; role: string; body: string; ui?: any }) => void;
    onError?: (message: string) => void;
    onDone?: (pending: AgentPending | null) => void;
    signal?: AbortSignal;
  },
): Promise<void> {
  const streamInit = (): RequestInit => ({
    method: "POST",
    credentials: "include",
    headers: {
      "Content-Type": "application/json",
      Accept: "text/event-stream",
      ...csrfHeaders(),
      ...traceHeaders(),
    },
    body: JSON.stringify(payload),
    signal: handlers.signal,
  });
  let res = await fetch(`${API_URL}${path}`, streamInit());
  if (res.status === 401 && (await refreshSession())) {
    res = await fetch(`${API_URL}${path}`, streamInit());
  }
  if (!res.ok || !res.body) {
    const body = await res.json().catch(() => ({}));
    handle401(res.status);
    throw new ApiError(
      res.status,
      body?.error?.code ?? "error",
      typeof body?.error === "string"
        ? body.error
        : (body?.error?.message ??
            (res.status === 401
              ? "Please sign in again."
              : res.statusText || "Something went wrong.")),
    );
  }
  const reader = res.body.getReader();
  const dec = new TextDecoder();
  let buf = "";
  let event = "";
  for (;;) {
    const { done, value } = await reader.read();
    if (done) break;
    buf += dec.decode(value, { stream: true });
    let idx: number;
    while ((idx = buf.indexOf("\n\n")) >= 0) {
      const block = buf.slice(0, idx);
      buf = buf.slice(idx + 2);
      let data = "";
      for (const line of block.split(/\r?\n/)) {
        if (line.startsWith("event:")) event = line.slice(6).trim();
        else if (line.startsWith("data:")) data += line.slice(5).trim();
      }
      if (!data) {
        event = "";
        continue;
      }
      let j: any;
      try {
        j = JSON.parse(data);
      } catch {
        event = "";
        continue;
      }
      if (event === "token") handlers.onToken?.(String(j.text ?? ""));
      else if (event === "tool_call") handlers.onToolCall?.(j);
      else if (event === "tool_result") handlers.onToolResult?.(j);
      else if (event === "pending") handlers.onPending?.(j.pending);
      else if (event === "ui") handlers.onUi?.(j);
      else if (event === "message") handlers.onMessage?.(j);
      else if (event === "error") handlers.onError?.(String(j.message ?? "Something went wrong."));
      else if (event === "done") handlers.onDone?.(j.pending ?? null);
      event = "";
    }
  }
}

export const api = {
  signup: (b: { name: string; email: string; password: string }) =>
    request<AuthOut>("/v1/auth/signup", { method: "POST", body: JSON.stringify(b) }),
  auditLog: (limit = 50, offset = 0) =>
    request<any[]>(`/v1/audit-log?limit=${limit}&offset=${offset}`),
  // CSV download of the audit log for a date range (admin, step-up).
  auditReportCsv: async (from?: string, to?: string): Promise<string> => {
    const qs = new URLSearchParams({ limit: "50000" });
    if (from) qs.set("from", from);
    if (to) qs.set("to", to);
    const path = `/v1/audit-report.csv?${qs.toString()}`;
    let res = await send(path);
    if (res.status === 403) {
      const peek = await res
        .clone()
        .json()
        .catch(() => null);
      if (peek?.error?.code === "mfa_step_up_required" && typeof window !== "undefined") {
        const { askText } = await import("./dialog");
        const code = await askText({
          title: "Confirm it is you",
          text: "The audit log download needs a fresh code from your authenticator app.",
          confirmLabel: "Download",
          input: { label: "6-digit code", numeric: true, minLength: 6, maxLength: 6 },
        });
        if (code) res = await send(path, { headers: { "X-MFA-Code": code } });
      }
    }
    if (!res.ok) {
      handle401(res.status);
      throw new Error(
        res.status === 403
          ? "Turn on two-step security to download the audit log."
          : "Could not download the audit log.",
      );
    }
    return res.text();
  },
  billDuplicates: (b: {
    vendor_name: string;
    number: string;
    total_cents: number;
    issue_date?: string;
  }) =>
    request<any[]>(
      `/v1/bills/duplicates?vendor_name=${encodeURIComponent(b.vendor_name)}&number=${encodeURIComponent(b.number)}&total_cents=${b.total_cents}${b.issue_date ? `&issue_date=${b.issue_date}` : ""}`,
    ),
  captureBill: (b: unknown) =>
    request<any>("/v1/bills/capture", { method: "POST", body: JSON.stringify(b) }),
  importBankCSV: (b: unknown) =>
    request<any>("/v1/bank-imports/csv", { method: "POST", body: JSON.stringify(b) }),
  login: (email: string, password: string) =>
    request<AuthOut>("/v1/auth/login", {
      method: "POST",
      body: JSON.stringify({ email, password }),
    }),
  me: () => request<MeOut>("/v1/me"),
  switchOrg: (tenant_id: string) =>
    request<{ tenant_id: string; role: string; organization: Org }>("/v1/auth/switch-org", {
      method: "POST",
      body: JSON.stringify({ tenant_id }),
    }),
  organizations: () =>
    request<
      Array<{
        tenant_id: string;
        name: string;
        slug: string;
        org_type: string;
        country: string;
        currency: string;
        timezone: string;
        role: string;
        active: boolean;
        status?: string;
        deleted_at?: string | null;
      }>
    >("/v1/organizations"),
  tenantLifecycle: () => request<TenantLifecycle>("/v1/tenant/lifecycle"),
  suspendTenant: () =>
    request<TenantLifecycle>("/v1/tenant/suspend", { method: "POST", body: "{}" }),
  deleteTenant: () =>
    request<TenantLifecycle>("/v1/tenant", {
      method: "DELETE",
      body: JSON.stringify({ confirm: "DELETE" }),
    }),
  restoreOrganization: (id: string) =>
    request<{ status: string; changed: boolean }>(`/v1/organizations/${id}/restore`, {
      method: "POST",
      body: "{}",
    }),
  createOrganization: (b: Partial<Org> & { name: string }) =>
    request<Org>("/v1/organizations", { method: "POST", body: JSON.stringify(b) }),
  organization: () => request<Org>("/v1/organization"),
  reference: () =>
    request<{
      countries: { code: string; name: string; default_currency?: string }[];
      currencies: { code: string; name: string; minor_units: number }[];
      timezones: string[];
    }>("/v1/reference"),
  updateOrganization: (b: Partial<Org>) =>
    request<Org>("/v1/organization", { method: "PATCH", body: JSON.stringify(b) }),
  orgStructure: () => request<any>("/v1/organization/structure"),
  orgRoles: () =>
    request<{ roles: RoleOut[]; permissions: PermDef[]; can_manage: boolean }>("/v1/org/roles"),
  createRole: (b: {
    name: string;
    description?: string;
    base_role?: string;
    permissions?: string[];
  }) => request<RoleOut>("/v1/org/roles", { method: "POST", body: JSON.stringify(b) }),
  updateRole: (key: string, b: { name?: string; description?: string; permissions?: string[] }) =>
    request(`/v1/org/roles/${encodeURIComponent(key)}`, {
      method: "PATCH",
      body: JSON.stringify(b),
    }),
  deleteRole: (key: string) =>
    request(`/v1/org/roles/${encodeURIComponent(key)}`, { method: "DELETE" }),
  updateMember: (
    userID: string,
    b: { role?: string; permissions?: { permission: string; effect: "allow" | "deny" }[] },
  ) =>
    request(`/v1/members/${encodeURIComponent(userID)}`, {
      method: "PATCH",
      body: JSON.stringify(b),
    }),
  suspendMember: (userID: string) =>
    request(`/v1/members/${encodeURIComponent(userID)}/suspend`, { method: "POST", body: "{}" }),
  restoreMember: (userID: string) =>
    request(`/v1/members/${encodeURIComponent(userID)}/restore`, { method: "POST", body: "{}" }),
  removeMember: (userID: string) =>
    request(`/v1/members/${encodeURIComponent(userID)}`, { method: "DELETE" }),
  invitations: () => request<InvitationOut[]>("/v1/invitations"),
  createInvitation: (b: {
    email?: string;
    role: string;
    kind?: string;
    expires_in_days?: number;
    max_uses?: number;
  }) => request<InvitationOut>("/v1/invitations", { method: "POST", body: JSON.stringify(b) }),
  bulkInvite: (b: { invites: { email: string; role: string }[]; expires_in_days?: number }) =>
    request<{ results: any[]; sent: number; total: number }>("/v1/invitations/bulk", {
      method: "POST",
      body: JSON.stringify(b),
    }),
  resendInvitation: (id: string) =>
    request<InvitationOut>(`/v1/invitations/${encodeURIComponent(id)}/resend`, {
      method: "POST",
      body: "{}",
    }),
  revokeInvitation: (id: string) =>
    request(`/v1/invitations/${encodeURIComponent(id)}/revoke`, { method: "POST", body: "{}" }),
  invitePreview: (token: string) => request<any>(`/v1/invite/${encodeURIComponent(token)}`),
  acceptInvite: (token: string, b: { name?: string; email?: string; password?: string }) =>
    request<AuthOut>(`/v1/invite/${encodeURIComponent(token)}/accept`, {
      method: "POST",
      body: JSON.stringify(b),
    }),
  declineInvite: (token: string) =>
    request(`/v1/invite/${encodeURIComponent(token)}/decline`, { method: "POST", body: "{}" }),
  ownershipTransfers: () => request<any[]>("/v1/ownership/transfers"),
  createOwnershipTransfer: (user_id: string) =>
    request<any>("/v1/ownership/transfers", { method: "POST", body: JSON.stringify({ user_id }) }),
  acceptOwnershipTransfer: (id: string) =>
    request(`/v1/ownership/transfers/${encodeURIComponent(id)}/accept`, {
      method: "POST",
      body: "{}",
    }),
  cancelOwnershipTransfer: (id: string) =>
    request(`/v1/ownership/transfers/${encodeURIComponent(id)}/cancel`, {
      method: "POST",
      body: "{}",
    }),
  createTeam: (b: { name: string; code?: string; description?: string; department_id?: string }) =>
    request<any>("/v1/teams", { method: "POST", body: JSON.stringify(b) }),
  deleteTeam: (id: string) => request(`/v1/teams/${encodeURIComponent(id)}`, { method: "DELETE" }),
  createLocation: (b: {
    name: string;
    kind?: string;
    country?: string;
    city?: string;
    address?: string;
    timezone?: string;
  }) => request<any>("/v1/locations", { method: "POST", body: JSON.stringify(b) }),
  deleteLocation: (id: string) =>
    request(`/v1/locations/${encodeURIComponent(id)}`, { method: "DELETE" }),
  createEntity: (b: unknown) =>
    request<any>("/v1/entities", { method: "POST", body: JSON.stringify(b) }),
  createDepartment: (b: { name: string; code?: string; parent_id?: string }) =>
    request<any>("/v1/departments", { method: "POST", body: JSON.stringify(b) }),
  createCostCenter: (b: { code: string; name: string; department_id?: string }) =>
    request<any>("/v1/cost-centers", { method: "POST", body: JSON.stringify(b) }),
  createProject: (b: { code: string; name: string }) =>
    request<any>("/v1/projects", { method: "POST", body: JSON.stringify(b) }),
  positions: () => request<any[]>("/v1/positions"),
  createPosition: (b: {
    code: string;
    title: string;
    department_id?: string;
    entity_id?: string;
    capacity?: number;
  }) => request<any>("/v1/positions", { method: "POST", body: JSON.stringify(b) }),
  updateEntity: (id: string, b: unknown) =>
    request<any>(`/v1/entities/${encodeURIComponent(id)}`, {
      method: "PATCH",
      body: JSON.stringify(b),
    }),
  meProfile: () => request<any>("/v1/me/profile"),
  quotas: () => request<QuotaView>("/v1/quotas"),
  setQuotas: (b: { max_members?: number; max_employees?: number; max_agent_runs_month?: number }) =>
    request<QuotaView>("/v1/quotas", { method: "PUT", body: JSON.stringify(b) }),
  resendVerification: () =>
    request<{ status: string }>("/v1/auth/verify-email", { method: "POST", body: "{}" }),
  verifyEmail: (token: string) =>
    request<{ status: string }>("/v1/auth/verify", {
      method: "POST",
      body: JSON.stringify({ token }),
    }),
  mfaStatus: () => request<any>("/v1/auth/mfa/status"),
  mfaEnroll: () => request<any>("/v1/auth/mfa/enroll", { method: "POST", body: "{}" }),
  mfaConfirm: (code: string) =>
    request<any>("/v1/auth/mfa/confirm", { method: "POST", body: JSON.stringify({ code }) }),
  mfaDisable: (code: string) =>
    request<any>("/v1/auth/mfa/disable", { method: "POST", body: JSON.stringify({ code }) }),
  revokeAll: () => request("/v1/auth/revoke-all", { method: "POST", body: "{}" }),
  members: () => request<any[]>("/v1/members"),
  apiKeys: () => request<any[]>("/v1/api-keys"),
  createApiKey: (b: unknown) =>
    request<any>("/v1/api-keys", { method: "POST", body: JSON.stringify(b) }),
  revokeApiKey: (id: string) =>
    request(`/v1/api-keys/${id}/revoke`, { method: "POST", body: "{}" }),
  tenants: () =>
    request<
      Array<{
        tenant_id: string;
        name: string;
        role: string;
        org_type?: string;
        active?: boolean;
        currency?: string;
      }>
    >("/v1/tenants"),
  installUSPack: () => request("/v1/packs/us/install", { method: "POST", body: "{}" }),
  employees: (q = "") =>
    request<{ items: any[]; total: number }>(`/v1/employees?q=${encodeURIComponent(q)}`),
  createEmployee: (b: unknown) =>
    request("/v1/employees", { method: "POST", body: JSON.stringify(b) }),
  createTerm: (b: unknown) =>
    request("/v1/employees/terms", { method: "POST", body: JSON.stringify(b) }),
  payRuns: () => request<any[]>("/v1/pay-runs"),
  createPayRun: (b: unknown) =>
    request("/v1/pay-runs", { method: "POST", body: JSON.stringify(b) }),
  payRun: (id: string) => request<any>(`/v1/pay-runs/${id}`),
  calculatePayRun: (id: string) =>
    request(`/v1/pay-runs/${id}/calculate`, { method: "POST", body: "{}" }),
  approvePayRun: (id: string) =>
    request(`/v1/pay-runs/${id}/approve`, { method: "POST", body: "{}" }),
  postPayRun: (id: string) => request(`/v1/pay-runs/${id}/post`, { method: "POST", body: "{}" }),
  accounts: () => request<any[]>("/v1/accounts"),
  createAccount: (b: unknown) =>
    request("/v1/accounts", { method: "POST", body: JSON.stringify(b) }),
  journals: () => request<any[]>("/v1/journals"),
  reverseJournal: (id: string) =>
    request<{ reversal_id: string }>(`/v1/journals/${id}/reverse`, {
      method: "POST",
      body: "{}",
    }),
  payments: (kind = "") =>
    request<any[]>(`/v1/payments${kind ? `?kind=${encodeURIComponent(kind)}` : ""}`),
  createJournal: (b: unknown) =>
    request("/v1/journals", { method: "POST", body: JSON.stringify(b) }),
  trialBalance: (asOf?: string) =>
    request<any>(`/v1/reports/trial-balance${asOf ? `?as_of=${asOf}` : ""}`),
  pl: (asOf?: string) => request<any>(`/v1/reports/pl${asOf ? `?as_of=${asOf}` : ""}`),
  balanceSheet: (asOf?: string) =>
    request<any>(`/v1/reports/balance-sheet${asOf ? `?as_of=${asOf}` : ""}`),
  rules: () => request<any[]>("/v1/rules"),
  createRule: (b: unknown) => request("/v1/rules", { method: "POST", body: JSON.stringify(b) }),
  testRule: (expression: string, cases: unknown) =>
    request("/v1/rules/test", { method: "POST", body: JSON.stringify({ expression, cases }) }),
  metaObjects: () => request<any[]>("/v1/meta/objects"),
  addField: (b: unknown) => request("/v1/meta/fields", { method: "POST", body: JSON.stringify(b) }),
  createInvoice: (b: unknown) =>
    request("/v1/invoices", { method: "POST", body: JSON.stringify(b) }),
  invoices: (status = "") => request<any[]>(`/v1/invoices${status ? `?status=${status}` : ""}`),
  invoice: (id: string) => request<any>(`/v1/invoices/${encodeURIComponent(id)}`),
  voidInvoice: (id: string) => request(`/v1/invoices/${id}/void`, { method: "POST", body: "{}" }),
  holds: () => request<any[]>("/v1/holds"),
  vatFilings: () => request<VatFiling[]>("/v1/vat-filings"),
  createVatFiling: (from: string, to: string, note: string) =>
    request<VatFiling>("/v1/vat-filings", {
      method: "POST",
      body: JSON.stringify({ from, to, note }),
    }),
  fileVatFiling: (id: string, reference: string) =>
    request<VatFiling>(`/v1/vat-filings/${id}/file`, {
      method: "POST",
      body: JSON.stringify({ reference }),
    }),
  vatFilingCsvUrl: (id: string) =>
    `${API_URL}/v1/exports/vat-filing.csv?id=${encodeURIComponent(id)}`,
  holdInvoice: (id: string, reason: string) =>
    request(`/v1/invoices/${id}/hold`, { method: "POST", body: JSON.stringify({ reason }) }),
  releaseInvoiceHold: (id: string) =>
    request(`/v1/invoices/${id}/release`, { method: "POST", body: "{}" }),
  holdBill: (id: string, reason: string) =>
    request(`/v1/bills/${id}/hold`, { method: "POST", body: JSON.stringify({ reason }) }),
  releaseBillHold: (id: string) =>
    request(`/v1/bills/${id}/release`, { method: "POST", body: "{}" }),
  writeOffInvoice: (id: string, reason: string) =>
    request<any>(`/v1/invoices/${id}/write-off`, {
      method: "POST",
      body: JSON.stringify({ reason }),
    }),
  finalSettlementPreview: (b: FinalSettlementInput) =>
    request<FinalSettlementOutput>("/v1/payroll/final-settlement/preview", {
      method: "POST",
      body: JSON.stringify(b),
    }),
  finalSettlementFor: (employeeId: string, lastDay: string) =>
    request<FinalSettlementRecord>(
      `/v1/payroll/final-settlement?employee_id=${encodeURIComponent(employeeId)}&last_day=${encodeURIComponent(lastDay)}`,
    ),
  bills: (status = "") => request<any[]>(`/v1/bills${status ? `?status=${status}` : ""}`),
  bill: (id: string) => request<any>(`/v1/bills/${encodeURIComponent(id)}`),
  approveBill: (id: string) => request(`/v1/bills/${id}/approve`, { method: "POST", body: "{}" }),
  postBill: (id: string) => request(`/v1/bills/${id}/post`, { method: "POST", body: "{}" }),
  creditNotes: () => request<any[]>("/v1/credit-notes"),
  createCreditNote: (b: unknown) =>
    request("/v1/credit-notes", { method: "POST", body: JSON.stringify(b) }),
  issueCreditNote: (id: string) =>
    request(`/v1/credit-notes/${id}/issue`, { method: "POST", body: "{}" }),
  parties: (kind = "") => request<any[]>(`/v1/parties${kind ? `?kind=${kind}` : ""}`),
  partyStatement: (id: string, from: string, to: string) =>
    request<PartyStatement>(`/v1/parties/${id}/statement?from=${from}&to=${to}`),
  runDunning: (asOf: string, dryRun: boolean) =>
    request<{ as_of: string; dry_run: boolean; queued: number; skipped: number; rows: any[] }>(
      "/v1/dunning/run",
      { method: "POST", body: JSON.stringify({ as_of: asOf, dry_run: dryRun }) },
    ),
  partyStatementCsvUrl: (id: string, from: string, to: string) =>
    `${API_URL}/v1/exports/party-statement.csv?party_id=${encodeURIComponent(id)}&from=${from}&to=${to}`,
  createParty: (b: unknown) => request("/v1/parties", { method: "POST", body: JSON.stringify(b) }),
  periods: () => request<any[]>("/v1/periods"),
  createPeriod: (b: unknown) => request("/v1/periods", { method: "POST", body: JSON.stringify(b) }),
  lockPeriod: (id: string) => request(`/v1/periods/${id}/lock`, { method: "POST", body: "{}" }),
  closeChecklist: (asOf?: string) =>
    request<CloseChecklist>(`/v1/close/checklist${asOf ? `?as_of=${asOf}` : ""}`),
  plRange: (from: string, to: string) => request<any>(`/v1/reports/pl?from=${from}&to=${to}`),
  reopenPeriod: (id: string, reason: string) =>
    request(`/v1/periods/${id}/reopen`, { method: "POST", body: JSON.stringify({ reason }) }),
  periodChecklist: (id: string, lock = false, force = false) =>
    request<any>(`/v1/periods/${id}/checklist`, {
      method: "POST",
      body: JSON.stringify({ lock, force }),
    }),
  generalLedger: (account: string, from = "", to = "") =>
    request<any>(
      `/v1/reports/general-ledger?account=${encodeURIComponent(account)}${from ? `&from=${from}` : ""}${to ? `&to=${to}` : ""}`,
    ),
  cashFlow: (from = "", to = "") =>
    request<any>(`/v1/reports/cash-flow${from || to ? `?from=${from}&to=${to}` : ""}`),
  aging: (asOf?: string) => request<any>(`/v1/reports/aging${asOf ? `?as_of=${asOf}` : ""}`),
  bankReconciliations: () => request<any[]>("/v1/reports/bank-reconciliations"),
  createReconciliation: (b: unknown) =>
    request("/v1/bank-reconciliations", { method: "POST", body: JSON.stringify(b) }),
  getReconciliation: (id: string) => request<any>(`/v1/bank-reconciliations/${id}`),
  matchBankLine: (recId: string, lineId: string, journalId = "") =>
    request(`/v1/bank-reconciliations/${recId}/lines/${lineId}/match`, {
      method: "POST",
      body: JSON.stringify({ journal_id: journalId }),
    }),
  budgets: () => request<any[]>("/v1/budgets"),
  createBudget: (b: unknown) => request("/v1/budgets", { method: "POST", body: JSON.stringify(b) }),
  budgetVsActual: (id: string) => request<any[]>(`/v1/budgets/${id}/vs-actual`),
  fixedAssets: () => request<any[]>("/v1/fixed-assets"),
  goodsReceipts: () => request<any[]>("/v1/goods-receipts"),
  inventoryItems: () => request<any[]>("/v1/inventory/items"),
  recurringInvoices: () => request<any[]>("/v1/recurring-invoices"),
  intercompanyLoans: () => request<any[]>("/v1/intercompany-loans"),
  dunningLevels: () => request<any[]>("/v1/dunning-levels"),
  apPolicies: () => request<any[]>("/v1/ap-policies"),
  imports: () => request<any[]>("/v1/imports"),
  bankImportRules: () => request<any[]>("/v1/bank-import-rules"),
  createAsset: (b: unknown) =>
    request("/v1/fixed-assets", { method: "POST", body: JSON.stringify(b) }),
  depreciateAsset: (id: string, periodMonth: string) =>
    request(`/v1/fixed-assets/${id}/depreciate`, {
      method: "POST",
      body: JSON.stringify({ period_month: periodMonth }),
    }),
  setFXRate: (b: unknown) => request("/v1/fx-rates", { method: "POST", body: JSON.stringify(b) }),
  convertCents: (amount: string, from: string, to: string, date = "") =>
    request<any>(
      `/v1/fx-rates/convert?amount_cents=${amount}&from=${from}&to=${to}${date ? `&date=${date}` : ""}`,
    ),
  openingBalances: () => request<any[]>("/v1/opening-balances"),
  setOpeningBalances: (b: unknown) =>
    request("/v1/opening-balances", { method: "POST", body: JSON.stringify(b) }),
  recurringJournals: () => request<any[]>("/v1/recurring-journals"),
  createRecurring: (b: unknown) =>
    request("/v1/recurring-journals", { method: "POST", body: JSON.stringify(b) }),
  runDueRecurring: (asOf = "") =>
    request("/v1/recurring-journals/run-due", {
      method: "POST",
      body: JSON.stringify({ as_of: asOf }),
    }),
  createBill: (b: unknown) => request("/v1/bills", { method: "POST", body: JSON.stringify(b) }),
  recordPayment: (b: unknown) =>
    request("/v1/payments", { method: "POST", body: JSON.stringify(b) }),
  capabilities: () => request<any[]>("/v1/capabilities"),
  meEmployee: () => request<any>("/v1/me/employee"),
  mePayslips: () => request<any[]>("/v1/me/payslips"),
  meUpdate: (fields: unknown) =>
    request("/v1/me/employee", { method: "PATCH", body: JSON.stringify(fields) }),
  meLeave: () => request<any[]>("/v1/me/leave-requests"),
  meRequestLeave: (b: unknown) =>
    request("/v1/me/leave-requests", { method: "POST", body: JSON.stringify(b) }),
  meTimeEntries: (from = "", to = "") =>
    request<any[]>(`/v1/me/time-entries${from || to ? `?from=${from}&to=${to}` : ""}`),
  meAddTimeEntry: (b: unknown) =>
    request("/v1/me/time-entries", { method: "POST", body: JSON.stringify(b) }),
  shiftRotations: () => request<any[]>("/v1/shift-rotations"),
  rosterCoverage: (from = "", to = "") => {
    const p = new URLSearchParams();
    if (from) p.set("from", from);
    if (to) p.set("to", to);
    const q = p.toString();
    return request<any>(`/v1/roster/coverage${q ? `?${q}` : ""}`);
  },
  attendanceCorrections: (employeeId = "", status = "") => {
    const p = new URLSearchParams();
    if (employeeId) p.set("employee_id", employeeId);
    if (status) p.set("status", status);
    const q = p.toString();
    return request<any[]>(`/v1/attendance-corrections${q ? `?${q}` : ""}`);
  },
  createAttendanceCorrection: (b: unknown) =>
    request("/v1/attendance-corrections", { method: "POST", body: JSON.stringify(b) }),
  decideAttendanceCorrection: (id: string, approve: boolean) =>
    request(`/v1/attendance-corrections/${id}/decide`, {
      method: "POST",
      body: JSON.stringify({ approve }),
    }),
  leaveRequests: (employeeId = "", status = "") => {
    const p = new URLSearchParams();
    if (employeeId) p.set("employee_id", employeeId);
    if (status) p.set("status", status);
    const q = p.toString();
    return request<any[]>(`/v1/leave-requests${q ? `?${q}` : ""}`);
  },
  decideLeave: (id: string, approve: boolean) =>
    request(`/v1/leave-requests/${id}/decide`, {
      method: "POST",
      body: JSON.stringify({ approve }),
    }),
  createBankChangeRequest: (b: unknown) =>
    request<any>("/v1/bank-change-requests", { method: "POST", body: JSON.stringify(b) }),
  bankChangeRequests: () => request<any[]>("/v1/bank-change-requests"),
  decideBankChange: (id: string, approve: boolean) =>
    request(`/v1/bank-change-requests/${id}/decide`, {
      method: "POST",
      body: JSON.stringify({ approve }),
    }),
  taxCodes: () => request<any[]>("/v1/tax-codes"),
  createTaxCode: (b: unknown) =>
    request("/v1/tax-codes", { method: "POST", body: JSON.stringify(b) }),
  computeTax: (b: unknown) =>
    request<any>("/v1/tax/compute", { method: "POST", body: JSON.stringify(b) }),
  vatReturn: (from = "", to = "") =>
    request<any>(`/v1/reports/vat-return${from || to ? `?from_date=${from}&to_date=${to}` : ""}`),
  purchaseOrders: () => request<any[]>("/v1/purchase-orders"),
  createPO: (b: unknown) =>
    request("/v1/purchase-orders", { method: "POST", body: JSON.stringify(b) }),
  poLines: (id: string) => request<any[]>(`/v1/purchase-orders/${id}/lines`),
  threeWayMatch: (id: string) => request<any[]>(`/v1/purchase-orders/${id}/three-way-match`),
  createGRN: (b: unknown) =>
    request("/v1/goods-receipts", { method: "POST", body: JSON.stringify(b) }),
  expenses: () => request<any[]>("/v1/expenses"),
  createExpense: (b: unknown) =>
    request("/v1/expenses", { method: "POST", body: JSON.stringify(b) }),
  approveExpense: (id: string) =>
    request(`/v1/expenses/${id}/approve`, { method: "POST", body: "{}" }),
  payExpense: (id: string, b: unknown) =>
    request(`/v1/expenses/${id}/pay`, { method: "POST", body: JSON.stringify(b ?? {}) }),
  createInventoryItem: (b: unknown) =>
    request<any>("/v1/inventory/items", { method: "POST", body: JSON.stringify(b) }),
  recordStockMove: (b: unknown) =>
    request<any>("/v1/inventory/moves", { method: "POST", body: JSON.stringify(b) }),
  inventoryValuation: (id: string) => request<any>(`/v1/inventory/items/${id}/valuation`),
  postCOGS: (id: string, b: unknown) =>
    request(`/v1/inventory/items/${id}/post-cogs`, {
      method: "POST",
      body: JSON.stringify(b ?? {}),
    }),
  paymentRuns: () => request<any[]>("/v1/payment-runs"),
  paymentRunFileUrl: (id: string) => `${API_URL}/v1/payment-runs/${id}/file.csv`,
  createPaymentRun: (b: unknown) =>
    request("/v1/payment-runs", { method: "POST", body: JSON.stringify(b) }),
  executePaymentRun: (id: string) =>
    request(`/v1/payment-runs/${id}/execute`, { method: "POST", body: "{}" }),
  createRecurringInvoice: (b: unknown) =>
    request("/v1/recurring-invoices", { method: "POST", body: JSON.stringify(b) }),
  runDueRecurringInvoices: () =>
    request("/v1/recurring-invoices/run-due", { method: "POST", body: "{}" }),
  sendInvoiceWithLimit: (b: unknown) =>
    request("/v1/invoices/send-with-limit", { method: "POST", body: JSON.stringify(b) }),
  createAPPolicy: (b: unknown) =>
    request("/v1/ap-policies", { method: "POST", body: JSON.stringify(b) }),
  approveBillPolicy: (id: string) =>
    request<any>(`/v1/bills/${id}/approve-policy`, { method: "POST", body: "{}" }),
  trialBalanceDims: (q = "") => request<any>(`/v1/reports/trial-balance${q ? `?${q}` : ""}`),
  plByDimension: (q = "") => request<any>(`/v1/reports/pl-by-dimension${q ? `?${q}` : ""}`),
  consolidatedTB: (b: unknown) =>
    request<any>("/v1/reports/consolidated-tb", { method: "POST", body: JSON.stringify(b) }),
  fxRevalue: (b: unknown) => request("/v1/fx/revalue", { method: "POST", body: JSON.stringify(b) }),
  disposeAsset: (id: string, b: unknown) =>
    request(`/v1/assets/${id}/dispose`, { method: "POST", body: JSON.stringify(b) }),
  assetRegister: () => request<any[]>("/v1/assets/register"),
  createFiscalCalendar: (b: unknown) =>
    request("/v1/fiscal-calendars", { method: "POST", body: JSON.stringify(b) }),
  generateFiscalPeriods: (id: string, b: unknown) =>
    request(`/v1/fiscal-calendars/${id}/generate-periods`, {
      method: "POST",
      body: JSON.stringify(b),
    }),
  yearEndClose: (id: string, b: unknown) =>
    request(`/v1/fiscal-calendars/${id}/year-end-close`, {
      method: "POST",
      body: JSON.stringify(b),
    }),
  savedReports: () => request<any[]>("/v1/saved-reports"),
  createSavedReport: (b: unknown) =>
    request("/v1/saved-reports", { method: "POST", body: JSON.stringify(b) }),
  importCSV: (b: unknown) =>
    request("/v1/imports/csv", { method: "POST", body: JSON.stringify(b) }),
  ssoConfig: () => request<any>("/v1/sso/config"),
  saveSsoConfig: (b: unknown) =>
    request("/v1/sso/config", { method: "PUT", body: JSON.stringify(b) }),
  importErrors: (batchID: string) => request<any[]>(`/v1/imports/${batchID}/errors`),
  // Phase 5-11 (new backends; UI screens follow, calls ready).
  bankAccounts: () => request<any[]>("/v1/bank-accounts"),
  createBankAccount: (b: unknown) =>
    request("/v1/bank-accounts", { method: "POST", body: JSON.stringify(b) }),
  paymentBatch: (runId: string) => request<any>(`/v1/pay-runs/${runId}/payment-batch`),
  bankFile: (runId: string) => request<any>(`/v1/pay-runs/${runId}/bank-file`),
  paymentConfirmations: (runId: string, scheme: string, arr: unknown) =>
    request<any>(`/v1/pay-runs/${runId}/payment-confirmations`, {
      method: "POST",
      body: JSON.stringify({ scheme, confirmations: arr }),
    }),
  paymentFailures: (runId: string) => request<any[]>(`/v1/pay-runs/${runId}/payment-failures`),
  resolvePaymentFailure: (runId: string, employeeId: string) =>
    request(`/v1/pay-runs/${runId}/payment-failures/resolve`, {
      method: "POST",
      body: JSON.stringify({ employee_id: employeeId }),
    }),
  approvePaymentBatch: (runId: string, batchId: string) =>
    request<any>(`/v1/pay-runs/${runId}/payment-batch/approve`, {
      method: "POST",
      body: JSON.stringify({ batch_id: batchId }),
    }),
  voidPaymentBatch: (runId: string, batchId: string, reason: string) =>
    request(`/v1/pay-runs/${runId}/payment-batch/void`, {
      method: "POST",
      body: JSON.stringify({ batch_id: batchId, reason }),
    }),
  prepareFiling: (packKey: string, taxYear: number) =>
    request<any>("/v1/payroll/filing-prep", {
      method: "POST",
      body: JSON.stringify({ pack_key: packKey, tax_year: taxYear }),
    }),
  filingPreps: (year = 0) =>
    request<any[]>(`/v1/payroll/filing-prep${year ? `?year=${year}` : ""}`),
  submitFilingLocal: (id: string) =>
    request<any>(`/v1/payroll/filing-prep/${id}/submit-local`, { method: "POST", body: "{}" }),
  docTemplates: () => request<any[]>("/v1/doc-templates"),
  upsertDocTemplate: (b: unknown) =>
    request<any>("/v1/doc-templates", { method: "POST", body: JSON.stringify(b) }),
  renderDocTemplate: (code: string, vars: Record<string, string>) =>
    request<any>(`/v1/doc-templates/${code}/render`, {
      method: "POST",
      body: JSON.stringify({ vars }),
    }),
  loginOIDC: (idToken: string) =>
    request<AuthOut>("/v1/auth/oidc", {
      method: "POST",
      body: JSON.stringify({ id_token: idToken }),
    }),
  deferredRevenue: (invoiceId = "") =>
    request<any[]>(`/v1/deferred-revenue${invoiceId ? `?invoice_id=${invoiceId}` : ""}`),
  createDeferredRevenue: (b: unknown) =>
    request<any>("/v1/deferred-revenue", { method: "POST", body: JSON.stringify(b) }),
  postDueDeferredRevenue: (asOf = "") =>
    request<any>("/v1/deferred-revenue/post-due", {
      method: "POST",
      body: JSON.stringify({ as_of: asOf }),
    }),
  prepareEInvoice: (id: string) =>
    request<any>(`/v1/invoices/${id}/e-invoice`, { method: "POST", body: "{}" }),
  launchReadiness: () => request<any>("/v1/ops/launch-readiness"),
  webhooks: () => request<any[]>("/v1/webhooks"),
  createWebhook: (b: unknown) =>
    request("/v1/webhooks", { method: "POST", body: JSON.stringify(b) }),
  opsAlerts: () => request<any[]>("/v1/ops/alerts"),
  ackAlert: (id: string) => request(`/v1/ops/alerts/${id}/ack`, { method: "POST", body: "{}" }),
  createBackup: () => request("/v1/ops/backups", { method: "POST", body: "{}" }),
  backups: () => request<any[]>("/v1/ops/backups"),
  modulePermissions: () => request<any[]>("/v1/module-permissions"),
  setModulePermission: (b: unknown) =>
    request("/v1/module-permissions", { method: "POST", body: JSON.stringify(b) }),
  approvalLimits: () => request<any>("/v1/payroll/approval-limits"),
  setApprovalLimits: (b: unknown) =>
    request<any>("/v1/payroll/approval-limits", { method: "POST", body: JSON.stringify(b) }),
  installUKPack: () => request("/v1/packs/uk/install", { method: "POST", body: "{}" }),
  installGMPack: () => request("/v1/packs/gm/install", { method: "POST", body: "{}" }),
  installKEPack: () => request("/v1/packs/ke/install", { method: "POST", body: "{}" }),
  installTZPack: () => request("/v1/packs/tz/install", { method: "POST", body: "{}" }),
  installNGPack: () => request("/v1/packs/ng/install", { method: "POST", body: "{}" }),
  payComponents: (employeeId = "") =>
    request<any[]>(
      `/v1/pay-components${employeeId ? `?employee_id=${encodeURIComponent(employeeId)}` : ""}`,
    ),
  createPayComponent: (b: unknown) =>
    request("/v1/pay-components", { method: "POST", body: JSON.stringify(b) }),
  approveRule: (id: string) => request(`/v1/rules/${id}/approve`, { method: "POST", body: "{}" }),
  deactivateRule: (id: string) =>
    request(`/v1/rules/${id}/deactivate`, { method: "POST", body: "{}" }),
  uploadPack: (b: unknown) =>
    request(`/v1/packs/upload`, { method: "POST", body: JSON.stringify(b) }),
  approvePackVersion: (key: string, version: number) =>
    request(`/v1/packs/${encodeURIComponent(key)}/versions/${version}/approve`, {
      method: "POST",
      body: "{}",
    }),
  installPackByKey: (key: string) =>
    request(`/v1/packs/install`, { method: "POST", body: JSON.stringify({ key }) }),
  entities: () => request<any[]>("/v1/entities"),
  headcount: (periodMonth = "") =>
    request<any[]>(`/v1/headcount-plans${periodMonth ? `?period_month=${periodMonth}` : ""}`),
  createHeadcountPlan: (b: {
    department_id?: string;
    entity_id?: string;
    period_month: string;
    planned: number;
    planned_cost_cents: number;
  }) => request("/v1/headcount-plans", { method: "POST", body: JSON.stringify(b) }),
  payGroups: () => request<any[]>("/v1/pay-groups"),
  team: (from = "", to = "") =>
    request<any[]>(`/v1/me/team${from || to ? `?from=${from}&to=${to}` : ""}`),
};

// HR: contracts, employments, dated changes, exits and the person profile.
// Every call needs a signed-in user. The server checks the role.
export const hrApi = {
  profile: (id: string) => request<any>(`/v1/employees/${id}/profile`),
  employments: (employeeId = "") =>
    request<any[]>(`/v1/employments${employeeId ? `?employee_id=${employeeId}` : ""}`),
  contractTypes: () => request<any[]>("/v1/contract-types"),
  arrangements: () => request<any[]>("/v1/arrangements"),
  classifications: () => request<any[]>("/v1/classifications"),
  contracts: (p: { employee_id?: string; status?: string; expiring_within_days?: number } = {}) => {
    const q = new URLSearchParams();
    if (p.employee_id) q.set("employee_id", p.employee_id);
    if (p.status) q.set("status", p.status);
    if (p.expiring_within_days) q.set("expiring_within_days", String(p.expiring_within_days));
    const s = q.toString();
    return request<any[]>(`/v1/contracts${s ? `?${s}` : ""}`);
  },
  contract: (id: string) => request<any>(`/v1/contracts/${id}`),
  createContract: (b: unknown) =>
    request<any>("/v1/contracts", { method: "POST", body: JSON.stringify(b) }),
  amendContract: (id: string, b: unknown) =>
    request<any>(`/v1/contracts/${id}/amend`, { method: "POST", body: JSON.stringify(b) }),
  decideAmendment: (id: string, approve: boolean, note = "") =>
    request(`/v1/contract-amendments/${id}/decide`, {
      method: "POST",
      body: JSON.stringify({ approve, note }),
    }),
  renewContract: (id: string, b: unknown) =>
    request<any>(`/v1/contracts/${id}/renew`, { method: "POST", body: JSON.stringify(b) }),
  endContract: (id: string, endDate: string, reason: string) =>
    request(`/v1/contracts/${id}/end`, {
      method: "POST",
      body: JSON.stringify({ end_date: endDate, reason }),
    }),
  changes: (employeeId = "", status = "") => {
    const q = new URLSearchParams();
    if (employeeId) q.set("employee_id", employeeId);
    if (status) q.set("status", status);
    const s = q.toString();
    return request<any[]>(`/v1/changes${s ? `?${s}` : ""}`);
  },
  proposeChange: (b: unknown) =>
    request<any>("/v1/changes", { method: "POST", body: JSON.stringify(b) }),
  decideChange: (id: string, approve: boolean, note = "") =>
    request(`/v1/changes/${id}/decide`, {
      method: "POST",
      body: JSON.stringify({ approve, note }),
    }),
  applyDueChanges: (asOf = "") =>
    request<any>("/v1/changes/apply-due", {
      method: "POST",
      body: JSON.stringify({ as_of: asOf }),
    }),
  onboardingSteps: (employeeId = "") =>
    request<any[]>(
      `/v1/onboarding-steps${employeeId ? `?employee_id=${encodeURIComponent(employeeId)}` : ""}`,
    ),
  setOnboardingStep: (b: unknown) =>
    request("/v1/onboarding-steps", { method: "POST", body: JSON.stringify(b) }),
  offboarding: (employeeId = "") =>
    request<any[]>(`/v1/offboarding${employeeId ? `?employee_id=${employeeId}` : ""}`),
  offboardingCase: (id: string) => request<any>(`/v1/offboarding/${id}`),
  startOffboarding: (b: unknown) =>
    request<any>("/v1/offboarding", { method: "POST", body: JSON.stringify(b) }),
  completeOffboarding: (id: string) =>
    request<any>(`/v1/offboarding/${id}/complete`, { method: "POST", body: "{}" }),
  cancelOffboarding: (id: string, reason: string) =>
    request(`/v1/offboarding/${id}/cancel`, { method: "POST", body: JSON.stringify({ reason }) }),
  taskDone: (id: string, note = "") =>
    request(`/v1/offboarding-tasks/${id}/done`, { method: "POST", body: JSON.stringify({ note }) }),
  taskWaive: (id: string, reason: string) =>
    request(`/v1/offboarding-tasks/${id}/waive`, {
      method: "POST",
      body: JSON.stringify({ reason }),
    }),
  certificate: (id: string) => request<{ text: string }>(`/v1/employees/${id}/certificate`),
  jobs: (status = "") => request<any[]>(`/v1/jobs${status ? `?status=${status}` : ""}`),
  candidates: (jobId = "", stage = "") => {
    const q = new URLSearchParams();
    if (jobId) q.set("job_id", jobId);
    if (stage) q.set("stage", stage);
    const s = q.toString();
    return request<any[]>(`/v1/candidates${s ? `?${s}` : ""}`);
  },
  interviews: (candidateId = "") =>
    request<any[]>(`/v1/interviews${candidateId ? `?candidate_id=${candidateId}` : ""}`),
  cycles: () => request<any[]>("/v1/performance-cycles"),
  reviews: (cycleId = "", employeeId = "") => {
    const q = new URLSearchParams();
    if (cycleId) q.set("cycle_id", cycleId);
    if (employeeId) q.set("employee_id", employeeId);
    const s = q.toString();
    return request<any[]>(`/v1/performance-reviews${s ? `?${s}` : ""}`);
  },
  goals: (employeeId = "") =>
    request<any[]>(`/v1/goals${employeeId ? `?employee_id=${employeeId}` : ""}`),
  bands: () => request<any[]>("/v1/salary-bands"),
  raises: (status = "") =>
    request<any[]>(`/v1/raise-proposals${status ? `?status=${status}` : ""}`),
  policies: () => request<any[]>("/v1/policies"),
  createPolicy: (b: unknown) =>
    request<any>("/v1/policies", { method: "POST", body: JSON.stringify(b) }),
  courses: () => request<any[]>("/v1/courses"),
  enrolments: (courseId = "", employeeId = "") => {
    const q = new URLSearchParams();
    if (courseId) q.set("course_id", courseId);
    if (employeeId) q.set("employee_id", employeeId);
    const s = q.toString();
    return request<any[]>(`/v1/course-enrolments${s ? `?${s}` : ""}`);
  },
  surveys: () => request<any[]>("/v1/surveys"),
  engagementSurveys: () => request<any[]>("/v1/engagement-surveys"),
  shiftTemplates: () => request<any[]>("/v1/shift-templates"),
  attendanceRules: () => request<any[]>("/v1/attendance-rules"),
  leaveAdjustments: (employeeId = "") =>
    request<any[]>(
      `/v1/leave-adjustments${employeeId ? `?employee_id=${encodeURIComponent(employeeId)}` : ""}`,
    ),
  flexEntries: (employeeId = "") =>
    request<any[]>(
      `/v1/flex-entries${employeeId ? `?employee_id=${encodeURIComponent(employeeId)}` : ""}`,
    ),
  workflowTemplates: () => request<any[]>("/v1/workflow-templates"),
  workflowDefinitions: () => request<any[]>("/v1/workflow-definitions"),
  saveWorkflowDefinition: (b: unknown) =>
    request<any>("/v1/workflow-definitions", { method: "POST", body: JSON.stringify(b) }),
  documentTemplates: (key = "") =>
    request<any[]>(`/v1/document-templates${key ? `?key=${encodeURIComponent(key)}` : ""}`),
  saveDocumentTemplate: (b: unknown) =>
    request<any>("/v1/document-templates", { method: "POST", body: JSON.stringify(b) }),
  workflows: (entityType = "", state = "") => {
    const q = new URLSearchParams();
    if (entityType) q.set("entity_type", entityType);
    if (state) q.set("state", state);
    const s = q.toString();
    return request<any[]>(`/v1/workflows${s ? `?${s}` : ""}`);
  },
  assignments: (employeeId = "") =>
    request<any[]>(`/v1/org/assignments${employeeId ? `?employee_id=${employeeId}` : ""}`),
  permits: (employeeId = "") =>
    request<any[]>(`/v1/permits${employeeId ? `?employee_id=${employeeId}` : ""}`),
  timeRules: () => request<any[]>("/v1/time-rules"),
  saveTimeRule: (b: unknown) =>
    request("/v1/time-rules", { method: "POST", body: JSON.stringify(b) }),
  timesheets: (employeeId = "", status = "") => {
    const q = new URLSearchParams();
    if (employeeId) q.set("employee_id", employeeId);
    if (status) q.set("status", status);
    const s = q.toString();
    return request<any[]>(`/v1/timesheets${s ? `?${s}` : ""}`);
  },
  timesheet: (id: string) => request<any>(`/v1/timesheets/${id}`),
  buildTimesheet: (b: { employee_id: string; period_start: string; period_end: string }) =>
    request<any>("/v1/timesheets/build", { method: "POST", body: JSON.stringify(b) }),
  addTimesheetLine: (id: string, b: unknown) =>
    request(`/v1/timesheets/${id}/lines`, { method: "POST", body: JSON.stringify(b) }),
  deleteTimesheetLine: (lineId: string) =>
    request(`/v1/timesheet-lines/${lineId}`, { method: "DELETE" }),
  submitTimesheet: (id: string) =>
    request(`/v1/timesheets/${id}/submit`, { method: "POST", body: "{}" }),
  approveTimesheet: (id: string) =>
    request<any>(`/v1/timesheets/${id}/approve`, { method: "POST", body: "{}" }),
  rejectTimesheet: (id: string, reason: string) =>
    request(`/v1/timesheets/${id}/reject`, { method: "POST", body: JSON.stringify({ reason }) }),
  lockTimesheet: (id: string, payRunId: string) =>
    request(`/v1/timesheets/${id}/lock`, {
      method: "POST",
      body: JSON.stringify({ pay_run_id: payRunId }),
    }),
  reopenTimesheet: (id: string, reason: string) =>
    request(`/v1/timesheets/${id}/reopen`, { method: "POST", body: JSON.stringify({ reason }) }),
  candidateSummary: (id: string) => request<any>(`/v1/candidates/${id}/summary`),
  createCandidate: (b: unknown) =>
    request<any>("/v1/candidates", { method: "POST", body: JSON.stringify(b) }),
  candidateStage: (id: string, stage: string) =>
    request(`/v1/candidates/${id}/stage`, { method: "POST", body: JSON.stringify({ stage }) }),
  createJob: (b: unknown) => request<any>("/v1/jobs", { method: "POST", body: JSON.stringify(b) }),
  addInterview: (candidateId: string, b: unknown) =>
    request(`/v1/candidates/${candidateId}/interviews`, {
      method: "POST",
      body: JSON.stringify(b),
    }),
  addScorecard: (candidateId: string, b: unknown) =>
    request(`/v1/candidates/${candidateId}/scorecards`, {
      method: "POST",
      body: JSON.stringify(b),
    }),
  addReference: (candidateId: string, b: unknown) =>
    request<any>(`/v1/candidates/${candidateId}/references`, {
      method: "POST",
      body: JSON.stringify(b),
    }),
  offers: (candidateId = "", status = "") => {
    const q = new URLSearchParams();
    if (candidateId) q.set("candidate_id", candidateId);
    if (status) q.set("status", status);
    const s = q.toString();
    return request<any[]>(`/v1/offers${s ? `?${s}` : ""}`);
  },
  offer: (id: string) => request<any>(`/v1/offers/${id}`),
  createOffer: (b: unknown) =>
    request<any>("/v1/offers", { method: "POST", body: JSON.stringify(b) }),
  decideOffer: (id: string, action: string) =>
    request(`/v1/offers/${id}/decide`, { method: "POST", body: JSON.stringify({ action }) }),
  sendOffer: (id: string) => request(`/v1/offers/${id}/send`, { method: "POST", body: "{}" }),
  candidateDecision: (id: string, accept: boolean, note = "") =>
    request(`/v1/offers/${id}/candidate-decision`, {
      method: "POST",
      body: JSON.stringify({ accept, note }),
    }),
  hireFromOffer: (id: string, legalEntityId = "") =>
    request<any>(`/v1/offers/${id}/hire`, {
      method: "POST",
      body: JSON.stringify({ legal_entity_id: legalEntityId }),
    }),
  criteria: (cycleId = "") =>
    request<any[]>(`/v1/performance-criteria${cycleId ? `?cycle_id=${cycleId}` : ""}`),
  saveCriterion: (b: unknown) =>
    request("/v1/performance-criteria", { method: "POST", body: JSON.stringify(b) }),
  saveReviewForm: (b: unknown) =>
    request<any>("/v1/performance-reviews/form", { method: "POST", body: JSON.stringify(b) }),
  decideReview: (id: string, action: string, note = "") =>
    request(`/v1/performance-reviews/${id}/decide`, {
      method: "POST",
      body: JSON.stringify({ action, note }),
    }),
  closeCycle: (id: string) =>
    request(`/v1/performance-cycles/${id}/close`, { method: "POST", body: "{}" }),
  skills: (employeeId = "", kind = "") => {
    const q = new URLSearchParams();
    if (employeeId) q.set("employee_id", employeeId);
    if (kind) q.set("kind", kind);
    const s = q.toString();
    return request<any[]>(`/v1/employee-skills${s ? `?${s}` : ""}`);
  },
  saveSkill: (b: unknown) =>
    request("/v1/employee-skills", { method: "POST", body: JSON.stringify(b) }),
  expiringSkills: (days = 90) => request<any[]>(`/v1/employee-skills/expiring?days=${days}`),
  courseRequirements: () => request<any[]>("/v1/course-requirements"),
  saveCourseRequirement: (b: unknown) =>
    request("/v1/course-requirements", { method: "POST", body: JSON.stringify(b) }),
  applyTraining: (employeeId: string, anchorDate = "") =>
    request<any>("/v1/training/apply", {
      method: "POST",
      body: JSON.stringify({ employee_id: employeeId, anchor_date: anchorDate }),
    }),
  enrolRequired: (b: unknown) =>
    request("/v1/training/enrol-required", { method: "POST", body: JSON.stringify(b) }),
  startEnrolment: (id: string) =>
    request(`/v1/course-enrolments/${id}/start`, { method: "POST", body: "{}" }),
  completeEnrolment: (id: string) =>
    request(`/v1/course-enrolments/${id}/complete`, { method: "POST", body: "{}" }),
  createCourse: (b: unknown) =>
    request<any>("/v1/courses", { method: "POST", body: JSON.stringify(b) }),
  enrolCourse: (b: unknown) =>
    request("/v1/course-enrolments", { method: "POST", body: JSON.stringify(b) }),
  createCycle: (b: unknown) =>
    request<any>("/v1/performance-cycles", { method: "POST", body: JSON.stringify(b) }),
  setGoal: (b: unknown) => request("/v1/goals", { method: "POST", body: JSON.stringify(b) }),
  createBand: (b: unknown) =>
    request("/v1/salary-bands", { method: "POST", body: JSON.stringify(b) }),
  proposeRaise: (b: unknown) =>
    request<any>("/v1/raise-proposals", { method: "POST", body: JSON.stringify(b) }),
  applyRaise: (id: string) =>
    request(`/v1/raise-proposals/${id}/apply`, { method: "POST", body: "{}" }),
  cases: (employeeId = "", status = "") => {
    const q = new URLSearchParams();
    if (employeeId) q.set("employee_id", employeeId);
    if (status) q.set("status", status);
    const s = q.toString();
    return request<any[]>(`/v1/hr-cases${s ? `?${s}` : ""}`);
  },
  caseDetail: (id: string) => request<any>(`/v1/hr-cases/${id}`),
  createCase: (b: unknown) =>
    request<any>("/v1/hr-cases", { method: "POST", body: JSON.stringify(b) }),
  addCaseEvent: (id: string, b: unknown) =>
    request(`/v1/hr-cases/${id}/events`, { method: "POST", body: JSON.stringify(b) }),
  closeCase: (id: string, outcome: string, note = "") =>
    request(`/v1/hr-cases/${id}/close`, {
      method: "POST",
      body: JSON.stringify({ outcome, note }),
    }),
  caseAccessLog: (caseId = "") =>
    request<any[]>(`/v1/hr-case-access-log${caseId ? `?case_id=${caseId}` : ""}`),
  policyVersions: (policyId: string) => request<any[]>(`/v1/policies/${policyId}/versions`),
  createPolicyVersion: (policyId: string, b: unknown) =>
    request<any>(`/v1/policies/${policyId}/versions`, { method: "POST", body: JSON.stringify(b) }),
  publishPolicyVersion: (policyId: string, versionId: string) =>
    request(`/v1/policies/${policyId}/versions/${versionId}/publish`, {
      method: "POST",
      body: "{}",
    }),
  acknowledgePolicyVersion: (policyId: string, versionId: string) =>
    request(`/v1/policies/${policyId}/versions/${versionId}/acknowledge`, {
      method: "POST",
      body: "{}",
    }),
  applicablePolicy: (policyId: string, employeeId: string) =>
    request<any>(`/v1/policies/${policyId}/applicable?employee_id=${employeeId}`),
  countryRules: (country = "", topic = "") => {
    const q = new URLSearchParams();
    if (country) q.set("country", country);
    if (topic) q.set("topic", topic);
    const s = q.toString();
    return request<any[]>(`/v1/hr-country-rules${s ? `?${s}` : ""}`);
  },
  createCountryRule: (b: unknown) =>
    request<any>("/v1/hr-country-rules", { method: "POST", body: JSON.stringify(b) }),
  signCountryRule: (id: string) =>
    request(`/v1/hr-country-rules/${id}/sign`, { method: "POST", body: "{}" }),
  publishCountryRule: (id: string) =>
    request(`/v1/hr-country-rules/${id}/publish`, { method: "POST", body: "{}" }),
  customTypes: () => request<any[]>("/v1/hr-custom-record-types"),
  createCustomType: (b: unknown) =>
    request<any>("/v1/hr-custom-record-types", { method: "POST", body: JSON.stringify(b) }),
  customRecords: (typeCode = "", status = "") => {
    const q = new URLSearchParams();
    if (typeCode) q.set("type_code", typeCode);
    if (status) q.set("status", status);
    const s = q.toString();
    return request<any[]>(`/v1/hr-custom-records${s ? `?${s}` : ""}`);
  },
  createCustomRecord: (b: unknown) =>
    request<any>("/v1/hr-custom-records", { method: "POST", body: JSON.stringify(b) }),
  submitCustomRecord: (id: string) =>
    request(`/v1/hr-custom-records/${id}/submit`, { method: "POST", body: "{}" }),
  decideCustomRecord: (id: string, approve: boolean, note = "") =>
    request(`/v1/hr-custom-records/${id}/decide`, {
      method: "POST",
      body: JSON.stringify({ approve, note }),
    }),
  intelligence: (asOf = "", withinDays = 30) =>
    request<any>(`/v1/reports/hr-intelligence?as_of=${asOf}&within_days=${withinDays}`),
  runMonitors: () => request<any>("/v1/hr-monitors/run", { method: "POST", body: "{}" }),
  // Rival parity (migration 0037): shift swaps, talent pools, referrals,
  // recognition, engagement surveys, goal cascade, stamped punches.
  shiftRequests: (status = "", kind = "") => {
    const q = new URLSearchParams();
    if (status) q.set("status", status);
    if (kind) q.set("kind", kind);
    const s = q.toString();
    return request<any[]>(`/v1/shift-requests${s ? `?${s}` : ""}`);
  },
  createShiftRequest: (b: unknown) =>
    request<any>("/v1/shift-requests", { method: "POST", body: JSON.stringify(b) }),
  decideShiftRequest: (id: string, action: string, note = "") =>
    request(`/v1/shift-requests/${id}/decide`, {
      method: "POST",
      body: JSON.stringify({ action, note }),
    }),
  talentPools: () => request<any[]>("/v1/talent-pools"),
  createTalentPool: (b: unknown) =>
    request<any>("/v1/talent-pools", { method: "POST", body: JSON.stringify(b) }),
  addToTalentPool: (poolId: string, candidateId: string) =>
    request(`/v1/talent-pools/${poolId}/members`, {
      method: "POST",
      body: JSON.stringify({ candidate_id: candidateId }),
    }),
  talentPoolMembers: (poolId = "") =>
    request<any[]>(`/v1/talent-pool-members${poolId ? `?pool_id=${poolId}` : ""}`),
  referrals: (status = "", referrerId = "") => {
    const q = new URLSearchParams();
    if (status) q.set("status", status);
    if (referrerId) q.set("referrer_id", referrerId);
    const s = q.toString();
    return request<any[]>(`/v1/employee-referrals${s ? `?${s}` : ""}`);
  },
  createReferral: (b: unknown) =>
    request<any>("/v1/employee-referrals", { method: "POST", body: JSON.stringify(b) }),
  setReferralStatus: (id: string, status: string) =>
    request(`/v1/employee-referrals/${id}/status`, {
      method: "POST",
      body: JSON.stringify({ status }),
    }),
  recognitions: (employeeId = "") =>
    request<any[]>(`/v1/recognitions${employeeId ? `?employee_id=${employeeId}` : ""}`),
  createRecognition: (b: unknown) =>
    request<any>("/v1/recognitions", { method: "POST", body: JSON.stringify(b) }),
  createEngagementSurvey: (b: unknown) =>
    request<any>("/v1/engagement-surveys", { method: "POST", body: JSON.stringify(b) }),
  respondEngagementSurvey: (id: string, b: unknown) =>
    request(`/v1/engagement-surveys/${id}/respond`, { method: "POST", body: JSON.stringify(b) }),
  engagementReport: (id: string) => request<any>(`/v1/engagement-surveys/${id}/report`),
  goalsFull: (employeeId = "", kind = "") => {
    const q = new URLSearchParams();
    if (employeeId) q.set("employee_id", employeeId);
    if (kind) q.set("kind", kind);
    const s = q.toString();
    return request<any[]>(`/v1/goals/full${s ? `?${s}` : ""}`);
  },
  createGoalFull: (b: unknown) =>
    request<any>("/v1/goals/full", { method: "POST", body: JSON.stringify(b) }),
  updateGoalProgress: (id: string, progressHundredths: number) =>
    request(`/v1/goals/${id}/progress`, {
      method: "POST",
      body: JSON.stringify({ progress_hundredths: progressHundredths }),
    }),
  stampedPunches: (employeeId = "", from = "", to = "") => {
    const q = new URLSearchParams();
    if (employeeId) q.set("employee_id", employeeId);
    if (from) q.set("from", from);
    if (to) q.set("to", to);
    const s = q.toString();
    return request<any[]>(`/v1/clock/punches-stamped${s ? `?${s}` : ""}`);
  },
};

import { formatMoney } from "./money";

export function money(cents: number, currency?: string | null): string {
  return formatMoney(cents, currency);
}

export function saveSession(out: AuthOut) {
  // Tokens are set by the API as httpOnly cookies. Only the active tenant ID
  // (not a secret) is kept on this device for convenience.
  try {
    localStorage.removeItem("flow_token");
    localStorage.removeItem("flow_refresh");
  } catch {}
  if (out.tenant_id) localStorage.setItem("flow_tenant", out.tenant_id);
}

export function clearSession() {
  if (typeof window !== "undefined") {
    // Revoke the server session and clear the httpOnly cookies.
    fetch(`${API_URL}/v1/auth/logout`, {
      method: "POST",
      credentials: "include",
      headers: { "Content-Type": "application/json", ...csrfHeaders() },
      body: "{}",
    }).catch(() => {});
  }
  localStorage.removeItem("flow_token");
  localStorage.removeItem("flow_refresh");
  localStorage.removeItem("flow_tenant");
}

// If sign-in is gone, clear it and go to the sign-in page.
// Keep the page the user wanted so they return there after sign-in.
// Never call this from the sign-in page itself.
export function redirectToSignIn(): boolean {
  if (typeof window === "undefined") return false;
  const here = window.location.pathname;
  if (here === "/login" || here === "/signup" || here === "/onboarding") return false;
  clearSession();
  const back = encodeURIComponent(here + window.location.search);
  window.location.replace(`/login?next=${back}`);
  return true;
}

function handle401(status: number): void {
  if (status === 401) redirectToSignIn();
}

// Map any failure to a short action the user can do.
// Full detail stays out of the screen. Own plain errors (no status) pass through.
export function userActionFor(e: any): string {
  const status = e?.status;
  if (status === 401) return "Please sign in again.";
  if (status === 403) return "You do not have access to do that.";
  if (status === 404) return "That page or record was not found.";
  if (status === 409) return "That already exists. Check it, then try again.";
  if (status === 400 || status === 413 || status === 422) {
    const m = String(e?.message ?? "");
    if (m && m.length <= 160 && !/[<>{}]|stack|sql|panic|goroutine/i.test(m)) return m;
    return "Please check what you entered, then try again.";
  }
  if (!status && e instanceof Error && e.message && !/fetch|network|load failed/i.test(e.message))
    return e.message;
  return "Something went wrong. Try again.";
}

// Kept for callers that check "is there a session?". The real token is
// httpOnly, so the page cannot (and must not) read it.
export function token(): string {
  return "";
}
