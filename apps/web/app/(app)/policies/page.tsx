"use client";

// Policy versions, applicability, and acknowledgement.
import { useEffect, useState } from "react";
import { api, hrApi, userActionFor } from "../../../lib/api";
import { badgeClass } from "../../../lib/ui";

export default function PoliciesPage() {
  const [employees, setEmployees] = useState<any[]>([]);
  const [policies, setPolicies] = useState<any[]>([]);
  const [selected, setSelected] = useState<string>("");
  const [versions, setVersions] = useState<any[]>([]);
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState("");

  const [policyTitle, setPolicyTitle] = useState("");
  const [policyBody, setPolicyBody] = useState("");
  const [versionTitle, setVersionTitle] = useState("");
  const [versionBody, setVersionBody] = useState("");
  const [effectiveFrom, setEffectiveFrom] = useState("");
  const [reviewOn, setReviewOn] = useState("");
  const [ackEmp, setAckEmp] = useState("");

  async function loadPolicies() {
    setError("");
    try {
      const [e, p] = await Promise.all([
        api.employees().catch(() => ({ items: [] })),
        hrApi.policies().catch(() => []),
      ]);
      setEmployees(e?.items ?? e ?? []);
      setPolicies(p ?? []);
    } catch (err: any) {
      setError(userActionFor(err));
    }
  }
  useEffect(() => {
    void loadPolicies();
  }, []);

  async function loadVersions(id: string) {
    setSelected(id);
    setError("");
    try {
      const v = await hrApi.policyVersions(id);
      setVersions(v ?? []);
    } catch (err: any) {
      setError(userActionFor(err));
    }
  }

  async function run(key: string, fn: () => Promise<unknown>, ok: string) {
    setBusy(key);
    setError("");
    setMsg("");
    try {
      await fn();
      setMsg(ok);
      await loadPolicies();
      if (selected) await loadVersions(selected);
    } catch (e: any) {
      setError(userActionFor(e));
    } finally {
      setBusy("");
    }
  }

  return (
    <div className="page">
      <div className="page-head">
        <h1 className="page-title">Policies</h1>
        <p className="muted">
          Versions, applicability, effective and review dates, and acknowledgement.
        </p>
      </div>
      {error ? <div className="alert error">{error}</div> : null}
      {msg ? <div className="alert success">{msg}</div> : null}

      <div className="grid cols2">
        <section className="card">
          <h3 style={{ marginTop: 0 }}>Create policy</h3>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              void run(
                "policy",
                async () => {
                  await hrApi.createPolicy({ title: policyTitle.trim(), body: policyBody.trim() });
                  setPolicyTitle("");
                  setPolicyBody("");
                },
                "Policy created.",
              );
            }}
            style={{ display: "grid", gap: 8 }}
          >
            <label>
              Title
              <input
                className="input"
                value={policyTitle}
                onChange={(e) => setPolicyTitle(e.target.value)}
                required
              />
            </label>
            <label>
              Body
              <textarea
                className="input"
                value={policyBody}
                onChange={(e) => setPolicyBody(e.target.value)}
                rows={4}
              />
            </label>
            <button className="primary btn-sm" type="submit" disabled={busy !== ""}>
              Create policy
            </button>
          </form>

          <h3>Policies</h3>
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Title</th>
                  <th />
                </tr>
              </thead>
              <tbody>
                {policies.map((p) => (
                  <tr key={p.id}>
                    <td>{p.title}</td>
                    <td>
                      <button
                        type="button"
                        className="ghost btn-sm"
                        onClick={() => void loadVersions(p.id)}
                      >
                        Versions
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>

        <section className="card">
          <h3 style={{ marginTop: 0 }}>Versions for selected policy</h3>
          {selected ? (
            <>
              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  void run(
                    "version",
                    async () => {
                      await hrApi.createPolicyVersion(selected, {
                        title: versionTitle.trim(),
                        body: versionBody.trim(),
                        effective_from: effectiveFrom,
                        review_on: reviewOn,
                      });
                      setVersionTitle("");
                      setVersionBody("");
                    },
                    "Version created.",
                  );
                }}
                style={{ display: "grid", gap: 8 }}
              >
                <label>
                  Version title
                  <input
                    className="input"
                    value={versionTitle}
                    onChange={(e) => setVersionTitle(e.target.value)}
                    required
                  />
                </label>
                <label>
                  Body
                  <textarea
                    className="input"
                    value={versionBody}
                    onChange={(e) => setVersionBody(e.target.value)}
                    rows={3}
                  />
                </label>
                <div className="row" style={{ gap: 8, flexWrap: "wrap" }}>
                  <label>
                    Effective from
                    <input
                      className="input"
                      type="date"
                      value={effectiveFrom}
                      onChange={(e) => setEffectiveFrom(e.target.value)}
                      required
                    />
                  </label>
                  <label>
                    Review on
                    <input
                      className="input"
                      type="date"
                      value={reviewOn}
                      onChange={(e) => setReviewOn(e.target.value)}
                      required
                    />
                  </label>
                </div>
                <button className="primary btn-sm" type="submit" disabled={busy !== ""}>
                  Create version
                </button>
              </form>

              <div className="table-wrap" style={{ marginTop: 12 }}>
                <table>
                  <thead>
                    <tr>
                      <th>Version</th>
                      <th>Title</th>
                      <th>Effective</th>
                      <th>Review</th>
                      <th>Status</th>
                      <th />
                    </tr>
                  </thead>
                  <tbody>
                    {versions.map((v) => (
                      <tr key={v.id}>
                        <td>{v.version}</td>
                        <td>{v.title}</td>
                        <td>{v.effective_from}</td>
                        <td>{v.review_on}</td>
                        <td>
                          <span className={`badge ${badgeClass(v.status)}`}>{v.status}</span>
                        </td>
                        <td style={{ display: "flex", gap: 6 }}>
                          {v.status !== "published" ? (
                            <button
                              type="button"
                              className="primary btn-sm"
                              disabled={busy === v.id}
                              onClick={() =>
                                void run(
                                  v.id,
                                  () => hrApi.publishPolicyVersion(selected, v.id),
                                  "Version published.",
                                )
                              }
                            >
                              Publish
                            </button>
                          ) : (
                            <button
                              type="button"
                              className="ghost btn-sm"
                              disabled={busy === v.id || !ackEmp}
                              onClick={() =>
                                void run(
                                  v.id,
                                  () => hrApi.acknowledgePolicyVersion(selected, v.id),
                                  "Acknowledged.",
                                )
                              }
                            >
                              Acknowledge
                            </button>
                          )}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>

              <div className="row" style={{ marginTop: 10, gap: 8, alignItems: "flex-end" }}>
                <label>
                  Acknowledge as employee
                  <select value={ackEmp} onChange={(e) => setAckEmp(e.target.value)}>
                    <option value="">Select…</option>
                    {employees.map((e) => (
                      <option key={e.id} value={e.id}>
                        {e.first_name} {e.last_name}
                      </option>
                    ))}
                  </select>
                </label>
                <p className="muted" style={{ margin: 0 }}>
                  Acknowledge uses the signed-in user; select an employee only for reference.
                </p>
              </div>
            </>
          ) : (
            <p className="muted">Select a policy to see its versions.</p>
          )}
        </section>
      </div>
    </div>
  );
}
