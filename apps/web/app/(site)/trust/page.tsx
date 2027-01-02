import type { Metadata } from "next";
import Link from "next/link";

export const metadata: Metadata = {
  title: "Trust center — Xeem",
  description:
    "How Xeem protects customer data, who processes it, and which security documents and reports are available.",
};

const facts = [
  {
    title: "Hosting and data region",
    body: "The API, web app and agent run on Google Cloud Run in the EU (europe-west1). The Postgres database is Neon in the EU. Backups follow the same region.",
  },
  {
    title: "Tenant isolation",
    body: "Every company has its own tenant ID. Postgres row-level security is forced on tenant tables. The API sets the tenant for each request, and tests probe every route against a second company.",
  },
  {
    title: "People and agents",
    body: "Agents use the same permissions as the person who asks. They cannot approve, post or pay money. High-risk actions need a person. A safety judge reviews Auto mode, and every run has a trace.",
  },
  {
    title: "Identity",
    body: "Passwords use secure hashing. Privileged roles need MFA in production. OIDC and SAML 2.0 single sign-on are available per company. SCIM 2.0 provisions users and groups.",
  },
  {
    title: "Audit trail",
    body: "Audit rows are written in the same transaction as the change. They record who, when, what, and the before and after values. Owners can export the log as CSV with step-up MFA.",
  },
  {
    title: "Exports and deletion",
    body: "Owners can export company data as JSON at any time. A company owner can close a company, restore it within 30 days, or ask for a full purge. A second owner must approve a purge.",
  },
];

const documents = [
  { label: "Security overview", href: "/security" },
  { label: "Subprocessors", href: "/subprocessors" },
  { label: "Privacy policy", href: "/privacy" },
  { label: "Terms of service", href: "/terms" },
  { label: "Data processing addendum", href: "/contact" },
  { label: "API and webhook docs", href: "/developers" },
];

export default function TrustPage() {
  return (
    <div className="s-legal">
      <div className="s-wrap">
        <div className="s-legal-head">
          <span className="s-eyebrow">
            <i aria-hidden />
            Trust
          </span>
          <h1 className="s-legal-title">Trust center</h1>
          <p className="s-lede">
            What Xeem does to keep your data safe, where it runs, and which documents are available.
            Ask for the full security package at any time.
          </p>
          <span className="s-legal-date">Last updated: 31 December 2026</span>
        </div>
        <div className="s-legal-layout">
          <aside className="s-legal-toc" aria-label="On this page">
            <span>On this page</span>
            <a href="#facts">Controls</a>
            <a href="#documents">Documents</a>
            <a href="#reports">Reports</a>
            <a href="#contact">Contact</a>
          </aside>
          <article className="s-legal-body">
            <section id="facts">
              <h2>Controls</h2>
              {facts.map((f) => (
                <div key={f.title}>
                  <h3>{f.title}</h3>
                  <p>{f.body}</p>
                </div>
              ))}
            </section>
            <section id="documents">
              <h2>Documents</h2>
              <ul>
                {documents.map((d) => (
                  <li key={d.label}>
                    <Link href={d.href}>{d.label}</Link>
                  </li>
                ))}
              </ul>
            </section>
            <section id="reports">
              <h2>Reports</h2>
              <p>
                A SOC 2 report and an independent penetration test report are not available yet.
                They are on the launch checklist and will be posted here when complete. This page
                does not claim a certification we do not hold.
              </p>
              <p>
                The current security posture, threat model and control matrix are kept in the
                repository under <code>docs/compliance</code>.
              </p>
            </section>
            <section id="contact">
              <h2>Contact</h2>
              <p>
                For security questions, data processing terms or data subject requests, use the{" "}
                <Link href="/contact">contact form</Link>. We reply within two business days.
              </p>
            </section>
          </article>
        </div>
      </div>
    </div>
  );
}
