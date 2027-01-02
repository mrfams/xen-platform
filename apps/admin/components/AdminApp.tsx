"use client";

import React, { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { api, getToken, Meta, setUnauthorizedHandler } from "../lib/api";
import { AppCtx, fmtDate, Modal } from "./ui";
import {
  AccessPage,
  ApprovalsPage,
  CustomersPage,
  OverviewPage,
  StaffPage,
  UsersPage,
  WorkPage,
} from "./pages1";
import { BillingPage, FinancePage, SupportPage, SuccessPage } from "./pages2";
import {
  AIPage,
  AnalyticsPage,
  AssistantPage,
  CommunicationsPage,
  EngineeringPage,
  GrowthPage,
  PlatformPage,
  SettingsPage,
} from "./pages3";

const NAV = [
  {
    section: "Company operations",
    items: [
      { path: "/", label: "Overview", title: "Overview", icon: "⌂" },
      { path: "/staff", label: "People and staff", title: "People and staff", icon: "◉" },
      { path: "/work", label: "Internal work", title: "Internal work", icon: "☑" },
      { path: "/access", label: "Access and security", title: "Access and security", icon: "⛨" },
      { path: "/approvals", label: "Approvals", title: "Approvals", icon: "✓" },
      { path: "/finance", label: "Company finance", title: "Company finance", icon: "▤" },
    ],
  },
  {
    section: "Platform administration",
    items: [
      { path: "/customers", label: "Customers", title: "Customers", icon: "◈" },
      { path: "/users", label: "Customer users", title: "Customer users", icon: "◎" },
      {
        path: "/billing",
        label: "Billing and subscriptions",
        title: "Billing and subscriptions",
        icon: "▣",
      },
      { path: "/support", label: "Customer support", title: "Customer support", icon: "✉" },
      { path: "/success", label: "Customer success", title: "Customer success", icon: "♡" },
      { path: "/ai", label: "AI operations", title: "AI operations", icon: "AI" },
      {
        path: "/platform",
        label: "Platform configuration",
        title: "Platform configuration",
        icon: "⚙",
      },
      {
        path: "/engineering",
        label: "Engineering and ops",
        title: "Engineering and ops",
        icon: "⌁",
      },
      { path: "/growth", label: "Growth and marketing", title: "Growth and marketing", icon: "↗" },
      { path: "/communications", label: "Communications", title: "Communications", icon: "✎" },
      { path: "/analytics", label: "Analytics", title: "Analytics", icon: "▥" },
      {
        path: "/assistant",
        label: "Operations assistant",
        title: "Operations assistant",
        icon: "✦",
      },
      { path: "/settings", label: "Settings", title: "Settings", icon: "⚙" },
    ],
  },
];

function setToken(t: string) {
  if (t) localStorage.setItem("xen_admin_token", t);
  else localStorage.removeItem("xen_admin_token");
}

function LoginScreen({ onDone }: { onDone: (token: string) => Promise<void> }) {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [challenge, setChallenge] = useState("");
  const [code, setCode] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setErr("");
    setBusy(true);
    try {
      if (!challenge) {
        const r = await api<any>("/admin/auth/login", {
          method: "POST",
          body: { email, password },
        });
        if (r.mfa_required) {
          setChallenge(r.challenge);
          setCode("");
        } else {
          setToken(r.token);
          await onDone(r.token);
        }
      } else {
        const r = await api<any>("/admin/auth/mfa", { method: "POST", body: { challenge, code } });
        setToken(r.token);
        await onDone(r.token);
      }
    } catch (e: any) {
      setErr(e.message || "Sign in failed");
    } finally {
      setBusy(false);
    }
  }
  return (
    <div className="login-wrap">
      <form className="login-card" onSubmit={submit}>
        <div className="login-brand">
          <div className="brand-mark">X</div>
          <div>
            <div style={{ fontWeight: 750, fontSize: 16 }}>Xen Admin</div>
            <div className="muted small">Internal company and platform administration</div>
          </div>
        </div>
        {!challenge ? (
          <>
            <h1>Sign in</h1>
            <p className="sub">Private staff access only. Customer accounts cannot sign in here.</p>
            {err && <div className="form-error">{err}</div>}
            <div className="field">
              <label>Work email</label>
              <input
                type="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                autoComplete="username"
                autoFocus
                required
              />
            </div>
            <div className="field">
              <label>Password</label>
              <input
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                autoComplete="current-password"
                required
              />
            </div>
            <button
              className="btn btn-primary"
              style={{ width: "100%", padding: "10px 14px", marginTop: 4 }}
              disabled={busy}
            >
              {busy ? "Signing in…" : "Sign in"}
            </button>
          </>
        ) : (
          <>
            <h1>Two-step verification</h1>
            <p className="sub">
              Enter the 6-digit code from your authenticator app for {email}. You can also use a
              recovery code.
            </p>
            {err && <div className="form-error">{err}</div>}
            <div className="field">
              <label>Authentication code</label>
              <input
                className="mfa-code"
                value={code}
                onChange={(e) => setCode(e.target.value)}
                autoFocus
                placeholder="000000"
                autoComplete="one-time-code"
                required
              />
            </div>
            <button
              className="btn btn-primary"
              style={{ width: "100%", padding: "10px 14px", marginTop: 4 }}
              disabled={busy}
            >
              {busy ? "Checking…" : "Verify and sign in"}
            </button>
            <button
              type="button"
              className="btn btn-ghost"
              style={{ width: "100%", marginTop: 6 }}
              onClick={() => {
                setChallenge("");
                setCode("");
                setErr("");
              }}
            >
              Back
            </button>
          </>
        )}
        <div className="login-foot">Xen Admin · Internal use only · All access is audited</div>
      </form>
    </div>
  );
}

