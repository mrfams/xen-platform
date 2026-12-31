import type { Metadata } from "next";
import Link from "next/link";
import Reveal from "../../_components/Reveal";
import { CtaBand, Faq, PageHero, SectionHead, Check } from "../../_components/ui";
import {
  IconShield,
  IconScale,
  IconSearch,
  IconList,
  IconPaperclip,
  IconBooks,
  IconPay,
  IconUsers,
  IconKey,
  IconAlert,
  IconPanel,
} from "../../../../lib/icons";

export const metadata: Metadata = {
  title: "Flow agents — Work done, then shown to you",
  description:
    "Flow agents read the record, use real tools, draft the work, and bring every change to a person for approval.",
};

const steps = [
  {
    n: "01",
    t: "You ask in plain words.",
    d: "“Prepare December payroll and flag anything unusual.” No menu to find. No report to build first. You can also attach a file or pick a task from the catalog.",
  },
  {
    n: "02",
    t: "Flow plans and reads.",
    d: "The agent checks your role, the access level for the chat, and the policy for each tool. It reads the records it needs and shows its steps as it goes.",
  },
  {
    n: "03",
    t: "The engine does the math.",
    d: "Payroll, tax, journals, and totals run in deterministic rules and tested code. The model never invents a number, a rate, or a balance.",
  },
  {
    n: "04",
    t: "You get a decision, not a wall of text.",
    d: "A short brief appears with the action. The full document opens in a side panel you can resize, expand, or close. Approve, reject, or ask for a change. Every action is written to the audit trail.",
  },
];

const tasks = [
  {
    icon: <IconPay width={19} height={19} />,
    t: "Payroll prep",
    d: "Draft a pay run, check for anomalies, explain a variance, and prepare payslips and remittance.",
  },
  {
    icon: <IconBooks width={19} height={19} />,
    t: "Books and bills",
    d: "Capture a bill, draft the entry, suggest an account, check for duplicates, and explain a balance.",
  },
  {
    icon: <IconUsers width={19} height={19} />,
    t: "People operations",
    d: "Add an employee, update a record, open a hiring pipeline, or prepare a review cycle.",
  },
  {
    icon: <IconSearch width={19} height={19} />,
    t: "Answers with sources",
    d: "Ask why a cost rose or which invoices are overdue. Flow answers from the real record, not from a guess.",
  },
  {
    icon: <IconScale width={19} height={19} />,
    t: "Rules and policies",
    d: "Describe a new overtime rule or approval limit. Flow writes it, tests it, and sends it for approval.",
  },
  {
    icon: <IconList width={19} height={19} />,
    t: "Records and clean-up",
    d: "Find the missing field, fix a bad record, or file a document where it belongs. Changes wait for your OK.",
  },
];

const never = [
  {
    icon: <IconShield width={19} height={19} />,
    t: "Approve, post, or pay money.",
    d: "The service layer refuses it. Even if a model tried, the call does not pass. A person with the right role must do it.",
  },
  {
    icon: <IconKey width={19} height={19} />,
    t: "Read outside your permissions.",
    d: "Sensitive HR cases are blocked from the agent. Sensitive fields are masked by role. HR reads go through a separate, narrow safe area.",
  },
  {
    icon: <IconScale width={19} height={19} />,
    t: "Decide an approval it submitted.",
    d: "Maker-checker applies to agents too. The submitter cannot approve. Separation of duties is part of the service, not a hint in a prompt.",
  },
  {
    icon: <IconAlert width={19} height={19} />,
    t: "Act without a trace.",
    d: "Every run, tool call, proposed change, approval, and rejection is recorded with the actor, time, and payload.",
  },
];

