"use client";

import React, { useEffect, useState } from "react";
import { api, downloadExport } from "../lib/api";
import {
  AppCtx,
  Badge,
  ErrorBox,
  fmtDate,
  fmtDateShort,
  fmtMoney,
  fmtNumber,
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

/* ------------------------------------------------------------------------ AI */
export function AIPage({ ctx }: { ctx: AppCtx }) {
  const tabs = [
    { id: "overview", label: "Overview" },
    { id: "providers", label: "Providers" },
    { id: "models", label: "Models" },
    { id: "agents", label: "Agents" },
    { id: "versions", label: "Agent versions" },
    { id: "executions", label: "Executions" },
    { id: "usage", label: "Usage and cost" },
    { id: "policies", label: "Governance policies" },
  ];
  const initial = ctx.params.get("tab");
  const [active, setActive] = useState(
    initial && tabs.some((t) => t.id === initial) ? initial : "overview",
  );
  useEffect(() => {
    const p = ctx.params.get("tab");
    if (p && tabs.some((t) => t.id === p)) setActive(p); // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [ctx.path]);
  const change = (id: string) => {
    setActive(id);
    ctx.setParams({ tab: id === "overview" ? null : id });
  };
  return (
    <>
      <PageHeader
        title="AI and agent operations"
        subtitle="Providers, models, agent registry, executions, usage cost and AI governance."
      />
      <Tabs
        tabs={tabs.map((t) => ({ id: t.id, label: t.label }))}
        active={active}
        onChange={change}
      />
      {active === "overview" && <AIOverview ctx={ctx} />}
      {active === "providers" && <ProvidersPanel ctx={ctx} />}
      {active === "models" && <ResourceTable name="ai_models" ctx={ctx} />}
      {active === "agents" && <AgentsPanel ctx={ctx} />}
      {active === "versions" && <ResourceTable name="agent_versions" ctx={ctx} />}
      {active === "executions" && <ResourceTable name="agent_executions" ctx={ctx} />}
      {active === "usage" && <ResourceTable name="ai_usage" ctx={ctx} />}
      {active === "policies" && <ResourceTable name="ai_policies" ctx={ctx} />}
    </>
  );
}

function AIOverview({ ctx }: { ctx: AppCtx }) {
  if (!ctx.meta.permissions["ai.read"]) return <Locked perm="ai.read" />;
  return <AIOverviewInner ctx={ctx} />;
}
function AIOverviewInner({ ctx }: { ctx: AppCtx }) {
  const { data, loading, error, reload } = useAsync<any>(
    () => api("/admin/ai/overview"),
    [ctx.refreshKey],
  );
  if (error) return <ErrorBox message={error} onRetry={reload} />;
  if (loading && !data) return <Loading />;
  const s = data?.summary || {};
  const maxCost = Math.max(
    1,
    ...(data?.by_provider || []).map((p: any) => Number(p.cost_cents || 0)),
  );
  const maxOrg = Math.max(
    1,
    ...(data?.by_organization || []).map((p: any) => Number(p.cost_cents || 0)),
  );
  const maxDaily = Math.max(1, ...(data?.daily || []).map((p: any) => Number(p.cost_cents || 0)));
  return (
    <div className="stack">
      <div className="grid grid-4">
        <Stat
          label="Active providers"
          value={s.active_providers ?? 0}
          sub={`${s.available_models ?? 0} available models`}
        />
        <Stat
          label="Active agents"
          value={s.active_agents ?? 0}
          sub={`${s.failed_executions ?? 0} failed executions recorded`}
        />
        <Stat
          label="Month tokens"
          value={fmtNumber(Number(s.month_input_tokens || 0) + Number(s.month_output_tokens || 0))}
          sub={`${fmtNumber(s.month_input_tokens)} in · ${fmtNumber(s.month_output_tokens)} out`}
        />
        <Stat
          label="Month AI cost"
          value={fmtMoney(s.month_cost_cents || 0)}
          sub={`${fmtMoney(s.total_cost_cents || 0)} total recorded`}
        />
      </div>
      <div className="grid grid-2">
        <div className="card">
          <div className="card-head">
            <h3>Cost by provider</h3>
          </div>
          <div className="card-pad">
            {(data?.by_provider || []).length === 0 ? (
              <div className="empty">No recorded usage yet.</div>
            ) : (
              (data?.by_provider || []).map((p: any) => (
                <div className="bar-row" key={p.name}>
                  <div className="b-label">{p.name}</div>
                  <div className="b-track">
                    <div className="progress">
                      <span
                        style={{ width: `${Math.max(3, (Number(p.cost_cents) / maxCost) * 100)}%` }}
                      />
                    </div>
                  </div>
                  <div className="b-val">{fmtMoney(p.cost_cents)}</div>
                </div>
              ))
            )}
          </div>
        </div>
        <div className="card">
          <div className="card-head">
            <h3>Cost by organization</h3>
          </div>
          <div className="card-pad">
            {(data?.by_organization || []).length === 0 ? (
              <div className="empty">No organization usage recorded.</div>
            ) : (
              (data?.by_organization || []).map((p: any) => (
                <div className="bar-row" key={p.name}>
                  <div className="b-label">{p.name}</div>
                  <div className="b-track">
                    <div className="progress">
                      <span
                        style={{ width: `${Math.max(3, (Number(p.cost_cents) / maxOrg) * 100)}%` }}
                      />
                    </div>
                  </div>
                  <div className="b-val">{fmtMoney(p.cost_cents)}</div>
                </div>
              ))
            )}
          </div>
        </div>
      </div>
      <div className="card">
        <div className="card-head">
          <h3>Agent execution performance</h3>
          <span className="hint">Failed and completed runs</span>
        </div>
        <div className="table-wrap">
          <table className="data">
            <thead>
              <tr>
                <th>Agent</th>
                <th>Executions</th>
                <th>Failed</th>
                <th>Cost</th>
              </tr>
            </thead>
            <tbody>
              {(data?.by_agent || []).length === 0 ? (
                <tr>
                  <td colSpan={4}>
                    <div className="empty">No agent executions recorded.</div>
                  </td>
                </tr>
              ) : (
                (data?.by_agent || []).map((a: any) => (
                  <tr key={a.agent_key}>
                    <td className="cell-main mono">{a.agent_key}</td>
                    <td>{a.executions}</td>
                    <td>{a.failed ? <Badge tone="bad">{a.failed}</Badge> : "0"}</td>
                    <td>{fmtMoney(a.cost_cents)}</td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>
      <div className="card">
        <div className="card-head">
          <h3>Recent failed executions</h3>
        </div>
        <div className="table-wrap">
          <table className="data">
            <thead>
              <tr>
                <th>Time</th>
                <th>Agent</th>
                <th>Feature</th>
                <th>Error</th>
              </tr>
            </thead>
            <tbody>
              {(data?.failed_executions || []).length === 0 ? (
                <tr>
                  <td colSpan={4}>
                    <div className="empty">No failed executions.</div>
                  </td>
                </tr>
              ) : (
                (data?.failed_executions || []).map((e: any) => (
                  <tr key={e.id}>
                    <td className="small nowrap">{fmtDate(e.created_at)}</td>
                    <td className="mono">{e.agent_key}</td>
                    <td>{e.feature || "—"}</td>
                    <td className="small">{e.error || e.summary}</td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>
      <div className="card">
        <div className="card-head">
          <h3>Last 30 days</h3>
        </div>
        <div className="card-pad">
          {(data?.daily || []).map((d: any) => (
            <div className="bar-row" key={d.day}>
              <div className="b-label mono">{d.day}</div>
              <div className="b-track">
                <div className="progress">
                  <span
                    style={{ width: `${Math.max(1, (Number(d.cost_cents) / maxDaily) * 100)}%` }}
                  />
                </div>
              </div>
              <div className="b-val">{fmtMoney(d.cost_cents)}</div>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}

function ProvidersPanel({ ctx }: { ctx: AppCtx }) {
  const [target, setTarget] = useState<any>(null);
  const [key, setKey] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const canSecret = !!ctx.meta.permissions["ai.secrets.manage"];
  const save = async (reload: () => void) => {
    setErr("");
    setBusy(true);
    try {
      const r = await api(`/admin/ai/providers/${target.id}/secret`, {
        method: "POST",
        body: { api_key: key },
      });
      ctx.toast(`Credential stored (ends ${r.key_last4})`, "ok");
      setTarget(null);
      setKey("");
      reload();
    } catch (e: any) {
      setErr(e.message || "Could not store credential");
    } finally {
      setBusy(false);
    }
  };
  return (
    <>
      <div className="notice" style={{ marginBottom: 12 }}>
        Provider credentials are encrypted at rest and never returned by the API. Only the last four
        characters are shown.
      </div>
      <ResourceTable
        name="ai_providers"
        ctx={ctx}
        rowActions={(row, _reload) =>
          canSecret ? (
            <button
              className="btn btn-sm"
              onClick={() => {
                setTarget(row);
                setKey("");
                setErr("");
              }}
            >
              Set credential
            </button>
          ) : null
        }
      />
      {target && (
        <Modal
          title={`Set credential: ${target.name}`}
          subtitle="The secret is write-only. It is encrypted and masked on read."
          onClose={() => setTarget(null)}
          footer={
            <>
              <button className="btn" onClick={() => setTarget(null)}>
                Cancel
              </button>
              <button
                className="btn btn-primary"
                disabled={busy || key.length < 8}
                onClick={() => save(() => ctx.reload())}
              >
                {busy ? "Saving…" : "Store credential"}
              </button>
            </>
          }
        >
          {err && <div className="form-error">{err}</div>}
          <div className="field">
            <label>
              API key<span className="req">*</span>
            </label>
            <input
              type="password"
              value={key}
              onChange={(e) => setKey(e.target.value)}
              autoComplete="off"
              placeholder="Paste provider API key"
            />
          </div>
          <div className="small muted" style={{ marginTop: 8 }}>
            This action is audited and logged as a security event. Old credentials are replaced.
          </div>
        </Modal>
      )}
    </>
  );
}

function AgentsPanel({ ctx }: { ctx: AppCtx }) {
  const [modal, setModal] = useState<{ row: any; mode: "deploy" | "rollback" } | null>(null);
  const [versions, setVersions] = useState<any[]>([]);
  const [version, setVersion] = useState("");
  const [note, setNote] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const open = async (row: any, mode: "deploy" | "rollback") => {
    setModal({ row, mode });
    setErr("");
    setNote("");
    setVersion("");
    try {
      const r = await api(`/admin/resources/agent_versions?agent_id=${row.id}&limit=100`);
      setVersions(r.items || []);
      const cur = (r.items || []).find(
        (v: any) => Number(v.version) === Number(row.current_version),
      );
      setVersion(cur ? String(cur.version) : r.items?.[0] ? String(r.items[0].version) : "");
    } catch {
      setVersions([]);
    }
  };
  const save = async (reload: () => void) => {
    if (!modal) return;
    setErr("");
    setBusy(true);
    try {
      await api(`/admin/ai/agents/${modal.row.id}/${modal.mode}`, {
        method: "POST",
        body: { version: Number(version), note },
      });
      ctx.toast(modal.mode === "deploy" ? "Agent deployed" : "Agent rolled back", "ok");
      setModal(null);
      reload();
    } catch (e: any) {
      setErr(e.message || "Could not update agent");
    } finally {
      setBusy(false);
    }
  };
  return (
    <>
      <ResourceTable
        name="agents"
        ctx={ctx}
        rowActions={(row, _reload) =>
          ctx.meta.permissions["ai.manage"] ? (
            <>
              <button className="btn btn-sm" onClick={() => open(row, "deploy")}>
                Deploy
              </button>
              <button className="btn btn-sm" onClick={() => open(row, "rollback")}>
                Rollback
              </button>
            </>
          ) : null
        }
      />
      {modal && (
        <Modal
          title={`${modal.mode === "deploy" ? "Deploy" : "Roll back"} agent: ${modal.row.name}`}
          subtitle={`Current version ${modal.row.current_version} · ${modal.row.key}`}
          onClose={() => setModal(null)}
          footer={
            <>
              <button className="btn" onClick={() => setModal(null)}>
                Cancel
              </button>
              <button
                className="btn btn-primary"
                disabled={busy || !version}
                onClick={() => save(() => ctx.reload())}
              >
                {busy ? "Saving…" : modal.mode === "deploy" ? "Deploy version" : "Roll back"}
              </button>
            </>
          }
        >
          {err && <div className="form-error">{err}</div>}
          <div className="stack">
            <div className="field">
              <label>
                Target version<span className="req">*</span>
              </label>
              {versions.length > 0 ? (
                <select value={version} onChange={(e) => setVersion(e.target.value)}>
                  {versions.map((v: any) => (
                    <option key={v.id} value={String(v.version)}>
                      Version {v.version} — {v.change_note || "no note"} (
                      {fmtDateShort(v.created_at)})
                    </option>
                  ))}
                </select>
              ) : (
                <input
                  type="number"
                  value={version}
                  onChange={(e) => setVersion(e.target.value)}
                  placeholder="No saved versions; enter version number"
                />
              )}
            </div>
            <div className="field">
              <label>Note</label>
              <textarea value={note} onChange={(e) => setNote(e.target.value)} />
            </div>
            {modal.mode === "deploy" && (
              <div className="notice">
                Deploying sets this version active. The change is audited.
              </div>
            )}
          </div>
        </Modal>
      )}
    </>
  );
}

/* -------------------------------------------------------------------- Platform */
function VersionsPanel({ ctx }: { ctx: AppCtx }) {
  const [rt, setRt] = useState("");
  const { data, loading, error, reload } = useAsync<any>(
    () => api(`/admin/platform/versions${rt ? "?resource_type=" + rt : ""}`),
    [rt, ctx.refreshKey],
  );
  const canManage = !!ctx.meta.permissions["platform.manage"];
  const restore = async (v: any) => {
    const ok = await ctx.confirm(
      "Restore this configuration version?",
      `Restore ${v.resource_type} ${v.resource_id} to snapshot #${v.id}. The current state is saved in history first.`,
      "Restore",
    );
    if (!ok) return;
    try {
      await api(`/admin/platform/versions/${v.id}/restore`, { method: "POST" });
      ctx.toast("Configuration restored", "ok");
      reload();
    } catch (e: any) {
      ctx.toast(e.message, "bad");
    }
  };
  return (
    <div className="card">
      <div className="toolbar">
        <select className="filter-select" value={rt} onChange={(e) => setRt(e.target.value)}>
          <option value="">All configuration types</option>
          <option value="feature_flags">Feature flags</option>
          <option value="platform_settings">Platform settings</option>
          <option value="announcements">Announcements</option>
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
              <th>Version</th>
              <th>Type</th>
              <th>Record</th>
              <th>Note</th>
              <th>Changed by</th>
              <th>Time</th>
              <th>Snapshot</th>
              <th></th>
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
                  <div className="empty">
                    No configuration history yet. Create or edit a feature flag or platform setting
                    to record a version.
                  </div>
                </td>
              </tr>
            ) : (
              (data?.items || []).map((v: any) => (
                <tr key={v.id}>
                  <td className="mono">#{v.id}</td>
                  <td>{titleCase(v.resource_type)}</td>
                  <td className="mono">{v.resource_id}</td>
                  <td>{v.note}</td>
                  <td>
                    {v.changed_by_name}
                    <div className="cell-sub">{v.changed_by_email}</div>
                  </td>
                  <td className="small nowrap">{fmtDate(v.changed_at)}</td>
                  <td>
                    <span className="mono cell-clip" title={JSON.stringify(v.snapshot)}>
                      {JSON.stringify(v.snapshot)}
                    </span>
                  </td>
                  <td>
                    {canManage && (
                      <button className="btn btn-sm" onClick={() => restore(v)}>
                        Restore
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

export function PlatformPage({ ctx }: { ctx: AppCtx }) {
  const tabs = [
    { id: "flags", label: "Feature flags" },
    { id: "settings", label: "Platform settings" },
    { id: "localization", label: "Countries, currencies, languages" },
    { id: "integrations", label: "Integrations" },
    { id: "versions", label: "Configuration history" },
  ];
  const initial = ctx.params.get("tab");
  const [active, setActive] = useState(
    initial && tabs.some((t) => t.id === initial) ? initial : "flags",
  );
  useEffect(() => {
    const p = ctx.params.get("tab");
    if (p && tabs.some((t) => t.id === p)) setActive(p); // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [ctx.path]);
  const change = (id: string) => {
    setActive(id);
    ctx.setParams({ tab: id === "flags" ? null : id });
  };
  const checkIntegration = async (row: any, reload: () => void) => {
    try {
      const r = await api(`/admin/platform/integrations/${row.id}/check`, { method: "POST" });
      ctx.toast(
        `Integration ${row.name}: ${r.status}${r.last_error ? " — " + r.last_error : ""}`,
        r.status === "connected" ? "ok" : "bad",
      );
      reload();
    } catch (e: any) {
      ctx.toast(e.message, "bad");
    }
  };
  return (
    <>
      <PageHeader
        title="Platform configuration"
        subtitle="Modules, feature flags, platform settings, localization, integrations and versioned rollback."
      />
      <Tabs tabs={tabs} active={active} onChange={change} />
      {active === "flags" && <ResourceTable name="feature_flags" ctx={ctx} />}
      {active === "settings" && <ResourceTable name="platform_settings" ctx={ctx} />}
      {active === "localization" && <ResourceTable name="localization_items" ctx={ctx} />}
      {active === "integrations" && (
        <ResourceTable
          name="integrations"
          ctx={ctx}
          rowActions={(row, reload) =>
            ctx.meta.permissions["platform.manage"] ? (
              <button className="btn btn-sm" onClick={() => checkIntegration(row, reload)}>
                Check now
              </button>
            ) : null
          }
        />
      )}
      {active === "versions" && <VersionsPanel ctx={ctx} />}
    </>
  );
}

/* ----------------------------------------------------------------- Engineering */
function JobsPanel({ ctx }: { ctx: AppCtx }) {
  const { data, loading, error, reload } = useAsync<any>(
    () => api("/admin/ops/jobs"),
    [ctx.refreshKey],
  );
  const counts = data?.counts || [];
  const get = (s: string) => Number(counts.find((c: any) => c.status === s)?.count || 0);
  return (
    <div className="stack">
      {error && <ErrorBox message={error} onRetry={reload} />}
      <div className="grid grid-4">
        <Stat
          label="Pending"
          value={get("pending")}
          sub={`${Number(data?.queue?.[0]?.due || 0)} due now`}
        />
        <Stat label="Sent" value={get("sent")} />
        <Stat label="Failed" value={get("failed")} tone={get("failed") ? "bad" : "ok"} />
        <Stat label="Dead" value={get("dead")} tone={get("dead") ? "bad" : "ok"} />
      </div>
      <div className="card">
        <div className="card-head">
          <h3>Failed and dead outbox jobs</h3>
          <button className="btn btn-sm" onClick={reload}>
            Refresh
          </button>
        </div>
        <div className="table-wrap">
          <table className="data">
            <thead>
              <tr>
                <th>Job</th>
                <th>Kind</th>
                <th>Status</th>
                <th>Attempts</th>
                <th>Last error</th>
                <th>Available</th>
              </tr>
            </thead>
            <tbody>
              {loading && !data ? (
                <tr>
                  <td colSpan={6}>
                    <div className="empty">Loading…</div>
                  </td>
                </tr>
              ) : (data?.failed || []).length === 0 ? (
                <tr>
                  <td colSpan={6}>
                    <div className="empty">No failed background jobs.</div>
                  </td>
                </tr>
              ) : (
                (data?.failed || []).map((j: any) => (
                  <tr key={j.id}>
                    <td className="mono">{String(j.id).slice(0, 8)}</td>
                    <td>{j.kind}</td>
                    <td>
                      <Badge>{j.status}</Badge>
                    </td>
                    <td>{j.attempts}</td>
                    <td className="small">{j.last_error || "—"}</td>
                    <td className="small">{fmtDate(j.available_at)}</td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>
      <div className="notice">
        This view reads the real Flow outbox queue. Retry and recovery stay with the Flow worker to
        keep one owner for delivery.
      </div>
    </div>
  );
}

export function EngineeringPage({ ctx }: { ctx: AppCtx }) {
  const tabs = [
    { id: "services", label: "Services" },
    { id: "deployments", label: "Deployments" },
    { id: "incidents", label: "Incidents" },
    { id: "updates", label: "Incident updates" },
    { id: "jobs", label: "Background jobs" },
  ];
  const initial = ctx.params.get("tab");
  const [active, setActive] = useState(
    initial && tabs.some((t) => t.id === initial) ? initial : "services",
  );
  useEffect(() => {
    const p = ctx.params.get("tab");
    if (p && tabs.some((t) => t.id === p)) setActive(p); // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [ctx.path]);
  const change = (id: string) => {
    setActive(id);
    ctx.setParams({ tab: id === "services" ? null : id });
  };
  const [checking, setChecking] = useState(false);
  const checkOne = async (row: any, reload: () => void) => {
    try {
      const r = await api(`/admin/ops/services/${row.id}/check`, { method: "POST" });
      ctx.toast(
        `${row.name}: ${r.result.status}${r.result.error ? " — " + r.result.error : ""}`,
        r.result.status === "operational" ? "ok" : "bad",
      );
      reload();
    } catch (e: any) {
      ctx.toast(e.message, "bad");
    }
  };
  const checkAll = async (reload: () => void) => {
    setChecking(true);
    try {
      const r = await api("/admin/ops/services/check-all", { method: "POST" });
      const down = (r.results || []).filter((x: any) => x.status !== "operational").length;
      ctx.toast(
        `Checked ${(r.results || []).length} services. ${down} not operational.`,
        down ? "bad" : "ok",
      );
      reload();
    } catch (e: any) {
      ctx.toast(e.message, "bad");
    } finally {
      setChecking(false);
    }
  };
  const [updateIncident, setUpdateIncident] = useState<any>(null);
  const [incForm, setIncForm] = useState<any>({
    status: "investigating",
    body: "",
    root_cause: "",
    resolution: "",
  });
  const [incErr, setIncErr] = useState("");
  const saveIncident = async (reload: () => void) => {
    setIncErr("");
    try {
      await api(`/admin/ops/incidents/${updateIncident.id}/update`, {
        method: "POST",
        body: incForm,
      });
      ctx.toast("Incident updated", "ok");
      setUpdateIncident(null);
      reload();
      ctx.reload();
    } catch (e: any) {
      setIncErr(e.message || "Could not update incident");
    }
  };
  return (
    <>
      <PageHeader
        title="Engineering and infrastructure"
        subtitle="Service health, deployments, incident management, post-incident records and background job failures."
      />
      <Tabs tabs={tabs} active={active} onChange={change} />
      {active === "services" && (
        <ResourceTable
          name="services"
          ctx={ctx}
          extraActions={(reload) =>
            ctx.meta.permissions["ops.manage"] ? (
              <button className="btn btn-sm" disabled={checking} onClick={() => checkAll(reload)}>
                {checking ? "Checking…" : "Check all now"}
              </button>
            ) : null
          }
          rowActions={(row, reload) =>
            ctx.meta.permissions["ops.manage"] ? (
              <button className="btn btn-sm" onClick={() => checkOne(row, reload)}>
                Check now
              </button>
            ) : null
          }
        />
      )}
      {active === "deployments" && <ResourceTable name="deployments" ctx={ctx} />}
      {active === "incidents" && (
        <ResourceTable
          name="incidents"
          ctx={ctx}
          rowActions={(row, _reload) =>
            ctx.meta.permissions["ops.manage"] ? (
              <button
                className="btn btn-sm btn-primary"
                onClick={() => {
                  setIncForm({
                    status: row.status === "resolved" ? "monitoring" : row.status,
                    body: "",
                    root_cause: "",
                    resolution: "",
                  });
                  setIncErr("");
                  setUpdateIncident(row);
                }}
              >
                Post update
              </button>
            ) : null
          }
        />
      )}
      {active === "updates" && <ResourceTable name="incident_updates" ctx={ctx} />}
      {active === "jobs" && <JobsPanel ctx={ctx} />}
      {updateIncident && (
        <Modal
          title={`Incident update: ${updateIncident.number}`}
          subtitle={updateIncident.title}
          onClose={() => setUpdateIncident(null)}
          footer={
            <>
              <button className="btn" onClick={() => setUpdateIncident(null)}>
                Cancel
              </button>
              <button className="btn btn-primary" onClick={() => saveIncident(() => ctx.reload())}>
                Post update
              </button>
            </>
          }
        >
          {incErr && <div className="form-error">{incErr}</div>}
          <div className="form-grid">
            <div className="field">
              <label>Status</label>
              <select
                value={incForm.status}
                onChange={(e) => setIncForm({ ...incForm, status: e.target.value })}
              >
                {["open", "investigating", "identified", "monitoring", "resolved"].map((x) => (
                  <option key={x} value={x}>
                    {titleCase(x)}
                  </option>
                ))}
              </select>
            </div>
            <div className="field full">
              <label>
                Update<span className="req">*</span>
              </label>
              <textarea
                value={incForm.body}
                onChange={(e) => setIncForm({ ...incForm, body: e.target.value })}
              />
            </div>
            <div className="field full">
              <label>Root cause (optional)</label>
              <textarea
                value={incForm.root_cause}
                onChange={(e) => setIncForm({ ...incForm, root_cause: e.target.value })}
              />
            </div>
            <div className="field full">
              <label>Resolution (optional)</label>
              <textarea
                value={incForm.resolution}
                onChange={(e) => setIncForm({ ...incForm, resolution: e.target.value })}
              />
            </div>
          </div>
        </Modal>
      )}
    </>
  );
}

/* --------------------------------------------------------------------- Growth */
export function GrowthPage({ ctx }: { ctx: AppCtx }) {
  return (
    <ResourceWorkspaceHeader
      ctx={ctx}
      title="Marketing and growth"
      subtitle="Campaigns, leads, acquisition sources, promotional offers and referral tracking."
      tabs={[
        { id: "campaigns", label: "Campaigns", resource: "campaigns" },
        { id: "leads", label: "Leads", resource: "leads" },
      ]}
    />
  );
}
function ResourceWorkspaceHeader({
  ctx,
  title,
  subtitle,
  tabs,
}: {
  ctx: AppCtx;
  title: string;
  subtitle: string;
  tabs: { id: string; label: string; resource?: string }[];
}) {
  const initial = ctx.params.get("tab");
  const [active, setActive] = useState(
    initial && tabs.some((t) => t.id === initial) ? initial : tabs[0].id,
  );
  useEffect(() => {
    const p = ctx.params.get("tab");
    if (p && tabs.some((t) => t.id === p)) setActive(p); // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [ctx.path]);
  const change = (id: string) => {
    setActive(id);
    ctx.setParams({ tab: id === tabs[0].id ? null : id });
  };
  const tab = tabs.find((t) => t.id === active) || tabs[0];
  return (
    <>
      <PageHeader title={title} subtitle={subtitle} />
      <Tabs tabs={tabs} active={active} onChange={change} />
      {tab.resource && <ResourceTable key={tab.resource} name={tab.resource} ctx={ctx} />}
    </>
  );
}

/* -------------------------------------------------------------- Communications */
export function CommunicationsPage({ ctx }: { ctx: AppCtx }) {
  const tabs = [
    { id: "announcements", label: "Announcements" },
    { id: "templates", label: "Notification templates" },
    { id: "history", label: "Communication history" },
  ];
  const initial = ctx.params.get("tab");
  const [active, setActive] = useState(
    initial && tabs.some((t) => t.id === initial) ? initial : "announcements",
  );
  useEffect(() => {
    const p = ctx.params.get("tab");
    if (p && tabs.some((t) => t.id === p)) setActive(p); // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [ctx.path]);
  const change = (id: string) => {
    setActive(id);
    ctx.setParams({ tab: id === "announcements" ? null : id });
  };
  const [sendOpen, setSendOpen] = useState(false);
  const [form, setForm] = useState<any>({
    kind: "announcement",
    subject: "",
    body: "",
    target_type: "all",
    target_value: "",
    channel: "in_app",
  });
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const canSend = !!ctx.meta.permissions["comms.manage"];
  const canPublish = !!ctx.meta.permissions["platform.publish"];
  const publish = async (row: any, reload: () => void) => {
    const ok = await ctx.confirm(
      "Publish announcement?",
      "This delivers the announcement to its audience immediately and records a communication entry.",
      "Publish",
    );
    if (!ok) return;
    try {
      const r = await api(`/admin/platform/announcements/${row.id}/publish`, { method: "POST" });
      ctx.toast(`Published. Delivered to ${r.sent} recipient(s).`, "ok");
      reload();
      ctx.reload();
    } catch (e: any) {
      ctx.toast(e.message, "bad");
    }
  };
  const send = async () => {
    setErr("");
    setBusy(true);
    try {
      const r = await api("/admin/comms/send", { method: "POST", body: form });
      ctx.toast(`Communication sent to ${r.sent} recipient(s).`, "ok");
      setSendOpen(false);
      setForm({
        kind: "announcement",
        subject: "",
        body: "",
        target_type: "all",
        target_value: "",
        channel: "in_app",
      });
      ctx.reload();
    } catch (e: any) {
      setErr(e.message || "Could not send communication");
    } finally {
      setBusy(false);
    }
  };
  return (
    <>
      <PageHeader
        title="Communications"
        subtitle="Platform announcements, targeted notices, maintenance and service messages, templates and delivery history."
        actions={
          canSend ? (
            <button
              className="btn btn-primary"
              onClick={() => {
                setErr("");
                setSendOpen(true);
              }}
            >
              Send communication
            </button>
          ) : undefined
        }
      />
      <Tabs tabs={tabs} active={active} onChange={change} />
      {active === "announcements" && (
        <ResourceTable
          name="announcements"
          ctx={ctx}
          rowActions={(row, reload) =>
            canPublish && ["draft", "scheduled"].includes(row.status) ? (
              <button className="btn btn-sm btn-primary" onClick={() => publish(row, reload)}>
                Publish
              </button>
            ) : null
          }
        />
      )}
      {active === "templates" && <ResourceTable name="notification_templates" ctx={ctx} />}
      {active === "history" && <ResourceTable name="communications" ctx={ctx} />}
      {sendOpen && (
        <Modal
          title="Send communication"
          subtitle="Targets are resolved from live customer and staff records. Delivery creates in-app notifications and organization announcements."
          size="wide"
          onClose={() => setSendOpen(false)}
          footer={
            <>
              <button className="btn" onClick={() => setSendOpen(false)}>
                Cancel
              </button>
              <button className="btn btn-primary" disabled={busy} onClick={send}>
                {busy ? "Sending…" : "Send"}
              </button>
            </>
          }
        >
          {err && <div className="form-error">{err}</div>}
          <div className="form-grid">
            <div className="field">
              <label>Type</label>
              <select
                value={form.kind}
                onChange={(e) => setForm({ ...form, kind: e.target.value })}
              >
                {["announcement", "email", "notification", "maintenance", "service_disruption"].map(
                  (x) => (
                    <option key={x} value={x}>
                      {titleCase(x)}
                    </option>
                  ),
                )}
              </select>
            </div>
            <div className="field">
              <label>Channel</label>
              <select
                value={form.channel}
                onChange={(e) => setForm({ ...form, channel: e.target.value })}
              >
                {["in_app", "email", "both"].map((x) => (
                  <option key={x} value={x}>
                    {titleCase(x)}
                  </option>
                ))}
              </select>
            </div>
            <div className="field">
              <label>Target</label>
              <select
                value={form.target_type}
                onChange={(e) =>
                  setForm({ ...form, target_type: e.target.value, target_value: "" })
                }
              >
                {["all", "staff", "customers", "plan", "organization"].map((x) => (
                  <option key={x} value={x}>
                    {titleCase(x)}
                  </option>
                ))}
              </select>
            </div>
            {["plan", "organization", "staff"].includes(form.target_type) && (
              <div className="field">
                <label>
                  {form.target_type === "plan"
                    ? "Plan code or id"
                    : form.target_type === "organization"
                      ? "Organization id"
                      : "Role key (optional)"}
                </label>
                <input
                  value={form.target_value}
                  onChange={(e) => setForm({ ...form, target_value: e.target.value })}
                />
              </div>
            )}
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
              <label>
                Message<span className="req">*</span>
              </label>
              <textarea
                rows={6}
                value={form.body}
                onChange={(e) => setForm({ ...form, body: e.target.value })}
              />
            </div>
          </div>
        </Modal>
      )}
    </>
  );
}

/* ------------------------------------------------------------------ Analytics */
function Bars({
  rows,
  labelKey,
  valueKey,
  format,
}: {
  rows: any[];
  labelKey: string;
  valueKey: string;
  format?: (v: any) => string;
}) {
  const max = Math.max(1, ...(rows || []).map((r) => Number(r[valueKey] || 0)));
  if (!rows || rows.length === 0) return <div className="empty">No data in this range.</div>;
  return (
    <div>
      {rows.map((r, i) => (
        <div className="bar-row" key={i}>
          <div className="b-label">{titleCase(r[labelKey] ?? "—")}</div>
          <div className="b-track">
            <div className="progress">
              <span style={{ width: `${Math.max(2, (Number(r[valueKey] || 0) / max) * 100)}%` }} />
            </div>
          </div>
          <div className="b-val">{format ? format(r[valueKey]) : fmtNumber(r[valueKey])}</div>
        </div>
      ))}
    </div>
  );
}

export function AnalyticsPage({ ctx }: { ctx: AppCtx }) {
  if (!ctx.meta.permissions["analytics.read"])
    return (
      <>
        <PageHeader
          title="Analytics"
          subtitle="Reports across company operations and the Flow platform."
        />
        <Locked perm="analytics.read" />
      </>
    );
  return <AnalyticsPageInner ctx={ctx} />;
}
function AnalyticsPageInner({ ctx }: { ctx: AppCtx }) {
  const today = new Date();
  const toStr = (d: Date) => d.toISOString().slice(0, 10);
  const [to, setTo] = useState(toStr(today));
  const [from, setFrom] = useState(toStr(new Date(today.getTime() - 29 * 86400000)));
  const { data, loading, error, reload } = useAsync<any>(
    () => api(`/admin/analytics?from=${from}&to=${to}`),
    [from, to, ctx.refreshKey],
  );
  const [exportErr, setExportErr] = useState("");
  const b = data?.business || {};
  const reports = [
    "organizations",
    "users",
    "subscriptions",
    "payments",
    "refunds",
    "expenses",
    "tickets",
    "incidents",
    "ai_usage",
    "staff",
  ];
  const doExport = async (rep: string) => {
    setExportErr("");
    try {
      await downloadExport(rep, from, to);
      ctx.toast(`Exported ${rep}`, "ok");
    } catch (e: any) {
      setExportErr(e.message || "Export failed");
    }
  };
  return (
    <>
      <PageHeader
        title="Analytics"
        subtitle="Revenue, customers, support, incidents, AI cost, team performance and platform adoption from live records."
        actions={
          <button className="btn" onClick={reload}>
            Refresh
          </button>
        }
      />
      <div className="card card-pad" style={{ marginBottom: 14 }}>
        <div className="row">
          <div className="field" style={{ minWidth: 150 }}>
            <label>From</label>
            <input type="date" value={from} onChange={(e) => setFrom(e.target.value)} />
          </div>
          <div className="field" style={{ minWidth: 150 }}>
            <label>To</label>
            <input type="date" value={to} onChange={(e) => setTo(e.target.value)} />
          </div>
          <div style={{ flex: 1 }} />
          {ctx.meta.permissions["analytics.export"] && (
            <div className="row">
              {reports.map((r) => (
                <button
                  key={r}
                  className="btn btn-sm"
                  onClick={() => doExport(r)}
                  title={`Download ${r} CSV`}
                >
                  {titleCase(r)} CSV
                </button>
              ))}
            </div>
          )}
        </div>
        {exportErr && (
          <div className="form-error" style={{ marginTop: 10, marginBottom: 0 }}>
            {exportErr}
          </div>
        )}
      </div>
      {error && <ErrorBox message={error} onRetry={reload} />}
      {loading && !data ? (
        <Loading />
      ) : data ? (
        <div className="stack">
          <div className="grid grid-4">
            <Stat
              label="Revenue"
              value={fmtMoney(b.revenue_cents || 0)}
              sub={`${fmtMoney(b.payments_cents || 0)} payments − ${fmtMoney(b.refunds_cents || 0)} refunds`}
            />
            <Stat
              label="Expenses"
              value={fmtMoney(b.expenses_cents || 0)}
              sub="Approved or paid in range"
            />
            <Stat
              label="Profit"
              value={fmtMoney(b.profit_cents || 0)}
              tone={Number(b.profit_cents) < 0 ? "bad" : "ok"}
              sub="Revenue minus expenses"
            />
            <Stat
              label="MRR now"
              value={fmtMoney(b.mrr_cents || 0)}
              sub={`${b.active_subscriptions ?? 0} active subscriptions`}
            />
            <Stat
              label="New organizations"
              value={b.new_organizations ?? 0}
              sub={`${b.churned_subscriptions ?? 0} churned subscriptions`}
            />
            <Stat label="New users" value={b.new_users ?? 0} />
            <Stat
              label="Tickets created"
              value={b.tickets_created ?? 0}
              sub={`${b.tickets_resolved ?? 0} resolved`}
            />
            <Stat
              label="AI cost"
              value={fmtMoney(b.ai_cost_cents || 0)}
              sub={`${fmtNumber(b.ai_tokens || 0)} tokens`}
            />
          </div>
          <div className="card">
            <div className="card-head">
              <h3>Daily revenue and expenses</h3>
            </div>
            <div className="table-wrap">
              <table className="data">
                <thead>
                  <tr>
                    <th>Day</th>
                    <th>Payments</th>
                    <th>Refunds</th>
                    <th>Net revenue</th>
                    <th>Expenses</th>
                    <th>New organizations</th>
                    <th>New users</th>
                  </tr>
                </thead>
                <tbody>
                  {(data.daily || []).map((d: any) => (
                    <tr key={d.day}>
                      <td className="mono">{d.day}</td>
                      <td>{fmtMoney(d.payments_cents)}</td>
                      <td>{fmtMoney(d.refunds_cents)}</td>
                      <td>{fmtMoney(Number(d.payments_cents) - Number(d.refunds_cents))}</td>
                      <td>{fmtMoney(d.expenses_cents)}</td>
                      <td>{d.new_organizations}</td>
                      <td>{d.new_users}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
          <div className="grid grid-2">
            <div className="card">
              <div className="card-head">
                <h3>Subscriptions by status</h3>
              </div>
              <div className="card-pad">
                <Bars
                  rows={data.subscriptions_by_status || []}
                  labelKey="status"
                  valueKey="count"
                />
              </div>
            </div>
            <div className="card">
              <div className="card-head">
                <h3>Plans and MRR</h3>
              </div>
              <div className="card-pad">
                <Bars
                  rows={data.plans || []}
                  labelKey="name"
                  valueKey="mrr_cents"
                  format={(v) => fmtMoney(v)}
                />
              </div>
            </div>
            <div className="card">
              <div className="card-head">
                <h3>Support</h3>
              </div>
              <div className="card-pad">
                <div className="grid grid-2" style={{ marginBottom: 10 }}>
                  <Stat label="Open now" value={data.support?.open_now ?? 0} />
                  <Stat
                    label="SLA breached"
                    value={data.support?.sla_breached ?? 0}
                    tone={data.support?.sla_breached ? "bad" : "ok"}
                  />
                  <Stat
                    label="Avg first response"
                    value={`${data.support?.avg_first_response_minutes ?? 0} min`}
                  />
                  <Stat
                    label="Avg resolution"
                    value={`${data.support?.avg_resolution_hours ?? 0} h`}
                  />
                </div>
                <Bars rows={data.tickets_by_priority || []} labelKey="priority" valueKey="count" />
              </div>
            </div>
            <div className="card">
              <div className="card-head">
                <h3>Incidents</h3>
              </div>
              <div className="card-pad">
                <div className="grid grid-2" style={{ marginBottom: 10 }}>
                  <Stat label="Open now" value={data.incidents?.open_now ?? 0} />
                  <Stat
                    label="Avg resolution"
                    value={`${data.incidents?.avg_resolution_hours ?? 0} h`}
                  />
                </div>
                <Bars
                  rows={data.incidents_by_severity || []}
                  labelKey="severity"
                  valueKey="count"
                />
              </div>
            </div>
            <div className="card">
              <div className="card-head">
                <h3>AI cost by agent</h3>
              </div>
              <div className="card-pad">
                <Bars
                  rows={data.ai_by_agent || []}
                  labelKey="agent_key"
                  valueKey="cost_cents"
                  format={(v) => fmtMoney(v)}
                />
              </div>
            </div>
            <div className="card">
              <div className="card-head">
                <h3>Module adoption (organizations)</h3>
              </div>
              <div className="card-pad">
                <Bars rows={data.module_adoption || []} labelKey="label" valueKey="organizations" />
              </div>
            </div>
            <div className="card">
              <div className="card-head">
                <h3>Leads by status</h3>
              </div>
              <div className="card-pad">
                <Bars rows={data.leads_by_status || []} labelKey="status" valueKey="count" />
              </div>
            </div>
            <div className="card">
              <div className="card-head">
                <h3>Team performance</h3>
              </div>
              <div className="table-wrap">
                <table className="data">
                  <thead>
                    <tr>
                      <th>Staff</th>
                      <th>Tasks done</th>
                      <th>Open tasks</th>
                      <th>Tickets resolved</th>
                    </tr>
                  </thead>
                  <tbody>
                    {(data.team_performance || []).length === 0 ? (
                      <tr>
                        <td colSpan={4}>
                          <div className="empty">No staff found.</div>
                        </td>
                      </tr>
                    ) : (
                      (data.team_performance || []).map((t: any) => (
                        <tr key={t.staff_name}>
                          <td className="cell-main">{t.staff_name}</td>
                          <td>{t.tasks_completed}</td>
                          <td>{t.tasks_open}</td>
                          <td>{t.tickets_resolved}</td>
                        </tr>
                      ))
                    )}
                  </tbody>
                </table>
              </div>
            </div>
          </div>
        </div>
      ) : null}
    </>
  );
}

/* ------------------------------------------------------------------ Assistant */
export function AssistantPage({ ctx }: { ctx: AppCtx }) {
  if (!ctx.meta.permissions["assistant.use"])
    return (
      <>
        <PageHeader
          title="Operations assistant"
          subtitle="Internal AI and operational playbooks."
        />
        <Locked perm="assistant.use" />
      </>
    );
  return <AssistantPageInner ctx={ctx} />;
}
function AssistantPageInner({ ctx }: { ctx: AppCtx }) {
  const { data, loading, error, reload } = useAsync<any>(
    () => api("/admin/assistant/playbooks"),
    [ctx.refreshKey],
  );
  const [prompts, setPrompts] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState("");
  const [result, setResult] = useState<any>(null);
  const [runErr, setRunErr] = useState("");
  const run = async (pb: any) => {
    setBusy(pb.id);
    setRunErr("");
    setResult(null);
    try {
      const r = await api("/admin/assistant/run", {
        method: "POST",
        body: { playbook: pb.id, prompt: prompts[pb.id] || "" },
      });
      setResult({ playbook: pb.id, title: pb.title, result: r.result });
      reload();
    } catch (e: any) {
      setRunErr(e.data?.run ? e.message || "Run failed" : e.message || "Run failed");
      reload();
    } finally {
      setBusy("");
    }
  };
  const copyDraft = async () => {
    const d = result?.result?.draft;
    if (!d) return;
    try {
      await navigator.clipboard.writeText(`${d.title}\n\n${d.body}`);
      ctx.toast("Draft copied", "ok");
    } catch {
      ctx.toast("Could not copy", "bad");
    }
  };
  return (
    <>
      <PageHeader
        title="Internal operations assistant"
        subtitle="Run real operational analyses, draft announcements from live numbers, or ask a question using your configured AI provider. The assistant cannot execute changes; sensitive changes go through approvals."
      />
      {error && <ErrorBox message={error} onRetry={reload} />}
      {runErr && (
        <div className="notice bad" style={{ marginBottom: 12 }}>
          {runErr}
        </div>
      )}
      {loading && !data ? (
        <Loading />
      ) : data ? (
        <div className="stack">
          <div className="grid grid-3">
            {(data.playbooks || []).map((pb: any) => (
              <div className="card card-pad" key={pb.id}>
                <div style={{ fontWeight: 700 }}>{pb.title}</div>
                <div className="small muted" style={{ marginTop: 5, minHeight: 52 }}>
                  {pb.description}
                </div>
                {pb.needs_prompt && (
                  <textarea
                    style={{ marginTop: 8, minHeight: 64 }}
                    placeholder={
                      pb.id === "draft_announcement"
                        ? "Announcement topic or message points…"
                        : "Ask a question about current platform state…"
                    }
                    value={prompts[pb.id] || ""}
                    onChange={(e) => setPrompts({ ...prompts, [pb.id]: e.target.value })}
                  />
                )}
                <div className="action-row" style={{ marginTop: 10 }}>
                  <button
                    className="btn btn-primary btn-sm"
                    disabled={!!busy || (pb.needs_prompt && !(prompts[pb.id] || "").trim())}
                    onClick={() => run(pb)}
                  >
                    {busy === pb.id ? "Running…" : "Run"}
                  </button>
                </div>
              </div>
            ))}
          </div>
          {result && (
            <div className="card">
              <div className="card-head">
                <h3>{result.title}</h3>
                {result.result?.draft && (
                  <button className="btn btn-sm" onClick={copyDraft}>
                    Copy draft
                  </button>
                )}
              </div>
              <div className="card-pad stack">
                <div
                  className={result.playbook === "ask" ? "assistant-result" : "notice"}
                  style={{ whiteSpace: "pre-wrap" }}
                >
                  {result.result?.summary}
                </div>
                {result.result?.draft && (
                  <div className="card card-pad">
                    <div className="small muted">Title</div>
                    <div style={{ fontWeight: 700, marginBottom: 6 }}>
                      {result.result.draft.title}
                    </div>
                    <div className="small muted">Message</div>
                    <div className="pre small">{result.result.draft.body}</div>
                    <div className="small muted" style={{ marginTop: 8 }}>
                      Audience: {result.result.draft.audience} · Channel:{" "}
                      {result.result.draft.channel}. Not published.
                    </div>
                  </div>
                )}
                {(result.result?.findings || []).length > 0 && (
                  <div>
                    <div className="section-title" style={{ marginTop: 0 }}>
                      Findings
                    </div>
                    <ul style={{ margin: 0, paddingLeft: 18 }}>
                      {result.result.findings.map((f: string, i: number) => (
                        <li key={i} className="small" style={{ marginBottom: 4 }}>
                          {f}
                        </li>
                      ))}
                    </ul>
                  </div>
                )}
                {result.result?.data && (
                  <div>
                    <div className="section-title">Data used</div>
                    <pre
                      className="mono small"
                      style={{
                        background: "var(--panel-2)",
                        padding: 12,
                        borderRadius: 8,
                        maxHeight: 260,
                        overflow: "auto",
                        whiteSpace: "pre-wrap",
                      }}
                    >
                      {JSON.stringify(result.result.data, null, 2)}
                    </pre>
                  </div>
                )}
              </div>
            </div>
          )}
          <div className="card">
            <div className="card-head">
              <h3>Run history</h3>
              <button className="btn btn-sm" onClick={reload}>
                Refresh
              </button>
            </div>
            <div className="table-wrap">
              <table className="data">
                <thead>
                  <tr>
                    <th>Time</th>
                    <th>Playbook</th>
                    <th>Prompt</th>
                    <th>Status</th>
                    <th>Tokens</th>
                    <th>Cost</th>
                    <th>Staff</th>
                  </tr>
                </thead>
                <tbody>
                  {(data.runs || []).length === 0 ? (
                    <tr>
                      <td colSpan={7}>
                        <div className="empty">No runs yet.</div>
                      </td>
                    </tr>
                  ) : (
                    (data.runs || []).map((r: any) => (
                      <tr key={r.id}>
                        <td className="small nowrap">{fmtDate(r.created_at)}</td>
                        <td>{titleCase(r.playbook)}</td>
                        <td className="cell-clip">{r.prompt || "—"}</td>
                        <td>
                          <Badge>{r.status}</Badge>
                        </td>
                        <td>{Number(r.input_tokens || 0) + Number(r.output_tokens || 0)}</td>
                        <td>{fmtMoney(r.cost_cents)}</td>
                        <td>{r.staff_name || "—"}</td>
                      </tr>
                    ))
                  )}
                </tbody>
              </table>
            </div>
          </div>
        </div>
      ) : null}
    </>
  );
}

/* ------------------------------------------------------------------- Settings */
export function SettingsPage({ ctx }: { ctx: AppCtx }) {
  const tabs = [
    { id: "company", label: "Company profile" },
    { id: "security", label: "My security" },
    { id: "policies", label: "Approval policies" },
  ];
  const initial = ctx.params.get("tab");
  const [active, setActive] = useState(
    initial && tabs.some((t) => t.id === initial) ? initial : "company",
  );
  const change = (id: string) => {
    setActive(id);
    ctx.setParams({ tab: id === "company" ? null : id });
  };
  return (
    <>
      <PageHeader
        title="Admin settings"
        subtitle="Internal company profile, your account security, and approval configuration."
      />
      <Tabs tabs={tabs} active={active} onChange={change} />
      {active === "company" && <CompanyProfile ctx={ctx} />}
      {active === "security" && <MySecurity ctx={ctx} />}
      {active === "policies" && <ResourceTable name="approval_policies" ctx={ctx} />}
    </>
  );
}

function CompanyProfile({ ctx }: { ctx: AppCtx }) {
  const canManage = !!ctx.meta.permissions["settings.manage"];
  const { data, loading, error, reload } = useAsync<any>(
    () => api("/admin/settings/internal"),
    [ctx.refreshKey],
  );
  const [form, setForm] = useState<any>({});
  const [err, setErr] = useState("");
  const [saved, setSaved] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    if (data?.company_profile) setForm({ ...data.company_profile });
  }, [data]);
  if (!canManage && !ctx.meta.permissions["company.read"]) return <Locked perm="company.read" />;
  const save = async () => {
    setErr("");
    setSaved("");
    setBusy(true);
    try {
      await api("/admin/settings/internal", { method: "PATCH", body: { company_profile: form } });
      ctx.toast("Company profile saved", "ok");
      setSaved("Saved.");
    } catch (e: any) {
      setErr(e.message || "Could not save");
    } finally {
      setBusy(false);
    }
  };
  const fields: [string, string, string?][] = [
    ["legal_name", "Legal name *"],
    ["display_name", "Display name"],
    ["product_name", "Product name"],
    ["support_email", "Support email", "email"],
    ["website", "Website"],
    ["country", "Country"],
    ["time_zone", "Time zone"],
    ["currency", "Currency"],
    ["address", "Address"],
    ["notes", "Notes"],
  ];
  return (
    <div className="card">
      <div className="card-head">
        <h3>Internal company profile</h3>
        <span className="hint">Used across Xen Admin and internal communications.</span>
      </div>
      <div className="card-pad">
        {error && <ErrorBox message={error} onRetry={reload} />}
        {loading && !data ? (
          <Loading />
        ) : (
          <div className="stack">
            {err && <div className="form-error">{err}</div>}
            {saved && <div className="notice ok">{saved}</div>}
            <div className="form-grid">
              {fields.map(([k, label, type]) => (
                <div className={`field ${k === "notes" || k === "address" ? "full" : ""}`} key={k}>
                  <label>{label}</label>
                  {k === "notes" || k === "address" ? (
                    <textarea
                      value={form[k] || ""}
                      disabled={!canManage}
                      onChange={(e) => setForm({ ...form, [k]: e.target.value })}
                    />
                  ) : (
                    <input
                      type={type || "text"}
                      value={form[k] || ""}
                      disabled={!canManage}
                      onChange={(e) => setForm({ ...form, [k]: e.target.value })}
                    />
                  )}
                </div>
              ))}
            </div>
            {canManage && (
              <div className="action-row">
                <button className="btn btn-primary" disabled={busy} onClick={save}>
                  {busy ? "Saving…" : "Save company profile"}
                </button>
              </div>
            )}
          </div>
        )}
      </div>
    </div>
  );
}

function MySecurity({ ctx }: { ctx: AppCtx }) {
  const [setup, setSetup] = useState<any>(null);
  const [code, setCode] = useState("");
  const [recovery, setRecovery] = useState<string[]>([]);
  const [err, setErr] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState(false);
  const [pw, setPw] = useState({ current: "", next: "" });
  const [disable, setDisable] = useState({ password: "", code: "" });
  const mfa = !!ctx.meta.staff.mfa_enabled;
  const startSetup = async () => {
    setErr("");
    setMsg("");
    setRecovery([]);
    try {
      const r = await api("/admin/auth/mfa/setup", { method: "POST" });
      setSetup(r);
    } catch (e: any) {
      setErr(e.message);
    }
  };
  const enable = async () => {
    setErr("");
    setBusy(true);
    try {
      const r = await api("/admin/auth/mfa/enable", { method: "POST", body: { code } });
      setRecovery(r.recovery_codes || []);
      setSetup(null);
      setCode("");
      setMsg("MFA is enabled. Save these recovery codes now; they are shown once.");
      await ctx.refreshMeta();
    } catch (e: any) {
      setErr(e.message);
    } finally {
      setBusy(false);
    }
  };
  const disableMfa = async () => {
    setErr("");
    setBusy(true);
    try {
      await api("/admin/auth/mfa/disable", { method: "POST", body: disable });
      setMsg("MFA disabled.");
      setDisable({ password: "", code: "" });
      await ctx.refreshMeta();
    } catch (e: any) {
      setErr(e.message);
    } finally {
      setBusy(false);
    }
  };
  const changePw = async () => {
    setErr("");
    setBusy(true);
    try {
      await api("/admin/auth/password", { method: "POST", body: pw });
      setMsg("Password changed. Other sessions were signed out.");
      setPw({ current: "", next: "" });
    } catch (e: any) {
      setErr(e.message);
    } finally {
      setBusy(false);
    }
  };
  return (
    <div className="stack">
      {err && <div className="form-error">{err}</div>}
      {msg && <div className="notice ok">{msg}</div>}
      {recovery.length > 0 && (
        <div className="notice warn">
          <strong>Recovery codes (shown once)</strong>
          <div className="recovery-codes">
            {recovery.map((c) => (
              <code key={c}>{c}</code>
            ))}
          </div>
        </div>
      )}
      <div className="split">
        <div className="card">
          <div className="card-head">
            <h3>Multi-factor authentication</h3>
            <Badge tone={mfa ? "ok" : "warn"}>{mfa ? "enabled" : "disabled"}</Badge>
          </div>
          <div className="card-pad stack">
            {!mfa && !setup && (
              <>
                <p className="small muted">
                  Protect your staff account with an authenticator app (TOTP). Recovery codes are
                  issued once when you enable MFA.
                </p>
                <div className="action-row">
                  <button className="btn btn-primary" onClick={startSetup}>
                    Set up MFA
                  </button>
                </div>
              </>
            )}
            {setup && (
              <>
                <div className="small">1. Add this secret to your authenticator app:</div>
                <div className="mfa-secret">{setup.secret}</div>
                <div className="small muted">
                  Or use this URI: <span className="mono pre">{setup.otpauth_uri}</span>
                </div>
                <div className="field">
                  <label>2. Enter the 6-digit code</label>
                  <input
                    className="mfa-code"
                    maxLength={6}
                    value={code}
                    onChange={(e) => setCode(e.target.value.replace(/\D/g, ""))}
                    placeholder="000000"
                  />
                </div>
                <div className="action-row">
                  <button className="btn" onClick={() => setSetup(null)}>
                    Cancel
                  </button>
                  <button
                    className="btn btn-primary"
                    disabled={busy || code.length !== 6}
                    onClick={enable}
                  >
                    {busy ? "Enabling…" : "Enable MFA"}
                  </button>
                </div>
              </>
            )}
            {mfa && (
              <>
                <p className="small muted">
                  MFA is active for your account. To disable it, confirm your password and a current
                  authenticator code.
                </p>
                <div className="field">
                  <label>Password</label>
                  <input
                    type="password"
                    value={disable.password}
                    onChange={(e) => setDisable({ ...disable, password: e.target.value })}
                    autoComplete="current-password"
                  />
                </div>
                <div className="field">
                  <label>Authenticator code</label>
                  <input
                    value={disable.code}
                    onChange={(e) => setDisable({ ...disable, code: e.target.value })}
                    placeholder="000000"
                  />
                </div>
                <div className="action-row">
                  <button
                    className="btn btn-danger"
                    disabled={busy || !disable.password || !disable.code}
                    onClick={disableMfa}
                  >
                    Disable MFA
                  </button>
                </div>
              </>
            )}
          </div>
        </div>
        <div className="card">
          <div className="card-head">
            <h3>Change password</h3>
          </div>
          <div className="card-pad stack">
            <p className="small muted">
              Use at least 12 characters. Changing your password signs out your other sessions.
            </p>
            <div className="field">
              <label>Current password</label>
              <input
                type="password"
                value={pw.current}
                onChange={(e) => setPw({ ...pw, current: e.target.value })}
                autoComplete="current-password"
              />
            </div>
            <div className="field">
              <label>New password</label>
              <input
                type="password"
                value={pw.next}
                onChange={(e) => setPw({ ...pw, next: e.target.value })}
                autoComplete="new-password"
              />
            </div>
            <div className="action-row">
              <button
                className="btn btn-primary"
                disabled={busy || !pw.current || pw.next.length < 12}
                onClick={changePw}
              >
                Change password
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
