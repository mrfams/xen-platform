"use client";

import React, { useCallback, useEffect, useMemo, useState } from "react";
import { api, FieldDef, Meta, ResourceDef } from "../lib/api";

export type AppCtx = {
  meta: Meta;
  refreshMeta: () => Promise<void>;
  toast: (msg: string, tone?: "ok" | "bad" | "") => void;
  confirm: (title: string, message: string, confirmLabel?: string) => Promise<boolean>;
  navigate: (path: string) => void;
  setParams: (params: Record<string, string | null>) => void;
  params: URLSearchParams;
  path: string;
  refreshKey: number;
  reload: () => void;
};

export function fmtDate(v: any, withTime = true): string {
  if (!v) return "—";
  const d = new Date(v);
  if (isNaN(d.getTime())) return String(v);
  const opts: Intl.DateTimeFormatOptions = withTime
    ? { year: "numeric", month: "short", day: "numeric", hour: "2-digit", minute: "2-digit" }
    : { year: "numeric", month: "short", day: "numeric" };
  return d.toLocaleString(undefined, opts);
}
export function fmtDateShort(v: any): string {
  if (!v) return "—";
  const d = new Date(v);
  if (isNaN(d.getTime())) return String(v);
  return d.toLocaleDateString(undefined, { year: "numeric", month: "short", day: "numeric" });
}
export function fmtMoney(cents: any, currency = "USD"): string {
  const n = Number(cents || 0);
  try {
    return new Intl.NumberFormat(undefined, {
      style: "currency",
      currency: currency || "USD",
      maximumFractionDigits: 2,
    }).format(n / 100);
  } catch {
    return (n / 100).toFixed(2) + " " + currency;
  }
}
export function fmtNumber(v: any): string {
  if (v === null || v === undefined || v === "") return "—";
  return Number(v).toLocaleString();
}
export function titleCase(v: any): string {
  return String(v ?? "")
    .replace(/_/g, " ")
    .replace(/\b\w/g, (c) => c.toUpperCase());
}
export function toneFor(value: any): string {
  const v = String(value ?? "").toLowerCase();
  if (
    [
      "active",
      "operational",
      "connected",
      "healthy",
      "approved",
      "paid",
      "resolved",
      "success",
      "executed",
      "compliant",
      "converted",
      "done",
      "available",
      "deployed",
      "succeeded",
      "published",
      "sent",
      "completed",
      "won",
    ].includes(v)
  )
    return "ok";
  if (
    [
      "pending",
      "trialing",
      "watch",
      "investigating",
      "identified",
      "monitoring",
      "in_progress",
      "in progress",
      "open",
      "draft",
      "new",
      "contacted",
      "scheduled",
      "queued",
      "past_due",
      "pending_deletion",
      "partially_refunded",
      "paused",
      "on_hold",
      "in_progress",
    ].includes(v)
  )
    return "warn";
  if (
    [
      "suspended",
      "disabled",
      "down",
      "degraded",
      "failed",
      "dead",
      "rejected",
      "cancelled",
      "at_risk",
      "churn_risk",
      "sev1",
      "sev2",
      "urgent",
      "high",
      "critical",
      "error",
      "past_due",
      "blocked",
      "uncollectible",
      "gap",
    ].includes(v)
  )
    return "bad";
  if (
    ["trialing", "published", "info", "open", "normal", "medium", "notice", "pending"].includes(v)
  )
    return "info";
  return "";
}
export function Badge({
  children,
  tone,
  dot,
}: {
  children: React.ReactNode;
  tone?: string;
  dot?: boolean;
}) {
  return (
    <span className={`badge ${tone || toneFor(children)} ${dot ? "dot" : ""}`}>
      {typeof children === "string" ? titleCase(children) : children}
    </span>
  );
}