export default function AgentsPage() {
  return (
    <>
      <PageHero
        eyebrow="Flow agents"
        title={
          <>
            An agent that does the work,
            <br />
            then shows you how.
          </>
        }
        lede="Flow agents are not a chat box beside your data. They use the same tools, rules, and permissions as your team. They draft the result, show their steps, and wait for your decision."
        aside={
          <div className="s-agent-hero s-glass">
            <div className="s-setup-head">
              <span className="s-setup-dot" /> Chat · Auto mode{" "}
              <span className="s-setup-org">Audit trail on</span>
            </div>
            <div className="s-chat-bubble is-user">
              Post the bill from Meridian Print if it matches the purchase order.
            </div>
            <div className="s-chat-bubble is-agent">
              <span className="s-chat-name">Flow</span>
              <div className="s-chat-steps">
                <div>
                  <i>✓</i> Read bill INV-2041 and PO-0084
                </div>
                <div>
                  <i>✓</i> Matched vendor, lines, and total
                </div>
                <div>
                  <i>✓</i> Found the print expense account
                </div>
                <div>
                  <i>!</i> Posting needs a person
                </div>
              </div>
              <p>
                The bill matches the purchase order. It is ready to post, but I cannot post it for
                you.
              </p>
              <div className="s-chat-card">
                <div>
                  <b>Bill INV-2041</b>
                  <span>$4,830.00 · Meridian Print</span>
                </div>
                <span className="s-art-btn is-dark">Review and approve</span>
              </div>
            </div>
            <span className="s-chat-note">Drafted by Flow · waiting for a person</span>
          </div>
        }
      >
        <Link href="/signup" className="s-btn s-btn-ink s-btn-lg">
          Try Flow free <span aria-hidden>→</span>
        </Link>
        <Link href="/security" className="s-btn s-btn-ghost s-btn-lg">
          See the guardrails
        </Link>
      </PageHero>

      <section className="s-section">
        <div className="s-wrap">
          <Reveal>
            <SectionHead
              eyebrow="How a task runs"
              title={<>From a sentence to a recorded decision.</>}
              text="Every task follows the same path. You always know what the agent read, what it proposes, and who is allowed to say yes."
            />
          </Reveal>
          <div className="s-process-grid">
            {steps.map((s, i) => (
              <Reveal key={s.n} delay={i * 60}>
                <div className="s-process-card">
                  <span className="s-step-n">{s.n}</span>
                  <h3>{s.t}</h3>
                  <p>{s.d}</p>
                </div>
              </Reveal>
            ))}
          </div>
        </div>
      </section>

      <section className="s-section s-soft">
        <div className="s-wrap">
          <Reveal>
            <SectionHead
              eyebrow="Two levels of trust"
              title={<>You choose how much rope to give.</>}
              text="Access is set per chat, and policy limits are set per tenant and module. The safe default is simple: draft, then ask a person."
            />
          </Reveal>
          <div className="s-mode-grid">
            <Reveal>
              <div className="s-mode-card">
                <div className="s-mode-head">
                  <span className="s-mode-pill">Ask</span>
                  <span className="s-mode-sub">The safe default</span>
                </div>
                <h3>Stop before every change.</h3>
                <p>
                  Flow can read and prepare whatever your role allows. Before any write, a pending
                  action appears. Nothing changes until you approve it.
                </p>
                <ul className="s-check-list">
                  <Check>Every write shows an approval card</Check>
                  <Check>You see the tool, the arguments, and the effect</Check>
                  <Check>Approve or reject in the panel; the outcome is recorded</Check>
                </ul>
              </div>
            </Reveal>
            <Reveal delay={80}>
              <div className="s-mode-card is-dark">
                <div className="s-mode-head">
                  <span className="s-mode-pill is-light">Auto</span>
                  <span className="s-mode-sub is-light">Still has a judge</span>
                </div>
                <h3>Let clear work run. Stop the guesses.</h3>
                <p>
                  A safety judge checks each request against the action risk level and your policy.
                  Clear, low-risk drafts can proceed. Guessed or high-risk actions still come to a
                  person. Money actions always do.
                </p>
                <ul className="s-check-list is-light">
                  <Check>Risk level is declared by each tool</Check>
                  <Check>Policy limits: amount caps, allow-lists, working hours</Check>
                  <Check>Every auto action is logged and can be reviewed</Check>
                </ul>
              </div>
            </Reveal>
          </div>
          <p className="s-fine">
            If no judge model is configured, Flow takes the safe path: it asks before every write.
            It never skips the check.
          </p>
        </div>
      </section>

      <section className="s-section">
        <div className="s-wrap s-split">
          <Reveal className="s-split-copy">
            <SectionHead
              eyebrow="A workspace made for review"
              title={<>The detail opens beside the decision.</>}
              text="A one-line approval is not enough for a real bill or a pay run. Flow keeps the brief in the centre and opens the full item in a panel on the right."
            />
            <ul className="s-check-list">
              <Check>
                <b>Close it.</b> Keep the brief and chat; close the panel when you are done.
              </Check>
              <Check>
                <b>Resize it.</b> Drag the edge to fit the document. Flow remembers your width for
                that kind of item.
              </Check>
              <Check>
                <b>Expand it.</b> View a full invoice, pay run, or changed record at almost full
                width. Escape brings you back.
              </Check>
              <Check>
                <b>Come back later.</b> Closed does not mean lost. Reopen the review from the button
                on the brief.
              </Check>
            </ul>
            <Link href="/signup" className="s-text-link">
              See the workspace <span aria-hidden>→</span>
            </Link>
          </Reveal>
          <Reveal delay={90} className="s-split-art">
            <div className="s-panel-demo">
              <div className="s-panel-demo-centre">
                <span className="s-rule-tag">Waiting for you</span>
                <b>Bill INV-2041</b>
                <p>Meridian Print · $4,830.00 · Draft bill</p>
                <span className="s-panel-pill">Review and approve</span>
              </div>
              <div className="s-panel-demo-art s-glass">
                <div className="s-art-head">
                  <div>
                    <span className="s-art-kicker">Bill</span>
                    <b>INV-2041</b>
                  </div>
                  <span className="s-art-status">Draft</span>
                </div>
                <div className="s-art-lines">
                  <div>
                    <span>Brand print run</span>
                    <b>$3,400.00</b>
                  </div>
                  <div>
                    <span>Packaging &amp; delivery</span>
                    <b>$800.00</b>
                  </div>
                  <div>
                    <span>Sales tax (15%)</span>
                    <b>$630.00</b>
                  </div>
                </div>
                <div className="s-art-total">
                  <span>Total</span>
                  <b>$4,830.00</b>
                </div>
                <div className="s-art-actions">
                  <span className="s-art-btn is-dark">Approve bill</span>
                  <span className="s-art-btn">Ask Flow to change</span>
                </div>
                <span className="s-art-foot">
                  <IconPanel width={13} height={13} /> Drag edge to resize · Expand for full view
                </span>
              </div>
            </div>
          </Reveal>
        </div>
      </section>

      <section className="s-section s-soft">
        <div className="s-wrap">
          <Reveal>
            <SectionHead
              eyebrow="Real work, not demos"
              title={<>What teams ask Flow to do.</>}
              text="Every action in the catalog maps to a real service in Flow, with the same permissions and checks as the screen."
            />
          </Reveal>
          <div className="s-task-grid">
            {tasks.map((t, i) => (
              <Reveal key={t.t} delay={i * 45}>
                <div className="s-task-card">
                  <span className="s-icon-badge">{t.icon}</span>
                  <div>
                    <h3>{t.t}</h3>
                    <p>{t.d}</p>
                  </div>
                </div>
              </Reveal>
            ))}
          </div>
          <div className="s-flex-note">
            <span className="s-icon-badge">
              <IconPaperclip width={19} height={19} />
            </span>
            <p>
              <b>Files welcome.</b> Upload a bill, statement, contract, or spreadsheet in chat. Flow
              reads it, keeps it with the record, and tells you what it did.
            </p>
            <Link href="/product/finance" className="s-btn s-btn-ghost">
              Explore finance
            </Link>
          </div>
        </div>
      </section>

      <section className="s-section s-dark">
        <div className="s-dark-glow" aria-hidden />
        <div className="s-wrap">
          <Reveal>
            <SectionHead
              light
              eyebrow="The lines that do not move"
              title={<>What Flow will never let the agent do.</>}
              text="These are not settings a user can switch on. They are the shape of the system."
            />
          </Reveal>
          <div className="s-guard-grid">
            {never.map((g, i) => (
              <Reveal key={g.t} delay={i * 60}>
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
              Read the security page <span aria-hidden>→</span>
            </Link>
          </div>
        </div>
      </section>

      <Faq
        title={<>Questions about Flow agents.</>}
        items={[
          {
            q: "Is Flow agents just a chatbot on top of an ERP?",
            a: (
              <p>
                No. A chatbot answers questions. Flow agents run tasks inside the same service layer
                as your team: they call typed tools, read the records they are allowed to read, get
                numbers from the rules engine, and create pending actions that a person must
                approve. The agent has no private path to the data.
              </p>
            ),
          },
          {
            q: "How do I know it did not miss something?",
            a: (
              <p>
                You see the steps and the source records. It shows which people, bills, accounts, or
                periods it read. For payroll it flags anomalies and missing data before you review.
                Nothing is posted until you approve.
              </p>
            ),
          },
          {
            q: "What happens if I reject a change?",
            a: (
              <p>
                The pending action is rejected and recorded. Nothing is written to the business
                data. You can tell Flow what to change and it will prepare a new draft.
              </p>
            ),
          },
          {
            q: "Which AI model does Flow use?",
            a: (
              <p>
                The model is set by the server, not by each user. Flow supports several providers.
                The model handles language and planning; all money math, rules, and permissions run
                in tested code.
              </p>
            ),
          },
          {
            q: "Can the agent remember how we work?",
            a: (
              <p>
                Flow keeps workspace memory and chat history so it can follow your conventions.
                Memory is visible in settings, and you stay in control of what is kept.
              </p>
            ),
          },
          {
            q: "Can I use Flow without the agent?",
            a: (
              <p>
                Yes. Every module works through normal screens. The agent is an extra worker in the
                same workspace, not a replacement for the record or the controls.
              </p>
            ),
          },
        ]}
      />
      <CtaBand
        title={<>Give your team an agent with real limits.</>}
        text="Start a workspace. Ask for something small. See how Flow drafts it, shows its work, and waits for you."
      />
    </>
  );
}
