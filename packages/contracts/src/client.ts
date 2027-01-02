// Typed Xeem API client. Uses API keys (Bearer xeem_sk_...) or any
// access token issued by Xeem. No cookies, no local storage.
import type { ApiPath, ApiRoute } from "./routes";

export interface XeemClientOptions {
  baseUrl?: string;
  apiKey?: string;
  accessToken?: string;
  fetch?: typeof fetch;
  headers?: Record<string, string>;
}

export interface RequestOptions {
  query?: Record<string, string | number | boolean | undefined>;
  headers?: Record<string, string>;
  signal?: AbortSignal;
  idempotencyKey?: string;
}

export class XeemApiError extends Error {
  status: number;
  code: string;
  body: unknown;
  constructor(status: number, code: string, message: string, body: unknown) {
    super(message);
    this.name = "XeemApiError";
    this.status = status;
    this.code = code;
    this.body = body;
  }
}

type Json = Record<string, unknown>;

export interface Employee { id: string; [key: string]: unknown }
export interface Invoice { id: string; number?: string; status?: string; [key: string]: unknown }
export interface PayRun { id: string; status?: string; [key: string]: unknown }
export interface Webhook { id: string; url: string; events: string[]; active: boolean }
export interface WebhookDelivery { id: string; event: string; status: string; attempts?: number; [key: string]: unknown }
export interface WebhookCreated { id: string; secret: string }
export interface ApiKey { id: string; name?: string; [key: string]: unknown }
export interface TrialBalance { [key: string]: unknown }

const enc = encodeURIComponent;

export class XeemClient {
  private baseUrl: string;
  private apiKey?: string;
  private accessToken?: string;
  private fetchImpl: typeof fetch;
  private extraHeaders: Record<string, string>;

  constructor(options: XeemClientOptions = {}) {
    this.baseUrl = (options.baseUrl ?? "https://xen-flow-api.vercel.app").replace(/\/+$/, "");
    this.apiKey = options.apiKey;
    this.accessToken = options.accessToken;
    this.fetchImpl = options.fetch ?? fetch;
    this.extraHeaders = { ...(options.headers ?? {}) };
  }

  setApiKey(apiKey: string | undefined): void {
    this.apiKey = apiKey;
  }

  setAccessToken(token: string | undefined): void {
    this.accessToken = token;
  }

  private async call<T>(method: string, path: string, body?: unknown, options: RequestOptions = {}): Promise<T> {
    const url = new URL(this.baseUrl + path);
    for (const [k, v] of Object.entries(options.query ?? {})) {
      if (v !== undefined) url.searchParams.set(k, String(v));
    }
    const headers: Record<string, string> = {
      Accept: "application/json",
      ...this.extraHeaders,
      ...(options.headers ?? {}),
    };
    if (body !== undefined) headers["Content-Type"] = "application/json";
    const token = this.accessToken ?? this.apiKey;
    if (token) headers.Authorization = `Bearer ${token}`;
    if (options.idempotencyKey) headers["Idempotency-Key"] = options.idempotencyKey;
    const res = await this.fetchImpl(url.toString(), {
      method,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
      signal: options.signal,
    });
    const text = await res.text();
    let parsed: unknown = undefined;
    if (text) {
      try { parsed = JSON.parse(text); } catch { parsed = text; }
    }
    if (!res.ok) {
      const err = (parsed as { error?: { code?: string; message?: string } } | undefined)?.error;
      throw new XeemApiError(
        res.status,
        err?.code ?? "error",
        err?.message ?? (typeof parsed === "string" ? parsed : res.statusText || "Request failed"),
        parsed,
      );
    }
    return parsed as T;
  }

  readonly employees = {
    list: (options?: RequestOptions) => this.call<{ employees?: Employee[] } & Json>("GET", "/v1/employees", undefined, options),
    get: (id: string, options?: RequestOptions) => this.call<Employee>("GET", `/v1/employees/${enc(id)}`, undefined, options),
    create: (input: Json, options?: RequestOptions) => this.call<Employee>("POST", "/v1/employees", input, options),
  };

  readonly invoices = {
    list: (options?: RequestOptions) => this.call<{ invoices?: Invoice[] } & Json>("GET", "/v1/invoices", undefined, options),
    create: (input: Json, options?: RequestOptions) => this.call<Invoice>("POST", "/v1/invoices", input, options),
    void: (id: string, input: Json = {}, options?: RequestOptions) => this.call<Invoice>("POST", `/v1/invoices/${enc(id)}/void`, input, options),
  };

