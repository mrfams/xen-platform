"use client";

import React, { useEffect, useState } from "react";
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
  Stat,
  Tabs,
  titleCase,
  useAsync,
} from "./ui";

/* ------------------------------------------------------------------- Billing */
export function BillingPage({ ctx }: { ctx: AppCtx }) {
  const tabs = [
    { id: "plans", label: "Plans" },
    { id: "subscriptions", label: "Subscriptions" },
    { id: "invoices", label: "Invoices" },
    { id: "invoice-lines", label: "Invoice lines" },
    { id: "payments", label: "Payments" },
    { id: "refunds", label: "Refunds" },
    { id: "credits", label: "Credits" },
    { id: "discounts", label: "Discounts and promo codes" },
  ];
  const initial = ctx.params.get("tab");
  const [active, setActive] = useState(
    initial && tabs.some((t) => t.id === initial) ? initial : "plans",
  );
  const change = (id: string) => {
    setActive(id);
    ctx.setParams({ tab: id === "plans" ? null : id, id: null });
  };
  return (
    <>
      <PageHeader
        title="Subscriptions and billing"
        subtitle="Plans, subscriptions, invoices, payments, refunds, credits and promotional codes."
      />
      <Tabs
        tabs={tabs.map((t) => ({ id: t.id, label: t.label }))}
        active={active}
        onChange={change}
      />
      {active === "plans" && <ResourceTable name="plans" ctx={ctx} />}
      {active === "subscriptions" && <SubscriptionsPanel ctx={ctx} />}
      {active === "invoices" && <InvoicesPanel ctx={ctx} />}
      {active === "invoice-lines" && <ResourceTable name="invoice_lines" ctx={ctx} />}
      {active === "payments" && <PaymentsPanel ctx={ctx} />}
      {active === "refunds" && <ResourceTable name="refunds" ctx={ctx} />}
      {active === "credits" && <ResourceTable name="credits" ctx={ctx} />}
      {active === "discounts" && <ResourceTable name="discounts" ctx={ctx} />}
    </>
  );
}

