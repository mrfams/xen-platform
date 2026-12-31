import type { Metadata } from "next";
import Link from "next/link";

export const metadata: Metadata = {
  title: "Subprocessors",
  description:
    "The service providers Flow uses to run the product, what they do, and where data is processed.",
};

const rows = [
  {
    name: "Neon",
    purpose: "Managed Postgres database",
    data: "All workspace data",
    region: "EU (primary)",
  },
  {
    name: "Google Cloud",
    purpose: "Cloud Run hosting and Secret Manager",
    data: "Runtime data, secrets",
    region: "EU (europe-west1)",
  },
  {
    name: "Upstash",
    purpose: "Redis for rate limits",
    data: "IP address, tenant ID, request path counts",
    region: "EU",
  },
  { name: "Cloudflare R2", purpose: "File storage", data: "Uploaded chat files", region: "EU" },
  {
    name: "Resend",
    purpose: "Service email delivery",
    data: "Email address, message text",
    region: "US / EU",
  },
  {
    name: "Trigger.dev",
    purpose: "Scheduled background jobs",
    data: "Job payloads (tenant IDs, amounts)",
    region: "EU / US",
  },
  {
    name: "AI model providers (Anthropic, OpenAI, Google, DeepSeek)",
    purpose: "Chat and safety judge inference",
    data: "Chat prompts and tool results needed for the task",
    region: "US / EU",
  },
  {
    name: "Sentry",
    purpose: "Error tracking",
    data: "Error text, request ID, release, path",
    region: "US / EU",
  },
  {
    name: "Langfuse",
    purpose: "LLM traces, cost and quality",
    data: "Prompts, model output, latency",
    region: "EU",
  },
  {
    name: "Stripe",
    purpose: "Billing and payments",
    data: "Billing contact, subscription and invoice metadata",
    region: "US / EU",
  },
];

export default function SubprocessorsPage() {
  return (
    <div className="s-legal">
      <div className="s-wrap">
        <div className="s-legal-head">
          <span className="s-eyebrow">
            <i aria-hidden />
            Trust
          </span>
          <h1 className="s-legal-title">Subprocessors</h1>
          <p className="s-lede">
            Flow uses these providers to run the service. Each one receives only the data needed for
            its task. We sign data-processing terms with every provider before it handles customer
            data.
          </p>
          <span className="s-legal-date">Last updated: 26 December 2026</span>
        </div>
        <div className="s-legal-layout">
          <aside className="s-legal-toc" aria-label="On this page">
            <span>On this page</span>
            <a href="#list">Provider list</a>
            <a href="#changes">Changes</a>
          </aside>
          <article className="s-legal-body">
            <section id="list">
              <h2>Provider list</h2>
              <div style={{ overflowX: "auto" }}>
                <table>
                  <thead>
                    <tr>
                      <th>Provider</th>
                      <th>Purpose</th>
                      <th>Data</th>
                      <th>Region</th>
                    </tr>
                  </thead>
                  <tbody>
                    {rows.map((r) => (
                      <tr key={r.name}>
                        <td>
                          <b>{r.name}</b>
                        </td>
                        <td>{r.purpose}</td>
                        <td>{r.data}</td>
                        <td>{r.region}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
              <p>
                Some providers process data in the United States or other countries. Where data
                moves across borders, we rely on the safeguards in our provider agreements, such as
                standard contractual clauses.
              </p>
            </section>
            <section id="changes">
              <h2>Changes</h2>
              <p>
                We will post any new subprocessor on this page before it starts processing customer
                data. Customers on paid plans get notice by email and can object using our{" "}
                <Link href="/contact">contact form</Link>.
              </p>
            </section>
          </article>
        </div>
      </div>
    </div>
  );
}
