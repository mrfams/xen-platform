import Link from "next/link";
import Reveal from "./_components/Reveal";
import HeroDemo from "./_components/HeroDemo";
import { CtaBand, Eyebrow, Faq, SectionHead, Check } from "./_components/ui";
import {
  IconBot,
  IconBooks,
  IconPay,
  IconUsers,
  IconShield,
  IconClock,
  IconList,
  IconScale,
  IconKey,
  IconSpark,
  IconCheck,
  IconUser,
  IconChart,
  IconSearch,
} from "../../lib/icons";

const modules = [
  {
    href: "/product/agents",
    icon: <IconBot width={20} height={20} />,
    kicker: "Flow agents",
    title: "Agents that do the work. Not just talk about it.",
    text: "Ask in plain words. Flow reads the record, runs the real engine, drafts the result, and brings it to you for a decision.",
    points: ["Ask or Auto mode", "Review panel with the full detail", "Every action traced"],
    tone: "indigo",
  },
  {
    href: "/product/finance",
    icon: <IconBooks width={20} height={20} />,
    kicker: "Accounting & finance",
    title: "Books that stay current.",
    text: "Bills, invoices, payments, the ledger, close, and reports. One record from the first entry to the final statement.",
    points: [
      "Bills, invoices, and payment runs",
      "Journals, periods, and period locks",
      "P&L, balance sheet, cash flow, VAT",
    ],
    tone: "mint",
  },
  {
    href: "/product/payroll",
    icon: <IconPay width={20} height={20} />,
    kicker: "Payroll",
    title: "Payroll that shows its proof.",
    text: "Draft, calculate, approve, post, and pay. Country rules live as dated data, and every pack ships with tests.",
    points: [
      "Regular, off-cycle, bonus, and retro runs",
      "Statutory lines from data, not fixed columns",
      "Payslips, remittance, and calendar",
    ],
    tone: "peach",
  },
  {
    href: "/product/people",
    icon: <IconUsers width={20} height={20} />,
    kicker: "People & HR",
    title: "One record for every person.",
    text: "From the first interview to the last payslip. Hiring, onboarding, time, leave, performance, and documents in one place.",
    points: [
      "Dated employment history",
      "Hiring, offers, and scorecards",
      "Shifts, clock, leave, and timesheets",
    ],
    tone: "lilac",
  },
];

const values = [
  {
    k: "01",
    t: "One inbox.",
    d: "What needs a person is in one place. Bills to approve, pay runs to review, alerts to see, agent changes to sign off. No chasing screens.",
  },
  {
    k: "02",
    t: "One decision.",
    d: "Each item opens as a short brief and a full document. Review the result, ask for a change, approve, or reject. Then it is done.",
  },
  {
    k: "03",
    t: "One record.",
    d: "Who did what, when, and what changed. Human or agent. The entry, approval, and audit row are written together.",
  },
];

const guards = [
  {
    icon: <IconShield width={19} height={19} />,
    t: "The agent cannot approve, post, or pay money.",
    d: "This is enforced in the service layer, not just hidden in the screen. A person must make those calls.",
  },
  {
    icon: <IconShield width={19} height={19} />,
    t: "Agents see only the safe area.",
    d: "Sensitive HR cases are blocked from the agent. Sensitive fields are masked by role. Reads are logged.",
  },
  {
    icon: <IconKey width={19} height={19} />,
    t: "Permissions are checked on the server.",
    d: "Roles, grants, module permissions, and approval limits are enforced by the API. A hidden button is never the control.",
  },
  {
    icon: <IconScale width={19} height={19} />,
    t: "People cannot approve their own work.",
    d: "Maker-checker is built into pay runs, bills, offers, custom records, and shift requests.",
  },
  {
    icon: <IconList width={19} height={19} />,
    t: "Every action is written to the record.",
    d: "Actor, time, before, and after. Agent runs and tool calls included. Period locks stop changes after close.",
  },
];

