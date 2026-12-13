"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { api, clearSession, token } from "../../lib/api";
import { useTheme, type ThemeMode } from "../../lib/theme";
import {
  IconBooks, IconBot, IconChart, IconCheck, IconChevron, IconCopy, IconGear,
  IconGrid, IconHome, IconLogout, IconMenu, IconPanel, IconPay, IconPencil,
  IconPlus, IconSearch, IconSliders, IconTrash, IconUser, IconUsers, IconX,
  IconDots,
} from "../../lib/icons";

type Dest = { href: string; label: string; icon: React.ReactNode; blurb: string; badgeKey?: string };

const DESTS: Dest[] = [
  { href: "/today", label: "Today", icon: <IconHome />, blurb: "Findings that need your eye", badgeKey: "today" },
  { href: "/approvals", label: "Approvals", icon: <IconCheck />, blurb: "Drafts waiting for your decision", badgeKey: "approvals" },
  { href: "/chat", label: "Chat", icon: <IconBot />, blurb: "Talk to the agent; it drafts, you approve" },
  { href: "/employees", label: "Employees", icon: <IconUsers />, blurb: "People, terms, and records" },
  { href: "/me", label: "My record", icon: <IconUser />, blurb: "Your pay, leave, and bank request" },
  { href: "/payroll", label: "Payroll", icon: <IconPay />, blurb: "Pay runs, calculated and posted" },
  { href: "/accounting", label: "Accounting", icon: <IconBooks />, blurb: "Ledger, invoices, bills, bank" },
  { href: "/accounting/phase5", label: "Accounting — extended", icon: <IconBooks />, blurb: "Tax codes, stock, payment runs, periods" },
  { href: "/reports", label: "Reports", icon: <IconChart />, blurb: "Trial balance, P&L, cash flow" },
  { href: "/dashboard", label: "Dashboard", icon: <IconHome />, blurb: "Setup, findings, capabilities" },
  { href: "/agents", label: "Agents", icon: <IconBot />, blurb: "What the agent can do, and guardrails" },
  { href: "/flex", label: "Rules & fields", icon: <IconSliders />, blurb: "Country packs, rules, custom fields" },
  { href: "/settings", label: "Settings", icon: <IconGear />, blurb: "Appearance, account, company, knowledge" },
];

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
        const [pend, today] = await Promise.all([
          api.pendingActions().catch(() => [] as any[]),
          api.today().catch(() => null),
        ]);
        if (!live) return;
        setCounts({
          approvals: Array.isArray(pend) ? pend.length : 0,
          today: Array.isArray(today?.findings) ? today.findings.length : 0,
        });
      } catch { /* badges are decoration */ }
    };
    load();
    const t = setInterval(load, 60000);
    return () => { live = false; clearInterval(t); };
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
  const counts = useBadges();
  const [convs, setConvs] = useState<any[]>([]);
  const [activeChat, setActiveChat] = useState("");
  const [paletteOpen, setPaletteOpen] = useState(false);
  const [userMenuOpen, setUserMenuOpen] = useState(false);
  const [browseOpen, setBrowseOpen] = useState(false);
  const [newMenuOpen, setNewMenuOpen] = useState(false);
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
  const newChatRef = useRef<HTMLDivElement>(null);

  const loadConvs = useCallback(async () => {
    try { setConvs(await api.conversations()); } catch { /* list is decoration here */ }
  }, []);

  useEffect(() => {
    if (localStorage.getItem("flow_side_collapsed") === "1") setCollapsed(true);
    const w = Number(localStorage.getItem("flow_side_w"));
    if (Number.isFinite(w) && w >= 200 && w <= 520) sideRef.current?.style.setProperty("--side-w", `${w}px`);
    setActiveChat(localStorage.getItem("flow_active_chat") ?? "");
    const onOpen = (e: Event) => { const id = (e as CustomEvent).detail?.id ?? ""; setActiveChat(id); };
    window.addEventListener("flow-open-chat", onOpen);
    return () => window.removeEventListener("flow-open-chat", onOpen);
  }, []);

  useEffect(() => { setMobileOpen(false); setUserMenuOpen(false); setNewMenuOpen(false); setBrowseOpen(false); setChatMenuId(""); setConfirmDeleteId(""); setChatErr(""); }, [pathname]);

  useEffect(() => { if (renamingId) { renameInputRef.current?.focus(); renameInputRef.current?.select(); } }, [renamingId]);

  async function doRename(id: string) {
    const title = renameText.trim();
    setRenamingId("");
    if (!title) return;
    try {
      const out = await api.renameConversation(id, title);
      setConvs((prev) => prev.map((c) => (c.id === id ? { ...c, title: out.title ?? title } : c)));
      window.dispatchEvent(new CustomEvent("flow-chat-renamed", { detail: { id, title: out.title ?? title } }));
    } catch (e: any) { setChatErr(e?.message ?? "Rename failed"); }
  }

  async function doDelete(id: string) {
    setDeleting(true);
    try {
      await api.deleteConversation(id);
      setConfirmDeleteId("");
      setChatMenuId("");
      setConvs((prev) => prev.filter((c) => c.id !== id));
      try { localStorage.removeItem(`flow_draft:${id}`); } catch {}
      if (id === activeChat || localStorage.getItem("flow_active_chat") === id) {
        localStorage.removeItem("flow_active_chat");
        setActiveChat("");
        if (pathname === "/chat") { router.push("/chat"); openChatEvent(""); }
      }
    } catch (e: any) { setConfirmDeleteId(""); setChatMenuId(""); setChatErr(e?.message ?? "Delete failed"); }
    finally { setDeleting(false); }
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
    if (!token()) { router.replace("/"); return; }
    api.tenants().then((t) => {
      const cur = t.find((x) => x.tenant_id === localStorage.getItem("flow_tenant")) ?? t[0];
      if (cur) { setTenantName(cur.name); setRole(cur.role ?? ""); }
    }).catch(() => {});
    loadConvs();
    const t = setInterval(loadConvs, 60000);
    return () => clearInterval(t);
  }, [router, loadConvs]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") { e.preventDefault(); setPaletteOpen((o) => !o); }
      if (e.key === "Escape") { setPaletteOpen(false); setUserMenuOpen(false); setNewMenuOpen(false); setBrowseOpen(false); setChatMenuId(""); setConfirmDeleteId(""); }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  useEffect(() => {
    if (!userMenuOpen && !newMenuOpen && !chatMenuId) return;
    const onDown = (e: MouseEvent) => {
      const t = e.target as Node;
      if (userMenuOpen && !(userWrapRef.current && userWrapRef.current.contains(t))) setUserMenuOpen(false);
      if (newMenuOpen && newChatRef.current && !newChatRef.current.contains(t)) setNewMenuOpen(false);
      if (chatMenuId && !(chatMenuRef.current && chatMenuRef.current.contains(t))) { setChatMenuId(""); setConfirmDeleteId(""); }
    };
    document.addEventListener("mousedown", onDown);
    return () => document.removeEventListener("mousedown", onDown);
  }, [userMenuOpen, newMenuOpen, chatMenuId]);

  function toggleCollapse() {
    setCollapsed((c) => { localStorage.setItem("flow_side_collapsed", c ? "0" : "1"); return !c; });
  }

  function logout() { clearSession(); router.push("/"); }

  function newChat(draft?: string) {
    // Creation is deferred: no conversation is made until the first
    // message is sent. See chat page send() with no active id.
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
      const w = Math.min(520, Math.max(200, Math.round(startW + ev.clientX - startX)));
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

  const isChat = pathname === "/chat";
  const initials = (tenantName || "F").slice(0, 2).toUpperCase();

  return (
    <div className="shell">
      {mobileOpen && <div className="scrim" onClick={() => setMobileOpen(false)} />}
      <aside ref={sideRef} className={`side${collapsed ? " collapsed" : ""}${mobileOpen ? " open" : ""}`} aria-label="Navigation">
        <div className="side-brand">
          <span className="brand-lockup">
            <span className="brand-mark">F</span>
            <span className="brand-name">Flow</span>
          </span>
          <button className="icon-btn side-collapse-toggle" onClick={toggleCollapse} title={collapsed ? "Show sidebar" : "Hide sidebar"} aria-label={collapsed ? "Show sidebar" : "Hide sidebar"}>
            <IconPanel />
          </button>
        </div>

        <nav className="nav quick-nav">
          <button className="navrow" onClick={() => setPaletteOpen(true)} title="Search (Ctrl+K)">
            <IconSearch /><span className="nav-label">Search</span>
            <span className="nav-kbd">Ctrl K</span>
          </button>
        </nav>
        <div className="new-chat-nav" ref={newChatRef}>
          <button className="navrow new-chat-main" onClick={() => newChat()} title="New chat">
            <IconPlus /><span className="nav-label">New chat</span>
          </button>
          <button className="navrow new-chat-more" onClick={() => setNewMenuOpen((o) => !o)} title="More chat options" aria-haspopup="menu" aria-expanded={newMenuOpen}>
            <IconChevron />
          </button>
          {newMenuOpen && (
            <div className="pop-menu new-chat-menu" role="menu">
              <div className="pop-head">Start with a task</div>
              {CHAT_STARTERS.map((s) => (
                <button key={s.label} className="pop-option" onClick={() => newChat(s.prompt)}>{s.label}</button>
              ))}
            </div>
          )}
        </div>

        <button className="navrow" onClick={() => setBrowseOpen(true)} title="Browse all screens" style={{ marginTop: 6 }}>
          <IconGrid /><span className="nav-label">Browse</span>
          <span className="nav-kbd">All</span>
        </button>

        <div className="side-alerts">
          <Link href="/today" className={`navrow${pathname === "/today" ? " active" : ""}`} title="Today">
            <IconHome /><span className="nav-label">Today</span>
            {(counts.today ?? 0) > 0 && <span className="nav-count">{counts.today}</span>}
          </Link>
          <Link href="/approvals" className={`navrow${pathname === "/approvals" ? " active" : ""}`} title="Approvals">
            <IconCheck /><span className="nav-label">Approvals</span>
            {(counts.approvals ?? 0) > 0 && <span className="nav-count">{counts.approvals}</span>}
          </Link>
        </div>

        <div className="side-list">
          <div className="list-label">Recent chats</div>
          {chatErr && <p className="muted" role="alert" style={{ padding: "2px 11px", fontSize: 12.5 }}>{chatErr}</p>}
          {convs.length === 0 ? (
            <p className="muted" style={{ padding: "2px 11px", fontSize: 13 }}>No chats yet. Start one above.</p>
          ) : convs.map((c) => {
            const active = isChat && c.id === activeChat;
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
                      if (e.key === "Enter") { e.preventDefault(); void doRename(c.id); }
                      if (e.key === "Escape") { e.preventDefault(); setRenamingId(""); }
                    }}
                    aria-label="Rename chat"
                  />
                ) : (
                  <Link
                    href={`/chat?c=${c.id}`}
                    className="session"
                    title={c.title || "New conversation"}
                    onClick={() => { localStorage.setItem("flow_active_chat", c.id); setActiveChat(c.id); openChatEvent(c.id); setMobileOpen(false); }}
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
          })}
        </div>

        <div className="side-foot">
          <div className="user-menu-wrap" ref={userWrapRef}>
            <button className="user-pill" onClick={() => setUserMenuOpen((o) => !o)} title={tenantName || undefined} aria-haspopup="menu" aria-expanded={userMenuOpen}>
              <span className="avatar">{initials}</span>
              <span className="side-foot-text">
                <span className="user-name">{tenantName || "My company"}</span>
                {role && <span className="user-role">{role}</span>}
              </span>
            </button>
            {userMenuOpen && (
              <div className="pop-menu" role="menu">
                <Link className="pop-option" href="/me" onClick={() => setUserMenuOpen(false)}><IconUser /> My record</Link>
                <Link className="pop-option" href="/settings" onClick={() => setUserMenuOpen(false)}><IconGear /> Settings</Link>
                <div className="pop-sep" />
                {(["light", "dark", "system"] as ThemeMode[]).map((m) => (
                  <button key={m} className="pop-option" onClick={() => setMode(m)}>
                    {m === mode ? <IconCheck /> : <span className="pop-gap" />}
                    {m === "light" ? "Light theme" : m === "dark" ? "Dark theme" : "System theme"}
                  </button>
                ))}
                <div className="pop-sep" />
                <button className="pop-option" onClick={logout}><IconLogout /> Log out</button>
              </div>
            )}
          </div>
        </div>
      </aside>
      <div className="side-resize-handle" role="separator" aria-orientation="vertical" aria-label="Resize sidebar" onPointerDown={onResizeStart}
        onDoubleClick={() => { sideRef.current?.style.removeProperty("--side-w"); localStorage.removeItem("flow_side_w"); }} />

      <div className="main-col">
        <button className="icon-btn mobile-menu-btn" onClick={() => setMobileOpen(true)} title="Menu" aria-label="Menu"><IconMenu /></button>
        {isChat ? <main className="chat-main">{children}</main> : <main className="main"><div className="pane-inner">{children}</div></main>}
      </div>

      
      {chatMenuId && chatMenuPos && confirmDeleteId !== chatMenuId && (
        <div
          ref={chatMenuRef}
          className="pop-menu chat-item-menu"
          role="menu"
          aria-label="Chat options"
          style={{ left: chatMenuPos.x, top: chatMenuPos.y, position: "fixed" }}
        >
          <button className="pop-option" onClick={() => {
            const c = convs.find((x: any) => x.id === chatMenuId);
            setRenameText(c?.title || "");
            setRenamingId(chatMenuId);
            setChatMenuId("");
          }}><IconPencil /> Rename</button>
          <button className="pop-option danger" onClick={() => setConfirmDeleteId(chatMenuId)}><IconTrash /> Delete</button>
        </div>
      )}

      {confirmDeleteId && (() => {
        const c = convs.find((x: any) => x.id === confirmDeleteId);
        const title = c?.title || "New conversation";
        return (
          <div className="modal-overlay" onClick={() => { if (!deleting) setConfirmDeleteId(""); }}>
            <div className="modal-card" role="alertdialog" aria-modal="true" aria-labelledby="delete-chat-title" aria-describedby="delete-chat-desc" onClick={(e) => e.stopPropagation()}>
              <div className="modal-icon danger"><IconTrash width={20} height={20} /></div>
              <h2 id="delete-chat-title">Delete this chat?</h2>
              <p id="delete-chat-desc" className="modal-text">
                {`“${title}” and all its messages will be deleted. This cannot be undone.`}
              </p>
              <p className="muted modal-note">Drafts this chat made stay in Approvals until you decide on them there.</p>
              <div className="modal-actions">
                <button type="button" className="ghost" onClick={() => setConfirmDeleteId("")} disabled={deleting}>Cancel</button>
                <button type="button" className="danger" onClick={() => void doDelete(confirmDeleteId)} disabled={deleting}>{deleting ? "Deleting…" : "Delete chat"}</button>
              </div>
            </div>
          </div>
        );
      })()}

      {paletteOpen && (
        <SearchPalette
          convs={convs}
          onClose={() => setPaletteOpen(false)}
          onAsk={(q) => { setPaletteOpen(false); newChat(q); }}
          onOpenChat={(id) => { setPaletteOpen(false); localStorage.setItem("flow_active_chat", id); setActiveChat(id); router.push(`/chat?c=${id}`); openChatEvent(id); }}
          onNavigate={(href) => { setPaletteOpen(false); router.push(href); }}
        />
      )}
      {browseOpen && (
        <BrowseOverlay
          onClose={() => setBrowseOpen(false)}
          onNavigate={(href) => { setBrowseOpen(false); router.push(href); }}
        />
      )}
    </div>
  );
}

