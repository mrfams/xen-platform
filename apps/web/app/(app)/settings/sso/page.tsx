"use client";

// Per-tenant single sign-on settings: OIDC (Authorization Code + PKCE) or
// SAML 2.0. The API seals the OIDC client secret and never returns it. Email
// domains route sign-in to this organization.
import { useEffect, useState } from "react";
import Link from "next/link";
import { API_URL, api, userActionFor } from "../../../../lib/api";

type SSOConfig = {
  enabled: boolean;
  enforced: boolean;
  protocol: "oidc" | "saml";
  issuer: string;
  client_id: string;
  has_secret: boolean;
  domains: string[];
  saml_idp_entity_id: string;
  saml_idp_sso_url: string;
  saml_idp_cert_pem: string;
};

export default function SSOSettingsPage() {
  const [enabled, setEnabled] = useState(false);
  const [enforced, setEnforced] = useState(false);
  const [protocol, setProtocol] = useState<"oidc" | "saml">("oidc");
  const [issuer, setIssuer] = useState("");
  const [clientId, setClientId] = useState("");
  const [secret, setSecret] = useState("");
  const [hasSecret, setHasSecret] = useState(false);
  const [samlEntity, setSamlEntity] = useState("");
  const [samlSsoUrl, setSamlSsoUrl] = useState("");
  const [samlCert, setSamlCert] = useState("");
  const [domains, setDomains] = useState("");
  const [busy, setBusy] = useState(false);
  const [msg, setMsg] = useState("");
  const [error, setError] = useState("");

  useEffect(() => {
    api
      .ssoConfig()
      .then((c: SSOConfig) => {
        setEnabled(c.enabled);
        setEnforced(c.enforced);
        setProtocol(c.protocol === "saml" ? "saml" : "oidc");
        setIssuer(c.issuer || "");
        setClientId(c.client_id || "");
        setHasSecret(!!c.has_secret);
        setSamlEntity(c.saml_idp_entity_id || "");
        setSamlSsoUrl(c.saml_idp_sso_url || "");
        setSamlCert(c.saml_idp_cert_pem || "");
        setDomains((c.domains || []).join("\n"));
      })
      .catch((e) => setError(userActionFor(e)));
  }, []);

  async function save(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError("");
    setMsg("");
    try {
      const c = (await api.saveSsoConfig({
        enabled,
        enforced,
        protocol,
        issuer: issuer.trim(),
        client_id: clientId.trim(),
        client_secret: secret.trim(),
        domains: domains
          .split(/[\s,]+/)
          .map((d) => d.trim())
          .filter(Boolean),
        saml_idp_entity_id: samlEntity.trim(),
        saml_idp_sso_url: samlSsoUrl.trim(),
        saml_idp_cert_pem: samlCert.trim(),
      })) as SSOConfig;
      setHasSecret(!!c.has_secret);
      setSecret("");
      setMsg("SSO settings saved.");
    } catch (err) {
      setError(userActionFor(err));
    } finally {
      setBusy(false);
    }
  }

  const apiBase = API_URL || "https://api.example.com";
  const callback = `${apiBase}/v1/auth/sso/callback`;
  const acs = `${apiBase}/v1/auth/sso/saml/acs`;
  const firstDomain = domains
    .split(/[\s,]+/)
    .map((d) => d.trim())
    .filter(Boolean)[0];
  const metadataUrl = firstDomain
    ? `${apiBase}/v1/auth/saml/metadata?domain=${encodeURIComponent(firstDomain)}`
    : "";

  return (
    <div className="card">
      <Link href="/settings" className="muted">
        Back to settings
      </Link>
      <h2>Single sign-on</h2>
      <p className="muted">
        Let people sign in with your identity provider. Choose OpenID Connect (OIDC) or SAML 2.0.
        Sign-in starts from the work email address, so the email domain below must be unique to this
        organization.
      </p>
      <form className="settings-form" onSubmit={save}>
        <label>
          <input type="checkbox" checked={enabled} onChange={(e) => setEnabled(e.target.checked)} />{" "}
          Enable SSO for this organization
        </label>
        <label>
          <input
            type="checkbox"
            checked={enforced}
            onChange={(e) => setEnforced(e.target.checked)}
          />{" "}
          Require SSO for members (owners keep password sign-in)
        </label>
        <div>
          <label htmlFor="sso-protocol">Protocol</label>
          <select
            id="sso-protocol"
            value={protocol}
            onChange={(e) => setProtocol(e.target.value === "saml" ? "saml" : "oidc")}
          >
            <option value="oidc">OpenID Connect (OIDC)</option>
            <option value="saml">SAML 2.0</option>
          </select>
        </div>
        {protocol === "oidc" ? (
          <>
            <p className="muted">
              Give your identity provider this callback URL:
              <br />
              <code>{callback}</code>
            </p>
            <div>
              <label htmlFor="sso-issuer">Issuer URL</label>
              <input
                id="sso-issuer"
                type="url"
                value={issuer}
                onChange={(e) => setIssuer(e.target.value)}
                placeholder="https://login.example.com"
              />
            </div>
            <div>
              <label htmlFor="sso-client">Client ID</label>
              <input
                id="sso-client"
                value={clientId}
                onChange={(e) => setClientId(e.target.value)}
              />
            </div>
            <div>
              <label htmlFor="sso-secret">
                Client secret {hasSecret ? "(stored; leave blank to keep)" : ""}
              </label>
              <input
                id="sso-secret"
                type="password"
                value={secret}
                onChange={(e) => setSecret(e.target.value)}
                autoComplete="new-password"
              />
            </div>
          </>
        ) : (
          <>
            <p className="muted">
              In your identity provider, create a SAML application. Use this Assertion Consumer
              Service (ACS) URL:
              <br />
              <code>{acs}</code>
              <br />
              Add this metadata URL to the provider:
              <br />
              <code>{metadataUrl || "enter an email domain below first"}</code>
            </p>
            <div>
              <label htmlFor="saml-entity">IdP entity ID (issuer)</label>
              <input
                id="saml-entity"
                value={samlEntity}
                onChange={(e) => setSamlEntity(e.target.value)}
                placeholder="https://idp.example.com/metadata"
              />
            </div>
            <div>
              <label htmlFor="saml-sso">IdP sign-on URL (SSO endpoint)</label>
              <input
                id="saml-sso"
                type="url"
                value={samlSsoUrl}
                onChange={(e) => setSamlSsoUrl(e.target.value)}
                placeholder="https://idp.example.com/sso"
              />
            </div>
            <div>
              <label htmlFor="saml-cert">IdP signing certificate (PEM)</label>
              <textarea
                id="saml-cert"
                rows={4}
                value={samlCert}
                onChange={(e) => setSamlCert(e.target.value)}
                placeholder={"-----BEGIN CERTIFICATE-----\n...\n-----END CERTIFICATE-----"}
              />
            </div>
          </>
        )}
        <div>
          <label htmlFor="sso-domains">Email domains (one per line)</label>
          <textarea
            id="sso-domains"
            rows={3}
            value={domains}
            onChange={(e) => setDomains(e.target.value)}
            placeholder="example.com"
          />
        </div>
        {error ? (
          <p className="muted" role="alert">
            {error}
          </p>
        ) : null}
        {msg ? <p className="muted">{msg}</p> : null}
        <button
          className="primary btn-sm"
          type="submit"
          disabled={busy}
          style={{ justifySelf: "start" }}
        >
          {busy ? "Saving..." : "Save SSO settings"}
        </button>
      </form>
      <p className="muted">
        SAML responses must be signed by the certificate above. The email address comes from the
        assertion email attribute, or the NameID when it is an email address.
      </p>
    </div>
  );
}
