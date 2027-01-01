"use client";

// Create a new independent organization under the same Flow account.
// The account stays the same. The new organization starts empty, with its
// own owner membership, roles, and first legal entity.

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { api, redirectToSignIn, token, userActionFor } from "../../../../lib/api";
import {
  countryLabel,
  currencyLabel,
  defaultCurrencyFor,
  useReference,
} from "../../../../lib/reference";

const TYPE_SUGGESTIONS = [
  "Company",
  "NGO",
  "School",
  "Charity",
  "Cooperative",
  "Government body",
  "Partnership",
  "Association",
  "Foundation",
];
export default function NewOrganizationPage() {
  const router = useRouter();
  const { ref, error: refError } = useReference();
  const [checking, setChecking] = useState(true);
  const [form, setForm] = useState({
    name: "",
    org_type: "",
    country: "",
    currency: "",
    timezone: "",
    location: "",
    legal_name: "",
    registration_number: "",
    tax_id: "",
    address: "",
  });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [countryQuery, setCountryQuery] = useState("");
  const [currencyQuery, setCurrencyQuery] = useState("");
  const [activeOrgs, setActiveOrgs] = useState(0);

  useEffect(() => {
    if (!token()) {
      redirectToSignIn();
      return;
    }
    api
      .tenants()
      .then((list) => {
        setActiveOrgs(list.length);
        setChecking(false);
      })
      .catch((e: any) => {
        if (e?.status !== 401) setError(userActionFor(e));
        setChecking(false);
      });
  }, []);

  useEffect(() => {
    if (!ref) return;
    setForm((f) => {
      if (f.timezone) return f;
      const zone = Intl.DateTimeFormat().resolvedOptions().timeZone;
      return { ...f, timezone: ref.timezones.includes(zone) ? zone : "UTC" };
    });
  }, [ref]);

  function set<K extends keyof typeof form>(key: K, value: string) {
    setForm((f) => ({ ...f, [key]: value }));
  }

  function onCountryChange(code: string) {
    setForm((f) => {
      const oldDefault = defaultCurrencyFor(ref, f.country);
      const nextDefault = defaultCurrencyFor(ref, code);
      const keep = f.currency && f.currency !== oldDefault;
      return { ...f, country: code, currency: keep ? f.currency : nextDefault };
    });
  }

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    if (!form.name.trim()) {
      setError("Add an organization name.");
      return;
    }
    if (!form.country) {
      setError("Choose a country.");
      return;
    }
    if (!form.currency) {
      setError("Choose a currency.");
      return;
    }
    setBusy(true);
    try {
      const org = await api.createOrganization({
        name: form.name.trim(),
        org_type: form.org_type.trim(),
        country: form.country.trim().toUpperCase(),
        currency: form.currency.trim().toUpperCase(),
        timezone: form.timezone.trim() || "UTC",
        location: form.location.trim(),
        legal_name: form.legal_name.trim(),
        registration_number: form.registration_number.trim(),
        tax_id: form.tax_id.trim(),
        address: form.address.trim(),
      });
      localStorage.setItem("flow_tenant", org.id);
      localStorage.removeItem("flow_active_chat");
      // Go straight to setup. Pass the company details so the wizard does not
      // ask for the same name, country, and money again.
      const q = new URLSearchParams();
      if (form.name.trim()) q.set("name", form.name.trim());
      if (form.country.trim()) q.set("country", form.country.trim().toUpperCase());
      if (form.currency.trim()) q.set("currency", form.currency.trim().toUpperCase());
      const qs = q.toString();
      window.location.assign(qs ? `/onboarding?${qs}` : "/onboarding");
    } catch (err: any) {
      setError(userActionFor(err));
      setBusy(false);
    }
  }

  if (checking)
    return (
      <div className="card">
        <p className="muted" style={{ margin: 0 }}>
          Loading…
        </p>
      </div>
    );

  return (
    <div className="org-new-page">
      <div className="rec-head">
        <div>
          <span className="eyebrow">Organizations</span>
          <h1>{activeOrgs > 0 ? "Create another organization" : "Create your organization"}</h1>
          <p>
            Each organization has its own members, roles, legal entities, and records. Data never
            crosses between them. Your Flow account stays the same
            {activeOrgs > 0
              ? `, and you keep access to your ${activeOrgs === 1 ? "current organization" : activeOrgs + " organizations"}`
              : ""}
            .
          </p>
        </div>
        {activeOrgs > 0 && (
          <button type="button" className="ghost btn-sm" onClick={() => router.push("/home")}>
            Back to app
          </button>
        )}
      </div>

      {(error || refError) && (
        <div className="error" role="alert" style={{ marginBottom: 12 }}>
          {error || refError}
        </div>
      )}

      <form className="card org-form" onSubmit={submit}>
        <div className="acc-card-head" style={{ marginBottom: 4 }}>
          <div>
            <h2>Organization details</h2>
            <p>
              Name, country, and currency are required. Add other details now or change them later
              in Organization settings.
            </p>
          </div>
        </div>
        <div className="form-grid-2">
          <div>
            <label htmlFor="new-org-name">Organization name</label>
            <input
              id="new-org-name"
              value={form.name}
              onChange={(e) => set("name", e.target.value)}
              required
              placeholder="e.g. Lake View Foundation"
              maxLength={160}
            />
          </div>
          <div>
            <label htmlFor="new-org-type">Type of organization</label>
            <input
              id="new-org-type"
              list="new-org-types"
              value={form.org_type}
              onChange={(e) => set("org_type", e.target.value)}
              placeholder="Company, NGO, school, custom…"
              maxLength={80}
            />
            <datalist id="new-org-types">
              {TYPE_SUGGESTIONS.map((t) => (
                <option key={t} value={t} />
              ))}
            </datalist>
          </div>
        </div>
        <div className="form-grid-2">
          <div>
            <label htmlFor="new-org-country">Country</label>
            <input
              id="new-org-country"
              value={countryQuery}
              onChange={(e) => setCountryQuery(e.target.value)}
              placeholder="Search a country"
              autoComplete="off"
              style={{ marginBottom: 6 }}
            />
            <div style={{ maxHeight: 180, overflowY: "auto", border: "1px solid #ddd", borderRadius: 6 }}>
              {(ref?.countries ?? [])
                .filter(
                  (c) =>
                    !countryQuery.trim() ||
                    c.name.toLowerCase().includes(countryQuery.trim().toLowerCase()) ||
                    c.code.toLowerCase().includes(countryQuery.trim().toLowerCase()),
                )
                .slice(0, countryQuery.trim() ? 12 : 8)
                .map((c) => (
                  <button
                    key={c.code}
                    type="button"
                    onClick={() => {
                      onCountryChange(c.code);
                      setCountryQuery("");
                    }}
                    style={{
                      display: "block",
                      width: "100%",
                      textAlign: "left",
                      padding: "6px 10px",
                      background: form.country === c.code ? "#eef" : "transparent",
                      border: "none",
                      cursor: "pointer",
                    }}
                  >
                    {countryLabel(c)}
                  </button>
                ))}
              {form.country && (
                <div style={{ padding: "6px 10px", fontSize: 12, color: "#666" }}>
                  Selected: {form.country}
                </div>
              )}
            </div>
          </div>
          <div>
            <label htmlFor="new-org-currency">Default currency</label>
            <input
              id="new-org-currency"
              value={currencyQuery}
              onChange={(e) => setCurrencyQuery(e.target.value)}
              placeholder="Search a currency"
              autoComplete="off"
              style={{ marginBottom: 6 }}
            />
            <div style={{ maxHeight: 180, overflowY: "auto", border: "1px solid #ddd", borderRadius: 6 }}>
              {(ref?.currencies ?? [])
                .filter(
                  (c) =>
                    !currencyQuery.trim() ||
                    c.code.toLowerCase().includes(currencyQuery.trim().toLowerCase()) ||
                    c.name.toLowerCase().includes(currencyQuery.trim().toLowerCase()),
                )
                .slice(0, currencyQuery.trim() ? 12 : 8)
                .map((c) => (
                  <button
                    key={c.code}
                    type="button"
                    onClick={() => {
                      set("currency", c.code);
                      setCurrencyQuery("");
                    }}
                    style={{
                      display: "block",
                      width: "100%",
                      textAlign: "left",
                      padding: "6px 10px",
                      background: form.currency === c.code ? "#eef" : "transparent",
                      border: "none",
                      cursor: "pointer",
                    }}
                  >
                    {currencyLabel(c)}
                  </button>
                ))}
              {form.currency && (
                <div style={{ padding: "6px 10px", fontSize: 12, color: "#666" }}>
                  Selected: {form.currency}
                </div>
              )}
            </div>
          </div>
        </div>
        <div className="form-grid-2">
          <div>
            <label htmlFor="new-org-location">Location</label>
            <input
              id="new-org-location"
              value={form.location}
              onChange={(e) => set("location", e.target.value)}
              placeholder="City or region"
              maxLength={200}
            />
          </div>
          <div>
            <label htmlFor="new-org-tz">Time zone</label>
            <select
              id="new-org-tz"
              value={form.timezone}
              onChange={(e) => set("timezone", e.target.value)}
              required
            >
              <option value="">Choose a time zone</option>
              {(ref?.timezones ?? []).map((t) => (
                <option key={t} value={t}>
                  {t}
                </option>
              ))}
              {form.timezone && !(ref?.timezones ?? []).includes(form.timezone) && (
                <option value={form.timezone}>{form.timezone}</option>
              )}
            </select>
          </div>
        </div>

        <details className="org-more">
          <summary>Legal details (optional)</summary>
          <div className="form-grid-2">
            <div>
              <label htmlFor="new-org-legal">Registered legal name</label>
              <input
                id="new-org-legal"
                value={form.legal_name}
                onChange={(e) => set("legal_name", e.target.value)}
                placeholder="Defaults to the organization name"
                maxLength={200}
              />
            </div>
            <div>
              <label htmlFor="new-org-reg">Registration number</label>
              <input
                id="new-org-reg"
                value={form.registration_number}
                onChange={(e) => set("registration_number", e.target.value)}
                maxLength={80}
              />
            </div>
            <div>
              <label htmlFor="new-org-tax">Tax ID</label>
              <input
                id="new-org-tax"
                value={form.tax_id}
                onChange={(e) => set("tax_id", e.target.value)}
                maxLength={80}
              />
            </div>
            <div>
              <label htmlFor="new-org-addr">Address</label>
              <input
                id="new-org-addr"
                value={form.address}
                onChange={(e) => set("address", e.target.value)}
                maxLength={400}
              />
            </div>
          </div>
        </details>

        <p className="org-form-note">
          Flow will create the first legal entity for you. You can add more legal entities, teams,
          and locations in Organization settings.
        </p>
        <div className="row" style={{ gap: 8, flexWrap: "wrap" }}>
          <button type="submit" className="primary" disabled={busy}>
            {busy ? "Creating organization…" : "Create organization"}
          </button>
          {activeOrgs > 0 && (
            <button
              type="button"
              className="ghost"
              onClick={() => router.push("/home")}
              disabled={busy}
            >
              Cancel
            </button>
          )}
        </div>
      </form>
    </div>
  );
}
