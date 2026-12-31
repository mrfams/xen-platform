import type { Metadata } from "next";
import Link from "next/link";
import Reveal from "../_components/Reveal";
import { CtaBand, Faq, PageHero, SectionHead, Check } from "../_components/ui";
import { IconCheck, IconX, IconSpark, IconShield, IconGrid, IconUsers } from "../../../lib/icons";

export const metadata: Metadata = {
  title: "Pricing — Straight answers, no surprise invoice",
  description:
    "Flow pricing is scoped to your organisation: modules, companies, people, and support. Create a workspace free and agree a plan before billing starts.",
};

const plans = [
  {
    id: "core",
    name: "Flow Core",
    tag: "For one organisation",
    price: "Free to set up",
    priceNote: "We agree your plan before billing starts.",
    text: "Everything a single company or organisation needs to bring people, payroll, and books into one workspace.",
    cta: "Start free",
    href: "/signup",
    highlight: false,
    points: [
      "People records, hiring, time, leave, and reviews",
      "Payroll runs with country packs and payslips",
      "Bills, invoices, ledger, close, and reports",
      "Flow agents in Ask and Auto modes",
      "One Waiting inbox, records, and audit log",
      "MFA, roles, and module permissions",
      "One company, one country, one currency",
    ],
  },
  {
    id: "scale",
    name: "Flow Scale",
    tag: "For growing groups",
    price: "Scoped to your group",
    priceNote: "A clear quote for companies, modules, and people.",
    text: "For organisations with more than one company, more approvals, and systems that need to talk to each other.",
    cta: "Talk to us",
    href: "/contact?topic=sales",
    highlight: true,
    points: [
      "Everything in Core, for multiple companies",
      "Company-scoped country packs and rules",
      "Consolidated trial balance and group reporting",
      "Scoped API keys and webhook deliveries",
      "Maker-checker and custom records with approval chains",
      "Guided setup for your entities and chart",
      "Priority support during business hours",
    ],
  },
  {
    id: "enterprise",
    name: "Flow Enterprise",
    tag: "For complex organisations",
    price: "Custom agreement",
    priceNote: "Terms, rollout, and reviews shaped with you.",
    text: "For groups with several countries, deeper security review, and a rollout that needs a named partner beside your team.",
    cta: "Contact us",
    href: "/contact?topic=sales",
    highlight: false,
    points: [
      "Everything in Scale, with custom terms",
      "New country pack scoping and rollout",
      "Security review support and agreements",
      "Guided migration and data import help",
      "Named success contact and response targets",
      "SSO through OIDC and account controls",
      "Annual billing and procurement support",
    ],
  },
];

const rows: { group: string; items: [string, string, string, string][] }[] = [
  {
    group: "People, pay, and books",
    items: [
      ["People records and dated employment history", "yes", "yes", "yes"],
      ["Hiring, offers, onboarding, and performance", "yes", "yes", "yes"],
      ["Shifts, clock, timesheets, and leave", "yes", "yes", "yes"],
      ["Payroll runs, country packs, payslips, and remittance", "yes", "yes", "yes"],
      ["Bills, invoices, payments, ledger, close, and reports", "yes", "yes", "yes"],
      ["Buying, stock, budgets, and fixed assets", "yes", "yes", "yes"],
    ],
  },
  {
    group: "Agents and control",
    items: [
      ["Flow agents with Ask and Auto modes", "yes", "yes", "yes"],
      ["Approval cards, side panel review, and waiting inbox", "yes", "yes", "yes"],
      ["Audit trail and sensitive read logs", "yes", "yes", "yes"],
      ["MFA, roles, and module permissions", "yes", "yes", "yes"],
      ["Maker-checker and custom approval chains", "yes", "yes", "yes"],
      ["Scoped API keys and webhooks", "—", "yes", "yes"],
    ],
  },
  {
    group: "Organisation and scale",
    items: [
      ["One legal company", "yes", "yes", "yes"],
      ["Multiple companies, countries, and currencies", "—", "yes", "yes"],
      ["Consolidated trial balance", "—", "yes", "yes"],
      ["New country pack scoping and rollout", "—", "—", "yes"],
      ["Guided migration and import help", "—", "—", "yes"],
      ["Security review support and custom terms", "—", "—", "yes"],
      ["Named success contact", "—", "—", "yes"],
    ],
  },
];

function Cell({ v }: { v: string }) {
  if (v === "yes")
    return (
      <span className="s-price-yes" aria-label="Included">
        <IconCheck width={16} height={16} />
      </span>
    );
  return (
    <span className="s-price-no" aria-label="Not included">
      <IconX width={14} height={14} />
    </span>
  );
}