export function Modal({
  title,
  subtitle,
  onClose,
  children,
  footer,
  size,
}: {
  title: string;
  subtitle?: string;
  onClose: () => void;
  children: React.ReactNode;
  footer?: React.ReactNode;
  size?: "wide" | "xwide";
}) {
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);
  return (
    <div
      className="modal-back"
      onMouseDown={(e) => {
        if (e.target === e.currentTarget) onClose();
      }}
    >
      <div className={`modal ${size || ""}`} role="dialog" aria-modal="true" aria-label={title}>
        <div className="modal-head">
          <div>
            <h2>{title}</h2>
            {subtitle && <div className="m-sub">{subtitle}</div>}
          </div>
          <button className="close-x" onClick={onClose} aria-label="Close">
            ×
          </button>
        </div>
        <div className="modal-body">{children}</div>
        {footer && <div className="modal-foot">{footer}</div>}
      </div>
    </div>
  );
}

export function PageHeader({
  title,
  subtitle,
  actions,
}: {
  title: string;
  subtitle?: string;
  actions?: React.ReactNode;
}) {
  return (
    <div className="page-head">
      <div>
        <h1>{title}</h1>
        {subtitle && <div className="page-sub">{subtitle}</div>}
      </div>
      {actions && <div className="page-actions">{actions}</div>}
    </div>
  );
}

export function Tabs({
  tabs,
  active,
  onChange,
}: {
  tabs: { id: string; label: string; count?: number }[];
  active: string;
  onChange: (id: string) => void;
}) {
  return (
    <div className="tabs" role="tablist">
      {tabs.map((t) => (
        <button
          key={t.id}
          role="tab"
          aria-selected={active === t.id}
          className={`tab ${active === t.id ? "active" : ""}`}
          onClick={() => onChange(t.id)}
        >
          {t.label}
          {typeof t.count === "number" && <span className="tab-count">{t.count}</span>}
        </button>
      ))}
    </div>
  );
}

export function Stat({
  label,
  value,
  sub,
  tone,
}: {
  label: string;
  value: React.ReactNode;
  sub?: string;
  tone?: string;
}) {
  return (
    <div className={`stat ${tone ? "tone-" + tone : ""}`}>
      <div className="s-label">{label}</div>
      <div className="s-value">{value}</div>
      {sub && <div className="s-sub">{sub}</div>}
    </div>
  );
}

export function Loading({ label = "Loading…" }: { label?: string }) {
  return (
    <div className="empty">
      <div className="e-title">{label}</div>
    </div>
  );
}
export function ErrorBox({ message, onRetry }: { message: string; onRetry?: () => void }) {
  return (
    <div
      className="notice bad"
      style={{ display: "flex", alignItems: "center", justifyContent: "space-between", gap: 10 }}
    >
      <span>{message}</span>
      {onRetry && (
        <button className="btn btn-sm" onClick={onRetry}>
          Retry
        </button>
      )}
    </div>
  );
}
export function Locked({ perm }: { perm: string }) {
  return (
    <div className="notice warn">
      You do not have the permission to view this area. Required permission:{" "}
      <strong className="mono">{perm}</strong>.
    </div>
  );
}

