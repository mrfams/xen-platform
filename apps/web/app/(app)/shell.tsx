"use client";

import { useEffect, useMemo, useState } from "react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { api, clearSession, token } from "../../lib/api";
import { useTheme } from "../../lib/theme";
import {
  IconBooks, IconBot, IconChart, IconChat, IconCheck, IconCollapse, IconGear,
  IconHome, IconLogout, IconMenu, IconMoon, IconPay, IconSearch, IconSliders,
  IconSun, IconUser, IconUsers,
} from "../../lib/icons";

type NavItem = { href: string; label: string; icon: React.ReactNode; badgeKey?: string };
type NavSection = { title: string; items: NavItem[] };

const SECTIONS: NavSection[] = [
  {
    title: "Work",
    items: [
      { href: "/today", label: "Today", icon: <IconHome />, badgeKey: "today" },
      { href: "/approvals", label: "Approvals", icon: <IconCheck />, badgeKey: "approvals" },
      { href: "/chat", label: "Chat", icon: <IconChat /> },
    ],
  },
  {
    title: "Company",
    items: [
      { href: "/employees", label: "Employees", icon: <IconUsers /> },
      { href: "/me", label: "My record", icon: <IconUser /> },
    ],
  },
  {
    title: "Money",
    items: [
      { href: "/payroll", label: "Payroll", icon: <IconPay /> },
      { href: "/accounting", label: "Accounting", icon: <IconBooks /> },
      { href: "/reports", label: "Reports", icon: <IconChart /> },
    ],
  },
  {
    title: "System",
    items: [
      { href: "/agents", label: "Agents", icon: <IconBot /> },
      { href: "/flex", label: "Rules & fields", icon: <IconSliders /> },
      { href: "/settings", label: "Settings", icon: <IconGear /> },
    ],
  },
];

const ALL_ITEMS = SECTIONS.flatMap((s) => s.items);
const TITLES: Record<string, string> = Object.fromEntries(ALL_ITEMS.map((i) => [i.href, i.label]));
TITLES["/dashboard"] = "Overview";
TITLES["/accounting/phase5"] = "Accounting — extended";

function useBadges() {
  const [counts, setCounts] = useState<Record<string, number>>({});
  useEffect(() => {
    if (!token()) return;
    let live = true;
    const load = async () => {
      try {
        const [pend, today] = await Promise.all([
          api.pendingActions().catch(() => [] as any[]),
          api.today().catch(() => null),
        ]);
        if (!live) return;
        const findings = Array.isArray(today?.findings) ? today.findings.length : 0;
        setCounts({ approvals: Array.isArray(pend) ? pend.length : 0, today: findings });
      } catch { /* badges are decoration */ }
    };
    load();
    const t = setInterval(load, 60000);
    return () => { live = false; clearInterval(t); };
  }, []);
  return counts;
}

