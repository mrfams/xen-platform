import type { Metadata } from "next";
import Link from "next/link";
import Reveal from "../../_components/Reveal";
import { CtaBand, Faq, PageHero, SectionHead, Check } from "../../_components/ui";
import {
  IconBooks,
  IconPay,
  IconChart,
  IconScale,
  IconGrid,
  IconList,
  IconPaperclip,
  IconShield,
  IconSpark,
  IconAlert,
  IconLock,
} from "../../../../lib/icons";

export const metadata: Metadata = {
  title: "Accounting & finance — Books that stay current",
  description:
    "Bills, invoices, payments, journals, close, and reports in one ledger. Multi-entity, multi-currency, and audit-ready.",
};

const areas = [
  {
    icon: <IconPaperclip width={20} height={20} />,
    k: "Payables",
    t: "Bills from capture to payment run.",
    d: "Capture a supplier bill from a file or photo. Xeem drafts the vendor, date, lines, tax, and total. Check for duplicates, route for approval, then record the payment and prepare the payment run.",
    points: [
      "Bill capture and duplicate checks",
      "AP policies and approval limits",
      "Payment runs and supplier records",
    ],
  },
  {
    icon: <IconPay width={20} height={20} />,
    k: "Receivables",
    t: "Invoices and follow-up without the spreadsheet.",
    d: "Create invoices, send recurring invoices, record payments, and set dunning levels for overdue balances. A customer ledger sits beside the rest of the books.",
    points: [
      "Invoices and recurring invoices",
      "Payments and customer balances",
      "Dunning levels and aging",
    ],
  },
  {
    icon: <IconBooks width={20} height={20} />,
    k: "The ledger",
    t: "One chart of accounts. Every entry balanced.",
    d: "Journals, opening balances, fiscal calendars, periods, and period locks. Each posting is written with its audit row in the same transaction. Money is integer cents.",
    points: ["Journals and trial balance", "Period close and lock", "Tax codes and VAT return"],
  },
];

const reports = [
  {
    t: "Profit and loss",
    d: "Revenue, cost of sales, and expenses for any period, with the entries behind every line.",
  },
  {
    t: "Balance sheet",
    d: "Assets, liabilities, and equity, tied to the ledger. No side spreadsheet to reconcile.",
  },
  { t: "Cash flow", d: "Where cash came from and where it went, built from the same postings." },
  { t: "Trial balance", d: "Every account with debits and credits. Filter by entity and period." },
  {
    t: "Consolidated trial balance",
    d: "Roll up several companies in a group, with intercompany balances visible.",
  },
  {
    t: "VAT return",
    d: "Compute output and input tax from coded transactions and produce the return view.",
  },
  {
    t: "Budgets vs actuals",
    d: "Set a budget by account or period and see how the real ledger compares.",
  },
  {
    t: "Audit report export",
    d: "Give a reviewer the trail: who changed what, when, and the values before and after.",
  },
];

