"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { userActionFor, agentApi, api, clearSession, redirectToSignIn, token } from "../../lib/api";
import { setMoneyCurrency } from "../../lib/money";
import { loadReference, setCurrencyMinorUnits } from "../../lib/reference";
import { useTheme, type ThemeMode } from "../../lib/theme";
import { DialogHost } from "../../lib/dialog";
import { fetchWaiting, WAITING_EVENT } from "../../lib/waiting";
import {
  IconBot,
  IconCheck,
  IconChevron,
  IconClock,
  IconGear,
  IconGrid,
  IconHome,
  IconList,
  IconLogout,
  IconMenu,
  IconPanel,
  IconPencil,
  IconPlus,
  IconSearch,
  IconShield,
  IconTrash,
  IconUser,
  IconUsers,
  IconX,
  IconDots,
  IconSpark,
} from "../../lib/icons";

type Dest = {
  href: string;
  label: string;
  icon: React.ReactNode;
  blurb: string;
  badgeKey?: string;
};

// The whole app: an inbox, records, access, and rules. Chat is a text box,
// not a separate product area. Old work-area pages go to these screens.
const DESTS: Dest[] = [
  {
    href: "/home",
    label: "Home",
    icon: <IconHome />,
    blurb: "Your start screen: ask Flow, or check what waits for you",
  },
  {
    href: "/waiting",
    label: "Waiting",
    icon: <IconClock />,
    blurb: "Items that need your decision: bills, alerts, agent changes",
    badgeKey: "needs",
  },
  {
    href: "/chat",
    label: "Chat",
    icon: <IconBot />,
    blurb: "Ask Flow to do work. It drafts, you approve",
  },
  {
    href: "/records",
    label: "Records",
    icon: <IconList />,
    blurb: "Search people, invoices, bills, pay runs, and journals",
  },
  {
    href: "/access",
    label: "Access",
    icon: <IconShield />,
    blurb: "Members, invitations, roles, permissions, and ownership",
  },
  {
    href: "/organization",
    label: "Organization",
    icon: <IconUsers />,
    blurb: "Profile, custom fields, structure, and legal entities",
  },
  {
    href: "/settings",
    label: "Rules & connections",
    icon: <IconGear />,
    blurb: "Connections, plain-English rules, company settings",
  },
];

const EXTRA_DESTS: Dest[] = [
  {
    href: "/me",
    label: "My record",
    icon: <IconUser />,
    blurb: "Your pay, leave, time, documents, and bank change",
  },
  {
    href: "/team",
    label: "My team",
    icon: <IconUsers />,
    blurb: "Team list, leave approvals, and timesheets",
  },
  {
    href: "/lifecycle",
    label: "Onboarding & exits",
    icon: <IconList />,
    blurb: "First-day checklists and exit plans",
  },
  {
    href: "/settlement",
    label: "Final settlement",
    icon: <IconList />,
    blurb: "Estimate a leaver's last pay and leave payout",
  },
  {
    href: "/hiring",
    label: "Hiring",
    icon: <IconUsers />,
    blurb: "Jobs, candidates, interviews, and offers",
  },
  {
    href: "/cases",
    label: "HR cases",
    icon: <IconUsers />,
    blurb: "Restricted cases, events, and access log",
  },
  {
    href: "/policies",
    label: "Policies",
    icon: <IconList />,
    blurb: "Policy versions and acknowledgement",
  },
  {
    href: "/growth",
    label: "Performance & pay",
    icon: <IconSpark />,
    blurb: "Review cycles, goals, salary bands, and raises",
  },
  {
    href: "/learning",
    label: "Learning & skills",
    icon: <IconSpark />,
    blurb: "Courses, enrolments, required training, and skills",
  },
  {
    href: "/agents",
    label: "Agent jobs",
    icon: <IconBot />,
    blurb: "Recurring jobs that ask Flow to prepare work",
  },
  {
    href: "/workflows",
    label: "Workflows & documents",
    icon: <IconList />,
    blurb: "Author workflow steps and document templates as versions",
  },
  {
    href: "/accounting",
    label: "Accounting",
    icon: <IconList />,
    blurb: "Invoices, bills, journals, payments, and the chart of accounts",
  },
  {
    href: "/close",
    label: "Month-end close",
    icon: <IconCheck />,
    blurb: "Check open items, then lock the month",
  },
  {
    href: "/vat",
    label: "VAT returns",
    icon: <IconCheck />,
    blurb: "Draft and file VAT returns for a period",
  },
  {
    href: "/statements",
    label: "Customer statements",
    icon: <IconList />,
    blurb: "Send a customer their balance and movements",
  },
  {
    href: "/payments",
    label: "Payment runs",
    icon: <IconList />,
    blurb: "Group bills, download the bank file, record the payment",
  },
  {
    href: "/receivables",
    label: "Invoices & holds",
    icon: <IconList />,
    blurb: "Hold disputed invoices, write off bad debt, see every hold",
  },
];

const ALL_DESTS: Dest[] = [...DESTS, ...EXTRA_DESTS];

