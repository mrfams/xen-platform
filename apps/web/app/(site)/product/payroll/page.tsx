import type { Metadata } from "next";
import Link from "next/link";
import Reveal from "../../_components/Reveal";
import { CtaBand, Faq, PageHero, SectionHead, Check } from "../../_components/ui";
import {
  IconPay,
  IconClock,
  IconUsers,
  IconShield,
  IconScale,
  IconPaperclip,
  IconList,
  IconAlert,
  IconChart,
} from "../../../../lib/icons";

export const metadata: Metadata = {
  title: "Payroll — Pay runs you can prove",
  description:
    "Run payroll with country rules as tested, dated data. Pay runs, payslips, remittance, calendars, and time in one place.",
};

const lifecycle = [
  {
    n: "01",
    t: "Draft",
    d: "Choose the pay group, period, and pay date. Xeem pulls active people and their dated pay terms.",
  },
  {
    n: "02",
    t: "Calculate",
    d: "Statutory lines run in order through bounded, tested expressions. Gross, deductions, net, and employer cost are computed.",
  },
  {
    n: "03",
    t: "Approve",
    d: "A person checks the run, the flags, and the reconciliation. The submitter cannot approve their own run.",
  },
  {
    n: "04",
    t: "Post",
    d: "Payroll posts to the ledger with balanced debits and credits and payable accounts for each authority.",
  },
  {
    n: "05",
    t: "Pay",
    d: "Prepare the payment file or run, record the reference, and mark the run paid. Payslips are ready for staff.",
  },
];

const packs = [
  { code: "US", name: "United States", cur: "USD", note: "Federal tax, FICA, FUTA" },
  { code: "GB", name: "United Kingdom", cur: "GBP", note: "PAYE and National Insurance" },
  { code: "GM", name: "The Gambia", cur: "GMD", note: "PAYE and social security" },
  { code: "KE", name: "Kenya", cur: "KES", note: "PAYE, NSSF, SHIF, Housing Levy" },
  { code: "NG", name: "Nigeria", cur: "NGN", note: "PAYE and statutory contributions" },
  { code: "TZ", name: "Tanzania", cur: "TZS", note: "PAYE and statutory contributions" },
];

const payFeatures = [
  {
    icon: <IconPay width={19} height={19} />,
    t: "Every kind of run",
    d: "Regular, off-cycle, bonus, and retro runs. Correct or void a run without deleting history.",
  },
  {
    icon: <IconPaperclip width={19} height={19} />,
    t: "Payslips from a template",
    d: "A payslip renders from the company template with every statutory line. It is ready to send and keep.",
  },
  {
    icon: <IconList width={19} height={19} />,
    t: "Remittance by authority",
    d: "Each statutory amount lands in its own payable account, so remittance reports tie back to payslip rows.",
  },
  {
    icon: <IconClock width={19} height={19} />,
    t: "A payroll calendar",
    d: "Cut-off, approval deadline, and pay date are visible, with upcoming runs and reminders.",
  },
  {
    icon: <IconAlert width={19} height={19} />,
    t: "Anomaly checks",
    d: "Xeem flags unusual changes, missing data, and mismatches before approval. You decide what is real.",
  },
  {
    icon: <IconChart width={19} height={19} />,
    t: "Reconciliation",
    d: "Compare the run to the prior period, check cost by department and cost centre, and tie to the ledger.",
  },
];

