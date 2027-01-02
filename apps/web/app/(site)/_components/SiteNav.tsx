"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import {
  IconBot,
  IconBooks,
  IconPay,
  IconUsers,
  IconShield,
  IconGrid,
  IconChevron,
  IconX,
  IconMenu,
  IconList,
} from "../../../lib/icons";

const productLinks = [
  {
    href: "/product/agents",
    label: "Xeem agents",
    blurb: "Draft the work. Bring it to you for a call.",
    icon: <IconBot width={18} height={18} />,
  },
  {
    href: "/product/finance",
    label: "Accounting & finance",
    blurb: "Bills, invoices, ledger, close, and reports.",
    icon: <IconBooks width={18} height={18} />,
  },
  {
    href: "/product/payroll",
    label: "Payroll",
    blurb: "Country rules as data. Every run proven.",
    icon: <IconPay width={18} height={18} />,
  },
  {
    href: "/product/people",
    label: "People & HR",
    blurb: "One record for every person and every change.",
    icon: <IconUsers width={18} height={18} />,
  },
];

const companyLinks = [
  { href: "/about", label: "About Xeem", blurb: "Why we build a different kind of ERP." },
  { href: "/contact", label: "Contact", blurb: "Talk to us about your organisation." },
];

export default function SiteNav() {
  const pathname = usePathname() ?? "/";
  const [scrolled, setScrolled] = useState(false);
  const [open, setOpen] = useState<"product" | "company" | null>(null);
  const [mobile, setMobile] = useState(false);
  const headerRef = useRef<HTMLElement>(null);

  useEffect(() => {
    const onScroll = () => setScrolled(window.scrollY > 12);
    onScroll();
    window.addEventListener("scroll", onScroll, { passive: true });
    return () => window.removeEventListener("scroll", onScroll);
  }, []);

  useEffect(() => {
    setOpen(null);
    setMobile(false);
  }, [pathname]);

  useEffect(() => {
    document.body.style.overflow = mobile ? "hidden" : "";
    return () => {
      document.body.style.overflow = "";
    };
  }, [mobile]);

  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      if (e.key === "Escape") {
        setOpen(null);
        setMobile(false);
      }
    }
    function onDown(e: PointerEvent) {
      if (headerRef.current && !headerRef.current.contains(e.target as Node)) setOpen(null);
    }
    document.addEventListener("keydown", onKey);
    document.addEventListener("pointerdown", onDown);
    return () => {
      document.removeEventListener("keydown", onKey);
      document.removeEventListener("pointerdown", onDown);
    };
  }, []);

  const isActive = (href: string) =>
    href !== "/" && (pathname === href || pathname.startsWith(href + "/"));

  return (
    <header ref={headerRef} className={`s-header${scrolled ? " is-scrolled" : ""}`}>
      <div className="s-header-inner">
        <Link href="/" className="s-logo" aria-label="Xeem home" onClick={() => setOpen(null)}>
          <span className="s-logo-mark" aria-hidden>
            <svg viewBox="0 0 32 32" width="28" height="28">
              <rect width="32" height="32" rx="9" fill="currentColor" />
              <path
                d="M11 22V10h11M11 16h8"
                stroke="#fff"
                strokeWidth="2.6"
                strokeLinecap="round"
              />
            </svg>
          </span>
          <span className="s-logo-word">Xeem</span>
        </Link>

        <nav className="s-nav" aria-label="Main">
          <div className="s-nav-drop">
            <button
              type="button"
              className={`s-nav-link${isActive("/product") ? " is-on" : ""}${open === "product" ? " is-open" : ""}`}
              aria-expanded={open === "product"}
              aria-haspopup="true"
              onClick={() => setOpen(open === "product" ? null : "product")}
            >
              Product <IconChevron width={13} height={13} />
            </button>
            {open === "product" && (
              <div className="s-mega s-glass" role="menu">
                <div className="s-mega-grid">
                  <div className="s-mega-col">
                    <span className="s-mega-label">Modules</span>
                    <Link href="/product" className="s-mega-link s-mega-overview" role="menuitem">
                      <span className="s-mega-icon">
                        <IconGrid width={18} height={18} />
                      </span>
                      <span>
                        <b>Product overview</b>
                        <small>One workspace for the whole organisation.</small>
                      </span>
                    </Link>
                    {productLinks.map((l) => (
                      <Link key={l.href} href={l.href} className="s-mega-link" role="menuitem">
                        <span className="s-mega-icon">{l.icon}</span>
                        <span>
                          <b>{l.label}</b>
                          <small>{l.blurb}</small>
                        </span>
                      </Link>
                    ))}
                  </div>
                  <div className="s-mega-col s-mega-side">
                    <span className="s-mega-label">Platform</span>
                    <Link href="/security" className="s-mega-link" role="menuitem">
                      <span className="s-mega-icon">
                        <IconShield width={18} height={18} />
                      </span>
                      <span>
                        <b>Security &amp; control</b>
                        <small>Guardrails, permissions, and the audit trail.</small>
                      </span>
                    </Link>
                    <Link href="/solutions" className="s-mega-link" role="menuitem">
                      <span className="s-mega-icon">
                        <IconList width={18} height={18} />
                      </span>
                      <span>
                        <b>Who it is for</b>
                        <small>Companies, NGOs, schools, and groups.</small>
                      </span>
                    </Link>
                    <div className="s-mega-note">
                      <span className="s-mega-note-kicker">The rule</span>
                      <p>Agents draft the work. People approve it. Every action is recorded.</p>
                      <Link href="/signup" className="s-mega-note-link">
                        Start free <span aria-hidden>→</span>
                      </Link>
                    </div>
                  </div>
                </div>
              </div>
            )}
          </div>
          <Link href="/solutions" className={`s-nav-link${isActive("/solutions") ? " is-on" : ""}`}>
            Solutions
          </Link>
          <Link href="/pricing" className={`s-nav-link${isActive("/pricing") ? " is-on" : ""}`}>
            Pricing
          </Link>
          <Link href="/security" className={`s-nav-link${isActive("/security") ? " is-on" : ""}`}>
            Security
          </Link>
          <div className="s-nav-drop">
            <button
              type="button"
              className={`s-nav-link${open === "company" ? " is-open" : ""}`}
              aria-expanded={open === "company"}
              aria-haspopup="true"
              onClick={() => setOpen(open === "company" ? null : "company")}
            >
              Company <IconChevron width={13} height={13} />
            </button>
            {open === "company" && (
              <div className="s-mega s-mega-sm s-glass" role="menu">
                {companyLinks.map((l) => (
                  <Link key={l.href} href={l.href} className="s-mega-link" role="menuitem">
                    <span>
                      <b>{l.label}</b>
                      <small>{l.blurb}</small>
                    </span>
                  </Link>
                ))}
              </div>
            )}
          </div>
        </nav>

        <div className="s-header-actions">
          <Link href="/login" className="s-signin">
            Sign in
          </Link>
          <Link href="/signup" className="s-btn s-btn-ink s-btn-sm">
            Start free <span aria-hidden>→</span>
          </Link>
        </div>

        <button
          type="button"
          className="s-burger"
          aria-label={mobile ? "Close menu" : "Open menu"}
          aria-expanded={mobile}
          onClick={() => setMobile(!mobile)}
        >
          {mobile ? <IconX width={20} height={20} /> : <IconMenu width={20} height={20} />}
        </button>
      </div>

      {mobile && (
        <div className="s-drawer" role="dialog" aria-modal="true" aria-label="Site menu">
          <div className="s-drawer-scroll">
            <span className="s-drawer-label">Product</span>
            <Link href="/product" className="s-drawer-link">
              Product overview
            </Link>
            {productLinks.map((l) => (
              <Link key={l.href} href={l.href} className="s-drawer-link">
                {l.label}
              </Link>
            ))}
            <span className="s-drawer-label">Explore</span>
            <Link href="/solutions" className="s-drawer-link">
              Solutions
            </Link>
            <Link href="/pricing" className="s-drawer-link">
              Pricing
            </Link>
            <Link href="/security" className="s-drawer-link">
              Security
            </Link>
            <Link href="/about" className="s-drawer-link">
              About Xeem
            </Link>
            <Link href="/contact" className="s-drawer-link">
              Contact
            </Link>
            <div className="s-drawer-cta">
              <Link href="/signup" className="s-btn s-btn-ink">
                Start free <span aria-hidden>→</span>
              </Link>
              <Link href="/login" className="s-btn s-btn-ghost">
                Sign in
              </Link>
            </div>
          </div>
        </div>
      )}
    </header>
  );
}