const CHAT_STARTERS = [
  { label: "Run payroll", prompt: "Run payroll for January 2024" },
  { label: "Check today's findings", prompt: "What needs my attention today?" },
  { label: "Open bills", prompt: "Show open bills and who to pay" },
];

function fmtWhen(iso?: string): string {
  if (!iso) return "";
  const t = Date.parse(iso);
  if (!Number.isFinite(t)) return "";
  const s = Math.max(0, Math.floor((Date.now() - t) / 1000));
  if (s < 60) return "now";
  if (s < 3600) return `${Math.floor(s / 60)}m`;
  if (s < 86400) return `${Math.floor(s / 3600)}h`;
  if (s < 7 * 86400) return `${Math.floor(s / 86400)}d`;
  return new Date(t).toLocaleDateString(undefined, { month: "short", day: "numeric" });
}

function useBadges() {
  const [counts, setCounts] = useState<Record<string, number>>({});
  useEffect(() => {
    if (!token()) return;
    let live = true;
    const load = async () => {
      try {
        const list = await fetchWaiting();
        if (!live) return;
        setCounts({ needs: list.length });
      } catch {
        /* badges are decoration */
      }
    };
    load();
    const t = setInterval(load, 60000);
    window.addEventListener(WAITING_EVENT, load);
    window.addEventListener("flow-chats-changed", load);
    window.addEventListener("focus", load);
    return () => {
      live = false;
      clearInterval(t);
      window.removeEventListener(WAITING_EVENT, load);
      window.removeEventListener("flow-chats-changed", load);
      window.removeEventListener("focus", load);
    };
  }, []);
  return counts;
}

function openChatEvent(id: string, draft?: string) {
  window.dispatchEvent(new CustomEvent("flow-open-chat", { detail: { id, draft: draft ?? "" } }));
}

