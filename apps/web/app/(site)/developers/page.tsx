import type { Metadata } from "next";
import Link from "next/link";

export const metadata: Metadata = {
  title: "Developers — Flow API, webhooks and MCP",
  description:
    "Connect Flow to your own tools with API keys, OAuth2 client credentials, signed webhooks and read-only MCP tools.",
};

const webhookEvents = [
  { event: "invoice.created", when: "An invoice is created." },
  { event: "invoice.payment", when: "A payment is recorded on an invoice." },
  { event: "invoice.paid", when: "An invoice is fully paid." },
  { event: "journal.posted", when: "A journal entry is posted." },
];

const steps = [
  {
    title: "1. Make an API key",
    body: "In Settings, open API keys and create one with step-up MFA. Use a read-only key for reports. The key starts with flow_sk_ and is shown once.",
  },
  {
    title: "2. Call the API",
    body: "Send the key as Authorization: Bearer flow_sk_.... Or swap the key id and secret for a short-lived token with POST /v1/oauth/token (client_credentials).",
  },
  {
    title: "3. Subscribe to webhooks",
    body: "Add an https endpoint in Settings. Flow signs each delivery with HMAC-SHA256 in X-Flow-Signature and retries with backoff. A failed delivery can be replayed.",
  },
  {
    title: "4. Connect an agent with MCP",
    body: "POST /v1/mcp speaks MCP (JSON-RPC 2.0). It uses the same API key and permissions. Only read tools are exposed: employees, trial balance and invoices.",
  },
];

export default function DevelopersPage() {
  return (
    <div className="s-legal">
      <div className="s-wrap">
        <div className="s-legal-head">
          <span className="s-eyebrow">
            <i aria-hidden />
            Developers
          </span>
          <h1 className="s-legal-title">Build on Flow</h1>
          <p className="s-lede">
            The Flow API covers people, payroll, accounting and reports. Use API keys, OAuth2 client
            credentials, signed webhooks, a typed TypeScript client and read-only MCP tools.
          </p>
        </div>
        <div className="s-legal-layout">
          <aside className="s-legal-toc" aria-label="On this page">
            <span>On this page</span>
            <a href="#start">Get started</a>
            <a href="#auth">Auth</a>
            <a href="#events">Webhooks</a>
            <a href="#mcp">MCP</a>
            <a href="#reference">Reference</a>
          </aside>
          <article className="s-legal-body">
            <section id="start">
              <h2>Get started</h2>
              {steps.map((s) => (
                <div key={s.title}>
                  <h3>{s.title}</h3>
                  <p>{s.body}</p>
                </div>
              ))}
            </section>
            <section id="auth">
              <h2>Auth</h2>
              <p>
                API keys are bound to one company and can be revoked at any time. Read-only keys (
                <code>scopes: [&quot;read&quot;]</code>) can call GET routes and are refused on
                writes, money actions, exports and admin changes. Full keys inherit the creating
                user&apos;s permissions and never bypass role checks or MFA policy. A key created by
                a user without the sensitive-people permission cannot read sensitive pay data.
              </p>
              <p>
                Do not use browser session cookies from server code. Agent actors cannot approve,
                post or pay money.
              </p>
            </section>
            <section id="events">
              <h2>Webhook events</h2>
              <table>
                <thead>
                  <tr>
                    <th>Event</th>
                    <th>Sent when</th>
                  </tr>
                </thead>
                <tbody>
                  {webhookEvents.map((e) => (
                    <tr key={e.event}>
                      <td>
                        <code>{e.event}</code>
                      </td>
                      <td>{e.when}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
              <p>
                Headers: <code>X-Flow-Timestamp</code>, <code>X-Flow-Signature</code> and{" "}
                <code>X-Flow-Event</code>. Verify the signature as{" "}
                <code>sha256=HMAC(secret, timestamp + &quot;.&quot; + body)</code> and refuse
                timestamps older than five minutes. Endpoints must be public https; private,
                loopback and link-local addresses are refused at dial time.
              </p>
            </section>
            <section id="mcp">
              <h2>MCP access</h2>
              <p>
                The MCP endpoint is <code>POST /v1/mcp</code> (JSON-RPC 2.0 over HTTP). Methods:
                initialize, notifications/initialized, ping, tools/list, tools/call. Tools:
                <code>list_employees</code>, <code>trial_balance</code> and{" "}
                <code>list_invoices</code>. Company isolation, roles, permissions and key scopes
                apply to every call.
              </p>
            </section>
            <section id="reference">
              <h2>Reference</h2>
              <p>
                The full route list is available in <code>docs/engineering/API-REFERENCE.md</code>{" "}
                in the repository, and at runtime at <code>GET /openapi.json</code>. A typed
                TypeScript client is in <code>packages/contracts</code>.
              </p>
              <p>
                Need a key? <Link href="/signup">Create a workspace</Link> or{" "}
                <Link href="/contact">contact us</Link>. See also the{" "}
                <Link href="/security">security page</Link> and the{" "}
                <Link href="/subprocessors">subprocessor list</Link>.
              </p>
            </section>
          </article>
        </div>
      </div>
    </div>
  );
}
