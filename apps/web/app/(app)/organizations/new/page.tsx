"use client";

// Create a new independent organization under the same Flow account.
// The account stays the same. The new organization starts empty, with its
// own owner membership, roles, and first legal entity.

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { api, redirectToSignIn, token, userActionFor } from "../../../../lib/api";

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
const COUNTRIES: [string, string][] = [
  ["GM", "Gambia"],
  ["US", "United States"],
  ["GB", "United Kingdom"],
  ["KE", "Kenya"],
  ["TZ", "Tanzania"],
  ["NG", "Nigeria"],
  ["GH", "Ghana"],
  ["ZA", "South Africa"],
  ["CA", "Canada"],
  ["AU", "Australia"],
  ["DE", "Germany"],
  ["FR", "France"],
  ["IN", "India"],
  ["AE", "United Arab Emirates"],
  ["SN", "Senegal"],
  ["UG", "Uganda"],
];
const TIMEZONES = [
  "UTC",
  "Africa/Banjul",
  "Africa/Lagos",
  "Africa/Nairobi",
  "Africa/Dar_es_Salaam",
  "Africa/Johannesburg",
  "Africa/Accra",
  "Europe/London",
  "Europe/Paris",
  "Europe/Berlin",
  "America/New_York",
  "America/Chicago",
  "America/Los_Angeles",
  "America/Toronto",
  "Asia/Dubai",
  "Asia/Kolkata",
  "Asia/Singapore",
  "Australia/Sydney",
];

export default function NewOrganizationPage() {
  const router = useRouter();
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

  function set<K extends keyof typeof form>(key: K, value: string) {
    setForm((f) => ({ ...f, [key]: value }));
  }

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    if (!form.name.trim()) {
      setError("Add an organization name.");
      return;
    }
    setBusy(true);
    try {
      const org = await api.createOrganization({
        name: form.name.trim(),
        org_type: form.org_type.trim(),
        country: form.country.trim().toUpperCase(),
        currency: form.currency.trim().toUpperCase(),
        timezone: form.timezone.trim(),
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

      {error && (
        <div className="error" role="alert" style={{ marginBottom: 12 }}>
          {error}
        </div>
      )}

      <form className="card org-form" onSubmit={submit}>
        <div className="acc-card-head" style={{ marginBottom: 4 }}>
          <div>
            <h2>Organization details</h2>
            <p>
              Only the name is required. Add other details now or change them later in Organization
              settings.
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
            <label htmlFor="new-org-country">Jurisdiction</label>
            <select
              id="new-org-country"
              value={form.country}
              onChange={(e) => set("country", e.target.value)}
            >
              <option value="">Use the default (US)</option>
              {COUNTRIES.map(([code, name]) => (
                <option key={code} value={code}>
                  {name} ({code})
                </option>
              ))}
            </select>
          </div>
          <div>
            <label htmlFor="new-org-currency">Default currency</label>
            <input
              id="new-org-currency"
              value={form.currency}
              onChange={(e) => set("currency", e.target.value.toUpperCase())}
              placeholder="USD, GMD, KES…"
              maxLength={3}
            />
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
            <input
              id="new-org-tz"
              list="new-org-tzs"
              value={form.timezone}
              onChange={(e) => set("timezone", e.target.value)}
              placeholder="Use the default (UTC)"
              maxLength={64}
            />
            <datalist id="new-org-tzs">
              {TIMEZONES.map((t) => (
                <option key={t} value={t} />
              ))}
            </datalist>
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