export default function AdminApp() {
  const [tokenReady, setTokenReady] = useState(false);
  const [hasToken, setHasToken] = useState(false);
  const [meta, setMeta] = useState<Meta | null>(null);
  const [bootError, setBootError] = useState("");
  const [path, setPath] = useState("/");
  const [refreshKey, setRefreshKey] = useState(0);
  const [toasts, setToasts] = useState<{ id: number; msg: string; tone: string }[]>([]);
  const [confirmState, setConfirmState] = useState<{
    title: string;
    message: string;
    label: string;
    resolve: (v: boolean) => void;
  } | null>(null);
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [cmdOpen, setCmdOpen] = useState(false);
  const [cmdQ, setCmdQ] = useState("");
  const [cmdResults, setCmdResults] = useState<any[]>([]);
  const [cmdLoading, setCmdLoading] = useState(false);
  const [notifOpen, setNotifOpen] = useState(false);
  const [notifs, setNotifs] = useState<{ items: any[]; unread: number }>({ items: [], unread: 0 });
  const [userMenu, setUserMenu] = useState(false);
  const [badges, setBadges] = useState<{
    approvals?: number;
    tickets?: number;
    incidents?: number;
  }>({});
  const cmdInput = useRef<HTMLInputElement>(null);
  const toastId = useRef(0);

  const toast = useCallback((msg: string, tone: "ok" | "bad" | "" = "") => {
    const id = ++toastId.current;
    setToasts((t) => [...t, { id, msg, tone }]);
    setTimeout(() => setToasts((t) => t.filter((x) => x.id !== id)), 4200);
  }, []);
  const confirm = useCallback(
    (title: string, message: string, label = "Confirm") =>
      new Promise<boolean>((resolve) => setConfirmState({ title, message, label, resolve })),
    [],
  );

  const refreshMeta = useCallback(async () => {
    const m = await api<Meta>("/admin/meta");
    setMeta(m);
  }, []);

  const logout = useCallback(async (callApi = true) => {
    if (callApi) {
      try {
        await api("/admin/auth/logout", { method: "POST" });
      } catch {}
    }
    setToken("");
    setHasToken(false);
    setMeta(null);
    setNotifOpen(false);
    setUserMenu(false);
    history.replaceState({}, "", "/");
    setPath("/");
  }, []);

  useEffect(() => {
    setUnauthorizedHandler(() => {
      logout(false);
    });
    const onPop = () => {
      setPath(location.pathname || "/");
    };
    window.addEventListener("popstate", onPop);
    const onKey = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        setCmdOpen(true);
      } else if (e.key === "/" && !cmdOpen) {
        const el = document.activeElement;
        if (!el || !["INPUT", "TEXTAREA", "SELECT"].includes(el.tagName)) {
          e.preventDefault();
          setCmdOpen(true);
        }
      }
      if (e.key === "Escape") {
        setCmdOpen(false);
        setNotifOpen(false);
        setUserMenu(false);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => {
      window.removeEventListener("popstate", onPop);
      window.removeEventListener("keydown", onKey);
    };
  }, [cmdOpen, logout]);

  const boot = useCallback(
    async (tok?: string) => {
      setBootError("");
      try {
        await refreshMeta();
        setHasToken(true);
      } catch (e: any) {
        setToken("");
        setHasToken(false);
        setMeta(null);
        if (tok) setBootError(e.message || "Could not open your session");
      } finally {
        setTokenReady(true);
      }
    },
    [refreshMeta],
  );

  useEffect(() => {
    const p = location.pathname || "/";
    setPath(p);
    if (getToken()) boot();
    else {
      setTokenReady(true);
    }
  }, [boot]);

  const navigate = useCallback((to: string) => {
    history.pushState({}, "", to);
    setPath(location.pathname || "/");
    setSidebarOpen(false);
    setNotifOpen(false);
    setUserMenu(false);
  }, []);
  // Search params refresh on navigation and after a data reload.
  const params = useMemo(
    () => new URLSearchParams(typeof window !== "undefined" ? location.search : ""),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [path, refreshKey],
  );
  const setParams = useCallback((updates: Record<string, string | null>) => {
    const sp = new URLSearchParams(location.search);
    Object.entries(updates).forEach(([k, v]) => {
      if (v === null || v === "") sp.delete(k);
      else sp.set(k, v);
    });
    const qs = sp.toString();
    const to = location.pathname + (qs ? "?" + qs : "");
    history.pushState({}, "", to);
    setPath(location.pathname || "/");
    setRefreshKey((k) => k + 1);
  }, []);
  const reload = useCallback(() => setRefreshKey((k) => k + 1), []);

  useEffect(() => {
    if (!meta) return;
    api<any>("/admin/overview")
      .then((ov) =>
        setBadges({
          approvals: ov.pending_approvals,
          tickets: ov.open_tickets,
          incidents: ov.open_incidents,
        }),
      )
      .catch(() => {});
    api<any>("/admin/notifications")
      .then(setNotifs)
      .catch(() => {});
  }, [meta, refreshKey, path]);

  useEffect(() => {
    if (!cmdOpen) return;
    const t = setTimeout(() => cmdInput.current?.focus(), 30);
    return () => clearTimeout(t);
  }, [cmdOpen]);
  useEffect(() => {
    if (!cmdOpen) return;
    const q = cmdQ.trim();
    if (!q) {
      setCmdResults([]);
      return;
    }
    let alive = true;
    setCmdLoading(true);
    const t = setTimeout(() => {
      api<any>(`/admin/search?q=${encodeURIComponent(q)}`)
        .then((r) => {
          if (alive) setCmdResults(r.groups || []);
        })
        .catch(() => {})
        .finally(() => {
          if (alive) setCmdLoading(false);
        });
    }, 220);
    return () => {
      alive = false;
      clearTimeout(t);
    };
  }, [cmdQ, cmdOpen]);

  if (!tokenReady)
    return (
      <div className="login-wrap">
        <div className="login-card">
          <div className="empty">Starting Xen Admin…</div>
        </div>
      </div>
    );
  if (!hasToken || !meta) {
    return (
      <>
        {bootError && (
          <div className="toast-wrap">
            <div className="toast bad">{bootError}</div>
          </div>
        )}
        <LoginScreen
          onDone={async (tok) => {
            await boot(tok);
            history.replaceState({}, "", "/");
            setPath("/");
          }}
        />
      </>
    );
  }

  const ctx: AppCtx = {
    meta,
    refreshMeta,
    toast,
    confirm,
    navigate,
    setParams,
    params,
    path,
    refreshKey,
    reload,
  };
  const currentNav = NAV.flatMap((g) => g.items).find((i) => i.path === path);
  const pageTitle = currentNav?.title || "Xen Admin";

  const markRead = async (n: any) => {
    try {
      await api(`/admin/notifications/${n.id}/read`, { method: "POST" });
    } catch {}
    setNotifs((prev) => ({
      items: prev.items.map((x) =>
        x.id === n.id ? { ...x, read_at: new Date().toISOString() } : x,
      ),
      unread: Math.max(0, prev.unread - (n.read_at ? 0 : 1)),
    }));
    if (n.link) {
      setNotifOpen(false);
      navigate(n.link);
    }
  };
  const markAllRead = async () => {
    try {
      await api("/admin/notifications/read-all", { method: "POST" });
      setNotifs((prev) => ({
        items: prev.items.map((x) => ({ ...x, read_at: x.read_at || new Date().toISOString() })),
        unread: 0,
      }));
    } catch {}
  };

  let page: React.ReactNode;
  switch (path) {
    case "/":
      page = <OverviewPage ctx={ctx} />;
      break;
    case "/staff":
      page = <StaffPage ctx={ctx} />;
      break;
    case "/work":
      page = <WorkPage ctx={ctx} />;
      break;
    case "/access":
      page = <AccessPage ctx={ctx} />;
      break;
    case "/approvals":
      page = <ApprovalsPage ctx={ctx} />;
      break;
    case "/finance":
      page = <FinancePage ctx={ctx} />;
      break;
    case "/customers":
      page = <CustomersPage ctx={ctx} />;
      break;
    case "/users":
      page = <UsersPage ctx={ctx} />;
      break;
    case "/billing":
      page = <BillingPage ctx={ctx} />;
      break;
    case "/support":
      page = <SupportPage ctx={ctx} />;
      break;
    case "/success":
      page = <SuccessPage ctx={ctx} />;
      break;
    case "/ai":
      page = <AIPage ctx={ctx} />;
      break;
    case "/platform":
      page = <PlatformPage ctx={ctx} />;
      break;
    case "/engineering":
      page = <EngineeringPage ctx={ctx} />;
      break;
    case "/growth":
      page = <GrowthPage ctx={ctx} />;
      break;
    case "/communications":
      page = <CommunicationsPage ctx={ctx} />;
      break;
    case "/analytics":
      page = <AnalyticsPage ctx={ctx} />;
      break;
    case "/assistant":
      page = <AssistantPage ctx={ctx} />;
      break;
    case "/settings":
      page = <SettingsPage ctx={ctx} />;
      break;
    default:
      page = (
        <div className="card">
          <div className="empty">
            <div className="e-title">Page not found</div>
            <button className="btn btn-sm" style={{ marginTop: 10 }} onClick={() => navigate("/")}>
              Go to overview
            </button>
          </div>
        </div>
      );
  }

  const quickLinks = NAV.flatMap((g) => g.items).filter(
    (i) => !cmdQ.trim() || i.label.toLowerCase().includes(cmdQ.trim().toLowerCase()),
  );

  return (
    <div className="shell">
      {sidebarOpen && <div className="sidebar-overlay" onClick={() => setSidebarOpen(false)} />}
      <aside className={`sidebar ${sidebarOpen ? "open" : ""}`}>
        <div className="sidebar-head">
          <div className="brand-mark">X</div>
          <div>
            <div className="brand-name">Xen Admin</div>
            <div className="brand-sub">Company OS · Xeem platform</div>
          </div>
        </div>
        <div className="nav-scroll">
          {NAV.map((g) => (
            <React.Fragment key={g.section}>
              <div className="nav-section">{g.section}</div>
              {g.items.map((i) => (
                <button
                  key={i.path}
                  className={`nav-item ${path === i.path ? "active" : ""}`}
                  onClick={() => navigate(i.path)}
                >
                  <span className="nav-ico">{i.icon}</span>
                  <span>{i.label}</span>
                  {i.path === "/approvals" && !!badges.approvals && (
                    <span className="nav-badge">{badges.approvals}</span>
                  )}
                  {i.path === "/support" && !!badges.tickets && (
                    <span className="nav-badge" style={{ background: "#f59e0b" }}>
                      {badges.tickets}
                    </span>
                  )}
                  {i.path === "/engineering" && !!badges.incidents && (
                    <span className="nav-badge" style={{ background: "#dc2626" }}>
                      {badges.incidents}
                    </span>
                  )}
                </button>
              ))}
            </React.Fragment>
          ))}
        </div>
        <div className="sidebar-foot">Xen Admin · internal use only</div>
      </aside>

      <div className="main">
        <header className="topbar">
          <button
            className="menu-btn"
            onClick={() => setSidebarOpen(true)}
            aria-label="Open navigation"
          >
            ☰
          </button>
          <div className="topbar-title">{pageTitle}</div>
          <button
            className="search-trigger"
            onClick={() => {
              setCmdQ("");
              setCmdOpen(true);
            }}
          >
            <span>⌕</span>
            <span className="st-text">Search organizations, users, tickets…</span>
            <kbd>⌘K</kbd>
          </button>
          <button
            className="icon-btn"
            aria-label="Notifications"
            onClick={() => {
              setNotifOpen(!notifOpen);
              setUserMenu(false);
            }}
          >
            🔔
            {notifs.unread > 0 && (
              <span className="dot-badge">{notifs.unread > 99 ? "99+" : notifs.unread}</span>
            )}
          </button>
          <button
            className="user-chip"
            onClick={() => {
              setUserMenu(!userMenu);
              setNotifOpen(false);
            }}
          >
            <span className="avatar">
              {String(meta.staff.name || meta.staff.email || "X")
                .slice(0, 2)
                .toUpperCase()}
            </span>
            <span className="u-meta" style={{ textAlign: "left" }}>
              <div className="u-name">{meta.staff.name}</div>
              <div className="u-role">{meta.staff.role_name || meta.staff.role_key}</div>
            </span>
          </button>
        </header>

        {notifOpen && (
          <div className="dropdown">
            <div className="dropdown-head">
              <span>Notifications</span>
              {notifs.unread > 0 && (
                <button className="btn btn-sm btn-ghost" onClick={markAllRead}>
                  Mark all read
                </button>
              )}
            </div>
            <div className="dropdown-list">
              {notifs.items.length === 0 ? (
                <div className="dropdown-empty">No notifications.</div>
              ) : (
                notifs.items.map((n: any) => (
                  <div
                    key={n.id}
                    className={`dropdown-item ${!n.read_at ? "unread" : ""}`}
                    onClick={() => markRead(n)}
                  >
                    <div className="di-title">{n.title}</div>
                    {n.body && <div className="di-body">{n.body}</div>}
                    <div className="di-time">{fmtDate(n.created_at)}</div>
                  </div>
                ))
              )}
            </div>
          </div>
        )}
        {userMenu && (
          <div className="dropdown" style={{ width: 280 }}>
            <div className="dropdown-head">
              <div>
                <div>{meta.staff.name}</div>
                <div className="small muted" style={{ fontWeight: 400 }}>
                  {meta.staff.email} · {meta.staff.role_name || meta.staff.role_key}
                </div>
              </div>
            </div>
            <div className="dropdown-list">
              <div
                className="dropdown-item"
                onClick={() => {
                  setUserMenu(false);
                  navigate("/settings?tab=security");
                }}
              >
                Account security and MFA
              </div>
              <div
                className="dropdown-item"
                onClick={() => {
                  setUserMenu(false);
                  navigate("/settings");
                }}
              >
                Admin settings
              </div>
              <div
                className="dropdown-item"
                style={{ color: "var(--bad)" }}
                onClick={() => logout(true)}
              >
                Sign out
              </div>
            </div>
          </div>
        )}

        <main className="content">
          <div className="content-inner">{page}</div>
        </main>
      </div>

      {cmdOpen && (
        <div
          className="cmdk-back"
          onMouseDown={(e) => {
            if (e.target === e.currentTarget) setCmdOpen(false);
          }}
        >
          <div className="cmdk">
            <input
              ref={cmdInput}
              className="cmdk-input"
              placeholder="Search organizations, users, staff, tickets, incidents, payments…"
              value={cmdQ}
              onChange={(e) => setCmdQ(e.target.value)}
            />
            <div className="cmdk-results">
              {cmdLoading && <div className="dropdown-empty">Searching…</div>}
              {!cmdQ.trim() && quickLinks.length > 0 && (
                <>
                  <div className="cmdk-group">Go to</div>
                  {quickLinks.map((l) => (
                    <div
                      className="cmdk-item"
                      key={l.path}
                      onClick={() => {
                        setCmdOpen(false);
                        navigate(l.path);
                      }}
                    >
                      <span className="nav-ico" style={{ color: "var(--brand)" }}>
                        {l.icon}
                      </span>
                      <div>
                        <div className="ci-title">{l.label}</div>
                      </div>
                    </div>
                  ))}
                </>
              )}
              {cmdQ.trim() && cmdResults.length === 0 && !cmdLoading && (
                <div className="dropdown-empty">
                  No results for “{cmdQ.trim()}” in your permitted areas.
                </div>
              )}
              {cmdQ.trim() &&
                cmdResults.map((g: any) => (
                  <React.Fragment key={g.group}>
                    <div className="cmdk-group">{g.group}</div>
                    {g.items.map((it: any) => (
                      <div
                        className="cmdk-item"
                        key={g.group + it.id}
                        onClick={() => {
                          setCmdOpen(false);
                          setCmdQ("");
                          navigate(it.href);
                        }}
                      >
                        <div>
                          <div className="ci-title">{it.title}</div>
                          {it.subtitle && <div className="ci-sub">{it.subtitle}</div>}
                        </div>
                      </div>
                    ))}
                  </React.Fragment>
                ))}
            </div>
          </div>
        </div>
      )}

      {confirmState && (
        <Modal
          title={confirmState.title}
          onClose={() => {
            confirmState.resolve(false);
            setConfirmState(null);
          }}
          footer={
            <>
              <button
                className="btn"
                onClick={() => {
                  confirmState.resolve(false);
                  setConfirmState(null);
                }}
              >
                Cancel
              </button>
              <button
                className="btn btn-primary"
                onClick={() => {
                  confirmState.resolve(true);
                  setConfirmState(null);
                }}
              >
                {confirmState.label}
              </button>
            </>
          }
        >
          <div className="pre">{confirmState.message}</div>
        </Modal>
      )}

      <div className="toast-wrap">
        {toasts.map((t) => (
          <div key={t.id} className={`toast ${t.tone}`}>
            {t.msg}
          </div>
        ))}
      </div>
    </div>
  );
}