export default function PricingPage() {
  return (
    <>
      <PageHero
        eyebrow="Pricing"
        title={
          <>
            Straight answers.
            <br />
            No surprise invoice.
          </>
        }
        lede="Create a workspace now at no charge. We scope your plan to your organisation — the modules you use, the companies and countries you run, and the support you need. You agree it before billing starts."
      >
        <Link href="/signup" className="s-btn s-btn-ink s-btn-lg">
          Start free <span aria-hidden>→</span>
        </Link>
        <Link href="/contact?topic=sales" className="s-btn s-btn-ghost s-btn-lg">
          Ask for a quote
        </Link>
      </PageHero>

      <section className="s-wrap s-pricing-note-row">
        <p>
          <span className="s-live-dot" aria-hidden /> Every plan includes the core controls: agent
          guardrails, audit trail, and human approval.
        </p>
        <p>Prices are quoted in your billing currency. Taxes may apply.</p>
      </section>

      <section className="s-section s-pricing-section">
        <div className="s-wrap">
          <div className="s-price-grid">
            {plans.map((p, i) => (
              <Reveal key={p.id} delay={i * 70}>
                <div className={`s-price-card${p.highlight ? " is-featured" : ""}`}>
                  {p.highlight && <span className="s-price-ribbon">Recommended for groups</span>}
                  <div className="s-price-head">
                    <span className="s-module-kicker">{p.tag}</span>
                    <h2>{p.name}</h2>
                    <div className="s-price-amount">{p.price}</div>
                    <p className="s-price-note">{p.priceNote}</p>
                  </div>
                  <p className="s-price-text">{p.text}</p>
                  <Link
                    href={p.href}
                    className={`s-btn ${p.highlight ? "s-btn-ink" : p.id === "core" ? "s-btn-ink" : "s-btn-ghost"} s-btn-wide`}
                  >
                    {p.cta} <span aria-hidden>→</span>
                  </Link>
                  <ul className="s-check-list is-compact">
                    {p.points.map((pt) => (
                      <Check key={pt}>{pt}</Check>
                    ))}
                  </ul>
                </div>
              </Reveal>
            ))}
          </div>
          <p className="s-fine s-center">
            No card is needed to create a workspace. Setup and a first draft are free. We will not
            start billing without your written agreement.
          </p>
        </div>
      </section>

      <section className="s-section s-soft">
        <div className="s-wrap">
          <Reveal>
            <SectionHead
              eyebrow="What shapes your plan"
              title={<>Pricing tied to scope, not guesswork.</>}
              text="Four things decide your quote. We keep them visible and put them in writing before you commit."
            />
          </Reveal>
          <div className="s-price-factors">
            {[
              {
                icon: <IconGrid width={19} height={19} />,
                t: "Modules",
                d: "Which parts of Flow you use: people, payroll, finance, buying and stock.",
              },
              {
                icon: <IconShield width={19} height={19} />,
                t: "Companies & countries",
                d: "How many legal entities, countries, currencies, and country packs you run.",
              },
              {
                icon: <IconUsers width={19} height={19} />,
                t: "People",
                d: "How many people you employ and pay through Flow, and how many users need access.",
              },
              {
                icon: <IconSpark width={19} height={19} />,
                t: "Support & rollout",
                d: "Guided setup, migration help, security reviews, and the response targets you need.",
              },
            ].map((f, i) => (
              <Reveal key={f.t} delay={i * 55}>
                <div className="s-price-factor">
                  <span className="s-icon-badge">{f.icon}</span>
                  <h3>{f.t}</h3>
                  <p>{f.d}</p>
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
              eyebrow="Compare plans"
              title={<>What is in each plan.</>}
              text="Every plan starts with the same promise: no hidden ways for the agent to approve, post, or pay money."
            />
          </Reveal>
          <div className="s-price-table-wrap">
            <table className="s-price-table">
              <thead>
                <tr>
                  <th scope="col">Feature</th>
                  <th scope="col">Core</th>
                  <th scope="col" className="is-featured-col">
                    Scale
                  </th>
                  <th scope="col">Enterprise</th>
                </tr>
              </thead>
              {rows.map((g) => (
                <tbody key={g.group}>
                  <tr className="s-price-group">
                    <th colSpan={4} scope="colgroup">
                      {g.group}
                    </th>
                  </tr>
                  {g.items.map((r) => (
                    <tr key={r[0]}>
                      <th scope="row">{r[0]}</th>
                      <td>
                        <Cell v={r[1]} />
                      </td>
                      <td className="is-featured-col">
                        <Cell v={r[2]} />
                      </td>
                      <td>
                        <Cell v={r[3]} />
                      </td>
                    </tr>
                  ))}
                </tbody>
              ))}
            </table>
          </div>
          <p className="s-fine">
            Feature availability follows the product at launch. We will not sell a feature before it
            works.
          </p>
        </div>
      </section>

      <Faq
        title={<>Pricing questions.</>}
        items={[
          {
            q: "Why are there no fixed prices on this page?",
            a: (
              <p>
                Because a one-person organisation and a five-company group do not need the same
                thing. We quote by scope so you do not pay for modules or entities you do not use.
                The quote is written, itemised, and agreed before billing starts.
              </p>
            ),
          },
          {
            q: "Do you charge per seat?",
            a: (
              <p>
                We price by scope, not by adding a fee for every person who needs to approve
                something. Your quote states how users and people on payroll are counted, so there
                are no surprise per-seat bills.
              </p>
            ),
          },
          {
            q: "Can I try Flow before I pay?",
            a: (
              <p>
                Yes. Create a workspace at no charge, set up your organisation, and prepare a draft.
                Setup and a first draft are free. We will not start billing without your written
                agreement.
              </p>
            ),
          },
          {
            q: "Can I change plans later?",
            a: (
              <p>
                Yes. Add a module, a company, or a country when you need it. Move up when the
                organisation grows. Your data, history, and audit trail stay in the same workspace.
              </p>
            ),
          },
          {
            q: "What payment methods do you accept?",
            a: (
              <p>
                We invoice by bank transfer under the agreed order form. Annual billing is
                available. For Enterprise, we work with your procurement process. Ask us if you need
                a specific billing arrangement.
              </p>
            ),
          },
          {
            q: "Are taxes included?",
            a: (
              <p>
                Quotes are in your billing currency. Applicable taxes are added where required by
                law. Your order form states the total clearly.
              </p>
            ),
          },
        ]}
      />
      <CtaBand
        title={<>Start free. Agree the plan when you are ready.</>}
        text="Create your workspace today. If you want a quote first, tell us about your organisation and we will scope it with you."
        primaryLabel="Start free"
        secondaryLabel="Ask for a quote"
        secondaryHref="/contact?topic=sales"
      />
    </>
  );
}