function SubscriptionsPanel({ ctx }: { ctx: AppCtx }) {
  const [modal, setModal] = useState<"" | "new" | "change" | "cancel" | "renew">("");
  const [target, setTarget] = useState<any>(null);
  const [form, setForm] = useState<any>({});
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const [orgs, setOrgs] = useState<{ id: string; label: string }[]>([]);
  const [plans, setPlans] = useState<{ id: string; label: string }[]>([]);
  useEffect(() => {
    api("/admin/options/organizations")
      .then(setOrgs)
      .catch(() => {});
    api("/admin/options/plans")
      .then(setPlans)
      .catch(() => {});
  }, []);
  const openNew = () => {
    setForm({ tenant_id: "", plan_id: "", status: "", quantity: 1 });
    setErr("");
    setTarget(null);
    setModal("new");
  };
  const save = async (reload: () => void) => {
    setErr("");
    setBusy(true);
    try {
      if (modal === "new")
        await api("/admin/billing/subscriptions", {
          method: "POST",
          body: { ...form, quantity: Number(form.quantity) || 1 },
        });
      else if (modal === "change")
        await api(`/admin/billing/subscriptions/${target.id}/change-plan`, {
          method: "POST",
          body: { plan_id: form.plan_id, note: form.note || "" },
        });
      else if (modal === "cancel")
        await api(`/admin/billing/subscriptions/${target.id}/cancel`, {
          method: "POST",
          body: { reason: form.reason || "" },
        });
      else if (modal === "renew")
        await api(`/admin/billing/subscriptions/${target.id}/renew`, { method: "POST" });
      ctx.toast("Subscription updated", "ok");
      setModal("");
      reload();
    } catch (e: any) {
      setErr(e.message || "Could not update subscription");
    } finally {
      setBusy(false);
    }
  };
  return (
    <>
      <ResourceTable
        name="subscriptions"
        ctx={ctx}
        hideNew
        extraActions={() =>
          ctx.meta.permissions["billing.manage"] ? (
            <button className="btn btn-primary btn-sm" onClick={openNew}>
              + New subscription
            </button>
          ) : null
        }
        rowActions={(row, reload) =>
          ctx.meta.permissions["billing.manage"] ? (
            <>
              {row.status !== "cancelled" && (
                <button
                  className="btn btn-sm"
                  onClick={() => {
                    setTarget(row);
                    setForm({ plan_id: row.plan_id, note: "" });
                    setErr("");
                    setModal("change");
                  }}
                >
                  Change plan
                </button>
              )}
              {row.status !== "cancelled" && (
                <button
                  className="btn btn-sm"
                  onClick={() => {
                    setTarget(row);
                    setForm({ reason: "" });
                    setErr("");
                    setModal("cancel");
                  }}
                >
                  Cancel
                </button>
              )}
              <RenewButton ctx={ctx} row={row} onDone={reload} />
            </>
          ) : null
        }
      />
      {modal && (
        <Modal
          title={
            modal === "new"
              ? "New subscription"
              : modal === "change"
                ? "Change plan"
                : modal === "cancel"
                  ? "Cancel subscription"
                  : "Renew subscription"
          }
          subtitle={target ? `Organization ${target.tenant_id}` : undefined}
          onClose={() => setModal("")}
          footer={
            <>
              <button className="btn" onClick={() => setModal("")}>
                Cancel
              </button>
              {modal !== "renew" && (
                <button
                  className="btn btn-primary"
                  disabled={busy}
                  onClick={() => save(() => ctx.reload())}
                >
                  {busy ? "Saving…" : modal === "new" ? "Create" : "Save"}
                </button>
              )}
              {modal === "renew" && target && (
                <RenewConfirm ctx={ctx} target={target} onClose={() => setModal("")} />
              )}
            </>
          }
        >
          {err && <div className="form-error">{err}</div>}
          {modal === "new" && (
            <div className="form-grid">
              <div className="field">
                <label>
                  Organization<span className="req">*</span>
                </label>
                <select
                  value={form.tenant_id || ""}
                  onChange={(e) => setForm({ ...form, tenant_id: e.target.value })}
                >
                  <option value="">Select…</option>
                  {orgs.map((o) => (
                    <option key={o.id} value={o.id}>
                      {o.label}
                    </option>
                  ))}
                </select>
              </div>
              <div className="field">
                <label>
                  Plan<span className="req">*</span>
                </label>
                <select
                  value={form.plan_id || ""}
                  onChange={(e) => setForm({ ...form, plan_id: e.target.value })}
                >
                  <option value="">Select…</option>
                  {plans.map((o) => (
                    <option key={o.id} value={o.id}>
                      {o.label}
                    </option>
                  ))}
                </select>
              </div>
              <div className="field">
                <label>Status</label>
                <select
                  value={form.status || ""}
                  onChange={(e) => setForm({ ...form, status: e.target.value })}
                >
                  <option value="">Automatic (trial if plan has trial days)</option>
                  {["trialing", "active", "paused"].map((x) => (
                    <option key={x} value={x}>
                      {titleCase(x)}
                    </option>
                  ))}
                </select>
              </div>
              <div className="field">
                <label>Quantity</label>
                <input
                  type="number"
                  min={1}
                  value={form.quantity || 1}
                  onChange={(e) => setForm({ ...form, quantity: e.target.value })}
                />
              </div>
            </div>
          )}
          {modal === "change" && (
            <div className="stack">
              <div className="field">
                <label>
                  New plan<span className="req">*</span>
                </label>
                <select
                  value={form.plan_id || ""}
                  onChange={(e) => setForm({ ...form, plan_id: e.target.value })}
                >
                  {plans.map((o) => (
                    <option key={o.id} value={o.id}>
                      {o.label}
                    </option>
                  ))}
                </select>
              </div>
              <div className="field">
                <label>Note</label>
                <textarea
                  value={form.note || ""}
                  onChange={(e) => setForm({ ...form, note: e.target.value })}
                />
              </div>
            </div>
          )}
          {modal === "cancel" && (
            <div className="field">
              <label>Cancel reason</label>
              <textarea
                value={form.reason || ""}
                onChange={(e) => setForm({ ...form, reason: e.target.value })}
              />
            </div>
          )}
          {modal === "renew" && (
            <div className="notice">
              Renewing extends the current period by one billing interval and sets the subscription
              active.
            </div>
          )}
        </Modal>
      )}
    </>
  );
}
function RenewButton({ ctx, row, onDone }: { ctx: AppCtx; row: any; onDone: () => void }) {
  const [busy, setBusy] = useState(false);
  const click = async () => {
    const ok = await ctx.confirm(
      "Renew subscription?",
      "Extend the current billing period by one interval.",
      "Renew",
    );
    if (!ok) return;
    setBusy(true);
    try {
      await api(`/admin/billing/subscriptions/${row.id}/renew`, { method: "POST" });
      ctx.toast("Subscription renewed", "ok");
      onDone();
    } catch (e: any) {
      ctx.toast(e.message, "bad");
    } finally {
      setBusy(false);
    }
  };
  return (
    <button className="btn btn-sm" disabled={busy} onClick={click}>
      {busy ? "Renewing…" : "Renew"}
    </button>
  );
}
function RenewConfirm({ ctx, target, onClose }: { ctx: AppCtx; target: any; onClose: () => void }) {
  const [busy, setBusy] = useState(false);
  const go = async () => {
    setBusy(true);
    try {
      await api(`/admin/billing/subscriptions/${target.id}/renew`, { method: "POST" });
      ctx.toast("Subscription renewed", "ok");
      ctx.reload();
      onClose();
    } catch (e: any) {
      ctx.toast(e.message, "bad");
      setBusy(false);
    }
  };
  return (
    <button className="btn btn-primary" disabled={busy} onClick={go}>
      {busy ? "Renewing…" : "Renew"}
    </button>
  );
}

