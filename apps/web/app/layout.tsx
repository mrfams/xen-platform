import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Flow — Agentic ERP",
  description: "HR & payroll, accounting & finance. Work done by agents, approved by people.",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
