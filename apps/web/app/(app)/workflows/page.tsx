"use client";

// Workflows and document templates: author versioned definitions as data.
// A saved version never overwrites an old one; instances keep their version.

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { hrApi, userActionFor } from "../../../lib/api";
import { askConfirm } from "../../../lib/dialog";
import { badgeClass } from "../../../lib/ui";

type TabId = "workflows" | "documents";
type Step = { key: string; label: string; role: string };

export default function WorkflowsPage() {
  const [tab, setTab] = useState<TabId>("workflows");
  const [defs, setDefs] = useState<any[]>([]);
  const [templates, setTemplates] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState(false);

  // Workflow form
  const [wfKey, setWfKey] = useState("");
  const [wfLabel, setWfLabel] = useState("");
  const [steps, setSteps] = useState<Step[]>([{ key: "start", label: "Start", role: "" }]);

  // Document template form
  const [docKey, setDocKey] = useState("");
  const [docKind, setDocKind] = useState("payslip");
  const [docBody, setDocBody] = useState("");
  const [docActive, setDocActive] = useState(true);
  const [preview, setPreview] = useState<any>(null);

  const load = useCallback(async () => {
    setLoading(true);
    setError("");
    try {
      if (tab === "workflows") setDefs(await hrApi.workflowDefinitions());
      else setTemplates(await hrApi.documentTemplates());
    } catch (e: any) {
      setError(userActionFor(e));
    } finally {
      setLoading(false);
    }
  }, [tab]);

  useEffect(() => {
    void load();
  }, [load]);

  function editWorkflow(d: any) {
    setWfKey(d.key || "");
    setWfLabel(d.label || "");
    const list: Step[] = Array.isArray(d.steps)
      ? d.steps.map((s: any) => ({
          key: String(s.key ?? ""),
          label: String(s.label ?? ""),
          role: String(s.role ?? ""),
        }))
      : [];
    setSteps(list.length ? list : [{ key: "start", label: "Start", role: "" }]);
    setMsg(`Editing ${d.key} v${d.version}. Saving writes a new version.`);
  }

  function updateStep(i: number, patch: Partial<Step>) {
    setSteps((prev) => prev.map((s, idx) => (idx === i ? { ...s, ...patch } : s)));
  }

  async function saveWorkflow() {
    if (!wfKey.trim() || !wfLabel.trim()) {
      setError("Key and label are required.");
      return;
    }
    setBusy(true);
    setError("");
    setMsg("");
    try {
      const res: any = await hrApi.saveWorkflowDefinition({
        key: wfKey.trim(),
        label: wfLabel.trim(),
        steps: steps
          .filter((s) => s.key.trim() && s.label.trim())
          .map((s) => ({ key: s.key.trim(), label: s.label.trim(), role: s.role.trim() })),
      });
      setMsg(`Saved ${res.key} version ${res.version}.`);
      await load();
    } catch (e: any) {
      setError(userActionFor(e));
    } finally {
      setBusy(false);
    }
  }

  async function saveTemplate() {
    const key = docKey.trim();
    const kind = docKind.trim();
    const body = docBody.trim();
    if (!key || !kind || !body) {
      setError("Key, kind, and body are required.");
      return;
    }
    setBusy(true);
    setError("");
    setMsg("");
    try {
      const res: any = await hrApi.saveDocumentTemplate({ key, kind, body, active: docActive });
      setMsg(`Saved template ${res.key} version ${res.version}.`);
      setPreview(null);
      await load();
    } catch (e: any) {
      setError(userActionFor(e));
    } finally {
      setBusy(false);
    }
  }

  async function publishPreview() {
    const t = preview;
    if (!t) return;
    const key = String(t.key ?? "");
    const kind = String(t.kind ?? "");
    const body = String(t.body ?? "");
    const ok = await askConfirm({
      title: `Save ${key} as a new version?`,
      text: "The current active version becomes inactive. Documents already sent are not changed.",
      confirmLabel: "Save new version",
    });
    if (!ok) return;
    setBusy(true);
    setError("");
    setMsg("");
    try {
      const res: any = await hrApi.saveDocumentTemplate({ key, kind, body, active: true });
      setMsg(`Saved template ${res.key} version ${res.version}.`);
      setPreview(null);
      await load();
    } catch (e: any) {
      setError(userActionFor(e));
    } finally {
      setBusy(false);
    }
  }

  const tabCls = (active: boolean) => `acc-tab${active ? " on" : ""}`;

  return (
    <div>
      <div className="rec-head">
        <div>
          <span className="eyebrow">Design</span>
          <h1 style={{ marginTop: 0 }}>Workflows and documents</h1>
          <p>Build ordered workflow steps and document templates. Every save is a new version.</p>
        </div>
        <Link className="ghost btn-sm" href="/settings">
          Settings
        </Link>
      </div>

      <div className="acc-tabs" role="tablist" aria-label="Design sections">
        <button
          type="button"
          role="tab"
          aria-selected={tab === "workflows"}
          className={tabCls(tab === "workflows")}
          onClick={() => setTab("workflows")}
        >
          Workflows
        </button>
        <button
          type="button"
          role="tab"
          aria-selected={tab === "documents"}
          className={tabCls(tab === "documents")}
          onClick={() => setTab("documents")}
        >
          Document templates
        </button>
      </div>

      {error ? (
        <div className="error" role="alert">
          {error}
        </div>
      ) : null}
      {msg ? <div className="ok">{msg}</div> : null}

      {tab === "workflows" && (
        <>
          <section className="card" style={{ marginBottom: 16 }}>
            <h2 style={{ marginTop: 0 }}>Workflow editor</h2>
            <div className="row" style={{ flexWrap: "wrap", alignItems: "flex-end", gap: 10 }}>
              <label>
                Key
                <input
                  className="input"
                  value={wfKey}
                  onChange={(e) => setWfKey(e.target.value)}
                  placeholder="e.g. onboarding"
                />
              </label>
              <label>
                Label
                <input
                  className="input"
                  value={wfLabel}
                  onChange={(e) => setWfLabel(e.target.value)}
                  placeholder="e.g. Onboarding"
                />
              </label>
            </div>
            <div style={{ marginTop: 12 }}>
              <span className="eyebrow">Steps</span>
              {steps.map((s, i) => (
                <div
                  key={i}
                  className="row"
                  style={{ flexWrap: "wrap", alignItems: "flex-end", gap: 8, marginBottom: 6 }}
                >
                  <span className="muted" style={{ minWidth: 22 }}>
                    {i + 1}.
                  </span>
                  <label>
                    Step key
                    <input
                      className="input"
                      value={s.key}
                      onChange={(e) => updateStep(i, { key: e.target.value })}
                      placeholder="verify_docs"
                    />
                  </label>
                  <label>
                    Step label
                    <input
                      className="input"
                      value={s.label}
                      onChange={(e) => updateStep(i, { label: e.target.value })}
                      placeholder="Verify documents"
                    />
                  </label>
                  <label>
                    Owner role
                    <select
                      value={s.role}
                      onChange={(e) => updateStep(i, { role: e.target.value })}
                    >
                      <option value="">Any</option>
                      <option value="employee">Employee</option>
                      <option value="manager">Manager</option>
                      <option value="admin">Admin</option>
                    </select>
                  </label>
                  <button
                    type="button"
                    className="ghost btn-sm"
                    disabled={steps.length <= 1}
                    onClick={() => setSteps((prev) => prev.filter((_, idx) => idx !== i))}
                  >
                    Remove
                  </button>
                </div>
              ))}
              <div style={{ display: "flex", gap: 8, marginTop: 8, flexWrap: "wrap" }}>
                <button
                  type="button"
                  className="ghost btn-sm"
                  onClick={() => setSteps((prev) => [...prev, { key: "", label: "", role: "" }])}
                >
                  Add step
                </button>
                <button
                  type="button"
                  className="ghost btn-sm"
                  onClick={() => setSteps((prev) => [...prev].reverse())}
                >
                  Reverse order
                </button>
                <button
                  type="button"
                  className="primary btn-sm"
                  disabled={busy}
                  onClick={() => void saveWorkflow()}
                >
                  Save new version
                </button>
              </div>
            </div>
          </section>

          <div className="card">
            <h2 style={{ marginTop: 0 }}>Saved definitions</h2>
            {loading ? (
              <p className="muted" style={{ margin: 0 }}>
                Loading workflows…
              </p>
            ) : defs.length === 0 ? (
              <p className="muted" style={{ margin: 0 }}>
                No workflow definitions yet. Create one above.
              </p>
            ) : (
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>Key</th>
                      <th>Label</th>
                      <th>Version</th>
                      <th>Steps</th>
                      <th>Created</th>
                      <th />
                    </tr>
                  </thead>
                  <tbody>
                    {defs.map((d) => (
                      <tr key={d.id}>
                        <td>{d.key}</td>
                        <td>{d.label}</td>
                        <td>
                          <span className={`badge ${badgeClass("active")}`}>v{d.version}</span>
                        </td>
                        <td>
                          {Array.isArray(d.steps)
                            ? d.steps.map((s: any) => s.label || s.key).join(" → ")
                            : "—"}
                        </td>
                        <td>{String(d.created_at || "").slice(0, 10)}</td>
                        <td>
                          <button
                            type="button"
                            className="ghost btn-sm"
                            onClick={() => editWorkflow(d)}
                          >
                            Edit
                          </button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>
        </>
      )}

      {tab === "documents" && (
        <>
          <section className="card" style={{ marginBottom: 16 }}>
            <h2 style={{ marginTop: 0 }}>Document template editor</h2>
            <div className="row" style={{ flexWrap: "wrap", alignItems: "flex-end", gap: 10 }}>
              <label>
                Key
                <input
                  className="input"
                  value={docKey}
                  onChange={(e) => setDocKey(e.target.value)}
                  placeholder="e.g. payslip"
                />
              </label>
              <label>
                Kind
                <select value={docKind} onChange={(e) => setDocKind(e.target.value)}>
                  <option value="payslip">Payslip</option>
                  <option value="contract">Contract</option>
                  <option value="letter">Letter</option>
                  <option value="certificate">Certificate</option>
                  <option value="other">Other</option>
                </select>
              </label>
              <label style={{ display: "flex", gap: 6, alignItems: "center" }}>
                <input
                  type="checkbox"
                  checked={docActive}
                  onChange={(e) => setDocActive(e.target.checked)}
                />
                Set active
              </label>
            </div>
            <label>
              Body (use {"{{field}}"} placeholders)
              <textarea
                className="input"
                rows={10}
                value={docBody}
                onChange={(e) => setDocBody(e.target.value)}
                placeholder="Payslip for {{employee_name}} — period {{period}}"
                style={{ width: "100%", fontFamily: "var(--mono)" }}
              />
            </label>
            <div style={{ marginTop: 10 }}>
              <button
                type="button"
                className="primary btn-sm"
                disabled={busy}
                onClick={() => void saveTemplate()}
              >
                Save new version
              </button>
            </div>
          </section>

          <div className="card">
            <h2 style={{ marginTop: 0 }}>Templates</h2>
            {preview ? (
              <div style={{ marginBottom: 14 }}>
                <div
                  style={{
                    display: "flex",
                    justifyContent: "space-between",
                    alignItems: "center",
                    gap: 8,
                    flexWrap: "wrap",
                  }}
                >
                  <b>
                    Preview {preview.key} (v{preview.version}, {preview.kind})
                  </b>
                  <div style={{ display: "flex", gap: 8 }}>
                    <button
                      type="button"
                      className="primary btn-sm"
                      disabled={busy}
                      onClick={() => void publishPreview()}
                    >
                      Save as new version
                    </button>
                    <button type="button" className="ghost btn-sm" onClick={() => setPreview(null)}>
                      Close
                    </button>
                  </div>
                </div>
                <pre
                  style={{
                    whiteSpace: "pre-wrap",
                    background: "var(--surface-2)",
                    padding: 12,
                    borderRadius: 12,
                    marginTop: 8,
                  }}
                >
                  {preview.body}
                </pre>
              </div>
            ) : null}
            {loading ? (
              <p className="muted" style={{ margin: 0 }}>
                Loading templates…
              </p>
            ) : templates.length === 0 ? (
              <p className="muted" style={{ margin: 0 }}>
                No document templates yet.
              </p>
            ) : (
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>Key</th>
                      <th>Kind</th>
                      <th>Version</th>
                      <th>Active</th>
                      <th>Created</th>
                      <th />
                    </tr>
                  </thead>
                  <tbody>
                    {templates.map((t) => (
                      <tr key={t.id}>
                        <td>{t.key}</td>
                        <td>{t.kind}</td>
                        <td>v{t.version}</td>
                        <td>
                          <span className={`badge ${t.active ? "good" : ""}`}>
                            {t.active ? "Active" : "Old"}
                          </span>
                        </td>
                        <td>{String(t.created_at || "").slice(0, 10)}</td>
                        <td>
                          <button
                            type="button"
                            className="ghost btn-sm"
                            onClick={() => setPreview(t)}
                          >
                            Preview
                          </button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>
        </>
      )}
    </div>
  );
}
