import type { Metadata } from "next";
import Link from "next/link";
import Reveal from "../_components/Reveal";
import { CtaBand, Faq, PageHero, SectionHead, Check } from "../_components/ui";
import {
  IconUsers,
  IconBooks,
  IconShield,
  IconGrid,
  IconSearch,
  IconClock,
  IconChart,
  IconSpark,
  IconPay,
  IconList,
  IconCheck,
} from "../../../lib/icons";

export const metadata: Metadata = {
  title: "Solutions — Built for any organisation, any size, any country",
  description:
    "Xeem fits companies, NGOs, schools, charities, partnerships, and multi-entity groups. One workspace shaped to how you work.",
};

const segments = [
  {
    icon: <IconGrid width={20} height={20} />,
    t: "Companies",
    sub: "Startups to established firms",
    d: "Bring people, payroll, and books together before the handoffs slow you down. Start with one company, add entities as you grow.",
    fit: [
      "One place for hiring, pay, and invoices",
      "Approvals that match your limits",
      "Books ready when you need them",
    ],
  },
  {
    icon: <IconUsers width={20} height={20} />,
    t: "NGOs & charities",
    sub: "Mission-led organisations",
    d: "Run programmes, people, and funding with a clear trail. Show funders and boards where money went and who approved it.",
    fit: [
      "Cost centres, projects, and budgets",
      "Payroll and people in one record",
      "Audit trail for every change",
    ],
  },
  {
    icon: <IconBooks width={20} height={20} />,
    t: "Schools & education",
    sub: "Schools, colleges, and training bodies",
    d: "Keep staff records, payroll, time, and finance together. Use the training register for required courses and expiring skills.",
    fit: [
      "Staff records and employment history",
      "Timesheets, leave, and pay runs",
      "Training register and skill expiry",
    ],
  },
  {
    icon: <IconList width={20} height={20} />,
    t: "Groups & holdings",
    sub: "More than one company",
    d: "One login, several companies, each with its own country, currency, and books. Roll up a consolidated trial balance without merging spreadsheets.",
    fit: [
      "Company-scoped country rules",
      "Consolidated trial balance",
      "Shared people and permissions",
    ],
  },
  {
    icon: <IconPay width={20} height={20} />,
    t: "Professional services",
    sub: "Agencies and consultancies",
    d: "Track people, projects, invoices, and supplier costs in one workspace. See the work and the numbers beside it.",
    fit: ["Projects and cost centres", "Invoices, bills, and payments", "Budgets against actuals"],
  },
  {
    icon: <IconClock width={20} height={20} />,
    t: "Shift-based teams",
    sub: "Operations and hospitality",
    d: "Publish shifts, handle swaps, capture clock punches, approve timesheets, and send only approved time to payroll.",
    fit: ["Shifts and swap requests", "Clock in and out with context", "Approved time feeds pay"],
  },
];

const roles = [
  {
    icon: <IconShield width={20} height={20} />,
    t: "Owners & founders",
    d: "One inbox for what needs your call. Approve from any device, see the full document in the side panel, and trust the record behind it.",
  },
  {
    icon: <IconChart width={20} height={20} />,
    t: "Finance leads",
    d: "Bills, invoices, reconciliations, close, and reports in one place. Let the agent draft the routine entries; keep judgment and sign-off.",
  },
  {
    icon: <IconSearch width={20} height={20} />,
    t: "People leads",
    d: "Hiring, records, time, leave, reviews, and payroll share the same person record. No chasing five versions of the staff list.",
  },
  {
    icon: <IconUsers width={20} height={20} />,
    t: "Employees",
    d: "Find payslips, request leave, check documents, and ask for a bank change without sending a private email to the finance team.",
  },
  {
    icon: <IconSpark width={20} height={20} />,
    t: "Auditors & advisers",
    d: "See the trail: who changed what, when, and the value before and after. Period locks and read logs give a reviewer real evidence.",
  },
  {
    icon: <IconCheck width={20} height={20} />,
    t: "IT & security",
    d: "Roles, module permissions, MFA, SSO through OIDC, scoped API keys, webhooks, and tenant isolation enforced in the database.",
  },
];