function InvoicesPanel({ ctx }: { ctx: AppCtx }) {
  const [payInvoice, setPayInvoice] = useState<any>(null);
  const [form, setForm] = useState<any>({ amount_cents: "", method: "bank", reference: "" });
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const save = async (reload: () => void) => {
    setErr("");
    setBusy(true);
    try {
      await api(`/admin/billing/invoices/${payInvoice.id}/payments`, {
        method: "POST",
        body: {
          amount_cents: Number(form.amount_cents),
          method: form.method,
          reference: form.reference,
        },
      });
      ctx.toast("Payment recorded", "ok");
      setPayInvoice(null);
      reload();
    } catch (e: any) {
      setErr(e.message || "Could not record payment");
    } finally {
      setBusy(false);
    }
  };
  return (
    <>
      <ResourceTable
        name="invoices"
        ctx={ctx}
        rowActions={(row, _reload) =>
          ctx.meta.permissions["billing.manage"] &&
          row.status !== "paid" &&
          row.status !== "void" ? (
            <button
              className="btn btn-sm btn-primary"
              onClick={() => {
                setForm({
                  amount_cents: String(
                    Number(row.total_cents) - Number(row.amount_paid_cents || 0),
                  ),
                  method: "bank",
                  reference: "",
                });
                setErr("");
                setPayInvoice(row);
              }}
            >
              Record payment
            </button>
          ) : null
        }
      />
      {payInvoice && (
        <Modal
          title="Record payment"
          subtitle={`${payInvoice.number} · balance ${fmtMoney(Number(payInvoice.total_cents) - Number(payInvoice.amount_paid_cents || 0))}`}
          onClose={() => setPayInvoice(null)}
          footer={
            <>
              <button className="btn" onClick={() => setPayInvoice(null)}>
                Cancel
              </button>
              <button
                className="btn btn-primary"
                disabled={busy}
                onClick={() => save(() => ctx.reload())}
              >
                {busy ? "Saving…" : "Record payment"}
              </button>
            </>
          }
        >
          {err && <div className="form-error">{err}</div>}
          <div className="form-grid">
            <div className="field">
              <label>
                Amount (cents)<span className="req">*</span>
              </label>
              <input
                type="number"
                min={1}
                value={form.amount_cents}
                onChange={(e) => setForm({ ...form, amount_cents: e.target.value })}
              />
            </div>
            <div className="field">
              <label>Method</label>
              <select
                value={form.method}
                onChange={(e) => setForm({ ...form, method: e.target.value })}
              >
                {["card", "bank", "cash", "credit"].map((x) => (
                  <option key={x} value={x}>
                    {titleCase(x)}
                  </option>
                ))}
              </select>
            </div>
            <div className="field full">
              <label>Provider reference</label>
              <input
                value={form.reference}
                onChange={(e) => setForm({ ...form, reference: e.target.value })}
                placeholder="Bank or card transaction reference"
              />
            </div>
          </div>
        </Modal>
      )}
    </>
  );
}

function PaymentsPanel({ ctx }: { ctx: AppCtx }) {
  const [refund, setRefund] = useState<any>(null);
  const [form, setForm] = useState<any>({ amount_cents: "", reason: "" });
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const save = async (reload: () => void) => {
    setErr("");
    setBusy(true);
    try {
      await api(`/admin/billing/payments/${refund.id}/refund`, {
        method: "POST",
        body: { amount_cents: Number(form.amount_cents), reason: form.reason },
      });
      ctx.toast("Refund requested. A second approver must approve it.", "ok");
      setRefund(null);
      reload();
      ctx.reload();
    } catch (e: any) {
      setErr(e.message || "Could not request refund");
    } finally {
      setBusy(false);
    }
  };
  return (
    <>
      <ResourceTable
        name="payments"
        ctx={ctx}
        rowActions={(row, _reload) =>
          ctx.meta.permissions["billing.refund"] &&
          ["succeeded", "partially_refunded"].includes(row.status) ? (
            <button
              className="btn btn-sm btn-danger"
              onClick={() => {
                setForm({ amount_cents: String(row.amount_cents), reason: "" });
                setErr("");
                setRefund(row);
              }}
            >
              Refund
            </button>
          ) : null
        }
      />
      {refund && (
        <Modal
          title="Request refund"
          subtitle={`${refund.reference} · ${fmtMoney(refund.amount_cents)} ${refund.currency}`}
          onClose={() => setRefund(null)}
          footer={
            <>
              <button className="btn" onClick={() => setRefund(null)}>
                Cancel
              </button>
              <button
                className="btn btn-primary"
                disabled={busy}
                onClick={() => save(() => ctx.reload())}
              >
                {busy ? "Submitting…" : "Request refund"}
              </button>
            </>
          }
        >
          {err && <div className="form-error">{err}</div>}
          <div className="notice warn" style={{ marginBottom: 10 }}>
            Refunds need approval from another staff member before they execute.
          </div>
          <div className="form-grid">
            <div className="field">
              <label>
                Amount (cents)<span className="req">*</span>
              </label>
              <input
                type="number"
                min={1}
                max={refund.amount_cents}
                value={form.amount_cents}
                onChange={(e) => setForm({ ...form, amount_cents: e.target.value })}
              />
            </div>
            <div className="field full">
              <label>
                Reason<span className="req">*</span>
              </label>
              <textarea
                value={form.reason}
                onChange={(e) => setForm({ ...form, reason: e.target.value })}
              />
            </div>
          </div>
        </Modal>
      )}
    </>
  );
}

