import type { Metadata } from "next";
import Link from "next/link";
import Reveal from "../_components/Reveal";
import { CtaBand, Faq, PageHero, SectionHead, Check } from "../_components/ui";
import {
  IconShield,
  IconKey,
  IconLock,
  IconScale,
  IconList,
  IconBot,
  IconAlert,
  IconCheck,
  IconSearch,
  IconClock,
} from "../../../lib/icons";

export const metadata: Metadata = {
  title: "Security & trust — Control you can inspect",
  description:
    "How Xeem protects data and keeps agents in bounds: tenant isolation with row-level security, service-layer permissions, MFA and SSO, audit trail, and human approval.",
};

const layers = [
  {
    icon: <IconLock width={20} height={20} />,
    k: "01 · Isolation",
    t: "Tenant isolation enforced by the database.",
    d: "Every tenant shares one schema, with tenant ID on every table. Postgres row-level security uses the tenant set for the request, so a missing filter in application code does not become a data leak.",
    points: [
      "Tenant ID on every table",
      "Row-level security in Postgres",
      "Database context set on each request",
    ],
  },
  {
    icon: <IconKey width={20} height={20} />,
    k: "02 · Identity",
    t: "Strong sign-in, without lock-in.",
    d: "Email and password with secure hashing, optional MFA with an authenticator app, and single sign-on through OIDC providers. Sessions can be refreshed, revoked, or revoked everywhere at once.",
    points: [
      "MFA enrollment and confirmation",
      "OIDC single sign-on",
      "Revoke all sessions on every device",
    ],
  },
  {
    icon: <IconShield width={20} height={20} />,
    k: "03 · Access",
    t: "Permissions checked in the service layer.",
    d: "Roles, module permissions, and explicit grants are enforced by the Go API on every request. Hiding a button in the browser is never a control. Sensitive fields are masked by role, and the person can always see their own.",
    points: [
      "Role and grant checks in the service",
      "Sensitive pay fields masked by role",
      "Sensitive reads logged in the same transaction",
    ],
  },
  {
    icon: <IconBot width={20} height={20} />,
    k: "04 · Agents",
    t: "Agents work inside hard limits.",
    d: "The agent uses the same tools and permissions as a person. It cannot approve, post, or pay money. Sensitive HR cases are blocked from its catalog. High-risk actions need a person, and a safety judge reviews Auto mode.",
    points: [
      "No approve, post, or pay actions",
      "HR cases and sensitive reads blocked",
      "Every run and tool call recorded",
    ],
  },
  {
    icon: <IconList width={20} height={20} />,
    k: "05 · Record",
    t: "A trail written with the change.",
    d: "Audit rows record the actor, time, before, and after in the same transaction as the business change. Period locks stop posting after close. Maker-checker stops a submitter from approving their own work.",
    points: [
      "Atomic audit writes",
      "Period and subledger locks",
      "Maker-checker on money and people actions",
    ],
  },
  {
    icon: <IconClock width={20} height={20} />,
    k: "06 · Operations",
    t: "Built to run without surprises.",
    d: "Secrets live in server settings, never in the browser or the repository. Health checks show whether parts are ready. Background jobs retry with backoff. Errors shown to users are plain; details stay in the admin log.",
    points: [
      "Secrets kept out of source",
      "Health, readiness, and go-live checks",
      "Plain user messages, detailed admin logs",
    ],
  },
];

const matrix = [
  [
    "Read records",
    "Runs at once inside your role and module permissions",
    "Sensitive HR cases blocked",
  ],
  [
    "Draft a change",
    "Creates a pending action; policy decides if approval is needed",
    "No direct write without a tool call",
  ],
  ["Approve a change", "Not allowed for the agent", "A person with the right role must approve"],
  [
    "Post to the ledger",
    "Not allowed for the agent",
    "A person posts; service layer refuses agent calls",
  ],
  [
    "Pay money or move funds",
    "Not allowed, and Xeem does not move funds",
    "A person records and settles outside Xeem",
  ],
  [
    "Read sensitive HR",
    "Blocked from the agent catalog",
    "Only a permitted person, with the read logged",
  ],
  ["Change a rule", "May draft and test a rule", "A person approves; the old version stays"],
];