export default function Shell({ children }: { children: React.ReactNode }) {
  const pathname = usePathname() ?? "/";
  const router = useRouter();
  const { mode, setMode } = useTheme();
  const [collapsed, setCollapsed] = useState(false);
  const [mobileOpen, setMobileOpen] = useState(false);
  const [query, setQuery] = useState("");
  const [tenantName, setTenantName] = useState("");
  const [userEmail, setUserEmail] = useState("");
  const counts = useBadges();

  useEffect(() => {
    const saved = localStorage.getItem("flow_side_collapsed");
    if (saved === "1") setCollapsed(true);
  }, []);
  useEffect(() => { setMobileOpen(false); }, [pathname]);

  useEffect(() => {
    if (!token()) { router.replace("/"); return; }
    api.tenants().then((t) => {
      const cur = t.find((x) => x.tenant_id === localStorage.getItem("flow_tenant")) ?? t[0];
      if (cur) setTenantName(cur.name);
    }).catch(() => {});
    api.me().then((m) => { if (m) setUserEmail(""); }).catch(() => {});
  }, [router]);

  function toggleCollapse() {
    setCollapsed((c) => {
      localStorage.setItem("flow_side_collapsed", c ? "0" : "1");
      return !c;
    });
  }

  function logout() {
    clearSession();
    router.push("/");
  }

  const results = useMemo(() => {
    const q = query.trim().toLowerCase();
    if (!q) return [];
    return ALL_ITEMS.filter((i) => i.label.toLowerCase().includes(q)).slice(0, 6);
  }, [query]);

  const title = TITLES[pathname] ?? "Flow";
  const initials = (userEmail || tenantName || "F").slice(0, 2).toUpperCase();
  const isDark = mode === "dark" || (mode === "system" && typeof window !== "undefined" && window.matchMedia("(prefers-color-scheme: dark)").matches);

  return (
    <div className="shell">
      {mobileOpen && <div className="scrim" onClick={() => setMobileOpen(false)} />}
      <aside className={`side${collapsed ? " collapsed" : ""}${mobileOpen ? " open" : ""}`}>
        <div className="side-brand">
          <span className="brand-mark">F</span>
          <span className="brand-name">Flow</span>
        </div>
        <div className="side-search">
          <input
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Search pages…"
            aria-label="Search pages"
          />
          {query.trim() && (
            <div style={{ display: "grid", gap: 2, marginTop: 6 }}>
              {results.length === 0 && <div className="muted" style={{ fontSize: 13, padding: "4px 8px" }}>No page found</div>}
              {results.map((i) => (
                <Link key={i.href} href={i.href} className="nav-item" onClick={() => setQuery("")}>
                  {i.icon}<span className="nav-label">{i.label}</span>
                </Link>
              ))}
            </div>
          )}
        </div>
        <nav>
          {SECTIONS.map((sec) => (
            <div key={sec.title}>
              <div className="nav-section">{sec.title}</div>
              {sec.items.map((item) => {
                const active = pathname === item.href || pathname.startsWith(item.href + "/");
                const n = item.badgeKey ? counts[item.badgeKey] ?? 0 : 0;
                return (
                  <Link key={item.href} href={item.href} className={`nav-item${active ? " active" : ""}`} title={item.label}>
                    {item.icon}
                    <span className="nav-label">{item.label}</span>
                    {n > 0 && <span className="nav-count">{n}</span>}
                  </Link>
                );
              })}
            </div>
          ))}
        </nav>
        <div className="side-foot">
          <div className="side-user" title={tenantName || undefined}>
            <span className="avatar">{initials}</span>
            <span className="side-foot-text" style={{ minWidth: 0 }}>
              <span style={{ display: "block", fontSize: 13, fontWeight: 600, overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap" }}>{tenantName || "My company"}</span>
              <span className="muted" style={{ display: "block", fontSize: 12 }}>Owner</span>
            </span>
          </div>
          <button className="nav-item" style={{ width: "100%", border: 0, background: "transparent", cursor: "pointer", textAlign: "left" }} onClick={logout} title="Log out">
            <IconLogout /><span className="nav-label">Log out</span>
          </button>
        </div>
      </aside>

      <div className="main-col">
        <header className="topbar">
          <button className="icon-btn" onClick={() => { if (window.innerWidth <= 860) setMobileOpen(true); else toggleCollapse(); }} title="Menu" aria-label="Menu">
            <IconMenu />
          </button>
          <span className="topbar-title">{title}</span>
          <span className="topbar-spacer" />
          <button className="icon-btn" onClick={() => setMode(isDark ? "light" : "dark")} title={isDark ? "Switch to light" : "Switch to dark"} aria-label="Toggle theme">
            {isDark ? <IconSun /> : <IconMoon />}
          </button>
          <button className="icon-btn" onClick={toggleCollapse} title="Collapse sidebar" aria-label="Collapse sidebar">
            <IconCollapse />
          </button>
        </header>
        <main className="main">{children}</main>
      </div>
    </div>
  );
}