const day = [
  {
    time: "08:40",
    title: "A bill arrives.",
    text: "Flow captures the supplier bill and drafts the entry with the vendor, date, lines, tax, and total. It waits in your inbox, not in someone's memory.",
  },
  {
    time: "09:15",
    title: "You ask a question.",
    text: "“Why did payroll cost rise this month?” Flow answers from the real ledger and pay runs. No spreadsheet hunt.",
  },
  {
    time: "11:20",
    title: "A rule needs to change.",
    text: "You describe it in words. Flow writes the rule, runs the test cases, and sends the change for approval. The old version stays in the record.",
  },
  {
    time: "16:30",
    title: "You make the call.",
    text: "Review the brief, open the full document in the side panel, approve. The entry posts. The audit row is written in the same step.",
  },
];

const compare = [
  [
    "Where work starts",
    "You open a form and remember what to do.",
    "Flow watches the record and brings the task to you.",
  ],
  [
    "How work is done",
    "Menus, modules, and manual handoffs.",
    "One conversation over people, pay, and books.",
  ],
  [
    "Where the math runs",
    "Spreadsheets and rules buried in code.",
    "Deterministic rules, dated and tested. Never the model.",
  ],
  [
    "Who can change money",
    "Anyone with the right screen.",
    "A person with the right role. The agent cannot.",
  ],
  ["What stays behind", "A PDF and a hope.", "A full audit trail with before and after."],
];

