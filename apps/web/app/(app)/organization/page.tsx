"use client";

// Organization settings: profile and custom fields, structure (teams,
// locations, departments, cost centres, projects), and legal entities.

import { useCallback, useEffect, useState } from "react";
import { api, userActionFor, type Org } from "../../../lib/api";
import { askConfirm } from "../../../lib/dialog";
import { IconPlus, IconTrash } from "../../../lib/icons";
import { MoneyInput } from "../../../components/MoneyInput";
import { currencyMinorUnits, minorToNumber } from "../../../lib/money";
import { countryLabel, currencyLabel, useReference } from "../../../lib/reference";

const ORG_TYPES = [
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
const MONTHS = [
  "January",
  "February",
  "March",
  "April",
  "May",
  "June",
  "July",
  "August",
  "September",
  "October",
  "November",
  "December",
];
type Field = { label: string; value: string };

function toForm(org: Org) {
  return {
    name: org.name ?? "",
    org_type: org.org_type ?? "",
    country: org.country ?? "",
    currency: org.currency ?? "",
    timezone: org.timezone ?? "",
    location: org.location ?? "",
    legal_name: org.legal_name ?? "",
    registration_number: org.registration_number ?? "",
    tax_id: org.tax_id ?? "",
    address: org.address ?? "",
  };
}
const EMPTY_ENTITY = {
  code: "",
  name: "",
  legal_name: "",
  registration_number: "",
  tax_id: "",
  address: "",
  timezone: "",
  country: "",
  currency: "",
  fiscal_year_start_month: 1,
  bank_details: "",
};

export default function OrganizationPage() {
  const { ref, error: refError } = useReference();
  const [tab, setTab] = useState("profile");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState("");
  const [me, setMe] = useState<any>(null);
  const [form, setForm] = useState(toForm({} as Org));
  const [fields, setFields] = useState<Field[]>([]);
  const [structure, setStructure] = useState<any>({
    teams: [],
    locations: [],
    departments: [],
    cost_centers: [],
    projects: [],
    entities: [],
  });
  const [entities, setEntities] = useState<any[]>([]);
  const [plans, setPlans] = useState<any[]>([]);
  const [positions, setPositions] = useState<any[]>([]);

  // Structure add forms
  const [teamForm, setTeamForm] = useState({ name: "", code: "", description: "" });
  const [locForm, setLocForm] = useState({
    name: "",
    kind: "office",
    city: "",
    country: "",
    timezone: "",
  });
  const [deptForm, setDeptForm] = useState({ name: "", code: "" });
  const [ccForm, setCcForm] = useState({ code: "", name: "" });
  const [projForm, setProjForm] = useState({ code: "", name: "" });
  const [planForm, setPlanForm] = useState({
    department_id: "",
    entity_id: "",
    period_month: "",
    planned: "",
    planned_cost_cents: 0,
  });
  const [posForm, setPosForm] = useState({
    code: "",
    title: "",
    department_id: "",
    entity_id: "",
    capacity: "1",
  });
  const [addOpen, setAddOpen] = useState("");

  // Entity form
  const [entityForm, setEntityForm] = useState({ ...EMPTY_ENTITY });
  const [entityEditID, setEntityEditID] = useState("");
  const [entityOpen, setEntityOpen] = useState(false);

  const load = useCallback(async () => {
    setError("");
    try {
      const m = await api.me();
      setMe(m);
      const org = await api.organization();
      setForm(toForm(org));
      setFields(
        Array.isArray(org.custom_fields)
          ? org.custom_fields.map((f) => ({ label: f.label ?? "", value: f.value ?? "" }))
          : [],
      );
      const [st, ents, hc, posList] = await Promise.all([
        api.orgStructure().catch(() => null),
        api.entities().catch(() => [] as any[]),
        api.headcount().catch(() => [] as any[]),
        api.positions().catch(() => [] as any[]),
      ]);
      if (st)
        setStructure({
          teams: [],
          locations: [],
          departments: [],
          cost_centers: [],
          projects: [],
          entities: [],
          ...st,
        });
      setEntities(Array.isArray(ents) ? ents : []);
      setPlans(Array.isArray(hc) ? hc : []);
      setPositions(Array.isArray(posList) ? posList : []);
    } catch (e: any) {
      setError(userActionFor(e));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  const canEdit = !!me && (me.role === "owner" || (me.permissions ?? []).includes("org.update"));
  const set = <K extends keyof typeof form>(k: K, v: string) => setForm((f) => ({ ...f, [k]: v }));

  async function reloadStructure() {
    const [st, ents, hc, posList] = await Promise.all([
      api.orgStructure().catch(() => null),
      api.entities().catch(() => [] as any[]),
      api.headcount().catch(() => [] as any[]),
      api.positions().catch(() => [] as any[]),
    ]);
    if (st)
      setStructure({
        teams: [],
        locations: [],
        departments: [],
        cost_centers: [],
        projects: [],
        entities: [],
        ...st,
      });
    setEntities(Array.isArray(ents) ? ents : []);
    setPlans(Array.isArray(hc) ? hc : []);
    setPositions(Array.isArray(posList) ? posList : []);
  }

  async function saveProfile(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    setMsg("");
    setBusy("profile");
    try {
      const cleanFields = fields
        .map((f) => ({ label: f.label.trim(), value: f.value.trim() }))
        .filter((f) => f.label !== "" || f.value !== "");
      if (cleanFields.some((f) => f.label === "")) {
        setError("Each custom field needs a label.");
        setBusy("");
        return;
      }
      const out = await api.updateOrganization({
        ...form,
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
        custom_fields: cleanFields,
      });
      setForm(toForm(out));
      setFields(
        Array.isArray(out.custom_fields)
          ? out.custom_fields.map((f) => ({ label: f.label ?? "", value: f.value ?? "" }))
          : [],
      );
      window.dispatchEvent(new Event("flow-org-changed"));
      setMsg("Organization profile saved.");
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }

  async function addTeam(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    setMsg("");
    setBusy("team");
    try {
      await api.createTeam({
        name: teamForm.name.trim(),
        code: teamForm.code.trim().toUpperCase(),
        description: teamForm.description.trim(),
      });
      setTeamForm({ name: "", code: "", description: "" });
      setAddOpen("");
      await reloadStructure();
      setMsg("Team added.");
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }
  async function addLocation(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    setMsg("");
    setBusy("loc");
    try {
      await api.createLocation({
        name: locForm.name.trim(),
        kind: locForm.kind,
        city: locForm.city.trim(),
        country: locForm.country.trim().toUpperCase(),
        timezone: locForm.timezone.trim(),
      });
      setLocForm({ name: "", kind: "office", city: "", country: "", timezone: "" });
      setAddOpen("");
      await reloadStructure();
      setMsg("Location added.");
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }
  async function addDept(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    setMsg("");
    setBusy("dept");
    try {
      await api.createDepartment({
        name: deptForm.name.trim(),
        code: deptForm.code.trim().toUpperCase(),
      });
      setDeptForm({ name: "", code: "" });
      setAddOpen("");
      await reloadStructure();
      setMsg("Department added.");
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }
  async function addCC(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    setMsg("");
    setBusy("cc");
    try {
      await api.createCostCenter({
        code: ccForm.code.trim().toUpperCase(),
        name: ccForm.name.trim(),
      });
      setCcForm({ code: "", name: "" });
      setAddOpen("");
      await reloadStructure();
      setMsg("Cost centre added.");
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }
  async function addProject(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    setMsg("");
    setBusy("proj");
    try {
      await api.createProject({
        code: projForm.code.trim().toUpperCase(),
        name: projForm.name.trim(),
      });
      setProjForm({ code: "", name: "" });
      setAddOpen("");
      await reloadStructure();
      setMsg("Project added.");
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }
  async function addPosition(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    setMsg("");
    const capacity = Number(posForm.capacity);
    if (!Number.isInteger(capacity) || capacity < 1) {
      setError("Capacity must be a whole number of one or more.");
      return;
    }
    setBusy("pos");
    try {
      await api.createPosition({
        code: posForm.code.trim().toUpperCase(),
        title: posForm.title.trim(),
        department_id: posForm.department_id || undefined,
        entity_id: posForm.entity_id || undefined,
        capacity,
      });
      setPosForm({ code: "", title: "", department_id: "", entity_id: "", capacity: "1" });
      setAddOpen("");
      await reloadStructure();
      setMsg("Position added.");
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }
  async function addHeadcountPlan(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    setMsg("");
    const planned = Number(planForm.planned);
    if (!planForm.period_month) {
      setError("Choose the month for this headcount plan.");
      return;
    }
    if (!Number.isInteger(planned) || planned < 0) {
      setError("Planned headcount must be a whole number of zero or more.");
      return;
    }
    setBusy("plan");
    try {
      await api.createHeadcountPlan({
        department_id: planForm.department_id || undefined,
        entity_id: planForm.entity_id || undefined,
        period_month: planForm.period_month,
        planned,
        planned_cost_cents: planForm.planned_cost_cents,
      });
      setPlanForm({
        department_id: "",
        entity_id: "",
        period_month: "",
        planned: "",
        planned_cost_cents: 0,
      });
      setAddOpen("");
      await reloadStructure();
      setMsg("Headcount plan saved.");
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }
  async function removeTeam(id: string, name: string) {
    const ok = await askConfirm({
      title: "Delete this team?",
      text: `"${name}" is removed. People in it keep their records; only the grouping goes.`,
      confirmLabel: "Delete team",
      danger: true,
    });
    if (!ok) return;
    setError("");
    setMsg("");
    setBusy("delteam");
    try {
      await api.deleteTeam(id);
      await reloadStructure();
      setMsg("Team deleted.");
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }
  async function removeLocation(id: string, name: string) {
    const ok = await askConfirm({
      title: "Delete this location?",
      text: `"${name}" is removed. People assigned to it keep their records.`,
      confirmLabel: "Delete location",
      danger: true,
    });
    if (!ok) return;
    setError("");
    setMsg("");
    setBusy("delloc");
    try {
      await api.deleteLocation(id);
      await reloadStructure();
      setMsg("Location deleted.");
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }

  function openNewEntity() {
    const main: any = entities[0];
    setEntityEditID("");
    setEntityForm({
      ...EMPTY_ENTITY,
      country: main?.country || form.country || "US",
      currency: main?.currency || form.currency || "USD",
      timezone: main?.timezone || form.timezone || "UTC",
    });
    setEntityOpen(true);
  }
  function openEditEntity(en: any) {
    setEntityEditID(en.id);
    setEntityForm({
      code: en.code ?? "",
      name: en.name ?? "",
      legal_name: en.legal_name ?? "",
      registration_number: en.registration_number ?? "",
      tax_id: en.tax_id ?? "",
      address: en.address ?? "",
      timezone: en.timezone ?? "",
      country: en.country ?? "",
      currency: en.currency ?? "",
      fiscal_year_start_month: Number(en.fiscal_year_start_month) || 1,
      bank_details: en.bank_details ?? "",
    });
    setEntityOpen(true);
  }
  async function saveEntity(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    setMsg("");
    setBusy("entity");
    try {
      const body = {
        ...entityForm,
        fiscal_year_start_month: Number(entityForm.fiscal_year_start_month) || 1,
        code: entityForm.code.trim().toUpperCase(),
      };
      if (entityEditID) await api.updateEntity(entityEditID, body);
      else await api.createEntity(body);
      setEntityOpen(false);
      setEntityEditID("");
      await reloadStructure();
      setMsg(entityEditID ? "Legal entity saved." : "Legal entity added.");
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }

  if (loading)
    return (
      <div className="card">
        <p className="muted" style={{ margin: 0 }}>
          Loading organization…
        </p>
      </div>
    );

  const tabs = [
    { id: "profile", label: "Profile" },
    { id: "structure", label: "Structure" },
    { id: "headcount", label: "Headcount plans" },
    { id: "entities", label: "Legal entities" },
  ];

  return (
    <div className="org-page">
      <div className="rec-head">
        <div>
          <span className="eyebrow">Organization</span>
          <h1>{form.name || "Organization"}</h1>
          <p>
            Profile, structure, and legal entities for this organization only. Other organizations
            in your account have their own settings and records.
          </p>
        </div>
      </div>

      {(error || refError) && (
        <div className="error" role="alert" style={{ marginBottom: 12 }}>
          {error || refError}
        </div>
      )}
      {msg && (
        <div className="result-banner" role="status" style={{ marginBottom: 12 }}>
          {msg}
        </div>
      )}

      <div className="acc-tabs" role="tablist" aria-label="Organization sections">
        {tabs.map((t) => (
          <button
            key={t.id}
            type="button"
            role="tab"
            aria-selected={tab === t.id}
            className={`acc-tab${tab === t.id ? " on" : ""}`}
            onClick={() => {
              setTab(t.id);
              setError("");
              setMsg("");
            }}
          >
            {t.label}
          </button>
        ))}
      </div>

      {tab === "profile" && (
        <form className="card org-form" onSubmit={saveProfile}>
          <div className="acc-card-head" style={{ marginBottom: 4 }}>
            <div>
              <h2>Organization profile</h2>
              <p>
                Type is free text: choose a suggestion or write your own. Custom fields hold
                anything your organization needs, such as registration details, sector, or branch
                codes.
              </p>
            </div>
          </div>
          {!canEdit && (
            <p className="acc-note" style={{ marginTop: 0 }}>
              You can view this page. Only a member with “Edit organization” can change it.
            </p>
          )}
          <div className="form-grid-2">
            <div>
              <label htmlFor="org-name">Organization name</label>
              <input
                id="org-name"
                value={form.name}
                onChange={(e) => set("name", e.target.value)}
                required
                maxLength={160}
                disabled={!canEdit}
              />
            </div>
            <div>
              <label htmlFor="org-type">Type of organization</label>
              <input
                id="org-type"
                list="org-type-list"
                value={form.org_type}
                onChange={(e) => set("org_type", e.target.value)}
                placeholder="Company, NGO, school, custom…"
                maxLength={80}
                disabled={!canEdit}
              />
              <datalist id="org-type-list">
                {ORG_TYPES.map((t) => (
                  <option key={t} value={t} />
                ))}
              </datalist>
            </div>
          </div>
          <div className="form-grid-2">
            <div>
              <label htmlFor="org-country">Country</label>
              <select
                id="org-country"
                value={form.country}
                onChange={(e) => set("country", e.target.value)}
                disabled={!canEdit}
                required
              >
                <option value="">Choose a country</option>
                {(ref?.countries ?? []).map((c) => (
                  <option key={c.code} value={c.code}>
                    {countryLabel(c)}
                  </option>
                ))}
                {form.country && !(ref?.countries ?? []).some((c) => c.code === form.country) && (
                  <option value={form.country}>{form.country}</option>
                )}
              </select>
            </div>
            <div>
              <label htmlFor="org-currency">Default currency</label>
              <select
                id="org-currency"
                value={form.currency}
                onChange={(e) => set("currency", e.target.value)}
                disabled={!canEdit}
                required
              >
                <option value="">Choose a currency</option>
                {(ref?.currencies ?? []).map((c) => (
                  <option key={c.code} value={c.code}>
                    {currencyLabel(c)}
                  </option>
                ))}
                {form.currency &&
                  !(ref?.currencies ?? []).some((c) => c.code === form.currency) && (
                    <option value={form.currency}>{form.currency}</option>
                  )}
              </select>
            </div>
          </div>
          <div className="form-grid-2">
            <div>
              <label htmlFor="org-location">Location</label>
              <input
                id="org-location"
                value={form.location}
                onChange={(e) => set("location", e.target.value)}
                placeholder="City or region"
                maxLength={200}
                disabled={!canEdit}
              />
            </div>
            <div>
              <label htmlFor="org-tz">Time zone</label>
              <select
                id="org-tz"
                value={form.timezone}
                onChange={(e) => set("timezone", e.target.value)}
                disabled={!canEdit}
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
          <div className="form-grid-2">
            <div>
              <label htmlFor="org-legal">Registered legal name</label>
              <input
                id="org-legal"
                value={form.legal_name}
                onChange={(e) => set("legal_name", e.target.value)}
                maxLength={200}
                disabled={!canEdit}
              />
            </div>
            <div>
              <label htmlFor="org-reg">Registration number</label>
              <input
                id="org-reg"
                value={form.registration_number}
                onChange={(e) => set("registration_number", e.target.value)}
                maxLength={80}
                disabled={!canEdit}
              />
            </div>
          </div>
          <div className="form-grid-2">
            <div>
              <label htmlFor="org-tax">Tax ID</label>
              <input
                id="org-tax"
                value={form.tax_id}
                onChange={(e) => set("tax_id", e.target.value)}
                maxLength={80}
                disabled={!canEdit}
              />
            </div>
            <div>
              <label htmlFor="org-address">Address</label>
              <input
                id="org-address"
                value={form.address}
                onChange={(e) => set("address", e.target.value)}
                maxLength={400}
                disabled={!canEdit}
              />
            </div>
          </div>

          <div className="org-custom">
            <div className="acc-card-head" style={{ marginBottom: 6 }}>
              <div>
                <h3>Custom fields</h3>
                <p>
                  Add your own labels and values. These appear on this organization's profile only.
                </p>
              </div>
              {canEdit && (
                <button
                  type="button"
                  className="ghost btn-sm"
                  onClick={() => setFields((f) => [...f, { label: "", value: "" }])}
                >
                  <IconPlus width={14} height={14} /> Add field
                </button>
              )}
            </div>
            {fields.length === 0 ? (
              <p className="acc-empty" style={{ padding: "12px 0" }}>
                No custom fields yet.
              </p>
            ) : (
              fields.map((f, i) => (
                <div key={i} className="org-fieldrow">
                  <input
                    aria-label={`Custom field ${i + 1} label`}
                    value={f.label}
                    onChange={(e) =>
                      setFields((list) =>
                        list.map((x, j) => (j === i ? { ...x, label: e.target.value } : x)),
                      )
                    }
                    placeholder="Label (e.g. Sector)"
                    maxLength={80}
                    disabled={!canEdit}
                  />
                  <input
                    aria-label={`Custom field ${i + 1} value`}
                    value={f.value}
                    onChange={(e) =>
                      setFields((list) =>
                        list.map((x, j) => (j === i ? { ...x, value: e.target.value } : x)),
                      )
                    }
                    placeholder="Value (e.g. Education)"
                    maxLength={400}
                    disabled={!canEdit}
                  />
                  {canEdit && (
                    <button
                      type="button"
                      className="ghost btn-sm"
                      aria-label={`Remove custom field ${i + 1}`}
                      onClick={() => setFields((list) => list.filter((_, j) => j !== i))}
                    >
                      <IconTrash width={14} height={14} />
                    </button>
                  )}
                </div>
              ))
            )}
          </div>

          {canEdit && (
            <div className="row" style={{ gap: 8, marginTop: 12 }}>
              <button type="submit" className="primary" disabled={busy !== ""}>
                {busy === "profile" ? "Saving…" : "Save profile"}
              </button>
            </div>
          )}
        </form>
      )}

      {tab === "structure" && (
        <div className="org-struct-grid">
          {!canEdit && (
            <p className="acc-note" style={{ gridColumn: "1 / -1", margin: 0 }}>
              You can view the structure. Only a member with “Edit organization” can change it.
            </p>
          )}

          <section className="acc-card">
            <div className="acc-card-head">
              <div>
                <h2>Teams</h2>
                <p>Groups of people who work together.</p>
              </div>
              {canEdit && (
                <button
                  type="button"
                  className="ghost btn-sm"
                  onClick={() => setAddOpen(addOpen === "team" ? "" : "team")}
                >
                  <IconPlus width={14} height={14} /> Add team
                </button>
              )}
            </div>
            {addOpen === "team" && canEdit && (
              <form className="org-miniform" onSubmit={addTeam}>
                <div className="form-grid-2">
                  <div>
                    <label htmlFor="team-name">Team name</label>
                    <input
                      id="team-name"
                      value={teamForm.name}
                      onChange={(e) => setTeamForm({ ...teamForm, name: e.target.value })}
                      placeholder="Finance"
                      required
                      maxLength={120}
                    />
                  </div>
                  <div>
                    <label htmlFor="team-code">Code</label>
                    <input
                      id="team-code"
                      value={teamForm.code}
                      onChange={(e) =>
                        setTeamForm({ ...teamForm, code: e.target.value.toUpperCase() })
                      }
                      placeholder="FIN"
                      maxLength={16}
                    />
                  </div>
                </div>
                <div>
                  <label htmlFor="team-desc">Description</label>
                  <input
                    id="team-desc"
                    value={teamForm.description}
                    onChange={(e) => setTeamForm({ ...teamForm, description: e.target.value })}
                    placeholder="Optional"
                    maxLength={300}
                  />
                </div>
                <div className="row" style={{ gap: 8 }}>
                  <button type="submit" className="primary btn-sm" disabled={busy !== ""}>
                    {busy === "team" ? "Adding…" : "Add team"}
                  </button>
                  <button type="button" className="ghost btn-sm" onClick={() => setAddOpen("")}>
                    Cancel
                  </button>
                </div>
              </form>
            )}
            <ul className="org-list">
              {(structure.teams ?? []).length === 0 && (
                <li className="acc-empty">No teams yet. Add a team to group people.</li>
              )}
              {(structure.teams ?? []).map((t: any) => (
                <li key={t.id}>
                  <span>
                    <b>{t.name}</b>
                    {t.code ? <em>{t.code}</em> : null}
                    {t.description ? <span>{t.description}</span> : null}
                  </span>
                  {canEdit && (
                    <button
                      type="button"
                      className="ghost btn-sm"
                      aria-label={`Delete team ${t.name}`}
                      disabled={busy !== ""}
                      onClick={() => void removeTeam(t.id, t.name)}
                    >
                      <IconTrash width={14} height={14} />
                    </button>
                  )}
                </li>
              ))}
            </ul>
          </section>

          <section className="acc-card">
            <div className="acc-card-head">
              <div>
                <h2>Locations</h2>
                <p>Offices, branches, sites, or remote bases.</p>
              </div>
              {canEdit && (
                <button
                  type="button"
                  className="ghost btn-sm"
                  onClick={() => setAddOpen(addOpen === "loc" ? "" : "loc")}
                >
                  <IconPlus width={14} height={14} /> Add location
                </button>
              )}
            </div>
            {addOpen === "loc" && canEdit && (
              <form className="org-miniform" onSubmit={addLocation}>
                <div className="form-grid-2">
                  <div>
                    <label htmlFor="loc-name">Location name</label>
                    <input
                      id="loc-name"
                      value={locForm.name}
                      onChange={(e) => setLocForm({ ...locForm, name: e.target.value })}
                      placeholder="Head office"
                      required
                      maxLength={120}
                    />
                  </div>
                  <div>
                    <label htmlFor="loc-kind">Kind</label>
                    <select
                      id="loc-kind"
                      value={locForm.kind}
                      onChange={(e) => setLocForm({ ...locForm, kind: e.target.value })}
                    >
                      <option value="office">Office</option>
                      <option value="branch">Branch</option>
                      <option value="site">Site</option>
                      <option value="remote">Remote</option>
                      <option value="other">Other</option>
                    </select>
                  </div>
                </div>
                <div className="form-grid-3">
                  <div>
                    <label htmlFor="loc-city">City</label>
                    <input
                      id="loc-city"
                      value={locForm.city}
                      onChange={(e) => setLocForm({ ...locForm, city: e.target.value })}
                      maxLength={100}
                    />
                  </div>
                  <div>
                    <label htmlFor="loc-country">Country</label>
                    <select
                      id="loc-country"
                      value={locForm.country}
                      onChange={(e) => setLocForm({ ...locForm, country: e.target.value })}
                    >
                      <option value="">Choose a country</option>
                      {(ref?.countries ?? []).map((c) => (
                        <option key={c.code} value={c.code}>
                          {countryLabel(c)}
                        </option>
                      ))}
                      {locForm.country &&
                        !(ref?.countries ?? []).some((c) => c.code === locForm.country) && (
                          <option value={locForm.country}>{locForm.country}</option>
                        )}
                    </select>
                  </div>
                  <div>
                    <label htmlFor="loc-tz">Time zone</label>
                    <select
                      id="loc-tz"
                      value={locForm.timezone}
                      onChange={(e) => setLocForm({ ...locForm, timezone: e.target.value })}
                    >
                      <option value="">Choose a time zone</option>
                      {(ref?.timezones ?? []).map((t) => (
                        <option key={t} value={t}>
                          {t}
                        </option>
                      ))}
                      {locForm.timezone && !(ref?.timezones ?? []).includes(locForm.timezone) && (
                        <option value={locForm.timezone}>{locForm.timezone}</option>
                      )}
                    </select>
                  </div>
                </div>
                <div className="row" style={{ gap: 8 }}>
                  <button type="submit" className="primary btn-sm" disabled={busy !== ""}>
                    {busy === "loc" ? "Adding…" : "Add location"}
                  </button>
                  <button type="button" className="ghost btn-sm" onClick={() => setAddOpen("")}>
                    Cancel
                  </button>
                </div>
              </form>
            )}
            <ul className="org-list">
              {(structure.locations ?? []).length === 0 && (
                <li className="acc-empty">No locations yet.</li>
              )}
              {(structure.locations ?? []).map((l: any) => (
                <li key={l.id}>
                  <span>
                    <b>{l.name}</b>
                    {l.kind ? <em>{l.kind}</em> : null}
                    {[l.city, l.country].filter(Boolean).join(", ") ? (
                      <span>{[l.city, l.country].filter(Boolean).join(", ")}</span>
                    ) : null}
                  </span>
                  {canEdit && (
                    <button
                      type="button"
                      className="ghost btn-sm"
                      aria-label={`Delete location ${l.name}`}
                      disabled={busy !== ""}
                      onClick={() => void removeLocation(l.id, l.name)}
                    >
                      <IconTrash width={14} height={14} />
                    </button>
                  )}
                </li>
              ))}
            </ul>
          </section>

          <section className="acc-card">
            <div className="acc-card-head">
              <div>
                <h2>Departments</h2>
                <p>Reporting areas used by payroll and finance.</p>
              </div>
              {canEdit && (
                <button
                  type="button"
                  className="ghost btn-sm"
                  onClick={() => setAddOpen(addOpen === "dept" ? "" : "dept")}
                >
                  <IconPlus width={14} height={14} /> Add department
                </button>
              )}
            </div>
            {addOpen === "dept" && canEdit && (
              <form className="org-miniform" onSubmit={addDept}>
                <div className="form-grid-2">
                  <div>
                    <label htmlFor="dept-name">Department name</label>
                    <input
                      id="dept-name"
                      value={deptForm.name}
                      onChange={(e) => setDeptForm({ ...deptForm, name: e.target.value })}
                      placeholder="Operations"
                      required
                      maxLength={120}
                    />
                  </div>
                  <div>
                    <label htmlFor="dept-code">Code</label>
                    <input
                      id="dept-code"
                      value={deptForm.code}
                      onChange={(e) =>
                        setDeptForm({ ...deptForm, code: e.target.value.toUpperCase() })
                      }
                      placeholder="OPS"
                      maxLength={16}
                    />
                  </div>
                </div>
                <div className="row" style={{ gap: 8 }}>
                  <button type="submit" className="primary btn-sm" disabled={busy !== ""}>
                    {busy === "dept" ? "Adding…" : "Add department"}
                  </button>
                  <button type="button" className="ghost btn-sm" onClick={() => setAddOpen("")}>
                    Cancel
                  </button>
                </div>
              </form>
            )}
            <ul className="org-list">
              {(structure.departments ?? []).length === 0 && (
                <li className="acc-empty">No departments yet.</li>
              )}
              {(structure.departments ?? []).map((d: any) => (
                <li key={d.id}>
                  <span>
                    <b>{d.name}</b>
                    {d.code ? <em>{d.code}</em> : null}
                  </span>
                </li>
              ))}
            </ul>
          </section>

          <section className="acc-card">
            <div className="acc-card-head">
              <div>
                <h2>Positions</h2>
                <p>
                  Named slots with a capacity. A vacant slot holds no pay until a person fills it.
                </p>
              </div>
              {canEdit && (
                <button
                  type="button"
                  className="ghost btn-sm"
                  onClick={() => setAddOpen(addOpen === "pos" ? "" : "pos")}
                >
                  <IconPlus width={14} height={14} /> Add position
                </button>
              )}
            </div>
            {addOpen === "pos" && canEdit && (
              <form className="org-miniform" onSubmit={addPosition}>
                <div className="form-grid-2">
                  <div>
                    <label htmlFor="pos-code">Code</label>
                    <input
                      id="pos-code"
                      value={posForm.code}
                      onChange={(e) =>
                        setPosForm({ ...posForm, code: e.target.value.toUpperCase() })
                      }
                      placeholder="POS-ACC"
                      required
                      maxLength={24}
                    />
                  </div>
                  <div>
                    <label htmlFor="pos-title">Title</label>
                    <input
                      id="pos-title"
                      value={posForm.title}
                      onChange={(e) => setPosForm({ ...posForm, title: e.target.value })}
                      placeholder="Accountant"
                      required
                      maxLength={120}
                    />
                  </div>
                </div>
                <div className="form-grid-2">
                  <div>
                    <label htmlFor="pos-dept">Department</label>
                    <select
                      id="pos-dept"
                      value={posForm.department_id}
                      onChange={(e) => setPosForm({ ...posForm, department_id: e.target.value })}
                    >
                      <option value="">No department</option>
                      {(structure.departments ?? []).map((d: any) => (
                        <option key={d.id} value={d.id}>
                          {d.name}
                        </option>
                      ))}
                    </select>
                  </div>
                  <div>
                    <label htmlFor="pos-entity">Legal entity</label>
                    <select
                      id="pos-entity"
                      value={posForm.entity_id}
                      onChange={(e) => setPosForm({ ...posForm, entity_id: e.target.value })}
                    >
                      <option value="">All legal entities</option>
                      {entities.map((en: any) => (
                        <option key={en.id} value={en.id}>
                          {en.name}
                        </option>
                      ))}
                    </select>
                  </div>
                </div>
                <div>
                  <label htmlFor="pos-capacity">Capacity (people)</label>
                  <input
                    id="pos-capacity"
                    type="number"
                    min={1}
                    step={1}
                    value={posForm.capacity}
                    onChange={(e) => setPosForm({ ...posForm, capacity: e.target.value })}
                    required
                  />
                </div>
                <div className="row" style={{ gap: 8 }}>
                  <button type="submit" className="primary btn-sm" disabled={busy !== ""}>
                    {busy === "pos" ? "Adding…" : "Add position"}
                  </button>
                  <button type="button" className="ghost btn-sm" onClick={() => setAddOpen("")}>
                    Cancel
                  </button>
                </div>
              </form>
            )}
            <ul className="org-list">
              {positions.length === 0 && <li className="acc-empty">No positions yet.</li>}
              {positions.map((p: any) => (
                <li key={p.id}>
                  <span>
                    <b>{p.title}</b>
                    <em>{p.code}</em>
                    {p.department_id ? (
                      <em>
                        {(structure.departments ?? []).find((d: any) => d.id === p.department_id)
                          ?.name ?? ""}
                      </em>
                    ) : null}
                  </span>
                  <span className="muted">
                    {p.filled ? "Filled" : "Vacant"} · capacity {p.capacity ?? 1}
                    {p.active === false ? " · Inactive" : ""}
                  </span>
                </li>
              ))}
            </ul>
          </section>

          <section className="acc-card">
            <div className="acc-card-head">
              <div>
                <h2>Cost centres</h2>
                <p>Codes that collect cost in the ledger.</p>
              </div>
              {canEdit && (
                <button
                  type="button"
                  className="ghost btn-sm"
                  onClick={() => setAddOpen(addOpen === "cc" ? "" : "cc")}
                >
                  <IconPlus width={14} height={14} /> Add cost centre
                </button>
              )}
            </div>
            {addOpen === "cc" && canEdit && (
              <form className="org-miniform" onSubmit={addCC}>
                <div className="form-grid-2">
                  <div>
                    <label htmlFor="cc-code">Code</label>
                    <input
                      id="cc-code"
                      value={ccForm.code}
                      onChange={(e) => setCcForm({ ...ccForm, code: e.target.value.toUpperCase() })}
                      placeholder="CC-ADMIN"
                      required
                      maxLength={24}
                    />
                  </div>
                  <div>
                    <label htmlFor="cc-name">Name</label>
                    <input
                      id="cc-name"
                      value={ccForm.name}
                      onChange={(e) => setCcForm({ ...ccForm, name: e.target.value })}
                      placeholder="Administration"
                      required
                      maxLength={120}
                    />
                  </div>
                </div>
                <div className="row" style={{ gap: 8 }}>
                  <button type="submit" className="primary btn-sm" disabled={busy !== ""}>
                    {busy === "cc" ? "Adding…" : "Add cost centre"}
                  </button>
                  <button type="button" className="ghost btn-sm" onClick={() => setAddOpen("")}>
                    Cancel
                  </button>
                </div>
              </form>
            )}
            <ul className="org-list">
              {(structure.cost_centers ?? []).length === 0 && (
                <li className="acc-empty">No cost centres yet.</li>
              )}
              {(structure.cost_centers ?? []).map((c: any) => (
                <li key={c.id}>
                  <span>
                    <b>{c.name}</b>
                    <em>{c.code}</em>
                    {c.active === false ? <span>Inactive</span> : null}
                  </span>
                </li>
              ))}
            </ul>
          </section>

          <section className="acc-card">
            <div className="acc-card-head">
              <div>
                <h2>Projects</h2>
                <p>Work or grants that need their own tracking.</p>
              </div>
              {canEdit && (
                <button
                  type="button"
                  className="ghost btn-sm"
                  onClick={() => setAddOpen(addOpen === "proj" ? "" : "proj")}
                >
                  <IconPlus width={14} height={14} /> Add project
                </button>
              )}
            </div>
            {addOpen === "proj" && canEdit && (
              <form className="org-miniform" onSubmit={addProject}>
                <div className="form-grid-2">
                  <div>
                    <label htmlFor="proj-code">Code</label>
                    <input
                      id="proj-code"
                      value={projForm.code}
                      onChange={(e) =>
                        setProjForm({ ...projForm, code: e.target.value.toUpperCase() })
                      }
                      placeholder="PRJ-2026-01"
                      required
                      maxLength={24}
                    />
                  </div>
                  <div>
                    <label htmlFor="proj-name">Name</label>
                    <input
                      id="proj-name"
                      value={projForm.name}
                      onChange={(e) => setProjForm({ ...projForm, name: e.target.value })}
                      placeholder="Water access project"
                      required
                      maxLength={120}
                    />
                  </div>
                </div>
                <div className="row" style={{ gap: 8 }}>
                  <button type="submit" className="primary btn-sm" disabled={busy !== ""}>
                    {busy === "proj" ? "Adding…" : "Add project"}
                  </button>
                  <button type="button" className="ghost btn-sm" onClick={() => setAddOpen("")}>
                    Cancel
                  </button>
                </div>
              </form>
            )}
            <ul className="org-list">
              {(structure.projects ?? []).length === 0 && (
                <li className="acc-empty">No projects yet.</li>
              )}
              {(structure.projects ?? []).map((p: any) => (
                <li key={p.id}>
                  <span>
                    <b>{p.name}</b>
                    <em>{p.code}</em>
                    {p.active === false ? <span>Inactive</span> : null}
                  </span>
                </li>
              ))}
            </ul>
          </section>
        </div>
      )}

      {tab === "headcount" && (
        <section className="acc-card">
          <div className="acc-card-head">
            <div>
              <h2>Headcount plans</h2>
              <p>
                Planned people and planned cost per department and month. The plan is saved per
                month and shows in reports beside the actual headcount.
              </p>
            </div>
            {canEdit && (
              <button
                type="button"
                className="primary btn-sm"
                onClick={() => setAddOpen(addOpen === "plan" ? "" : "plan")}
              >
                <IconPlus width={14} height={14} /> Add plan
              </button>
            )}
          </div>
          {addOpen === "plan" && canEdit && (
            <form className="org-miniform" onSubmit={addHeadcountPlan}>
              <div className="form-grid-2">
                <div>
                  <label htmlFor="plan-month">Month</label>
                  <input
                    id="plan-month"
                    type="month"
                    value={planForm.period_month}
                    onChange={(e) => setPlanForm({ ...planForm, period_month: e.target.value })}
                    required
                  />
                </div>
                <div>
                  <label htmlFor="plan-planned">Planned headcount</label>
                  <input
                    id="plan-planned"
                    type="number"
                    min={0}
                    step={1}
                    value={planForm.planned}
                    onChange={(e) => setPlanForm({ ...planForm, planned: e.target.value })}
                    placeholder="3"
                    required
                  />
                </div>
              </div>
              <div className="form-grid-2">
                <div>
                  <label htmlFor="plan-dept">Department</label>
                  <select
                    id="plan-dept"
                    value={planForm.department_id}
                    onChange={(e) => setPlanForm({ ...planForm, department_id: e.target.value })}
                  >
                    <option value="">All departments</option>
                    {(structure.departments ?? []).map((d: any) => (
                      <option key={d.id} value={d.id}>
                        {d.name}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label htmlFor="plan-entity">Legal entity</label>
                  <select
                    id="plan-entity"
                    value={planForm.entity_id}
                    onChange={(e) => setPlanForm({ ...planForm, entity_id: e.target.value })}
                  >
                    <option value="">All legal entities</option>
                    {entities.map((en: any) => (
                      <option key={en.id} value={en.id}>
                        {en.name}
                      </option>
                    ))}
                  </select>
                </div>
              </div>
              <div>
                <label htmlFor="plan-cost">
                  Planned cost ({form.currency || "company currency"})
                </label>
                <MoneyInput
                  id="plan-cost"
                  value={planForm.planned_cost_cents}
                  currency={form.currency}
                  onChange={(minor) => setPlanForm({ ...planForm, planned_cost_cents: minor })}
                  placeholder="0.00"
                />
              </div>
              <div className="row" style={{ gap: 8 }}>
                <button type="submit" className="primary btn-sm" disabled={busy !== ""}>
                  {busy === "plan" ? "Saving…" : "Save plan"}
                </button>
                <button type="button" className="ghost btn-sm" onClick={() => setAddOpen("")}>
                  Cancel
                </button>
              </div>
            </form>
          )}
          <ul className="org-list">
            {plans.length === 0 && <li className="acc-empty">No headcount plans yet.</li>}
            {plans.map((p: any) => (
              <li key={p.id}>
                <span>
                  <b>{p.period_month}</b>
                  <em>{p.department || "All departments"}</em>
                  <em>{p.entity || "All legal entities"}</em>
                </span>
                <span className="muted">
                  Planned {p.planned} · Cost{" "}
                  {minorToNumber(Number(p.planned_cost_cents ?? 0), form.currency).toFixed(
                    currencyMinorUnits(form.currency),
                  )}{" "}
                  {form.currency}
                </span>
              </li>
            ))}
          </ul>
        </section>
      )}

      {tab === "entities" && (
        <>
          <section className="acc-card">
            <div className="acc-card-head">
              <div>
                <h2>Legal entities</h2>
                <p>
                  Each legal entity has its own name, country, currency, fiscal year, and bank
                  details. Records belong to the legal entity you choose on finance and payroll
                  screens. Each organization starts with one entity.
                </p>
              </div>
              {canEdit && (
                <button type="button" className="primary btn-sm" onClick={openNewEntity}>
                  <IconPlus width={14} height={14} /> Add legal entity
                </button>
              )}
            </div>
            {entities.length === 0 ? (
              <div className="acc-empty">No legal entities yet.</div>
            ) : (
              <div className="org-entity-grid">
                {entities.map((en) => (
                  <div key={en.id} className="org-entity-card">
                    <div className="org-entity-head">
                      <div>
                        <span className="badge accent">{en.code}</span>
                        {en.active === false && <span className="badge muted">Inactive</span>}
                      </div>
                      {canEdit && (
                        <button
                          type="button"
                          className="ghost btn-sm"
                          onClick={() => openEditEntity(en)}
                        >
                          Edit
                        </button>
                      )}
                    </div>
                    <h3>{en.name}</h3>
                    {en.legal_name && en.legal_name !== en.name && (
                      <p className="org-entity-legal">{en.legal_name}</p>
                    )}
                    <dl className="org-entity-meta">
                      <div>
                        <dt>Country</dt>
                        <dd>{en.country || "Not set"}</dd>
                      </div>
                      <div>
                        <dt>Currency</dt>
                        <dd>{en.currency || "Not set"}</dd>
                      </div>
                      <div>
                        <dt>Fiscal year starts</dt>
                        <dd>{MONTHS[(Number(en.fiscal_year_start_month) || 1) - 1]}</dd>
                      </div>
                      <div>
                        <dt>Time zone</dt>
                        <dd>{en.timezone || "Not set"}</dd>
                      </div>
                      {en.registration_number && (
                        <div>
                          <dt>Registration no.</dt>
                          <dd>{en.registration_number}</dd>
                        </div>
                      )}
                      {en.tax_id && (
                        <div>
                          <dt>Tax ID</dt>
                          <dd>{en.tax_id}</dd>
                        </div>
                      )}
                      {en.address && (
                        <div>
                          <dt>Address</dt>
                          <dd>{en.address}</dd>
                        </div>
                      )}
                      {en.bank_details && (
                        <div>
                          <dt>Bank details</dt>
                          <dd>{en.bank_details}</dd>
                        </div>
                      )}
                    </dl>
                  </div>
                ))}
              </div>
            )}
          </section>

          {entityOpen && canEdit && (
            <section className="acc-card">
              <div className="acc-card-head">
                <div>
                  <h2>{entityEditID ? "Edit legal entity" : "Add legal entity"}</h2>
                  <p>
                    {entityEditID
                      ? "Change the details of this legal entity. Its code stays the same."
                      : "Use a short code, such as MAIN or BR2. The code is used on records and cannot change after you save."}
                  </p>
                </div>
              </div>
              <form className="org-form" onSubmit={saveEntity}>
                <div className="form-grid-3">
                  <div>
                    <label htmlFor="ent-code">Code</label>
                    <input
                      id="ent-code"
                      value={entityForm.code}
                      onChange={(e) =>
                        setEntityForm({ ...entityForm, code: e.target.value.toUpperCase() })
                      }
                      placeholder="BR2"
                      required
                      maxLength={24}
                      disabled={!!entityEditID}
                    />
                  </div>
                  <div>
                    <label htmlFor="ent-name">Entity name</label>
                    <input
                      id="ent-name"
                      value={entityForm.name}
                      onChange={(e) => setEntityForm({ ...entityForm, name: e.target.value })}
                      placeholder="Lake View Foundation — Branch 2"
                      required
                      maxLength={160}
                    />
                  </div>
                  <div>
                    <label htmlFor="ent-legal">Registered legal name</label>
                    <input
                      id="ent-legal"
                      value={entityForm.legal_name}
                      onChange={(e) => setEntityForm({ ...entityForm, legal_name: e.target.value })}
                      placeholder="Defaults to the entity name"
                      maxLength={200}
                    />
                  </div>
                </div>
                <div className="form-grid-3">
                  <div>
                    <label htmlFor="ent-country">Country</label>
                    <select
                      id="ent-country"
                      value={entityForm.country}
                      onChange={(e) => setEntityForm({ ...entityForm, country: e.target.value })}
                      required
                    >
                      <option value="">Choose a country</option>
                      {(ref?.countries ?? []).map((c) => (
                        <option key={c.code} value={c.code}>
                          {countryLabel(c)}
                        </option>
                      ))}
                      {entityForm.country &&
                        !(ref?.countries ?? []).some((c) => c.code === entityForm.country) && (
                          <option value={entityForm.country}>{entityForm.country}</option>
                        )}
                    </select>
                  </div>
                  <div>
                    <label htmlFor="ent-currency">Currency</label>
                    <select
                      id="ent-currency"
                      value={entityForm.currency}
                      onChange={(e) => setEntityForm({ ...entityForm, currency: e.target.value })}
                      required
                    >
                      <option value="">Choose a currency</option>
                      {(ref?.currencies ?? []).map((c) => (
                        <option key={c.code} value={c.code}>
                          {currencyLabel(c)}
                        </option>
                      ))}
                      {entityForm.currency &&
                        !(ref?.currencies ?? []).some((c) => c.code === entityForm.currency) && (
                          <option value={entityForm.currency}>{entityForm.currency}</option>
                        )}
                    </select>
                  </div>
                  <div>
                    <label htmlFor="ent-fy">Fiscal year starts</label>
                    <select
                      id="ent-fy"
                      value={entityForm.fiscal_year_start_month}
                      onChange={(e) =>
                        setEntityForm({
                          ...entityForm,
                          fiscal_year_start_month: Number(e.target.value),
                        })
                      }
                    >
                      {MONTHS.map((m, i) => (
                        <option key={m} value={i + 1}>
                          {m}
                        </option>
                      ))}
                    </select>
                  </div>
                </div>
                <div className="form-grid-2">
                  <div>
                    <label htmlFor="ent-reg">Registration number</label>
                    <input
                      id="ent-reg"
                      value={entityForm.registration_number}
                      onChange={(e) =>
                        setEntityForm({ ...entityForm, registration_number: e.target.value })
                      }
                      maxLength={80}
                    />
                  </div>
                  <div>
                    <label htmlFor="ent-tax">Tax ID</label>
                    <input
                      id="ent-tax"
                      value={entityForm.tax_id}
                      onChange={(e) => setEntityForm({ ...entityForm, tax_id: e.target.value })}
                      maxLength={80}
                    />
                  </div>
                </div>
                <div className="form-grid-2">
                  <div>
                    <label htmlFor="ent-address">Address</label>
                    <input
                      id="ent-address"
                      value={entityForm.address}
                      onChange={(e) => setEntityForm({ ...entityForm, address: e.target.value })}
                      maxLength={400}
                    />
                  </div>
                  <div>
                    <label htmlFor="ent-tz">Time zone</label>
                    <select
                      id="ent-tz"
                      value={entityForm.timezone}
                      onChange={(e) => setEntityForm({ ...entityForm, timezone: e.target.value })}
                      required
                    >
                      <option value="">Choose a time zone</option>
                      {(ref?.timezones ?? []).map((t) => (
                        <option key={t} value={t}>
                          {t}
                        </option>
                      ))}
                      {entityForm.timezone &&
                        !(ref?.timezones ?? []).includes(entityForm.timezone) && (
                          <option value={entityForm.timezone}>{entityForm.timezone}</option>
                        )}
                    </select>
                  </div>
                </div>
                <div>
                  <label htmlFor="ent-bank">Bank details</label>
                  <textarea
                    id="ent-bank"
                    rows={2}
                    value={entityForm.bank_details}
                    onChange={(e) => setEntityForm({ ...entityForm, bank_details: e.target.value })}
                    placeholder="Bank name, account name, account number, branch or SWIFT"
                    maxLength={1000}
                  />
                </div>
                <div className="row" style={{ gap: 8 }}>
                  <button type="submit" className="primary btn-sm" disabled={busy !== ""}>
                    {busy === "entity"
                      ? "Saving…"
                      : entityEditID
                        ? "Save legal entity"
                        : "Add legal entity"}
                  </button>
                  <button
                    type="button"
                    className="ghost btn-sm"
                    onClick={() => {
                      setEntityOpen(false);
                      setEntityEditID("");
                    }}
                  >
                    Cancel
                  </button>
                </div>
              </form>
            </section>
          )}
        </>
      )}
    </div>
  );
}