export default function Shell({ children }: { children: React.ReactNode }) {
  const pathname = usePathname() ?? "/";
  const router = useRouter();
  const { mode, setMode } = useTheme();
  const [collapsed, setCollapsed] = useState(false);
  const [mobileOpen, setMobileOpen] = useState(false);
  const [tenantName, setTenantName] = useState("");
  const [role, setRole] = useState("");
  const [orgs, setOrgs] = useState<any[]>([]);
  const [activeOrgId, setActiveOrgId] = useState("");
  const [moneyReady, setMoneyReady] = useState(false);
  const [orgOpen, setOrgOpen] = useState(false);
  const [switchingOrg, setSwitchingOrg] = useState("");
  const counts = useBadges();
  const [convs, setConvs] = useState<any[]>([]);
  const [activeChat, setActiveChat] = useState("");
  const [paletteOpen, setPaletteOpen] = useState(false);
  const [userMenuOpen, setUserMenuOpen] = useState(false);
  const [browseOpen, setBrowseOpen] = useState(false);
  const [newMenuOpen, setNewMenuOpen] = useState(false);
  const [setupDone, setSetupDone] = useState(true);
  const [chatMenuId, setChatMenuId] = useState("");
  const [chatMenuPos, setChatMenuPos] = useState<{ x: number; y: number } | null>(null);
  const [renamingId, setRenamingId] = useState("");
  const [renameText, setRenameText] = useState("");
  const [confirmDeleteId, setConfirmDeleteId] = useState("");
  const [deleting, setDeleting] = useState(false);
  const [chatErr, setChatErr] = useState("");
  const chatMenuRef = useRef<HTMLDivElement>(null);
  const renameInputRef = useRef<HTMLInputElement>(null);
  const sideRef = useRef<HTMLElement>(null);
  const userWrapRef = useRef<HTMLDivElement>(null);
  const orgWrapRef = useRef<HTMLDivElement>(null);
  const newChatRef = useRef<HTMLDivElement>(null);

  const loadConvs = useCallback(async () => {
    try {
      setConvs(await agentApi.listChats());
    } catch {
      /* list is decoration here */
    }
  }, []);

  useEffect(() => {
    if (localStorage.getItem("flow_side_collapsed") === "1") setCollapsed(true);
    const w = Number(localStorage.getItem("flow_side_w"));
    if (Number.isFinite(w) && w >= 200 && w <= 420)
      sideRef.current?.style.setProperty("--side-w", `${w}px`);
    setActiveChat(localStorage.getItem("flow_active_chat") ?? "");
    const onOpen = (e: Event) => {
      const id = (e as CustomEvent).detail?.id ?? "";
      setActiveChat(id);
    };
    window.addEventListener("flow-open-chat", onOpen);
    return () => window.removeEventListener("flow-open-chat", onOpen);
  }, []);

  useEffect(() => {
    setMobileOpen(false);
    setUserMenuOpen(false);
    setNewMenuOpen(false);
    setBrowseOpen(false);
    setChatMenuId("");
    setConfirmDeleteId("");
    setChatErr("");
  }, [pathname]);

  // Name the screen in the tab and for screen readers. Without this every
  // page in the app announced the same title.
  useEffect(() => {
    const hit = ALL_DESTS.find((d) => pathname === d.href || pathname.startsWith(d.href + "/"));
    document.title = hit ? `${hit.label} — Flow` : "Flow";
  }, [pathname]);

  useEffect(() => {
    const onChanged = () => void loadConvs();
    window.addEventListener("flow-chats-changed", onChanged);
    return () => window.removeEventListener("flow-chats-changed", onChanged);
  }, [loadConvs]);

  useEffect(() => {
    function onOrgChanged() {
      api
        .tenants()
        .then((t) => {
          if (!Array.isArray(t)) return;
          setOrgs(t);
          const cur =
            t.find((x) => x.active) ??
            t.find((x) => x.tenant_id === localStorage.getItem("flow_tenant")) ??
            t[0];
          if (cur) {
            setTenantName(cur.name);
            setRole(cur.role ?? "");
            setActiveOrgId(cur.tenant_id);
            localStorage.setItem("flow_tenant", cur.tenant_id);
            setMoneyCurrency(cur.currency);
          }
        })
        .catch(() => {});
    }
    window.addEventListener("flow-org-changed", onOrgChanged);
    return () => window.removeEventListener("flow-org-changed", onOrgChanged);
  }, []);

  useEffect(() => {
    loadReference()
      .then((d) => setCurrencyMinorUnits(d.currencies))
      .catch(() => {});
  }, []);

  useEffect(() => {
    if (!token()) return;
    let live = true;
    const loadSetup = () => {
      agentApi
        .onboarding()
        .then((o) => {
          if (live) setSetupDone(!o || o.status === "done_for_now");
        })
        .catch(() => {
          if (live) setSetupDone(true);
        });
    };
    loadSetup();
    window.addEventListener("flow-onboarding-changed", loadSetup);
    return () => {
      live = false;
      window.removeEventListener("flow-onboarding-changed", loadSetup);
    };
  }, [pathname]);

  useEffect(() => {
    if (renamingId) {
      renameInputRef.current?.focus();
      renameInputRef.current?.select();
    }
  }, [renamingId]);

  async function doRename(id: string) {
    const title = renameText.trim();
    setRenamingId("");
    if (!title) return;
    try {
      const out = await agentApi.patchChat(id, { title });
      setConvs((prev) => prev.map((c) => (c.id === id ? { ...c, title: out.title ?? title } : c)));
      window.dispatchEvent(
        new CustomEvent("flow-chat-renamed", { detail: { id, title: out.title ?? title } }),
      );
    } catch (e: any) {
      setChatErr(userActionFor(e));
    }
  }

  async function doDelete(id: string) {
    setDeleting(true);
    try {
      await agentApi.deleteChat(id);
      setConfirmDeleteId("");
      setChatMenuId("");
      setConvs((prev) => prev.filter((c) => c.id !== id));
      try {
        localStorage.removeItem(`flow_draft:${id}`);
      } catch {
        /* ignore */
      }
      if (id === activeChat || localStorage.getItem("flow_active_chat") === id) {
        localStorage.removeItem("flow_active_chat");
        setActiveChat("");
        if (pathname === "/chat") {
          router.push("/chat");
          openChatEvent("");
        }
      }
    } catch (e: any) {
      setConfirmDeleteId("");
      setChatMenuId("");
      setChatErr(userActionFor(e));
    } finally {
      setDeleting(false);
    }
  }

  function openChatMenu(id: string, e: React.MouseEvent) {
    e.preventDefault();
    e.stopPropagation();
    const r = (e.currentTarget as HTMLElement).getBoundingClientRect();
    const x = Math.max(8, Math.min(r.right - 176, window.innerWidth - 184));
    const y = Math.min(r.bottom + 4, window.innerHeight - 150);
    setChatMenuPos({ x, y });
    setChatMenuId(id);
    setChatErr("");
  }

  useEffect(() => {
    if (!token()) {
      redirectToSignIn();
      return;
    }
    let live = true;
    api
      .me()
      .then(async (m) => {
        if (!live) return null;
        if (!m.tenant_id) {
          // No active company: either the person has none yet, or theirs is
          // paused or closed. Send them to the right screen.
          const list = await api.organizations().catch(() => []);
          const paused =
            Array.isArray(list) && list.some((o: any) => (o.status ?? "active") !== "active");
          const target = paused ? "/restore" : "/organizations/new";
          if (window.location.pathname !== target) router.replace(target);
          setMoneyReady(true);
          return null;
        }
        setTenantName(m.organization?.name ?? "");
        setRole(m.role ?? "");
        setActiveOrgId(m.tenant_id ?? "");
        localStorage.setItem("flow_tenant", m.tenant_id ?? "");
        setMoneyCurrency(m.organization?.currency);
        return api.tenants();
      })
      .then((t) => {
        if (!live) return;
        if (t) {
          setOrgs(t);
          const cur =
            t.find((x) => x.active) ??
            t.find((x) => x.tenant_id === localStorage.getItem("flow_tenant")) ??
            t[0];
          if (cur) {
            setTenantName(cur.name);
            setRole(cur.role ?? "");
            setActiveOrgId(cur.tenant_id);
            localStorage.setItem("flow_tenant", cur.tenant_id);
            setMoneyCurrency(cur.currency);
          }
        }
        loadConvs();
        setMoneyReady(true);
      })
      .catch((e: any) => {
        if (e?.status === 401) {
          redirectToSignIn();
          return;
        }
        loadConvs();
        setMoneyReady(true);
      });
    const t = setInterval(loadConvs, 60000);
    return () => {
      live = false;
      clearInterval(t);
    };
  }, [router, loadConvs]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        setPaletteOpen((o) => !o);
      }
      if (e.key === "Escape") {
        setPaletteOpen(false);
        setUserMenuOpen(false);
        setNewMenuOpen(false);
        setBrowseOpen(false);
        setChatMenuId("");
        setConfirmDeleteId("");
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  useEffect(() => {
    if (!userMenuOpen && !newMenuOpen && !chatMenuId) return;
    const onDown = (e: MouseEvent) => {
      const t = e.target as Node;
      if (userMenuOpen && !(userWrapRef.current && userWrapRef.current.contains(t)))
        setUserMenuOpen(false);
      if (orgOpen && !(orgWrapRef.current && orgWrapRef.current.contains(t))) setOrgOpen(false);
      if (newMenuOpen && newChatRef.current && !newChatRef.current.contains(t))
        setNewMenuOpen(false);
      if (chatMenuId && !(chatMenuRef.current && chatMenuRef.current.contains(t))) {
        setChatMenuId("");
        setConfirmDeleteId("");
      }
    };
    document.addEventListener("mousedown", onDown);
    return () => document.removeEventListener("mousedown", onDown);
  }, [userMenuOpen, newMenuOpen, orgOpen, chatMenuId]);

  function toggleCollapse() {
    setCollapsed((c) => {
      localStorage.setItem("flow_side_collapsed", c ? "0" : "1");
      return !c;
    });
  }

  function logout() {
    clearSession();
    router.push("/login");
  }

  async function switchOrganization(tenantId: string) {
    if (!tenantId || tenantId === activeOrgId || switchingOrg) {
      setOrgOpen(false);
      return;
    }
    setSwitchingOrg(tenantId);
    setChatErr("");
    try {
      const out = await api.switchOrg(tenantId);
      localStorage.setItem("flow_tenant", out.tenant_id);
      localStorage.removeItem("flow_active_chat");
      setOrgOpen(false);
      window.location.assign("/home");
    } catch (e: any) {
      setChatErr(userActionFor(e));
      setSwitchingOrg("");
    }
  }

  function newChat(draft?: string) {
    setNewMenuOpen(false);
    localStorage.removeItem("flow_active_chat");
    setActiveChat("");
    router.push(draft ? `/chat?draft=${encodeURIComponent(draft)}` : "/chat");
    openChatEvent("", draft);
  }

  function onResizeStart(e: React.PointerEvent) {
    e.preventDefault();
    const side = sideRef.current;
    if (!side || collapsed) return;
    const startX = e.clientX;
    const startW = side.getBoundingClientRect().width;
    const move = (ev: PointerEvent) => {
      const w = Math.min(380, Math.max(208, Math.round(startW + ev.clientX - startX)));
      side.style.setProperty("--side-w", `${w}px`);
    };
    const up = () => {
      window.removeEventListener("pointermove", move);
      window.removeEventListener("pointerup", up);
      localStorage.setItem("flow_side_w", String(Math.round(side.getBoundingClientRect().width)));
    };
    window.addEventListener("pointermove", move);
    window.addEventListener("pointerup", up);
  }

  const isBare = pathname === "/chat" || pathname.startsWith("/waiting/");
  const initials = (tenantName || "F").slice(0, 2).toUpperCase();
  const isActive = (href: string) =>
    pathname === href || (href !== "/" && pathname.startsWith(href + "/"));

  return (
    <div className="shell">
      <a className="skip-link" href="#main">
        Skip to content
      </a>
      <DialogHost />
      {mobileOpen && <div className="scrim" onClick={() => setMobileOpen(false)} />}
      <aside
        ref={sideRef}
        className={`side${collapsed ? " collapsed" : ""}${mobileOpen ? " open" : ""}`}
        aria-label="Navigation"
      >
        <div className="side-brand">
          <span className="brand-lockup">
            <span className="brand-mark">F</span>
            <span className="brand-name">Flow</span>
          </span>
          <button
            className="icon-btn side-collapse-toggle"
            onClick={toggleCollapse}
            title={collapsed ? "Show sidebar" : "Hide sidebar"}
            aria-label={collapsed ? "Show sidebar" : "Hide sidebar"}
          >
            <IconPanel />
          </button>
        </div>

        <div className="org-switch" ref={orgWrapRef}>
          <button
            className="org-btn"
            type="button"
            onClick={() => setOrgOpen((o) => !o)}
            title={tenantName || "Organization"}
            aria-haspopup="menu"
            aria-expanded={orgOpen}
          >
            <span className="org-mark">{initials}</span>
            <span className="org-text">
              <span className="org-name">{tenantName || "My organization"}</span>
              <span className="org-role">{role || "member"}</span>
            </span>
            <IconChevron width={14} height={14} />
          </button>
          {orgOpen && (
            <div className="pop-menu org-menu" role="menu" aria-label="Switch organization">
              <div className="pop-head">Your organizations</div>
              {orgs.map((o) => {
                const active = o.tenant_id === activeOrgId;
                // A paused or closed company can not be opened. Say why, and
                // let an owner restore it from the restore page.
                const paused = o.status === "suspended";
                const closed = o.status === "deleted" || o.status === "closed";
                const blocked = paused || closed;
                return (
                  <button
                    key={o.tenant_id}
                    className="pop-option org-option"
                    role="menuitem"
                    disabled={switchingOrg !== "" || blocked}
                    onClick={() => void switchOrganization(o.tenant_id)}
                    title={
                      blocked ? "This company is paused or closed. Restore it first." : undefined
                    }
                  >
                    {active && !blocked ? <IconCheck /> : <span className="pop-gap" />}
                    <span className="org-option-text">
                      <span className="org-option-name">{o.name}</span>
                      <span className="org-option-role">
                        {o.role}
                        {o.org_type ? " · " + o.org_type : ""}
                        {paused ? " · paused" : closed ? " · closed" : ""}
                      </span>
                    </span>
                  </button>
                );
              })}
              {orgs.some((o: any) => o.status && o.status !== "active") && (
                <Link className="pop-option" href="/restore" onClick={() => setOrgOpen(false)}>
                  Restore a paused company
                </Link>
              )}
              {orgs.length === 0 && <div className="org-menu-empty">No organizations yet.</div>}
              <div className="pop-sep" />
              <Link
                className="pop-option"
                href="/organizations/new"
                onClick={() => setOrgOpen(false)}
              >
                <IconPlus /> New organization
              </Link>
            </div>
          )}
        </div>

        <nav className="nav quick-nav">
          <button className="navrow" onClick={() => setPaletteOpen(true)} title="Search (Ctrl+K)">
            <IconSearch />
            <span className="nav-label">Search</span>
            <span className="nav-kbd">Ctrl K</span>
          </button>
          <button className="navrow" onClick={() => setBrowseOpen(true)} title="Browse all screens">
            <IconGrid />
            <span className="nav-label">Browse</span>
            <span className="nav-kbd">All</span>
          </button>
        </nav>

        <nav className="nav" aria-label="Primary" style={{ marginTop: 8 }}>
          {DESTS.map((d) => (
            <Link
              key={d.href}
              href={d.href}
              className={`navrow${isActive(d.href) ? " active" : ""}`}
              title={d.blurb}
              aria-current={isActive(d.href) ? "page" : undefined}
            >
              {d.icon}
              <span className="nav-label">{d.label}</span>
              {d.badgeKey && (counts[d.badgeKey] ?? 0) > 0 && (
                <span className="nav-count">{counts[d.badgeKey]}</span>
              )}
            </Link>
          ))}
          {!setupDone && (
            <Link href="/onboarding" className="navrow setup-nav" title="Company setup">
              <IconSpark />
              <span className="nav-label">Set up Flow</span>
            </Link>
          )}
        </nav>

        <div className="side-list">
          <div
            className="list-label"
            style={{ display: "flex", alignItems: "center", justifyContent: "space-between" }}
          >
            <span>Recent chats</span>
            <div className="new-chat-nav" ref={newChatRef} style={{ display: "flex", gap: 2 }}>
              <button
                className="icon-btn"
                style={{ width: 24, height: 24 }}
                onClick={() => newChat()}
                title="New chat"
                aria-label="New chat"
              >
                <IconPlus width={14} height={14} />
              </button>
              <button
                className="icon-btn"
                style={{ width: 24, height: 24 }}
                onClick={() => setNewMenuOpen((o) => !o)}
                title="Start with a task"
                aria-label="Start with a task"
                aria-haspopup="menu"
                aria-expanded={newMenuOpen}
              >
                <IconChevron width={14} height={14} />
              </button>
              {newMenuOpen && (
                <div
                  className="pop-menu new-chat-menu"
                  role="menu"
                  style={{ position: "absolute", right: 8, top: 220, zIndex: 60 }}
                >
                  <div className="pop-head">Start with a task</div>
                  {CHAT_STARTERS.map((s) => (
                    <button key={s.label} className="pop-option" onClick={() => newChat(s.prompt)}>
                      {s.label}
                    </button>
                  ))}
                </div>
              )}
            </div>
          </div>
          {chatErr && (
            <p className="muted" role="alert" style={{ padding: "2px 11px", fontSize: 12.5 }}>
              {chatErr}
            </p>
          )}
          {convs.length === 0 ? (
            <p className="muted" style={{ padding: "2px 11px", fontSize: 12.5, lineHeight: 1.5 }}>
              No chats yet. Ask Flow below.
            </p>
          ) : (
            convs.map((c) => {
              const active = pathname === "/chat" && c.id === activeChat;
              const renaming = renamingId === c.id;
              return (
                <div key={c.id} className={`session-row${active ? " active" : ""}`}>
                  {renaming ? (
                    <input
                      ref={renameInputRef}
                      className="session-rename-input"
                      value={renameText}
                      onChange={(e) => setRenameText(e.target.value)}
                      onBlur={() => void doRename(c.id)}
                      onKeyDown={(e) => {
                        if (e.key === "Enter") {
                          e.preventDefault();
                          void doRename(c.id);
                        }
                        if (e.key === "Escape") {
                          e.preventDefault();
                          setRenamingId("");
                        }
                      }}
                      aria-label="Rename chat"
                    />
                  ) : (
                    <Link
                      href={`/chat?c=${c.id}`}
                      className="session"
                      title={c.title || "New conversation"}
                      onClick={() => {
                        localStorage.setItem("flow_active_chat", c.id);
                        setActiveChat(c.id);
                        openChatEvent(c.id);
                        setMobileOpen(false);
                      }}
                    >
                      <span className="tl">{c.title || "New conversation"}</span>
                      <span className="row-when">{fmtWhen(c.updated_at || c.created_at)}</span>
                    </Link>
                  )}
                  {!renaming && (
                    <span className="session-menu">
                      <button
                        className="icon-btn session-menu-btn"
                        title="Chat options"
                        aria-label="Chat options"
                        aria-haspopup="menu"
                        aria-expanded={chatMenuId === c.id}
                        onClick={(e) => openChatMenu(c.id, e)}
                      >
                        <IconDots />
                      </button>
                    </span>
                  )}
                </div>
              );
            })
          )}
        </div>

        <div className="side-foot">
          <div className="user-menu-wrap" ref={userWrapRef}>
            <button
              className="user-pill"
              onClick={() => setUserMenuOpen((o) => !o)}
              title={tenantName || undefined}
              aria-haspopup="menu"
              aria-expanded={userMenuOpen}
            >
              <span className="avatar">{initials}</span>
              <span className="side-foot-text">
                <span className="user-name">{tenantName || "My company"}</span>
                {role && <span className="user-role">{role}</span>}
              </span>
            </button>
            {userMenuOpen && (
              <div className="pop-menu" role="menu">
                <Link className="pop-option" href="/me" onClick={() => setUserMenuOpen(false)}>
                  <IconUser /> My record
                </Link>
                <Link className="pop-option" href="/team" onClick={() => setUserMenuOpen(false)}>
                  <IconUsers /> My team
                </Link>
                <Link
                  className="pop-option"
                  href="/onboarding"
                  onClick={() => setUserMenuOpen(false)}
                >
                  <IconSpark /> Set up Flow
                </Link>
                <Link
                  className="pop-option"
                  href="/settings"
                  onClick={() => setUserMenuOpen(false)}
                >
                  <IconGear /> Settings
                </Link>
                <div className="pop-sep" />
                {(["light", "dark", "system"] as ThemeMode[]).map((m) => (
                  <button key={m} className="pop-option" onClick={() => setMode(m)}>
                    {m === mode ? <IconCheck /> : <span className="pop-gap" />}
                    {m === "light" ? "Light theme" : m === "dark" ? "Dark theme" : "System theme"}
                  </button>
                ))}
                <div className="pop-sep" />
                <button className="pop-option" onClick={logout}>
                  <IconLogout /> Log out
                </button>
              </div>
            )}
          </div>
        </div>
      </aside>
      <div
        className="side-resize-handle"
        role="separator"
        aria-orientation="vertical"
        aria-label="Resize sidebar"
        onPointerDown={onResizeStart}
        onDoubleClick={() => {
          sideRef.current?.style.removeProperty("--side-w");
          localStorage.removeItem("flow_side_w");
        }}
      />

      <div className="main-col">
        <button
          className="icon-btn mobile-menu-btn"
          onClick={() => setMobileOpen(true)}
          title="Menu"
          aria-label="Menu"
        >
          <IconMenu />
        </button>
        {isBare ? (
          <main className="chat-main" id="main" tabIndex={-1}>
            {moneyReady ? children : <div className="rec-empty">Loading your workspace…</div>}
          </main>
        ) : (
          <main className="main" id="main" tabIndex={-1}>
            <div className="pane-inner">
              {moneyReady ? children : <div className="rec-empty">Loading your workspace…</div>}
            </div>
          </main>
        )}
      </div>

      {chatMenuId && chatMenuPos && confirmDeleteId !== chatMenuId && (
        <div
          ref={chatMenuRef}
          className="pop-menu chat-item-menu"
          role="menu"
          aria-label="Chat options"
          style={{ left: chatMenuPos.x, top: chatMenuPos.y, position: "fixed" }}
        >
          <button
            className="pop-option"
            onClick={() => {
              const c = convs.find((x: any) => x.id === chatMenuId);
              setRenameText(c?.title || "");
              setRenamingId(chatMenuId);
              setChatMenuId("");
            }}
          >
            <IconPencil /> Rename
          </button>
          <button className="pop-option danger" onClick={() => setConfirmDeleteId(chatMenuId)}>
            <IconTrash /> Delete
          </button>
        </div>
      )}

      {confirmDeleteId &&
        (() => {
          const c = convs.find((x: any) => x.id === confirmDeleteId);
          const title = c?.title || "New conversation";
          return (
            <div
              className="modal-overlay"
              onClick={() => {
                if (!deleting) setConfirmDeleteId("");
              }}
            >
              <div
                className="modal-card"
                role="alertdialog"
                aria-modal="true"
                aria-labelledby="delete-chat-title"
                aria-describedby="delete-chat-desc"
                onClick={(e) => e.stopPropagation()}
              >
                <div className="modal-icon danger">
                  <IconTrash width={20} height={20} />
                </div>
                <h2 id="delete-chat-title">Delete this chat?</h2>
                <p id="delete-chat-desc" className="modal-text">
                  {`“${title}” and all its messages will be deleted. This cannot be undone.`}
                </p>
                <p className="muted modal-note">
                  Files attached to this chat are deleted with it too.
                </p>
                <div className="modal-actions">
                  <button
                    type="button"
                    className="ghost"
                    onClick={() => setConfirmDeleteId("")}
                    disabled={deleting}
                  >
                    Cancel
                  </button>
                  <button
                    type="button"
                    className="danger"
                    onClick={() => void doDelete(confirmDeleteId)}
                    disabled={deleting}
                  >
                    {deleting ? "Deleting…" : "Delete chat"}
                  </button>
                </div>
              </div>
            </div>
          );
        })()}

      {paletteOpen && (
        <SearchPalette
          convs={convs}
          onClose={() => setPaletteOpen(false)}
          onAsk={(q) => {
            setPaletteOpen(false);
            newChat(q);
          }}
          onOpenChat={(id) => {
            setPaletteOpen(false);
            localStorage.setItem("flow_active_chat", id);
            setActiveChat(id);
            router.push(`/chat?c=${id}`);
            openChatEvent(id);
          }}
          onNavigate={(href) => {
            setPaletteOpen(false);
            router.push(href);
          }}
        />
      )}
      {browseOpen && (
        <BrowseOverlay
          onClose={() => setBrowseOpen(false)}
          onNavigate={(href) => {
            setBrowseOpen(false);
            router.push(href);
          }}
        />
      )}
    </div>
  );
}

function SearchPalette({
  convs,
  onClose,
  onAsk,
  onOpenChat,
  onNavigate,
}: {
  convs: any[];
  onClose: () => void;
  onAsk: (q: string) => void;
  onOpenChat: (id: string) => void;
  onNavigate: (href: string) => void;
}) {
  const [q, setQ] = useState("");
  const [sel, setSel] = useState(0);
  const inputRef = useRef<HTMLInputElement>(null);
  useEffect(() => {
    inputRef.current?.focus();
  }, []);

  const query = q.trim().toLowerCase();
  const pages = query
    ? ALL_DESTS.filter(
        (d) => d.label.toLowerCase().includes(query) || d.blurb.toLowerCase().includes(query),
      )
    : ALL_DESTS;
  const chats = query
    ? convs
        .filter((c) =>
          String(c.title || "")
            .toLowerCase()
            .includes(query),
        )
        .slice(0, 6)
    : convs.slice(0, 6);
  const total = pages.length + chats.length + (query ? 1 : 0);
  const preview = sel < pages.length ? pages[sel] : null;
  const previewChat =
    sel >= pages.length && sel - pages.length < chats.length ? chats[sel - pages.length] : null;

  function onKey(e: React.KeyboardEvent) {
    if (e.key === "ArrowDown") {
      e.preventDefault();
      setSel((s) => Math.min(total - 1, s + 1));
    }
    if (e.key === "ArrowUp") {
      e.preventDefault();
      setSel((s) => Math.max(0, s - 1));
    }
    if (e.key === "Enter") {
      e.preventDefault();
      if (sel < pages.length) onNavigate(pages[sel].href);
      else if (previewChat) onOpenChat(previewChat.id);
      else if (query) onAsk(q.trim());
    }
  }

  return (
    <div className="palette-overlay" onClick={onClose}>
      <div
        className="palette"
        role="dialog"
        aria-label="Search"
        onClick={(e) => e.stopPropagation()}
        onKeyDown={onKey}
      >
        <div className="palette-inputrow">
          <IconSearch />
          <input
            ref={inputRef}
            className="palette-input"
            value={q}
            onChange={(e) => {
              setQ(e.target.value);
              setSel(0);
            }}
            placeholder="Search pages and chats…"
            aria-label="Search"
          />
          <button className="icon-btn palette-x" onClick={onClose} aria-label="Close search">
            <IconX />
          </button>
        </div>
        <div className="palette-body">
          <div className="palette-results">
            {pages.length > 0 && <div className="palette-group">Pages</div>}
            {pages.map((d, i) => (
              <button
                key={d.href}
                className={`palette-row${sel === i ? " selected" : ""}`}
                onMouseEnter={() => setSel(i)}
                onClick={() => onNavigate(d.href)}
              >
                <span className="row-lead">{d.icon}</span>
                <span className="palette-title">{d.label}</span>
                <span className="palette-desc">{d.blurb}</span>
              </button>
            ))}
            {chats.length > 0 && <div className="palette-group">Recent chats</div>}
            {chats.map((c, i) => {
              const idx = pages.length + i;
              return (
                <button
                  key={c.id}
                  className={`palette-row${sel === idx ? " selected" : ""}`}
                  onMouseEnter={() => setSel(idx)}
                  onClick={() => onOpenChat(c.id)}
                >
                  <span className="palette-title">{c.title || "New conversation"}</span>
                  <span className="row-when">{fmtWhen(c.updated_at || c.created_at)}</span>
                </button>
              );
            })}
            {query && (
              <button
                className={`palette-row${sel === total - 1 ? " selected" : ""}`}
                onMouseEnter={() => setSel(total - 1)}
                onClick={() => onAsk(q.trim())}
              >
                <span className="row-lead">
                  <IconBot />
                </span>
                <span className="palette-title">Ask the agent: “{q.trim()}”</span>
              </button>
            )}
            {total === 0 && (
              <div className="palette-empty">No results. Press Enter to ask the agent.</div>
            )}
          </div>
          <div className="palette-preview">
            {preview ? (
              <>
                <div className="preview-lead">{preview.icon}</div>
                <p style={{ fontSize: 15, fontWeight: 600, margin: "10px 0 4px" }}>
                  {preview.label}
                </p>
                <p className="muted" style={{ margin: 0 }}>
                  {preview.blurb}
                </p>
              </>
            ) : previewChat ? (
              <>
                <p style={{ fontSize: 15, fontWeight: 600, margin: "0 0 4px" }}>
                  {previewChat.title || "New conversation"}
                </p>
                <p className="muted" style={{ margin: 0 }}>
                  Chat · {fmtWhen(previewChat.updated_at || previewChat.created_at)}
                </p>
              </>
            ) : query ? (
              <p className="muted" style={{ margin: 0 }}>
                Start a chat with this question. The agent drafts first; you approve.
              </p>
            ) : (
              <p className="muted" style={{ margin: 0 }}>
                Type to search. Or press Enter on your words to ask the agent.
              </p>
            )}
          </div>
        </div>
        <div className="palette-foot">
          <span>
            <span className="kbd">↑↓</span> move
          </span>
          <span>
            <span className="kbd">↵</span> open
          </span>
          <span>
            <span className="kbd">esc</span> close
          </span>
        </div>
      </div>
    </div>
  );
}

function BrowseOverlay({
  onClose,
  onNavigate,
}: {
  onClose: () => void;
  onNavigate: (href: string) => void;
}) {
  const [q, setQ] = useState("");
  const [sel, setSel] = useState(0);
  const inputRef = useRef<HTMLInputElement>(null);
  useEffect(() => {
    inputRef.current?.focus();
  }, []);
  const query = q.trim().toLowerCase();
  const items = query
    ? ALL_DESTS.filter(
        (d) => d.label.toLowerCase().includes(query) || d.blurb.toLowerCase().includes(query),
      )
    : ALL_DESTS;
  const cols = 2;
  function onKey(e: React.KeyboardEvent) {
    if (e.key === "ArrowRight") {
      e.preventDefault();
      setSel((s) => Math.min(items.length - 1, s + 1));
    }
    if (e.key === "ArrowLeft") {
      e.preventDefault();
      setSel((s) => Math.max(0, s - 1));
    }
    if (e.key === "ArrowDown") {
      e.preventDefault();
      setSel((s) => Math.min(items.length - 1, s + cols));
    }
    if (e.key === "ArrowUp") {
      e.preventDefault();
      setSel((s) => Math.max(0, s - cols));
    }
    if (e.key === "Enter") {
      e.preventDefault();
      if (items[sel]) onNavigate(items[sel].href);
    }
  }
  return (
    <div className="palette-overlay" onClick={onClose}>
      <div
        className="browse-palette"
        role="dialog"
        aria-label="Browse all screens"
        onClick={(e) => e.stopPropagation()}
        onKeyDown={onKey}
      >
        <div className="palette-inputrow">
          <IconGrid />
          <input
            ref={inputRef}
            className="palette-input"
            value={q}
            onChange={(e) => {
              setQ(e.target.value);
              setSel(0);
            }}
            placeholder="Browse screens…"
            aria-label="Browse screens"
          />
          <button className="icon-btn" onClick={onClose} aria-label="Close browse">
            <IconX />
          </button>
        </div>
        <div className="browse-grid" role="listbox" aria-label="Screens">
          {items.map((d, i) => (
            <button
              key={d.href}
              className={`browse-tile${sel === i ? " selected" : ""}`}
              onMouseEnter={() => setSel(i)}
              onClick={() => onNavigate(d.href)}
            >
              <span className="browse-icon">{d.icon}</span>
              <span className="browse-name">{d.label}</span>
              <span className="browse-blurb">{d.blurb}</span>
            </button>
          ))}
          {items.length === 0 && (
            <div className="browse-empty">No screen matches. Try fewer words.</div>
          )}
        </div>
        <div className="palette-foot">
          <span>
            <span className="kbd">←→↑↓</span> move
          </span>
          <span>
            <span className="kbd">↵</span> open
          </span>
          <span>
            <span className="kbd">esc</span> close
          </span>
        </div>
      </div>
    </div>
  );
}
