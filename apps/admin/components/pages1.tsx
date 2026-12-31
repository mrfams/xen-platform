"use client";

import React, { useEffect, useMemo, useState } from "react";
import { api } from "../lib/api";
import {
  AppCtx,
  Badge,
  ErrorBox,
  fmtDate,
  fmtDateShort,
  fmtMoney,
  Locked,
  Loading,
  Modal,
  PageHeader,
  ResourceTable,
  ResourceWorkspace,
  Stat,
  Tabs,
  titleCase,
  useAsync,
} from "./ui";

/* ------------------------------------------------------------------ Overview */
export function OverviewPage({ ctx }: { ctx: AppCtx }) {
  if (!ctx.meta.permissions["company.read"]) return <Locked perm="company.read" />;
  return <OverviewPageInner ctx={ctx} />;
}
function OverviewPageInner({ ctx }: { ctx: AppCtx }) {
  const {
    data: ov,
    loading,
    error,
    reload,
  } = useAsync<any>(() => api("/admin/overview"), [ctx.refreshKey]);
  return (
    <>
      <PageHeader
        title={`Good day, ${String(ctx.meta.staff.name || "").split(" ")[0] || "there"}`}
        subtitle="Actionable company and platform state. Figures come from live records."
        actions={
          <button className="btn" onClick={reload}>
            Refresh
          </button>
        }
      />
      {error && <ErrorBox message={error} onRetry={reload} />}
      {loading && !ov && <Loading />}
      {ov && (
        <div className="stack">
          <div className="ov-grid">
            {ov.pending_approvals !== undefined && (
              <Stat
                label="Pending approvals"
                value={ov.pending_approvals}
                tone={ov.pending_approvals > 0 ? "warn" : "ok"}
                sub="Need a second approver"
              />
            )}
            {ov.organizations_total !== undefined && (
              <Stat
                label="Organizations"
                value={ov.organizations_total}
                sub={`${ov.organizations_active} active · ${ov.organizations_suspended} suspended`}
              />
            )}
            {ov.users_total !== undefined && (
              <Stat
                label="Customer users"
                value={ov.users_total}
                sub={`${ov.new_users_30d} new in 30 days`}
              />
            )}
            {ov.active_subscriptions !== undefined && (
              <Stat
                label="Active subscriptions"
                value={ov.active_subscriptions}
                sub={`${ov.past_due_subscriptions} past due`}
                tone={ov.past_due_subscriptions > 0 ? "warn" : ""}
              />
            )}
            {ov.mrr_cents !== undefined && (
              <Stat
                label="Monthly recurring revenue"
                value={fmtMoney(ov.mrr_cents)}
                sub="Active subscriptions only"
              />
            )}
            {ov.month_revenue_cents !== undefined && (
              <Stat
                label="Revenue this month"
                value={fmtMoney(
                  Number(ov.month_revenue_cents) - Number(ov.month_refunds_cents || 0),
                )}
                sub={`${fmtMoney(ov.month_refunds_cents)} refunded`}
              />
            )}
            {ov.month_expenses_cents !== undefined && (
              <Stat
                label="Expenses this month"
                value={fmtMoney(ov.month_expenses_cents)}
                sub={`${ov.pending_expenses} pending approval`}
              />
            )}
            {ov.open_tickets !== undefined && (
              <Stat
                label="Open tickets"
                value={ov.open_tickets}
                sub={`${ov.overdue_tickets} past SLA · ${ov.escalated_tickets} escalated`}
                tone={ov.overdue_tickets > 0 ? "bad" : ""}
              />
            )}
            {ov.open_incidents !== undefined && (
              <Stat
                label="Open incidents"
                value={ov.open_incidents}
                tone={ov.open_incidents > 0 ? "bad" : "ok"}
                sub={`${ov.services_down} services degraded or down`}
              />
            )}
            {ov.ai_month_cost_cents !== undefined && (
              <Stat
                label="AI cost this month"
                value={fmtMoney(ov.ai_month_cost_cents)}
                sub={`${ov.ai_active_agents} active agents`}
              />
            )}
            {ov.overdue_tasks !== undefined && (
              <Stat
                label="Overdue internal tasks"
                value={ov.overdue_tasks}
                tone={ov.overdue_tasks > 0 ? "warn" : "ok"}
                sub={`${ov.my_open_tasks} open for you`}
              />
            )}
            {ov.failed_jobs !== undefined && (
              <Stat
                label="Failed background jobs"
                value={ov.failed_jobs}
                tone={ov.failed_jobs > 0 ? "bad" : "ok"}
                sub="Flow outbox"
              />
            )}
          </div>

          <div className="grid grid-2">
            {ov.pending_approvals !== undefined && (
              <div className="card">
                <div className="card-head">
                  <h3>Pending approvals</h3>
                  <span className="link" onClick={() => ctx.navigate("/approvals")}>
                    Open approvals
                  </span>
                </div>
                <div className="ov-list">
                  {(ov.pending_approval_items || []).length === 0 && (
                    <div className="empty">No approvals waiting.</div>
                  )}
                  {(ov.pending_approval_items || []).map((a: any) => (
                    <div className="ov-item" key={a.id}>
                      <div>
                        <div className="oi-title">{a.title}</div>
                        <div className="oi-sub">
                          {titleCase(a.operation_type)} · {a.requested_by_name || "System"} ·{" "}
                          {fmtDate(a.created_at)}
                        </div>
                      </div>
                      <button className="btn btn-sm" onClick={() => ctx.navigate("/approvals")}>
                        Review
                      </button>
                    </div>
                  ))}
                </div>
              </div>
            )}
            {ov.open_incidents !== undefined && (
              <div className="card">
                <div className="card-head">
                  <h3>Incidents and services</h3>
                  <span className="link" onClick={() => ctx.navigate("/engineering")}>
                    Open engineering
                  </span>
                </div>
                <div className="ov-list">
                  {(ov.incident_items || []).length === 0 && (
                    <div className="empty">No open incidents.</div>
                  )}
                  {(ov.incident_items || []).map((i: any) => (
                    <div className="ov-item" key={i.id}>
                      <div>
                        <div className="oi-title">
                          {i.number} — {i.title}
                        </div>
                        <div className="oi-sub">{fmtDate(i.created_at)}</div>
                      </div>
                      <div className="pill-row">
                        <Badge>{i.severity}</Badge>
                        <Badge>{i.status}</Badge>
                      </div>
                    </div>
                  ))}
                  {(ov.services || []).map((s: any) => (
                    <div className="ov-item" key={s.id}>
                      <div>
                        <div className="oi-title">{s.name}</div>
                        <div className="oi-sub">
                          {s.last_checked_at
                            ? "Checked " + fmtDate(s.last_checked_at)
                            : "Never checked"}
                        </div>
                      </div>
                      <Badge>{s.status}</Badge>
                    </div>
                  ))}
                </div>
              </div>
            )}
            {ov.at_risk_organizations !== undefined && (
              <div className="card">
                <div className="card-head">
                  <h3>Organizations needing attention</h3>
                  <span className="link" onClick={() => ctx.navigate("/success")}>
                    Customer success
                  </span>
                </div>
                <div className="ov-list">
                  {(ov.at_risk_organizations || []).length === 0 && (
                    <div className="empty">No at-risk organizations.</div>
                  )}
                  {(ov.at_risk_organizations || []).map((o: any) => (
                    <div
                      className="ov-item"
                      key={o.id}
                      style={{ cursor: "pointer" }}
                      onClick={() => ctx.navigate(`/customers?org=${o.id}`)}
                    >
                      <div>
                        <div className="oi-title">{o.name}</div>
                        <div className="oi-sub">
                          {o.plan_name || "No plan"}
                          {o.subscription_status ? " · " + titleCase(o.subscription_status) : ""}
                        </div>
                      </div>
                      <Badge>{o.health}</Badge>
                    </div>
                  ))}
                </div>
              </div>
            )}
            {ov.failed_payment_items !== undefined && (
              <div className="card">
                <div className="card-head">
                  <h3>Billing attention</h3>
                  <span className="link" onClick={() => ctx.navigate("/billing?tab=payments")}>
                    Open billing
                  </span>
                </div>
                <div className="ov-list">
                  {(ov.failed_payment_items || []).length === 0 &&
                    (ov.overdue_invoices || []).length === 0 && (
                      <div className="empty">No failed payments or overdue invoices.</div>
                    )}
                  {(ov.failed_payment_items || []).map((p: any) => (
                    <div className="ov-item" key={p.id}>
                      <div>
                        <div className="oi-title">
                          {p.organization_name} — {fmtMoney(p.amount_cents)}
                        </div>
                        <div className="oi-sub">
                          Failed payment {p.reference}: {p.failure_reason || "No reason recorded"}
                        </div>
                      </div>
                      <Badge>failed</Badge>
                    </div>
                  ))}
                  {(ov.overdue_invoices || []).map((i: any) => (
                    <div className="ov-item" key={i.id}>
                      <div>
                        <div className="oi-title">
                          {i.organization_name} — {i.number}
                        </div>
                        <div className="oi-sub">
                          Due {fmtDateShort(i.due_date)} · balance{" "}
                          {fmtMoney(Number(i.total_cents) - Number(i.amount_paid_cents))}
                        </div>
                      </div>
                      <Badge>overdue</Badge>
                    </div>
                  ))}
                </div>
              </div>
            )}
            {ov.overdue_task_items !== undefined && (
              <div className="card">
                <div className="card-head">
                  <h3>Overdue internal tasks</h3>
                  <span className="link" onClick={() => ctx.navigate("/work")}>
                    Open work
                  </span>
                </div>
                <div className="ov-list">
                  {(ov.overdue_task_items || []).length === 0 && (
                    <div className="empty">No overdue tasks.</div>
                  )}
                  {(ov.overdue_task_items || []).map((t: any) => (
                    <div className="ov-item" key={t.id}>
                      <div>
                        <div className="oi-title">{t.title}</div>
                        <div className="oi-sub">
                          {t.assignee_name || "Unassigned"} · due {fmtDateShort(t.due_date)}
                        </div>
                      </div>
                      <div className="pill-row">
                        <Badge>{t.priority}</Badge>
                        <Badge>{t.status}</Badge>
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            )}
            {ov.recent_activity !== undefined && (
              <div className="card">
                <div className="card-head">
                  <h3>Recent audited activity</h3>
                  <span className="link" onClick={() => ctx.navigate("/access?tab=audit")}>
                    Audit log
                  </span>
                </div>
                <div className="ov-list">
                  {(ov.recent_activity || []).map((a: any) => (
                    <div className="ov-item" key={a.id}>
                      <div>
                        <div className="oi-title">
                          {a.actor_name || a.actor_email || "System"} ·{" "}
                          <span className="mono">{a.action}</span>
                        </div>
                        <div className="oi-sub">
                          {a.resource_type} {a.resource_id || ""}
                        </div>
                      </div>
                      <span className="muted small nowrap">{fmtDate(a.created_at)}</span>
                    </div>
                  ))}
                </div>
              </div>
            )}
          </div>
          <div className="notice">
            Quick actions:{" "}
            <span className="link" onClick={() => ctx.navigate("/assistant")}>
              Run an operations playbook
            </span>{" "}
            ·{" "}
            <span className="link" onClick={() => ctx.navigate("/analytics")}>
              Open analytics
            </span>{" "}
            ·{" "}
            <span className="link" onClick={() => ctx.navigate("/customers")}>
              Review organizations
            </span>{" "}
            ·{" "}
            <span className="link" onClick={() => ctx.navigate("/support")}>
              Support tickets
            </span>
          </div>
        </div>
      )}
    </>
  );
}

/* -------------------------------------------------------------------- Staff */
function StaffDirectory({ ctx }: { ctx: AppCtx }) {
  const [q, setQ] = useState("");
  const [status, setStatus] = useState("");
  const [role, setRole] = useState("");
  const [options, setOptions] = useState<Record<string, { id: string; label: string }[]>>({});
  const { data, loading, error, reload } = useAsync<any>(() => {
    const p = new URLSearchParams();
    if (q.trim()) p.set("q", q.trim());
    if (status) p.set("status", status);
    if (role) p.set("role_key", role);
    return api(`/admin/staff?${p.toString()}`);
  }, [q, status, role, ctx.refreshKey]);
  const [modal, setModal] = useState<"new" | "edit" | "role" | "password" | null>(null);
  const [target, setTarget] = useState<any>(null);
  const [form, setForm] = useState<any>({});
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const canManage = !!ctx.meta.permissions["staff.manage"];
  const canRoles = !!ctx.meta.permissions["staff.roles.manage"];
  const items = data?.items || [];

  useEffect(() => {
    Promise.all([
      api("/admin/options/departments"),
      api("/admin/options/teams"),
      api("/admin/options/staff"),
    ])
      .then(([d, t, s]) => {
        setOptions({ departments: d, teams: t, staff: s });
      })
      .catch(() => {});
  }, [ctx.refreshKey]);

  const openNew = () => {
    setForm({
      email: "",
      name: "",
      password: "",
      role_key: "general_staff",
      department_id: "",
      team_id: "",
      title: "",
      employment_type: "full_time",
      phone: "",
      location: "",
      start_date: "",
      manager_id: "",
    });
    setErr("");
    setTarget(null);
    setModal("new");
  };
  const openEdit = (s: any) => {
    setForm({
      email: s.email,
      name: s.name,
      title: s.title,
      employment_type: s.employment_type,
      phone: s.phone,
      location: s.location,
      department_id: s.department_id || "",
      team_id: s.team_id || "",
      manager_id: s.manager_id || "",
      start_date: s.start_date || "",
      end_date: s.end_date || "",
    });
    setErr("");
    setTarget(s);
    setModal("edit");
  };
  const openRole = (s: any) => {
    setForm({ role_key: s.role_key, reason: "" });
    setErr("");
    setTarget(s);
    setModal("role");
  };
  const openPassword = (s: any) => {
    setForm({ password: "" });
    setErr("");
    setTarget(s);
    setModal("password");
  };

  const save = async () => {
    setErr("");
    setBusy(true);
    try {
      if (modal === "new") {
        await api("/admin/staff", {
          method: "POST",
          body: { ...form, role_key: form.role_key || "general_staff" },
        });
        ctx.toast("Staff account created", "ok");
      } else if (modal === "edit") {
        const body: Record<string, any> = {};
        for (const k of [
          "email",
          "name",
          "title",
          "employment_type",
          "phone",
          "location",
          "start_date",
          "end_date",
        ])
          body[k] = form[k] || null;
        for (const k of ["department_id", "team_id", "manager_id"]) body[k] = form[k] || null;
        await api(`/admin/staff/${target.id}`, { method: "PATCH", body });
        ctx.toast("Staff account updated", "ok");
      } else if (modal === "role") {
        await api(`/admin/staff/${target.id}/role`, { method: "POST", body: form });
        ctx.toast("Role updated", "ok");
      } else if (modal === "password") {
        await api(`/admin/staff/${target.id}/password`, { method: "POST", body: form });
        ctx.toast("Password reset and sessions revoked", "ok");
      }
      setModal(null);
      await reload();
      await ctx.refreshMeta();
    } catch (e: any) {
      setErr(e.message || "Could not save");
    } finally {
      setBusy(false);
    }
  };
  const changeStaffStatus = async (s: any, next: string) => {
    const ok = await ctx.confirm(
      `Change status to ${next}?`,
      `Change ${s.name}'s account status to ${next}. Sessions are revoked when the account is not active.`,
      "Change status",
    );
    if (!ok) return;
    try {
      await api(`/admin/staff/${s.id}/status`, {
        method: "POST",
        body: { status: next, reason: "Changed from staff directory" },
      });
      ctx.toast("Status updated", "ok");
      reload();
    } catch (e: any) {
      ctx.toast(e.message || "Could not change status", "bad");
    }
  };

  return (
    <div className="stack">
      <div className="card">
        <div className="toolbar">
          <div className="search-input">
            <input
              placeholder="Search staff by name, email or title…"
              value={q}
              onChange={(e) => setQ(e.target.value)}
            />
          </div>
          <select
            className="filter-select"
            value={status}
            onChange={(e) => setStatus(e.target.value)}
          >
            <option value="">All statuses</option>
            {["active", "suspended", "disabled", "invited"].map((x) => (
              <option key={x} value={x}>
                {titleCase(x)}
              </option>
            ))}
          </select>
          <select className="filter-select" value={role} onChange={(e) => setRole(e.target.value)}>
            <option value="">All roles</option>
            {ctx.meta.roles.map((r) => (
              <option key={r.key} value={r.key}>
                {r.name}
              </option>
            ))}
          </select>
          <div className="spacer" />
          {canManage && (
            <button className="btn btn-primary btn-sm" onClick={openNew}>
              + Add staff
            </button>
          )}
        </div>
        {error && (
          <div style={{ padding: 14 }}>
            <ErrorBox message={error} onRetry={reload} />
          </div>
        )}
        <div className="table-wrap">
          <table className="data">
            <thead>
              <tr>
                <th>Staff member</th>
                <th>Role</th>
                <th>Department / team</th>
                <th>Status</th>
                <th>MFA</th>
                <th>Sessions</th>
                <th>Last login</th>
                <th style={{ textAlign: "right" }}>Actions</th>
              </tr>
            </thead>
            <tbody>
              {loading && items.length === 0 ? (
                <tr>
                  <td colSpan={8}>
                    <div className="empty">Loading…</div>
                  </td>
                </tr>
              ) : items.length === 0 ? (
                <tr>
                  <td colSpan={8}>
                    <div className="empty">No staff found.</div>
                  </td>
                </tr>
              ) : (
                items.map((s: any) => (
                  <tr key={s.id}>
                    <td>
                      <div className="cell-main">{s.name}</div>
                      <div className="cell-sub">
                        {s.email}
                        {s.title ? " · " + s.title : ""}
                      </div>
                    </td>
                    <td>
                      <Badge tone={s.role_key === "owner" ? "purple" : "info"}>
                        {s.role_name || s.role_key}
                      </Badge>
                      <div className="cell-sub mono">{s.role_key}</div>
                    </td>
                    <td>
                      {s.department_name || "—"}
                      <div className="cell-sub">{s.team_name || ""}</div>
                    </td>
                    <td>
                      <Badge>{s.status}</Badge>
                    </td>
                    <td>{s.mfa_enabled ? <Badge tone="ok">enabled</Badge> : <Badge>off</Badge>}</td>
                    <td>{s.active_sessions}</td>
                    <td className="small">
                      {s.last_login_at ? fmtDate(s.last_login_at) : "Never"}
                    </td>
                    <td onClick={(e) => e.stopPropagation()}>
                      <div className="action-row">
                        {canManage && (
                          <button className="btn btn-sm" onClick={() => openEdit(s)}>
                            Edit
                          </button>
                        )}
                        {canRoles && (
                          <button className="btn btn-sm" onClick={() => openRole(s)}>
                            Role
                          </button>
                        )}
                        {canRoles && s.status === "active" && s.id !== ctx.meta.staff.id && (
                          <button
                            className="btn btn-sm btn-danger"
                            onClick={() => changeStaffStatus(s, "suspended")}
                          >
                            Suspend
                          </button>
                        )}
                        {canRoles && s.status !== "active" && (
                          <button
                            className="btn btn-sm"
                            onClick={() => changeStaffStatus(s, "active")}
                          >
                            Restore
                          </button>
                        )}
                        {canRoles && (
                          <button className="btn btn-sm" onClick={() => openPassword(s)}>
                            Reset password
                          </button>
                        )}
                      </div>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
        <div className="pager">
          <span>{items.length} staff</span>
        </div>
      </div>

      {modal && (
        <Modal
          title={
            modal === "new"
              ? "Add staff account"
              : modal === "edit"
                ? `Edit ${target?.name}`
                : modal === "role"
                  ? `Change role: ${target?.name}`
                  : `Reset password: ${target?.name}`
          }
          onClose={() => setModal(null)}
          size={modal === "new" || modal === "edit" ? "wide" : undefined}
          footer={
            <>
              <button className="btn" onClick={() => setModal(null)}>
                Cancel
              </button>
              <button className="btn btn-primary" disabled={busy} onClick={save}>
                {busy ? "Saving…" : "Save"}
              </button>
            </>
          }
        >
          {err && <div className="form-error">{err}</div>}
          {modal === "new" || modal === "edit" ? (
            <div className="form-grid">
              <div className="field">
                <label>
                  Full name<span className="req">*</span>
                </label>
                <input
                  value={form.name || ""}
                  onChange={(e) => setForm({ ...form, name: e.target.value })}
                />
              </div>
              <div className="field">
                <label>
                  Email<span className="req">*</span>
                </label>
                <input
                  type="email"
                  value={form.email || ""}
                  onChange={(e) => setForm({ ...form, email: e.target.value })}
                />
              </div>
              {modal === "new" && (
                <div className="field">
                  <label>
                    Initial password (min 12 chars)<span className="req">*</span>
                  </label>
                  <input
                    type="password"
                    value={form.password || ""}
                    onChange={(e) => setForm({ ...form, password: e.target.value })}
                    autoComplete="new-password"
                  />
                </div>
              )}
              {modal === "new" && (
                <div className="field">
                  <label>Role</label>
                  <select
                    value={form.role_key || "general_staff"}
                    onChange={(e) => setForm({ ...form, role_key: e.target.value })}
                  >
                    {ctx.meta.roles.map((r) => (
                      <option key={r.key} value={r.key}>
                        {r.name} ({r.key})
                      </option>
                    ))}
                  </select>
                </div>
              )}
              <div className="field">
                <label>Title</label>
                <input
                  value={form.title || ""}
                  onChange={(e) => setForm({ ...form, title: e.target.value })}
                />
              </div>
              <div className="field">
                <label>Employment type</label>
                <select
                  value={form.employment_type || "full_time"}
                  onChange={(e) => setForm({ ...form, employment_type: e.target.value })}
                >
                  {["full_time", "part_time", "contract", "intern", "advisor"].map((x) => (
                    <option key={x} value={x}>
                      {titleCase(x.replace("_", " "))}
                    </option>
                  ))}
                </select>
              </div>
              <div className="field">
                <label>Department</label>
                <select
                  value={form.department_id || ""}
                  onChange={(e) => setForm({ ...form, department_id: e.target.value })}
                >
                  <option value="">—</option>
                  {(options.departments || []).map((o) => (
                    <option key={o.id} value={o.id}>
                      {o.label}
                    </option>
                  ))}
                </select>
              </div>
              <div className="field">
                <label>Team</label>
                <select
                  value={form.team_id || ""}
                  onChange={(e) => setForm({ ...form, team_id: e.target.value })}
                >
                  <option value="">—</option>
                  {(options.teams || []).map((o) => (
                    <option key={o.id} value={o.id}>
                      {o.label}
                    </option>
                  ))}
                </select>
              </div>
              <div className="field">
                <label>Manager</label>
                <select
                  value={form.manager_id || ""}
                  onChange={(e) => setForm({ ...form, manager_id: e.target.value })}
                >
                  <option value="">—</option>
                  {(options.staff || []).map((o) => (
                    <option key={o.id} value={o.id}>
                      {o.label}
                    </option>
                  ))}
                </select>
              </div>
              <div className="field">
                <label>Phone</label>
                <input
                  value={form.phone || ""}
                  onChange={(e) => setForm({ ...form, phone: e.target.value })}
                />
              </div>
              <div className="field">
                <label>Location</label>
                <input
                  value={form.location || ""}
                  onChange={(e) => setForm({ ...form, location: e.target.value })}
                />
              </div>
              <div className="field">
                <label>Start date</label>
                <input
                  type="date"
                  value={form.start_date || ""}
                  onChange={(e) => setForm({ ...form, start_date: e.target.value })}
                />
              </div>
              {modal === "edit" && (
                <div className="field">
                  <label>End date</label>
                  <input
                    type="date"
                    value={form.end_date || ""}
                    onChange={(e) => setForm({ ...form, end_date: e.target.value })}
                  />
                </div>
              )}
            </div>
          ) : modal === "role" ? (
            <div className="stack">
              <div className="notice">
                Separation of duties: you cannot change your own role, and the last active owner
                cannot be demoted.
              </div>
              <div className="field">
                <label>New role</label>
                <select
                  value={form.role_key || ""}
                  onChange={(e) => setForm({ ...form, role_key: e.target.value })}
                >
                  {ctx.meta.roles.map((r) => (
                    <option key={r.key} value={r.key}>
                      {r.name} ({r.key})
                    </option>
                  ))}
                </select>
              </div>
              <div className="field">
                <label>Reason</label>
                <textarea
                  value={form.reason || ""}
                  onChange={(e) => setForm({ ...form, reason: e.target.value })}
                />
              </div>
            </div>
          ) : (
            <div className="stack">
              <div className="notice">
                Resetting the password signs the staff member out of all sessions.
              </div>
              <div className="field">
                <label>
                  New password (min 12 chars)<span className="req">*</span>
                </label>
                <input
                  type="password"
                  value={form.password || ""}
                  onChange={(e) => setForm({ ...form, password: e.target.value })}
                  autoComplete="new-password"
                />
              </div>
            </div>
          )}
        </Modal>
      )}
    </div>
  );
}

export function StaffPage({ ctx }: { ctx: AppCtx }) {
  const initial = ctx.params.get("tab") || "staff";
  const [active, setActive] = useState(initial);
  useEffect(() => {
    const p = ctx.params.get("tab");
    if (p) setActive(p); // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [ctx.path]);
  const tabs = [
    { id: "staff", label: "Staff" },
    { id: "departments", label: "Departments", resource: "departments" },
    { id: "teams", label: "Teams", resource: "teams" },
    { id: "positions", label: "Positions", resource: "positions" },
    { id: "leave", label: "Leave requests", resource: "leave_requests" },
    { id: "attendance", label: "Attendance", resource: "attendance_records" },
    { id: "policies", label: "Policies", resource: "policies" },
    { id: "compensation", label: "Compensation", resource: "compensation" },
    { id: "documents", label: "Staff documents", resource: "staff_documents" },
  ];
  const tab = tabs.find((t) => t.id === active) || tabs[0];
  const change = (id: string) => {
    setActive(id);
    ctx.setParams({ tab: id === "staff" ? null : id });
  };
  const leaveActions = (row: any, reload: () => void) => {
    if (row.status !== "pending" || !ctx.meta.permissions["hr.manage"]) return null;
    const decide = async (status: string) => {
      const ok = await ctx.confirm(
        `${status === "approved" ? "Approve" : "Reject"} leave?`,
        "Record the decision for this leave request.",
        status === "approved" ? "Approve" : "Reject",
      );
      if (!ok) return;
      try {
        await api(`/admin/resources/leave_requests/${row.id}`, {
          method: "PATCH",
          body: { status },
        });
        ctx.toast("Leave request updated", "ok");
        reload();
      } catch (e: any) {
        ctx.toast(e.message, "bad");
      }
    };
    return (
      <>
        <button className="btn btn-sm" onClick={() => decide("approved")}>
          Approve
        </button>
        <button className="btn btn-sm btn-danger" onClick={() => decide("rejected")}>
          Reject
        </button>
      </>
    );
  };
  return (
    <>
      <PageHeader
        title="People and staff"
        subtitle="Internal staff accounts, structure, HR records, policies and compensation."
      />
      <Tabs
        tabs={tabs.map((t) => ({ id: t.id, label: t.label }))}
        active={active}
        onChange={change}
      />
      {tab.id === "staff" ? (
        <StaffDirectory ctx={ctx} />
      ) : tab.resource ? (
        <ResourceTable
          key={tab.resource}
          name={tab.resource}
          ctx={ctx}
          rowActions={tab.resource === "leave_requests" ? leaveActions : undefined}
        />
      ) : null}
    </>
  );
}

/* --------------------------------------------------------------------- Work */
export function WorkPage({ ctx }: { ctx: AppCtx }) {
  return (
    <ResourceWorkspace
      ctx={ctx}
      headerTitle="Internal work"
      headerSubtitle="Projects, tasks, assignments, deadlines and internal collaboration."
      tabs={[
        { id: "tasks", label: "Tasks", resource: "tasks" },
        { id: "projects", label: "Projects", resource: "projects" },
        { id: "comments", label: "Task comments", resource: "task_comments" },
      ]}
    />
  );
}

/* ------------------------------------------------------------------- Access */
function RolesPanel({ ctx }: { ctx: AppCtx }) {
  const { data, loading, error, reload } = useAsync<any>(
    () => api("/admin/access/roles"),
    [ctx.refreshKey],
  );
  const [editing, setEditing] = useState<any | null>(null);
  const [creating, setCreating] = useState(false);
  const [form, setForm] = useState<any>({});
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const [filter, setFilter] = useState("");
  const canManage = !!ctx.meta.permissions["roles.manage"];
  const groups = useMemo(() => {
    const map = new Map<string, typeof ctx.meta.catalog>();
    ctx.meta.catalog.forEach((p) => {
      if (!map.has(p.group)) map.set(p.group, []);
      map.get(p.group)!.push(p);
    });
    return Array.from(map.entries()).filter(
      ([g]) => !filter || g.toLowerCase().includes(filter.toLowerCase()),
    );
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [ctx.meta.catalog, filter]);
  const open = (r: any | null) => {
    if (r) {
      setForm({
        key: r.key,
        name: r.name,
        description: r.description,
        parent_key: r.parent_key || "",
        rank: r.rank,
        permissions: [...(r.permissions || [])],
      });
      setEditing(r);
      setCreating(false);
    } else {
      setForm({ key: "", name: "", description: "", parent_key: "", rank: 20, permissions: [] });
      setEditing(null);
      setCreating(true);
    }
    setErr("");
  };
  const toggle = (perm: string) => {
    setForm((p: any) => ({
      ...p,
      permissions: p.permissions.includes(perm)
        ? p.permissions.filter((x: string) => x !== perm)
        : [...p.permissions, perm],
    }));
  };
  const save = async () => {
    setErr("");
    setBusy(true);
    try {
      if (creating)
        await api("/admin/access/roles", {
          method: "POST",
          body: {
            key: form.key,
            name: form.name,
            description: form.description,
            parent_key: form.parent_key,
            rank: Number(form.rank),
            permissions: form.permissions,
          },
        });
      else
        await api(`/admin/access/roles/${encodeURIComponent(editing.key)}`, {
          method: "PATCH",
          body: {
            name: form.name,
            description: form.description,
            parent_key: form.parent_key,
            rank: Number(form.rank),
            permissions: form.permissions,
          },
        });
      ctx.toast("Role saved", "ok");
      setEditing(null);
      setCreating(false);
      await reload();
      await ctx.refreshMeta();
    } catch (e: any) {
      setErr(e.message || "Could not save role");
    } finally {
      setBusy(false);
    }
  };
  const remove = async (r: any) => {
    const ok = await ctx.confirm(
      "Delete custom role?",
      `Delete role ${r.name}? System roles cannot be deleted.`,
      "Delete role",
    );
    if (!ok) return;
    try {
      await api(`/admin/access/roles/${encodeURIComponent(r.key)}`, { method: "DELETE" });
      ctx.toast("Role deleted", "ok");
      reload();
      await ctx.refreshMeta();
    } catch (e: any) {
      ctx.toast(e.message, "bad");
    }
  };
  if (error) return <ErrorBox message={error} onRetry={reload} />;
  if (loading && !data) return <Loading />;
  return (
    <div className="stack">
      <div className="row">
        <div className="notice" style={{ flex: 1 }}>
          Permissions come from the role, inherited parent roles, and temporary grants. The owner
          role always has all permissions. Runtime edits are audited.
        </div>
        {canManage && (
          <button className="btn btn-primary btn-sm" onClick={() => open(null)}>
            + New custom role
          </button>
        )}
      </div>
      <div className="grid grid-3">
        {(data?.items || []).map((r: any) => (
          <div className="card card-pad" key={r.key}>
            <div
              className="row"
              style={{ justifyContent: "space-between", alignItems: "flex-start" }}
            >
              <div>
                <div style={{ fontWeight: 700 }}>{r.name}</div>
                <div className="mono muted">
                  {r.key}
                  {r.parent_key ? " · inherits " + r.parent_key : ""}
                </div>
              </div>
              <div className="pill-row">
                {r.is_system ? <Badge>system</Badge> : <Badge tone="purple">custom</Badge>}
                <Badge>rank {r.rank}</Badge>
              </div>
            </div>
            <p className="small muted" style={{ marginTop: 7, minHeight: 36 }}>
              {r.description || "No description."}
            </p>
            <div className="row small muted" style={{ marginTop: 8 }}>
              <span>{r.staff_count} staff</span>
              <span>·</span>
              <span>{(r.permissions || []).length} direct permissions</span>
            </div>
            <div className="pill-row" style={{ marginTop: 9 }}>
              {(r.permissions || []).slice(0, 8).map((p: string) => (
                <span className="badge" key={p}>
                  {p}
                </span>
              ))}
              {(r.permissions || []).length > 8 && (
                <span className="badge">+{r.permissions.length - 8}</span>
              )}
            </div>
            {canManage && (
              <div className="action-row" style={{ marginTop: 12 }}>
                <button className="btn btn-sm" onClick={() => open(r)}>
                  Edit role
                </button>
                {!r.is_system && (
                  <button className="btn btn-sm btn-danger" onClick={() => remove(r)}>
                    Delete
                  </button>
                )}
              </div>
            )}
          </div>
        ))}
      </div>
      {(editing || creating) && (
        <Modal
          title={creating ? "New custom role" : `Edit role: ${editing.name}`}
          subtitle="Choose direct permissions. Child roles inherit these permissions."
          size="wide"
          onClose={() => {
            setEditing(null);
            setCreating(false);
          }}
          footer={
            <>
              <button
                className="btn"
                onClick={() => {
                  setEditing(null);
                  setCreating(false);
                }}
              >
                Cancel
              </button>
              <button className="btn btn-primary" disabled={busy} onClick={save}>
                {busy ? "Saving…" : "Save role"}
              </button>
            </>
          }
        >
          {err && <div className="form-error">{err}</div>}
          <div className="form-grid" style={{ marginBottom: 12 }}>
            <div className="field">
              <label>
                Key<span className="req">*</span>
              </label>
              <input
                value={form.key || ""}
                disabled={!creating}
                onChange={(e) => setForm({ ...form, key: e.target.value })}
                placeholder="e.g. support_lead"
              />
            </div>
            <div className="field">
              <label>
                Name<span className="req">*</span>
              </label>
              <input
                value={form.name || ""}
                onChange={(e) => setForm({ ...form, name: e.target.value })}
              />
            </div>
            <div className="field">
              <label>Inherits from</label>
              <select
                value={form.parent_key || ""}
                onChange={(e) => setForm({ ...form, parent_key: e.target.value })}
              >
                <option value="">No parent role</option>
                {ctx.meta.roles
                  .filter((r) => r.key !== form.key)
                  .map((r) => (
                    <option key={r.key} value={r.key}>
                      {r.name} ({r.key})
                    </option>
                  ))}
              </select>
            </div>
            <div className="field">
              <label>Rank</label>
              <input
                type="number"
                min={1}
                max={100}
                value={form.rank || 20}
                onChange={(e) => setForm({ ...form, rank: e.target.value })}
              />
            </div>
            <div className="field full">
              <label>Description</label>
              <input
                value={form.description || ""}
                onChange={(e) => setForm({ ...form, description: e.target.value })}
              />
            </div>
          </div>
          <div className="row" style={{ marginBottom: 8 }}>
            <strong className="small">Permissions</strong>
            <span className="muted small">{(form.permissions || []).length} selected</span>
            <div className="search-input" style={{ marginLeft: "auto", maxWidth: 240 }}>
              <input
                placeholder="Filter permission groups…"
                value={filter}
                onChange={(e) => setFilter(e.target.value)}
              />
            </div>
          </div>
          {editing?.key === "owner" && (
            <div className="notice warn" style={{ marginBottom: 8 }}>
              The owner role always has all permissions. Its permission list cannot be reduced.
            </div>
          )}
          <div className="perm-grid">
            {groups.map(([group, perms]) => (
              <React.Fragment key={group}>
                <div className="perm-group-label">{group}</div>
                {perms.map((p) => (
                  <label className="perm-check" key={p.key}>
                    <input
                      type="checkbox"
                      checked={(form.permissions || []).includes(p.key)}
                      disabled={editing?.key === "owner"}
                      onChange={() => toggle(p.key)}
                    />
                    <span>
                      <strong>{p.label}</strong>
                      <br />
                      <span className="mono muted">{p.key}</span>
                    </span>
                  </label>
                ))}
              </React.Fragment>
            ))}
          </div>
        </Modal>
      )}
    </div>
  );
}

function SessionsPanel({ ctx }: { ctx: AppCtx }) {
  if (!ctx.meta.permissions["security.read"]) return <Locked perm="security.read" />;
  return <SessionsPanelInner ctx={ctx} />;
}
function SessionsPanelInner({ ctx }: { ctx: AppCtx }) {
  const { data, loading, error, reload } = useAsync<any>(
    () => api("/admin/access/sessions?active=1"),
    [ctx.refreshKey],
  );
  const canRevoke = !!ctx.meta.permissions["security.manage"];
  const revoke = async (s: any) => {
    const ok = await ctx.confirm(
      "Revoke session?",
      `Sign out ${s.staff_name} from ${s.ip || "unknown IP"}?`,
      "Revoke session",
    );
    if (!ok) return;
    try {
      await api(`/admin/access/sessions/${s.id}/revoke`, { method: "POST" });
      ctx.toast("Session revoked", "ok");
      reload();
    } catch (e: any) {
      ctx.toast(e.message, "bad");
    }
  };
  return (
    <div className="card">
      {error && (
        <div style={{ padding: 14 }}>
          <ErrorBox message={error} onRetry={reload} />
        </div>
      )}
      <div className="table-wrap">
        <table className="data">
          <thead>
            <tr>
              <th>Staff</th>
              <th>IP / device</th>
              <th>MFA</th>
              <th>Last seen</th>
              <th>Expires</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            {loading && !data ? (
              <tr>
                <td colSpan={6}>
                  <div className="empty">Loading…</div>
                </td>
              </tr>
            ) : (data?.items || []).length === 0 ? (
              <tr>
                <td colSpan={6}>
                  <div className="empty">No active staff sessions.</div>
                </td>
              </tr>
            ) : (
              (data?.items || []).map((s: any) => (
                <tr key={s.id}>
                  <td>
                    <div className="cell-main">{s.staff_name}</div>
                    <div className="cell-sub">
                      {s.staff_email} · {s.role_key}
                    </div>
                  </td>
                  <td className="small">
                    {s.ip}
                    <div className="cell-sub cell-clip" title={s.user_agent}>
                      {s.user_agent || "—"}
                    </div>
                  </td>
                  <td>
                    {s.mfa_verified ? <Badge tone="ok">verified</Badge> : <Badge>password</Badge>}
                  </td>
                  <td className="small">{fmtDate(s.last_seen_at)}</td>
                  <td className="small">{fmtDate(s.expires_at)}</td>
                  <td>
                    {canRevoke && (
                      <button className="btn btn-sm btn-danger" onClick={() => revoke(s)}>
                        Revoke
                      </button>
                    )}
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}

function SecurityEventsPanel({ ctx }: { ctx: AppCtx }) {
  if (!ctx.meta.permissions["security.read"]) return <Locked perm="security.read" />;
  return <SecurityEventsPanelInner ctx={ctx} />;
}
function SecurityEventsPanelInner({ ctx }: { ctx: AppCtx }) {
  const [q, setQ] = useState("");
  const [sev, setSev] = useState("");
  const { data, loading, error, reload } = useAsync<any>(() => {
    const p = new URLSearchParams();
    if (q) p.set("q", q);
    if (sev) p.set("severity", sev);
    return api(`/admin/security/events?${p}`);
  }, [q, sev, ctx.refreshKey]);
  return (
    <div className="card">
      <div className="toolbar">
        <div className="search-input">
          <input
            placeholder="Search event, email or detail…"
            value={q}
            onChange={(e) => setQ(e.target.value)}
          />
        </div>
        <select className="filter-select" value={sev} onChange={(e) => setSev(e.target.value)}>
          <option value="">All severities</option>
          {["low", "medium", "high", "critical"].map((x) => (
            <option key={x} value={x}>
              {titleCase(x)}
            </option>
          ))}
        </select>
        <div className="spacer" />
        <button className="btn btn-sm" onClick={reload}>
          Refresh
        </button>
      </div>
      {error && (
        <div style={{ padding: 14 }}>
          <ErrorBox message={error} onRetry={reload} />
        </div>
      )}
      <div className="table-wrap">
        <table className="data">
          <thead>
            <tr>
              <th>Time</th>
              <th>Event</th>
              <th>Severity</th>
              <th>Actor</th>
              <th>Detail</th>
              <th>Resource</th>
            </tr>
          </thead>
          <tbody>
            {loading && !data ? (
              <tr>
                <td colSpan={6}>
                  <div className="empty">Loading…</div>
                </td>
              </tr>
            ) : (data?.items || []).length === 0 ? (
              <tr>
                <td colSpan={6}>
                  <div className="empty">No security events recorded.</div>
                </td>
              </tr>
            ) : (
              (data?.items || []).map((e: any) => (
                <tr key={e.id}>
                  <td className="small nowrap">{fmtDate(e.created_at)}</td>
                  <td className="mono">{e.kind}</td>
                  <td>
                    <Badge>{e.severity}</Badge>
                  </td>
                  <td>
                    {e.actor_email || "—"}
                    <div className="cell-sub">{e.ip}</div>
                  </td>
                  <td className="small">{e.detail}</td>
                  <td className="small">
                    {e.resource_type} {e.resource_id}
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}

function AuditPanel({ ctx }: { ctx: AppCtx }) {
  if (!ctx.meta.permissions["audit.read"]) return <Locked perm="audit.read" />;
  return <AuditPanelInner ctx={ctx} />;
}
function AuditPanelInner({ ctx }: { ctx: AppCtx }) {
  const [q, setQ] = useState("");
  const [outcome, setOutcome] = useState("");
  const { data, loading, error, reload } = useAsync<any>(() => {
    const p = new URLSearchParams();
    if (q) p.set("q", q);
    if (outcome) p.set("outcome", outcome);
    p.set("limit", "200");
    return api(`/admin/security/audit?${p}`);
  }, [q, outcome, ctx.refreshKey]);
  const [verifyResult, setVerifyResult] = useState<any>(null);
  const [verifying, setVerifying] = useState(false);
  const verify = async () => {
    setVerifying(true);
    try {
      const r = await api("/admin/security/audit/verify", { method: "POST" });
      setVerifyResult(r);
      ctx.toast(r.ok ? "Audit chain verified" : "Audit chain mismatch found", r.ok ? "ok" : "bad");
    } catch (e: any) {
      ctx.toast(e.message, "bad");
    } finally {
      setVerifying(false);
    }
  };
  return (
    <div className="stack">
      <div className="notice">
        Audit entries are append-only and hash-chained. Every row stores the actor, action,
        resource, outcome, time and context.
      </div>
      <div className="card">
        <div className="toolbar">
          <div className="search-input">
            <input
              placeholder="Search action, actor or resource…"
              value={q}
              onChange={(e) => setQ(e.target.value)}
            />
          </div>
          <select
            className="filter-select"
            value={outcome}
            onChange={(e) => setOutcome(e.target.value)}
          >
            <option value="">All outcomes</option>
            {["success", "failure", "pending", "failed"].map((x) => (
              <option key={x} value={x}>
                {titleCase(x)}
              </option>
            ))}
          </select>
          <div className="spacer" />
          {ctx.meta.permissions["audit.verify"] && (
            <button className="btn btn-sm" disabled={verifying} onClick={verify}>
              {verifying ? "Verifying…" : "Verify integrity"}
            </button>
          )}
        </div>
        {verifyResult && (
          <div style={{ padding: "10px 14px" }}>
            <div className={`notice ${verifyResult.ok ? "ok" : "bad"}`}>
              {verifyResult.ok
                ? `Chain valid. ${verifyResult.checked} entries checked.`
                : `Chain mismatch at entry ${verifyResult.first_mismatch_id} after ${verifyResult.checked} entries.`}
            </div>
          </div>
        )}
        {error && (
          <div style={{ padding: 14 }}>
            <ErrorBox message={error} onRetry={reload} />
          </div>
        )}
        <div className="table-wrap">
          <table className="data">
            <thead>
              <tr>
                <th>#</th>
                <th>Time</th>
                <th>Actor</th>
                <th>Action</th>
                <th>Resource</th>
                <th>Outcome</th>
                <th>Context</th>
                <th>Hash</th>
              </tr>
            </thead>
            <tbody>
              {loading && !data ? (
                <tr>
                  <td colSpan={8}>
                    <div className="empty">Loading…</div>
                  </td>
                </tr>
              ) : (data?.items || []).length === 0 ? (
                <tr>
                  <td colSpan={8}>
                    <div className="empty">No audit entries matched.</div>
                  </td>
                </tr>
              ) : (
                (data?.items || []).map((e: any) => (
                  <tr key={e.id}>
                    <td className="small muted">{e.id}</td>
                    <td className="small nowrap">{fmtDate(e.created_at)}</td>
                    <td>
                      {e.actor_name || "System"}
                      <div className="cell-sub">{e.actor_email}</div>
                    </td>
                    <td className="mono">{e.action}</td>
                    <td className="small">
                      {e.resource_type}
                      <div className="cell-sub mono">{e.resource_id}</div>
                    </td>
                    <td>
                      <Badge>{e.outcome}</Badge>
                    </td>
                    <td>
                      <span className="mono cell-clip" title={JSON.stringify(e.context)}>
                        {JSON.stringify(e.context)}
                      </span>
                    </td>
                    <td>
                      <span className="mono" title={e.entry_hash}>
                        {String(e.entry_hash || "").slice(0, 10)}…
                      </span>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}

function DataAccessPanel({ ctx }: { ctx: AppCtx }) {
  if (!ctx.meta.permissions["security.read"] && !ctx.meta.permissions["audit.read"])
    return <Locked perm="security.read" />;
  return <DataAccessPanelInner ctx={ctx} />;
}
function DataAccessPanelInner({ ctx }: { ctx: AppCtx }) {
  const { data, loading, error, reload } = useAsync<any>(
    () => api("/admin/security/data-access"),
    [ctx.refreshKey],
  );
  return (
    <div className="card">
      <div className="card-head">
        <h3>Data access log</h3>
        <span className="hint">Records sensitive customer and staff record views.</span>
      </div>
      {error && (
        <div style={{ padding: 14 }}>
          <ErrorBox message={error} onRetry={reload} />
        </div>
      )}
      <div className="table-wrap">
        <table className="data">
          <thead>
            <tr>
              <th>Time</th>
              <th>Staff</th>
              <th>Resource</th>
              <th>Action</th>
              <th>Reason</th>
            </tr>
          </thead>
          <tbody>
            {loading && !data ? (
              <tr>
                <td colSpan={5}>
                  <div className="empty">Loading…</div>
                </td>
              </tr>
            ) : (data?.items || []).length === 0 ? (
              <tr>
                <td colSpan={5}>
                  <div className="empty">No data access records yet.</div>
                </td>
              </tr>
            ) : (
              (data?.items || []).map((a: any) => (
                <tr key={a.id}>
                  <td className="small nowrap">{fmtDate(a.created_at)}</td>
                  <td>{a.staff_email || "—"}</td>
                  <td>
                    {a.resource_type}
                    <div className="cell-sub mono">{a.resource_id}</div>
                  </td>
                  <td>{a.action}</td>
                  <td className="small">{a.reason}</td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}

export function AccessPage({ ctx }: { ctx: AppCtx }) {
  const tabs = [
    { id: "roles", label: "Roles" },
    { id: "grants", label: "Temporary grants", resource: "access_grants" },
    { id: "sessions", label: "Sessions" },
    { id: "security", label: "Security events" },
    { id: "audit", label: "Audit log" },
    { id: "data-access", label: "Data access" },
    { id: "retention", label: "Retention", resource: "retention_policies" },
    { id: "compliance", label: "Compliance", resource: "compliance_records" },
    { id: "policies", label: "Approval policies", resource: "approval_policies" },
  ];
  const initial = ctx.params.get("tab");
  const [active, setActive] = useState(
    initial && tabs.some((t) => t.id === initial) ? initial : "roles",
  );
  const tab = tabs.find((t) => t.id === active) || tabs[0];
  const change = (id: string) => {
    setActive(id);
    ctx.setParams({ tab: id === "roles" ? null : id });
  };
  const grantActions = (row: any, reload: () => void) => {
    if (
      row.revoked_at ||
      new Date(row.expires_at).getTime() < Date.now() ||
      !ctx.meta.permissions["access.grants.manage"]
    )
      return null;
    return (
      <button
        className="btn btn-sm btn-danger"
        onClick={async () => {
          const ok = await ctx.confirm(
            "Revoke temporary access?",
            `Revoke ${row.permission} immediately.`,
            "Revoke",
          );
          if (!ok) return;
          try {
            await api(`/admin/access/grants/${row.id}/revoke`, { method: "POST" });
            ctx.toast("Grant revoked", "ok");
            reload();
          } catch (e: any) {
            ctx.toast(e.message, "bad");
          }
        }}
      >
        Revoke
      </button>
    );
  };
  return (
    <>
      <PageHeader
        title="Access and security"
        subtitle="Centralized staff identity, role-based access, temporary grants, sessions, audit and compliance."
      />
      <Tabs
        tabs={tabs.map((t) => ({ id: t.id, label: t.label }))}
        active={active}
        onChange={change}
      />
      {tab.id === "roles" ? (
        <RolesPanel ctx={ctx} />
      ) : tab.id === "sessions" ? (
        <SessionsPanel ctx={ctx} />
      ) : tab.id === "security" ? (
        <SecurityEventsPanel ctx={ctx} />
      ) : tab.id === "audit" ? (
        <AuditPanel ctx={ctx} />
      ) : tab.id === "data-access" ? (
        <DataAccessPanel ctx={ctx} />
      ) : tab.resource ? (
        <ResourceTable
          key={tab.resource}
          name={tab.resource}
          ctx={ctx}
          rowActions={tab.id === "grants" ? grantActions : undefined}
        />
      ) : null}
    </>
  );
}

/* ----------------------------------------------------------------- Customers */
const HEALTH = ["unknown", "healthy", "watch", "at_risk", "churn_risk"];
const ONBOARDING = ["signed_up", "kickoff", "setup", "importing", "active", "paused"];

function OrgDetailModal({
  ctx,
  orgId,
  onClose,
  onChanged,
}: {
  ctx: AppCtx;
  orgId: string;
  onClose: () => void;
  onChanged: () => void;
}) {
  const { data, loading, error, reload } = useAsync<any>(
    () => api(`/admin/customers/organizations/${orgId}`),
    [orgId],
  );
  const [editOpen, setEditOpen] = useState(false);
  const [statusAction, setStatusAction] = useState<"" | "suspend" | "reactivate" | "delete">("");
  const [reason, setReason] = useState("");
  const [form, setForm] = useState<any>({});
  const [note, setNote] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const [staffOptions, setStaffOptions] = useState<{ id: string; label: string }[]>([]);
  useEffect(() => {
    api("/admin/options/staff")
      .then(setStaffOptions)
      .catch(() => {});
  }, []);
  const canManage = !!ctx.meta.permissions["customers.manage"];
  const org = data?.organization;

  const startEdit = () => {
    setForm({
      name: org.name,
      country: org.country,
      currency: org.currency,
      timezone: org.timezone || "",
      health: org.health,
      onboarding_stage: org.onboarding_stage,
      success_manager_id: org.success_manager_id || "",
      billing_email: org.billing_email || "",
      primary_contact: org.primary_contact || "",
      internal_notes: org.internal_notes || "",
      location: org.location || "",
    });
    setErr("");
    setEditOpen(true);
  };
  const saveEdit = async () => {
    setErr("");
    setBusy(true);
    try {
      await api(`/admin/customers/organizations/${orgId}`, {
        method: "PATCH",
        body: { ...form, success_manager_id: form.success_manager_id || null },
      });
      ctx.toast("Organization updated", "ok");
      setEditOpen(false);
      await reload();
      onChanged();
    } catch (e: any) {
      setErr(e.message || "Could not save");
    } finally {
      setBusy(false);
    }
  };
  const runStatus = async () => {
    setErr("");
    setBusy(true);
    try {
      const r = await api(`/admin/customers/organizations/${orgId}/status`, {
        method: "POST",
        body: { action: statusAction, reason },
      });
      if (r.executed) ctx.toast("Organization updated", "ok");
      else ctx.toast("Approval request sent. A second approver must approve it.", "ok");
      setStatusAction("");
      setReason("");
      await reload();
      onChanged();
      ctx.reload();
    } catch (e: any) {
      setErr(e.message || "Could not run action");
    } finally {
      setBusy(false);
    }
  };
  const addNote = async () => {
    if (!note.trim()) return;
    try {
      await api("/admin/resources/org_notes", {
        method: "POST",
        body: { tenant_id: orgId, kind: "note", body: note.trim() },
      });
      setNote("");
      ctx.toast("Note added", "ok");
      reload();
    } catch (e: any) {
      ctx.toast(e.message, "bad");
    }
  };

  return (
    <Modal
      title={org ? org.name : "Organization"}
      subtitle={org ? `${org.slug} · ${org.id}` : ""}
      size="xwide"
      onClose={onClose}
    >
      {error && <ErrorBox message={error} onRetry={reload} />}
      {loading && !data && <Loading />}
      {org && (
        <div className="stack">
          <div className="detail-top">
            <div className="pill-row">
              <Badge>{org.status}</Badge>
              <Badge>{org.health}</Badge>
              <Badge tone="info">{org.onboarding_stage}</Badge>
              {org.org_type && <Badge>{org.org_type}</Badge>}
              <Badge>
                {org.country} · {org.currency}
              </Badge>
            </div>
            {canManage && (
              <div className="pill-row">
                <button className="btn btn-sm" onClick={startEdit}>
                  Edit profile
                </button>
                {org.status === "active" && (
                  <button
                    className="btn btn-sm btn-danger"
                    onClick={() => {
                      setErr("");
                      setReason("");
                      setStatusAction("suspend");
                    }}
                  >
                    Suspend
                  </button>
                )}
                {org.status === "suspended" && (
                  <button
                    className="btn btn-sm"
                    onClick={() => {
                      setErr("");
                      setReason("");
                      setStatusAction("reactivate");
                    }}
                  >
                    Reactivate
                  </button>
                )}
                <button
                  className="btn btn-sm btn-danger"
                  onClick={() => {
                    setErr("");
                    setReason("");
                    setStatusAction("delete");
                  }}
                >
                  Delete…
                </button>
              </div>
            )}
          </div>
          {data && (
            <>
              <div className="grid grid-4">
                <Stat
                  label="Members"
                  value={(data.members || []).length}
                  sub={`${(data.members || []).filter((m: any) => m.role === "owner").length} owner(s)`}
                />
                <Stat
                  label="Subscription"
                  value={data.subscriptions?.[0]?.plan_name || "None"}
                  sub={
                    data.subscriptions?.[0]
                      ? titleCase(data.subscriptions[0].status) +
                        " · " +
                        fmtMoney(data.subscriptions[0].plan_price_cents)
                      : "No subscription"
                  }
                />
                <Stat
                  label="Open tickets"
                  value={
                    (data.tickets || []).filter(
                      (t: any) => !["resolved", "closed"].includes(t.status),
                    ).length
                  }
                  sub={`${(data.tickets || []).length} total`}
                />
                <Stat
                  label="Invoices"
                  value={(data.invoices || []).length}
                  sub={`${(data.invoices || []).filter((i: any) => i.status === "open").length} open`}
                />
              </div>
              <div className="kv-grid">
                <div className="kv">
                  <div className="k">Created</div>
                  <div className="v">{fmtDate(org.created_at)}</div>
                </div>
                <div className="kv">
                  <div className="k">Time zone</div>
                  <div className="v">{org.timezone || "—"}</div>
                </div>
                <div className="kv">
                  <div className="k">Location</div>
                  <div className="v">{org.location || "—"}</div>
                </div>
                <div className="kv">
                  <div className="k">Primary contact</div>
                  <div className="v">{org.primary_contact || "—"}</div>
                </div>
                <div className="kv">
                  <div className="k">Billing email</div>
                  <div className="v">{org.billing_email || "—"}</div>
                </div>
                <div className="kv">
                  <div className="k">Success manager</div>
                  <div className="v">{org.success_manager_name || "Unassigned"}</div>
                </div>
                <div className="kv" style={{ gridColumn: "1 / -1" }}>
                  <div className="k">Internal notes</div>
                  <div className="v pre">{org.internal_notes || "—"}</div>
                </div>
              </div>

              <div className="section-title">Members</div>
              <div className="table-wrap">
                <table className="data">
                  <thead>
                    <tr>
                      <th>User</th>
                      <th>Role</th>
                      <th>Membership status</th>
                      <th>Account status</th>
                      <th>Joined</th>
                    </tr>
                  </thead>
                  <tbody>
                    {(data.members || []).map((m: any) => (
                      <tr key={m.id}>
                        <td>
                          <div className="cell-main">{m.name}</div>
                          <div className="cell-sub">{m.email}</div>
                        </td>
                        <td>{m.role}</td>
                        <td>
                          <Badge>{m.status}</Badge>
                        </td>
                        <td>
                          <Badge>{m.user_status}</Badge>
                        </td>
                        <td className="small">{fmtDate(m.created_at)}</td>
                      </tr>
                    ))}
                    {(data.members || []).length === 0 && (
                      <tr>
                        <td colSpan={5}>
                          <div className="empty">No members.</div>
                        </td>
                      </tr>
                    )}
                  </tbody>
                </table>
              </div>

              <div className="split">
                <div>
                  <div className="section-title">Subscriptions</div>
                  <div className="card">
                    <div className="ov-list">
                      {(data.subscriptions || []).length === 0 && (
                        <div className="empty">No subscription records.</div>
                      )}
                      {(data.subscriptions || []).map((s: any) => (
                        <div className="ov-item" key={s.id}>
                          <div>
                            <div className="oi-title">
                              {s.plan_name} — {fmtMoney(s.plan_price_cents)} / {s.plan_interval}
                            </div>
                            <div className="oi-sub">
                              Started {fmtDate(s.started_at)} · period ends{" "}
                              {s.current_period_end ? fmtDate(s.current_period_end) : "—"}
                            </div>
                          </div>
                          <Badge>{s.status}</Badge>
                        </div>
                      ))}
                    </div>
                  </div>
                </div>
                <div>
                  <div className="section-title">Entitlements</div>
                  <div className="card">
                    <div className="ov-list">
                      {(data.entitlements || []).length === 0 && (
                        <div className="empty">No manual entitlements.</div>
                      )}
                      {(data.entitlements || []).map((e: any) => (
                        <div className="ov-item" key={e.id}>
                          <div>
                            <div className="oi-title mono">{e.feature_key}</div>
                            <div className="oi-sub">
                              {e.source}
                              {e.expires_at ? " · expires " + fmtDate(e.expires_at) : ""}
                            </div>
                          </div>
                          <Badge tone={e.enabled ? "ok" : ""}>
                            {e.enabled ? "enabled" : "disabled"}
                          </Badge>
                        </div>
                      ))}
                    </div>
                  </div>
                </div>
              </div>

              <div className="split">
                <div>
                  <div className="section-title">Invoices</div>
                  <div className="table-wrap card">
                    <table className="data">
                      <thead>
                        <tr>
                          <th>Number</th>
                          <th>Total</th>
                          <th>Paid</th>
                          <th>Status</th>
                          <th>Due</th>
                        </tr>
                      </thead>
                      <tbody>
                        {(data.invoices || []).length === 0 ? (
                          <tr>
                            <td colSpan={5}>
                              <div className="empty">No invoices.</div>
                            </td>
                          </tr>
                        ) : (
                          (data.invoices || []).map((i: any) => (
                            <tr key={i.id}>
                              <td className="mono">{i.number}</td>
                              <td>{fmtMoney(i.total_cents)}</td>
                              <td>{fmtMoney(i.amount_paid_cents)}</td>
                              <td>
                                <Badge>{i.status}</Badge>
                              </td>
                              <td className="small">{fmtDateShort(i.due_date)}</td>
                            </tr>
                          ))
                        )}
                      </tbody>
                    </table>
                  </div>
                </div>
                <div>
                  <div className="section-title">Support tickets</div>
                  <div className="table-wrap card">
                    <table className="data">
                      <thead>
                        <tr>
                          <th>Ticket</th>
                          <th>Priority</th>
                          <th>Status</th>
                          <th>Created</th>
                        </tr>
                      </thead>
                      <tbody>
                        {(data.tickets || []).length === 0 ? (
                          <tr>
                            <td colSpan={4}>
                              <div className="empty">No tickets.</div>
                            </td>
                          </tr>
                        ) : (
                          (data.tickets || []).map((t: any) => (
                            <tr
                              key={t.id}
                              className="clickable"
                              onClick={() => {
                                onClose();
                                ctx.navigate(`/support?ticket=${t.id}`);
                              }}
                            >
                              <td>
                                <div className="cell-main">{t.number}</div>
                                <div className="cell-sub">{t.subject}</div>
                              </td>
                              <td>
                                <Badge>{t.priority}</Badge>
                              </td>
                              <td>
                                <Badge>{t.status}</Badge>
                              </td>
                              <td className="small">{fmtDateShort(t.created_at)}</td>
                            </tr>
                          ))
                        )}
                      </tbody>
                    </table>
                  </div>
                </div>
              </div>

              <div className="split">
                <div>
                  <div className="section-title">Internal notes</div>
                  {canManage && (
                    <div className="row" style={{ marginBottom: 8 }}>
                      <input
                        placeholder="Add a note about this organization…"
                        value={note}
                        onChange={(e) => setNote(e.target.value)}
                        onKeyDown={(e) => {
                          if (e.key === "Enter") addNote();
                        }}
                      />
                      <button className="btn btn-sm btn-primary" onClick={addNote}>
                        Add
                      </button>
                    </div>
                  )}
                  <div className="card">
                    <div className="ov-list">
                      {(data.notes || []).length === 0 && (
                        <div className="empty">No notes yet.</div>
                      )}
                      {(data.notes || []).map((n: any) => (
                        <div className="ov-item" key={n.id}>
                          <div>
                            <div className="oi-title">{n.kind}</div>
                            <div
                              className="oi-sub pre"
                              style={{ color: "var(--ink)", fontSize: 12.5 }}
                            >
                              {n.body}
                            </div>
                            <div className="oi-sub">
                              {n.author_name || "System"} · {fmtDate(n.created_at)}
                            </div>
                          </div>
                        </div>
                      ))}
                    </div>
                  </div>
                </div>
                <div>
                  <div className="section-title">Onboarding and success work</div>
                  <div className="card">
                    <div className="ov-list">
                      {(data.onboarding || []).length === 0 &&
                        (data.success_tasks || []).length === 0 && (
                          <div className="empty">No onboarding or success records.</div>
                        )}
                      {(data.onboarding || []).map((o: any) => (
                        <div className="ov-item" key={o.id}>
                          <div>
                            <div className="oi-title">{o.stage}</div>
                            <div className="oi-sub">
                              {o.note || "No note"} · {fmtDate(o.created_at)}
                            </div>
                          </div>
                          <Badge>{o.status}</Badge>
                        </div>
                      ))}
                      {(data.success_tasks || []).map((t: any) => (
                        <div className="ov-item" key={t.id}>
                          <div>
                            <div className="oi-title">{t.title}</div>
                            <div className="oi-sub">
                              {titleCase(t.kind)} · due{" "}
                              {t.due_date ? fmtDateShort(t.due_date) : "—"}
                            </div>
                          </div>
                          <Badge>{t.status}</Badge>
                        </div>
                      ))}
                    </div>
                  </div>
                </div>
              </div>

              <div className="section-title">Recent activity</div>
              <div className="card">
                <div className="ov-list">
                  {(data.activity || []).length === 0 && (
                    <div className="empty">No activity recorded.</div>
                  )}
                  {(data.activity || []).map((a: any) => (
                    <div className="ov-item" key={a.id}>
                      <div>
                        <div className="oi-title">
                          {a.actor_name || "System"} · <span className="mono">{a.action}</span>
                        </div>
                        <div className="oi-sub">
                          {a.outcome} · {fmtDate(a.created_at)}
                        </div>
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            </>
          )}
        </div>
      )}
      {editOpen && (
        <Modal
          title={`Edit profile: ${org?.name}`}
          onClose={() => setEditOpen(false)}
          size="wide"
          footer={
            <>
              <button className="btn" onClick={() => setEditOpen(false)}>
                Cancel
              </button>
              <button className="btn btn-primary" disabled={busy} onClick={saveEdit}>
                {busy ? "Saving…" : "Save"}
              </button>
            </>
          }
        >
          {err && <div className="form-error">{err}</div>}
          <div className="form-grid">
            <div className="field">
              <label>Name</label>
              <input
                value={form.name || ""}
                onChange={(e) => setForm({ ...form, name: e.target.value })}
              />
            </div>
            <div className="field">
              <label>Health</label>
              <select
                value={form.health || "unknown"}
                onChange={(e) => setForm({ ...form, health: e.target.value })}
              >
                {HEALTH.map((x) => (
                  <option key={x} value={x}>
                    {titleCase(x)}
                  </option>
                ))}
              </select>
            </div>
            <div className="field">
              <label>Onboarding stage</label>
              <select
                value={form.onboarding_stage || "signed_up"}
                onChange={(e) => setForm({ ...form, onboarding_stage: e.target.value })}
              >
                {ONBOARDING.map((x) => (
                  <option key={x} value={x}>
                    {titleCase(x)}
                  </option>
                ))}
              </select>
            </div>
            <div className="field">
              <label>Success manager</label>
              <select
                value={form.success_manager_id || ""}
                onChange={(e) => setForm({ ...form, success_manager_id: e.target.value })}
              >
                <option value="">Unassigned</option>
                {staffOptions.map((o) => (
                  <option key={o.id} value={o.id}>
                    {o.label}
                  </option>
                ))}
              </select>
            </div>
            <div className="field">
              <label>Country</label>
              <input
                value={form.country || ""}
                onChange={(e) => setForm({ ...form, country: e.target.value })}
              />
            </div>
            <div className="field">
              <label>Currency</label>
              <input
                value={form.currency || ""}
                onChange={(e) => setForm({ ...form, currency: e.target.value })}
              />
            </div>
            <div className="field">
              <label>Time zone</label>
              <input
                value={form.timezone || ""}
                onChange={(e) => setForm({ ...form, timezone: e.target.value })}
              />
            </div>
            <div className="field">
              <label>Location</label>
              <input
                value={form.location || ""}
                onChange={(e) => setForm({ ...form, location: e.target.value })}
              />
            </div>
            <div className="field">
              <label>Primary contact</label>
              <input
                value={form.primary_contact || ""}
                onChange={(e) => setForm({ ...form, primary_contact: e.target.value })}
              />
            </div>
            <div className="field">
              <label>Billing email</label>
              <input
                value={form.billing_email || ""}
                onChange={(e) => setForm({ ...form, billing_email: e.target.value })}
              />
            </div>
            <div className="field full">
              <label>Internal notes</label>
              <textarea
                value={form.internal_notes || ""}
                onChange={(e) => setForm({ ...form, internal_notes: e.target.value })}
              />
            </div>
          </div>
        </Modal>
      )}
      {statusAction && (
        <Modal
          title={
            statusAction === "suspend"
              ? "Suspend organization"
              : statusAction === "reactivate"
                ? "Reactivate organization"
                : "Delete organization"
          }
          subtitle="This operation needs approval from a second staff member."
          onClose={() => setStatusAction("")}
          footer={
            <>
              <button className="btn" onClick={() => setStatusAction("")}>
                Cancel
              </button>
              <button
                className={`btn ${statusAction === "delete" ? "btn-danger" : "btn-primary"}`}
                disabled={busy}
                onClick={runStatus}
              >
                {busy
                  ? "Submitting…"
                  : statusAction === "delete"
                    ? "Request deletion"
                    : statusAction === "suspend"
                      ? "Request suspension"
                      : "Request reactivation"}
              </button>
            </>
          }
        >
          {err && <div className="form-error">{err}</div>}
          {statusAction === "delete" && (
            <div className="notice bad" style={{ marginBottom: 10 }}>
              Deleting an organization permanently removes all of its Flow data after approval. This
              cannot be undone.
            </div>
          )}
          {statusAction === "suspend" && (
            <div className="notice warn" style={{ marginBottom: 10 }}>
              A suspended organization cannot sign in or use Flow. Its data stays intact.
            </div>
          )}
          <div className="field">
            <label>Reason{statusAction === "delete" ? <span className="req">*</span> : ""}</label>
            <textarea
              value={reason}
              onChange={(e) => setReason(e.target.value)}
              placeholder="Explain why this action is needed."
            />
          </div>
        </Modal>
      )}
    </Modal>
  );
}

export function CustomersPage({ ctx }: { ctx: AppCtx }) {
  const initial = ctx.params.get("tab") || "organizations";
  const [active, setActive] = useState(initial);
  const [q, setQ] = useState("");
  const [status, setStatus] = useState("");
  const orgId = ctx.params.get("org");
  const { data, loading, error, reload } = useAsync<any>(() => {
    if (active !== "organizations") return Promise.resolve(null);
    if (!ctx.meta.permissions["customers.read"]) return Promise.resolve(null);
    const p = new URLSearchParams();
    if (q.trim()) p.set("q", q.trim());
    if (status) p.set("status", status);
    p.set("limit", "100");
    return api(`/admin/customers/organizations?${p}`);
  }, [active, q, status, ctx.refreshKey]);
  const tabs = [
    { id: "organizations", label: "Organizations" },
    { id: "onboarding", label: "Onboarding history", resource: "onboarding_events" },
    { id: "notes", label: "Organization notes", resource: "org_notes" },
    { id: "entitlements", label: "Entitlements", resource: "org_entitlements" },
  ];
  const change = (id: string) => {
    setActive(id);
    ctx.setParams({ tab: id === "organizations" ? null : id, org: null });
  };
  const openOrg = (id: string) => ctx.setParams({ org: id });
  const closeOrg = () => ctx.setParams({ org: null });
  if (!ctx.meta.permissions["customers.read"] && active === "organizations")
    return (
      <>
        <PageHeader title="Customers" subtitle="Organizations using Flow." />
        <Locked perm="customers.read" />
      </>
    );
  return (
    <>
      <PageHeader
        title="Customers"
        subtitle="Organization directory, profiles, members, entitlements, onboarding and support history."
      />
      <Tabs
        tabs={tabs.map((t) => ({ id: t.id, label: t.label }))}
        active={active}
        onChange={change}
      />
      {active === "organizations" ? (
        <div className="card">
          <div className="toolbar">
            <div className="search-input">
              <input
                placeholder="Search organization, slug, contact or billing email…"
                value={q}
                onChange={(e) => setQ(e.target.value)}
              />
            </div>
            <select
              className="filter-select"
              value={status}
              onChange={(e) => setStatus(e.target.value)}
            >
              <option value="">All statuses</option>
              {["active", "suspended", "closed"].map((x) => (
                <option key={x} value={x}>
                  {titleCase(x)}
                </option>
              ))}
            </select>
            <div className="spacer" />
            <button className="btn btn-sm" onClick={reload}>
              Refresh
            </button>
          </div>
          {error && (
            <div style={{ padding: 14 }}>
              <ErrorBox message={error} onRetry={reload} />
            </div>
          )}
          <div className="table-wrap">
            <table className="data">
              <thead>
                <tr>
                  <th>Organization</th>
                  <th>Type / country</th>
                  <th>Members</th>
                  <th>Plan</th>
                  <th>Status</th>
                  <th>Health</th>
                  <th>Onboarding</th>
                  <th>Created</th>
                </tr>
              </thead>
              <tbody>
                {loading && !data ? (
                  <tr>
                    <td colSpan={8}>
                      <div className="empty">Loading…</div>
                    </td>
                  </tr>
                ) : (data?.items || []).length === 0 ? (
                  <tr>
                    <td colSpan={8}>
                      <div className="empty">No organizations found.</div>
                    </td>
                  </tr>
                ) : (
                  (data?.items || []).map((o: any) => (
                    <tr key={o.id} className="clickable" onClick={() => openOrg(o.id)}>
                      <td>
                        <div className="cell-main">{o.name}</div>
                        <div className="cell-sub">{o.slug}</div>
                      </td>
                      <td>
                        {o.org_type || "—"}
                        <div className="cell-sub">
                          {o.country} · {o.currency}
                        </div>
                      </td>
                      <td>
                        {o.member_count}
                        <div className="cell-sub">{o.owner_count} owner(s)</div>
                      </td>
                      <td>
                        {o.plan_name || <span className="muted">No plan</span>}
                        <div className="cell-sub">
                          {o.plan_name
                            ? fmtMoney(o.plan_price_cents) + " / " + o.plan_interval
                            : ""}
                        </div>
                      </td>
                      <td>
                        <Badge>{o.status}</Badge>
                      </td>
                      <td>
                        <Badge>{o.health}</Badge>
                      </td>
                      <td>{titleCase(o.onboarding_stage)}</td>
                      <td className="small nowrap">{fmtDateShort(o.created_at)}</td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </div>
          <div className="pager">
            <span>{data?.total ?? 0} organizations</span>
          </div>
        </div>
      ) : active === "onboarding" ? (
        <ResourceTable name="onboarding_events" ctx={ctx} />
      ) : active === "notes" ? (
        <ResourceTable name="org_notes" ctx={ctx} />
      ) : active === "entitlements" ? (
        <ResourceTable name="org_entitlements" ctx={ctx} />
      ) : null}
      {orgId && <OrgDetailModal ctx={ctx} orgId={orgId} onClose={closeOrg} onChanged={reload} />}
    </>
  );
}

/* --------------------------------------------------------------------- Users */
function UserDetailModal({
  ctx,
  userId,
  onClose,
  onChanged,
}: {
  ctx: AppCtx;
  userId: string;
  onClose: () => void;
  onChanged: () => void;
}) {
  const { data, loading, error, reload } = useAsync<any>(
    () => api(`/admin/customers/users/${userId}`),
    [userId],
  );
  const [editOpen, setEditOpen] = useState(false);
  const [form, setForm] = useState<any>({});
  const [action, setAction] = useState<"" | "suspend" | "restore" | "delete">("");
  const [reason, setReason] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const user = data?.user;
  const canManage = !!ctx.meta.permissions["users.manage"];
  const canRevoke = !!ctx.meta.permissions["users.sessions.revoke"];
  const startEdit = () => {
    setForm({ name: user.name, email: user.email, email_verified: !!user.email_verified_at });
    setErr("");
    setEditOpen(true);
  };
  const saveEdit = async () => {
    setErr("");
    setBusy(true);
    try {
      await api(`/admin/customers/users/${userId}`, { method: "PATCH", body: form });
      ctx.toast("User updated", "ok");
      setEditOpen(false);
      await reload();
      onChanged();
    } catch (e: any) {
      setErr(e.message);
    } finally {
      setBusy(false);
    }
  };
  const runStatus = async () => {
    setErr("");
    setBusy(true);
    try {
      const r = await api(`/admin/customers/users/${userId}/status`, {
        method: "POST",
        body: { action, reason },
      });
      ctx.toast(
        r.executed ? "User updated" : "Approval request sent. A second approver must approve it.",
        "ok",
      );
      setAction("");
      setReason("");
      await reload();
      onChanged();
      ctx.reload();
    } catch (e: any) {
      setErr(e.message);
    } finally {
      setBusy(false);
    }
  };
  const revoke = async () => {
    const ok = await ctx.confirm(
      "Revoke all sessions?",
      "The user is signed out on every device.",
      "Revoke sessions",
    );
    if (!ok) return;
    try {
      const r = await api(`/admin/customers/users/${userId}/revoke-sessions`, { method: "POST" });
      ctx.toast(`Revoked ${r.revoked} session(s)`, "ok");
      reload();
    } catch (e: any) {
      ctx.toast(e.message, "bad");
    }
  };
  return (
    <Modal
      title={user ? user.name || user.email : "User account"}
      subtitle={user ? user.email : ""}
      size="xwide"
      onClose={onClose}
    >
      {error && <ErrorBox message={error} onRetry={reload} />}
      {loading && !data && <Loading />}
      {user && (
        <div className="stack">
          <div className="detail-top">
            <div className="pill-row">
              <Badge>{user.status}</Badge>
              {user.email_verified_at ? (
                <Badge tone="ok">email verified</Badge>
              ) : (
                <Badge>email unverified</Badge>
              )}
              <Badge>joined {fmtDateShort(user.created_at)}</Badge>
            </div>
            <div className="pill-row">
              {canManage && (
                <button className="btn btn-sm" onClick={startEdit}>
                  Edit account
                </button>
              )}
              {canRevoke && (
                <button className="btn btn-sm" onClick={revoke}>
                  Revoke sessions
                </button>
              )}
              {canManage && user.status === "active" && (
                <button
                  className="btn btn-sm btn-danger"
                  onClick={() => {
                    setErr("");
                    setReason("");
                    setAction("suspend");
                  }}
                >
                  Suspend
                </button>
              )}
              {canManage && user.status === "suspended" && (
                <button
                  className="btn btn-sm"
                  onClick={() => {
                    setErr("");
                    setReason("");
                    setAction("restore");
                  }}
                >
                  Restore
                </button>
              )}
              {canManage && (
                <button
                  className="btn btn-sm btn-danger"
                  onClick={() => {
                    setErr("");
                    setReason("");
                    setAction("delete");
                  }}
                >
                  Delete…
                </button>
              )}
            </div>
          </div>
          <div className="section-title">Organization memberships</div>
          <div className="table-wrap card">
            <table className="data">
              <thead>
                <tr>
                  <th>Organization</th>
                  <th>Role</th>
                  <th>Membership</th>
                  <th>Org status</th>
                  <th>Joined</th>
                </tr>
              </thead>
              <tbody>
                {(data.memberships || []).length === 0 ? (
                  <tr>
                    <td colSpan={5}>
                      <div className="empty">No organization memberships.</div>
                    </td>
                  </tr>
                ) : (
                  (data.memberships || []).map((m: any) => (
                    <tr
                      key={m.id}
                      className="clickable"
                      onClick={() => {
                        onClose();
                        ctx.navigate(`/customers?org=${m.tenant_id}`);
                      }}
                    >
                      <td className="link">{m.organization_name}</td>
                      <td>{m.role}</td>
                      <td>
                        <Badge>{m.status}</Badge>
                      </td>
                      <td>
                        <Badge>{m.organization_status}</Badge>
                      </td>
                      <td className="small">{fmtDate(m.created_at)}</td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </div>
          <div className="split">
            <div>
              <div className="section-title">Sessions</div>
              <div className="card">
                <div className="ov-list">
                  {(data.sessions || []).length === 0 && <div className="empty">No sessions.</div>}
                  {(data.sessions || []).map((s: any) => (
                    <div className="ov-item" key={s.id}>
                      <div>
                        <div className="oi-title">Created {fmtDate(s.created_at)}</div>
                        <div className="oi-sub">
                          Expires {fmtDate(s.expires_at)} · last seen {fmtDate(s.last_seen_at)}
                        </div>
                      </div>
                      <Badge tone={s.revoked_at ? "" : "ok"}>
                        {s.revoked_at ? "revoked" : "active"}
                      </Badge>
                    </div>
                  ))}
                </div>
              </div>
            </div>
            <div>
              <div className="section-title">Security events and support history</div>
              <div className="card">
                <div className="ov-list">
                  {(data.security_events || []).length === 0 &&
                    (data.tickets || []).length === 0 && (
                      <div className="empty">No related events or tickets.</div>
                    )}
                  {(data.security_events || []).map((e: any) => (
                    <div className="ov-item" key={e.id}>
                      <div>
                        <div className="oi-title mono">{e.kind}</div>
                        <div className="oi-sub">
                          {e.detail} · {fmtDate(e.created_at)}
                        </div>
                      </div>
                      <Badge>{e.severity}</Badge>
                    </div>
                  ))}
                  {(data.tickets || []).map((t: any) => (
                    <div className="ov-item" key={t.id}>
                      <div>
                        <div className="oi-title">
                          {t.number} — {t.subject}
                        </div>
                        <div className="oi-sub">{fmtDateShort(t.created_at)}</div>
                      </div>
                      <Badge>{t.status}</Badge>
                    </div>
                  ))}
                </div>
              </div>
            </div>
          </div>
        </div>
      )}
      {editOpen && (
        <Modal
          title="Edit user account"
          onClose={() => setEditOpen(false)}
          footer={
            <>
              <button className="btn" onClick={() => setEditOpen(false)}>
                Cancel
              </button>
              <button className="btn btn-primary" disabled={busy} onClick={saveEdit}>
                {busy ? "Saving…" : "Save"}
              </button>
            </>
          }
        >
          {err && <div className="form-error">{err}</div>}
          <div className="stack">
            <div className="field">
              <label>Name</label>
              <input
                value={form.name || ""}
                onChange={(e) => setForm({ ...form, name: e.target.value })}
              />
            </div>
            <div className="field">
              <label>Email</label>
              <input
                type="email"
                value={form.email || ""}
                onChange={(e) => setForm({ ...form, email: e.target.value })}
              />
            </div>
            <div className="field check">
              <label>
                <input
                  type="checkbox"
                  checked={!!form.email_verified}
                  onChange={(e) => setForm({ ...form, email_verified: e.target.checked })}
                />{" "}
                Email verified
              </label>
            </div>
          </div>
        </Modal>
      )}
      {action && (
        <Modal
          title={
            action === "suspend"
              ? "Suspend user account"
              : action === "restore"
                ? "Restore user account"
                : "Delete user account"
          }
          subtitle="This operation needs approval from a second staff member."
          onClose={() => setAction("")}
          footer={
            <>
              <button className="btn" onClick={() => setAction("")}>
                Cancel
              </button>
              <button
                className={`btn ${action === "delete" ? "btn-danger" : "btn-primary"}`}
                disabled={busy}
                onClick={runStatus}
              >
                {busy
                  ? "Submitting…"
                  : action === "delete"
                    ? "Request deletion"
                    : action === "suspend"
                      ? "Request suspension"
                      : "Request restoration"}
              </button>
            </>
          }
        >
          {err && <div className="form-error">{err}</div>}
          {action === "delete" && (
            <div className="notice bad" style={{ marginBottom: 10 }}>
              The user account and all memberships are permanently removed after approval.
            </div>
          )}
          <div className="field">
            <label>Reason{action === "delete" ? <span className="req">*</span> : ""}</label>
            <textarea value={reason} onChange={(e) => setReason(e.target.value)} />
          </div>
        </Modal>
      )}
    </Modal>
  );
}

export function UsersPage({ ctx }: { ctx: AppCtx }) {
  if (!ctx.meta.permissions["users.read"])
    return (
      <>
        <PageHeader title="Users" subtitle="Individual Flow user accounts." />
        <Locked perm="users.read" />
      </>
    );
  return <UsersPageInner ctx={ctx} />;
}
function UsersPageInner({ ctx }: { ctx: AppCtx }) {
  const [q, setQ] = useState("");
  const [status, setStatus] = useState("");
  const userId = ctx.params.get("user");
  const { data, loading, error, reload } = useAsync<any>(() => {
    const p = new URLSearchParams();
    if (q.trim()) p.set("q", q.trim());
    if (status) p.set("status", status);
    p.set("limit", "100");
    return api(`/admin/customers/users?${p}`);
  }, [q, status, ctx.refreshKey]);
  return (
    <>
      <PageHeader
        title="Customer users"
        subtitle="Manage individual Flow accounts separately from the organizations they belong to."
      />
      <div className="card">
        <div className="toolbar">
          <div className="search-input">
            <input
              placeholder="Search user name or email…"
              value={q}
              onChange={(e) => setQ(e.target.value)}
            />
          </div>
          <select
            className="filter-select"
            value={status}
            onChange={(e) => setStatus(e.target.value)}
          >
            <option value="">All statuses</option>
            {["active", "suspended", "pending_deletion"].map((x) => (
              <option key={x} value={x}>
                {titleCase(x)}
              </option>
            ))}
          </select>
          <div className="spacer" />
          <button className="btn btn-sm" onClick={reload}>
            Refresh
          </button>
        </div>
        {error && (
          <div style={{ padding: 14 }}>
            <ErrorBox message={error} onRetry={reload} />
          </div>
        )}
        <div className="table-wrap">
          <table className="data">
            <thead>
              <tr>
                <th>User</th>
                <th>Status</th>
                <th>Email verified</th>
                <th>Organizations</th>
                <th>Active sessions</th>
                <th>Registered</th>
              </tr>
            </thead>
            <tbody>
              {loading && !data ? (
                <tr>
                  <td colSpan={6}>
                    <div className="empty">Loading…</div>
                  </td>
                </tr>
              ) : (data?.items || []).length === 0 ? (
                <tr>
                  <td colSpan={6}>
                    <div className="empty">No users found.</div>
                  </td>
                </tr>
              ) : (
                (data?.items || []).map((u: any) => (
                  <tr
                    key={u.id}
                    className="clickable"
                    onClick={() => ctx.setParams({ user: u.id })}
                  >
                    <td>
                      <div className="cell-main">{u.name || "—"}</div>
                      <div className="cell-sub">{u.email}</div>
                    </td>
                    <td>
                      <Badge>{u.status}</Badge>
                    </td>
                    <td>
                      {u.email_verified_at ? (
                        <Badge tone="ok">verified</Badge>
                      ) : (
                        <Badge>unverified</Badge>
                      )}
                    </td>
                    <td>{u.membership_count}</td>
                    <td>{u.active_sessions}</td>
                    <td className="small nowrap">{fmtDateShort(u.created_at)}</td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
        <div className="pager">
          <span>{data?.total ?? 0} users</span>
        </div>
      </div>
      {userId && (
        <UserDetailModal
          ctx={ctx}
          userId={userId}
          onClose={() => ctx.setParams({ user: null })}
          onChanged={reload}
        />
      )}
    </>
  );
}

/* ----------------------------------------------------------------- Approvals */
export function ApprovalsPage({ ctx }: { ctx: AppCtx }) {
  if (!ctx.meta.permissions["approvals.read"])
    return (
      <>
        <PageHeader title="Approvals" subtitle="Centralized approval requests." />
        <Locked perm="approvals.read" />
      </>
    );
  return <ApprovalsPageInner ctx={ctx} />;
}
function ApprovalsPageInner({ ctx }: { ctx: AppCtx }) {
  const [status, setStatus] = useState("pending");
  const [q, setQ] = useState("");
  const { data, loading, error, reload } = useAsync<any>(() => {
    const p = new URLSearchParams();
    if (status) p.set("status", status);
    if (q.trim()) p.set("q", q.trim());
    return api(`/admin/approvals?${p}`);
  }, [status, q, ctx.refreshKey]);
  const canDecide = !!ctx.meta.permissions["approvals.decide"];
  const [decision, setDecision] = useState<{
    appr: any;
    action: "approve" | "reject";
    note: string;
    err: string;
    busy: boolean;
  } | null>(null);
  const submit = async () => {
    if (!decision) return;
    setDecision({ ...decision, err: "", busy: true });
    try {
      await api(`/admin/approvals/${decision.appr.id}/decide`, {
        method: "POST",
        body: { decision: decision.action, note: decision.note },
      });
      ctx.toast(decision.action === "approve" ? "Approved and executed" : "Request rejected", "ok");
      setDecision(null);
      await reload();
      ctx.reload();
    } catch (e: any) {
      setDecision({ ...decision, err: e.message || "Could not decide", busy: false });
    }
  };
  const items = data?.items || [];
  return (
    <>
      <PageHeader
        title="Approvals"
        subtitle="Sensitive operations need a second staff member. Requesters cannot approve their own requests."
      />
      <div className="card">
        <div className="toolbar">
          <div className="search-input">
            <input
              placeholder="Search title or operation…"
              value={q}
              onChange={(e) => setQ(e.target.value)}
            />
          </div>
          <select
            className="filter-select"
            value={status}
            onChange={(e) => setStatus(e.target.value)}
          >
            <option value="">All statuses</option>
            {["pending", "executed", "rejected", "approved", "cancelled", "failed"].map((x) => (
              <option key={x} value={x}>
                {titleCase(x)}
              </option>
            ))}
          </select>
          <div className="spacer" />
          <button className="btn btn-sm" onClick={reload}>
            Refresh
          </button>
        </div>
        {error && (
          <div style={{ padding: 14 }}>
            <ErrorBox message={error} onRetry={reload} />
          </div>
        )}
        <div className="table-wrap">
          <table className="data">
            <thead>
              <tr>
                <th>Request</th>
                <th>Operation</th>
                <th>Requested by</th>
                <th>Created</th>
                <th>Status</th>
                <th>Decision</th>
                <th style={{ textAlign: "right" }}>Actions</th>
              </tr>
            </thead>
            <tbody>
              {loading && !data ? (
                <tr>
                  <td colSpan={7}>
                    <div className="empty">Loading…</div>
                  </td>
                </tr>
              ) : items.length === 0 ? (
                <tr>
                  <td colSpan={7}>
                    <div className="empty">No approval requests in this view.</div>
                  </td>
                </tr>
              ) : (
                items.map((a: any) => (
                  <tr key={a.id}>
                    <td>
                      <div className="cell-main">{a.title}</div>
                      <div className="cell-sub">{a.summary || JSON.stringify(a.payload)}</div>
                    </td>
                    <td className="mono">{a.operation_type}</td>
                    <td>
                      {a.requested_by_name || "—"}
                      <div className="cell-sub">{a.requested_by_email}</div>
                    </td>
                    <td className="small nowrap">{fmtDate(a.created_at)}</td>
                    <td>
                      <Badge>{a.status}</Badge>
                    </td>
                    <td className="small">
                      {a.decided_by_name ? `${a.decided_by_name} · ${fmtDate(a.decided_at)}` : "—"}
                      {a.decision_note ? <div className="cell-sub">{a.decision_note}</div> : null}
                    </td>
                    <td onClick={(e) => e.stopPropagation()}>
                      {a.status === "pending" &&
                        canDecide &&
                        (a.requested_by === ctx.meta.staff.id ? (
                          <span className="muted small">Awaiting another approver</span>
                        ) : (
                          <div className="action-row">
                            <button
                              className="btn btn-sm btn-primary"
                              onClick={() =>
                                setDecision({
                                  appr: a,
                                  action: "approve",
                                  note: "",
                                  err: "",
                                  busy: false,
                                })
                              }
                            >
                              Approve
                            </button>
                            <button
                              className="btn btn-sm btn-danger"
                              onClick={() =>
                                setDecision({
                                  appr: a,
                                  action: "reject",
                                  note: "",
                                  err: "",
                                  busy: false,
                                })
                              }
                            >
                              Reject
                            </button>
                          </div>
                        ))}
                      {a.result && (
                        <span className="muted small mono">
                          {JSON.stringify(a.result).slice(0, 60)}
                        </span>
                      )}
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>
      {decision && (
        <Modal
          title={decision.action === "approve" ? "Approve and execute" : "Reject request"}
          subtitle={decision.appr.title}
          onClose={() => setDecision(null)}
          footer={
            <>
              <button className="btn" onClick={() => setDecision(null)}>
                Cancel
              </button>
              <button
                className={`btn ${decision.action === "approve" ? "btn-primary" : "btn-danger"}`}
                disabled={decision.busy}
                onClick={submit}
              >
                {decision.busy
                  ? "Submitting…"
                  : decision.action === "approve"
                    ? "Approve and execute"
                    : "Reject"}
              </button>
            </>
          }
        >
          {decision.err && <div className="form-error">{decision.err}</div>}
          <div className="notice" style={{ marginBottom: 10 }}>
            <strong>{titleCase(decision.appr.operation_type)}</strong>
            <div className="small" style={{ marginTop: 4 }}>
              {decision.appr.summary}
            </div>
            <pre className="mono small" style={{ margin: "8px 0 0", whiteSpace: "pre-wrap" }}>
              {JSON.stringify(decision.appr.payload, null, 2)}
            </pre>
          </div>
          {decision.action === "approve" && (
            <div className="notice warn" style={{ marginBottom: 10 }}>
              Approval executes the operation immediately and records it in the audit log.
            </div>
          )}
          <div className="field">
            <label>
              Decision note{decision.action === "reject" ? <span className="req">*</span> : ""}
            </label>
            <textarea
              value={decision.note}
              onChange={(e) => setDecision({ ...decision, note: e.target.value })}
            />
          </div>
        </Modal>
      )}
    </>
  );
}