export default function SecurityPage() {
  return (
    <>
      <PageHero
        eyebrow="Security & trust"
        title={<>Control you can inspect.</>}
        lede="Xeem holds payroll, people records, and the books. Trust is not a badge on a page. It is built into the database, the service layer, the agent's limits, and the trail every action leaves."
        aside={
          <div className="s-sec-hero s-glass">
            <div className="s-setup-head">
              <span className="s-setup-dot" /> Security at a glance{" "}
              <span className="s-setup-org">Built in</span>
            </div>
            {[
              ["Isolation", "Tenant ID + Postgres row-level security"],
              ["Access", "Roles, grants, and service-layer checks"],
              ["Sign-in", "Password, MFA, and SSO through OIDC"],
              ["Agent limits", "Cannot approve, post, or pay money"],
              ["Evidence", "Audit trail and sensitive read logs"],
            ].map(([k, v]) => (
              <div key={k} className="s-sec-row">
                <span>{k}</span>
                <b>{v}</b>
                <span className="s-sec-tick">
                  <IconCheck width={14} height={14} />
                </span>
              </div>
            ))}
            <span className="s-art-foot">
              Security review? Choose “Security review” in the contact form.
            </span>
          </div>
        }
      >
        <Link href="/contact?topic=security" className="s-btn s-btn-ink s-btn-lg">
          Start a security review <span aria-hidden>→</span>
        </Link>
        <Link href="/contact" className="s-btn s-btn-ghost s-btn-lg">
          Report a vulnerability
        </Link>
      </PageHero>

      <section className="s-section">
        <div className="s-wrap">
          <Reveal>
            <SectionHead
              eyebrow="Six layers"
              title={<>Defence where it counts.</>}
              text="Security is not one wall. It is many small decisions that each fail in the safe direction."
            />
          </Reveal>
          <div className="s-sec-grid">
            {layers.map((l, i) => (
              <Reveal key={l.k} delay={i * 50}>
                <div className="s-sec-card">
                  <div className="s-pillar-top">
                    <span className="s-icon-badge">{l.icon}</span>
                    <span className="s-module-kicker">{l.k}</span>
                  </div>
                  <h3>{l.t}</h3>
                  <p>{l.d}</p>
                  <ul className="s-check-list is-compact">
                    {l.points.map((p) => (
                      <Check key={p}>{p}</Check>
                    ))}
                  </ul>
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
              eyebrow="Agent controls"
              title={
                <>
                  What the agent may do.
                  <br />
                  What it may never do.
                </>
              }
              text="AI that touches money and people needs a narrow lane. This is the lane, written in the service layer and tested."
            />
          </Reveal>
          <div className="s-sec-table-wrap s-glass-dark">
            <table className="s-sec-table">
              <thead>
                <tr>
                  <th scope="col">Action</th>
                  <th scope="col">Agent capability</th>
                  <th scope="col">What stays with a person</th>
                </tr>
              </thead>
              <tbody>
                {matrix.map((r) => (
                  <tr key={r[0]}>
                    <th scope="row">{r[0]}</th>
                    <td>{r[1]}</td>
                    <td>{r[2]}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <p className="s-fine s-fine-light">
            Xeem computes pay, tax, and invoices and records the result. It does not connect to your
            bank to move funds or submit statutory filings on your behalf.
          </p>
        </div>
      </section>

      <section className="s-section s-soft">
        <div className="s-wrap s-split">
          <Reveal className="s-split-copy">
            <SectionHead
              eyebrow="Data protection"
              title={
                <>
                  Your data is yours.
                  <br />
                  We treat it that way.
                </>
              }
              text="Xeem processes your data to run the service you asked for. We do not sell it, use it for advertising, or train public models on your private records."
            />
            <ul className="s-check-list">
              <Check>
                <b>Encryption in transit.</b> Traffic between your browser and Xeem uses HTTPS/TLS.
                Traffic between services stays on private network paths you configure.
              </Check>
              <Check>
                <b>Secrets kept out of reach.</b> API keys, database credentials, and signing
                secrets live in server environment settings. They are never sent to the browser.
              </Check>
              <Check>
                <b>Least privilege by role.</b> People see what their role and grants allow.
                Sensitive fields are masked and reads are logged.
              </Check>
              <Check>
                <b>No ad trackers.</b> The public site uses no advertising scripts or third-party
                analytics. The app keeps only the browser storage it needs to work.
              </Check>
              <Check>
                <b>Clear retention and export.</b> Workspace owners can export records and ask for
                deletion under our <Link href="/privacy">privacy policy</Link>.
              </Check>
            </ul>
          </Reveal>
          <Reveal delay={90} className="s-split-art">
            <div className="s-trust-card s-glass">
              <span className="s-rule-tag">Trust status · December 2026</span>
              <h3>Honest about certification.</h3>
              <p>
                Xeem does not display a SOC 2, ISO 27001, or other audit badge that it has not
                earned. We are building the controls and evidence that those audits require. When an
                independent audit is complete, we will say exactly what was examined and make the
                report available under NDA.
              </p>
              <div className="s-trust-status">
                <div>
                  <span>Control design</span>
                  <b className="is-good">Built in</b>
                </div>
                <div>
                  <span>Independent audit</span>
                  <b className="is-wait">Not yet completed</b>
                </div>
                <div>
                  <span>Trust report</span>
                  <b className="is-wait">Publish when earned</b>
                </div>
              </div>
              <Link href="/contact?topic=security" className="s-btn s-btn-ink s-btn-sm">
                Ask a security question
              </Link>
            </div>
          </Reveal>
        </div>
      </section>

      <section className="s-section">
        <div className="s-wrap">
          <Reveal>
            <SectionHead
              eyebrow="Security reviews"
              title={<>Bring your questions. We will bring the details.</>}
              text="If you are evaluating Xeem for an organisation with a security review, we can work through your questionnaire, sign an NDA, and walk your team through the architecture."
            />
          </Reveal>
          <div className="s-three">
            {[
              {
                icon: <IconSearch width={19} height={19} />,
                t: "Architecture walkthrough",
                d: "See how browser, web app, Go API, agent service, and Postgres fit together, and where each control sits.",
              },
              {
                icon: <IconScale width={19} height={19} />,
                t: "Questionnaire and NDA",
                d: "Send your security questionnaire or standard DPA. We will answer plainly, including what is not yet done.",
              },
              {
                icon: <IconAlert width={19} height={19} />,
                t: "Responsible disclosure",
                d: "Found a vulnerability? Tell us through the contact form with topic Security review. We will confirm receipt and work with you on a fix.",
              },
            ].map((c, i) => (
              <Reveal key={c.t} delay={i * 65}>
                <div className="s-card s-value">
                  <span className="s-icon-badge">{c.icon}</span>
                  <h3>{c.t}</h3>
                  <p>{c.d}</p>
                </div>
              </Reveal>
            ))}
          </div>
        </div>
      </section>

      <section className="s-section s-soft">
        <div className="s-wrap s-split s-split-rev">
          <Reveal delay={80} className="s-split-art">
            <div className="s-access-card s-glass">
              <div className="s-setup-head">
                <span className="s-setup-dot" /> Roles and access{" "}
                <span className="s-setup-org">Service enforced</span>
              </div>
              <div className="s-access-table" aria-hidden>
                <div className="s-access-row is-head">
                  <span>Capability</span>
                  <span>Owner</span>
                  <span>Manager</span>
                  <span>Employee</span>
                </div>
                <div className="s-access-row">
                  <span>View own payslips</span>
                  <i>✓</i>
                  <i>✓</i>
                  <i>✓</i>
                </div>
                <div className="s-access-row">
                  <span>Approve bills</span>
                  <i>✓</i>
                  <i>limit</i>
                  <i>—</i>
                </div>
                <div className="s-access-row">
                  <span>Approve pay run</span>
                  <i>✓</i>
                  <i>✓</i>
                  <i>—</i>
                </div>
                <div className="s-access-row">
                  <span>Open HR case</span>
                  <i>✓</i>
                  <i>grant</i>
                  <i>—</i>
                </div>
                <div className="s-access-row">
                  <span>Manage API keys</span>
                  <i>✓</i>
                  <i>—</i>
                  <i>—</i>
                </div>
              </div>
              <span className="s-rule-foot">
                Illustrative role matrix. Your roles and grants can be configured.
              </span>
            </div>
          </Reveal>
          <Reveal className="s-split-copy">
            <SectionHead
              eyebrow="Built for accountability"
              title={<>Every yes has a name on it.</>}
              text="When a board, a funder, or an auditor asks who approved a payment or changed a salary, you should not need to guess. Xeem keeps the actor, the time, the old value, and the new one."
            />
            <ul className="s-check-list">
              <Check>
                <b>Maker-checker is real.</b> The person who submits cannot be the person who
                approves, on pay runs, bills, offers, custom records, and shift requests.
              </Check>
              <Check>
                <b>Period locks fail closed.</b> After close, posting paths refuse changes.
                Unlocking is recorded, not silent.
              </Check>
              <Check>
                <b>Sensitive reads leave a mark.</b> Looking at pay or a private HR case writes a
                read-log entry in the same transaction.
              </Check>
              <Check>
                <b>Agent actions are equal citizens.</b> Agent runs, tool calls, and pending actions
                are recorded like human actions. Undo where possible; never hide.
              </Check>
            </ul>
            <Link href="/product/agents" className="s-text-link">
              See how agents work inside the limits <span aria-hidden>→</span>
            </Link>
          </Reveal>
        </div>
      </section>

      <Faq
        title={<>Security questions.</>}
        items={[
          {
            q: "Is Xeem SOC 2 or ISO 27001 certified?",
            a: (
              <p>
                Not yet. We do not display a certification badge before an independent audit is
                complete. Xeem is designed with the controls those audits look for — access control,
                audit logging, tenant isolation, change management, and backup planning — and we
                will publish the scope and report when an audit is earned.
              </p>
            ),
          },
          {
            q: "How is one customer's data separated from another's?",
            a: (
              <p>
                Xeem uses one shared schema with tenant ID on every table, and Postgres row-level
                security enforces the boundary in the database. The request context sets the tenant,
                and the service layer also scopes every query.
              </p>
            ),
          },
          {
            q: "Can Xeem staff see my data?",
            a: (
              <p>
                Access to production is limited to the people who need it to run and support the
                service, under least privilege. We do not browse customer workspaces for our own
                purposes. Support access, where needed, follows your agreement.
              </p>
            ),
          },
          {
            q: "Is my data used to train AI models?",
            a: (
              <p>
                No. We do not use your private workspace data to train public or shared models. The
                agent sends only what a task needs to the configured AI provider, within the
                permissions of the user who asked.
              </p>
            ),
          },
          {
            q: "What happens if I leave Xeem?",
            a: (
              <p>
                Your data belongs to you. Export the records you need, including audit reports.
                Under our privacy policy you can ask for deletion of the workspace when your
                agreement ends, subject to legal retention duties.
              </p>
            ),
          },
          {
            q: "How do I report a security issue?",
            a: (
              <p>
                Use the <Link href="/contact?topic=security">contact form</Link> and choose
                “Security review”. Include the steps to reproduce and do not access data that is not
                yours. We will confirm receipt and work with you on a fix.
              </p>
            ),
          },
        ]}
      />
      <CtaBand
        title={<>Put control where the work happens.</>}
        text="Start a workspace and test the limits for yourself, or send your security team to us. We will answer plainly."
        primaryLabel="Start free"
        secondaryLabel="Start a security review"
        secondaryHref="/contact?topic=security"
      />
    </>
  );
}