function SearchPalette({ convs, onClose, onAsk, onOpenChat, onNavigate }: {
  convs: any[];
  onClose: () => void;
  onAsk: (q: string) => void;
  onOpenChat: (id: string) => void;
  onNavigate: (href: string) => void;
}) {
  const [q, setQ] = useState("");
  const [sel, setSel] = useState(0);
  const inputRef = useRef<HTMLInputElement>(null);
  useEffect(() => { inputRef.current?.focus(); }, []);

  const query = q.trim().toLowerCase();
  const pages = query ? DESTS.filter((d) => d.label.toLowerCase().includes(query) || d.blurb.toLowerCase().includes(query)) : DESTS;
  const chats = query ? convs.filter((c) => String(c.title || "").toLowerCase().includes(query)).slice(0, 6) : convs.slice(0, 6);
  const total = pages.length + chats.length + (query ? 1 : 0);
  const preview = sel < pages.length ? pages[sel] : sel - pages.length < chats.length ? null : null;
  const previewChat = sel >= pages.length && sel - pages.length < chats.length ? chats[sel - pages.length] : null;

  function onKey(e: React.KeyboardEvent) {
    if (e.key === "ArrowDown") { e.preventDefault(); setSel((s) => Math.min(total - 1, s + 1)); }
    if (e.key === "ArrowUp") { e.preventDefault(); setSel((s) => Math.max(0, s - 1)); }
    if (e.key === "Enter") {
      e.preventDefault();
      if (sel < pages.length) onNavigate(pages[sel].href);
      else if (previewChat) onOpenChat(previewChat.id);
      else if (query) onAsk(q.trim());
    }
  }

  return (
    <div className="palette-overlay" onClick={onClose}>
      <div className="palette" role="dialog" aria-label="Search" onClick={(e) => e.stopPropagation()} onKeyDown={onKey}>
        <div className="palette-inputrow">
          <IconSearch />
          <input ref={inputRef} className="palette-input" value={q} onChange={(e) => { setQ(e.target.value); setSel(0); }} placeholder="Search pages and chats…" aria-label="Search" />
          <button className="icon-btn palette-x" onClick={onClose} aria-label="Close search"><IconX /></button>
        </div>
        <div className="palette-body">
          <div className="palette-results">
            {pages.length > 0 && <div className="palette-group">Pages</div>}
            {pages.map((d, i) => (
              <button key={d.href} className={`palette-row${sel === i ? " selected" : ""}`} onMouseEnter={() => setSel(i)} onClick={() => onNavigate(d.href)}>
                <span className="row-lead">{d.icon}</span>
                <span className="palette-title">{d.label}</span>
                <span className="palette-desc">{d.blurb}</span>
              </button>
            ))}
            {chats.length > 0 && <div className="palette-group">Recent chats</div>}
            {chats.map((c, i) => {
              const idx = pages.length + i;
              return (
                <button key={c.id} className={`palette-row${sel === idx ? " selected" : ""}`} onMouseEnter={() => setSel(idx)} onClick={() => onOpenChat(c.id)}>
                  <span className="palette-title">{c.title || "New conversation"}</span>
                  <span className="row-when">{fmtWhen(c.updated_at || c.created_at)}</span>
                </button>
              );
            })}
            {query && (
              <button className={`palette-row${sel === total - 1 ? " selected" : ""}`} onMouseEnter={() => setSel(total - 1)} onClick={() => onAsk(q.trim())}>
                <span className="row-lead"><IconChat /></span>
                <span className="palette-title">Ask the agent: “{q.trim()}”</span>
              </button>
            )}
            {total === 0 && <div className="palette-empty">No results. Press Enter to ask the agent.</div>}
          </div>
          <div className="palette-preview">
            {preview ? (
              <>
                <div className="preview-lead">{preview.icon}</div>
                <p style={{ fontSize: 15, fontWeight: 600, margin: "10px 0 4px" }}>{preview.label}</p>
                <p className="muted" style={{ margin: 0 }}>{preview.blurb}</p>
              </>
            ) : previewChat ? (
              <>
                <p style={{ fontSize: 15, fontWeight: 600, margin: "0 0 4px" }}>{previewChat.title || "New conversation"}</p>
                <p className="muted" style={{ margin: 0 }}>Chat · {fmtWhen(previewChat.updated_at || previewChat.created_at)}</p>
              </>
            ) : query ? (
              <p className="muted" style={{ margin: 0 }}>Start a chat with this question. The agent drafts first; you approve.</p>
            ) : (
              <p className="muted" style={{ margin: 0 }}>Type to search. Or press Enter on your words to ask the agent.</p>
            )}
          </div>
        </div>
        <div className="palette-foot">
          <span><span className="kbd">↑↓</span> move</span>
          <span><span className="kbd">↵</span> open</span>
          <span><span className="kbd">esc</span> close</span>
        </div>
      </div>
    </div>
  );
}

