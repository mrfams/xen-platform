import type { Metadata } from "next";
import Link from "next/link";
import Reveal from "../../_components/Reveal";
import { CtaBand, Faq, PageHero, SectionHead, Check } from "../../_components/ui";
import {
  IconUser,
  IconShield,
  IconSearch,
  IconClock,
  IconSpark,
  IconScale,
  IconList,
  IconPay,
  IconLock,
  IconUnlock,
} from "../../../../lib/icons";

export const metadata: Metadata = {
  title: "People & HR — One record for every person",
  description:
    "Hiring, records, onboarding, time, leave, performance, and documents share one person record across Flow.",
};

const stages = [
  {
    k: "Hire",
    icon: <IconSearch width={20} height={20} />,
    t: "From pipeline to a signed offer.",
    d: "Jobs, candidates, interviews, scorecards, offers, talent pools, and referrals. An offer needs a different approver from the person who created it. Accept it, and Flow creates the person, employment, contract, and salary term in one transaction.",
    link: null,
  },
  {
    k: "Grow",
    icon: <IconSpark width={20} height={20} />,
    t: "Goals, reviews, and recognition that connect.",
    d: "Goals cascade from company to team to person, with a cycle and due date. Run review cycles with calibration. Recognise peers on a wall the team can see. Send anonymous scored surveys and see an eNPS that hides small groups to protect privacy.",
    link: null,
  },
  {
    k: "Work",
    icon: <IconClock width={20} height={20} />,
    t: "Shifts, time, and leave in one flow.",
    d: "Plan shifts from templates. Staff can request swaps, pickups, or drop-offs; another person decides. Clock punches keep method and place. Timesheets need approval before they can change pay. Leave balances track entitlement and carryover.",
    link: "/product/payroll",
  },
  {
    k: "Reward",
    icon: <IconPay width={20} height={20} />,
    t: "Benefits, pensions, loans, and pay.",
    d: "Keep benefit and pension records, garnishments, and staff loans on the person. Deductions flow into payroll where they belong. Signed contracts and documents attach to the record. Payslips are available to the employee.",
    link: "/product/finance",
  },
];

const record = [
  {
    t: "Dated from day one",
    d: "Employments, pay terms, roles, and changes carry effective dates. Flow shows the state on a date, not just the latest overwrite.",
  },
  {
    t: "One truth across modules",
    d: "HR, payroll, and finance read the same employee. A new hire does not need to be typed into three systems.",
  },
  {
    t: "History kept",
    d: "Corrections do not erase the past. You can see what changed, when, and by whom.",
  },
  {
    t: "Self-service, controlled",
    d: "Staff see their own pay, leave, documents, and bank-change status. They cannot see another person's private data.",
  },
  {
    t: "Sensitive fields masked",
    d: "Pay and private fields are hidden by role. Viewing sensitive fields is logged in the same transaction.",
  },
  {
    t: "Sensitive HR cases separate",
    d: "Cases have strict access: owner, admin, or an explicit grant. Every read is logged, and the agent is blocked.",
  },
];

