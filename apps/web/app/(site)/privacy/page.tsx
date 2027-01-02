import type { Metadata } from "next";
import Link from "next/link";

export const metadata: Metadata = {
  title: "Privacy policy",
  description:
    "How Xeem collects, uses, shares, and protects personal data, and the choices and rights you have.",
};

const sections = [
  { id: "scope", h: "1. Scope" },
  { id: "roles", h: "2. Who is responsible" },
  { id: "collect", h: "3. What we collect" },
  { id: "use", h: "4. How we use it" },
  { id: "bases", h: "5. Legal bases" },
  { id: "sharing", h: "6. How we share it" },
  { id: "ai", h: "7. AI processing" },
  { id: "cookies", h: "8. Cookies and local storage" },
  { id: "retention", h: "9. How long we keep it" },
  { id: "security", h: "10. Security" },
  { id: "transfers", h: "11. International transfers" },
  { id: "rights", h: "12. Your rights" },
  { id: "children", h: "13. Children" },
  { id: "changes", h: "14. Changes" },
  { id: "contact", h: "15. Contact" },
];

export default function PrivacyPage() {
  return (
    <div className="s-legal">
      <div className="s-wrap">
        <div className="s-legal-head">
          <span className="s-eyebrow">
            <i aria-hidden />
            Legal
          </span>
          <h1 className="s-legal-title">Privacy policy</h1>
          <p className="s-lede">
            This policy explains how Xeem handles personal data when you visit our public pages,
            create a workspace, or use the service. It is written to be read, not hidden.
          </p>
          <span className="s-legal-date">Last updated: 16 December 2026</span>
        </div>
        <div className="s-legal-layout">
          <aside className="s-legal-toc" aria-label="On this page">
            <span>On this page</span>
            {sections.map((s) => (
              <a key={s.id} href={`#${s.id}`}>
                {s.h}
              </a>
            ))}
          </aside>
          <article className="s-legal-body">
            <section id="scope">
              <h2>1. Scope</h2>
              <p>
                This policy covers the Xeem website, the Xeem web application, and the services
                behind them (together, “Xeem”). It does not cover third-party sites or services that
                we do not control.
              </p>
              <p>
                Where your organisation uses Xeem to manage its staff and records, your organisation
                decides what data goes into its workspace and how it is used. Xeem processes that
                data on the organisation’s instructions.
              </p>
            </section>
            <section id="roles">
              <h2>2. Who is responsible</h2>
              <p>
                For data collected through our public pages, sign-up, sales conversations, and
                support, Xeem is the controller. For workspace data entered by an organisation and
                its users, Xeem is a processor acting on that organisation’s instructions, unless a
                signed agreement says otherwise.
              </p>
              <p>
                If you are an employee or candidate of an organisation that uses Xeem, please
                contact that organisation first about your data. We will help them respond.
              </p>
            </section>
            <section id="collect">
              <h2>3. What we collect</h2>
              <ul>
                <li>
                  <b>Account and workspace details:</b> your name, email address, password hash,
                  organisation name, country, currency, role, and sign-in settings such as
                  multi-factor authentication.
                </li>
                <li>
                  <b>Workspace data:</b> records your organisation puts into Xeem about people,
                  employment, pay, time, leave, invoices, bills, journals, documents, and settings.
                </li>
                <li>
                  <b>Agent content:</b> chat messages, files you upload, agent plans, tool calls,
                  pending actions, and approval decisions.
                </li>
                <li>
                  <b>Contact form details:</b> the name, email, organisation, topic, and message you
                  send us.
                </li>
                <li>
                  <b>Technical and security data:</b> IP address, request time, browser and device
                  information, audit and read-log entries, and error details needed to operate and
                  protect the service.
                </li>
                <li>
                  <b>Billing details:</b> if you enter a paid plan, invoice and payment records
                  needed to collect fees. We do not store full card numbers on our servers.
                </li>
              </ul>
            </section>
            <section id="use">
              <h2>4. How we use it</h2>
              <ul>
                <li>
                  Provide, run, and secure the service, including sign-in, permissions, tenant
                  isolation, backups, and audit trails.
                </li>
                <li>Run agent tasks you request, and show you the result for review.</li>
                <li>
                  Send service emails such as approval notifications, password resets, and payslip
                  delivery where enabled.
                </li>
                <li>Reply to contact requests, scope plans, and provide support.</li>
                <li>Diagnose errors, prevent abuse, and improve reliability.</li>
                <li>Meet legal, accounting, and reporting duties.</li>
              </ul>
              <p>
                We do not sell personal data. We do not use workspace data for advertising. We do
                not use your private workspace data to train public or shared AI models.
              </p>
            </section>
            <section id="bases">
              <h2>5. Legal bases</h2>
              <p>
                Where the law requires a legal basis, we rely on: performance of a contract
                (providing Xeem to you or your organisation); legitimate interests (securing the
                service, preventing abuse, improving the product, and responding to business
                enquiries); consent (where we ask for it, for example optional communications); and
                legal obligation (tax, accounting, and lawful requests).
              </p>
              <p>
                If you are a workspace user, your organisation is responsible for the legal basis on
                which it processes your data through Xeem.
              </p>
            </section>
            <section id="sharing">
              <h2>6. How we share it</h2>
              <p>We share data only as needed to run Xeem:</p>
              <ul>
                <li>
                  <b>Infrastructure providers:</b> cloud hosting, database, file storage, and
                  background job processing.
                </li>
                <li>
                  <b>Email providers:</b> to deliver service emails, payslips, and notifications.
                </li>
                <li>
                  <b>AI model providers:</b> to process chat messages, files, and agent tasks you
                  send. They receive only the content needed for the task and act under their terms
                  and data-processing commitments.
                </li>
                <li>
                  <b>Professional advisers:</b> auditors, lawyers, and accountants where needed and
                  bound by confidentiality.
                </li>
                <li>
                  <b>Authorities:</b> where the law requires disclosure, or to protect rights and
                  safety.
                </li>
                <li>
                  <b>Successor:</b> in a merger, acquisition, or sale of assets, subject to this
                  policy.
                </li>
              </ul>
              <p>
                Within your organisation, people see data according to their role and permissions.
                Sensitive fields are masked, and sensitive reads are logged.
              </p>
            </section>
            <section id="ai">
              <h2>7. AI processing</h2>
              <p>
                When you use Xeem agents, the text you send, the files you attach, and the records
                the agent reads under your permissions may be sent to the AI model provider
                configured for the service. The model helps understand your request and plan steps.
                Money math and rule checks run in our own deterministic code, not in the model.
              </p>
              <p>
                Our AI providers process this content to return a result. We do not permit them to
                use your private workspace content to train public or shared models. Agent actions
                are recorded in the audit trail, and the agent cannot approve, post, or pay money.
              </p>
            </section>
            <section id="cookies">
              <h2>8. Cookies and local storage</h2>
              <p>
                Our public pages do not use advertising cookies or third-party analytics scripts.
                The application uses browser storage that is necessary to work:
              </p>
              <ul>
                <li>
                  <b>Session storage:</b> your sign-in token, refresh token, and tenant ID, stored
                  in local storage so you stay signed in.
                </li>
                <li>
                  <b>Preferences:</b> theme, sidebar state, and side-panel width stored in local
                  storage on your device.
                </li>
                <li>
                  <b>Cookies:</b> set only where needed for authentication, security, and load
                  balancing.
                </li>
              </ul>
              <p>
                You can clear this storage in your browser at any time. Clearing it signs you out
                and resets your preferences.
              </p>
            </section>
            <section id="retention">
              <h2>9. How long we keep it</h2>
              <p>
                We keep account and workspace data while the organisation’s workspace is active.
                After termination, we keep it for the export window in your agreement, then delete
                or anonymise it according to our schedule, unless the law requires a longer period.
              </p>
              <p>
                Audit and security logs are kept only as long as needed for security, dispute
                resolution, and legal duties. Contact form messages are kept for as long as needed
                to handle your request and any follow-up.
              </p>
            </section>
            <section id="security">
              <h2>10. Security</h2>
              <p>
                We use technical and organisational measures to protect data, including tenant
                isolation with row-level security, permissions checked in the service layer, hashed
                passwords, optional multi-factor authentication, transport encryption, audit
                logging, and restricted production access. You can read more on our{" "}
                <Link href="/security">security page</Link>.
              </p>
              <p>
                No system is perfectly secure. If a breach affects your personal data, we will
                notify you and the relevant authority where the law requires it.
              </p>
            </section>
            <section id="transfers">
              <h2>11. International transfers</h2>
              <p>
                Our providers may store or process data in countries other than yours. Where data
                moves across borders, we rely on the safeguards available under applicable law, such
                as standard contractual clauses in our provider agreements. You can ask us for more
                detail about the safeguards using the contact form.
              </p>
            </section>
            <section id="rights">
              <h2>12. Your rights</h2>
              <p>
                Depending on where you live, you may have the right to access your personal data,
                correct it, delete it, restrict or object to its processing, receive a portable
                copy, and withdraw consent where consent is the basis. You may also complain to your
                local data protection authority.
              </p>
              <p>
                To make a request, use our <Link href="/contact">contact form</Link> and choose
                “General question”. If your request concerns data in an organisation’s workspace, we
                will direct you to that organisation as the controller and help them respond. We may
                need to verify your identity before acting.
              </p>
            </section>
            <section id="children">
              <h2>13. Children</h2>
              <p>
                Xeem is a business service. It is not directed to children under 16, and we do not
                knowingly create accounts for them. If you believe a child has sent personal data to
                us, contact us and we will delete it.
              </p>
            </section>
            <section id="changes">
              <h2>14. Changes</h2>
              <p>
                We may update this policy when the service or the law changes. We will post the new
                version here with a new date. If a change is material, we will give notice in the
                product or by email before it takes effect.
              </p>
            </section>
            <section id="contact">
              <h2>15. Contact</h2>
              <p>
                Privacy questions or requests? Use our <Link href="/contact">contact form</Link> and
                choose “General question”. We reply on business days.
              </p>
            </section>
          </article>
        </div>
      </div>
    </div>
  );
}
