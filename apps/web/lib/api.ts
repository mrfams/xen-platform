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
  meProfile: () => request<any>("/v1/me/profile"),
  mfaStatus: () => request<any>("/v1/auth/mfa/status"),
  mfaEnroll: () => request<any>("/v1/auth/mfa/enroll", { method: "POST", body: "{}" }),
  mfaConfirm: (code: string) => request<any>("/v1/auth/mfa/confirm", { method: "POST", body: JSON.stringify({ code }) }),
  mfaDisable: (code: string) => request<any>("/v1/auth/mfa/disable", { method: "POST", body: JSON.stringify({ code }) }),
  revokeAll: () => request("/v1/auth/revoke-all", { method: "POST", body: "{}" }),
  members: () => request<any[]>("/v1/members"),
  createMember: (b: unknown) => request("/v1/members", { method: "POST", body: JSON.stringify(b) }),
  apiKeys: () => request<any[]>("/v1/api-keys"),
  createApiKey: (b: unknown) => request<any>("/v1/api-keys", { method: "POST", body: JSON.stringify(b) }),
  revokeApiKey: (id: string) => request(`/v1/api-keys/${id}/revoke`, { method: "POST", body: "{}" }),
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
  invoices: (status = "") => request<any[]>(`/v1/invoices${status ? `?status=${status}` : ""}`),
  voidInvoice: (id: string) => request(`/v1/invoices/${id}/void`, { method: "POST", body: "{}" }),
  bills: (status = "") => request<any[]>(`/v1/bills${status ? `?status=${status}` : ""}`),
  approveBill: (id: string) => request(`/v1/bills/${id}/approve`, { method: "POST", body: "{}" }),
  postBill: (id: string) => request(`/v1/bills/${id}/post`, { method: "POST", body: "{}" }),
  creditNotes: () => request<any[]>("/v1/credit-notes"),
  createCreditNote: (b: unknown) => request("/v1/credit-notes", { method: "POST", body: JSON.stringify(b) }),
  issueCreditNote: (id: string) => request(`/v1/credit-notes/${id}/issue`, { method: "POST", body: "{}" }),
  parties: (kind = "") => request<any[]>(`/v1/parties${kind ? `?kind=${kind}` : ""}`),
  createParty: (b: unknown) => request("/v1/parties", { method: "POST", body: JSON.stringify(b) }),
  periods: () => request<any[]>("/v1/periods"),
  createPeriod: (b: unknown) => request("/v1/periods", { method: "POST", body: JSON.stringify(b) }),
  lockPeriod: (id: string) => request(`/v1/periods/${id}/lock`, { method: "POST", body: "{}" }),
  periodChecklist: (id: string, lock = false, force = false) =>
    request<any>(`/v1/periods/${id}/checklist`, { method: "POST", body: JSON.stringify({ lock, force }) }),
  generalLedger: (account: string, from = "", to = "") =>
    request<any>(`/v1/reports/general-ledger?account=${encodeURIComponent(account)}${from ? `&from=${from}` : ""}${to ? `&to=${to}` : ""}`),
  cashFlow: (from = "", to = "") =>
    request<any>(`/v1/reports/cash-flow${from || to ? `?from=${from}&to=${to}` : ""}`),
  aging: (asOf?: string) => request<any>(`/v1/reports/aging${asOf ? `?as_of=${asOf}` : ""}`),
  bankReconciliations: () => request<any[]>("/v1/reports/bank-reconciliations"),
  createReconciliation: (b: unknown) => request("/v1/bank-reconciliations", { method: "POST", body: JSON.stringify(b) }),
  getReconciliation: (id: string) => request<any>(`/v1/bank-reconciliations/${id}`),
  matchBankLine: (recId: string, lineId: string, journalId = "") =>
    request(`/v1/bank-reconciliations/${recId}/lines/${lineId}/match`, { method: "POST", body: JSON.stringify({ journal_id: journalId }) }),
  createBudget: (b: unknown) => request("/v1/budgets", { method: "POST", body: JSON.stringify(b) }),
  budgetVsActual: (id: string) => request<any[]>(`/v1/budgets/${id}/vs-actual`),
  fixedAssets: () => request<any[]>("/v1/fixed-assets"),
  createAsset: (b: unknown) => request("/v1/fixed-assets", { method: "POST", body: JSON.stringify(b) }),
  depreciateAsset: (id: string, periodMonth: string) =>
    request(`/v1/fixed-assets/${id}/depreciate`, { method: "POST", body: JSON.stringify({ period_month: periodMonth }) }),
  setFXRate: (b: unknown) => request("/v1/fx-rates", { method: "POST", body: JSON.stringify(b) }),
  convertCents: (amount: string, from: string, to: string, date = "") =>
    request<any>(`/v1/fx-rates/convert?amount_cents=${amount}&from=${from}&to=${to}${date ? `&date=${date}` : ""}`),
  openingBalances: () => request<any[]>("/v1/opening-balances"),
  setOpeningBalances: (b: unknown) => request("/v1/opening-balances", { method: "POST", body: JSON.stringify(b) }),
  recurringJournals: () => request<any[]>("/v1/recurring-journals"),
  createRecurring: (b: unknown) => request("/v1/recurring-journals", { method: "POST", body: JSON.stringify(b) }),
  runDueRecurring: (asOf = "") => request("/v1/recurring-journals/run-due", { method: "POST", body: JSON.stringify({ as_of: asOf }) }),
  createBill: (b: unknown) => request("/v1/bills", { method: "POST", body: JSON.stringify(b) }),
  recordPayment: (b: unknown) => request("/v1/payments", { method: "POST", body: JSON.stringify(b) }),
  capabilities: () => request<any[]>("/v1/capabilities"),
  today: () => request<any>("/v1/agents/today"),
  detectorsAll: () => request<any[]>("/v1/agents/detectors"),
  agentRuns: () => request<any[]>("/v1/agents/runs"),
  tools: () => request<any[]>("/v1/agents/tools"),
  policies: () => request<any[]>("/v1/agents/policies"),
  setPolicy: (b: unknown) => request("/v1/agents/policies", { method: "POST", body: JSON.stringify(b) }),
  identities: () => request<any[]>("/v1/agents/identities"),
  createIdentity: (name: string, role: string) => request<any>("/v1/agents/identities", { method: "POST", body: JSON.stringify({ name, role }) }),
  killSwitch: (id: string, enabled: boolean) =>
    request(`/v1/agents/identities/${id}/kill-switch`, { method: "POST", body: JSON.stringify({ enabled }) }),
  memories: () => request<any[]>("/v1/agents/memories"),
  searchMemories: (q: string) => request<any[]>(`/v1/agents/memories/search?q=${encodeURIComponent(q)}`),
  createMemory: (b: unknown) => request("/v1/agents/memories", { method: "POST", body: JSON.stringify(b) }),
  deleteMemory: (id: string) => request(`/v1/agents/memories/${id}`, { method: "DELETE" }),
  knowledge: () => request<any[]>("/v1/agents/knowledge"),
  searchKnowledge: (q: string) => request<any[]>(`/v1/agents/knowledge/search?q=${encodeURIComponent(q)}`),
  createKnowledge: (b: unknown) => request("/v1/agents/knowledge", { method: "POST", body: JSON.stringify(b) }),
  deleteKnowledge: (id: string) => request(`/v1/agents/knowledge/${id}`, { method: "DELETE" }),
  gaps: () => request<any[]>("/v1/agents/gaps"),
  logGap: (b: unknown) => request("/v1/agents/gaps", { method: "POST", body: JSON.stringify(b) }),
  conversations: () => request<any[]>("/v1/agents/conversations"),
  meEmployee: () => request<any>("/v1/me/employee"),
  createBankChangeRequest: (b: unknown) => request<any>("/v1/bank-change-requests", { method: "POST", body: JSON.stringify(b) }),
  bankChangeRequests: () => request<any[]>("/v1/bank-change-requests"),
  decideBankChange: (id: string, approve: boolean) =>
    request(`/v1/bank-change-requests/${id}/decide`, { method: "POST", body: JSON.stringify({ approve }) }),
  taxCodes: () => request<any[]>("/v1/tax-codes"),
  createTaxCode: (b: unknown) => request("/v1/tax-codes", { method: "POST", body: JSON.stringify(b) }),
  computeTax: (b: unknown) => request<any>("/v1/tax/compute", { method: "POST", body: JSON.stringify(b) }),
  vatReturn: (from = "", to = "") => request<any>(`/v1/reports/vat-return${from || to ? `?from_date=${from}&to_date=${to}` : ""}`),
  purchaseOrders: () => request<any[]>("/v1/purchase-orders"),
  createPO: (b: unknown) => request("/v1/purchase-orders", { method: "POST", body: JSON.stringify(b) }),
  poLines: (id: string) => request<any[]>(`/v1/purchase-orders/${id}/lines`),
  threeWayMatch: (id: string) => request<any[]>(`/v1/purchase-orders/${id}/three-way-match`),
  createGRN: (b: unknown) => request("/v1/goods-receipts", { method: "POST", body: JSON.stringify(b) }),
  expenses: () => request<any[]>("/v1/expenses"),
  createExpense: (b: unknown) => request("/v1/expenses", { method: "POST", body: JSON.stringify(b) }),
  approveExpense: (id: string) => request(`/v1/expenses/${id}/approve`, { method: "POST", body: "{}" }),
  payExpense: (id: string, b: unknown) => request(`/v1/expenses/${id}/pay`, { method: "POST", body: JSON.stringify(b ?? {}) }),
  createInventoryItem: (b: unknown) => request<any>("/v1/inventory/items", { method: "POST", body: JSON.stringify(b) }),
  recordStockMove: (b: unknown) => request<any>("/v1/inventory/moves", { method: "POST", body: JSON.stringify(b) }),
  inventoryValuation: (id: string) => request<any>(`/v1/inventory/items/${id}/valuation`),
  postCOGS: (id: string, b: unknown) => request(`/v1/inventory/items/${id}/post-cogs`, { method: "POST", body: JSON.stringify(b ?? {}) }),
  paymentRuns: () => request<any[]>("/v1/payment-runs"),
  createPaymentRun: (b: unknown) => request("/v1/payment-runs", { method: "POST", body: JSON.stringify(b) }),
  executePaymentRun: (id: string) => request(`/v1/payment-runs/${id}/execute`, { method: "POST", body: "{}" }),
  createRecurringInvoice: (b: unknown) => request("/v1/recurring-invoices", { method: "POST", body: JSON.stringify(b) }),
  runDueRecurringInvoices: () => request("/v1/recurring-invoices/run-due", { method: "POST", body: "{}" }),
  sendInvoiceWithLimit: (b: unknown) => request("/v1/invoices/send-with-limit", { method: "POST", body: JSON.stringify(b) }),
  createAPPolicy: (b: unknown) => request("/v1/ap-policies", { method: "POST", body: JSON.stringify(b) }),
  approveBillPolicy: (id: string) => request<any>(`/v1/bills/${id}/approve-policy`, { method: "POST", body: "{}" }),
  trialBalanceDims: (q = "") => request<any>(`/v1/reports/trial-balance${q ? `?${q}` : ""}`),
  plByDimension: (q = "") => request<any>(`/v1/reports/pl-by-dimension${q ? `?${q}` : ""}`),
  consolidatedTB: (b: unknown) => request<any>("/v1/reports/consolidated-tb", { method: "POST", body: JSON.stringify(b) }),
  fxRevalue: (b: unknown) => request("/v1/fx/revalue", { method: "POST", body: JSON.stringify(b) }),
  disposeAsset: (id: string, b: unknown) => request(`/v1/assets/${id}/dispose`, { method: "POST", body: JSON.stringify(b) }),
  assetRegister: () => request<any[]>("/v1/assets/register"),
  createFiscalCalendar: (b: unknown) => request("/v1/fiscal-calendars", { method: "POST", body: JSON.stringify(b) }),
  generateFiscalPeriods: (id: string, b: unknown) => request(`/v1/fiscal-calendars/${id}/generate-periods`, { method: "POST", body: JSON.stringify(b) }),
  yearEndClose: (id: string, b: unknown) => request(`/v1/fiscal-calendars/${id}/year-end-close`, { method: "POST", body: JSON.stringify(b) }),
  savedReports: () => request<any[]>("/v1/saved-reports"),
  createSavedReport: (b: unknown) => request("/v1/saved-reports", { method: "POST", body: JSON.stringify(b) }),
  importCSV: (b: unknown) => request("/v1/imports/csv", { method: "POST", body: JSON.stringify(b) }),
  importErrors: (batchID: string) => request<any[]>(`/v1/imports/${batchID}/errors`),
  webhooks: () => request<any[]>("/v1/webhooks"),
  createWebhook: (b: unknown) => request("/v1/webhooks", { method: "POST", body: JSON.stringify(b) }),
  opsAlerts: () => request<any[]>("/v1/ops/alerts"),
  ackAlert: (id: string) => request(`/v1/ops/alerts/${id}/ack`, { method: "POST", body: "{}" }),
  createBackup: () => request("/v1/ops/backups", { method: "POST", body: "{}" }),
  backups: () => request<any[]>("/v1/ops/backups"),
  modulePermissions: () => request<any[]>("/v1/module-permissions"),
  setModulePermission: (b: unknown) => request("/v1/module-permissions", { method: "POST", body: JSON.stringify(b) }),
  installUKPack: () => request("/v1/packs/uk/install", { method: "POST", body: "{}" }),
  installGMPack: () => request("/v1/packs/gm/install", { method: "POST", body: "{}" }),
  entities: () => request<any[]>("/v1/entities"),
  payGroups: () => request<any[]>("/v1/pay-groups"),
  team: (from = "", to = "") => request<any[]>(`/v1/me/team${from || to ? `?from=${from}&to=${to}` : ""}`),
  createConversation: (title?: string) =>
    request("/v1/agents/conversations", { method: "POST", body: JSON.stringify({ title: title ?? "New conversation" }) }),
  renameConversation: (id: string, title: string) =>
    request<any>(`/v1/agents/conversations/${id}`, { method: "PATCH", body: JSON.stringify({ title }) }),
  deleteConversation: (id: string) =>
    request(`/v1/agents/conversations/${id}`, { method: "DELETE" }),
  messages: (id: string) => request<any[]>(`/v1/agents/conversations/${id}/messages`),
  sendMessage: (id: string, text: string) =>
    request<any>(`/v1/agents/conversations/${id}/messages`, { method: "POST", body: JSON.stringify({ text }) }),
};

export function money(cents: number): string {
  const sign = cents < 0 ? "-" : "";
  const a = Math.abs(Math.round(cents));
  return `${sign}${Math.floor(a / 100)}.${String(a % 100).padStart(2, "0")}`;
}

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