function IconChat(p: React.SVGProps<SVGSVGElement>) {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden {...p}>
      <path d="M21 11.5a8.38 8.38 0 0 1-8.5 8.5c-1.5 0-3-.4-4.2-1.1L3 20l1.1-5.3A8.5 8.5 0 1 1 21 11.5Z" />
    </svg>
  );
}

function BrowseOverlay({ onClose, onNavigate }: { onClose: () => void; onNavigate: (href: string) => void }) {
  const [q, setQ] = useState("");
  const [sel, setSel] = useState(0);
  const inputRef = useRef<HTMLInputElement>(null);
  useEffect(() => { inputRef.current?.focus(); }, []);
  const query = q.trim().toLowerCase();
  const items = query ? DESTS.filter((d) => d.label.toLowerCase().includes(query) || d.blurb.toLowerCase().includes(query)) : DESTS;
  const cols = 2;
  function onKey(e: React.KeyboardEvent) {
    if (e.key === "ArrowRight") { e.preventDefault(); setSel((s) => Math.min(items.length - 1, s + 1)); }
    if (e.key === "ArrowLeft") { e.preventDefault(); setSel((s) => Math.max(0, s - 1)); }
    if (e.key === "ArrowDown") { e.preventDefault(); setSel((s) => Math.min(items.length - 1, s + cols)); }
    if (e.key === "ArrowUp") { e.preventDefault(); setSel((s) => Math.max(0, s - cols)); }
    if (e.key === "Enter") { e.preventDefault(); if (items[sel]) onNavigate(items[sel].href); }
  }
  return (
    <div className="palette-overlay" onClick={onClose}>
      <div className="browse-palette" role="dialog" aria-label="Browse all screens" onClick={(e) => e.stopPropagation()} onKeyDown={onKey}>
        <div className="palette-inputrow">
          <IconGrid />
          <input ref={inputRef} className="palette-input" value={q} onChange={(e) => { setQ(e.target.value); setSel(0); }} placeholder="Browse screens…" aria-label="Browse screens" />
          <button className="icon-btn" onClick={onClose} aria-label="Close browse"><IconX /></button>
        </div>
        <div className="browse-grid" role="listbox" aria-label="Screens">
          {items.map((d, i) => (
            <button key={d.href} className={`browse-tile${sel === i ? " selected" : ""}`} onMouseEnter={() => setSel(i)} onClick={() => onNavigate(d.href)}>
              <span className="browse-icon">{d.icon}</span>
              <span className="browse-name">{d.label}</span>
              <span className="browse-blurb">{d.blurb}</span>
            </button>
          ))}
          {items.length === 0 && <div className="browse-empty">No screen matches. Try fewer words.</div>}
        </div>
        <div className="palette-foot">
          <span><span className="kbd">←→↑↓</span> move</span>
          <span><span className="kbd">↵</span> open</span>
          <span><span className="kbd">esc</span> close</span>
        </div>
      </div>
    </div>
  );
}
