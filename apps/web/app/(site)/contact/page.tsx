import type { Metadata } from "next";
import Link from "next/link";
import { Suspense } from "react";
import ContactTopic from "./ContactTopic";
import { CtaBand } from "../_components/ui";
import { IconSpark, IconShield, IconClock, IconUsers } from "../../../lib/icons";

export const metadata: Metadata = {
  title: "Contact — Talk to the Xeem team",
  description:
    "Ask about pricing, book a walkthrough, start a security review, or get help with your workspace.",
};

export default function ContactPage() {
  return (
    <>
      <section className="s-page-hero s-contact-hero">
        <div className="s-hero-orb s-hero-orb-a" aria-hidden />
        <div className="s-hero-orb s-hero-orb-b" aria-hidden />
        <div className="s-wrap">
          <div className="s-contact-head">
            <span className="s-eyebrow">
              <i aria-hidden />
              Contact
            </span>
            <h1 className="s-h1">
              Talk to a person
              <br />
              who knows the product.
            </h1>
            <p className="s-lede">
              Questions about pricing, a group setup, a country pack, or a security review. Tell us
              what you need. We reply on business days.
            </p>
          </div>
        </div>
      </section>

      <section className="s-section s-contact-section">
        <div className="s-wrap s-contact-grid">
          <div className="s-contact-card s-glass">
            <div className="s-contact-card-head">
              <h2>Send us a message.</h2>
              <p>Every field helps us route your note to the right person. We never share it.</p>
            </div>
            <Suspense fallback={<p className="s-fine">Loading form…</p>}>
              <ContactTopic />
            </Suspense>
          </div>

          <aside className="s-contact-side">
            <div className="s-contact-side-card">
              <span className="s-icon-badge">
                <IconSpark width={19} height={19} />
              </span>
              <h3>Want to see it first?</h3>
              <p>
                Create a workspace now. Set up your organisation in a short conversation and prepare
                a draft. No card needed.
              </p>
              <Link href="/signup" className="s-btn s-btn-ink s-btn-sm">
                Start free <span aria-hidden>→</span>
              </Link>
            </div>
            <div className="s-contact-side-card">
              <span className="s-icon-badge">
                <IconShield width={19} height={19} />
              </span>
              <h3>Security review?</h3>
              <p>
                Choose “Security review” in the form. We can sign an NDA, answer your questionnaire,
                and walk through the architecture.
              </p>
            </div>
            <div className="s-contact-side-card">
              <span className="s-icon-badge">
                <IconUsers width={19} height={19} />
              </span>
              <h3>Already using Xeem?</h3>
              <p>
                Sign in to your workspace for support, or choose “Support” in the form and include
                your organisation name.
              </p>
              <Link href="/login" className="s-text-link">
                Sign in <span aria-hidden>→</span>
              </Link>
            </div>
            <div className="s-contact-side-card is-quiet">
              <span className="s-icon-badge">
                <IconClock width={19} height={19} />
              </span>
              <h3>What happens next</h3>
              <ol className="s-contact-steps">
                <li>
                  <span>1</span>We read your note and route it by topic.
                </li>
                <li>
                  <span>2</span>We reply by email, usually with a question or a time to talk.
                </li>
                <li>
                  <span>3</span>If it is a fit, we set up a walkthrough with your data.
                </li>
              </ol>
            </div>
          </aside>
        </div>
      </section>

      <CtaBand
        title={<>Prefer to just try it?</>}
        text="A free workspace is the fastest way to see Xeem. Set up your organisation and bring your first task."
        primaryLabel="Start free"
        secondaryLabel="Read the product overview"
        secondaryHref="/product"
      />
    </>
  );
}
