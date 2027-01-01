import type { Metadata } from "next";
import { Geist, Instrument_Serif } from "next/font/google";
import "./globals.css";
import "./flow.css";
import { ThemeProvider } from "../lib/theme";
import { I18nProvider } from "../lib/i18n";
import ErrorReporter from "./error-reporter";

const geist = Geist({ subsets: ["latin"], variable: "--font-geist", display: "swap" });
const serif = Instrument_Serif({
  subsets: ["latin"],
  weight: "400",
  style: ["normal", "italic"],
  variable: "--font-serif",
  display: "swap",
});

export const metadata: Metadata = {
  metadataBase: new URL(process.env.NEXT_PUBLIC_SITE_URL ?? "http://localhost:3000"),
  title: {
    default: "Flow — The agentic ERP. Work done by agents. Approved by people.",
    template: "%s — Flow",
  },
  description:
    "Flow brings people, payroll, and books into one workspace. Agents draft the work. Your team approves it. Nothing is posted or paid without a person.",
  applicationName: "Flow",
  keywords: [
    "agentic ERP",
    "payroll software",
    "accounting software",
    "HR software",
    "AI agents",
    "finance",
    "approvals",
  ],
  openGraph: {
    title: "Flow — The agentic ERP",
    description:
      "People, payroll, and books in one workspace. Agents do the work. People make the call.",
    siteName: "Flow",
    type: "website",
  },
  twitter: {
    card: "summary_large_image",
    title: "Flow — The agentic ERP",
    description: "Agents do the work. People make the call.",
  },
  robots: { index: true, follow: true },
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html
      lang="en"
      data-theme="light"
      suppressHydrationWarning
      className={`${geist.variable} ${serif.variable}`}
    >
      <body>
        <ErrorReporter />
        <ThemeProvider>
          <I18nProvider>{children}</I18nProvider>
        </ThemeProvider>
      </body>
    </html>
  );
}