export default function HomePage() {
  return (
    <>
      <section className="s-hero">
        <div className="s-hero-mesh" aria-hidden />
        <div className="s-wrap s-hero-grid">
          <div className="s-hero-copy">
            <Eyebrow>The agentic ERP</Eyebrow>
            <h1 className="s-h1">
              Work done by <em>agents.</em>
              <br />
              Approved by <em>people.</em>
            </h1>
            <p className="s-lede">
              Flow brings people, payroll, and books into one workspace. Agents watch the work,
              draft the result, and bring it to you. Nothing is approved, posted, or paid without a
              person.
            </p>
            <div className="s-hero-actions">
              <Link href="/signup" className="s-btn s-btn-ink s-btn-lg">
                Start free <span aria-hidden>→</span>
              </Link>
              <Link href="/product" className="s-btn s-btn-ghost s-btn-lg">
                Explore the product
              </Link>
            </div>
            <div className="s-hero-proof">
              <span>
                <IconCheck width={15} height={15} /> No card needed
              </span>
              <span>
                <IconCheck width={15} height={15} /> Any organisation
              </span>
              <span>
                <IconCheck width={15} height={15} /> Any country
              </span>
            </div>
          </div>
          <div className="s-hero-visual">
            <HeroDemo />
          </div>
        </div>
      </section>

      <section className="s-sector-strip" aria-label="Who Flow is for">
        <div className="s-wrap s-sector-inner">
          <span className="s-sector-label">Built for the work that runs your organisation</span>
          <div className="s-sector-list">
            <span>Companies</span>
            <i />
            <span>NGOs</span>
            <i />
            <span>Schools</span>
            <i />
            <span>Charities</span>
            <i />
            <span>Groups</span>
            <i />
            <span>Partnerships</span>
          </div>
        </div>
      </section>

      <section className="s-section s-problem">
        <div className="s-wrap">
          <div className="s-problem-top">
            <Reveal>
              <SectionHead
                eyebrow="A better shape for ERP"
                title={
                  <>
                    Your ERP should bring you the work.
                    <br />
                    Not the other way around.
                  </>
                }
                text="Most systems wait for a person to open a form and type. Flow starts the work, does the steps it is allowed to do, and brings the decision to you."
              />
            </Reveal>
            <Reveal delay={80} className="s-problem-side">
              <p>
                One workspace for the whole organisation. A company, an NGO, a school, or a group.
                Any size, any country.
              </p>
              <Link href="/about" className="s-text-link">
                Why we build it this way <span aria-hidden>→</span>
              </Link>
            </Reveal>
          </div>
          <div className="s-three">
            {values.map((v, i) => (
              <Reveal key={v.k} delay={i * 70}>
                <div className="s-card s-value">
                  <span className="s-value-k">{v.k}</span>
                  <h3>{v.t}</h3>
                  <p>{v.d}</p>
                </div>
              </Reveal>
            ))}
          </div>
        </div>
      </section>

      <section className="s-section s-modules">
        <div className="s-wrap">
          <div className="s-modules-head">
            <Reveal>
              <SectionHead
                eyebrow="The platform"
                title={
                  <>
                    People, pay, and books.
                    <br />
                    One system. One record.
                  </>
                }
                text="No second database for people. No monthly export to the books. One company tree, one chart of accounts, one audit trail."
              />
            </Reveal>
            <Reveal delay={80}>
              <Link href="/product" className="s-btn s-btn-ghost">
                See the full platform
              </Link>
            </Reveal>
          </div>
          <div className="s-module-grid">
            {modules.map((m, i) => (
              <Reveal
                key={m.href}
                delay={i * 60}
                className={i === 0 ? "s-module-feature-wrap" : ""}
              >
                <Link
                  href={m.href}
                  className={`s-module-card s-tone-${m.tone}${i === 0 ? " is-feature" : ""}`}
                >
                  <div className="s-module-glow" aria-hidden />
                  <div className="s-module-top">
                    <span className="s-icon-badge">{m.icon}</span>
                    <span className="s-module-kicker">{m.kicker}</span>
                    <span className="s-arrow-circle" aria-hidden>
                      →
                    </span>
                  </div>
                  <h3>{m.title}</h3>
                  <p>{m.text}</p>
                  <ul className="s-module-points">
                    {m.points.map((p) => (
                      <li key={p}>{p}</li>
                    ))}
                  </ul>
                  {i === 0 && (
                    <div className="s-module-art" aria-hidden>
                      <div className="s-mini-ask">
                        <span className="s-mini-avatar">F</span>
                        <div>
                          <b>Draft December payroll and flag anything odd.</b>
                          <span className="s-mini-tag">
                            <IconClock width={12} height={12} /> Waiting for your OK
                          </span>
                        </div>
                      </div>
                      <div className="s-mini-result">
                        <div>
                          <span>Pay run</span>
                          <b>18 people · ready</b>
                        </div>
                        <div>
                          <span>Checks</span>
                          <b>2 items to review</b>
                        </div>
                        <span className="s-mini-btn">Review pay run</span>
                      </div>
                    </div>
                  )}
                  {i === 1 && (
                    <div className="s-module-chips" aria-hidden>
                      <span>P&amp;L</span>
                      <span>Cash flow</span>
                      <span>VAT return</span>
                      <span>Close</span>
                    </div>
                  )}
                  {i === 2 && (
                    <div className="s-module-chips" aria-hidden>
                      <span>US</span>
                      <span>UK</span>
                      <span>Gambia</span>
                      <span>Kenya</span>
                      <span>Nigeria</span>
                      <span>Tanzania</span>
                    </div>
                  )}
                  {i === 3 && (
                    <div className="s-module-chips" aria-hidden>
                      <span>Hiring</span>
                      <span>Onboarding</span>
                      <span>Time</span>
                      <span>Leave</span>
                      <span>Reviews</span>
                    </div>
                  )}
                </Link>
              </Reveal>
            ))}
          </div>
        </div>
      </section>

      <section className="s-section s-how">
        <div className="s-wrap s-split">
          <Reveal className="s-split-copy">
            <SectionHead
              eyebrow="How it works"
              title={
                <>
                  Set up in a conversation.
                  <br />
                  Not a consulting project.
                </>
              }
              text="Tell Flow about your organisation, where you operate, how you pay people, and who approves what. It turns your answers into a workspace with the right companies, currency, chart of accounts, and rules."
            />
            <ol className="s-steps">
              <li>
                <span className="s-step-n">01</span>
                <div>
                  <b>Describe your organisation.</b>
                  <p>
                    Country, currency, entities, and the shape of your teams. Country packs install
                    as data. Nothing is hardcoded for one country.
                  </p>
                </div>
              </li>
              <li>
                <span className="s-step-n">02</span>
                <div>
                  <b>Flow drafts the work.</b>
                  <p>
                    Agents use the same tools and rules as your team. They read the record,
                    calculate, and prepare a result you can inspect.
                  </p>
                </div>
              </li>
              <li>
                <span className="s-step-n">03</span>
                <div>
                  <b>You make the call.</b>
                  <p>
                    Open the brief. Review the full bill, pay run, or change in the side panel.
                    Approve, reject, or ask for an edit. Then it is recorded.
                  </p>
                </div>
              </li>
            </ol>
            <Link href="/signup" className="s-text-link">
              Create your workspace <span aria-hidden>→</span>
            </Link>
          </Reveal>
          <Reveal delay={100} className="s-split-art">
            <div className="s-setup-glass s-glass">
              <div className="s-setup-head">
                <span className="s-setup-dot" /> Set up Flow
                <span className="s-setup-org">Halcyon Studio</span>
              </div>
              <div className="s-chat-bubble is-agent">
                <span className="s-chat-name">Flow</span>
                <p>Welcome. Let us get your workspace ready. Where does the company operate?</p>
              </div>
              <div className="s-chat-bubble is-user">
                In Kenya. We pay 18 people each month, and one director in the UK.
              </div>
              <div className="s-chat-bubble is-agent">
                <span className="s-chat-name">Flow</span>
                <p>
                  Good. I can set up the Kenya company with the 2026 payroll pack, then add the UK
                  company as a second entity in the same group.
                </p>
                <div className="s-setup-plan">
                  <div>
                    <i>✓</i>
                    <span>
                      <b>Company</b> Halcyon Studio · Kenya · KES
                    </span>
                  </div>
                  <div>
                    <i>✓</i>
                    <span>
                      <b>Pay rules</b> Kenya 2026 pack · dated and tested
                    </span>
                  </div>
                  <div>
                    <i>✓</i>
                    <span>
                      <b>Chart of accounts</b> Ready to edit
                    </span>
                  </div>
                  <div>
                    <i>✓</i>
                    <span>
                      <b>Approvals</b> Owner approves pay and bills
                    </span>
                  </div>
                </div>
                <div className="s-setup-next">
                  <span className="s-art-btn is-dark">Open workspace</span>
                  <small>Nothing goes live until you say so.</small>
                </div>
              </div>
            </div>
            <div className="s-setup-chip s-glass">
              <IconSpark width={16} height={16} /> Setup, not a six-month project
            </div>
          </Reveal>
        </div>
      </section>

      <section className="s-section s-dark s-control">
        <div className="s-dark-glow" aria-hidden />
        <div className="s-wrap">
          <div className="s-control-top">
            <Reveal>
              <SectionHead
                light
                eyebrow="Control by design"
                title={
                  <>
                    Autonomy with a brake.
                    <br />
                    Built into the product.
                  </>
                }
                text="An agent is only useful when you can trust it with real work. So Flow gives it real limits, checks every permission on the server, and writes down everything it does."
              />
            </Reveal>
            <Reveal delay={90}>
              <div className="s-quote-glass s-glass-dark">
                <span className="s-quote-mark" aria-hidden>
                  “
                </span>
                <p>
                  Flow never approves its own work. Money and changes wait for a person to sign off.
                </p>
                <span className="s-quote-by">The first rule of the product</span>
              </div>
            </Reveal>
          </div>
          <div className="s-guard-grid">
            {guards.map((g, i) => (
              <Reveal key={g.t} delay={i * 60} className={i === 0 ? "s-guard-wide" : ""}>
                <div className="s-guard s-glass-dark">
                  <span className="s-guard-ic">{g.icon}</span>
                  <h3>{g.t}</h3>
                  <p>{g.d}</p>
                </div>
              </Reveal>
            ))}
          </div>
          <div className="s-control-foot">
            <Link href="/security" className="s-btn s-btn-outline-light">
              How Flow keeps control <span aria-hidden>→</span>
            </Link>
          </div>
        </div>
      </section>

      <section className="s-section s-anywhere">
        <div className="s-wrap s-split s-split-rev">
          <Reveal delay={90} className="s-split-art">
            <div className="s-rule-card">
              <div className="s-rule-card-head">
                <span className="s-rule-tag">Rule · version 3</span>
                <span className="s-rule-status">Tested ✓</span>
              </div>
              <b className="s-rule-title">Overtime after 9 pm on weekdays</b>
              <code>1.5 × base rate × approved hours</code>
              <div className="s-rule-meta">
                <div>
                  <small>Scope</small>
                  <span>Halcyon Studio · Kenya</span>
                </div>
                <div>
                  <small>Effective from</small>
                  <span>1 July 2026</span>
                </div>
                <div>
                  <small>Source</small>
                  <span>Company policy · noted by A. Okafor</span>
                </div>
              </div>
              <div className="s-rule-test">
                <span>Test case</span>
                <b>6 h at 1.5× → passes</b>
              </div>
              <span className="s-rule-foot">Old version kept. New version waits for approval.</span>
            </div>
          </Reveal>
          <Reveal className="s-split-copy">
            <SectionHead
              eyebrow="Any organisation. Any country."
              title={
                <>
                  Rules are data.
                  <br />
                  Not code.
                </>
              }
              text="Tax bands, levies, allowances, and approval limits change by country, by year, and by company. In Flow they are versioned, dated, scoped records with test cases. Not lines buried in a release."
            />
            <ul className="s-check-list">
              <Check>
                <b>Country packs today:</b> United States, United Kingdom, The Gambia, Kenya,
                Nigeria, and Tanzania. Install one, then edit or extend it.
              </Check>
              <Check>
                <b>Scope follows the company.</b> A group can run companies in different countries
                from one login and one conversation.
              </Check>
              <Check>
                <b>No hard ceiling.</b> Configure a field, compose a rule with the agent, or extend
                through the API. The core stays the same.
              </Check>
              <Check>
                <b>Every pack ships with tests.</b> A rule that fails its test vector does not
                install. The agent proposes the rule; the engine calculates.
              </Check>
            </ul>
            <Link href="/solutions" className="s-text-link">
              See how Flow fits your organisation <span aria-hidden>→</span>
            </Link>
          </Reveal>
        </div>
      </section>

      <section className="s-section s-day">
        <div className="s-wrap">
          <Reveal>
            <SectionHead
              eyebrow="A day with Flow"
              title={<>Less chasing. More decisions.</>}
              text="This is what changes when the work comes to you with the detail already attached."
            />
          </Reveal>
          <div className="s-timeline">
            {day.map((d, i) => (
              <Reveal key={d.time} delay={i * 70}>
                <div className="s-timeline-item">
                  <span className="s-timeline-time">{d.time}</span>
                  <span className="s-timeline-dot" aria-hidden />
                  <h3>{d.title}</h3>
                  <p>{d.text}</p>
                </div>
              </Reveal>
            ))}
          </div>
        </div>
      </section>

      <section className="s-section s-compare-section">
        <div className="s-wrap">
          <Reveal>
            <SectionHead
              eyebrow="The difference"
              title={<>A different kind of ERP.</>}
              text="Not a chatbot bolted onto old screens. Not a form builder with a model on top. A new shape for the system that runs the organisation."
            />
          </Reveal>
          <div className="s-compare">
            <div className="s-compare-head">
              <span />
              <span>The old way</span>
              <span className="is-flow">With Flow</span>
            </div>
            {compare.map((row, i) => (
              <Reveal key={row[0]} delay={i * 45}>
                <div className="s-compare-row">
                  <span className="s-compare-k">{row[0]}</span>
                  <span className="s-compare-old">{row[1]}</span>
                  <span className="s-compare-new">
                    <IconCheck width={16} height={16} /> {row[2]}
                  </span>
                </div>
              </Reveal>
            ))}
          </div>
        </div>
      </section>

      <section className="s-section s-teams">
        <div className="s-wrap">
          <Reveal>
            <SectionHead
              eyebrow="One workspace, every role"
              title={
                <>
                  Built for the people who do the work.
                  <br />
                  And the people who answer for it.
                </>
              }
            />
          </Reveal>
          <div className="s-team-grid">
            {[
              {
                icon: <IconSearch width={20} height={20} />,
                t: "Owners & founders",
                d: "See what waits, make the call, and know the books are current without asking five people for an update.",
              },
              {
                icon: <IconChart width={20} height={20} />,
                t: "Finance teams",
                d: "Bills, reconciliations, journals, close, and reports in one place. Less data entry. More review and judgment.",
              },
              {
                icon: <IconUsers width={20} height={20} />,
                t: "People teams",
                d: "Hiring, records, time, leave, reviews, and payroll that share the same person record. No re-keying.",
              },
              {
                icon: <IconUser width={20} height={20} />,
                t: "Every employee",
                d: "Payslips, leave, documents, and bank details in one employee view. The right people see the right fields.",
              },
            ].map((c, i) => (
              <Reveal key={c.t} delay={i * 60}>
                <div className="s-team-card">
                  <span className="s-icon-badge">{c.icon}</span>
                  <h3>{c.t}</h3>
                  <p>{c.d}</p>
                </div>
              </Reveal>
            ))}
          </div>
        </div>
      </section>

      <Faq
        title={
          <>
            Good questions.
            <br />
            Straight answers.
          </>
        }
        items={[
          {
            q: "What is Flow?",
            a: (
              <p>
                Flow is an AI-native, agentic ERP. It runs people, payroll, and accounting in one
                workspace. Agents do the practical work — reading records, drafting entries, running
                calculations — and people review and approve. It is built for any organisation, any
                size, any country.
              </p>
            ),
          },
          {
            q: "What can the agent do on its own?",
            a: (
              <p>
                You choose the access level per chat. In <b>Ask</b> mode, Flow stops and shows an
                approval card before any write. In <b>Auto</b> mode, a safety judge checks the
                request against your policy and risk level; clear requests can run, guessed ones
                still stop for you. The agent can never approve, post, or pay money.
              </p>
            ),
          },
          {
            q: "Does Flow make up numbers?",
            a: (
              <p>
                No. The agent proposes, but the engine calculates. Payroll math, tax, journals, and
                totals run in deterministic rules that are tested and versioned. Money is stored in
                integer cents, never floating point. Rules carry effective dates and sources.
              </p>
            ),
          },
          {
            q: "Can Flow run payroll in my country?",
            a: (
              <p>
                Country packs are live for the United States, United Kingdom, The Gambia, Kenya,
                Nigeria, and Tanzania. Because country rules are data, a pack can be edited or
                extended without changing the core. Every pack ships with tests, and new rules start
                as drafts until a person signs them.
              </p>
            ),
          },
          {
            q: "Does Flow move money or file taxes for me?",
            a: (
              <p>
                Flow calculates pay, tax, and invoices, records payments, prepares payment runs, and
                produces returns and remittance reports. It does not move funds from your bank, and
                it does not act as your filing agent. You stay in control of money and filings.
              </p>
            ),
          },
          {
            q: "How is my data kept separate and safe?",
            a: (
              <p>
                Every tenant shares one schema with tenant ID on every table, and Postgres row-level
                security enforces isolation in the database. Permissions are checked in the service
                layer. Sensitive HR cases are blocked from the agent. Every action writes to an
                audit trail. Read more on the <Link href="/security">security page</Link>.
              </p>
            ),
          },
          {
            q: "What happens when I sign up?",
            a: (
              <p>
                You create your workspace, name your organisation, and choose your country and
                currency. Flow opens a short setup conversation to shape companies, teams, accounts,
                and approvals. You can invite people and start with a country pack whenever you are
                ready.
              </p>
            ),
          },
          {
            q: "How much does Flow cost?",
            a: (
              <p>
                You can create a workspace now at no charge. Paid plans are scoped to your
                organisation — modules, companies, people, and support. See{" "}
                <Link href="/pricing">pricing</Link> for what shapes a plan and how to talk to us.
              </p>
            ),
          },
        ]}
      />

      <CtaBand
        title={<>Bring your people, pay, and books into one place.</>}
        text="Start with a workspace today. Set up your organisation in a conversation. Keep every approval with a person."
      />
    </>
  );
}
