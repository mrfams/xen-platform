import Link from "next/link";

export default function SiteFooter() {
  return (
    <footer className="s-footer">
      <div className="s-wrap">
        <div className="s-footer-top">
          <div className="s-footer-brand">
            <Link href="/" className="s-logo s-logo-light" aria-label="Flow home">
              <span className="s-logo-mark" aria-hidden>
                <svg viewBox="0 0 32 32" width="28" height="28">
                  <rect width="32" height="32" rx="9" fill="currentColor" />
                  <path
                    d="M11 22V10h11M11 16h8"
                    stroke="#0d0f16"
                    strokeWidth="2.6"
                    strokeLinecap="round"
                  />
                </svg>
              </span>
              <span className="s-logo-word">Flow</span>
            </Link>
            <p>
              People, payroll, and books in one workspace. Work done by agents. Approved by people.
            </p>
            <div className="s-footer-cta">
              <Link href="/signup" className="s-btn s-btn-light s-btn-sm">
                Start free <span aria-hidden>→</span>
              </Link>
              <Link href="/contact" className="s-btn s-btn-outline-light s-btn-sm">
                Talk to us
              </Link>
            </div>
          </div>
          <div className="s-footer-cols">
            <div>
              <span className="s-footer-h">Product</span>
              <Link href="/product">Overview</Link>
              <Link href="/product/agents">Flow agents</Link>
              <Link href="/product/finance">Accounting &amp; finance</Link>
              <Link href="/product/payroll">Payroll</Link>
              <Link href="/product/people">People &amp; HR</Link>
            </div>
            <div>
              <span className="s-footer-h">Company</span>
              <Link href="/about">About</Link>
              <Link href="/solutions">Solutions</Link>
              <Link href="/pricing">Pricing</Link>
              <Link href="/contact">Contact</Link>
            </div>
            <div>
              <span className="s-footer-h">Trust</span>
              <Link href="/security">Security</Link>
              <Link href="/trust">Trust center</Link>
              <Link href="/developers">Developers</Link>
              <Link href="/terms">Terms of service</Link>
              <Link href="/privacy">Privacy policy</Link>
              <Link href="/subprocessors">Subprocessors</Link>
            </div>
            <div>
              <span className="s-footer-h">Get started</span>
              <Link href="/signup">Create a workspace</Link>
              <Link href="/login">Sign in</Link>
              <Link href="/onboarding">Set up Flow</Link>
            </div>
          </div>
        </div>
        <div className="s-footer-word" aria-hidden>
          Flow
        </div>
        <div className="s-footer-bottom">
          <span>© 2026 Flow. All rights reserved.</span>
          <span className="s-footer-note">Built for any organisation, any size, any country.</span>
        </div>
      </div>
    </footer>
  );
}