export default function PayrollPage() {
  return (
    <>
      <PageHero
        eyebrow="Payroll"
        title={<>Payroll that shows its proof.</>}
        lede="Run pay on real rules, not hidden code. Country packs are dated data with sources and test cases. Every run moves from draft to paid with a person at the gate, and every number stays tied to its line."
        aside={
          <div className="s-pay-hero s-glass">
            <div className="s-setup-head">
              <span className="s-setup-dot" /> Pay run · December 2026{" "}
              <span className="s-setup-org">Draft</span>
            </div>
            <div className="s-pay-amount">
              <small>Net pay for 18 people</small>
              <b>KES 7,062,200</b>
              <span>Gross KES 8,920,000 · Employer cost KES 9,248,200</span>
            </div>
            <div className="s-pay-lines">
              <div>
                <span>PAYE</span>
                <b>KES 1,284,300</b>
              </div>
              <div>
                <span>NSSF (employee)</span>
                <b>KES 194,400</b>
              </div>
              <div>
                <span>SHIF</span>
                <b>KES 245,300</b>
              </div>
              <div>
                <span>Housing Levy</span>
                <b>KES 133,800</b>
              </div>
            </div>
            <div className="s-pay-flags">
              <span>
                <IconAlert width={13} height={13} /> 2 items to review
              </span>
              <span className="s-rule-status">Balanced ✓</span>
            </div>
            <div className="s-fin-actions">
              <span className="s-art-btn is-dark">Review pay run</span>
              <span className="s-art-btn">Why these numbers?</span>
            </div>
          </div>
        }
      >
        <Link href="/signup" className="s-btn s-btn-ink s-btn-lg">
          Start free <span aria-hidden>→</span>
        </Link>
        <Link href="/contact" className="s-btn s-btn-ghost s-btn-lg">
          Talk to us
        </Link>
      </PageHero>

      <section className="s-section s-soft">
        <div className="s-wrap">
          <Reveal>
            <SectionHead
              eyebrow="The pay run"
              title={<>Five steps. No mystery.</>}
              text="A run has a clear state at every point. You can see what has been calculated, who approved it, and what posted to the books."
            />
          </Reveal>
          <div className="s-life-grid">
            {lifecycle.map((s, i) => (
              <Reveal key={s.n} delay={i * 50}>
                <div className="s-life-card">
                  <span className="s-step-n">{s.n}</span>
                  <h3>{s.t}</h3>
                  <p>{s.d}</p>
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
              eyebrow="Country packs"
              title={
                <>
                  A country is a data file.
                  <br />
                  Not a code branch.
                </>
              }
              text="Tax bands, levies, allowances, and statutory lines differ by country and change by year. Xeem keeps each pack as dated, versioned data with its source and test vectors."
            />
            <ul className="s-check-list">
              <Check>
                <b>Ordered statutory lines.</b> NSSF, SHIF, and Housing Levy can come before PAYE.
                The order is data, not a special case.
              </Check>
              <Check>
                <b>Each line knows its rules.</b> Base, expression, employee or employer side,
                whether it reduces taxable pay, payslip label, and liability account.
              </Check>
              <Check>
                <b>Tests before install.</b> A pack must pass every test vector before it installs.
                A new rule starts as a draft until a person signs it.
              </Check>
              <Check>
                <b>Customer edits stay yours.</b> A pack update adds rows; it does not silently
                overwrite your changes.
              </Check>
            </ul>
            <Link href="/product/agents" className="s-text-link">
              Let the agent prepare a rule for approval <span aria-hidden>→</span>
            </Link>
          </Reveal>
          <Reveal delay={90} className="s-split-art">
            <div className="s-pack-card s-glass">
              <div className="s-setup-head">
                <span className="s-setup-dot" /> Country pack{" "}
                <span className="s-setup-org">Kenya · 2026</span>
              </div>
              <div className="s-pack-stat">
                <span className="s-pack-flag">KE</span>
                <div>
                  <b>Kenya (2026)</b>
                  <small>Effective 1 Feb 2026 · verified source on file</small>
                </div>
                <span className="s-rule-status">Installed</span>
              </div>
              <div className="s-pack-lines">
                {[
                  ["NSSF", "Employee · 6% up to a cap"],
                  ["SHIF", "Employee · 2.75%"],
                  ["Housing Levy", "Employee + employer · 1.5%"],
                  ["PAYE", "Bands after relief"],
                  ["NITA", "Employer levy"],
                ].map(([n, d]) => (
                  <div key={n}>
                    <span className="s-pack-line-n">{n}</span>
                    <span>{d}</span>
                    <b>✓</b>
                  </div>
                ))}
              </div>
              <div className="s-pack-tests">
                <b>Test vectors</b>
                <span>All passing</span>
              </div>
              <span className="s-rule-foot">
                Editable in Settings. Changes are versioned and tested.
              </span>
            </div>
          </Reveal>
        </div>
      </section>

      <section className="s-section s-soft">
        <div className="s-wrap">
          <Reveal>
            <SectionHead
              eyebrow="Payroll workspace"
              title={<>Everything the run touches.</>}
              text="Payroll is not only a calculation. It is a calendar, a set of documents, a remittance, and a posting to the books."
            />
          </Reveal>
          <div className="s-pay-grid">
            {payFeatures.map((f, i) => (
              <Reveal key={f.t} delay={i * 40}>
                <div className="s-core-item">
                  <span className="s-icon-badge">{f.icon}</span>
                  <div>
                    <h3>{f.t}</h3>
                    <p>{f.d}</p>
                  </div>
                </div>
              </Reveal>
            ))}
          </div>
          <div className="s-country-strip">
            <span className="s-sector-label">Country packs live today</span>
            <div className="s-country-list">
              {packs.map((p) => (
                <div key={p.code} className="s-country-pill">
                  <b>{p.code}</b>
                  <span>
                    <strong>{p.name}</strong>
                    <small>
                      {p.cur} · {p.note}
                    </small>
                  </span>
                </div>
              ))}
            </div>
            <p className="s-fine">
              Need another country? Rules are data. A new pack can be added with its accounts,
              taxes, lines, and tests without changing the core.
            </p>
          </div>
        </div>
      </section>

      <section className="s-section">
        <div className="s-wrap s-split s-split-rev">
          <Reveal delay={90} className="s-split-art">
            <div className="s-time-board s-glass">
              <div className="s-setup-head">
                <span className="s-setup-dot" /> Time to pay{" "}
                <span className="s-setup-org">December</span>
              </div>
              <div className="s-time-week" aria-hidden>
                {["M", "T", "W", "T", "F", "S", "S"].map((d, i) => (
                  <span key={i} className={i > 4 ? "is-off" : ""}>
                    {d}
                  </span>
                ))}
              </div>
              <div className="s-time-rows">
                <div>
                  <span className="s-win-act-ic">✓</span>
                  <span>
                    <b>Shifts published</b>
                    <small>Week 51 · 14 staff · 2 swap requests approved</small>
                  </span>
                  <b>42 h</b>
                </div>
                <div>
                  <span className="s-win-act-ic">✓</span>
                  <span>
                    <b>Clock punches imported</b>
                    <small>Method and place kept with each punch</small>
                  </span>
                  <b>38 h</b>
                </div>
                <div>
                  <span className="s-win-act-ic">!</span>
                  <span>
                    <b>Timesheet ready</b>
                    <small>Approved time feeds this pay run</small>
                  </span>
                  <b>40 h</b>
                </div>
              </div>
              <div className="s-time-rule">
                <span>Overtime rule</span>
                <b>After 9 pm · 1.5× · tested</b>
              </div>
              <span className="s-rule-foot">Only approved time changes pay.</span>
            </div>
          </Reveal>
          <Reveal className="s-split-copy">
            <SectionHead
              eyebrow="Time and attendance"
              title={<>Hours worked become pay, with a gate in between.</>}
              text="Shifts, clock punches, swap and pickup requests, timesheets, leave, and pay all use one employee record. Approved time entries are what the pay run reads."
            />
            <ul className="s-check-list">
              <Check>
                <b>Shifts and requests.</b> Publish rosters, let staff request swaps or pickups, and
                have a different person decide.
              </Check>
              <Check>
                <b>Clock with context.</b> Each punch keeps the method and place. A late rule can be
                set per tenant.
              </Check>
              <Check>
                <b>Timesheets control pay.</b> The person who submits a timesheet cannot approve it.
                Only approved time flows into payroll.
              </Check>
              <Check>
                <b>Leave in the same place.</b> Leave kinds, balances, entitlements, carryover, and
                requests sit beside pay.
              </Check>
            </ul>
            <Link href="/product/people" className="s-text-link">
              See people and HR <span aria-hidden>→</span>
            </Link>
          </Reveal>
        </div>
      </section>

      <section className="s-section s-dark">
        <div className="s-dark-glow" aria-hidden />
        <div className="s-wrap">
          <Reveal>
            <SectionHead
              light
              eyebrow="The honest bits"
              title={<>What Xeem does. And what stays with you.</>}
              text="Payroll touches the law and people's livelihoods. We would rather be clear than impressive."
            />
          </Reveal>
          <div className="s-guard-grid">
            {[
              {
                icon: <IconScale width={19} height={19} />,
                t: "Calculates and records",
                d: "Xeem computes gross, statutory deductions, employer cost, net pay, and posts the payroll journal to the ledger.",
              },
              {
                icon: <IconPaperclip width={19} height={19} />,
                t: "Prepares files and reports",
                d: "Payslips, payment files, remittance, and filing-status views are ready for your bank, staff, and advisers.",
              },
              {
                icon: <IconShield width={19} height={19} />,
                t: "Does not move money or file for you",
                d: "Xeem is not a bank and does not file returns with tax authorities at launch. You pay from your own bank and file with your advisers.",
              },
              {
                icon: <IconUsers width={19} height={19} />,
                t: "No employer-of-record service",
                d: "Xeem does not employ people on your behalf in other countries. It gives you the system to run payroll where you employ people.",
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
            <Link href="/pricing" className="s-btn s-btn-outline-light">
              See plans and pricing <span aria-hidden>→</span>
            </Link>
          </div>
        </div>
      </section>

      <Faq
        title={<>Questions about payroll.</>}
        items={[
          {
            q: "Can Xeem run payroll in more than one country?",
            a: (
              <p>
                Yes. Country packs live today for the United States, United Kingdom, The Gambia,
                Kenya, Nigeria, and Tanzania. A group can run companies in different countries from
                one login. Each company uses the pack for its own country and pay date.
              </p>
            ),
          },
          {
            q: "How do I know the tax is right?",
            a: (
              <p>
                Rates, bands, caps, and statutory lines are stored in dated rule versions with their
                source. Every pack carries test vectors that must pass before it installs. A new
                rule starts as a draft until an accountable person signs it. Xeem calculates; your
                adviser signs off the rule.
              </p>
            ),
          },
          {
            q: "Does Xeem file statutory returns?",
            a: (
              <p>
                Xeem produces remittance reports, filing-status views, and return-ready figures from
                the payslip lines. It does not submit returns to authorities on your behalf at
                launch. You or your adviser file them.
              </p>
            ),
          },
          {
            q: "Can we pay staff by bank or mobile money?",
            a: (
              <p>
                Xeem prepares payment runs and payment files with references per employee. You
                settle the payment from your own bank or payment provider and record it in Xeem.
                Xeem does not move funds itself.
              </p>
            ),
          },
          {
            q: "What if we make a mistake in a paid run?",
            a: (
              <p>
                Paid runs are not deleted. Xeem supports correcting or voiding a run and creating a
                new run with a clear trail. The audit log keeps what changed and who approved it.
              </p>
            ),
          },
          {
            q: "Can staff see their own payslips?",
            a: (
              <p>
                Yes. The employee view shows a person their payslips, leave, documents, and
                bank-change requests. Sensitive fields stay masked by role, and each person sees
                only their own record.
              </p>
            ),
          },
        ]}
      />
      <CtaBand
        title={<>Run your next pay run with the proof attached.</>}
        text="Create a workspace, set your company and country, and prepare a draft run. Nothing posts until you approve it."
      />
    </>
  );
}