export default function FinancePage() {
  return (
    <>
      <PageHero
        eyebrow="Accounting & finance"
        title={
          <>
            Books that stay current.
            <br />
            Numbers you can trace.
          </>
        }
        lede="From the first supplier bill to the final statement. Xeem keeps payables, receivables, the ledger, close, and reports in one place, with agents to draft the entry and people to approve it."
        aside={
          <div className="s-fin-hero s-glass">
            <div className="s-setup-head">
              <span className="s-setup-dot" /> Ledger · December 2026{" "}
              <span className="s-setup-org">Current</span>
            </div>
            <div className="s-fin-row">
              <span className="s-fin-ic">€</span>
              <div>
                <b>Bill INV-2041</b>
                <small>Meridian Print · Print &amp; packaging</small>
              </div>
              <span className="s-fin-amt">$4,830.00</span>
            </div>
            <div className="s-fin-row is-pending">
              <span className="s-fin-ic">↻</span>
              <div>
                <b>Draft journal</b>
                <small>Dr Print expense · Cr Accounts payable</small>
              </div>
              <span className="s-fin-tag">Needs OK</span>
            </div>
            <div className="s-fin-split">
              <div>
                <small>Debits</small>
                <b>$4,830.00</b>
              </div>
              <div>
                <small>Credits</small>
                <b>$4,830.00</b>
              </div>
              <div>
                <small>Difference</small>
                <b className="is-good">$0.00</b>
              </div>
            </div>
            <div className="s-fin-actions">
              <span className="s-art-btn is-dark">Approve and post</span>
              <span className="s-art-btn">Open bill</span>
            </div>
            <span className="s-art-foot">Approval, posting, and audit row commit together.</span>
          </div>
        }
      >
        <Link href="/signup" className="s-btn s-btn-ink s-btn-lg">
          Start free <span aria-hidden>→</span>
        </Link>
        <Link href="/product/agents" className="s-btn s-btn-ghost s-btn-lg">
          See agents at work
        </Link>
      </PageHero>

      <section className="s-section">
        <div className="s-wrap">
          <Reveal>
            <SectionHead
              eyebrow="The full cycle"
              title={<>From bill to close, in one ledger.</>}
              text="Most finance stacks join a billing tool, a bill tool, a spreadsheet, and a ledger. Xeem keeps the work and the record in the same place."
            />
          </Reveal>
          <div className="s-three">
            {areas.map((a, i) => (
              <Reveal key={a.k} delay={i * 70}>
                <div className="s-card s-area-card">
                  <span className="s-icon-badge">{a.icon}</span>
                  <span className="s-module-kicker">{a.k}</span>
                  <h3>{a.t}</h3>
                  <p>{a.d}</p>
                  <ul className="s-check-list is-compact">
                    {a.points.map((p) => (
                      <Check key={p}>{p}</Check>
                    ))}
                  </ul>
                </div>
              </Reveal>
            ))}
          </div>
          <Reveal>
            <div className="s-flow-band">
              <div className="s-flow-step">
                <span>01</span>
                <b>Capture</b>
                <small>Bill, invoice, expense, or statement</small>
              </div>
              <i aria-hidden>→</i>
              <div className="s-flow-step">
                <span>02</span>
                <b>Draft</b>
                <small>Agent proposes the entry and account</small>
              </div>
              <i aria-hidden>→</i>
              <div className="s-flow-step">
                <span>03</span>
                <b>Approve</b>
                <small>A person with the right limit decides</small>
              </div>
              <i aria-hidden>→</i>
              <div className="s-flow-step">
                <span>04</span>
                <b>Post and report</b>
                <small>Ledger, statements, and audit trail update</small>
              </div>
            </div>
          </Reveal>
        </div>
      </section>

      <section className="s-section s-soft">
        <div className="s-wrap">
          <Reveal>
            <SectionHead
              eyebrow="Reports"
              title={<>Reports that point back to the entry.</>}
              text="Every number is computed from the ledger. Open the line and see the journal, bill, or pay run behind it."
            />
          </Reveal>
          <div className="s-report-grid">
            {reports.map((r, i) => (
              <Reveal key={r.t} delay={i * 35}>
                <div className="s-report-card">
                  <span className="s-report-ic">
                    <IconChart width={17} height={17} />
                  </span>
                  <h3>{r.t}</h3>
                  <p>{r.d}</p>
                </div>
              </Reveal>
            ))}
          </div>
          <p className="s-fine">
            Reports are generated from posted records. Drafts and unapproved changes never change a
            statement.
          </p>
        </div>
      </section>

      <section className="s-section">
        <div className="s-wrap s-split">
          <Reveal className="s-split-copy">
            <SectionHead
              eyebrow="Multi-entity and multi-currency"
              title={
                <>
                  One group. Many companies.
                  <br />
                  One view.
                </>
              }
              text="Each legal entity keeps its own country, currency, chart of accounts, and fiscal calendar. Groups can consolidate in one trial balance, and intercompany positions stay visible."
            />
            <ul className="s-check-list">
              <Check>
                <b>Organisation tree.</b> Group, company, division, department, team, and position.
              </Check>
              <Check>
                <b>Each company has its own books.</b> Country rules and accounts follow the
                company, not one global setting.
              </Check>
              <Check>
                <b>Foreign currency.</b> Record in the transaction currency and run revaluation for
                period-end balances.
              </Check>
              <Check>
                <b>Group reporting.</b> A consolidated trial balance rolls the companies up without
                logging in and out.
              </Check>
            </ul>
          </Reveal>
          <Reveal delay={90} className="s-split-art">
            <div className="s-entity-card s-glass">
              <div className="s-setup-head">
                <span className="s-setup-dot" /> Group view{" "}
                <span className="s-setup-org">3 companies</span>
              </div>
              {[
                ["Halcyon Studio Ltd", "Kenya · KES", "$182,400"],
                ["Halcyon UK Ltd", "United Kingdom · GBP", "£64,180"],
                ["Halcyon Print Co.", "Nigeria · NGN", "₦41,900,000"],
              ].map(([n, m, v]) => (
                <div key={n} className="s-entity-row">
                  <span className="s-entity-flag">{n.slice(9, 10)}</span>
                  <div>
                    <b>{n}</b>
                    <small>{m}</small>
                  </div>
                  <strong>{v}</strong>
                </div>
              ))}
              <div className="s-entity-foot">
                <span>Consolidated trial balance</span>
                <b>Balanced ✓</b>
              </div>
            </div>
          </Reveal>
        </div>
      </section>

      <section className="s-section s-soft">
        <div className="s-wrap">
          <Reveal>
            <SectionHead
              eyebrow="Buying and stock"
              title={<>Control spend before it becomes a surprise.</>}
              text="Purchase orders, goods receipts, expenses, inventory items and moves, and budgets work with the same ledger and approvals."
            />
          </Reveal>
          <div className="s-two">
            {[
              {
                icon: <IconList width={19} height={19} />,
                t: "Purchase orders and receipts",
                d: "Raise a purchase order, record what arrived, and match the supplier bill to both. Three-way matching gives the approver the full story.",
              },
              {
                icon: <IconGrid width={19} height={19} />,
                t: "Stock that ties to the books",
                d: "Track items, warehouses, moves, and adjustments. Stock movements post to the ledger so the balance sheet matches the shelf.",
              },
              {
                icon: <IconPaperclip width={19} height={19} />,
                t: "Expenses and budgets",
                d: "Record staff expenses against the right account and cost centre. Set budgets and see actuals against them.",
              },
              {
                icon: <IconSpark width={19} height={19} />,
                t: "Fixed assets",
                d: "Keep an asset register with cost, useful life, and depreciation entries that post to the ledger.",
              },
            ].map((c, i) => (
              <Reveal key={c.t} delay={i * 55}>
                <div className="s-core-item">
                  <span className="s-icon-badge">{c.icon}</span>
                  <div>
                    <h3>{c.t}</h3>
                    <p>{c.d}</p>
                  </div>
                </div>
              </Reveal>
            ))}
          </div>
        </div>
      </section>

      <section className="s-section s-dark">
        <div className="s-dark-glow" aria-hidden />
        <div className="s-wrap">
          <Reveal>
            <SectionHead
              light
              eyebrow="Controls that hold"
              title={<>A clean audit trail is not an add-on.</>}
              text="Finance work is checked by people who were not there when it happened. Xeem is built for that reviewer."
            />
          </Reveal>
          <div className="s-guard-grid">
            {[
              {
                icon: <IconLock width={19} height={19} />,
                t: "Period locks",
                d: "Once a period is closed, posting paths fail closed. Unlocking is logged with a reason, time, and actor.",
              },
              {
                icon: <IconScale width={19} height={19} />,
                t: "Maker-checker",
                d: "The submitter cannot approve a bill, journal, or pay run. Approval limits decide who can.",
              },
              {
                icon: <IconShield width={19} height={19} />,
                t: "The agent cannot post or pay",
                d: "Xeem drafts entries and checks matches. Posting and payment stay with a person.",
              },
              {
                icon: <IconAlert width={19} height={19} />,
                t: "Duplicate and anomaly checks",
                d: "Possible duplicate bills and unusual amounts are surfaced before approval, not after payment.",
              },
            ].map((g, i) => (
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
              How Xeem protects the record <span aria-hidden>→</span>
            </Link>
          </div>
        </div>
      </section>

      <Faq
        title={<>Questions about finance in Xeem.</>}
        items={[
          {
            q: "Does Xeem connect to my bank?",
            a: (
              <p>
                Xeem imports bank statements from CSV files and helps you match transactions and
                reconcile accounts. Live bank feeds are not part of Xeem at launch. You stay in
                control of the file you upload.
              </p>
            ),
          },
          {
            q: "Can Xeem pay suppliers or move money?",
            a: (
              <p>
                No. Xeem records payments and prepares payment runs and files. It does not connect
                to your bank to move funds. Your team releases payments from your own bank.
              </p>
            ),
          },
          {
            q: "Does Xeem file my VAT or tax returns?",
            a: (
              <p>
                Xeem computes tax, tracks VAT, and produces return views and reports from the
                ledger. Filing with the authority is done by you or your adviser. Xeem does not act
                as your filing agent.
              </p>
            ),
          },
          {
            q: "How does Xeem handle several currencies?",
            a: (
              <p>
                Each company has a base currency. Transactions can be recorded in another currency,
                and period-end revaluation handles open foreign-currency balances. Group reports
                roll companies up in the group view.
              </p>
            ),
          },
          {
            q: "Can I import my existing books?",
            a: (
              <p>
                You can import your chart of accounts, opening balances, contacts, and records from
                CSV with a mapping step and a reject list. Every import is checked before it writes.
              </p>
            ),
          },
          {
            q: "Is every change reversible?",
            a: (
              <p>
                Drafts can be edited or discarded. Posted entries are corrected with reversing
                entries, not overwritten. History stays intact for the audit trail.
              </p>
            ),
          },
        ]}
      />
      <CtaBand
        title={<>Bring your books into the same place as your people.</>}
        text="Start a workspace, import your accounts, and see how a bill becomes a posted entry with a person in the middle."
      />
    </>
  );
}