export default function PeoplePage() {
  return (
    <>
      <PageHero
        eyebrow="People & HR"
        title={
          <>
            One record for every person.
            <br />
            From first hello to final payslip.
          </>
        }
        lede="Hiring, onboarding, time, leave, reviews, documents, and pay all use the same person record. No second database. No re-keying. No guessing which list is current."
        aside={
          <div className="s-people-hero s-glass">
            <div className="s-setup-head">
              <span className="s-setup-dot" /> People <span className="s-setup-org">18 active</span>
            </div>
            <div className="s-person-head">
              <span className="s-person-avatar">AO</span>
              <div>
                <b>Amara Okafor</b>
                <small>Finance Lead · Halcyon Studio · Kenya</small>
              </div>
              <span className="s-rule-status">Active</span>
            </div>
            <div className="s-person-tabs" aria-hidden>
              <span className="is-on">Overview</span>
              <span>Pay</span>
              <span>Time</span>
              <span>Leave</span>
              <span>Documents</span>
            </div>
            <div className="s-person-rows">
              <div>
                <span>Employment</span>
                <b>Since 3 Mar 2024 · Permanent</b>
              </div>
              <div>
                <span>Pay term</span>
                <b>KES 420,000 / month</b>
              </div>
              <div>
                <span>Leave balance</span>
                <b>14 days annual</b>
              </div>
              <div>
                <span>Next review</span>
                <b>Q1 2027</b>
              </div>
            </div>
            <span className="s-art-foot">One person · one record · every change dated</span>
          </div>
        }
      >
        <Link href="/signup" className="s-btn s-btn-ink s-btn-lg">
          Start free <span aria-hidden>→</span>
        </Link>
        <Link href="/product/payroll" className="s-btn s-btn-ghost s-btn-lg">
          See payroll
        </Link>
      </PageHero>

      <section className="s-section">
        <div className="s-wrap">
          <Reveal>
            <SectionHead
              eyebrow="The employee life cycle"
              title={<>Every stage. One person record.</>}
              text="People work does not stop at one module. Flow keeps the thread from the first interview to the next pay rise."
            />
          </Reveal>
          <div className="s-stage-grid">
            {stages.map((s, i) => (
              <Reveal key={s.k} delay={i * 65}>
                <div className="s-stage-card">
                  <div className="s-pillar-top">
                    <span className="s-icon-badge">{s.icon}</span>
                    <span className="s-module-kicker">{s.k}</span>
                  </div>
                  <h3>{s.t}</h3>
                  <p>{s.d}</p>
                  {s.link && (
                    <Link href={s.link} className="s-text-link">
                      Connected to {s.link.includes("payroll") ? "payroll" : "finance"}{" "}
                      <span aria-hidden>→</span>
                    </Link>
                  )}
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
              eyebrow="Core HR"
              title={<>A record that behaves like history.</>}
              text="People change roles, pay, teams, and names. Flow keeps the timeline instead of flattening it into one row that gets overwritten."
            />
            <ul className="s-check-list">
              <Check>
                <b>Person and employment separate.</b> One person can have more than one employment
                or contract over time.
              </Check>
              <Check>
                <b>Contracts stored as signed PDFs.</b> Upload the signed contract to the record.
                Native e-sign is not part of launch.
              </Check>
              <Check>
                <b>Organisation in one tree.</b> Company, division, department, team, and position.
                See who reports where.
              </Check>
              <Check>
                <b>Documents in the right place.</b> Contracts, letters, certificates, and IDs
                attach to the person and respect permissions.
              </Check>
            </ul>
            <Link href="/product" className="s-text-link">
              See the whole platform <span aria-hidden>→</span>
            </Link>
          </Reveal>
          <Reveal delay={90} className="s-split-art">
            <div className="s-record-board s-glass">
              <div className="s-setup-head">
                <span className="s-setup-dot" /> People record{" "}
                <span className="s-setup-org">History</span>
              </div>
              {[
                ["Dec 2026", "Promoted to Finance Lead", "Salary term updated · approved by owner"],
                ["Mar 2025", "Joined the Nairobi office", "Department changed · new cost centre"],
                ["Mar 2024", "Started as Accountant", "Permanent contract · 3-month probation"],
              ].map(([d, t, s]) => (
                <div key={d} className="s-history-row">
                  <span className="s-history-date">{d}</span>
                  <span className="s-history-dot" />
                  <div>
                    <b>{t}</b>
                    <small>{s}</small>
                  </div>
                </div>
              ))}
              <div className="s-entity-foot">
                <span>Every change keeps actor and time</span>
                <b>Complete ✓</b>
              </div>
            </div>
          </Reveal>
        </div>
      </section>

      <section className="s-section">
        <div className="s-wrap">
          <Reveal>
            <SectionHead
              eyebrow="Privacy by role"
              title={
                <>
                  People data is sensitive.
                  <br />
                  Treat it that way.
                </>
              }
              text="Not everyone needs to see every field. Flow masks what a role should not see, logs reads of sensitive fields, and keeps HR cases in a separate, narrower place."
            />
          </Reveal>
          <div className="s-core-grid">
            {record.map((c, i) => (
              <Reveal key={c.t} delay={i * 40}>
                <div className="s-core-item">
                  <span className="s-icon-badge">
                    {i === 5 ? (
                      <IconLock width={19} height={19} />
                    ) : i === 3 ? (
                      <IconUnlock width={19} height={19} />
                    ) : (
                      <IconUser width={19} height={19} />
                    )}
                  </span>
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
              eyebrow="Sensitive HR cases"
              title={<>Some things are not for the agent.</>}
              text="HR cases need strict access and a read log. The agent catalog has no HR case actions and no sensitive-read actions. That is deliberate."
            />
          </Reveal>
          <div className="s-guard-grid">
            {[
              {
                icon: <IconLock width={19} height={19} />,
                t: "Strict access",
                d: "Only the owner, an admin, or a person with an explicit grant can open an HR case. Permissions are checked in the service layer.",
              },
              {
                icon: <IconList width={19} height={19} />,
                t: "Reads are logged",
                d: "Every read of a sensitive case or field writes a read-log row in the same transaction. You can see who looked.",
              },
              {
                icon: <IconShield width={19} height={19} />,
                t: "Agent blocked",
                d: "Agents cannot open HR cases or read sensitive fields. They work in a narrow safe area for HR reads.",
              },
              {
                icon: <IconScale width={19} height={19} />,
                t: "Self sees own",
                d: "A person can see their own pay, leave, documents, and bank-change status. Another person's private data stays masked by role.",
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
              Read about security and audit <span aria-hidden>→</span>
            </Link>
          </div>
        </div>
      </section>

      <section className="s-section s-soft">
        <div className="s-wrap s-split s-split-rev">
          <Reveal delay={90} className="s-split-art">
            <div className="s-learning-card s-glass">
              <div className="s-setup-head">
                <span className="s-setup-dot" /> Training register{" "}
                <span className="s-setup-org">2026</span>
              </div>
              {[
                ["Fire safety refresher", "Required · due 31 Jan 2027", "14 / 18 complete"],
                ["Data protection basics", "Required · due 28 Feb 2027", "11 / 18 complete"],
                ["First-time manager", "Optional · 2 seats open", "3 enrolled"],
              ].map(([t, m, s]) => (
                <div key={t} className="s-training-row">
                  <div>
                    <b>{t}</b>
                    <small>{m}</small>
                  </div>
                  <span>{s}</span>
                </div>
              ))}
              <span className="s-rule-foot">
                Courses, enrolments, requirements, completion, and skills with expiry dates.
              </span>
            </div>
          </Reveal>
          <Reveal className="s-split-copy">
            <SectionHead
              eyebrow="Learning and skills"
              title={<>Know who is trained, and what expires next.</>}
              text="Keep a training register with courses, enrolments, required flags, due dates, validity, and skills that expire. See who has completed and who still needs a seat."
            />
            <ul className="s-check-list">
              <Check>
                <b>Courses and requirements.</b> Mark a course as required, set a due date and
                validity, and track enrolment against completion.
              </Check>
              <Check>
                <b>Skills with expiry.</b> Keep certificates and licences with expiry dates so a
                lapsed skill is visible.
              </Check>
              <Check>
                <b>An honest limit.</b> At launch Flow is a training register, not a course player.
                It does not play SCORM or xAPI packages or score lessons.
              </Check>
              <Check>
                <b>Grow with the record.</b> Completion and skills sit on the same person record as
                role, review, and payroll.
              </Check>
            </ul>
            <Link href="/signup" className="s-text-link">
              Open your workspace <span aria-hidden>→</span>
            </Link>
          </Reveal>
        </div>
      </section>

      <Faq
        title={<>Questions about people and HR.</>}
        items={[
          {
            q: "Does Flow support hiring from job to offer?",
            a: (
              <p>
                Yes. Jobs, candidates, interviews, scorecards, talent pools, and referrals are in
                one pipeline. Offers use maker-checker: a different person must approve. Hiring from
                an accepted offer creates the person, employment, contract, and salary term
                together.
              </p>
            ),
          },
          {
            q: "Can employees manage their own details?",
            a: (
              <p>
                Yes. Staff have an employee view for payslips, leave, documents, and bank-change
                requests. A bank change does not silently overwrite pay details; it follows your
                approval flow.
              </p>
            ),
          },
          {
            q: "How are sensitive HR cases handled?",
            a: (
              <p>
                HR cases are separate and strictly controlled. Access needs the owner, admin, or an
                explicit grant. Every read is logged. The agent has no HR case actions and cannot
                read sensitive fields.
              </p>
            ),
          },
          {
            q: "Does Flow support shift workers?",
            a: (
              <p>
                Yes. Shifts and templates, swap/pickup/drop requests decided by another person,
                clock punches with method and place, timesheet approval, and an overtime rule are
                all supported. Approved time feeds payroll.
              </p>
            ),
          },
          {
            q: "Is there a native mobile app?",
            a: (
              <p>
                Flow runs in the browser and is designed to work on phones and tablets. Native iOS
                and Android apps are not part of launch. The employee view and approvals work in a
                mobile browser.
              </p>
            ),
          },
          {
            q: "Are there survey benchmarks from other companies?",
            a: (
              <p>
                Not at launch. Flow scores your own engagement surveys and computes eNPS, hiding
                small groups so people cannot be identified. External benchmark data is a later
                addition.
              </p>
            ),
          },
        ]}
      />
      <CtaBand
        title={<>Give every person one record they can trust.</>}
        text="Start with your team list. Add hiring, time, leave, and payroll as you grow, all on the same record."
      />
    </>
  );
}
