import type { Metadata } from "next";
import Link from "next/link";
import Reveal from "../_components/Reveal";
import { CtaBand, Faq, PageHero, SectionHead, Check } from "../_components/ui";
import {
  IconBot,
  IconBooks,
  IconPay,
  IconUsers,
  IconShield,
  IconList,
  IconScale,
  IconKey,
  IconSpark,
  IconClock,
  IconGrid,
  IconPaperclip,
  IconSearch,
  IconChart,
  IconSliders,
} from "../../../lib/icons";

export const metadata: Metadata = {
  title: "Product overview — One workspace for people, pay, and books",
  description:
    "See how Xeem brings agents, accounting, payroll, and people into one system with one record and real controls.",
};

const pillars = [
  {
    href: "/product/agents",
    kicker: "Xeem agents",
    title: "Work arrives ready to decide.",
    text: "Agents read the record, use the same tools as your team, and draft the result. You review it in a clear brief and a full side panel. Approve, reject, or ask for a change.",
    icon: <IconBot width={21} height={21} />,
    tone: "indigo",
    points: [
      "Ask and Auto access levels",
      "Approval cards, never surprises",
      "Every step and source kept",
    ],
  },
  {
    href: "/product/finance",
    kicker: "Accounting & finance",
    title: "Books that stay current.",
    text: "From supplier bill to trial balance. Bills, invoices, payments, journals, periods, close, and reports live in one ledger, with multi-entity and multi-currency built in.",
    icon: <IconBooks width={21} height={21} />,
    tone: "mint",
    points: [
      "Bills, invoices, expenses, budgets",
      "Journals, period locks, reconciliations",
      "P&L, balance sheet, cash flow, VAT",
    ],
  },
  {
    href: "/product/payroll",
    kicker: "Payroll",
    title: "Pay runs you can prove.",
    text: "Run regular, off-cycle, bonus, and retro payroll. Country rules are dated data with sources and test cases. Payslips, remittance, anomalies, and calendars are connected.",
    icon: <IconPay width={21} height={21} />,
    tone: "peach",
    points: [
      "Six country packs live",
      "Statutory lines from data",
      "Payslips, payment files, remittance",
    ],
  },
  {
    href: "/product/people",
    kicker: "People & HR",
    title: "One person. One record.",
    text: "Hiring, onboarding, time, leave, reviews, pay, and documents use the same person record. No second database. No re-keying. History kept, never overwritten.",
    icon: <IconUsers width={21} height={21} />,
    tone: "lilac",
    points: [
      "Hiring to hire-from-offer",
      "Shifts, clock, timesheets, leave",
      "Goals, reviews, surveys, learning",
    ],
  },
];

const shared = [
  {
    icon: <IconUsers width={19} height={19} />,
    t: "People truth",
    d: "One employee record across HR, payroll, and books. Dated employment history keeps every change.",
  },
  {
    icon: <IconScale width={19} height={19} />,
    t: "Money you can trust",
    d: "Integer cents, never floating point. Debits equal credits. Periods lock. History is never overwritten.",
  },
  {
    icon: <IconClock width={19} height={19} />,
    t: "Time that takes effect",
    d: "Rules, rates, calendars, and pay terms carry dates. A mid-year change picks the right version.",
  },
  {
    icon: <IconPaperclip width={19} height={19} />,
    t: "Documents in place",
    d: "Contracts, receipts, statements, payslips, and supporting files attach to the record they belong to.",
  },
  {
    icon: <IconKey width={19} height={19} />,
    t: "Permissions and audit",
    d: "Roles, grants, approval limits, and read logs. Every change records who, when, before, and after.",
  },
  {
    icon: <IconList width={19} height={19} />,
    t: "One searchable record",
    d: "Find a person, invoice, bill, pay run, or journal from one place. Then open the source.",
  },
];

const platform = [
  {
    icon: <IconGrid width={18} height={18} />,
    t: "Organisation tree",
    d: "Group, company, division, department, team, and position. One person can belong to the right cost centre and project.",
  },
  {
    icon: <IconSliders width={18} height={18} />,
    t: "Rules engine",
    d: "Expressions are evaluated in a small, bounded, sandboxed language. Rules are versioned, dated, scoped, and tested.",
  },
  {
    icon: <IconShield width={18} height={18} />,
    t: "Maker-checker",
    d: "The person who submits cannot decide. Built into pay runs, bills, offers, custom records, and shift requests.",
  },
  {
    icon: <IconKey width={18} height={18} />,
    t: "Identity and access",
    d: "Email and password, MFA with an authenticator app, single sign-on through OIDC, roles, and module permissions.",
  },
  {
    icon: <IconList width={18} height={18} />,
    t: "Audit trail",
    d: "Actor, time, before, and after. Approval and audit rows are written in the same transaction as the change.",
  },
  {
    icon: <IconSpark width={18} height={18} />,
    t: "Custom records",
    d: "Add fields and objects that fit your organisation. Each can carry its own ordered approval chain.",
  },
  {
    icon: <IconPaperclip width={18} height={18} />,
    t: "Imports and exports",
    d: "Bring in staff, contacts, accounts, and opening balances with CSV import and a mapping step. Export the records you need.",
  },
  {
    icon: <IconSearch width={18} height={18} />,
    t: "API keys and webhooks",
    d: "Scoped machine keys and webhook deliveries let other systems work with Xeem without a hidden back door.",
  },
];