/* ------------------------------------------------------------------- Finance */
export function FinancePage({ ctx }: { ctx: AppCtx }) {
  const initial = ctx.params.get("tab") || "summary";
  const [active, setActive] = useState(initial);
  const tabs = [
    { id: "summary", label: "Summary" },
    { id: "expenses", label: "Expenses" },
    { id: "budgets", label: "Budgets" },
  ];
  const change = (id: string) => {
    setActive(id);
    ctx.setParams({ tab: id === "summary" ? null : id });
  };
  const decide = async (row: any, decision: string, reload: () => void) => {
    const ok = await ctx.confirm(
      `${titleCase(decision)} expense?`,
      `${row.title} — ${fmtMoney(row.amount_cents)}. You cannot approve an expense you created.`,
      titleCase(decision),
    );
    if (!ok) return;
    try {
      await api(`/admin/finance/expenses/${row.id}/decide`, {
        method: "POST",
        body: { decision, note: "" },
      });
      ctx.toast("Expense updated", "ok");
      reload();
      ctx.reload();
    } catch (e: any) {
      ctx.toast(e.message, "bad");
    }
  };
  return (
    <>
      <PageHeader
        title="Internal company finance"
        subtitle="Company revenue, operating expenses and budgets. Separate from customer billing."
      />
      {!ctx.meta.permissions["finance.read"] ? (
        <Locked perm="finance.read" />
      ) : (
        <>
          <Tabs tabs={tabs} active={active} onChange={change} />
          {active === "summary" && <FinanceSummary ctx={ctx} />}
          {active === "expenses" && (
            <ResourceTable
              name="expenses"
              ctx={ctx}
              rowActions={(row, reload) =>
                ctx.meta.permissions["finance.approve"] &&
                ["pending", "approved"].includes(row.status) ? (
                  <>
                    {row.status === "pending" && (
                      <button className="btn btn-sm" onClick={() => decide(row, "approve", reload)}>
                        Approve
                      </button>
                    )}
                    {row.status === "pending" && (
                      <button
                        className="btn btn-sm btn-danger"
                        onClick={() => decide(row, "reject", reload)}
                      >
                        Reject
                      </button>
                    )}
                    {row.status === "approved" && (
                      <button className="btn btn-sm" onClick={() => decide(row, "paid", reload)}>
                        Mark paid
                      </button>
                    )}
                  </>
                ) : null
              }
            />
          )}
          {active === "budgets" && <ResourceTable name="budgets" ctx={ctx} />}
        </>
      )}
    </>
  );
}
function FinanceSummary({ ctx }: { ctx: AppCtx }) {
  const {
    data: ov,
    loading,
    error,
    reload,
  } = useAsync<any>(() => api("/admin/overview"), [ctx.refreshKey]);
  const budgets = useAsync<any>(() => api("/admin/resources/budgets?limit=100"), [ctx.refreshKey]);
  const revenue = Number(ov?.month_revenue_cents || 0) - Number(ov?.month_refunds_cents || 0);
  const expense = Number(ov?.month_expenses_cents || 0);
  return (
    <div className="stack">
      {error && <ErrorBox message={error} onRetry={reload} />}
      {loading && !ov ? (
        <Loading />
      ) : ov ? (
        <>
          <div className="grid grid-4">
            <Stat
              label="Revenue this month"
              value={fmtMoney(revenue)}
              sub="Payments minus completed refunds"
            />
            <Stat
              label="Expenses this month"
              value={fmtMoney(expense)}
              sub={`${ov.pending_expenses || 0} pending approval`}
            />
            <Stat
              label="Operating result"
              value={fmtMoney(revenue - expense)}
              tone={revenue - expense < 0 ? "bad" : "ok"}
              sub="Revenue minus approved or paid expenses"
            />
            <Stat
              label="Budget records"
              value={budgets.data?.total ?? 0}
              sub={`${fmtMoney((budgets.data?.items || []).reduce((a: number, b: any) => a + Number(b.amount_cents || 0), 0))} planned`}
            />
          </div>
          <div className="card">
            <div className="card-head">
              <h3>Budgets</h3>
              <span className="link" onClick={() => ctx.setParams({ tab: "budgets" })}>
                Manage budgets
              </span>
            </div>
            <div className="table-wrap">
              <table className="data">
                <thead>
                  <tr>
                    <th>Budget</th>
                    <th>Category</th>
                    <th>Period</th>
                    <th>Amount</th>
                    <th>Dates</th>
                  </tr>
                </thead>
                <tbody>
                  {(budgets.data?.items || []).length === 0 ? (
                    <tr>
                      <td colSpan={5}>
                        <div className="empty">No budgets yet.</div>
                      </td>
                    </tr>
                  ) : (
                    (budgets.data?.items || []).map((b: any) => (
                      <tr key={b.id}>
                        <td className="cell-main">{b.name}</td>
                        <td>{b.category}</td>
                        <td>{titleCase(b.period)}</td>
                        <td>{fmtMoney(b.amount_cents, b.currency)}</td>
                        <td className="small">
                          {b.starts_on ? fmtDateShort(b.starts_on) : "—"} →{" "}
                          {b.ends_on ? fmtDateShort(b.ends_on) : "—"}
                        </td>
                      </tr>
                    ))
                  )}
                </tbody>
              </table>
            </div>
          </div>
        </>
      ) : null}
    </div>
  );
}

