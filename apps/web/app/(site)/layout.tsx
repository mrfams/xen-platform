import type { ReactNode } from "react";
import "./site.css";
import SiteNav from "./_components/SiteNav";
import SiteFooter from "./_components/SiteFooter";

export default function SiteLayout({ children }: { children: ReactNode }) {
  return (
    <div className="site">
      <a href="#main" className="s-skip">
        Skip to content
      </a>
      <SiteNav />
      <main id="main">{children}</main>
      <SiteFooter />
    </div>
  );
}
