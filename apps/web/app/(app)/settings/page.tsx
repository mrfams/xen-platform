"use client";

import { useEffect, useRef, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import {
  userActionFor,
  agentApi,
  api,
  clearSession,
  redirectToSignIn,
  type QuotaView,
  type TenantLifecycle,
} from "../../../lib/api";
import { moneyFmt } from "../../../lib/ui";
import { numberToMinor, amountStep } from "../../../lib/money";
import { currencyLabel, useReference } from "../../../lib/reference";
import { API_URL } from "../../../lib/api";
import { useTheme, type ThemeMode } from "../../../lib/theme";
import ConfirmDialog from "../../../lib/dialog";
import {
  IconBooks,
  IconBot,
  IconChat,
  IconCheck,
  IconGear,
  IconGrid,
  IconKey,
  IconLogout,
  IconMoon,
  IconShield,
  IconSliders,
  IconSun,
  IconUser,
  IconUsers,
} from "../../../lib/icons";

type SectionId =
  | "connections"
  | "general"
  | "account"
  | "security"
  | "company"
  | "agent"
  | "fields"
  | "knowledge"
  | "memory"
  | "filing"
  | "golive"
  | "integrations"
  | "audit";

const NAV: { id: SectionId; label: string; icon: React.ReactNode }[] = [
  { id: "connections", label: "Rules & connections", icon: <IconSliders /> },
  { id: "general", label: "General", icon: <IconGear /> },
  { id: "account", label: "Account", icon: <IconUser /> },
  { id: "security", label: "Security", icon: <IconShield /> },
  { id: "company", label: "Company", icon: <IconUsers /> },
  { id: "agent", label: "Agent rules", icon: <IconBot /> },
  { id: "fields", label: "Rules & fields", icon: <IconSliders /> },
  { id: "knowledge", label: "Knowledge", icon: <IconBooks /> },
  { id: "memory", label: "Agent memory", icon: <IconBot /> },
  { id: "filing", label: "Payroll tax filing", icon: <IconCheck /> },
  { id: "golive", label: "Go live", icon: <IconShield /> },
  { id: "integrations", label: "Integrations", icon: <IconGrid /> },
  { id: "audit", label: "Audit log", icon: <IconShield /> },
];

function isAdmin(role: string) {
  return role === "owner" || role === "admin";
}

export default function Settings() {
  const router = useRouter();
  const { mode, setMode, custom, setCustom } = useTheme();
  const [active, setActive] = useState<SectionId>("connections");
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState(false);

  const [profile, setProfile] = useState<any>(null);
  const [tenant, setTenant] = useState<any>(null);
  const [role, setRole] = useState("");

  // General
  const [openChatOnLogin, setOpenChatOnLogin] = useState(true);
  const [sendWhileBusy, setSendWhileBusy] = useState<"queue" | "steer">("queue");
  const [themeName, setThemeName] = useState("");

  // Security
  const [mfaEnabled, setMfaEnabled] = useState<boolean | null>(null);
  const [mfaSecret, setMfaSecret] = useState("");
  const [mfaCode, setMfaCode] = useState("");
  const [recoveryCodes, setRecoveryCodes] = useState<string[]>([]);
  const [keys, setKeys] = useState<any[]>([]);
  const [keyName, setKeyName] = useState("");
  const [keyScope, setKeyScope] = useState<"read" | "write" | "admin">("read");
  const [newKey, setNewKey] = useState("");

  // Company
  const [quotas, setQuotas] = useState<QuotaView | null>(null);
  const [quotaMembers, setQuotaMembers] = useState("");
  const [quotaEmployees, setQuotaEmployees] = useState("");
  const [quotaAgentRuns, setQuotaAgentRuns] = useState("");
  const [lifecycle, setLifecycle] = useState<TenantLifecycle | null>(null);
  const [lifecycleErr, setLifecycleErr] = useState(false);
  const [companyDialog, setCompanyDialog] = useState<"pause" | "close" | null>(null);
  const [auditRows, setAuditRows] = useState<any[]>([]);
  const [auditOffset, setAuditOffset] = useState(0);
  const [auditFrom, setAuditFrom] = useState("");
  const [auditTo, setAuditTo] = useState("");

  // Knowledge
  const [docs, setDocs] = useState<any[]>([]);
  const [docForm, setDocForm] = useState({
    title: "",
    source_kind: "text",
    source_url: "",
    body: "",
  });
  const [knowQuery, setKnowQuery] = useState("");
  const [knowResults, setKnowResults] = useState<any[]>([]);

  // Memory
  const [memories, setMemories] = useState<any[]>([]);
  const [memQuery, setMemQuery] = useState("");
  const [memResults, setMemResults] = useState<any[]>([]);

  // Integrations
  const [webhooks, setWebhooks] = useState<any[]>([]);
  const [whForm, setWhForm] = useState({ url: "", events: "payroll.posted" });

  // Rules & connections
  const { ref, error: refError } = useReference();
  const [banks, setBanks] = useState<any[]>([]);
  const [rulesText, setRulesText] = useState("");
  const [bankOpen, setBankOpen] = useState(false);
  const [bankForm, setBankForm] = useState({ code: "", name: "", currency: "", opening: "" });
  const [connError, setConnError] = useState("");

  // Agent rules
  const [defaultMode, setDefaultMode] = useState<"ask" | "autonomous" | "full">("ask");
  const [agentCfg, setAgentCfg] = useState<any>(null);

  // Rules & fields
  const [rules, setRules] = useState<any[]>([]);
  const [objects, setObjects] = useState<any[]>([]);
  const [ruleCode, setRuleCode] = useState("my_rule");
  const [ruleExpr, setRuleExpr] = useState("gross_cents * 0.05");
  const [fieldKey, setFieldKey] = useState("shirt_size");
  const [fieldLabel, setFieldLabel] = useState("Shirt size");

  // Filing
  const [preps, setPreps] = useState<any[]>([]);
  const [filingPack, setFilingPack] = useState("gm/2026");
  const [filingYear, setFilingYear] = useState("2026");

  // Go live
  const [readiness, setReadiness] = useState<any>(null);
  const [readyNote, setReadyNote] = useState("");

  const themeFile = useRef<HTMLInputElement>(null);

  async function run(fn: () => Promise<void>, ok?: string) {
    setBusy(true);
    setError("");
    setMsg("");
    try {
      await fn();
      if (ok) setMsg(ok);
    } catch (e: any) {
      setError(userActionFor(e));
    } finally {
      setBusy(false);
    }
  }

  async function loadLifecycle() {
    setLifecycleErr(false);
    try {
      setLifecycle(await api.tenantLifecycle());
    } catch {
      // Never show "Active" when the state is unknown: say so, and offer a retry.
      setLifecycle(null);
      setLifecycleErr(true);
    }
  }

  async function loadQuotas() {
    try {
      const q = await api.quotas();
      setQuotas(q);
      setQuotaMembers(String(q?.limits?.max_members ?? ""));
      setQuotaEmployees(String(q?.limits?.max_employees ?? ""));
      setQuotaAgentRuns(String(q?.limits?.max_agent_runs_month ?? ""));
    } catch {
      /* the section shows a short note */
    }
  }

  async function loadProfile() {
    try {
      const p = await api.meProfile().catch(() => null);
      if (p) {
        setProfile(p);
        setRole(p.role ?? "");
      }
      const ts = await api.tenants().catch(() => []);
      const cur =
        (ts as any[]).find((x) => x.tenant_id === localStorage.getItem("flow_tenant")) ??
        (ts as any[]).find((x) => x.active) ??
        (ts as any[])[0];
      if (cur) {
        setTenant(cur);
        if (!p) setRole(cur.role ?? "");
      }
    } catch {
      /* rows show empty states */
    }
  }

  async function loadSecurity() {
    const admin = isAdmin(role);
    try {
      const st = await api.mfaStatus();
      setMfaEnabled(!!st?.enabled);
    } catch {
      setMfaEnabled(null);
    }
    if (!admin) return;
    try {
      setKeys(await api.apiKeys());
    } catch {
      /* shown as empty */
    }
  }

  async function loadKnowledge() {
    try {
      setDocs(await agentApi.knowledge());
    } catch {
      setDocs([]);
    }
  }
  async function loadMemories() {
    try {
      setMemories(await agentApi.memories());
    } catch {
      setMemories([]);
    }
  }
  async function loadWebhooks() {
    try {
      setWebhooks(await api.webhooks());
    } catch {
      setWebhooks([]);
    }
  }

  async function loadConnections() {
    try {
      setBanks(await api.bankAccounts());
    } catch {
      setBanks([]);
    }
    await loadWebhooks();
  }

  async function addPlainRule(ev: React.FormEvent) {
    ev.preventDefault();
    const body = rulesText.trim();
    if (!body) return;
    await run(async () => {
      await agentApi.createMemory(body);
      setRulesText("");
      await loadMemories();
    }, "Rule saved. Flow reads it in every chat.");
  }

  async function addBank(ev: React.FormEvent) {
    ev.preventDefault();
    setConnError("");
    await run(async () => {
      if (!bankForm.code.trim() || !bankForm.name.trim())
        throw new Error("Add a bank code and a name.");
      await api.createBankAccount({
        code: bankForm.code.trim(),
        name: bankForm.name.trim(),
        entity_code: "main",
        currency: bankForm.currency.trim().toUpperCase() || tenant?.currency || "",
        opening_cents: numberToMinor(bankForm.opening || "0", bankForm.currency || undefined),
      });
      setBankForm({ code: "", name: "", currency: tenant?.currency || "", opening: "" });
      setBankOpen(false);
      setBanks(await api.bankAccounts());
    }, "Bank account saved.");
  }

  async function addWebhook(ev: React.FormEvent) {
    ev.preventDefault();
    await run(async () => {
      if (!whForm.url.trim()) throw new Error("Add a webhook URL.");
      await api.createWebhook({
        url: whForm.url.trim(),
        events: whForm.events
          .split(",")
          .map((x) => x.trim())
          .filter(Boolean),
        active: true,
      });
      setWhForm({ url: "", events: "payroll.posted" });
      await loadWebhooks();
    }, "Webhook saved.");
  }

  async function loadAgent() {
    try {
      setAgentCfg(await agentApi.config());
    } catch {
      setAgentCfg(null);
    }
  }

  async function loadFields() {
    try {
      setRules(await api.rules());
    } catch {
      setRules([]);
    }
    try {
      const o = await api.metaObjects();
      setObjects(Array.isArray(o) ? o : []);
    } catch {
      setObjects([]);
    }
  }

  async function loadFiling() {
    try {
      const f = await api.filingPreps();
      setPreps(Array.isArray(f) ? f : []);
    } catch {
      setPreps([]);
    }
  }

  async function loadReadiness() {
    setReadyNote("");
    try {
      setReadiness(await api.launchReadiness());
    } catch (e: any) {
      setReadiness(null);
      setReadyNote(userActionFor(e));
    }
  }

  useEffect(() => {
    loadProfile();
    loadKnowledge();
    loadMemories();
    try {
      setOpenChatOnLogin(localStorage.getItem("flow_open_chat") === "1");
      const s = localStorage.getItem("flow_send_while_busy");
      if (s === "steer" || s === "queue") setSendWhileBusy(s);
      const tn = localStorage.getItem("flow_theme_name");
      if (tn) setThemeName(tn);
      const dm = localStorage.getItem("flow_mode");
      if (dm === "ask" || dm === "autonomous" || dm === "full") setDefaultMode(dm);
    } catch {
      /* storage unavailable */
    }
  }, []);

  async function loadAudit(offset = 0) {
    try {
      const rows = await api.auditLog(50, offset);
      setAuditRows(Array.isArray(rows) ? rows : []);
      setAuditOffset(offset);
    } catch {
      setAuditRows([]);
    }
  }

  useEffect(() => {
    if (active === "connections") loadConnections();
    if (active === "company") {
      loadQuotas();
      loadLifecycle();
    }
    if (active === "audit") loadAudit(0);
    if (active === "agent") loadAgent();
    if (active === "fields") loadFields();
    if (active === "filing") loadFiling();
    if (active === "golive") loadReadiness();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [active]);

  useEffect(() => {
    if (role) {
      loadSecurity();
      loadWebhooks();
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [role]);

  function pickThemeFile(e: React.ChangeEvent<HTMLInputElement>) {
    const f = e.target.files?.[0];
    if (!f) return;
    run(async () => {
      const text = await f.text();
      const vars = parseThemeFile(f.name, text);
      if (!vars)
        throw new Error(
          "Could not read this theme file. Use an iTerm2 .itermcolors file or a VS Code JSON color theme.",
        );
      setCustom(vars);
      setThemeName(f.name.replace(/\.[^.]+$/, ""));
      localStorage.setItem("flow_theme_name", f.name.replace(/\.[^.]+$/, ""));
    }, "Theme imported. Colors updated on this device.");
    e.target.value = "";
  }

  function clearCustom() {
    setCustom(null);
    setThemeName("");
    localStorage.removeItem("flow_theme_name");
    setMode("light");
    setMsg("Custom theme cleared. Back to Light.");
  }

  async function addDoc(ev: any) {
    ev.preventDefault();
    await run(async () => {
      await agentApi.createKnowledge(docForm.title, docForm.body);
      setDocForm({ title: "", source_kind: "text", source_url: "", body: "" });
      await loadKnowledge();
    }, "Document saved.");
  }

  async function searchKnowledge() {
    await run(async () => {
      const res = await fetch(
        `${API_URL}/v1/agent/knowledge/search?q=${encodeURIComponent(knowQuery)}`,
        { credentials: "include" },
      );
      if (res.status === 401) {
        redirectToSignIn();
        return;
      }
      const j = await res.json().catch(() => []);
      setKnowResults(Array.isArray(j) ? j : []);
    });
  }

  async function searchMemories() {
    await run(async () => {
      const res = await fetch(
        `${API_URL}/v1/agent/memory/search?q=${encodeURIComponent(memQuery)}`,
        { credentials: "include" },
      );
      if (res.status === 401) {
        redirectToSignIn();
        return;
      }
      const j = await res.json().catch(() => []);
      setMemResults(Array.isArray(j) ? j : []);
    });
  }

  async function signOutEverywhere() {
    await run(async () => {
      await api.revokeAll();
      clearSession();
      router.push("/login");
    }, "Signed out everywhere.");
  }

  const admin = isAdmin(role);
  const visibleNav = NAV.filter((n) => {
    if (n.id === "company" || n.id === "integrations" || n.id === "memory" || n.id === "golive")
      return admin || n.id === "memory";
    return true;
  });

  return (
    <div>
      <span className="eyebrow">Settings</span>
      <h1 style={{ marginTop: 0 }}>Rules &amp; connections</h1>
      <p className="muted">
        Connect your bank and tools. Teach Flow rules in plain English. Every switch here saves to
        your company.
      </p>
      {error && (
        <div className="error" role="alert">
          {error}
        </div>
      )}
      {msg && (
        <div className="ok" role="status" style={{ margin: "10px 0" }}>
          {msg}
        </div>
      )}

      <div className="settings-layout" style={{ marginTop: 16 }}>
        <nav className="settings-nav" aria-label="Settings sections">
          {visibleNav.map((n) => (
            <button
              key={n.id}
              type="button"
              className={active === n.id ? "on" : ""}
              onClick={() => setActive(n.id)}
              aria-pressed={active === n.id}
            >
              {n.icon}
              <span>{n.label}</span>
            </button>
          ))}
        </nav>

        <div className="settings-main">
          {active === "connections" && (
            <section className="card settings-section" id="connections">
              <h3 style={{ marginTop: 0 }}>Connections</h3>
              <p className="muted" style={{ marginTop: 0 }}>
                Where Flow gets money and work data. Every list below reads real records.
              </p>

              <div className="settings-row" style={{ alignItems: "flex-start" }}>
                <div className="settings-row-text">
                  <b>Bank accounts</b>
                  <p>
                    {banks.length === 0
                      ? "No bank account yet. Add one so statements and payments have a home."
                      : `${banks.length} bank account${banks.length === 1 ? "" : "s"} connected.`}
                  </p>
                </div>
                <button
                  type="button"
                  className="ghost btn-sm"
                  onClick={() => {
                    if (!bankOpen) {
                      setBankForm((f) => ({
                        ...f,
                        currency: f.currency || tenant?.currency || "",
                      }));
                    }
                    setBankOpen((v) => !v);
                  }}
                >
                  {bankOpen ? "Cancel" : "Add bank account"}
                </button>
              </div>
              {banks.map((b: any) => (
                <div
                  key={b.id}
                  className="row spread"
                  style={{ padding: "9px 0", borderTop: "1px solid var(--line)" }}
                >
                  <span>
                    <b>{b.name || b.code}</b>{" "}
                    <span className="muted">
                      · {b.code} · {b.currency}
                      {b.account_code ? ` · GL ${b.account_code}` : ""}
                    </span>
                  </span>
                  <span className="acc-ava" style={{ width: 28, height: 28, borderRadius: 9 }}>
                    {String(b.currency || "$").slice(0, 1)}
                  </span>
                </div>
              ))}
              {bankOpen && (
                <form onSubmit={addBank} className="settings-form" style={{ padding: "14px 0" }}>
                  <div className="form-grid-2">
                    <div>
                      <label htmlFor="bank-code">Code</label>
                      <input
                        id="bank-code"
                        value={bankForm.code}
                        onChange={(e) => setBankForm({ ...bankForm, code: e.target.value })}
                        placeholder="USD-MAIN"
                        required
                      />
                    </div>
                    <div>
                      <label htmlFor="bank-name">Account name</label>
                      <input
                        id="bank-name"
                        value={bankForm.name}
                        onChange={(e) => setBankForm({ ...bankForm, name: e.target.value })}
                        placeholder="Main operating account"
                        required
                      />
                    </div>
                    <div>
                      <label htmlFor="bank-cur">Currency</label>
                      <select
                        id="bank-cur"
                        value={bankForm.currency}
                        onChange={(e) => setBankForm({ ...bankForm, currency: e.target.value })}
                      >
                        <option value="">Choose a currency</option>
                        {(ref?.currencies ?? []).map((c) => (
                          <option key={c.code} value={c.code}>
                            {currencyLabel(c)}
                          </option>
                        ))}
                        {bankForm.currency &&
                          !(ref?.currencies ?? []).some((c) => c.code === bankForm.currency) && (
                            <option value={bankForm.currency}>{bankForm.currency}</option>
                          )}
                      </select>
                      {refError && <p className="acc-note">{refError}</p>}
                    </div>
                    <div>
                      <label htmlFor="bank-open">Opening balance</label>
                      <input
                        id="bank-open"
                        type="number"
                        step={amountStep(bankForm.currency || undefined)}
                        value={bankForm.opening}
                        onChange={(e) => setBankForm({ ...bankForm, opening: e.target.value })}
                        placeholder="0.00"
                      />
                    </div>
                  </div>
                  <div className="row" style={{ marginTop: 10 }}>
                    <button type="submit" className="primary btn-sm" disabled={busy}>
                      Save bank account
                    </button>
                    <button
                      type="button"
                      className="ghost btn-sm"
                      onClick={() => setBankOpen(false)}
                    >
                      Cancel
                    </button>
                  </div>
                  {connError && (
                    <p className="error" style={{ marginTop: 8 }}>
                      {connError}
                    </p>
                  )}
                </form>
              )}

              <div className="settings-row" style={{ alignItems: "flex-start" }}>
                <div className="settings-row-text">
                  <b>Webhooks</b>
                  <p>
                    Send company events to another tool.{" "}
                    {webhooks.length === 0
                      ? "No webhook yet."
                      : `${webhooks.length} webhook${webhooks.length === 1 ? "" : "s"} active.`}
                  </p>
                </div>
              </div>
              {webhooks.map((w: any) => (
                <div
                  key={w.id}
                  className="row spread"
                  style={{ padding: "9px 0", borderTop: "1px solid var(--line)" }}
                >
                  <span>
                    <b>{w.url}</b>{" "}
                    <span className="muted">
                      · {Array.isArray(w.events) ? w.events.join(", ") : w.events}
                    </span>
                  </span>
                  <span className={`badge ${w.active ? "good" : ""}`}>
                    {w.active ? "On" : "Off"}
                  </span>
                </div>
              ))}
              <form onSubmit={addWebhook} className="settings-form" style={{ padding: "12px 0 0" }}>
                <div className="form-grid-2">
                  <div>
                    <label htmlFor="conn-wh-url">Webhook URL</label>
                    <input
                      id="conn-wh-url"
                      type="url"
                      value={whForm.url}
                      onChange={(e) => setWhForm({ ...whForm, url: e.target.value })}
                      placeholder="https://example.com/flow"
                    />
                  </div>
                  <div>
                    <label htmlFor="conn-wh-ev">Events (comma separated)</label>
                    <input
                      id="conn-wh-ev"
                      value={whForm.events}
                      onChange={(e) => setWhForm({ ...whForm, events: e.target.value })}
                    />
                  </div>
                </div>
                <button
                  type="submit"
                  className="ghost btn-sm"
                  style={{ marginTop: 10, width: "auto", justifySelf: "start" }}
                  disabled={busy}
                >
                  Add webhook
                </button>
              </form>

              <div className="settings-row">
                <div className="settings-row-text">
                  <b>Bank feeds and payroll providers</b>
                  <p>
                    Flow has no live bank feed yet. Ask Flow in chat to import a statement file. Pay
                    files come from pay runs.
                  </p>
                </div>
                <Link className="ghost btn-sm" href="/chat">
                  Ask Flow
                </Link>
              </div>

              <h3 style={{ marginTop: 26 }}>Rules in plain English</h3>
              <p className="muted" style={{ marginTop: 0 }}>
                Write a company rule the way you would tell a person. Flow reads these in every
                chat. A rule never lets Flow approve, post, or pay money.
              </p>
              <form
                onSubmit={addPlainRule}
                className="row"
                style={{ alignItems: "flex-end", flexWrap: "wrap" }}
              >
                <div style={{ flex: "1 1 280px" }}>
                  <label htmlFor="plain-rule">New rule</label>
                  <input
                    id="plain-rule"
                    value={rulesText}
                    onChange={(e) => setRulesText(e.target.value)}
                    placeholder="Auto-pay bills under $1,000. Require a second OK for payroll changes over 10%."
                  />
                </div>
                <button
                  type="submit"
                  className="primary btn-sm"
                  disabled={busy || !rulesText.trim()}
                >
                  Add rule
                </button>
              </form>
              {memories.length === 0 ? (
                <p className="muted" style={{ marginTop: 12 }}>
                  No rules yet. Add one above, or teach Flow in chat.
                </p>
              ) : (
                <div style={{ marginTop: 10 }}>
                  {memories.map((m: any) => (
                    <div
                      key={m.id}
                      className="row spread"
                      style={{
                        padding: "10px 0",
                        borderTop: "1px solid var(--line)",
                        alignItems: "flex-start",
                        gap: 12,
                      }}
                    >
                      <div style={{ minWidth: 0 }}>
                        <p style={{ margin: "0 0 2px", fontSize: 13.5 }}>{m.body}</p>
                        <p className="muted" style={{ margin: 0, fontSize: 11.5 }}>
                          Rule · added {String(m.createdAt ?? m.created_at ?? "").slice(0, 10)}
                        </p>
                      </div>
                      <button
                        type="button"
                        className="ghost btn-sm"
                        disabled={busy}
                        onClick={() =>
                          void run(async () => {
                            await agentApi.deleteMemory(m.id);
                            await loadMemories();
                          }, "Rule deleted.")
                        }
                      >
                        Remove
                      </button>
                    </div>
                  ))}
                </div>
              )}

              <h3 style={{ marginTop: 26 }}>Guardrails that always hold</h3>
              <div className="rule-fixed">
                <div className="rule-row">
                  <span className="badge good">Always allowed</span>
                  <span>Read records and prepare drafts. Nothing is saved until you say so.</span>
                </div>
                <div className="rule-row">
                  <span className="badge warn">Always asks</span>
                  <span>Any change that writes a record, sends a message, or moves a file.</span>
                </div>
                <div className="rule-row">
                  <span className="badge bad">Never</span>
                  <span>
                    Approve, post, or pay money. Only a person can do that. The server refuses it
                    for the agent.
                  </span>
                </div>
              </div>
              <div className="settings-row">
                <div className="settings-row-text">
                  <b>Who can approve, and up to what amount</b>
                  <p>Set approval limits, roles, and who can see each area on the Access page.</p>
                </div>
                <Link className="ghost btn-sm" href="/access">
                  Open Access
                </Link>
              </div>
            </section>
          )}

          {active === "general" && (
            <section className="card settings-section" id="general">
              <h3 style={{ marginTop: 0 }}>General</h3>
              <div className="settings-row">
                <div className="settings-row-text">
                  <b>Appearance</b>
                  <p>Light, dark, system, or an imported theme. Saved on this device.</p>
                </div>
                <div className="settings-choice" role="group" aria-label="Theme">
                  {(["light", "dark", "system"] as ThemeMode[]).map((m) => (
                    <button
                      key={m}
                      type="button"
                      className={mode === m ? "on" : ""}
                      onClick={() => setMode(m)}
                    >
                      {m === "light" ? (
                        <IconSun width={14} height={14} />
                      ) : m === "dark" ? (
                        <IconMoon width={14} height={14} />
                      ) : (
                        <IconMonitorIcon />
                      )}
                      {m === "light" ? "Light" : m === "dark" ? "Dark" : "System"}
                    </button>
                  ))}
                  {custom && (
                    <button
                      type="button"
                      className={mode === "custom" ? "on" : ""}
                      onClick={() => setMode("custom")}
                    >
                      Custom
                    </button>
                  )}
                </div>
              </div>
              <div className="theme-opts" style={{ marginTop: 12 }}>
                {(["light", "dark", "system"] as ThemeMode[]).map((m) => (
                  <button
                    key={m}
                    type="button"
                    className={`theme-opt ${mode === m ? "on" : ""}`}
                    onClick={() => setMode(m)}
                  >
                    <span className="theme-swatch">
                      <span
                        className={
                          m === "light" ? "sw-light-a" : m === "dark" ? "sw-dark-a" : "sw-sys-a"
                        }
                      />
                      <span
                        className={
                          m === "light" ? "sw-light-b" : m === "dark" ? "sw-dark-b" : "sw-sys-b"
                        }
                      />
                      <span
                        className={
                          m === "light" ? "sw-light-c" : m === "dark" ? "sw-dark-c" : "sw-sys-c"
                        }
                      />
                    </span>
                    {m === "light" ? "Light" : m === "dark" ? "Dark" : "System"}
                  </button>
                ))}
              </div>
              <div className="settings-row" style={{ marginTop: 8 }}>
                <div className="settings-row-text">
                  <b>Import theme file</b>
                  <p>
                    iTerm2 .itermcolors or VS Code JSON color theme. Repaints background, text,
                    lines, and buttons on this device.{themeName ? ` Current: ${themeName}.` : ""}
                  </p>
                </div>
                <span className="row">
                  <input
                    ref={themeFile}
                    type="file"
                    accept=".itermcolors,.json"
                    style={{ display: "none" }}
                    onChange={pickThemeFile}
                    aria-label="Theme file"
                  />
                  <button
                    className="ghost btn-sm"
                    disabled={busy}
                    onClick={() => themeFile.current?.click()}
                  >
                    Choose file
                  </button>
                  {custom && (
                    <button className="ghost btn-sm" disabled={busy} onClick={clearCustom}>
                      Clear
                    </button>
                  )}
                </span>
              </div>
              <div className="settings-row">
                <div className="settings-row-text">
                  <b>Open Chat on login</b>
                  <p>Where Flow takes you after sign-in. Saved on this device.</p>
                </div>
                <div className="settings-choice" role="group" aria-label="Open on login">
                  <button
                    type="button"
                    className={openChatOnLogin ? "on" : ""}
                    onClick={() => {
                      setOpenChatOnLogin(true);
                      localStorage.setItem("flow_open_chat", "1");
                      setMsg("Chat will open on login.");
                    }}
                  >
                    Chat
                  </button>
                  <button
                    type="button"
                    className={!openChatOnLogin ? "on" : ""}
                    onClick={() => {
                      setOpenChatOnLogin(false);
                      localStorage.setItem("flow_open_chat", "0");
                      setMsg("Home will open on login.");
                    }}
                  >
                    Home
                  </button>
                </div>
              </div>
              <div className="settings-row">
                <div className="settings-row-text">
                  <b>Sending while the agent works</b>
                  <p>
                    Queue sends your next message after the reply. Steer changes the current job.
                    Saved on this device; Chat uses Queue today.
                  </p>
                </div>
                <div className="settings-choice" role="group" aria-label="Sending while busy">
                  <button
                    type="button"
                    className={sendWhileBusy === "queue" ? "on" : ""}
                    onClick={() => {
                      setSendWhileBusy("queue");
                      localStorage.setItem("flow_send_while_busy", "queue");
                    }}
                  >
                    Queue
                  </button>
                  <button
                    type="button"
                    className={sendWhileBusy === "steer" ? "on" : ""}
                    onClick={() => {
                      setSendWhileBusy("steer");
                      localStorage.setItem("flow_send_while_busy", "steer");
                      setMsg("Steer saved. Chat still queues until the agent supports steering.");
                    }}
                  >
                    Steer
                  </button>
                </div>
              </div>
            </section>
          )}

          {active === "account" && (
            <section className="card settings-section" id="account">
              <h3 style={{ marginTop: 0 }}>Account</h3>
              <div className="settings-row">
                <div className="settings-row-text">
                  <b>Email</b>
                  <p>{profile?.email ?? "Loading…"}</p>
                </div>
                {role && <span className="badge accent">{role}</span>}
              </div>
              <div className="settings-row">
                <div className="settings-row-text">
                  <b>Email check</b>
                  <p>
                    {profile?.email_verified === false
                      ? "Not checked yet. Open the link we sent you, or send a new one."
                      : "Checked. Flow can send you sign-in and security mail."}
                  </p>
                </div>
                {profile?.email_verified === false ? (
                  <button
                    className="ghost btn-sm"
                    disabled={busy}
                    onClick={() =>
                      run(async () => {
                        const r = await api.resendVerification();
                        if (r.status === "already_verified")
                          setProfile((p: any) => ({ ...p, email_verified: true }));
                      }, "If your email was not checked, a new link is on the way.")
                    }
                  >
                    Send new link
                  </button>
                ) : (
                  <span className="badge">Checked</span>
                )}
              </div>
              <div className="settings-row">
                <div className="settings-row-text">
                  <b>Name</b>
                  <p>{profile?.name || "—"}</p>
                </div>
              </div>
              <div className="settings-row">
                <div className="settings-row-text">
                  <b>Company</b>
                  <p>
                    {tenant?.name ?? "—"}
                    {tenant?.country ? ` · ${tenant.country}` : ""}
                    {tenant?.currency ? ` · ${tenant.currency}` : ""}
                  </p>
                </div>
                <button
                  className="ghost btn-sm"
                  disabled={busy}
                  onClick={() =>
                    run(async () => {
                      await api.mfaStatus();
                    }, "Account reloaded.")
                  }
                >
                  Refresh
                </button>
              </div>
              <div className="settings-row">
                <div className="settings-row-text">
                  <b>Sign out everywhere</b>
                  <p>
                    Revokes every session for this login, on every device. You will need to sign in
                    again here.
                  </p>
                </div>
                <button className="danger btn-sm" disabled={busy} onClick={signOutEverywhere}>
                  Sign out everywhere
                </button>
              </div>
              <div className="settings-row">
                <div className="settings-row-text">
                  <b>Log out here</b>
                  <p>Clears this browser only. Other devices stay signed in.</p>
                </div>
                <button
                  className="ghost btn-sm"
                  onClick={() => {
                    clearSession();
                    router.push("/login");
                  }}
                >
                  <IconLogout width={14} height={14} /> Log out
                </button>
              </div>
            </section>
          )}

          {active === "security" && (
            <section className="card settings-section" id="security">
              <h3 style={{ marginTop: 0 }}>Security</h3>
              <div className="settings-row">
                <div className="settings-row-text">
                  <b>Two-step sign-in (authenticator app)</b>
                  <p>
                    {mfaEnabled === null
                      ? "Status could not be loaded."
                      : mfaEnabled
                        ? "On. Flow asks for a 6-digit code after your password."
                        : "Off. Turn it on to protect pay and bank data."}
                  </p>
                </div>
                {mfaEnabled !== null && (
                  <span className={`badge ${mfaEnabled ? "good" : "warn"}`}>
                    {mfaEnabled ? "On" : "Off"}
                  </span>
                )}
              </div>
              {!mfaEnabled && (
                <div style={{ padding: "10px 0" }}>
                  <p className="muted" style={{ marginTop: 0 }}>
                    Start enrollment, add the secret to your authenticator app, then enter the
                    6-digit code to turn it on. Save the recovery codes — each works once.
                  </p>
                  {mfaSecret ? (
                    <form
                      className="settings-form"
                      onSubmit={(e) => {
                        e.preventDefault();
                        run(async () => {
                          const out = await api.mfaConfirm(mfaCode.trim());
                          setRecoveryCodes(
                            Array.isArray(out?.recovery_codes) ? out.recovery_codes : [],
                          );
                          setMfaSecret("");
                          setMfaCode("");
                          setMfaEnabled(true);
                        }, "Two-step sign-in is on. Save your recovery codes now.");
                      }}
                    >
                      <label>Secret (add this to your app)</label>
                      <div className="settings-secret">{mfaSecret}</div>
                      <label>6-digit code</label>
                      <input
                        inputMode="numeric"
                        value={mfaCode}
                        onChange={(e) => setMfaCode(e.target.value)}
                        placeholder="123456"
                        required
                      />
                      <button
                        className="primary btn-sm"
                        disabled={busy}
                        type="submit"
                        style={{ justifySelf: "start" }}
                      >
                        Confirm and turn on
                      </button>
                    </form>
                  ) : (
                    <button
                      className="primary btn-sm"
                      disabled={busy}
                      onClick={() =>
                        run(async () => {
                          const out = await api.mfaEnroll();
                          setMfaSecret(out?.secret ?? "");
                          if (!out?.secret) throw new Error("No secret returned. Try again.");
                        }, "Enrollment started. Add the secret to your app, then enter the code.")
                      }
                    >
                      <IconKey width={14} height={14} /> Start enrollment
                    </button>
                  )}
                </div>
              )}
              {mfaEnabled && (
                <form
                  className="settings-form"
                  style={{ padding: "10px 0" }}
                  onSubmit={(e) => {
                    e.preventDefault();
                    run(async () => {
                      await api.mfaDisable(mfaCode.trim());
                      setMfaEnabled(false);
                      setMfaCode("");
                    }, "Two-step sign-in is off.");
                  }}
                >
                  <label>Enter a current 6-digit code to turn it off</label>
                  <div className="row">
                    <input
                      inputMode="numeric"
                      value={mfaCode}
                      onChange={(e) => setMfaCode(e.target.value)}
                      placeholder="123456"
                      required
                      style={{ maxWidth: 180 }}
                    />
                    <button className="danger btn-sm" disabled={busy} type="submit">
                      Turn off
                    </button>
                  </div>
                </form>
              )}
              {recoveryCodes.length > 0 && (
                <div style={{ padding: "10px 0" }}>
                  <b>Recovery codes — save them now, shown once</b>
                  <div className="settings-secret" style={{ marginTop: 8 }}>
                    {recoveryCodes.join("\n")}
                  </div>
                  <button
                    className="ghost btn-sm"
                    style={{ marginTop: 8 }}
                    onClick={() => {
                      navigator.clipboard?.writeText(recoveryCodes.join("\n"));
                      setMsg("Recovery codes copied.");
                    }}
                  >
                    Copy codes
                  </button>
                </div>
              )}

              {admin ? (
                <>
                  <h3 style={{ marginTop: 20 }}>API keys</h3>
                  <p className="muted" style={{ marginTop: 0 }}>
                    Keys call Flow as code. Scopes: read = view only, write = read + draft/pay
                    actions still need policy, admin = everything. The secret is shown once.
                  </p>
                  {newKey && (
                    <div style={{ marginBottom: 12 }}>
                      <b>New key — copy it now, shown once</b>
                      <div className="settings-secret" style={{ marginTop: 8 }}>
                        {newKey}
                      </div>
                      <button
                        className="ghost btn-sm"
                        style={{ marginTop: 8 }}
                        onClick={() => {
                          navigator.clipboard?.writeText(newKey);
                          setMsg("API key copied.");
                        }}
                      >
                        Copy key
                      </button>
                    </div>
                  )}
                  <form
                    className="settings-form"
                    onSubmit={(e) => {
                      e.preventDefault();
                      run(async () => {
                        const out = await api.createApiKey({
                          name: keyName.trim(),
                          scopes: [keyScope],
                        });
                        setNewKey(out?.key ?? "");
                        setKeyName("");
                        setKeys(await api.apiKeys());
                        if (!out?.key)
                          throw new Error("Saved but no key returned. Check with support.");
                      }, "API key created.");
                    }}
                  >
                    <div className="grid cols2">
                      <div>
                        <label>Name</label>
                        <input
                          value={keyName}
                          onChange={(e) => setKeyName(e.target.value)}
                          placeholder="Payroll sync"
                          required
                        />
                      </div>
                      <div>
                        <label>Scope</label>
                        <div
                          className="settings-choice"
                          role="group"
                          aria-label="Key scope"
                          style={{ marginTop: 2 }}
                        >
                          {(["read", "write", "admin"] as const).map((s) => (
                            <button
                              key={s}
                              type="button"
                              className={keyScope === s ? "on" : ""}
                              onClick={() => setKeyScope(s)}
                            >
                              {s}
                            </button>
                          ))}
                        </div>
                      </div>
                    </div>
                    <button
                      className="primary btn-sm"
                      disabled={busy}
                      type="submit"
                      style={{ justifySelf: "start" }}
                    >
                      Create key
                    </button>
                  </form>
                  {keys.length === 0 ? (
                    <p className="muted">No keys yet.</p>
                  ) : (
                    keys.map((k: any) => (
                      <div key={k.id} className="settings-row">
                        <div className="settings-row-text">
                          <b>{k.name || "Unnamed key"}</b>
                          <p>
                            {Array.isArray(k.scopes) && k.scopes.length
                              ? k.scopes.join(", ")
                              : "full access (legacy)"}{" "}
                            · created {String(k.created_at ?? "").slice(0, 10)}
                            {k.last_used_at
                              ? ` · last used ${String(k.last_used_at).slice(0, 10)}`
                              : " · never used"}
                          </p>
                        </div>
                        {k.revoked ? (
                          <span className="badge bad">Revoked</span>
                        ) : (
                          <button
                            className="danger btn-sm"
                            disabled={busy}
                            onClick={() =>
                              run(async () => {
                                await api.revokeApiKey(k.id);
                                setKeys(await api.apiKeys());
                              }, "Key revoked.")
                            }
                          >
                            Revoke
                          </button>
                        )}
                      </div>
                    ))
                  )}
                </>
              ) : (
                <p className="muted" style={{ marginTop: 16 }}>
                  API keys are owner/admin only. Your role is {role || "member"}.
                </p>
              )}
            </section>
          )}

          {active === "company" && (
            <section className="card settings-section" id="company">
              <h3 style={{ marginTop: 0 }}>Company</h3>
              <div className="settings-row">
                <div className="settings-row-text">
                  <b>{tenant?.name ?? "My organization"}</b>
                  <p>
                    {tenant?.country ? `Country ${tenant.country}` : ""}
                    {tenant?.currency ? ` · ${tenant.currency}` : ""} · your role {role}
                  </p>
                </div>
                <span className="row">
                  <Link
                    href="/organization"
                    className="primary btn-sm"
                    style={{ textDecoration: "none" }}
                  >
                    Organization settings
                  </Link>
                  <Link href="/access" className="ghost btn-sm" style={{ textDecoration: "none" }}>
                    People and access
                  </Link>
                </span>
              </div>
              <p className="muted" style={{ marginTop: 8 }}>
                Organization profile, custom fields, teams, locations, departments, cost centres,
                projects, and legal entities live in <Link href="/organization">Organization</Link>.
                Members, invitations, roles, permissions, ownership, and approval limits live in{" "}
                <Link href="/access">Access</Link>.
              </p>

              <h3 style={{ marginTop: 20 }}>Company state</h3>
              <div className="settings-row" aria-busy={!lifecycle && !lifecycleErr}>
                <div className="settings-row-text">
                  <b>
                    {!lifecycle && !lifecycleErr
                      ? "Checking…"
                      : lifecycleErr
                        ? "State not known"
                        : lifecycle?.status === "suspended"
                          ? "Paused"
                          : lifecycle?.status === "deleted" || lifecycle?.status === "closed"
                            ? "Closed"
                            : "Active"}
                  </b>
                  <p>
                    {!lifecycle && !lifecycleErr
                      ? "Reading the current state."
                      : lifecycleErr
                        ? "Flow could not read the company state. Refresh to try again."
                        : lifecycle?.status === "suspended"
                          ? "Nobody can sign in to this company. You can open it again from the restore page."
                          : lifecycle?.status === "deleted" || lifecycle?.status === "closed"
                            ? lifecycle?.restore_until
                              ? `Records are kept. An owner can restore the company until ${lifecycle.restore_until.slice(0, 10)}.`
                              : "Records are kept, but the 30-day restore window has passed. Contact support."
                            : "Everyone with access can work as usual. Pausing stops all access at once. Closing keeps the records for 30 days so an owner can restore them."}
                  </p>
                </div>
                {lifecycleErr && (
                  <button className="ghost btn-sm" onClick={() => void loadLifecycle()}>
                    Try again
                  </button>
                )}
                {role === "owner" && lifecycle?.status === "active" && (
                  <span className="row" style={{ gap: 8 }}>
                    <button
                      className="ghost btn-sm"
                      disabled={busy}
                      onClick={() => setCompanyDialog("pause")}
                    >
                      Pause company
                    </button>
                    <button
                      className="danger btn-sm"
                      disabled={busy}
                      onClick={() => setCompanyDialog("close")}
                    >
                      Close company
                    </button>
                  </span>
                )}
              </div>

              <ConfirmDialog
                open={companyDialog === "pause"}
                title="Pause this company?"
                text="Nobody can sign in or use Flow until an owner restores it. Every record is kept."
                confirmLabel="Pause company"
                busy={busy}
                onCancel={() => setCompanyDialog(null)}
                onConfirm={() => {
                  setCompanyDialog(null);
                  run(async () => {
                    await api.suspendTenant();
                    window.location.assign("/restore");
                  }, "Company paused.");
                }}
              />
              <ConfirmDialog
                open={companyDialog === "close"}
                title="Close this company?"
                text="Everyone loses access. Records stay for 30 days so an owner can restore the company. After that, support removes them."
                confirmLabel="Close company"
                danger
                requireText="CLOSE"
                busy={busy}
                onCancel={() => setCompanyDialog(null)}
                onConfirm={() => {
                  setCompanyDialog(null);
                  run(async () => {
                    await api.deleteTenant();
                    window.location.assign("/restore");
                  }, "Company closed.");
                }}
              />

              <h3 style={{ marginTop: 20 }}>Limits</h3>
              <div className="settings-row">
                <div className="settings-row-text">
                  <b>People and employee records</b>
                  <p>
                    {quotas
                      ? `${quotas.usage.members} of ${quotas.limits.max_members} people · ${quotas.usage.employees} of ${quotas.limits.max_employees} employee records · ${quotas.usage.agent_runs_month} of ${quotas.limits.max_agent_runs_month} agent runs this month.`
                      : "Limits are not shown for your role, or could not load."}
                  </p>
                </div>
              </div>
              {role === "owner" ? (
                <form
                  className="settings-row"
                  onSubmit={(e) => {
                    e.preventDefault();
                    run(async () => {
                      const q = await api.setQuotas({
                        max_members: Number(quotaMembers),
                        max_employees: Number(quotaEmployees),
                        max_agent_runs_month: Number(quotaAgentRuns),
                      });
                      setQuotas(q);
                    }, "Limits saved. The change is in the audit log.");
                  }}
                >
                  <div className="settings-row-text">
                    <b>Change the limits</b>
                    <p>
                      The cap applies to this company only. Invites and new employee records stop
                      with a clear message past the cap.
                    </p>
                    <span className="row" style={{ gap: 10, marginTop: 6, flexWrap: "wrap" }}>
                      <label htmlFor="quota-members">Max people</label>
                      <input
                        id="quota-members"
                        type="number"
                        min={1}
                        max={100000}
                        style={{ width: 110 }}
                        value={quotaMembers}
                        onChange={(e) => setQuotaMembers(e.target.value)}
                      />
                      <label htmlFor="quota-employees">Max employee records</label>
                      <input
                        id="quota-employees"
                        type="number"
                        min={1}
                        max={100000}
                        style={{ width: 110 }}
                        value={quotaEmployees}
                        onChange={(e) => setQuotaEmployees(e.target.value)}
                      />
                      <label htmlFor="quota-agent">Max agent runs a month</label>
                      <input
                        id="quota-agent"
                        type="number"
                        min={1}
                        max={1000000}
                        style={{ width: 110 }}
                        value={quotaAgentRuns}
                        onChange={(e) => setQuotaAgentRuns(e.target.value)}
                      />
                    </span>
                  </div>
                  <button className="primary btn-sm" type="submit" disabled={busy}>
                    Save limits
                  </button>
                </form>
              ) : (
                <p className="muted" style={{ marginTop: 8 }}>
                  Only an owner can change these limits.
                </p>
              )}

              <h3 style={{ marginTop: 20 }}>Country packs</h3>
              <div className="settings-row">
                <div className="settings-row-text">
                  <b>Install a country pack</b>
                  <p>
                    Packs add accounts, pay elements, tax rules, payslip templates, and agent
                    policies for a country.
                  </p>
                </div>
                <span className="row" style={{ flexWrap: "wrap" }}>
                  <button
                    className="ghost btn-sm"
                    disabled={busy}
                    onClick={() =>
                      run(async () => {
                        await api.installUSPack();
                      }, "US pack installed: accounts, pay elements, tax rules, payslip template, agent policies.")
                    }
                  >
                    Install US pack
                  </button>
                  <button
                    className="ghost btn-sm"
                    disabled={busy}
                    onClick={() =>
                      run(async () => {
                        await api.installUKPack();
                      }, "UK pack installed.")
                    }
                  >
                    UK
                  </button>
                  <button
                    className="ghost btn-sm"
                    disabled={busy}
                    onClick={() =>
                      run(async () => {
                        await api.installGMPack();
                      }, "Gambia pack installed.")
                    }
                  >
                    Gambia
                  </button>
                  <button
                    className="ghost btn-sm"
                    disabled={busy}
                    onClick={() =>
                      run(async () => {
                        await api.installKEPack();
                      }, "Kenya pack installed.")
                    }
                  >
                    Kenya
                  </button>
                  <button
                    className="ghost btn-sm"
                    disabled={busy}
                    onClick={() =>
                      run(async () => {
                        await api.installTZPack();
                      }, "Tanzania pack installed.")
                    }
                  >
                    Tanzania
                  </button>
                  <button
                    className="ghost btn-sm"
                    disabled={busy}
                    onClick={() =>
                      run(async () => {
                        await api.installNGPack();
                      }, "Nigeria pack installed.")
                    }
                  >
                    Nigeria
                  </button>
                </span>
              </div>
              <p className="muted" style={{ marginTop: 8 }}>
                Country packs are data, not code. For other countries, add rules and fields under
                Rules &amp; fields in this menu. No deploy needed.
              </p>
            </section>
          )}

          {active === "knowledge" && (
            <section className="card settings-section" id="knowledge">
              <h3 style={{ marginTop: 0 }}>Knowledge documents</h3>
              <p className="muted" style={{ marginTop: 0 }}>
                Documents feed the agent. Search returns short excerpts, never whole files.
              </p>
              <div className="grid cols2">
                <form className="settings-form" onSubmit={addDoc}>
                  <div>
                    <label>Title</label>
                    <input
                      required
                      value={docForm.title}
                      onChange={(e) => setDocForm({ ...docForm, title: e.target.value })}
                    />
                  </div>
                  <div>
                    <label>Kind</label>
                    <select
                      value={docForm.source_kind}
                      onChange={(e) => setDocForm({ ...docForm, source_kind: e.target.value })}
                    >
                      <option value="text">text</option>
                      <option value="url">url</option>
                    </select>
                  </div>
                  {docForm.source_kind === "url" && (
                    <div>
                      <label>URL</label>
                      <input
                        value={docForm.source_url}
                        onChange={(e) => setDocForm({ ...docForm, source_url: e.target.value })}
                      />
                    </div>
                  )}
                  <div>
                    <label>Body</label>
                    <textarea
                      rows={6}
                      value={docForm.body}
                      onChange={(e) => setDocForm({ ...docForm, body: e.target.value })}
                    />
                  </div>
                  <button
                    className="primary btn-sm"
                    disabled={busy}
                    type="submit"
                    style={{ justifySelf: "start" }}
                  >
                    Save document
                  </button>
                </form>
                <div>
                  <label>Search knowledge</label>
                  <div className="row">
                    <input
                      value={knowQuery}
                      onChange={(e) => setKnowQuery(e.target.value)}
                      placeholder="Search words…"
                      style={{ flex: 1 }}
                      onKeyDown={(e) => {
                        if (e.key === "Enter") void searchKnowledge();
                      }}
                    />
                    <button className="ghost btn-sm" disabled={busy} onClick={searchKnowledge}>
                      Search
                    </button>
                  </div>
                  {knowResults.map((r, i) => (
                    <div
                      key={r.id ?? i}
                      style={{ borderBottom: "1px solid var(--line)", padding: "8px 0" }}
                    >
                      <b>{r.title}</b>
                      <p className="muted" style={{ whiteSpace: "pre-wrap" }}>
                        {r.excerpt}
                      </p>
                    </div>
                  ))}
                  <h3 style={{ marginTop: 14 }}>Documents ({docs.length})</h3>
                  {docs.length === 0 ? (
                    <p className="muted">No documents yet.</p>
                  ) : (
                    docs.map((d) => (
                      <div
                        key={d.id}
                        className="row spread"
                        style={{ padding: "6px 0", borderBottom: "1px solid var(--line)" }}
                      >
                        <span>{d.title}</span>
                        <button
                          className="danger btn-sm"
                          disabled={busy}
                          onClick={() =>
                            run(async () => {
                              await agentApi.deleteKnowledge(d.id);
                              await loadKnowledge();
                            }, "Document deleted.")
                          }
                        >
                          Delete
                        </button>
                      </div>
                    ))
                  )}
                </div>
              </div>
            </section>
          )}

          {active === "memory" && (
            <section className="card settings-section" id="memory">
              <h3 style={{ marginTop: 0 }}>Agent memory</h3>
              <p className="muted" style={{ marginTop: 0 }}>
                What your company taught the agent. Delete anything here and the agent stops using
                it. Deletes are recorded in the audit log.
              </p>
              <label>Search memory</label>
              <div className="row">
                <input
                  value={memQuery}
                  onChange={(e) => setMemQuery(e.target.value)}
                  placeholder="Search words…"
                  style={{ flex: 1 }}
                  onKeyDown={(e) => {
                    if (e.key === "Enter") void searchMemories();
                  }}
                />
                <button className="ghost btn-sm" disabled={busy} onClick={searchMemories}>
                  Search
                </button>
              </div>
              {memResults.length > 0 && (
                <div style={{ marginTop: 8 }}>
                  {memResults.map((m: any) => (
                    <div
                      key={m.id}
                      style={{ padding: "8px 0", borderBottom: "1px solid var(--line)" }}
                    >
                      <p className="muted" style={{ margin: "4px 0 0" }}>
                        {m.body}
                      </p>
                    </div>
                  ))}
                </div>
              )}
              <h3 style={{ marginTop: 16 }}>All memories ({memories.length})</h3>
              {memories.length === 0 ? (
                <p className="muted">
                  No memories yet. Teach the agent in Chat, for example: “Bonuses always need
                  manager sign-off first.”
                </p>
              ) : (
                memories.map((m: any) => (
                  <div
                    key={m.id}
                    className="row spread"
                    style={{
                      padding: "8px 0",
                      borderBottom: "1px solid var(--line)",
                      alignItems: "flex-start",
                    }}
                  >
                    <div style={{ minWidth: 0 }}>
                      <p className="muted" style={{ margin: "4px 0 0" }}>
                        {m.body}
                      </p>
                      <p className="muted" style={{ margin: "2px 0 0", fontSize: 12 }}>
                        {String(m.createdAt ?? m.created_at ?? "").slice(0, 10)}
                      </p>
                    </div>
                    <button
                      className="danger btn-sm"
                      disabled={busy}
                      onClick={() =>
                        run(async () => {
                          await agentApi.deleteMemory(m.id);
                          await loadMemories();
                        }, "Memory deleted.")
                      }
                    >
                      Delete
                    </button>
                  </div>
                ))
              )}
            </section>
          )}

          {active === "agent" && (
            <section className="card settings-section" id="agent">
              <h3 style={{ marginTop: 0 }}>Agent rules</h3>
              <p className="muted" style={{ marginTop: 0 }}>
                Flow may read freely and prepare drafts. These limits always hold, whatever anyone
                sets here.
              </p>
              <div className="rule-fixed">
                <div className="rule-row">
                  <span className="badge good">Always allowed</span>
                  <span>Read records and prepare drafts. Nothing is saved until you say so.</span>
                </div>
                <div className="rule-row">
                  <span className="badge warn">Always asks</span>
                  <span>Any change that writes a record, sends a message, or moves a file.</span>
                </div>
                <div className="rule-row">
                  <span className="badge bad">Never</span>
                  <span>
                    Approve, post, or pay money. Only a person can do that. The server refuses it
                    for the agent.
                  </span>
                </div>
              </div>

              <h3 style={{ marginTop: 22 }}>Starting access level for new chats</h3>
              <div className="settings-row">
                <div className="settings-row-text">
                  <b>
                    {defaultMode === "ask"
                      ? "Ask before changes"
                      : defaultMode === "autonomous"
                        ? "Auto"
                        : "Full access"}
                  </b>
                  <p>
                    {defaultMode === "ask"
                      ? "Reads run. Every change shows a card first. This is the safe choice."
                      : defaultMode === "autonomous"
                        ? "Flow acts when the step is clear and asks when it is not."
                        : "Flow acts with no card. Use it only for a short, clear job."}
                  </p>
                </div>
                <div className="settings-choice" role="group" aria-label="Starting access level">
                  {(["ask", "autonomous", "full"] as const).map((m) => (
                    <button
                      key={m}
                      type="button"
                      className={defaultMode === m ? "on" : ""}
                      onClick={() => {
                        setDefaultMode(m);
                        try {
                          localStorage.setItem("flow_mode", m);
                        } catch {}
                        setMsg("Starting access level saved on this device.");
                      }}
                    >
                      {m === "ask" ? "Ask" : m === "autonomous" ? "Auto" : "Full"}
                    </button>
                  ))}
                </div>
              </div>
              <div className="settings-row">
                <div className="settings-row-text">
                  <b>Model in use</b>
                  <p>
                    {agentCfg
                      ? agentCfg.anyReady
                        ? `Server model: ${agentCfg.defaultModel}. A key is set.`
                        : "No model key is set on the server yet. Chats are saved; replies wait."
                      : "The agent service did not answer. Check that it runs."}{" "}
                    People never pick a model.
                  </p>
                </div>
                <Link className="ghost btn-sm" href="/chat">
                  Open chat
                </Link>
              </div>
              <div className="settings-row">
                <div className="settings-row-text">
                  <b>Areas the agent can search</b>
                  <p>
                    {agentCfg
                      ? `${agentCfg.modules?.length ?? 0} areas loaded. It sees one area at a time, never all at once.`
                      : "Areas load from the agent service."}
                  </p>
                </div>
                <button
                  className="ghost btn-sm"
                  type="button"
                  disabled={busy}
                  onClick={() =>
                    void run(async () => {
                      await loadAgent();
                    })
                  }
                >
                  Refresh
                </button>
              </div>
            </section>
          )}

          {active === "fields" && (
            <section className="card settings-section" id="fields">
              <h3 style={{ marginTop: 0 }}>Rules ({rules.length})</h3>
              <p className="muted" style={{ marginTop: 0 }}>
                Variation is data. A rule is tested, then approved. Only an approved rule runs in
                pay.
              </p>
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>Code</th>
                      <th>Area</th>
                      <th>Rule</th>
                      <th>Status</th>
                      <th></th>
                    </tr>
                  </thead>
                  <tbody>
                    {rules.map((r) => (
                      <tr key={r.id}>
                        <td>{r.code}</td>
                        <td>{r.module}</td>
                        <td
                          className="muted"
                          style={{ maxWidth: 320, overflow: "hidden", textOverflow: "ellipsis" }}
                        >
                          {r.expression}
                        </td>
                        <td>
                          <span className={`badge ${r.status === "draft" ? "warn" : "good"}`}>
                            {r.status}
                          </span>
                        </td>
                        <td>
                          {r.status === "draft" && (
                            <button
                              className="btn-sm"
                              disabled={busy}
                              onClick={() =>
                                void run(async () => {
                                  await api.approveRule(r.id);
                                  await loadFields();
                                }, "Rule approved. It now runs.")
                              }
                            >
                              Approve
                            </button>
                          )}
                        </td>
                      </tr>
                    ))}
                    {rules.length === 0 && (
                      <tr>
                        <td colSpan={5} className="muted">
                          No custom rules yet. Country rules come from the pack.
                        </td>
                      </tr>
                    )}
                  </tbody>
                </table>
              </div>
              <div className="grid cols2" style={{ marginTop: 14 }}>
                <div>
                  <label htmlFor="rule-code">Rule code</label>
                  <input
                    id="rule-code"
                    value={ruleCode}
                    onChange={(e) => setRuleCode(e.target.value)}
                  />
                </div>
                <div>
                  <label htmlFor="rule-expr">Rule in numbers only</label>
                  <input
                    id="rule-expr"
                    value={ruleExpr}
                    onChange={(e) => setRuleExpr(e.target.value)}
                  />
                </div>
              </div>
              <div className="row" style={{ marginTop: 10 }}>
                <button
                  className="ghost btn-sm"
                  disabled={busy || !ruleExpr.trim()}
                  onClick={() =>
                    void run(async () => {
                      await api.testRule(ruleExpr, []);
                    }, "Rule test passed.")
                  }
                >
                  Test rule
                </button>
                <button
                  className="primary btn-sm"
                  disabled={busy || !ruleCode.trim() || !ruleExpr.trim()}
                  onClick={() =>
                    void run(async () => {
                      await api.createRule({
                        code: ruleCode,
                        scope: "tenant",
                        module: "payroll",
                        expression: ruleExpr,
                        params: {},
                        test_cases: [],
                      });
                      await loadFields();
                    }, "Rule drafted. Approve it before it runs.")
                  }
                >
                  Save draft rule
                </button>
              </div>

              <h3 style={{ marginTop: 24 }}>Fields on your records</h3>
              <p className="muted" style={{ marginTop: 0 }}>
                Add a field without a deploy. New fields start empty.
              </p>
              {objects.map((o) => (
                <div
                  key={o.key}
                  style={{ borderBottom: "1px solid var(--line)", padding: "8px 0" }}
                >
                  <b>{o.label}</b> {o.is_core && <span className="badge accent">core</span>}
                  <div className="chip-row" style={{ marginTop: 6 }}>
                    {(o.fields ?? []).map((f: any) => (
                      <span key={f.key} className="badge">
                        {f.label ?? f.key}
                      </span>
                    ))}
                    {(o.fields ?? []).length === 0 && (
                      <span className="muted" style={{ fontSize: 12.5 }}>
                        No fields yet
                      </span>
                    )}
                  </div>
                </div>
              ))}
              <div className="grid cols2" style={{ marginTop: 12 }}>
                <div>
                  <label htmlFor="field-key">New field key</label>
                  <input
                    id="field-key"
                    value={fieldKey}
                    onChange={(e) => setFieldKey(e.target.value)}
                  />
                </div>
                <div>
                  <label htmlFor="field-label">New field label</label>
                  <input
                    id="field-label"
                    value={fieldLabel}
                    onChange={(e) => setFieldLabel(e.target.value)}
                  />
                </div>
              </div>
              <button
                className="primary btn-sm"
                style={{ marginTop: 10 }}
                disabled={busy || !fieldKey.trim()}
                onClick={() =>
                  void run(async () => {
                    await api.addField({
                      object_key: "employee",
                      key: fieldKey,
                      label: fieldLabel,
                      type: "text",
                      required: false,
                    });
                    await loadFields();
                  }, "Field added. No deploy needed.")
                }
              >
                Add employee field
              </button>
            </section>
          )}

          {active === "filing" && (
            <section className="card settings-section" id="filing">
              <h3 style={{ marginTop: 0 }}>Payroll tax filing</h3>
              <p className="muted" style={{ marginTop: 0 }}>
                Flow prepares a payroll tax filing from pay that is already posted. It sends nothing
                to a tax office: this build keeps filings on your server. VAT returns are on the VAT
                page.
              </p>
              <div className="grid cols2">
                <div>
                  <label htmlFor="filing-pack">Country pack</label>
                  <select
                    id="filing-pack"
                    value={filingPack}
                    onChange={(e) => setFilingPack(e.target.value)}
                  >
                    <option value="gm/2026">Gambia 2026 (signed)</option>
                    <option value="us/2024">United States 2024 (draft)</option>
                    <option value="gb/2024">United Kingdom 2024 (draft)</option>
                    <option value="ke/2026">Kenya 2026 (draft)</option>
                    <option value="tz/2026">Tanzania 2026 (draft)</option>
                    <option value="ng/2026">Nigeria 2026 (draft)</option>
                  </select>
                </div>
                <div>
                  <label htmlFor="filing-year">Tax year</label>
                  <input
                    id="filing-year"
                    inputMode="numeric"
                    value={filingYear}
                    onChange={(e) => setFilingYear(e.target.value)}
                  />
                </div>
              </div>
              <button
                className="primary btn-sm"
                style={{ marginTop: 10 }}
                disabled={busy}
                onClick={() =>
                  void run(async () => {
                    await api.prepareFiling(filingPack, parseInt(filingYear, 10) || 0);
                    await loadFiling();
                  }, "Filing prepared. Read the reasons before anyone files.")
                }
              >
                Prepare filing
              </button>

              {preps.length === 0 ? (
                <p className="muted" style={{ marginTop: 14 }}>
                  No filings prepared yet.
                </p>
              ) : (
                <div className="table-wrap" style={{ marginTop: 14 }}>
                  <table>
                    <thead>
                      <tr>
                        <th>Pack</th>
                        <th>Year</th>
                        <th>State</th>
                        <th className="num">Gross</th>
                        <th className="num">Tax</th>
                        <th>Why it cannot file</th>
                        <th></th>
                      </tr>
                    </thead>
                    <tbody>
                      {preps.map((p) => (
                        <tr key={p.id}>
                          <td>
                            {p.pack_key}{" "}
                            {p.pack_status && (
                              <span
                                className={`badge ${p.pack_status === "published" ? "good" : "warn"}`}
                              >
                                {p.pack_status}
                              </span>
                            )}
                          </td>
                          <td>{p.tax_year}</td>
                          <td>
                            <span
                              className={`badge ${p.status === "submitted_local" ? "good" : p.ready ? "accent" : "warn"}`}
                            >
                              {p.status === "submitted_local"
                                ? "filed here"
                                : p.ready
                                  ? "ready"
                                  : "not ready"}
                            </span>
                          </td>
                          <td className="num">{moneyFmt(p.gross_cents)}</td>
                          <td className="num">{moneyFmt(p.tax_cents)}</td>
                          <td className="muted" style={{ maxWidth: 300 }}>
                            {(p.reasons ?? []).join("; ") || "—"}
                          </td>
                          <td>
                            {p.ready && p.status === "prepared" && (
                              <button
                                className="btn-sm"
                                disabled={busy}
                                onClick={() =>
                                  void run(async () => {
                                    await api.submitFilingLocal(p.id);
                                    await loadFiling();
                                  }, "Filed on your server. Nothing left the building.")
                                }
                              >
                                File here
                              </button>
                            )}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
              <p className="muted" style={{ marginTop: 12, fontSize: 12.5 }}>
                A draft pack cannot file. Gambia is signed. The other five packs wait for a person
                or an accountant to sign the test sheet.
              </p>
            </section>
          )}

          {active === "golive" && admin && (
            <section className="card settings-section" id="golive">
              <h3 style={{ marginTop: 0 }}>Go live checks</h3>
              <p className="muted" style={{ marginTop: 0 }}>
                The same checks a person runs before a company starts to use Flow for real pay.
              </p>
              <div className="row" style={{ marginBottom: 12 }}>
                <button
                  className="ghost btn-sm"
                  disabled={busy}
                  onClick={() => void loadReadiness()}
                >
                  Run checks
                </button>
                {readiness?.ready !== undefined && (
                  <span className={`badge ${readiness.ready ? "good" : "warn"}`}>
                    {readiness.ready ? "All checks pass" : "Some checks need work"}
                  </span>
                )}
              </div>
              {readyNote && <p className="muted">{readyNote}</p>}
              {readiness?.checks?.length > 0 && (
                <div className="table-wrap">
                  <table>
                    <thead>
                      <tr>
                        <th>Check</th>
                        <th>State</th>
                        <th>What it means</th>
                      </tr>
                    </thead>
                    <tbody>
                      {readiness.checks.map((c: any, i: number) => (
                        <tr key={i}>
                          <td>{c.name ?? c.id}</td>
                          <td>
                            <span className={`badge ${c.ok ? "good" : "warn"}`}>
                              {c.ok ? "pass" : "fix"}
                            </span>
                          </td>
                          <td className="muted">{c.detail}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
            </section>
          )}

          {active === "audit" && (
            <section className="card settings-section" id="audit">
              <h3 style={{ marginTop: 0 }}>Audit log</h3>
              <p className="muted" style={{ marginTop: 0 }}>
                Who did what, when, and the old and new values. Only your company rows show here.
              </p>
              {auditRows.length === 0 ? (
                <p className="muted">No audit rows yet.</p>
              ) : (
                <div className="table-wrap">
                  <table>
                    <thead>
                      <tr>
                        <th>When</th>
                        <th>Who</th>
                        <th>Action</th>
                        <th>Record</th>
                        <th>Before</th>
                        <th>After</th>
                      </tr>
                    </thead>
                    <tbody>
                      {auditRows.map((a: any) => (
                        <tr key={a.id}>
                          <td style={{ whiteSpace: "nowrap" }}>
                            {String(a.created_at ?? "")
                              .slice(0, 19)
                              .replace("T", " ")}
                          </td>
                          <td>{a.actor_email || a.actor_type}</td>
                          <td>{a.action}</td>
                          <td>
                            {a.entity_type}
                            {a.entity_id ? ` ${String(a.entity_id).slice(0, 18)}` : ""}
                          </td>
                          <td
                            style={{ maxWidth: 220, overflow: "hidden", textOverflow: "ellipsis" }}
                          >
                            {a.before ? JSON.stringify(a.before) : "—"}
                          </td>
                          <td
                            style={{ maxWidth: 220, overflow: "hidden", textOverflow: "ellipsis" }}
                          >
                            {a.after ? JSON.stringify(a.after) : "—"}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
              <div className="row" style={{ marginTop: 12 }}>
                <button
                  className="ghost btn-sm"
                  disabled={busy || auditOffset === 0}
                  onClick={() =>
                    run(async () => {
                      await loadAudit(Math.max(0, auditOffset - 50));
                    })
                  }
                >
                  Newer
                </button>
                <button
                  className="ghost btn-sm"
                  disabled={busy || auditRows.length < 50}
                  onClick={() =>
                    run(async () => {
                      await loadAudit(auditOffset + 50);
                    })
                  }
                >
                  Older
                </button>
              </div>
              {admin && (
                <>
                  <h4 style={{ marginBottom: 4 }}>Download as CSV</h4>
                  <p className="muted" style={{ marginTop: 0 }}>
                    Pick a date range or leave both empty for the latest rows. The download asks for
                    a fresh authenticator code, and the export itself is added to the log.
                  </p>
                  <div className="row">
                    <label>
                      From{" "}
                      <input
                        type="date"
                        value={auditFrom}
                        onChange={(e) => setAuditFrom(e.target.value)}
                      />
                    </label>
                    <label>
                      To{" "}
                      <input
                        type="date"
                        value={auditTo}
                        onChange={(e) => setAuditTo(e.target.value)}
                      />
                    </label>
                    <button
                      className="btn-sm"
                      disabled={busy}
                      onClick={() =>
                        run(async () => {
                          const text = await api.auditReportCsv(auditFrom, auditTo);
                          const url = URL.createObjectURL(
                            new Blob(["\ufeff" + text], { type: "text/csv;charset=utf-8" }),
                          );
                          const a = document.createElement("a");
                          a.href = url;
                          a.download = "audit-report.csv";
                          a.click();
                          URL.revokeObjectURL(url);
                          await loadAudit(0);
                        }, "Audit log downloaded. The export is in the log.")
                      }
                    >
                      Download CSV
                    </button>
                  </div>
                </>
              )}
            </section>
          )}

          {active === "integrations" && admin && (
            <section className="card settings-section" id="integrations">
              <div className="settings-row">
                <div className="settings-row-text">
                  <b>Single sign-on (OIDC)</b>
                  <p>Connect an identity provider for this organization.</p>
                </div>
                <Link href="/settings/sso" className="btn-sm">
                  Open SSO settings
                </Link>
              </div>
              <h3>Webhooks</h3>
              <p className="muted" style={{ marginTop: 0 }}>
                Flow sends a signed POST to your URL when an event happens. Common events:
                payroll.posted, journal.posted, invoice.sent, bill.approved.
              </p>
              {webhooks.length === 0 ? (
                <p className="muted">No webhooks yet.</p>
              ) : (
                webhooks.map((w: any) => (
                  <div key={w.id} className="settings-row">
                    <div className="settings-row-text">
                      <b>{w.url}</b>
                      <p>{Array.isArray(w.events) ? w.events.join(", ") : w.events}</p>
                    </div>
                    <span className={`badge ${w.active ? "good" : "bad"}`}>
                      {w.active ? "Active" : "Off"}
                    </span>
                  </div>
                ))
              )}
              <form
                className="settings-form"
                onSubmit={(e) => {
                  e.preventDefault();
                  run(async () => {
                    await api.createWebhook({
                      url: whForm.url.trim(),
                      events: whForm.events
                        .split(",")
                        .map((x) => x.trim())
                        .filter(Boolean),
                      active: true,
                    });
                    setWhForm({ url: "", events: "payroll.posted" });
                    await loadWebhooks();
                  }, "Webhook saved.");
                }}
              >
                <div className="grid cols2">
                  <div>
                    <label>URL</label>
                    <input
                      type="url"
                      required
                      value={whForm.url}
                      onChange={(e) => setWhForm({ ...whForm, url: e.target.value })}
                      placeholder="https://example.com/flow"
                    />
                  </div>
                  <div>
                    <label>Events (comma separated)</label>
                    <input
                      value={whForm.events}
                      onChange={(e) => setWhForm({ ...whForm, events: e.target.value })}
                    />
                  </div>
                </div>
                <button
                  className="primary btn-sm"
                  disabled={busy}
                  type="submit"
                  style={{ justifySelf: "start" }}
                >
                  Add webhook
                </button>
              </form>
              <div className="settings-row" style={{ marginTop: 12 }}>
                <div className="settings-row-text">
                  <b>
                    <IconChat width={14} height={14} /> Agent rules
                  </b>
                  <p>What Flow may do alone, what it must ask, and what it can never do.</p>
                </div>
                <button className="ghost btn-sm" type="button" onClick={() => setActive("agent")}>
                  Open agent rules
                </button>
              </div>
              <div className="settings-row">
                <div className="settings-row-text">
                  <b>
                    <IconSliders width={14} height={14} /> Rules &amp; fields
                  </b>
                  <p>Country variation without code: rules, custom fields.</p>
                </div>
                <button className="ghost btn-sm" type="button" onClick={() => setActive("fields")}>
                  Open rules &amp; fields
                </button>
              </div>
              <div className="settings-row">
                <div className="settings-row-text">
                  <b>
                    <IconCheck width={14} height={14} /> Home
                  </b>
                  <p>Every money draft waits there until a person approves.</p>
                </div>
                <Link className="ghost btn-sm" href="/home">
                  Open Home
                </Link>
              </div>
            </section>
          )}
        </div>
      </div>
    </div>
  );
}

function IconMonitorIcon() {
  return (
    <svg
      width="14"
      height="14"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.8"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden
    >
      <rect x="2.5" y="4" width="19" height="13" rx="2" />
      <path d="M8 21h8M12 17v4" />
    </svg>
  );
}

// ---------- theme file import (iTerm2 + VS Code JSON) ----------
function parseThemeFile(name: string, text: string): Record<string, string> | null {
  const lower = name.toLowerCase();
  if (lower.endsWith(".itermcolors") || text.includes("<plist")) return parseIterm(text);
  try {
    const j = JSON.parse(text);
    const colors = (j.colors ?? {}) as Record<string, string>;
    const bg = colors["editor.background"] || colors["sideBar.background"] || "";
    const fg = colors["editor.foreground"] || colors["sideBar.foreground"] || "";
    const accent =
      colors["button.background"] ||
      colors["focusBorder"] ||
      colors["editorCursor.foreground"] ||
      "";
    const line = colors["sideBar.border"] || colors["editor.lineHighlightBorder"] || "";
    const vars: Record<string, string> = {};
    if (bg) {
      vars["--bg"] = bg;
      vars["--surface"] = bg;
      vars["--sidebar-bg"] = colors["sideBar.background"] || bg;
    }
    if (fg) {
      vars["--text"] = fg;
      vars["--muted"] = fg;
    }
    if (accent) {
      vars["--accent"] = accent;
      vars["--accent-hover"] = accent;
      vars["--accent-soft"] = accent + "22";
    }
    if (line) {
      vars["--line"] = line;
      vars["--line-strong"] = line;
    }
    if (vars["--bg"] && vars["--text"]) {
      vars["--surface-2"] = vars["--bg"];
      vars["--surface-3"] = vars["--line"] || vars["--bg"];
      vars["--faint"] = vars["--muted"] || vars["--text"];
      return vars;
    }
    return null;
  } catch {
    return null;
  }
}

function parseIterm(text: string): Record<string, string> | null {
  function colorOf(key: string): string | null {
    const idx = text.indexOf(key);
    if (idx < 0) return null;
    const slice = text.slice(idx, idx + 1600);
    const r = /<key>Red Component<\/key>\s*<real>([\d.]+)<\/real>/.exec(slice)?.[1];
    const g = /<key>Green Component<\/key>\s*<real>([\d.]+)<\/real>/.exec(slice)?.[1];
    const b = /<key>Blue Component<\/key>\s*<real>([\d.]+)<\/real>/.exec(slice)?.[1];
    if (!r || !g || !b) return null;
    const to = (v: string) =>
      Math.round(parseFloat(v) * 255)
        .toString(16)
        .padStart(2, "0");
    return `#${to(r)}${to(g)}${to(b)}`;
  }
  const bg = colorOf("Background Color");
  const fg = colorOf("Foreground Color");
  const sel = colorOf("Selection Color");
  if (!bg || !fg) return null;
  const vars: Record<string, string> = {
    "--bg": bg,
    "--surface": bg,
    "--surface-2": bg,
    "--surface-3": sel || bg,
    "--text": fg,
    "--muted": fg,
    "--faint": fg,
    "--sidebar-bg": bg,
  };
  if (sel) {
    vars["--accent"] = sel;
    vars["--accent-hover"] = sel;
    vars["--accent-soft"] = sel + "33";
  }
  vars["--line"] = sel || fg;
  vars["--line-strong"] = sel || fg;
  return vars;
}