export function useAsync<T>(loader: () => Promise<T>, deps: any[]) {
  const [data, setData] = useState<T | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [tick, setTick] = useState(0);
  useEffect(() => {
    let alive = true;
    setLoading(true);
    setError("");
    loader()
      .then((d) => {
        if (alive) setData(d);
      })
      .catch((e) => {
        if (alive) setError(e.message || "Could not load data");
      })
      .finally(() => {
        if (alive) setLoading(false);
      });
    return () => {
      alive = false;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [...deps, tick]);
  return { data, loading, error, reload: () => setTick((t) => t + 1), setData };
}

export type Option = { id: string; label: string };
const optionsCache = new Map<string, Option[]>();
export async function loadOptions(name: string, force = false): Promise<Option[]> {
  if (!force && optionsCache.has(name)) return optionsCache.get(name)!;
  const data = await api<Option[]>(`/admin/options/${encodeURIComponent(name)}`);
  optionsCache.set(name, data || []);
  return data || [];
}

function optionLabel(options: Option[], value: any): string {
  if (value === null || value === undefined || value === "") return "—";
  return options.find((o) => String(o.id) === String(value))?.label || String(value);
}

export function ValueCell({
  def: _def,
  field,
  value,
  options,
  ctx,
}: {
  def?: ResourceDef;
  field: FieldDef;
  value: any;
  options: Record<string, Option[]>;
  ctx?: AppCtx;
}) {
  if (value === null || value === undefined || value === "")
    return <span className="muted">—</span>;
  if (field.name === "key_last4")
    return value ? (
      <span className="mono">••••{String(value)}</span>
    ) : (
      <span className="muted">Not set</span>
    );
  if (field.type === "checkbox")
    return <Badge tone={value ? "ok" : ""}>{value ? "Yes" : "No"}</Badge>;
  if (field.type === "reference") {
    const label = optionLabel(options[field.ref || ""] || [], value);
    if (field.ref === "organizations" && ctx) {
      return (
        <span
          className="link"
          onClick={(e) => {
            e.stopPropagation();
            ctx.setParams({ org: String(value) });
            ctx.navigate(`/customers?org=${value}`);
          }}
        >
          {label}
        </span>
      );
    }
    return <span>{label}</span>;
  }
  if (field.type === "money") return <span className="nowrap">{fmtMoney(value)}</span>;
  if (field.type === "datetime") return <span className="nowrap">{fmtDate(value)}</span>;
  if (field.type === "date") return <span className="nowrap">{fmtDateShort(value)}</span>;
  if (field.type === "tags") {
    const arr: string[] = Array.isArray(value) ? value : [];
    if (!arr.length) return <span className="muted">—</span>;
    return (
      <div className="pill-row">
        {arr.slice(0, 4).map((x) => (
          <span className="badge" key={x}>
            {x}
          </span>
        ))}
        {arr.length > 4 && <span className="badge">+{arr.length - 4}</span>}
      </div>
    );
  }
  if (field.type === "json") {
    const s = typeof value === "string" ? value : JSON.stringify(value);
    return (
      <span className="mono cell-clip" title={s}>
        {s}
      </span>
    );
  }
  const s = String(value);
  if (
    field.name === "status" ||
    field.name === "priority" ||
    field.name === "severity" ||
    field.name === "health" ||
    field.name === "outcome" ||
    field.name === "escalated"
  ) {
    return <Badge>{s}</Badge>;
  }
  if (field.type === "textarea")
    return (
      <span className="cell-clip" title={s}>
        {s}
      </span>
    );
  return <span>{s}</span>;
}

function initialForm(def: ResourceDef, row: any | null, _meta: Meta): Record<string, any> {
  const out: Record<string, any> = {};
  for (const f of def.Fields) {
    const v = row ? row[f.name] : undefined;
    if (f.type === "checkbox")
      out[f.name] =
        v === undefined ? (f.name === "active" || f.name === "enabled" ? true : false) : !!v;
    else if (f.type === "json")
      out[f.name] =
        v === null || v === undefined || v === ""
          ? ""
          : typeof v === "string"
            ? v
            : JSON.stringify(v, null, 2);
    else if (f.type === "tags") out[f.name] = Array.isArray(v) ? v.join(", ") : v || "";
    else if (f.type === "datetime") {
      if (v) {
        const d = new Date(v);
        out[f.name] = isNaN(d.getTime())
          ? ""
          : new Date(d.getTime() - d.getTimezoneOffset() * 60000).toISOString().slice(0, 16);
      } else out[f.name] = "";
    } else if (f.type === "date") out[f.name] = v ? String(v).slice(0, 10) : "";
    else if (f.type === "number" || f.type === "money")
      out[f.name] = v === null || v === undefined ? "" : String(v);
    else out[f.name] = v === null || v === undefined ? "" : String(v);
  }
  return out;
}

function FieldInput({
  def,
  field,
  value,
  onChange,
  meta,
  options,
}: {
  def: ResourceDef;
  field: FieldDef;
  value: any;
  onChange: (v: any) => void;
  meta: Meta;
  options: Record<string, Option[]>;
}) {
  const isKeyLast4 = field.name === "key_last4";
  const readOnly =
    field.read_only ||
    isKeyLast4 ||
    (def.Name === "access_grants" && field.name === "expires_at" && false);
  const label = (
    <label>
      {field.label}
      {field.required && <span className="req">*</span>}
    </label>
  );
  if (field.type === "checkbox") {
    return (
      <div className="field check">
        <label>
          <input
            type="checkbox"
            checked={!!value}
            onChange={(e) => onChange(e.target.checked)}
            disabled={readOnly}
          />{" "}
          {field.label}
        </label>
        {field.help && <div className="help">{field.help}</div>}
      </div>
    );
  }
  if (field.type === "textarea" || field.type === "json") {
    return (
      <div
        className={`field ${field.type === "json" || field.name === "body" || field.name === "description" ? "full" : ""}`}
      >
        {label}
        <textarea
          value={value ?? ""}
          onChange={(e) => onChange(e.target.value)}
          placeholder={field.type === "json" ? "{}" : ""}
          rows={field.type === "json" ? 5 : field.name === "body" ? 6 : 3}
          className={field.type === "json" ? "mono" : ""}
          disabled={readOnly}
        />
        {field.help && <div className="help">{field.help}</div>}
      </div>
    );
  }
  if (field.type === "select") {
    let opts = field.options || [];
    if (def.Name === "access_grants" && field.name === "permission")
      opts = meta.catalog.map((p) => p.key);
    if (def.Name === "access_grants" && field.name === "permission") {
      return (
        <div className="field">
          {label}
          <select value={value ?? ""} onChange={(e) => onChange(e.target.value)}>
            <option value="">Select permission…</option>
            {meta.catalog.map((p) => (
              <option key={p.key} value={p.key}>
                {p.group} — {p.label} ({p.key})
              </option>
            ))}
          </select>
        </div>
      );
    }
    return (
      <div className="field">
        {label}
        <select value={value ?? ""} onChange={(e) => onChange(e.target.value)} disabled={readOnly}>
          <option value="">{field.required ? "Select…" : "—"}</option>
          {opts.map((o) => (
            <option key={o} value={o}>
              {titleCase(o)}
            </option>
          ))}
        </select>
        {field.help && <div className="help">{field.help}</div>}
      </div>
    );
  }
  if (field.type === "reference") {
    const opts = options[field.ref || ""] || [];
    return (
      <div className="field">
        {label}
        <select value={value ?? ""} onChange={(e) => onChange(e.target.value)} disabled={readOnly}>
          <option value="">{field.required ? "Select…" : "—"}</option>
          {opts.map((o) => (
            <option key={o.id} value={o.id}>
              {o.label}
            </option>
          ))}
        </select>
        {field.help && <div className="help">{field.help}</div>}
      </div>
    );
  }
  let type = "text";
  if (field.type === "email") type = "email";
  if (field.type === "number" || field.type === "money") type = "number";
  if (field.type === "date") type = "date";
  if (field.type === "datetime") type = "datetime-local";
  return (
    <div className="field">
      {label}
      <input
        type={type}
        value={value ?? ""}
        onChange={(e) => onChange(e.target.value)}
        disabled={readOnly}
        placeholder={
          field.type === "tags"
            ? "Comma separated values"
            : field.name === "base_url" || field.name === "endpoint"
              ? "https://…"
              : ""
        }
      />
      {field.help && <div className="help">{field.help}</div>}
      {field.type === "money" && (
        <div className="help">Amount in minor units (for example 1000 = 10.00).</div>
      )}
    </div>
  );
}

function buildPayload(
  def: ResourceDef,
  form: Record<string, any>,
  isEdit: boolean,
): Record<string, any> {
  const payload: Record<string, any> = {};
  for (const f of def.Fields) {
    if (f.read_only || f.name === "key_last4") continue;
    if (def.Name === "access_grants" && f.name === "revoked_at") continue;
    if (def.PK === f.name && isEdit) continue;
    const v = form[f.name];
    if (f.type === "checkbox") {
      payload[f.name] = !!v;
      continue;
    }
    if (v === "" || v === null || v === undefined) {
      if (!isEdit) continue;
      if (f.required) throw new Error(f.label + " is required");
      payload[f.name] = null;
      continue;
    }
    if (f.type === "number" || f.type === "money") {
      const n = Number(v);
      if (isNaN(n)) throw new Error(f.label + " must be a number");
      payload[f.name] = f.type === "money" ? Math.round(n) : n;
    } else if (f.type === "json") {
      try {
        payload[f.name] = typeof v === "string" ? JSON.parse(v) : v;
      } catch {
        throw new Error(f.label + " is not valid JSON");
      }
    } else if (f.type === "tags") {
      payload[f.name] = Array.isArray(v)
        ? v
        : String(v)
            .split(",")
            .map((x) => x.trim())
            .filter(Boolean);
    } else if (f.type === "datetime") {
      const d = new Date(v);
      payload[f.name] = isNaN(d.getTime()) ? String(v) : d.toISOString();
    } else {
      payload[f.name] = typeof v === "string" ? v.trim() : v;
    }
  }
  for (const f of def.Fields) {
    if (
      f.required &&
      !isEdit &&
      (payload[f.name] === undefined || payload[f.name] === null || payload[f.name] === "")
    )
      throw new Error(f.label + " is required");
  }
  return payload;
}

export function ResourceTable({
  name,
  ctx,
  onRow,
  rowActions,
  extraActions,
  hideNew,
  defaultQuery,
  filters,
  onNewCustom,
  className,
}: {
  name: string;
  ctx: AppCtx;
  onRow?: (row: any, reload: () => void) => void;
  rowActions?: (row: any, reload: () => void) => React.ReactNode;
  extraActions?: (reload: () => void) => React.ReactNode;
  hideNew?: boolean;
  defaultQuery?: Record<string, string>;
  filters?: string[];
  onNewCustom?: (reload: () => void) => void;
  className?: string;
}) {
  const def = ctx.meta.resources.find((r) => r.Name === name);
  const [items, setItems] = useState<any[]>([]);
  const [total, setTotal] = useState(0);
  const [q, setQ] = useState("");
  const [filterVals, setFilterVals] = useState<Record<string, string>>(defaultQuery || {});
  const [offset, setOffset] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [options, setOptions] = useState<Record<string, Option[]>>({});
  const [editing, setEditing] = useState<any | null>(null);
  const [creating, setCreating] = useState(false);
  const [form, setForm] = useState<Record<string, any>>({});
  const [formError, setFormError] = useState("");
  const [saving, setSaving] = useState(false);
  const limit = 25;
  const canRead = !!def && !!ctx.meta.permissions[def.ReadPerm];
  const canWrite = !!def && !!def.WritePerm && !!ctx.meta.permissions[def.WritePerm];
  const canDelete =
    !!def && def.Deletable && !!def.DeletePerm && !!ctx.meta.permissions[def.DeletePerm];

  const load = useCallback(async () => {
    if (!def || !canRead) return;
    setLoading(true);
    setError("");
    try {
      const p = new URLSearchParams();
      if (q.trim()) p.set("q", q.trim());
      Object.entries(filterVals).forEach(([k, v]) => {
        if (v) p.set(k, v);
      });
      p.set("limit", String(limit));
      p.set("offset", String(offset));
      const data = await api<{ items: any[]; total: number }>(
        `/admin/resources/${name}?${p.toString()}`,
      );
      setItems(data.items || []);
      setTotal(data.total || 0);
    } catch (e: any) {
      setError(e.message || "Could not load records");
    } finally {
      setLoading(false);
    }
  }, [name, def, canRead, q, filterVals, offset]);

  useEffect(() => {
    load();
  }, [load, ctx.refreshKey]);
  useEffect(() => {
    if (!def) return;
    const refs = new Set<string>();
    def.Fields.forEach((f) => {
      if (f.ref) refs.add(f.ref);
    });
    refs.forEach((ref) => {
      loadOptions(ref)
        .then((opts) => setOptions((prev) => ({ ...prev, [ref]: opts })))
        .catch(() => {});
    });
  }, [def]);

  const filterFields = useMemo(() => {
    if (!def) return [];
    const allowed = filters || [
      "status",
      "priority",
      "severity",
      "kind",
      "category",
      "environment",
      "module",
      "audience",
      "channel",
      "role_key",
    ];
    return def.Fields.filter(
      (f) => f.type === "select" && allowed.includes(f.name) && (f.options || []).length > 0,
    );
  }, [def, filters]);

  const columns = useMemo(() => {
    if (!def) return [];
    const cols: FieldDef[] = [];
    for (const f of def.Fields) {
      if (f.name === def.PK || f.hide_list) continue;
      cols.push(f);
      if (cols.length >= 7) break;
    }
    return cols;
  }, [def]);

  if (!def) return <ErrorBox message={`Unknown resource: ${name}`} />;
  if (!canRead) return <Locked perm={def.ReadPerm} />;

  const openCreate = () => {
    if (onNewCustom) {
      onNewCustom(load);
      return;
    }
    setForm(initialForm(def, null, ctx.meta));
    setFormError("");
    setCreating(true);
    setEditing(null);
  };
  const openEdit = (row: any) => {
    setForm(initialForm(def, row, ctx.meta));
    setFormError("");
    setEditing(row);
    setCreating(false);
  };
  const save = async () => {
    setFormError("");
    setSaving(true);
    try {
      const payload = buildPayload(def, form, !!editing);
      if (editing) {
        await api(`/admin/resources/${name}/${encodeURIComponent(String(editing[def.PK]))}`, {
          method: "PATCH",
          body: payload,
        });
        ctx.toast("Saved changes", "ok");
      } else {
        await api(`/admin/resources/${name}`, { method: "POST", body: payload });
        ctx.toast("Record created", "ok");
      }
      setCreating(false);
      setEditing(null);
      await load();
      ctx.refreshMeta().catch(() => {});
    } catch (e: any) {
      setFormError(e.message || "Could not save");
    } finally {
      setSaving(false);
    }
  };
  const remove = async (row: any) => {
    const ok = await ctx.confirm(
      "Delete record?",
      `Delete this ${def.Label.toLowerCase()} record? This action is recorded in the audit log.`,
      "Delete",
    );
    if (!ok) return;
    try {
      await api(`/admin/resources/${name}/${encodeURIComponent(String(row[def.PK]))}`, {
        method: "DELETE",
      });
      ctx.toast("Record deleted", "ok");
      await load();
    } catch (e: any) {
      ctx.toast(e.message || "Could not delete", "bad");
    }
  };

  const formFields = def.Fields.filter((f) => !(editing && (def.PK === f.name || f.read_only)));
  const title = editing
    ? `Edit ${def.Label.replace(/s$/, "")}`
    : `New ${def.Label.replace(/s$/, "")}`;

  return (
    <div className={`card ${className || ""}`}>
      <div className="toolbar">
        <div className="search-input">
          <input
            value={q}
            onChange={(e) => {
              setQ(e.target.value);
              setOffset(0);
            }}
            placeholder={`Search ${def.Label.toLowerCase()}…`}
          />
        </div>
        {filterFields.map((f) => (
          <select
            key={f.name}
            className="filter-select"
            value={filterVals[f.name] || ""}
            onChange={(e) => {
              setFilterVals((p) => ({ ...p, [f.name]: e.target.value }));
              setOffset(0);
            }}
          >
            <option value="">All {f.label.toLowerCase()}</option>
            {(f.options || []).map((o) => (
              <option key={o} value={o}>
                {titleCase(o)}
              </option>
            ))}
          </select>
        ))}
        <div className="spacer" />
        {extraActions && extraActions(load)}
        {canWrite && !hideNew && (
          <button className="btn btn-primary btn-sm" onClick={openCreate}>
            + New
          </button>
        )}
      </div>
      {error ? (
        <div style={{ padding: 14 }}>
          <ErrorBox message={error} onRetry={load} />
        </div>
      ) : null}
      <div className="table-wrap">
        <table className="data">
          <thead>
            <tr>
              {columns.map((f) => (
                <th key={f.name}>{f.label}</th>
              ))}
              {(rowActions || canWrite || canDelete) && (
                <th style={{ textAlign: "right" }}>Actions</th>
              )}
            </tr>
          </thead>
          <tbody>
            {loading && items.length === 0 ? (
              <tr>
                <td colSpan={columns.length + 1}>
                  <div className="empty">Loading…</div>
                </td>
              </tr>
            ) : items.length === 0 ? (
              <tr>
                <td colSpan={columns.length + 1}>
                  <div className="empty">
                    <div className="e-title">No records yet</div>
                    {canWrite ? "Use the New button to add one." : ""}
                  </div>
                </td>
              </tr>
            ) : (
              items.map((row, idx) => (
                <tr
                  key={String(row[def.PK] ?? idx)}
                  className={onRow ? "clickable" : ""}
                  onClick={() => {
                    if (onRow) onRow(row, load);
                  }}
                >
                  {columns.map((f, ci) => (
                    <td key={f.name}>
                      {ci === 0 ? (
                        <div className="cell-main">
                          <ValueCell
                            def={def}
                            field={f}
                            value={row[f.name]}
                            options={options}
                            ctx={ctx}
                          />
                        </div>
                      ) : (
                        <ValueCell
                          def={def}
                          field={f}
                          value={row[f.name]}
                          options={options}
                          ctx={ctx}
                        />
                      )}
                    </td>
                  ))}
                  {(rowActions || canWrite || canDelete) && (
                    <td onClick={(e) => e.stopPropagation()}>
                      <div className="action-row">
                        {rowActions && rowActions(row, load)}
                        {canWrite && (
                          <button className="btn btn-sm" onClick={() => openEdit(row)}>
                            Edit
                          </button>
                        )}
                        {canDelete && (
                          <button className="btn btn-sm btn-danger" onClick={() => remove(row)}>
                            Delete
                          </button>
                        )}
                      </div>
                    </td>
                  )}
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
      <div className="pager">
        <span>
          {total === 0
            ? "0 records"
            : `${offset + 1}–${Math.min(offset + limit, total)} of ${total}`}
        </span>
        <div className="btns">
          <button
            className="btn btn-sm"
            disabled={offset === 0}
            onClick={() => setOffset(Math.max(0, offset - limit))}
          >
            Previous
          </button>
          <button
            className="btn btn-sm"
            disabled={offset + limit >= total}
            onClick={() => setOffset(offset + limit)}
          >
            Next
          </button>
        </div>
      </div>

      {(creating || editing) && (
        <Modal
          title={title}
          subtitle={def.Label}
          onClose={() => {
            setCreating(false);
            setEditing(null);
          }}
          size={def.Fields.length > 7 ? "wide" : undefined}
          footer={
            <>
              <button
                className="btn"
                onClick={() => {
                  setCreating(false);
                  setEditing(null);
                }}
              >
                Cancel
              </button>
              <button className="btn btn-primary" disabled={saving} onClick={save}>
                {saving ? "Saving…" : "Save"}
              </button>
            </>
          }
        >
          {formError && <div className="form-error">{formError}</div>}
          <div className="form-grid">
            {formFields.map((f) => (
              <FieldInput
                key={f.name}
                def={def}
                field={f}
                value={form[f.name]}
                onChange={(v) => setForm((p) => ({ ...p, [f.name]: v }))}
                meta={ctx.meta}
                options={options}
              />
            ))}
          </div>
        </Modal>
      )}
    </div>
  );
}

export function ResourceWorkspace({
  tabs,
  ctx,
  headerTitle,
  headerSubtitle,
  headerActions,
}: {
  tabs: {
    id: string;
    label: string;
    resource?: string;
    render?: (ctx: AppCtx) => React.ReactNode;
    props?: Partial<React.ComponentProps<typeof ResourceTable>>;
  }[];
  ctx: AppCtx;
  headerTitle: string;
  headerSubtitle?: string;
  headerActions?: React.ReactNode;
}) {
  const initial = ctx.params.get("tab");
  const [active, setActive] = useState(
    initial && tabs.some((t) => t.id === initial) ? initial : tabs[0].id,
  );
  const tab = tabs.find((t) => t.id === active) || tabs[0];
  const change = (id: string) => {
    setActive(id);
    ctx.setParams({ tab: id === tabs[0].id ? null : id });
  };
  return (
    <>
      <PageHeader title={headerTitle} subtitle={headerSubtitle} actions={headerActions} />
      <Tabs
        tabs={tabs.map((t) => ({ id: t.id, label: t.label }))}
        active={active}
        onChange={change}
      />
      {tab.render ? (
        tab.render(ctx)
      ) : tab.resource ? (
        <ResourceTable
          key={tab.resource + (ctx.refreshKey || 0)}
          name={tab.resource}
          ctx={ctx}
          {...(tab.props || {})}
        />
      ) : null}
    </>
  );
}