export default function SolutionsPage() {
  return (
    <>
      <PageHero
        eyebrow="Solutions"
        title={
          <>
            Any organisation.
            <br />
            Any size. Any country.
          </>
        }
        lede="Xeem is not built for one industry or one country. The core stays the same; the fields, rules, accounts, approvals, and country packs are data you shape."
      >
        <Link href="/signup" className="s-btn s-btn-ink s-btn-lg">
          Start free <span aria-hidden>→</span>
        </Link>
        <Link href="/contact" className="s-btn s-btn-ghost s-btn-lg">
          Talk about your setup
        </Link>
      </PageHero>

      <section className="s-section">
        <div className="s-wrap">
          <Reveal>
            <SectionHead
              eyebrow="Built for your kind of organisation"
              title={<>One product. Many shapes.</>}
              text="A company, an NGO, a school, a charity, a partnership, or a group. You choose the entities, accounts, rules, and approval limits. Xeem does not force a corporate template onto you."
            />
          </Reveal>
          <div className="s-segment-grid">
            {segments.map((s, i) => (
              <Reveal key={s.t} delay={i * 50}>
                <div className="s-segment-card">
                  <span className="s-icon-badge">{s.icon}</span>
                  <span className="s-module-kicker">{s.sub}</span>
                  <h3>{s.t}</h3>
                  <p>{s.d}</p>
                  <ul className="s-check-list is-compact">
                    {s.fit.map((f) => (
                      <Check key={f}>{f}</Check>
                    ))}
                  </ul>
                </div>
              </Reveal>
            ))}
          </div>
        </div>
      </section>

      <section className="s-section s-soft">
        <div className="s-wrap s-split">
          <Reveal className="s-split-copy">
            <SectionHead
              eyebrow="One login, many companies"
              title={
                <>
                  When the group grows,
                  <br />
                  the system keeps up.
                </>
              }
              text="The organisation tree is built in: group, company, division, department, team, and position. Every rule, account, book, and pay run belongs to a company, so one group can operate in several countries without a second install."
            />
            <ul className="s-check-list">
              <Check>
                <b>Each company has its own country.</b> Payroll rules pick the pack for that
                company and that pay date.
              </Check>
              <Check>
                <b>One chart per company.</b> Group reporting rolls them up into a consolidated
                trial balance.
              </Check>
              <Check>
                <b>One person can have a role in one company only.</b> Access follows permissions,
                not job titles.
              </Check>
              <Check>
                <b>Add a company as a row, not a migration.</b> Your team stays in one workspace.
              </Check>
            </ul>
            <Link href="/product/finance" className="s-text-link">
              Explore multi-entity finance <span aria-hidden>→</span>
            </Link>
          </Reveal>
          <Reveal delay={90} className="s-split-art">
            <div className="s-org-card s-glass">
              <div className="s-setup-head">
                <span className="s-setup-dot" /> Organisation{" "}
                <span className="s-setup-org">Halcyon Group</span>
              </div>
              <div className="s-org-tree">
                <div className="s-org-node is-root">
                  <span>Group</span>
                  <b>Halcyon Group</b>
                </div>
                <div className="s-org-branches">
                  <div className="s-org-node">
                    <span>KE · KES</span>
                    <b>Halcyon Studio Ltd</b>
                    <small>12 people · 2 teams</small>
                  </div>
                  <div className="s-org-node">
                    <span>GB · GBP</span>
                    <b>Halcyon UK Ltd</b>
                    <small>4 people · 1 team</small>
                  </div>
                  <div className="s-org-node">
                    <span>NG · NGN</span>
                    <b>Halcyon Print Co.</b>
                    <small>2 people · 1 team</small>
                  </div>
                </div>
              </div>
              <span className="s-rule-foot">One tree. Separate books. One login.</span>
            </div>
          </Reveal>
        </div>
      </section>

      <section className="s-section">
        <div className="s-wrap">
          <Reveal>
            <SectionHead
              eyebrow="Made for every role"
              title={<>The right view for the right person.</>}
              text="Not everyone needs the same screen. Permissions determine what a person can see and do, and the server checks every request."
            />
          </Reveal>
          <div className="s-core-grid">
            {roles.map((r, i) => (
              <Reveal key={r.t} delay={i * 40}>
                <div className="s-core-item">
                  <span className="s-icon-badge">{r.icon}</span>
                  <div>
                    <h3>{r.t}</h3>
                    <p>{r.d}</p>
                  </div>
                </div>
              </Reveal>
            ))}
          </div>
        </div>
      </section>

      <section className="s-section s-soft">
        <div className="s-wrap s-split s-split-rev">
          <Reveal delay={90} className="s-split-art">
            <div className="s-globe-card s-glass">
              <div className="s-setup-head">
                <span className="s-setup-dot" /> Country rules{" "}
                <span className="s-setup-org">Data, not code</span>
              </div>
              <div className="s-globe-tags">
                {[
                  "United States",
                  "United Kingdom",
                  "The Gambia",
                  "Kenya",
                  "Nigeria",
                  "Tanzania",
                ].map((c) => (
                  <span key={c}>{c}</span>
                ))}
              </div>
              <div className="s-globe-rule">
                <small>Example rule</small>
                <code>min(pensionable, cap) × rate</code>
                <p>Versioned · dated · sourced · tested before install</p>
              </div>
              <span className="s-rule-foot">Another country is a new pack, not a rewrite.</span>
            </div>
          </Reveal>
          <Reveal className="s-split-copy">
            <SectionHead
              eyebrow="Any country"
              title={
                <>
                  Your rules. Your language.
                  <br />
                  Your dates.
                </>
              }
              text="Every country has its own tax bands, levies, and payroll lines. Xeem stores them as dated versions with sources and tests, so a change in the law is a reviewed data change, not a six-month release."
            />
            <ul className="s-check-list">
              <Check>
                <b>Six packs ready today.</b> US, UK, The Gambia, Kenya, Nigeria, and Tanzania. Each
                can be edited and extended.
              </Check>
              <Check>
                <b>Describe a rule in words.</b> The agent writes it, tests it, and sends it for
                your approval. The old version stays.
              </Check>
              <Check>
                <b>Pack tests are mandatory.</b> No pack installs without passing its test vectors.
              </Check>
              <Check>
                <b>Your edits are not overwritten.</b> A pack update adds rows; it does not erase
                your changes.
              </Check>
            </ul>
            <Link href="/product/payroll" className="s-text-link">
              See payroll rules in action <span aria-hidden>→</span>
            </Link>
          </Reveal>
        </div>
      </section>

      <Faq
        title={<>Is Xeem right for you?</>}
        items={[
          {
            q: "Is Xeem only for small companies?",
            a: (
              <p>
                No. Xeem serves any organisation: a company, NGO, school, charity, partnership, or
                group. It has an organisation tree with multiple companies, departments, and teams,
                and shared permissions and audit. It does not aim to match giant enterprise suites
                on day one, but there is no hard ceiling built into the platform.
              </p>
            ),
          },
          {
            q: "Can I start with just one module?",
            a: (
              <p>
                Yes. Start with people and payroll, or finance, or the agent workspace. The shared
                person and company records mean the next module is ready when you are.
              </p>
            ),
          },
          {
            q: "I run an NGO. Can I track projects and budgets?",
            a: (
              <p>
                Yes. Cost centres, projects, budgets versus actuals, and purchase controls are part
                of finance. Reports and the audit trail help you answer funder and board questions.
              </p>
            ),
          },
          {
            q: "Do you provide employer-of-record services?",
            a: (
              <p>
                No. Xeem does not employ people on your behalf in other countries. It gives you a
                system to run people and payroll for the entities where you employ them.
              </p>
            ),
          },
          {
            q: "What if my country is not listed?",
            a: (
              <p>
                The rules engine is designed so a new country is a data pack with accounts, taxes,
                lines, and tests. Talk to us about the country and the statutory rules you need. A
                new pack starts as a draft until a person signs the numbers.
              </p>
            ),
          },
        ]}
      />
      <CtaBand
        title={<>Tell us how your organisation works.</>}
        text="Start a workspace and shape it yourself, or talk to us about a group, a country pack, or a rollout plan."
      />
    </>
  );
}
