import type { Metadata } from "next";
import Link from "next/link";
import Reveal from "../_components/Reveal";
import { CtaBand, PageHero, SectionHead, Check } from "../_components/ui";
import {
  IconBot,
  IconScale,
  IconShield,
  IconList,
  IconGrid,
  IconSpark,
  IconBooks,
  IconUsers,
  IconLock,
  IconCheck,
} from "../../../lib/icons";

export const metadata: Metadata = {
  title: "About Xeem — A new shape for the system that runs the organisation",
  description:
    "Xeem is building an agentic ERP: proactive software that does the work inside limits, keeps every action auditable, and leaves decisions with people.",
};

const beliefs = [
  {
    n: "01",
    icon: <IconBot width={19} height={19} />,
    t: "Work should come to you.",
    d: "Software should watch the record, spot what needs doing, and bring the decision forward. Not wait for someone to remember where to click.",
  },
  {
    n: "02",
    icon: <IconUsers width={19} height={19} />,
    t: "Agents draft. People decide.",
    d: "An agent can prepare a pay run, code a bill, or draft a rule. A person with the right role approves, posts, and pays. The line is enforced in the service.",
  },
  {
    n: "03",
    icon: <IconScale width={19} height={19} />,
    t: "Rules are data, not code.",
    d: "Tax bands, levies, allowances, and approval limits change by country and year. They belong in dated, versioned, tested records that customers can read and edit.",
  },
  {
    n: "04",
    icon: <IconCheck width={19} height={19} />,
    t: "The engine calculates. The model does not.",
    d: "Language models plan and explain. Money math runs in deterministic, tested code. Integer cents, never floating point. A result you can reproduce.",
  },
  {
    n: "05",
    icon: <IconList width={19} height={19} />,
    t: "Every action leaves a record.",
    d: "Who did what, when, before, and after. Human or agent. Approval and audit are written in the same transaction as the change.",
  },
  {
    n: "06",
    icon: <IconLock width={19} height={19} />,
    t: "Isolation lives in the database.",
    d: "Every table carries tenant ID, and row-level security enforces the boundary. Application code is not the only lock on the door.",
  },
  {
    n: "07",
    icon: <IconShield width={19} height={19} />,
    t: "No hidden back door.",
    d: "The agent uses the same tools, permissions, and checks as a person. It does not get a private key to the books.",
  },
  {
    n: "08",
    icon: <IconGrid width={19} height={19} />,
    t: "No hard ceiling.",
    d: "A new need should be met by configure, compose, or extend — never by a fork of the core. If it needs a code change, the framework is wrong.",
  },
];

