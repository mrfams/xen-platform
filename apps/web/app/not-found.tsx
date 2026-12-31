import type { Metadata } from "next";
import Link from "next/link";
import "./(site)/site.css";
import SiteNav from "./(site)/_components/SiteNav";
import SiteFooter from "./(site)/_components/SiteFooter";

export const metadata: Metadata = {
  title: "Page not found",
  description: "The page you looked for is not here.",
};

export default function NotFound() {
  return (
    <div className="site">
      <a href="#main" className="s-skip">
        Skip to content
      </a>
      <SiteNav />
      <main id="main">
        <section className="s-404">
          <div className="s-hero-orb s-hero-orb-a" aria-hidden />
          <div className="s-hero-orb s-hero-orb-b" aria-hidden />
          <div className="s-wrap">
            <div className="s-404-inner">
              <span className="s-eyebrow">
                <i aria-hidden />
                404 · Not found
              </span>
              <span className="s-404-code" aria-hidden>
                404
              </span>
              <h1>This page is not on the record.</h1>
              <p>
                The link may be old, or the address may have a small mistake. Go home, see the
                product, or tell us what you were looking for.
              </p>
              <div className="s-hero-actions">
                <Link href="/" className="s-btn s-btn-ink s-btn-lg">
                  Back to home <span aria-hidden>→</span>
                </Link>
                <Link href="/product" className="s-btn s-btn-ghost s-btn-lg">
                  Explore the product
                </Link>
                <Link href="/contact" className="s-btn s-btn-ghost s-btn-lg">
                  Contact us
                </Link>
              </div>
            </div>
          </div>
        </section>
      </main>
      <SiteFooter />
    </div>
  );
}
