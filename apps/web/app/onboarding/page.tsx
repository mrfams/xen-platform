"use client";

// Setup is its own page. It does not live inside chat, and chat never shows it.
// A person can open it again any time from the sidebar or the user menu.

import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { api, redirectToSignIn } from "../../lib/api";
import StartWizard from "./wizard";
import { IconChevron } from "../../lib/icons";

export default function OnboardingPage() {
  const router = useRouter();
  const [ready, setReady] = useState(false);

  useEffect(() => {
    let live = true;
    api
      .me()
      .then(() => {
        if (live) setReady(true);
      })
      .catch((e: any) => {
        if (e?.status === 401) redirectToSignIn();
        else if (live) setReady(true);
      });
    return () => {
      live = false;
    };
  }, []);

  function ask(question: string) {
    // send=1 makes the chat page send the question, not only fill the box.
    router.push(`/chat?draft=${encodeURIComponent(question)}&send=1`);
  }

  return (
    <div className="onboarding-page">
      <header className="onboarding-top">
        <Link href="/home" className="brand-lockup onboarding-brand">
          <span className="brand-mark">F</span>
          <span className="brand-name">Xeem</span>
        </Link>
        <Link href="/home" className="ghost btn-sm onboarding-back">
          Back to Home <IconChevron width={13} height={13} />
        </Link>
      </header>

      <main className="onboarding-main">
        <div className="onboarding-intro">
          <span className="eyebrow">Company setup</span>
          <h1>Let&apos;s set up Xeem for your company</h1>
          <p>
            Answer a few short questions. Xeem only asks about the parts you need. Nothing is added
            until you say so. You can change any answer, or come back here later.
          </p>
        </div>
        <div className="onboarding-card">{ready && <StartWizard onAsk={ask} />}</div>
      </main>

      <footer className="onboarding-foot">
        Xeem never approves its own work. Money and changes wait for a person to sign off.
      </footer>
    </div>
  );
}