/* ------------------------------------------------------------------- Support */
export function SupportPage({ ctx }: { ctx: AppCtx }) {
  if (!ctx.meta.permissions["support.read"])
    return (
      <>
        <PageHeader title="Customer support" subtitle="Support tickets and conversations." />
        <Locked perm="support.read" />
      </>
    );
  return <SupportPageInner ctx={ctx} />;
}
function SupportPageInner({ ctx }: { ctx: AppCtx }) {
  const ticketId = ctx.params.get("ticket");
  const [newOpen, setNewOpen] = useState(false);
  const [form, setForm] = useState<any>({
    subject: "",
    description: "",
    tenant_id: "",
    requester_name: "",
    requester_email: "",
    category: "general",
    priority: "normal",
    channel: "email",
  });
  const [orgs, setOrgs] = useState<{ id: string; label: string }[]>([]);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    api("/admin/options/organizations")
      .then(setOrgs)
      .catch(() => {});
  }, []);
  const create = async () => {
    setErr("");
    setBusy(true);
    try {
      await api("/admin/resources/tickets", {
        method: "POST",
        body: { ...form, tenant_id: form.tenant_id || null },
      });
      ctx.toast("Ticket created", "ok");
      setNewOpen(false);
      setForm({
        subject: "",
        description: "",
        tenant_id: "",
        requester_name: "",
        requester_email: "",
        category: "general",
        priority: "normal",
        channel: "email",
      });
      ctx.reload();
    } catch (e: any) {
      setErr(e.message || "Could not create ticket");
    } finally {
      setBusy(false);
    }
  };
  return (
    <>
      <PageHeader
        title="Customer support"
        subtitle="Tickets, assignment, priorities, SLA targets, escalations and customer conversations."
        actions={
          ctx.meta.permissions["support.manage"] ? (
            <button
              className="btn btn-primary"
              onClick={() => {
                setErr("");
                setNewOpen(true);
              }}
            >
              + New ticket
            </button>
          ) : undefined
        }
      />
      <ResourceTable
        key={"tickets-" + (ctx.refreshKey || 0)}
        name="tickets"
        ctx={ctx}
        hideNew
        onRow={(row) => ctx.setParams({ ticket: row.id })}
        filters={["status", "priority", "category", "channel"]}
      />
      {newOpen && (
        <Modal
          title="New support ticket"
          size="wide"
          onClose={() => setNewOpen(false)}
          footer={
            <>
              <button className="btn" onClick={() => setNewOpen(false)}>
                Cancel
              </button>
              <button className="btn btn-primary" disabled={busy} onClick={create}>
                {busy ? "Creating…" : "Create ticket"}
              </button>
            </>
          }
        >
          {err && <div className="form-error">{err}</div>}
          <div className="form-grid">
            <div className="field full">
              <label>
                Subject<span className="req">*</span>
              </label>
              <input
                value={form.subject}
                onChange={(e) => setForm({ ...form, subject: e.target.value })}
              />
            </div>
            <div className="field full">
              <label>Description</label>
              <textarea
                value={form.description}
                onChange={(e) => setForm({ ...form, description: e.target.value })}
              />
            </div>
            <div className="field">
              <label>Organization</label>
              <select
                value={form.tenant_id}
                onChange={(e) => setForm({ ...form, tenant_id: e.target.value })}
              >
                <option value="">—</option>
                {orgs.map((o) => (
                  <option key={o.id} value={o.id}>
                    {o.label}
                  </option>
                ))}
              </select>
            </div>
            <div className="field">
              <label>Category</label>
              <select
                value={form.category}
                onChange={(e) => setForm({ ...form, category: e.target.value })}
              >
                {["general", "billing", "technical", "account", "security", "feature"].map((x) => (
                  <option key={x} value={x}>
                    {titleCase(x)}
                  </option>
                ))}
              </select>
            </div>
            <div className="field">
              <label>Requester name</label>
              <input
                value={form.requester_name}
                onChange={(e) => setForm({ ...form, requester_name: e.target.value })}
              />
            </div>
            <div className="field">
              <label>Requester email</label>
              <input
                type="email"
                value={form.requester_email}
                onChange={(e) => setForm({ ...form, requester_email: e.target.value })}
              />
            </div>
            <div className="field">
              <label>Priority</label>
              <select
                value={form.priority}
                onChange={(e) => setForm({ ...form, priority: e.target.value })}
              >
                {["low", "normal", "high", "urgent"].map((x) => (
                  <option key={x} value={x}>
                    {titleCase(x)}
                  </option>
                ))}
              </select>
            </div>
            <div className="field">
              <label>Channel</label>
              <select
                value={form.channel}
                onChange={(e) => setForm({ ...form, channel: e.target.value })}
              >
                {["email", "in_app", "phone"].map((x) => (
                  <option key={x} value={x}>
                    {titleCase(x)}
                  </option>
                ))}
              </select>
            </div>
          </div>
        </Modal>
      )}
      {ticketId && (
        <TicketDetail
          ctx={ctx}
          ticketId={ticketId}
          onClose={() => ctx.setParams({ ticket: null })}
        />
      )}
    </>
  );
}