  readonly payments = {
    create: (input: Json, options?: RequestOptions) => this.call<Json>("POST", "/v1/payments", input, options),
  };

  readonly payRuns = {
    list: (options?: RequestOptions) => this.call<{ pay_runs?: PayRun[] } & Json>("GET", "/v1/pay-runs", undefined, options),
    get: (id: string, options?: RequestOptions) => this.call<PayRun>("GET", `/v1/pay-runs/${enc(id)}`, undefined, options),
    create: (input: Json, options?: RequestOptions) => this.call<PayRun>("POST", "/v1/pay-runs", input, options),
    calculate: (id: string, options?: RequestOptions) => this.call<Json>("POST", `/v1/pay-runs/${enc(id)}/calculate`, {}, options),
    approve: (id: string, options?: RequestOptions) => this.call<Json>("POST", `/v1/pay-runs/${enc(id)}/approve`, {}, options),
    post: (id: string, options?: RequestOptions) => this.call<Json>("POST", `/v1/pay-runs/${enc(id)}/post`, {}, options),
    payslips: (id: string, options?: RequestOptions) => this.call<Json>("GET", `/v1/pay-runs/${enc(id)}/payslips`, undefined, options),
  };

  readonly journals = {
    list: (options?: RequestOptions) => this.call<{ journals?: Json[] } & Json>("GET", "/v1/journals", undefined, options),
    post: (input: Json, options?: RequestOptions) => this.call<Json>("POST", "/v1/journals", input, options),
    reverse: (id: string, options?: RequestOptions) => this.call<Json>("POST", `/v1/journals/${enc(id)}/reverse`, {}, options),
  };

  readonly reports = {
    trialBalance: (asOf: string, options?: RequestOptions) =>
      this.call<TrialBalance>("GET", "/v1/reports/trial-balance", undefined, { ...options, query: { as_of: asOf, ...(options?.query ?? {}) } }),
  };

  readonly webhooks = {
    list: (options?: RequestOptions) => this.call<{ webhooks?: Webhook[] } & Json>("GET", "/v1/webhooks", undefined, options),
    create: (input: { url: string; events: string[]; secret?: string }, options?: RequestOptions) =>
      this.call<WebhookCreated>("POST", "/v1/webhooks", input, options),
    test: (event: string, options?: RequestOptions) =>
      this.call<Json>("POST", `/v1/webhooks/${enc(event)}/test`, {}, options),
    deliveries: (options?: RequestOptions) => this.call<{ deliveries?: WebhookDelivery[] } & Json>("GET", "/v1/webhooks/deliveries", undefined, options),
    replay: (id: string, options?: RequestOptions) =>
      this.call<Json>("POST", `/v1/webhooks/deliveries/${enc(id)}/replay`, {}, options),
  };

  	readonly oauth = {
		// OAuth2 client_credentials exchange for an API key id + raw secret.
		token: (clientId: string, clientSecret: string, options?: RequestOptions) =>
			this.call<{ access_token: string; token_type: string; scope?: string }>(
				"POST", "/v1/oauth/token", { grant_type: "client_credentials", client_id: clientId, client_secret: clientSecret }, options,
			),
	};

	readonly scimTokens = {
		list: (options?: RequestOptions) => this.call<{ scim_tokens?: Json[] } & Json>("GET", "/v1/scim/tokens", undefined, options),
		create: (input: { name: string }, options?: RequestOptions) =>
			this.call<{ id: string; token: string }>("POST", "/v1/scim/tokens", input, options),
		revoke: (id: string, options?: RequestOptions) =>
			this.call<Json>("POST", `/v1/scim/tokens/${enc(id)}/revoke`, {}, options),
	};

	readonly apiKeys = {
    list: (options?: RequestOptions) => this.call<{ api_keys?: ApiKey[] } & Json>("GET", "/v1/api-keys", undefined, options),
    create: (input: { name: string; scopes?: string[] }, options?: RequestOptions) =>
      this.call<{ id: string; key: string } & Json>("POST", "/v1/api-keys", input, options),
    revoke: (id: string, options?: RequestOptions) =>
      this.call<Json>("POST", `/v1/api-keys/${enc(id)}/revoke`, {}, options),
  };
}

// Compile-time check helper: is a method + path registered?
export type IsRegistered<M extends string, P extends string> = ApiRoute extends `${M} ${P}` ? true : false;
export type AnyApiPath = ApiPath;

export function isApiRoute(method: string, path: string): path is string {
  return typeof method === "string" && path.startsWith("/");
}
