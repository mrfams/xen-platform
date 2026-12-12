"use client";

import { useEffect } from "react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { clearSession, token } from "../../lib/api";

const NAV = [
  ["/today", "Today"],
  ["/approvals", "Approvals"],
  ["/chat", "Chat"],
  ["/agents", "Agents"],
  ["/employees", "Employees"],
  ["/me", "My record"],
  ["/payroll", "Payroll"],
  ["/accounting", "Accounting"],
  ["/reports", "Reports"],
  ["/settings", "Settings"],
  ["/flex", "Rules & fields"],
] as const;

export default function AppLayout({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const path = usePathname();
  useEffect(() => {
    if (!token()) router.replace("/");
  }, [router]);

  function logout() {
    clearSession();
    router.replace("/");
  }

  return (
    <div className="shell">
      <aside className="side">
        <h2 style={{ margin: "2px 0 10px" }}>Flow</h2>
        {NAV.map(([href, label]) => (
          <Link key={href} href={href} className={path === href ? "active" : ""}>{label}</Link>
        ))}
        <div style={{ flex: 1 }} />
        <button className="ghost" onClick={logout}>Log out</button>
      </aside>
      <main className="main">{children}</main>
    </div>
  );
}
