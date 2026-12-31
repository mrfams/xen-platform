"use client";

export const API_BASE = process.env.NEXT_PUBLIC_ADMIN_API_URL || "http://localhost:8090";

let onUnauthorized: (() => void) | null = null;
export function setUnauthorizedHandler(fn: () => void) {
  onUnauthorized = fn;
}

export function getToken(): string {
  if (typeof window === "undefined") return "";
  return localStorage.getItem("xen_admin_token") || "";
}

export async function api<T = any>(
  path: string,
  opts: { method?: string; body?: any } = {},
): Promise<T> {
  const token = getToken();
  const headers: Record<string, string> = { "Content-Type": "application/json" };
  if (token) headers.Authorization = "Bearer " + token;
  let res: Response;
  try {
    res = await fetch(API_BASE + path, {
      method: opts.method || "GET",
      headers,
      body: opts.body !== undefined ? JSON.stringify(opts.body) : undefined,
    });
  } catch {
    throw new Error("Cannot reach the Xen Admin API. Check the server.");
  }
  let data: any;
  const text = await res.text();
  try {
    data = text ? JSON.parse(text) : null;
  } catch {
    data = { error: text };
  }
  if (res.status === 401 && !path.startsWith("/admin/auth/")) {
    if (onUnauthorized) onUnauthorized();
    throw new Error(data?.error || "Session expired");
  }
  if (!res.ok) {
    const err: any = new Error(data?.error || `Request failed (${res.status})`);
    err.status = res.status;
    err.data = data;
    throw err;
  }
  return data as T;
}

export async function downloadExport(report: string, from: string, to: string) {
  const token = getToken();
  const res = await fetch(
    `${API_BASE}/admin/analytics/export?report=${encodeURIComponent(report)}&from=${from}&to=${to}`,
    {
      headers: token ? { Authorization: "Bearer " + token } : {},
    },
  );
  if (!res.ok) {
    let msg = `Export failed (${res.status})`;
    try {
      const j = await res.json();
      msg = j.error || msg;
    } catch {}
    throw new Error(msg);
  }
  const blob = await res.blob();
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = `xen-${report}-${from || "report"}.csv`;
  document.body.appendChild(a);
  a.click();
  a.remove();
  URL.revokeObjectURL(url);
}

export type Meta = {
  staff: any;
  permissions: Record<string, boolean>;
  catalog: { key: string; group: string; label: string }[];
  resources: ResourceDef[];
  roles: {
    key: string;
    name: string;
    description: string;
    parent_key: string;
    rank: number;
    is_system: boolean;
  }[];
};

export type FieldDef = {
  name: string;
  label: string;
  type: string;
  required?: boolean;
  options?: string[];
  ref?: string;
  ref_label?: string;
  help?: string;
  read_only?: boolean;
  hide_list?: boolean;
  sensitive?: boolean;
};

export type ResourceDef = {
  Name: string;
  Label: string;
  Group: string;
  Table: string;
  PK: string;
  PKType: string;
  ReadPerm: string;
  WritePerm: string;
  DeletePerm: string;
  SearchCols: string[];
  OrderBy: string;
  Fields: FieldDef[];
  Deletable: boolean;
  Versioned: boolean;
  ScopeTickets: boolean;
  Special: string;
};
