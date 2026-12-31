import Link from "next/link";
import type { ReactNode } from "react";

export function Eyebrow({ children, light = false }: { children: ReactNode; light?: boolean }) {
  return (
    <span className={`s-eyebrow${light ? " is-light" : ""}`}>
      <i aria-hidden />
      {children}
    </span>
  );
}

export function SectionHead({
  eyebrow,
  title,
  text,
  light = false,
  narrow = false,
}: {
  eyebrow?: string;
  title: ReactNode;
  text?: ReactNode;
  light?: boolean;
  narrow?: boolean;
}) {
  return (
    <div className={`s-head${narrow ? " is-narrow" : ""}${light ? " is-light" : ""}`}>
      {eyebrow && <Eyebrow light={light}>{eyebrow}</Eyebrow>}
      <h2 className="s-h2">{title}</h2>
      {text && <p className="s-lede">{text}</p>}
    </div>
  );
}

export function CtaBand({
  title = <>Ready when you are.</>,
  text = "Create a workspace in a few minutes. Bring your people, pay, and books into one place. Keep every decision with a person.",
  primaryLabel = "Start free",
  primaryHref = "/signup",
  secondaryLabel = "Talk to us",
  secondaryHref = "/contact",
}: {
  title?: ReactNode;
  text?: string;
  primaryLabel?: string;
  primaryHref?: string;
  secondaryLabel?: string;
  secondaryHref?: string;
}) {
  return (
    <section className="s-section s-cta-section">
      <div className="s-wrap">
        <div className="s-cta">
          <div className="s-cta-glow" aria-hidden />
          <div className="s-cta-inner">
            <Eyebrow light>Get started</Eyebrow>
            <h2 className="s-h2">{title}</h2>
            <p>{text}</p>
            <div className="s-cta-actions">
              <Link href={primaryHref} className="s-btn s-btn-light">
                {primaryLabel} <span aria-hidden>→</span>
              </Link>
              <Link href={secondaryHref} className="s-btn s-btn-outline-light">
                {secondaryLabel}
              </Link>
            </div>
            <div className="s-cta-points">
              <span>No card needed to set up</span>
              <span>Your workspace, your data</span>
              <span>You approve every change</span>
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}

export type FaqItem = { q: string; a: ReactNode };

export function Faq({
  items,
  title = "Questions, answered.",
}: {
  items: FaqItem[];
  title?: ReactNode;
}) {
  return (
    <section className="s-section s-faq-section">
      <div className="s-wrap">
        <div className="s-faq-layout">
          <div className="s-faq-intro">
            <Eyebrow>FAQ</Eyebrow>
            <h2 className="s-h2">{title}</h2>
            <p className="s-lede">
              Still unsure about something? <Link href="/contact">Ask us directly.</Link>
            </p>
          </div>
          <div className="s-faq-list">
            {items.map((f, i) => (
              <details className="s-faq-item" key={i} open={i === 0}>
                <summary>
                  <span>{f.q}</span>
                  <span className="s-faq-plus" aria-hidden />
                </summary>
                <div className="s-faq-a">{f.a}</div>
              </details>
            ))}
          </div>
        </div>
      </div>
    </section>
  );
}

export function Check({ children }: { children: ReactNode }) {
  return (
    <li className="s-check">
      <svg
        width="17"
        height="17"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="2.2"
        strokeLinecap="round"
        strokeLinejoin="round"
        aria-hidden
      >
        <path d="M4 12.5 9.5 18 20 6.5" />
      </svg>
      <span>{children}</span>
    </li>
  );
}

export function PageHero({
  eyebrow,
  title,
  lede,
  children,
  aside,
}: {
  eyebrow: string;
  title: ReactNode;
  lede: ReactNode;
  children?: ReactNode;
  aside?: ReactNode;
}) {
  return (
    <section className="s-page-hero">
      <div className="s-hero-orb s-hero-orb-a" aria-hidden />
      <div className="s-hero-orb s-hero-orb-b" aria-hidden />
      <div className={`s-wrap s-page-hero-grid${aside ? "" : " is-single"}`}>
        <div className="s-page-hero-copy">
          <Eyebrow>{eyebrow}</Eyebrow>
          <h1 className="s-h1">{title}</h1>
          <p className="s-lede">{lede}</p>
          {children && <div className="s-hero-actions">{children}</div>}
        </div>
        {aside && <div className="s-page-hero-aside">{aside}</div>}
      </div>
    </section>
  );
}
