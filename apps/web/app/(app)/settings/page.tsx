"use client";

import { useEffect, useRef, useState } from "react";
import { useRouter } from "next/navigation";
import { api, clearSession } from "../../../lib/api";
import { useTheme, type ThemeMode } from "../../../lib/theme";
import {
  IconBooks, IconBot, IconChat, IconCheck, IconGear, IconGrid, IconKey,
  IconLogout, IconMoon, IconShield, IconSliders, IconSun, IconUser, IconUsers,
} from "../../../lib/icons";

type SectionId = "general" | "account" | "security" | "company" | "knowledge" | "memory" | "integrations";

const NAV: { id: SectionId; label: string; icon: React.ReactNode }[] = [
  { id: "general", label: "General", icon: <IconGear /> },
  { id: "account", label: "Account", icon: <IconUser /> },
  { id: "security", label: "Security", icon: <IconShield /> },
  { id: "company", label: "Company", icon: <IconUsers /> },
  { id: "knowledge", label: "Knowledge", icon: <IconBooks /> },
  { id: "memory", label: "Agent memory", icon: <IconBot /> },
  { id: "integrations", label: "Integrations", icon: <IconGrid /> },
];

function isAdmin(role: string) {
  return role === "owner" || role === "admin";
}

export default function Settings() {
  const router = useRouter();
  const { mode, setMode, custom, setCustom } = useTheme();
  const [active, setActive] = useState<SectionId>("general");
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
  const [members, setMembers] = useState<any[]>([]);
  const [memberForm, setMemberForm] = useState({ email: "", name: "", password: "", role: "member" });
  const [perms, setPerms] = useState<any[]>([]);
  const [permForm, setPermForm] = useState({ role: "member", module: "accounting", can_read: true, can_write: false });

  // Knowledge
  const [docs, setDocs] = useState<any[]>([]);
  const [docForm, setDocForm] = useState({ title: "", source_kind: "text", source_url: "", body: "" });
  const [knowQuery, setKnowQuery] = useState("");
  const [knowResults, setKnowResults] = useState<any[]>([]);

  // Memory
  const [memories, setMemories] = useState<any[]>([]);
  const [memQuery, setMemQuery] = useState("");
  const [memResults, setMemResults] = useState<any[]>([]);

  // Integrations
  const [webhooks, setWebhooks] = useState<any[]>([]);
  const [whForm, setWhForm] = useState({ url: "", events: "payroll.posted" });

  const themeFile = useRef<HTMLInputElement>(null);

  async function run(fn: () => Promise<void>, ok?: string) {
    setBusy(true); setError(""); setMsg("");
    try { await fn(); if (ok) setMsg(ok); }
    catch (e: any) { setError(e?.message ?? "failed"); }
    finally { setBusy(false); }
  }

  async function loadProfile() {
    try {
      const p = await api.meProfile().catch(() => null);
      if (p) { setProfile(p); setRole(p.role ?? ""); }
      const ts = await api.tenants().catch(() => []);
      const cur = (ts as any[]).find((x) => x.tenant_id === localStorage.getItem("flow_tenant")) ?? (ts as any[])[0];
      if (cur) { setTenant(cur); if (!p) setRole(cur.role ?? ""); }
    } catch { /* rows show empty states */ }
  }

  async function loadSecurity() {
    const admin = isAdmin(role);
    try {
      const st = await api.mfaStatus();
      setMfaEnabled(!!st?.enabled);
    } catch { setMfaEnabled(null); }
    if (!admin) return;
    try { setKeys(await api.apiKeys()); } catch { /* shown as empty */ }
  }

  async function loadCompany() {
    if (!isAdmin(role)) return;
    try { setMembers(await api.members()); } catch { setMembers([]); }
    try { setPerms(await api.modulePermissions()); } catch { setPerms([]); }
  }

  async function loadKnowledge() {
    try { setDocs(await api.knowledge()); } catch { setDocs([]); }
  }
  async function loadMemories() {
    try { setMemories(await api.memories()); } catch { setMemories([]); }
  }
  async function loadWebhooks() {
    try { setWebhooks(await api.webhooks()); } catch { setWebhooks([]); }
  }

  useEffect(() => {
    loadProfile();
    loadKnowledge();
    loadMemories();
    try {
      setOpenChatOnLogin(localStorage.getItem("flow_open_chat") !== "0");
      const s = localStorage.getItem("flow_send_while_busy");
      if (s === "steer" || s === "queue") setSendWhileBusy(s);
      const tn = localStorage.getItem("flow_theme_name");
      if (tn) setThemeName(tn);
    } catch { /* storage unavailable */ }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  useEffect(() => { if (role) { loadSecurity(); loadCompany(); loadWebhooks(); } }, [role]);

  function pickThemeFile(e: React.ChangeEvent<HTMLInputElement>) {
    const f = e.target.files?.[0];
    if (!f) return;
    run(async () => {
      const text = await f.text();
      const vars = parseThemeFile(f.name, text);
      if (!vars) throw new Error("Could not read this theme file. Use an iTerm2 .itermcolors file or a VS Code JSON color theme.");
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
      await api.createKnowledge(docForm);
      setDocForm({ title: "", source_kind: "text", source_url: "", body: "" });
      await loadKnowledge();
    }, "Document saved.");
  }

  async function searchKnowledge() {
    await run(async () => {
      const res = await fetch(`/v1/agents/knowledge/search?q=${encodeURIComponent(knowQuery)}`, { headers: { Authorization: `Bearer ${localStorage.getItem("flow_token") ?? ""}` } });
      const j = await res.json().catch(() => []);
      setKnowResults(Array.isArray(j) ? j : []);
    });
  }

  async function searchMemories() {
    await run(async () => {
      const res = await fetch(`/v1/agents/memories/search?q=${encodeURIComponent(memQuery)}`, { headers: { Authorization: `Bearer ${localStorage.getItem("flow_token") ?? ""}` } });
      const j = await res.json().catch(() => []);
      setMemResults(Array.isArray(j) ? j : []);
    });
  }

  async function signOutEverywhere() {
    await run(async () => {
      await api.revokeAll();
      clearSession();
      router.push("/");
    }, "Signed out everywhere.");
  }

  const admin = isAdmin(role);
  const visibleNav = NAV.filter((n) => {
    if (n.id === "company" || n.id === "integrations" || n.id === "memory") return admin || n.id === "memory";
    return true;
  });

  return (
    <div>
      <h1 style={{ marginTop: 0 }}>Settings</h1>
      <p className="muted">Your device, your account, your company, and what the agent knows. Every control here calls a real Flow route.</p>
      {error && <div className="error">{error}</div>}
      {msg && <div className="ok" style={{ margin: "10px 0" }}>{msg}</div>}

      <div className="settings-layout" style={{ marginTop: 16 }}>
        <nav className="settings-nav" aria-label="Settings sections">
          {visibleNav.map((n) => (
            <button key={n.id} type="button" className={active === n.id ? "on" : ""} onClick={() => setActive(n.id)} aria-pressed={active === n.id}>
              {n.icon}<span>{n.label}</span>
            </button>
          ))}
        </nav>

        <div className="settings-main">
          {active === "general" && (
            <section className="card settings-section" id="general">
              <h3 style={{ marginTop: 0 }}>General</h3>
              <div className="settings-row">
                <div className="settings-row-text"><b>Appearance</b><p>Light, dark, system, or an imported theme. Saved on this device.</p></div>
                <div className="settings-choice" role="group" aria-label="Theme">
                  {(["light", "dark", "system"] as ThemeMode[]).map((m) => (
                    <button key={m} type="button" className={mode === m ? "on" : ""} onClick={() => setMode(m)}>
                      {m === "light" ? <IconSun width={14} height={14} /> : m === "dark" ? <IconMoon width={14} height={14} /> : <IconMonitorIcon />}
                      {m === "light" ? "Light" : m === "dark" ? "Dark" : "System"}
                    </button>
                  ))}
                  {custom && <button type="button" className={mode === "custom" ? "on" : ""} onClick={() => setMode("custom")}>Custom</button>}
                </div>
              </div>
              <div className="theme-opts" style={{ marginTop: 12 }}>
                {(["light", "dark", "system"] as ThemeMode[]).map((m) => (
                  <button key={m} type="button" className={`theme-opt ${mode === m ? "on" : ""}`} onClick={() => setMode(m)}>
                    <span className="theme-swatch">
                      <span className={m === "light" ? "sw-light-a" : m === "dark" ? "sw-dark-a" : "sw-sys-a"} />
                      <span className={m === "light" ? "sw-light-b" : m === "dark" ? "sw-dark-b" : "sw-sys-b"} />
                      <span className={m === "light" ? "sw-light-c" : m === "dark" ? "sw-dark-c" : "sw-sys-c"} />
                    </span>
                    {m === "light" ? "Light" : m === "dark" ? "Dark" : "System"}
                  </button>
                ))}
              </div>
              <div className="settings-row" style={{ marginTop: 8 }}>
                <div className="settings-row-text">
                  <b>Import theme file</b>
                  <p>iTerm2 .itermcolors or VS Code JSON color theme. Repaints background, text, lines, and buttons on this device.{themeName ? ` Current: ${themeName}.` : ""}</p>
                </div>
                <span className="row">
                  <input ref={themeFile} type="file" accept=".itermcolors,.json" style={{ display: "none" }} onChange={pickThemeFile} aria-label="Theme file" />
                  <button className="ghost btn-sm" disabled={busy} onClick={() => themeFile.current?.click()}>Choose file</button>
                  {custom && <button className="ghost btn-sm" disabled={busy} onClick={clearCustom}>Clear</button>}
                </span>
              </div>
              <div className="settings-row">
                <div className="settings-row-text"><b>Open Chat on login</b><p>Where Flow takes you after sign-in. Saved on this device.</p></div>
                <div className="settings-choice" role="group" aria-label="Open on login">
                  <button type="button" className={openChatOnLogin ? "on" : ""} onClick={() => { setOpenChatOnLogin(true); localStorage.setItem("flow_open_chat", "1"); setMsg("Chat will open on login."); }}>Chat</button>
                  <button type="button" className={!openChatOnLogin ? "on" : ""} onClick={() => { setOpenChatOnLogin(false); localStorage.setItem("flow_open_chat", "0"); setMsg("Dashboard will open on login."); }}>Dashboard</button>
                </div>
              </div>
              <div className="settings-row">
                <div className="settings-row-text"><b>Sending while the agent works</b><p>Queue sends your next message after the reply. Steer changes the current job. Saved on this device; Chat uses Queue today.</p></div>
                <div className="settings-choice" role="group" aria-label="Sending while busy">
                  <button type="button" className={sendWhileBusy === "queue" ? "on" : ""} onClick={() => { setSendWhileBusy("queue"); localStorage.setItem("flow_send_while_busy", "queue"); }}>Queue</button>
                  <button type="button" className={sendWhileBusy === "steer" ? "on" : ""} onClick={() => { setSendWhileBusy("steer"); localStorage.setItem("flow_send_while_busy", "steer"); setMsg("Steer saved. Chat still queues until the agent supports steering."); }}>Steer</button>
                </div>
              </div>
            </section>
          )}

          {active === "account" && (
            <section className="card settings-section" id="account">
              <h3 style={{ marginTop: 0 }}>Account</h3>
              <div className="settings-row">
                <div className="settings-row-text"><b>Email</b><p>{profile?.email ?? "Loading…"}</p></div>
                {role && <span className="badge accent">{role}</span>}
              </div>
              <div className="settings-row">
                <div className="settings-row-text"><b>Name</b><p>{profile?.name || "—"}</p></div>
              </div>
              <div className="settings-row">
                <div className="settings-row-text"><b>Company</b><p>{tenant?.name ?? "—"}{tenant?.country ? ` · ${tenant.country}` : ""}{tenant?.currency ? ` · ${tenant.currency}` : ""}</p></div>
                <button className="ghost btn-sm" disabled={busy} onClick={() => run(async () => { await api.mfaStatus(); }, "Account reloaded.")}>Refresh</button>
              </div>
              <div className="settings-row">
                <div className="settings-row-text"><b>Sign out everywhere</b><p>Revokes every session for this login, on every device. You will need to sign in again here.</p></div>
                <button className="danger btn-sm" disabled={busy} onClick={signOutEverywhere}>Sign out everywhere</button>
              </div>
              <div className="settings-row">
                <div className="settings-row-text"><b>Log out here</b><p>Clears this browser only. Other devices stay signed in.</p></div>
                <button className="ghost btn-sm" onClick={() => { clearSession(); router.push("/"); }}><IconLogout width={14} height={14} /> Log out</button>
              </div>
            </section>
          )}

          {active === "security" && (
            <section className="card settings-section" id="security">
              <h3 style={{ marginTop: 0 }}>Security</h3>
              <div className="settings-row">
                <div className="settings-row-text">
                  <b>Two-step sign-in (authenticator app)</b>
                  <p>{mfaEnabled === null ? "Status could not be loaded." : mfaEnabled ? "On. Flow asks for a 6-digit code after your password." : "Off. Turn it on to protect pay and bank data."}</p>
                </div>
                {mfaEnabled !== null && <span className={`badge ${mfaEnabled ? "good" : "warn"}`}>{mfaEnabled ? "On" : "Off"}</span>}
              </div>
              {!mfaEnabled && (
                <div style={{ padding: "10px 0" }}>
                  <p className="muted" style={{ marginTop: 0 }}>Start enrollment, add the secret to your authenticator app, then enter the 6-digit code to turn it on. Save the recovery codes — each works once.</p>
                  {mfaSecret ? (
                    <form className="settings-form" onSubmit={(e) => { e.preventDefault(); run(async () => {
                      const out = await api.mfaConfirm(mfaCode.trim());
                      setRecoveryCodes(Array.isArray(out?.recovery_codes) ? out.recovery_codes : []);
                      setMfaSecret(""); setMfaCode(""); setMfaEnabled(true);
                    }, "Two-step sign-in is on. Save your recovery codes now."); }}>
                      <label>Secret (add this to your app)</label>
                      <div className="settings-secret">{mfaSecret}</div>
                      <label>6-digit code</label>
                      <input inputMode="numeric" value={mfaCode} onChange={(e) => setMfaCode(e.target.value)} placeholder="123456" required />
                      <button className="primary btn-sm" disabled={busy} type="submit" style={{ justifySelf: "start" }}>Confirm and turn on</button>
                    </form>
                  ) : (
                    <button className="primary btn-sm" disabled={busy} onClick={() => run(async () => {
                      const out = await api.mfaEnroll();
                      setMfaSecret(out?.secret ?? "");
                      if (!out?.secret) throw new Error("No secret returned. Try again.");
                    }, "Enrollment started. Add the secret to your app, then enter the code.")}><IconKey width={14} height={14} /> Start enrollment</button>
                  )}
                </div>
              )}
              {mfaEnabled && (
                <form className="settings-form" style={{ padding: "10px 0" }} onSubmit={(e) => { e.preventDefault(); run(async () => {
                  await api.mfaDisable(mfaCode.trim());
                  setMfaEnabled(false); setMfaCode("");
                }, "Two-step sign-in is off."); }}>
                  <label>Enter a current 6-digit code to turn it off</label>
                  <div className="row">
                    <input inputMode="numeric" value={mfaCode} onChange={(e) => setMfaCode(e.target.value)} placeholder="123456" required style={{ maxWidth: 180 }} />
                    <button className="danger btn-sm" disabled={busy} type="submit">Turn off</button>
                  </div>
                </form>
              )}
              {recoveryCodes.length > 0 && (
                <div style={{ padding: "10px 0" }}>
                  <b>Recovery codes — save them now, shown once</b>
                  <div className="settings-secret" style={{ marginTop: 8 }}>{recoveryCodes.join("\n")}</div>
                  <button className="ghost btn-sm" style={{ marginTop: 8 }} onClick={() => { navigator.clipboard?.writeText(recoveryCodes.join("\n")); setMsg("Recovery codes copied."); }}>Copy codes</button>
                </div>
              )}

              {admin ? (
                <>
                  <h3 style={{ marginTop: 20 }}>API keys</h3>
                  <p className="muted" style={{ marginTop: 0 }}>Keys call Flow as code. Scopes: read = view only, write = read + draft/pay actions still need policy, admin = everything. The secret is shown once.</p>
                  {newKey && (
                    <div style={{ marginBottom: 12 }}>
                      <b>New key — copy it now, shown once</b>
                      <div className="settings-secret" style={{ marginTop: 8 }}>{newKey}</div>
                      <button className="ghost btn-sm" style={{ marginTop: 8 }} onClick={() => { navigator.clipboard?.writeText(newKey); setMsg("API key copied."); }}>Copy key</button>
                    </div>
                  )}
                  <form className="settings-form" onSubmit={(e) => { e.preventDefault(); run(async () => {
                    const out = await api.createApiKey({ name: keyName.trim(), scopes: [keyScope] });
                    setNewKey(out?.key ?? "");
                    setKeyName("");
                    setKeys(await api.apiKeys());
                    if (!out?.key) throw new Error("Saved but no key returned. Check with support.");
                  }, "API key created."); }}>
                    <div className="grid cols2">
                      <div><label>Name</label><input value={keyName} onChange={(e) => setKeyName(e.target.value)} placeholder="Payroll sync" required /></div>
                      <div><label>Scope</label>
                        <div className="settings-choice" role="group" aria-label="Key scope" style={{ marginTop: 2 }}>
                          {(["read", "write", "admin"] as const).map((s) => (
                            <button key={s} type="button" className={keyScope === s ? "on" : ""} onClick={() => setKeyScope(s)}>{s}</button>
                          ))}
                        </div>
                      </div>
                    </div>
                    <button className="primary btn-sm" disabled={busy} type="submit" style={{ justifySelf: "start" }}>Create key</button>
                  </form>
                  {keys.length === 0 ? <p className="muted">No keys yet.</p> : keys.map((k: any) => (
                    <div key={k.id} className="settings-row">
                      <div className="settings-row-text">
                        <b>{k.name || "Unnamed key"}</b>
                        <p>{Array.isArray(k.scopes) && k.scopes.length ? k.scopes.join(", ") : "full access (legacy)"} · created {String(k.created_at ?? "").slice(0, 10)}{k.last_used_at ? ` · last used ${String(k.last_used_at).slice(0, 10)}` : " · never used"}</p>
                      </div>
                      {k.revoked ? <span className="badge bad">Revoked</span> : (
                        <button className="danger btn-sm" disabled={busy} onClick={() => run(async () => { await api.revokeApiKey(k.id); setKeys(await api.apiKeys()); }, "Key revoked.")}>Revoke</button>
                      )}
                    </div>
                  ))}
                </>
              ) : (
                <p className="muted" style={{ marginTop: 16 }}>API keys are owner/admin only. Your role is {role || "member"}.</p>
              )}
            </section>
          )}

          {active === "company" && admin && (
            <section className="card settings-section" id="company">
              <h3 style={{ marginTop: 0 }}>Company</h3>
              <div className="settings-row">
                <div className="settings-row-text"><b>{tenant?.name ?? "My company"}</b><p>{tenant?.country ? `Country ${tenant.country}` : ""}{tenant?.currency ? ` · ${tenant.currency}` : ""} · your role {role}</p></div>
                <span className="row">
                  <button className="ghost btn-sm" disabled={busy} onClick={() => run(async () => { await api.installUSPack(); }, "US pack installed: accounts, pay elements, tax rules, payslip template, agent policies.")}>Install US pack</button>
                  <button className="ghost btn-sm" disabled={busy} onClick={() => run(async () => { await api.installUKPack(); }, "UK pack installed.")}>UK</button>
                  <button className="ghost btn-sm" disabled={busy} onClick={() => run(async () => { await api.installGMPack(); }, "Gambia pack installed.")}>Gambia</button>
                </span>
              </div>
              <p className="muted" style={{ marginTop: 8 }}>Country packs are data, not code. For other countries, add rules and fields under <a href="/flex">Rules &amp; fields</a>. No deploy needed.</p>

              <h3 style={{ marginTop: 20 }}>Members ({members.length})</h3>
              {members.length === 0 ? <p className="muted">No members loaded. Only owner/admin can list members.</p> : members.map((m: any) => (
                <div key={m.user_id} className="settings-row">
                  <div className="settings-row-text"><b>{m.name || m.email}</b><p>{m.email}{m.employee_id ? " · linked to an employee record" : ""}</p></div>
                  <span className="badge">{m.role}</span>
                </div>
              ))}
              <form className="settings-form" onSubmit={(e) => { e.preventDefault(); run(async () => {
                await api.createMember({ email: memberForm.email.trim(), name: memberForm.name.trim(), password: memberForm.password, role: memberForm.role });
                setMemberForm({ email: "", name: "", password: "", role: "member" });
                setMembers(await api.members());
              }, "Member added. Share the password you set through a safe channel."); }}>
                <div className="grid cols2">
                  <div><label>Email</label><input type="email" required value={memberForm.email} onChange={(e) => setMemberForm({ ...memberForm, email: e.target.value })} /></div>
                  <div><label>Name</label><input value={memberForm.name} onChange={(e) => setMemberForm({ ...memberForm, name: e.target.value })} /></div>
                  <div><label>Temporary password</label><input type="password" required minLength={10} value={memberForm.password} onChange={(e) => setMemberForm({ ...memberForm, password: e.target.value })} placeholder="At least 10 characters" /></div>
                  <div><label>Role</label>
                    <select value={memberForm.role} onChange={(e) => setMemberForm({ ...memberForm, role: e.target.value })}>
                      <option value="member">Member</option><option value="manager">Manager</option><option value="admin">Admin</option><option value="viewer">Viewer</option><option value="owner">Owner</option>
                    </select>
                  </div>
                </div>
                <button className="primary btn-sm" disabled={busy} type="submit" style={{ justifySelf: "start" }}>Add member</button>
              </form>

              <h3 style={{ marginTop: 20 }}>Module permissions</h3>
              <p className="muted" style={{ marginTop: 0 }}>Owner/admin always pass. Other roles follow these rows; no row means the role default.</p>
              {perms.length === 0 ? <p className="muted">No custom rows yet.</p> : (
                <div className="table-wrap"><table><thead><tr><th>Role</th><th>Module</th><th>Read</th><th>Write</th></tr></thead>
                <tbody>{perms.map((p: any, i: number) => <tr key={i}><td>{p.role}</td><td>{p.module}</td><td>{p.can_read ? "Yes" : "No"}</td><td>{p.can_write ? "Yes" : "No"}</td></tr>)}</tbody></table></div>
              )}
              <form className="settings-form" onSubmit={(e) => { e.preventDefault(); run(async () => {
                await api.setModulePermission(permForm);
                setPerms(await api.modulePermissions());
              }, "Permission saved."); }}>
                <div className="grid cols2">
                  <div><label>Role</label>
                    <select value={permForm.role} onChange={(e) => setPermForm({ ...permForm, role: e.target.value })}>
                      <option value="manager">Manager</option><option value="member">Member</option><option value="viewer">Viewer</option><option value="admin">Admin</option>
                    </select>
                  </div>
                  <div><label>Module</label><input value={permForm.module} onChange={(e) => setPermForm({ ...permForm, module: e.target.value })} placeholder="accounting" required /></div>
                </div>
                <div className="row">
                  <label style={{ display: "flex", gap: 7, alignItems: "center", margin: 0 }}><input type="checkbox" style={{ width: "auto" }} checked={permForm.can_read} onChange={(e) => setPermForm({ ...permForm, can_read: e.target.checked })} /> Can read</label>
                  <label style={{ display: "flex", gap: 7, alignItems: "center", margin: 0 }}><input type="checkbox" style={{ width: "auto" }} checked={permForm.can_write} onChange={(e) => setPermForm({ ...permForm, can_write: e.target.checked })} /> Can write</label>
                  <button className="primary btn-sm" disabled={busy} type="submit">Save permission</button>
                </div>
              </form>
            </section>
          )}

          {active === "knowledge" && (
            <section className="card settings-section" id="knowledge">
              <h3 style={{ marginTop: 0 }}>Knowledge documents</h3>
              <p className="muted" style={{ marginTop: 0 }}>Documents feed the agent. Search returns short excerpts, never whole files.</p>
              <div className="grid cols2">
                <form className="settings-form" onSubmit={addDoc}>
                  <div><label>Title</label><input required value={docForm.title} onChange={(e) => setDocForm({ ...docForm, title: e.target.value })} /></div>
                  <div><label>Kind</label>
                    <select value={docForm.source_kind} onChange={(e) => setDocForm({ ...docForm, source_kind: e.target.value })}>
                      <option value="text">text</option><option value="url">url</option>
                    </select>
                  </div>
                  {docForm.source_kind === "url" && <div><label>URL</label><input value={docForm.source_url} onChange={(e) => setDocForm({ ...docForm, source_url: e.target.value })} /></div>}
                  <div><label>Body</label><textarea rows={6} value={docForm.body} onChange={(e) => setDocForm({ ...docForm, body: e.target.value })} /></div>
                  <button className="primary btn-sm" disabled={busy} type="submit" style={{ justifySelf: "start" }}>Save document</button>
                </form>
                <div>
                  <label>Search knowledge</label>
                  <div className="row">
                    <input value={knowQuery} onChange={(e) => setKnowQuery(e.target.value)} placeholder="Search words…" style={{ flex: 1 }} onKeyDown={(e) => { if (e.key === "Enter") void searchKnowledge(); }} />
                    <button className="ghost btn-sm" disabled={busy} onClick={searchKnowledge}>Search</button>
                  </div>
                  {knowResults.map((r, i) => (
                    <div key={r.id ?? i} style={{ borderBottom: "1px solid var(--line)", padding: "8px 0" }}>
                      <b>{r.title}</b><p className="muted" style={{ whiteSpace: "pre-wrap" }}>{r.excerpt}</p>
                    </div>
                  ))}
                  <h3 style={{ marginTop: 14 }}>Documents ({docs.length})</h3>
                  {docs.length === 0 ? <p className="muted">No documents yet.</p> : docs.map((d) => (
                    <div key={d.id} className="row spread" style={{ padding: "6px 0", borderBottom: "1px solid var(--line)" }}>
                      <span>{d.title} <span className="badge">{d.source_kind}</span></span>
                      <button className="danger btn-sm" disabled={busy} onClick={() => run(async () => { await api.deleteKnowledge(d.id); await loadKnowledge(); }, "Document deleted.")}>Delete</button>
                    </div>
                  ))}
                </div>
              </div>
            </section>
          )}

          {active === "memory" && (
            <section className="card settings-section" id="memory">
              <h3 style={{ marginTop: 0 }}>Agent memory</h3>
              <p className="muted" style={{ marginTop: 0 }}>What your company taught the agent. Delete anything here and the agent stops using it. Deletes are recorded in the audit log.</p>
              <label>Search memory</label>
              <div className="row">
                <input value={memQuery} onChange={(e) => setMemQuery(e.target.value)} placeholder="Search words…" style={{ flex: 1 }} onKeyDown={(e) => { if (e.key === "Enter") void searchMemories(); }} />
                <button className="ghost btn-sm" disabled={busy} onClick={searchMemories}>Search</button>
              </div>
              {memResults.length > 0 && (
                <div style={{ marginTop: 8 }}>
                  {memResults.map((m: any) => (
                    <div key={m.id} style={{ padding: "8px 0", borderBottom: "1px solid var(--line)" }}>
                      <span className={`badge ${m.kind === "correction" ? "warn" : "accent"}`}>{m.kind}</span>{" "}
                      <b>{m.subject || "Memory"}</b><p className="muted" style={{ margin: "4px 0 0" }}>{m.body}</p>
                    </div>
                  ))}
                </div>
              )}
              <h3 style={{ marginTop: 16 }}>All memories ({memories.length})</h3>
              {memories.length === 0 ? <p className="muted">No memories yet. Teach the agent in Chat, for example: “Bonuses always need manager sign-off first.”</p> : memories.map((m: any) => (
                <div key={m.id} className="row spread" style={{ padding: "8px 0", borderBottom: "1px solid var(--line)", alignItems: "flex-start" }}>
                  <div style={{ minWidth: 0 }}>
                    <span className={`badge ${m.kind === "correction" ? "warn" : "accent"}`}>{m.kind}</span>{" "}
                    <b>{m.subject || "Memory"}</b>
                    <p className="muted" style={{ margin: "4px 0 0" }}>{m.body}</p>
                    <p className="muted" style={{ margin: "2px 0 0", fontSize: 12 }}>{String(m.created_at ?? "").slice(0, 10)} · source {m.source || "chat"}</p>
                  </div>
                  <button className="danger btn-sm" disabled={busy} onClick={() => run(async () => { await api.deleteMemory(m.id); await loadMemories(); }, "Memory deleted.")}>Delete</button>
                </div>
              ))}
            </section>
          )}

          {active === "integrations" && admin && (
            <section className="card settings-section" id="integrations">
              <h3 style={{ marginTop: 0 }}>Webhooks</h3>
              <p className="muted" style={{ marginTop: 0 }}>Flow sends a signed POST to your URL when an event happens. Common events: payroll.posted, journal.posted, invoice.sent, bill.approved.</p>
              {webhooks.length === 0 ? <p className="muted">No webhooks yet.</p> : webhooks.map((w: any) => (
                <div key={w.id} className="settings-row">
                  <div className="settings-row-text"><b>{w.url}</b><p>{Array.isArray(w.events) ? w.events.join(", ") : w.events}</p></div>
                  <span className={`badge ${w.active ? "good" : "bad"}`}>{w.active ? "Active" : "Off"}</span>
                </div>
              ))}
              <form className="settings-form" onSubmit={(e) => { e.preventDefault(); run(async () => {
                await api.createWebhook({ url: whForm.url.trim(), events: whForm.events.split(",").map((x) => x.trim()).filter(Boolean), active: true });
                setWhForm({ url: "", events: "payroll.posted" });
                await loadWebhooks();
              }, "Webhook saved."); }}>
                <div className="grid cols2">
                  <div><label>URL</label><input type="url" required value={whForm.url} onChange={(e) => setWhForm({ ...whForm, url: e.target.value })} placeholder="https://example.com/flow" /></div>
                  <div><label>Events (comma separated)</label><input value={whForm.events} onChange={(e) => setWhForm({ ...whForm, events: e.target.value })} /></div>
                </div>
                <button className="primary btn-sm" disabled={busy} type="submit" style={{ justifySelf: "start" }}>Add webhook</button>
              </form>
              <div className="settings-row" style={{ marginTop: 12 }}>
                <div className="settings-row-text"><b><IconChat width={14} height={14} /> Agents &amp; guardrails</b><p>Tools, risk levels, policies, and kill switches live on the Agents screen.</p></div>
                <a className="ghost btn-sm" href="/agents">Open Agents</a>
              </div>
              <div className="settings-row">
                <div className="settings-row-text"><b><IconSliders width={14} height={14} /> Rules &amp; fields</b><p>Country variation without code: rules, custom fields, packs.</p></div>
                <a className="ghost btn-sm" href="/flex">Open Rules &amp; fields</a>
              </div>
              <div className="settings-row">
                <div className="settings-row-text"><b><IconCheck width={14} height={14} /> Approvals</b><p>Every money draft waits here until a person approves.</p></div>
                <a className="ghost btn-sm" href="/approvals">Open Approvals</a>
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
    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden>
      <rect x="2.5" y="4" width="19" height="13" rx="2" /><path d="M8 21h8M12 17v4" />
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
    const accent = colors["button.background"] || colors["focusBorder"] || colors["editorCursor.foreground"] || "";
    const line = colors["sideBar.border"] || colors["editor.lineHighlightBorder"] || "";
    const vars: Record<string, string> = {};
    if (bg) { vars["--bg"] = bg; vars["--surface"] = bg; vars["--sidebar-bg"] = colors["sideBar.background"] || bg; }
    if (fg) { vars["--text"] = fg; vars["--muted"] = fg; }
    if (accent) { vars["--accent"] = accent; vars["--accent-hover"] = accent; vars["--accent-soft"] = accent + "22"; }
    if (line) { vars["--line"] = line; vars["--line-strong"] = line; }
    if (vars["--bg"] && vars["--text"]) {
      vars["--surface-2"] = vars["--bg"];
      vars["--surface-3"] = vars["--line"] || vars["--bg"];
      vars["--faint"] = vars["--muted"] || vars["--text"];
      return vars;
    }
    return null;
  } catch { return null; }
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
    const to = (v: string) => Math.round(parseFloat(v) * 255).toString(16).padStart(2, "0");
    return `#${to(r)}${to(g)}${to(b)}`;
  }
  const bg = colorOf("Background Color");
  const fg = colorOf("Foreground Color");
  const sel = colorOf("Selection Color");
  if (!bg || !fg) return null;
  const vars: Record<string, string> = {
    "--bg": bg, "--surface": bg, "--surface-2": bg, "--surface-3": sel || bg,
    "--text": fg, "--muted": fg, "--faint": fg, "--sidebar-bg": bg,
  };
  if (sel) { vars["--accent"] = sel; vars["--accent-hover"] = sel; vars["--accent-soft"] = sel + "33"; }
  vars["--line"] = sel || fg;
  vars["--line-strong"] = sel || fg;
  return vars;
}