function TicketDetail({
  ctx,
  ticketId,
  onClose,
}: {
  ctx: AppCtx;
  ticketId: string;
  onClose: () => void;
}) {
  const [ticket, setTicket] = useState<any>(null);
  const [messages, setMessages] = useState<any[]>([]);
  const [conversationAccess, setConversationAccess] = useState(true);
  const [staff, setStaff] = useState<{ id: string; label: string }[]>([]);
  const [body, setBody] = useState("");
  const [internal, setInternal] = useState(true);
  const [authorType, setAuthorType] = useState("staff");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const [assignee, setAssignee] = useState("");
  const [status, setStatus] = useState("");
  const [note, setNote] = useState("");
  const [escalateOpen, setEscalateOpen] = useState(false);
  const [esc, setEsc] = useState({ reason: "", priority: "high" });
  const load = async () => {
    try {
      const [tk, ms] = await Promise.all([
        api(`/admin/resources/tickets/${ticketId}`),
        api(`/admin/support/tickets/${ticketId}/messages`),
      ]);
      setTicket(tk);
      setMessages(ms.items || []);
      setConversationAccess(!!ms.conversation_access);
      setAssignee(tk.assignee_id || "");
      setStatus(tk.status || "open");
    } catch (e: any) {
      setErr(e.message || "Could not load ticket");
    }
  };
  useEffect(() => {
    load();
    api("/admin/options/staff")
      .then(setStaff)
      .catch(() => {}); // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [ticketId]);
  const canManage = !!ctx.meta.permissions["support.manage"];
  const canEscalate = !!ctx.meta.permissions["support.escalate"];
  const send = async () => {
    if (!body.trim()) return;
    setErr("");
    setBusy(true);
    try {
      await api(`/admin/support/tickets/${ticketId}/messages`, {
        method: "POST",
        body: {
          body,
          internal: authorType === "customer" ? false : internal,
          author_type: authorType,
          author_name: authorType === "customer" ? ticket?.requester_name || "Customer" : "",
        },
      });
      setBody("");
      await load();
      ctx.reload();
    } catch (e: any) {
      setErr(e.message || "Could not send");
    } finally {
      setBusy(false);
    }
  };
  const assign = async () => {
    setErr("");
    setBusy(true);
    try {
      await api(`/admin/support/tickets/${ticketId}/assign`, {
        method: "POST",
        body: { assignee_id: assignee },
      });
      ctx.toast("Ticket assigned", "ok");
      await load();
    } catch (e: any) {
      setErr(e.message);
    } finally {
      setBusy(false);
    }
  };
  const changeStatus = async () => {
    setErr("");
    setBusy(true);
    try {
      await api(`/admin/support/tickets/${ticketId}/status`, {
        method: "POST",
        body: { status, note },
      });
      ctx.toast("Ticket status updated", "ok");
      setNote("");
      await load();
      ctx.reload();
    } catch (e: any) {
      setErr(e.message);
    } finally {
      setBusy(false);
    }
  };
  const escalate = async () => {
    setErr("");
    setBusy(true);
    try {
      await api(`/admin/support/tickets/${ticketId}/escalate`, { method: "POST", body: esc });
      ctx.toast("Ticket escalated", "ok");
      setEscalateOpen(false);
      await load();
    } catch (e: any) {
      setErr(e.message);
    } finally {
      setBusy(false);
    }
  };
  return (
    <Modal
      title={ticket ? `${ticket.number} — ${ticket.subject}` : "Ticket"}
      subtitle={
        ticket
          ? `${ticket.requester_name || "Customer"} ${ticket.requester_email ? "· " + ticket.requester_email : ""}`
          : ""
      }
      size="xwide"
      onClose={onClose}
    >
      {err && <div className="form-error">{err}</div>}
      {!ticket && !err ? (
        <Loading />
      ) : ticket ? (
        <div className="stack">
          <div className="detail-top">
            <div className="pill-row">
              <Badge>{ticket.status}</Badge>
              <Badge>{ticket.priority}</Badge>
              {ticket.escalated && <Badge tone="bad">escalated</Badge>}
              <Badge>{ticket.category}</Badge>
              <Badge>{ticket.channel}</Badge>
              {ticket.sla_due_at && (
                <Badge
                  tone={
                    new Date(ticket.sla_due_at).getTime() < Date.now() &&
                    !["resolved", "closed"].includes(ticket.status)
                      ? "bad"
                      : ""
                  }
                >
                  SLA {fmtDate(ticket.sla_due_at)}
                </Badge>
              )}
            </div>
            {canEscalate && !["resolved", "closed"].includes(ticket.status) && (
              <button
                className="btn btn-sm btn-danger"
                onClick={() => {
                  setEsc({ reason: "", priority: "high" });
                  setEscalateOpen(true);
                }}
              >
                Escalate
              </button>
            )}
          </div>
          <p className="pre small">{ticket.description || "No description."}</p>
          {ticket.escalation_reason && (
            <div className="notice warn">Escalated: {ticket.escalation_reason}</div>
          )}
          {canManage && (
            <div className="split">
              <div className="card card-pad">
                <div className="section-title" style={{ marginTop: 0 }}>
                  Assignment
                </div>
                <div className="row">
                  <select
                    value={assignee}
                    onChange={(e) => setAssignee(e.target.value)}
                    style={{ flex: 1 }}
                  >
                    <option value="">Unassigned</option>
                    {staff.map((s) => (
                      <option key={s.id} value={s.id}>
                        {s.label}
                      </option>
                    ))}
                  </select>
                  <button className="btn btn-sm btn-primary" disabled={busy} onClick={assign}>
                    Assign
                  </button>
                </div>
                <div className="small muted" style={{ marginTop: 7 }}>
                  Current: {staff.find((s) => s.id === ticket.assignee_id)?.label || "Unassigned"}
                </div>
              </div>
              <div className="card card-pad">
                <div className="section-title" style={{ marginTop: 0 }}>
                  Status
                </div>
                <div className="row">
                  <select
                    value={status}
                    onChange={(e) => setStatus(e.target.value)}
                    style={{ width: 140 }}
                  >
                    {["open", "pending", "in_progress", "resolved", "closed"].map((x) => (
                      <option key={x} value={x}>
                        {titleCase(x)}
                      </option>
                    ))}
                  </select>
                  <input
                    style={{ flex: 1 }}
                    placeholder="Status note (optional)"
                    value={note}
                    onChange={(e) => setNote(e.target.value)}
                  />
                  <button className="btn btn-sm btn-primary" disabled={busy} onClick={changeStatus}>
                    Update
                  </button>
                </div>
              </div>
            </div>
          )}
          <div className="section-title">Conversation and internal notes</div>
          {!conversationAccess && (
            <div className="notice warn">
              You can view internal notes only. Reading customer conversations needs the{" "}
              <strong className="mono">support.conversations.read</strong> permission, and those
              reads are audited.
            </div>
          )}
          <div className="msg-list">
            {messages.length === 0 && <div className="empty">No messages yet.</div>}
            {messages.map((m: any) => (
              <div
                key={m.id}
                className={`msg ${m.internal ? "internal" : m.author_type === "customer" ? "customer" : ""}`}
              >
                <div className="msg-meta">
                  <strong>{m.author_name || m.author_type}</strong>
                  <Badge tone={m.internal ? "warn" : m.author_type === "customer" ? "info" : ""}>
                    {m.internal ? "internal note" : m.author_type}
                  </Badge>
                  <span>{fmtDate(m.created_at)}</span>
                </div>
                <div className="msg-body">{m.body}</div>
              </div>
            ))}
          </div>
          {canManage && (
            <div className="card card-pad">
              <div className="row" style={{ marginBottom: 8 }}>
                <select
                  value={authorType}
                  onChange={(e) => setAuthorType(e.target.value)}
                  style={{ width: 170 }}
                >
                  <option value="staff">Staff reply</option>
                  <option value="customer">Customer message</option>
                  <option value="system">System note</option>
                </select>
                {authorType !== "customer" && (
                  <label className="row small" style={{ gap: 5 }}>
                    <input
                      type="checkbox"
                      style={{ width: "auto" }}
                      checked={internal}
                      onChange={(e) => setInternal(e.target.checked)}
                    />{" "}
                    Internal note only
                  </label>
                )}
                {authorType === "customer" && (
                  <span className="muted small">
                    Customer messages are conversations and need conversation permission.
                  </span>
                )}
              </div>
              <textarea
                value={body}
                onChange={(e) => setBody(e.target.value)}
                placeholder={
                  internal && authorType !== "customer"
                    ? "Internal note visible to staff…"
                    : "Write message…"
                }
              />
              <div className="action-row" style={{ marginTop: 8 }}>
                <button
                  className="btn btn-primary btn-sm"
                  disabled={busy || !body.trim()}
                  onClick={send}
                >
                  {busy ? "Sending…" : "Add message"}
                </button>
              </div>
            </div>
          )}
        </div>
      ) : null}
      {escalateOpen && (
        <Modal
          title="Escalate ticket"
          subtitle={ticket?.number}
          onClose={() => setEscalateOpen(false)}
          footer={
            <>
              <button className="btn" onClick={() => setEscalateOpen(false)}>
                Cancel
              </button>
              <button className="btn btn-danger" disabled={busy} onClick={escalate}>
                {busy ? "Escalating…" : "Escalate"}
              </button>
            </>
          }
        >
          <div className="stack">
            <div className="field">
              <label>
                Reason<span className="req">*</span>
              </label>
              <textarea
                value={esc.reason}
                onChange={(e) => setEsc({ ...esc, reason: e.target.value })}
              />
            </div>
            <div className="field">
              <label>Priority</label>
              <select
                value={esc.priority}
                onChange={(e) => setEsc({ ...esc, priority: e.target.value })}
              >
                {["normal", "high", "urgent"].map((x) => (
                  <option key={x} value={x}>
                    {titleCase(x)}
                  </option>
                ))}
              </select>
            </div>
          </div>
        </Modal>
      )}
    </Modal>
  );
}

/* ------------------------------------------------------------------- Success */
function HealthPanel({ ctx }: { ctx: AppCtx }) {
  const [q, setQ] = useState("");
  const { data, loading, error, reload } = useAsync<any>(() => {
    const p = new URLSearchParams();
    if (q.trim()) p.set("q", q.trim());
    p.set("limit", "100");
    return api(`/admin/customers/organizations?${p}`);
  }, [q, ctx.refreshKey]);
  return (
    <div className="card">
      <div className="toolbar">
        <div className="search-input">
          <input
            placeholder="Search organizations…"
            value={q}
            onChange={(e) => setQ(e.target.value)}
          />
        </div>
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
              <th>Health</th>
              <th>Onboarding</th>
              <th>Plan</th>
              <th>Members</th>
              <th>Open tickets</th>
              <th>Created</th>
            </tr>
          </thead>
          <tbody>
            {loading && !data ? (
              <tr>
                <td colSpan={7}>
                  <div className="empty">Loading…</div>
                </td>
              </tr>
            ) : (data?.items || []).length === 0 ? (
              <tr>
                <td colSpan={7}>
                  <div className="empty">No organizations.</div>
                </td>
              </tr>
            ) : (
              (data?.items || []).map((o: any) => (
                <tr
                  key={o.id}
                  className="clickable"
                  onClick={() => ctx.navigate(`/customers?org=${o.id}`)}
                >
                  <td>
                    <div className="cell-main">{o.name}</div>
                    <div className="cell-sub">{o.primary_contact || o.billing_email || o.slug}</div>
                  </td>
                  <td>
                    <Badge>{o.health}</Badge>
                  </td>
                  <td>{titleCase(o.onboarding_stage)}</td>
                  <td>{o.plan_name || "—"}</td>
                  <td>{o.member_count}</td>
                  <td>—</td>
                  <td className="small">{fmtDateShort(o.created_at)}</td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
export function SuccessPage({ ctx }: { ctx: AppCtx }) {
  const initial = ctx.params.get("tab") || "health";
  const [active, setActive] = useState(initial);
  const tabs = [
    { id: "health", label: "Customer health" },
    { id: "tasks", label: "Success tasks" },
    { id: "feedback", label: "Feedback" },
  ];
  useEffect(() => {
    const p = ctx.params.get("tab");
    if (p) setActive(p); // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [ctx.path]);
  const change = (id: string) => {
    setActive(id);
    ctx.setParams({ tab: id === "health" ? null : id });
  };
  if (!ctx.meta.permissions["success.read"])
    return (
      <>
        <PageHeader
          title="Customer success"
          subtitle="Customer onboarding, health and retention."
        />
        <Locked perm="success.read" />
      </>
    );
  return (
    <>
      <PageHeader
        title="Customer success"
        subtitle="Customer health, onboarding progress, success tasks and feedback."
      />
      <Tabs tabs={tabs} active={active} onChange={change} />
      {active === "health" && <HealthPanel ctx={ctx} />}
      {active === "tasks" && <ResourceTable name="success_tasks" ctx={ctx} />}
      {active === "feedback" && <ResourceTable name="feedback" ctx={ctx} />}
    </>
  );
}
