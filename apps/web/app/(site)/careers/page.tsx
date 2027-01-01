import type { Metadata } from "next";
import Link from "next/link";
import { PageHero, SectionHead, CtaBand } from "../_components/ui";
import Reveal from "../_components/Reveal";

export const metadata: Metadata = {
  title: "Careers at Flow",
  description: "Join Flow. We are building an agentic ERP for people, payroll, and accounting.",
};

export default function CareersPage() {
  return (
    <>
      <PageHero
        eyebrow="Careers"
        title={<>Build the system that runs the organisation.</>}
        lede="Flow is a small team building an agentic ERP. We hire people who care about correctness, who like hard problems, and who want their work to ship."
      >
        <Link href="/contact" className="s-btn s-btn-ink s-btn-lg">
          Get in touch <span aria-hidden>→</span>
        </Link>
      </PageHero>

      <section className="s-section">
        <div className="s-wrap">
          <Reveal>
            <SectionHead
              eyebrow="How we hire"
              title={<>No black box. No ghosting.</>}
              text="We read every application. We reply to everyone. Interviews are short and practical."
            />
          </Reveal>
          <Reveal delay={70}>
            <p>
              We do not post a long list of open roles here yet. If you want to work on payroll,
              accounting, or agents, write to us. Tell us what you have built and what you want to
              build next.
            </p>
            <p>
              Email <a href="mailto:careers@flow.app">careers@flow.app</a> with a short note and a
              link to your work.
            </p>
          </Reveal>
        </div>
      </section>

      <CtaBand
        title={<>Not sure where you fit?</>}
        text="Send us a note anyway. We keep good people in mind."
      />
    </>
  );
}