const fit = [
  {
    n: "01",
    t: "Configure",
    d: "Add a field. Edit a chart of accounts. Set an approval limit. Change a payslip template. No code, no ticket.",
  },
  {
    n: "02",
    t: "Compose",
    d: "Describe the rule in words. The agent writes it, runs the tests, and sends it for your approval. You see exactly what changes.",
  },
  {
    n: "03",
    t: "Extend",
    d: "When the need is truly custom, use scoped API keys, webhooks, or custom records. The core stays stable.",
  },
];

export default function ProductOverviewPage() {
  return (
    <>
      <PageHero
        eyebrow="Product overview"
        title={
          <>
            One workspace.
            <br />
            Every part of the work.
          </>
        }
        lede="Xeem is an agentic ERP for people, payroll, and accounting. One company tree. One person record. One ledger. One audit trail. Agents do the practical work; your team makes the decisions."
      >
        <Link href="/signup" className="s-btn s-btn-ink s-btn-lg">
          Start free <span aria-hidden>→</span>
        </Link>
        <Link href="/contact" className="s-btn s-btn-ghost s-btn-lg">
          Talk to us
        </Link>
      </PageHero>

      <section className="s-wrap s-overview-strip">
        {[
          { b: "4", s: "connected modules — agents, finance, payroll, people" },
          { b: "6", s: "country packs live, as editable data" },
          { b: "0", s: "ways for the agent to approve, post, or pay money" },
          { b: "1", s: "record from the first hire to the final statement" },
        ].map((x) => (
          <div key={x.b + x.s} className="s-overview-stat">
            <b>{x.b}</b>
            <span>{x.s}</span>
          </div>
        ))}
      </section>

      <section className="s-section">
        <div className="s-wrap">
          <Reveal>
            <SectionHead
              eyebrow="The modules"
              title={<>Four pillars. One record.</>}
              text="Each module is deep on its own. Together they remove the handoffs that make work slow and numbers hard to trust."
            />
          </Reveal>
          <div className="s-pillar-grid">
            {pillars.map((p, i) => (
              <Reveal key={p.href} delay={i * 60}>
                <Link href={p.href} className={`s-pillar s-tone-${p.tone}`}>
                  <div className="s-pillar-top">
                    <span className="s-icon-badge">{p.icon}</span>
                    <span className="s-module-kicker">{p.kicker}</span>
                    <span className="s-arrow-circle" aria-hidden>
                      →
                    </span>
                  </div>
                  <h3>{p.title}</h3>
                  <p>{p.text}</p>
                  <ul className="s-check-list is-compact">
                    {p.points.map((pt) => (
                      <Check key={pt}>{pt}</Check>
                    ))}
                  </ul>
                </Link>
              </Reveal>
            ))}
          </div>
        </div>
      </section>

      <section className="s-section s-soft">
        <div className="s-wrap">
          <Reveal>
            <SectionHead
              eyebrow="The shared core"
              title={<>Every module stands on the same ground.</>}
              text="Most systems join modules with exports and hope. Xeem gives every module the same core objects and rules."
            />
          </Reveal>
          <div className="s-core-grid">
            {shared.map((c, i) => (
              <Reveal key={c.t} delay={i * 45}>
                <div className="s-core-item">
                  <span className="s-icon-badge">{c.icon}</span>
                  <h3>{c.t}</h3>
                  <p>{c.d}</p>
                </div>
              </Reveal>
            ))}
          </div>
        </div>
      </section>

      <section className="s-section">
        <div className="s-wrap s-split">
          <Reveal className="s-split-copy">
            <SectionHead
              eyebrow="The platform"
              title={<>Built for flexibility without losing control.</>}
              text="Xeem separates what is the same for every organisation from what is different. People, money, time, documents, permissions, and events are fixed and strong. Fields, rules, workflows, templates, accounts, and limits are data."
            />
            <ul className="s-check-list">
              <Check>
                <b>No country names in the math.</b> Country variation is a pack of rules, accounts,
                templates, and tests.
              </Check>
              <Check>
                <b>No hidden back door.</b> The agent uses the same tools and permissions as a
                person.
              </Check>
              <Check>
                <b>No silent changes.</b> Every write is recorded. Sensitive reads are logged too.
              </Check>
            </ul>
            <Link href="/product/agents" className="s-text-link">
              See how the agents stay in bounds <span aria-hidden>→</span>
            </Link>
          </Reveal>
          <Reveal delay={90} className="s-split-art">
            <div className="s-platform-board s-glass">
              <div className="s-board-head">
                <span className="s-rule-tag">Platform layers</span>
                <span className="s-rule-status">One core</span>
              </div>
              {[
                ["Agent", "Chat, plan, tools, and approvals"],
                ["Organisation", "Group › company › division › department › team"],
                ["Scope", "Rules, accounts, books, and runs belong to a company"],
                ["Statutory", "Ordered lines, computed by tested expressions"],
                ["Pack", "A country is data: accounts, taxes, lines, files"],
              ].map(([k, v], i) => (
                <div key={k} className="s-board-row" style={{ marginLeft: `${i * 10}px` }}>
                  <b>{k}</b>
                  <span>{v}</span>
                </div>
              ))}
              <div className="s-board-foot">
                Each layer only reads the layer below it. No layer names a country.
              </div>
            </div>
          </Reveal>
        </div>
      </section>

      <section className="s-section s-soft">
        <div className="s-wrap">
          <Reveal>
            <SectionHead
              eyebrow="The platform surface"
              title={<>Everything around the work.</>}
              text="The features that make Xeem a system of record your team and your auditors can rely on."
            />
          </Reveal>
          <div className="s-platform-grid">
            {platform.map((p, i) => (
              <Reveal key={p.t} delay={i * 35}>
                <div className="s-platform-item">
                  <span className="s-icon-badge">{p.icon}</span>
                  <div>
                    <h3>{p.t}</h3>
                    <p>{p.d}</p>
                  </div>
                </div>
              </Reveal>
            ))}
          </div>
        </div>
      </section>

      <section className="s-section">
        <div className="s-wrap">
          <Reveal>
            <SectionHead
              eyebrow="No hard ceiling"
              title={
                <>
                  No two organisations run the same way.
                  <br />
                  Xeem does not ask them to.
                </>
              }
              text="A need should never require a change to the core. There are three ways to meet it, in order."
            />
          </Reveal>
          <div className="s-three">
            {fit.map((f, i) => (
              <Reveal key={f.n} delay={i * 70}>
                <div className="s-card s-value">
                  <span className="s-value-k">{f.n}</span>
                  <h3>{f.t}</h3>
                  <p>{f.d}</p>
                </div>
              </Reveal>
            ))}
          </div>
          <div className="s-flex-note">
            <span className="s-icon-badge">
              <IconChart width={19} height={19} />
            </span>
            <p>
              <b>Start with what fits today.</b> Add a company, a country, a rule, or a field when
              the organisation needs it. The record grows with you.
            </p>
            <Link href="/solutions" className="s-btn s-btn-ghost">
              Find your fit
            </Link>
          </div>
        </div>
      </section>

      <Faq
        title={<>Questions about the product.</>}
        items={[
          {
            q: "Do I have to use all four modules?",
            a: (
              <p>
                No. Start with what you need. Many teams begin with people and payroll, or books and
                bills, then add the rest. The shared core means the next module already knows your
                people and accounts.
              </p>
            ),
          },
          {
            q: "Can Xeem serve a group with several companies?",
            a: (
              <p>
                Yes. The organisation tree supports a group with multiple legal entities, each with
                its own country, currency, chart of accounts, and rules. One login can run them all,
                and a consolidated trial balance is available.
              </p>
            ),
          },
          {
            q: "Does Xeem replace my bank or my payroll provider?",
            a: (
              <p>
                Xeem is the system where the work is prepared, checked, approved, and recorded. It
                does not move money from your bank. Payroll is calculated and recorded in Xeem;
                payment files and remittance reports help you pay from your own bank.
              </p>
            ),
          },
          {
            q: "Can I bring my existing data in?",
            a: (
              <p>
                Yes. CSV import covers employees, contacts, chart of accounts, and opening balances
                with a mapping step and a reject list. Bills, bank statements, and supporting
                documents can be added too.
              </p>
            ),
          },
          {
            q: "Is Xeem a good fit for an NGO or a school?",
            a: (
              <p>
                Yes. Xeem is built for any organisation, not only companies: NGOs, schools,
                charities, partnerships, and groups. You choose your entities, accounts, approval
                limits, and rules.
              </p>
            ),
          },
        ]}
      />
      <CtaBand
        title={<>See the whole platform with your own data.</>}
        text="Create a workspace now. Set up your organisation, invite your team, and start with the module that hurts most today."
      />
    </>
  );
}
