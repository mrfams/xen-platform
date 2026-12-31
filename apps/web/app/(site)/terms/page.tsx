import type { Metadata } from "next";
import Link from "next/link";

export const metadata: Metadata = {
  title: "Terms of service",
  description:
    "The terms that govern use of Flow: accounts, acceptable use, customer data, AI agents, fees, and liability.",
};

const sections = [
  { id: "agreement", h: "1. Agreement" },
  { id: "accounts", h: "2. Accounts and access" },
  { id: "use", h: "3. Acceptable use" },
  { id: "data", h: "4. Your data" },
  { id: "agents", h: "5. AI agents and human approval" },
  { id: "fees", h: "6. Plans, fees, and billing" },
  { id: "third-party", h: "7. Third-party services" },
  { id: "ip", h: "8. Intellectual property" },
  { id: "confidentiality", h: "9. Confidentiality" },
  { id: "availability", h: "10. Availability and changes" },
  { id: "termination", h: "11. Suspension and termination" },
  { id: "disclaimers", h: "12. Disclaimers" },
  { id: "liability", h: "13. Limitation of liability" },
  { id: "general", h: "14. General" },
  { id: "contact", h: "15. Contact" },
];

export default function TermsPage() {
  return (
    <div className="s-legal">
      <div className="s-wrap">
        <div className="s-legal-head">
          <span className="s-eyebrow">
            <i aria-hidden />
            Legal
          </span>
          <h1 className="s-legal-title">Terms of service</h1>
          <p className="s-lede">
            These terms govern your use of Flow. If your organisation has signed an order form or
            master agreement with us, that agreement controls where it differs from these terms.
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
            <section id="agreement">
              <h2>1. Agreement</h2>
              <p>
                Flow is a software service for people, payroll, and accounting, operated by the Flow
                team (“Flow”, “we”, “us”). By creating a workspace, signing in, or using the
                service, you agree to these terms on behalf of yourself and the organisation you
                represent. If you do not have authority to bind that organisation, do not use Flow.
              </p>
              <p>
                We may update these terms when the service or the law changes. If a change is
                material, we will give notice in the product or by email before it takes effect.
                Continuing to use Flow after the effective date means you accept the updated terms.
              </p>
            </section>
            <section id="accounts">
              <h2>2. Accounts and access</h2>
              <p>
                You need an account to use Flow. Give accurate information when you create a
                workspace, keep your sign-in details secure, and use multi-factor authentication
                where it is available. You are responsible for activity under your account and for
                the roles and permissions you give to other users.
              </p>
              <p>
                You must tell us promptly if you believe an account has been accessed without
                permission. We may suspend an account where we reasonably believe it is compromised,
                or where use threatens the security or integrity of the service.
              </p>
            </section>
            <section id="use">
              <h2>3. Acceptable use</h2>
              <p>
                You may use Flow to run your organisation’s people, payroll, and accounting work.
                You must not:
              </p>
              <ul>
                <li>
                  use Flow to break the law, infringe the rights of others, or process data you are
                  not allowed to process;
                </li>
                <li>try to gain access to another tenant, user, or system without permission;</li>
                <li>
                  probe, scan, overload, or disrupt the service, except as part of a responsible
                  disclosure coordinated with us;
                </li>
                <li>
                  reverse engineer the service, or use it to build a competing product from our
                  non-public materials;
                </li>
                <li>
                  upload malicious code, or use the agent to send spam or to automate unlawful acts.
                </li>
              </ul>
              <p>
                You are responsible for the accuracy and legality of the data you enter and for the
                decisions you make based on it.
              </p>
            </section>
            <section id="data">
              <h2>4. Your data</h2>
              <p>
                You keep ownership of the data you put into Flow and the records the service creates
                for your organisation. You give us permission to host, process, and display that
                data only as needed to provide, secure, and support the service, and as described in
                our <Link href="/privacy">privacy policy</Link>.
              </p>
              <p>
                We do not sell your data, use it for advertising, or use your private workspace data
                to train public or shared AI models. You are responsible for having a lawful basis
                to process personal data about your staff, candidates, customers, and suppliers.
              </p>
              <p>
                On termination, you may export your records during the period stated in your
                agreement. We will delete or anonymise workspace data according to our retention
                schedule, unless we must keep it to meet a legal duty.
              </p>
            </section>
            <section id="agents">
              <h2>5. AI agents and human approval</h2>
              <p>
                Flow includes AI agents that can read records, plan steps, and draft changes. AI
                outputs can be incomplete or wrong. You must review an agent’s proposal before you
                approve it.
              </p>
              <p>
                We design Flow so the agent cannot approve, post, or pay money, and so that money
                math runs in deterministic rules rather than the language model. These limits are
                enforced in the service layer. They are not a guarantee that every calculation or
                rule you configure is correct for your circumstances. You remain responsible for
                your tax, payroll, and accounting positions, and for having a qualified person
                review them.
              </p>
              <p>
                Flow does not provide legal, tax, or accounting advice. Country packs and rule
                templates are tools that you or your adviser must check and adopt.
              </p>
            </section>
            <section id="fees">
              <h2>6. Plans, fees, and billing</h2>
              <p>
                You can create a workspace and set up an organisation at no charge. Paid plans,
                fees, billing periods, and any limits are set out in a written quote or order form
                that you accept. You agree to pay the fees stated there in the currency and on the
                terms stated there.
              </p>
              <p>
                We may change prices for a future billing period by giving reasonable advance
                notice. If you do not agree to a price change, you may stop using the paid plan
                before it takes effect. Fees already paid for a period are not refundable unless the
                agreement says otherwise or applicable law requires it.
              </p>
            </section>
            <section id="third-party">
              <h2>7. Third-party services</h2>
              <p>
                Flow relies on service providers for hosting, database, email, file storage, and AI
                model processing. Our <Link href="/privacy">privacy policy</Link> describes these
                categories. If you connect a third-party service or choose a configuration that
                sends data to it, that service’s terms and privacy policy apply to its processing.
              </p>
              <p>
                We are not responsible for third-party services you choose to use, but we remain
                responsible for our own providers’ processing carried out on our behalf.
              </p>
            </section>
            <section id="ip">
              <h2>8. Intellectual property</h2>
              <p>
                Flow, its software, design, documentation, and templates are owned by us or our
                licensors. We give you a limited, non-exclusive, non-transferable right to use the
                service during your agreement. You do not acquire ownership of Flow by using it.
              </p>
              <p>
                You may use the reports, documents, and records generated for your organisation as
                you wish. Feedback you send us may be used to improve the service without obligation
                to you.
              </p>
            </section>
            <section id="confidentiality">
              <h2>9. Confidentiality</h2>
              <p>
                Each party may receive information that the other treats as confidential. The
                receiving party will use it only to perform the agreement, protect it with
                reasonable care, and disclose it only to people who need to know and are bound by
                confidentiality duties. This does not cover information that is public, was already
                known, or must be disclosed by law.
              </p>
            </section>
            <section id="availability">
              <h2>10. Availability and changes</h2>
              <p>
                We work to keep Flow available and secure, but we do not promise uninterrupted
                service. Maintenance, upgrades, and events outside our control can cause downtime.
                Any availability commitment applies only if it is stated in a signed agreement.
              </p>
              <p>
                We improve the product over time. We may add, change, or remove features. If we
                remove a material feature you rely on under a paid plan, we will give reasonable
                notice where practicable.
              </p>
            </section>
            <section id="termination">
              <h2>11. Suspension and termination</h2>
              <p>
                You may stop using Flow at any time. We may suspend or terminate access if you
                materially breach these terms, fail to pay fees due, or use Flow in a way that
                creates risk for us or other customers. Where the issue can be fixed, we will try to
                give notice and a chance to fix it first.
              </p>
              <p>
                After termination, access ends and your data is handled as described in section 4
                and our privacy policy.
              </p>
            </section>
            <section id="disclaimers">
              <h2>12. Disclaimers</h2>
              <p>
                Except as expressly stated in a signed agreement, Flow is provided “as is” and “as
                available”. We disclaim implied warranties, including merchantability, fitness for a
                particular purpose, and non-infringement, to the extent the law allows. We do not
                warrant that the service will be error-free or that every rule, pack, or calculation
                will meet your specific legal or accounting requirements.
              </p>
              <p>
                Nothing in these terms limits rights you have that cannot be limited by contract.
              </p>
            </section>
            <section id="liability">
              <h2>13. Limitation of liability</h2>
              <p>
                To the extent the law allows, neither party is liable for indirect, incidental,
                special, or consequential loss, or for lost profits, revenue, or data, arising from
                the service. Our total liability for a claim relating to the service is limited to
                the fees you paid us for the service in the twelve months before the event giving
                rise to the claim.
              </p>
              <p>
                These limits do not apply to fraud, wilful misconduct, or liability that cannot be
                limited by law. Where a signed agreement sets a different liability limit, that
                agreement controls.
              </p>
            </section>
            <section id="general">
              <h2>14. General</h2>
              <p>
                These terms are governed by the laws of the jurisdiction where the Flow entity that
                contracts with you is established, unless a signed agreement says otherwise. If any
                part of these terms is found unenforceable, the rest remains in effect. A failure to
                enforce a term is not a waiver.
              </p>
              <p>
                You may not assign the agreement without our consent. We may assign it to an
                affiliate or to a successor in connection with a merger or sale of the business,
                provided the service continues under equivalent terms. These terms, together with
                any signed agreement and our privacy policy, form the whole agreement about the
                service.
              </p>
            </section>
            <section id="contact">
              <h2>15. Contact</h2>
              <p>
                Questions about these terms? Use our <Link href="/contact">contact form</Link> and
                choose the topic that fits. We reply on business days.
              </p>
            </section>
          </article>
        </div>
      </div>
    </div>
  );
}