export default function AboutPage() {
  return (
    <>
      <PageHero
        eyebrow="About Xeem"
        title={
          <>
            The system that runs the organisation
            <br />
            should help run it.
          </>
        }
        lede="Xeem is an AI-native, agentic ERP. We are building software that is proactive, does real tasks inside real limits, keeps every action in the record, and leaves money and people decisions with people."
      >
        <Link href="/product" className="s-btn s-btn-ink s-btn-lg">
          See what we built <span aria-hidden>→</span>
        </Link>
        <Link href="/contact" className="s-btn s-btn-ghost s-btn-lg">
          Talk to us
        </Link>
      </PageHero>

      <section className="s-section">
        <div className="s-wrap s-about-intro">
          <Reveal className="s-about-lead">
            <SectionHead
              eyebrow="Why Xeem exists"
              title={<>ERP was built for a world where software waits.</>}
            />
          </Reveal>
          <div className="s-about-copy">
            <Reveal>
              <p className="s-about-big">
                A person opens a form, remembers the step, types the data, and hopes the next person
                does the same. The system records what happened. It does not help make it happen.
              </p>
            </Reveal>
            <Reveal delay={70}>
              <p>
                That shape made sense when software could only store and display. It makes less
                sense now. Language models can read a request, plan steps, use tools, and explain a
                result. But an agent with access to payroll and the ledger needs more than a clever
                prompt. It needs limits, permissions, deterministic math, and a record.
              </p>
              <p>
                Xeem is the system around the agent. People, payroll, and accounting share one
                person record, one company tree, one ledger, and one audit trail. Agents work inside
                that structure with the same tools as your team. They bring the result to you, with
                the detail attached.
              </p>
              <p>
                We are building for any organisation, not only companies: a company, an NGO, a
                school, a charity, a partnership, a group. Any size. Any country. That is why
                country rules are data and the core does not know a country by name.
              </p>
            </Reveal>
          </div>
        </div>
      </section>

      <section className="s-section s-soft">
        <div className="s-wrap">
          <Reveal>
            <SectionHead
              eyebrow="What we believe"
              title={<>Eight rules we do not bend.</>}
              text="Product decisions are easy when the principles are clear. These are the ones we use when a shortcut looks tempting."
            />
          </Reveal>
          <div className="s-belief-grid">
            {beliefs.map((b, i) => (
              <Reveal key={b.n} delay={i * 40}>
                <div className="s-belief-card">
                  <div className="s-belief-top">
                    <span className="s-belief-n">{b.n}</span>
                    <span className="s-belief-ic">{b.icon}</span>
                  </div>
                  <h3>{b.t}</h3>
                  <p>{b.d}</p>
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
              eyebrow="How we build"
              title={
                <>
                  The framework is the product.
                  <br />
                  Packs are the content.
                </>
              }
              text="We do not fork the codebase for each customer, country, or industry. We make the core small and strong, then express variation as data that customers can inspect, edit, and test."
            />
            <ul className="s-check-list">
              <Check>
                <b>Fixed core.</b> People, money, time, documents, permissions, audit, and events.
                Deep, tested, and shared by every module.
              </Check>
              <Check>
                <b>Flexible layer.</b> Fields, rules, workflows, templates, chart of accounts, pay
                items, approval limits, and country packs are data.
              </Check>
              <Check>
                <b>Tests earn trust.</b> Payroll and tax math are deterministic. No pack installs
                without passing its test vectors. Every rule change can be checked.
              </Check>
              <Check>
                <b>The agent implements.</b> Setup and later changes are conversations that turn
                into configuration, shown to a person for approval.
              </Check>
            </ul>
            <Link href="/product" className="s-text-link">
              Explore the platform <span aria-hidden>→</span>
            </Link>
          </Reveal>
          <Reveal delay={90} className="s-split-art">
            <div className="s-about-board s-glass">
              <div className="s-setup-head">
                <span className="s-setup-dot" /> What we are building{" "}
                <span className="s-setup-org">Today</span>
              </div>
              <div className="s-about-fact">
                <span className="s-icon-badge">
                  <IconBooks width={19} height={19} />
                </span>
                <div>
                  <b>Finance and accounting</b>
                  <small>
                    Bills, invoices, ledger, close, reports, buying, stock, budgets, assets.
                  </small>
                </div>
              </div>
              <div className="s-about-fact">
                <span className="s-icon-badge">
                  <IconUsers width={19} height={19} />
                </span>
                <div>
                  <b>People and payroll</b>
                  <small>
                    Records, hiring, time, leave, reviews, payroll runs, payslips, remittance.
                  </small>
                </div>
              </div>
              <div className="s-about-fact">
                <span className="s-icon-badge">
                  <IconBot width={19} height={19} />
                </span>
                <div>
                  <b>Agents and controls</b>
                  <small>
                    Conversation, tools, approvals, guardrails, audit, and the waiting inbox.
                  </small>
                </div>
              </div>
              <div className="s-about-fact">
                <span className="s-icon-badge">
                  <IconSpark width={19} height={19} />
                </span>
                <div>
                  <b>Six country packs live</b>
                  <small>
                    United States, United Kingdom, The Gambia, Kenya, Nigeria, Tanzania.
                  </small>
                </div>
              </div>
              <span className="s-rule-foot">
                This is a real product with real limits. We list them plainly.
              </span>
            </div>
          </Reveal>
        </div>
      </section>

      <section className="s-section s-dark">
        <div className="s-dark-glow" aria-hidden />
        <div className="s-wrap">
          <Reveal>
            <SectionHead
              light
              eyebrow="What we do not do"
              title={<>Saying no is part of the product.</>}
              text="A system that tries to be everything is usually shallow at the things that matter. These are outside Xeem's scope at launch."
            />
          </Reveal>
          <div className="s-nope-grid">
            {[
              [
                "We do not move money.",
                "Xeem records payments, prepares runs and files, and posts to the ledger. Your bank releases funds.",
              ],
              [
                "We do not employ people for you.",
                "No employer-of-record service. Xeem gives you the system to run people where you employ them.",
              ],
              [
                "We do not file for you at scale.",
                "Xeem computes and reports. Submitting returns stays with you and your advisers.",
              ],
              [
                "We do not claim badges we have not earned.",
                "No audit certification badge is shown until an independent audit is complete.",
              ],
              [
                "We do not sell your data.",
                "No advertising, no data sales, no training public models on your private records.",
              ],
              [
                "We do not fake completeness.",
                "If a feature is not built, we say so and do not sell it.",
              ],
            ].map(([t, d], i) => (
              <Reveal key={t} delay={i * 50}>
                <div className="s-nope s-glass-dark">
                  <span className="s-nope-x" aria-hidden>
                    —
                  </span>
                  <h3>{t}</h3>
                  <p>{d}</p>
                </div>
              </Reveal>
            ))}
          </div>
        </div>
      </section>

      <section className="s-section">
        <div className="s-wrap s-about-end">
          <Reveal>
            <div className="s-about-quote">
              <span className="s-quote-mark" aria-hidden>
                “
              </span>
              <blockquote>
                Work done by agents. Approved by people. Every action on the record.
              </blockquote>
              <span className="s-quote-by">The shortest description of Xeem we know</span>
            </div>
          </Reveal>
          <Reveal delay={70} className="s-about-links">
            <Link href="/security" className="s-about-link">
              <b>Security &amp; trust</b>
              <span>
                How the controls work <i aria-hidden>→</i>
              </span>
            </Link>
            <Link href="/pricing" className="s-about-link">
              <b>Pricing</b>
              <span>
                How plans are scoped <i aria-hidden>→</i>
              </span>
            </Link>
            <Link href="/contact" className="s-about-link">
              <b>Contact</b>
              <span>
                Start a conversation <i aria-hidden>→</i>
              </span>
            </Link>
          </Reveal>
        </div>
      </section>

      <CtaBand
        title={<>Come see what we mean.</>}
        text="A workspace and a first drafted task will show you more than any page can. Start free, or ask us the hard questions."
      />
    </>
  );
}
