"use client";

// Performance, goals, and pay. Reviews follow submitted -> calibrated ->
// acknowledged -> closed. Raises are proposed by a manager, then applied.
import { useEffect, useState } from "react";
import Link from "next/link";
import { api, hrApi, userActionFor } from "../../../lib/api";
import { askText } from "../../../lib/dialog";
import { badgeClass, moneyFmt } from "../../../lib/ui";
import { numberToMinor, amountStep } from "../../../lib/money";

type Tab = "performance" | "goals" | "pay";

export default function GrowthPage() {
  const [tab, setTab] = useState<Tab>("performance");
  const [employees, setEmployees] = useState<any[]>([]);
  const [cycles, setCycles] = useState<any[]>([]);
  const [reviews, setReviews] = useState<any[]>([]);
  const [criteria, setCriteria] = useState<any[]>([]);
  const [goals, setGoals] = useState<any[]>([]);
  const [bands, setBands] = useState<any[]>([]);
  const [raises, setRaises] = useState<any[]>([]);
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState("");

  const [cyName, setCyName] = useState("");
  const [cyStart, setCyStart] = useState("");
  const [cyEnd, setCyEnd] = useState("");
  const [crCode, setCrCode] = useState("");
  const [crName, setCrName] = useState("");
  const [crWeight, setCrWeight] = useState("1");
  const [rvCycle, setRvCycle] = useState("");
  const [rvEmp, setRvEmp] = useState("");
  const [rvKind, setRvKind] = useState("manager");
  const [rvRating, setRvRating] = useState("3");
  const [rvSummary, setRvSummary] = useState("");
  const [rvStrengths, setRvStrengths] = useState("");
  const [rvImprove, setRvImprove] = useState("");
  const [rvPip, setRvPip] = useState(false);

  const [glEmp, setGlEmp] = useState("");
  const [glTitle, setGlTitle] = useState("");
  const [glKind, setGlKind] = useState("individual");
  const [glCycle, setGlCycle] = useState("");
  const [glDue, setGlDue] = useState("");

  const [bdLevel, setBdLevel] = useState("");
  const [bdMin, setBdMin] = useState("");
  const [bdMax, setBdMax] = useState("");
  const [rsEmp, setRsEmp] = useState("");
  const [rsAmount, setRsAmount] = useState("");
  const [rsFrom, setRsFrom] = useState("");

  async function load() {
    setError("");
    try {
      const [e, cy, rv, cr, gl, bd, rs] = await Promise.all([
        api.employees(),
        hrApi.cycles(),
        hrApi.reviews(),
        hrApi.criteria(),
        hrApi.goalsFull(),
        hrApi.bands(),
        hrApi.raises(),
      ]);
      setEmployees(e?.items ?? []);
      setCycles(cy ?? []);
      setReviews(rv ?? []);
      setCriteria(cr ?? []);
      setGoals(gl ?? []);
      setBands(bd ?? []);
      setRaises(rs ?? []);
    } catch (err: any) {
      setError(userActionFor(err));
    }
  }
  useEffect(() => {
    void load();
  }, []);

  async function run(key: string, fn: () => Promise<unknown>, ok: string) {
    setBusy(key);
    setError("");
    setMsg("");
    try {
      await fn();
      setMsg(ok);
      await load();
    } catch (e: any) {
      setError(userActionFor(e));
    } finally {
      setBusy("");
    }
  }

  async function createCycle(e: React.FormEvent) {
    e.preventDefault();
    await run(
      "cycle",
      async () => {
        await hrApi.createCycle({ name: cyName.trim(), period_start: cyStart, period_end: cyEnd });
        setCyName("");
        setCyStart("");
        setCyEnd("");
      },
      "Cycle opened.",
    );
  }

  async function createCriterion(e: React.FormEvent) {
    e.preventDefault();
    await run(
      "criterion",
      async () => {
        await hrApi.saveCriterion({
          code: crCode.trim(),
          name: crName.trim(),
          weight: Number(crWeight) || 1,
        });
        setCrCode("");
        setCrName("");
        setCrWeight("1");
      },
      "Criterion saved.",
    );
  }

  async function saveReview(e: React.FormEvent) {
    e.preventDefault();
    await run(
      "review",
      async () => {
        await hrApi.saveReviewForm({
          cycle_id: rvCycle,
          employee_id: rvEmp,
          reviewer_kind: rvKind,
          rating: Number(rvRating) || 0,
          summary: rvSummary.trim(),
          strengths: rvStrengths.trim(),
          improvements: rvImprove.trim(),
          pip: rvPip,
          pip_summary: rvPip ? rvSummary.trim() : "",
        });
        setRvSummary("");
        setRvStrengths("");
        setRvImprove("");
        setRvPip(false);
      },
      "Review saved.",
    );
  }

  async function decideReview(id: string, action: string) {
    await run(id, () => hrApi.decideReview(id, action), `Review: ${action}.`);
  }

  async function createGoal(e: React.FormEvent) {
    e.preventDefault();
    await run(
      "goal",
      async () => {
        await hrApi.createGoalFull({
          employee_id: glEmp,
          title: glTitle.trim(),
          kind: glKind,
          cycle_id: glCycle,
          due_on: glDue,
        });
        setGlTitle("");
        setGlDue("");
      },
      "Goal added.",
    );
  }

  async function updateProgress(g: any) {
    const pct = await askText({
      title: "Update progress",
      text: `How far along is "${g.title}"?`,
      confirmLabel: "Save progress",
      input: {
        label: "Progress percent (0 to 100)",
        numeric: true,
        max: 100,
        defaultValue: String(Math.round((g.progress_hundredths ?? 0) / 100)),
      },
    });
    if (pct === null) return;
    const n = Number(pct);
    if (!Number.isFinite(n) || n < 0 || n > 100) {
      setError("Enter a number from 0 to 100.");
      return;
    }
    await run(g.id, () => hrApi.updateGoalProgress(g.id, Math.round(n * 100)), "Progress updated.");
  }

  async function createBand(e: React.FormEvent) {
    e.preventDefault();
    await run(
      "band",
      async () => {
        await hrApi.createBand({
          job_level: bdLevel.trim(),
          min_cents: numberToMinor(bdMin),
          max_cents: numberToMinor(bdMax),
        });
        setBdLevel("");
        setBdMin("");
        setBdMax("");
      },
      "Salary band saved.",
    );
  }

  async function proposeRaise(e: React.FormEvent) {
    e.preventDefault();
    await run(
      "raise",
      async () => {
        const r = await hrApi.proposeRaise({
          employee_id: rsEmp,
          propose_cents: numberToMinor(rsAmount),
          effective_from: rsFrom,
        });
        setRsAmount("");
        setRsFrom("");
        setMsg(
          r?.outside_band ? "Raise proposed. It is outside the salary band." : "Raise proposed.",
        );
      },
      "",
    );
  }

  const empName = (id: string) => {
    const e = employees.find((x) => x.id === id);
    return e ? `${e.first_name} ${e.last_name}` : "—";
  };

  return (
    <div>
      <div className="rec-head">
        <div>
          <span className="eyebrow">People</span>
          <h1 style={{ marginTop: 0 }}>Performance &amp; pay</h1>
          <p>Review cycles, goals, salary bands, and raise proposals.</p>
        </div>
        <Link className="ghost btn-sm" href="/records">
          Back to records
        </Link>
      </div>
      <div className="rec-tabs" role="tablist" aria-label="Performance views">
        {(["performance", "goals", "pay"] as Tab[]).map((t) => (
          <button
            key={t}
            type="button"
            role="tab"
            aria-selected={tab === t}
            className={`rec-tab${tab === t ? " on" : ""}`}
            onClick={() => setTab(t)}
          >
            {t === "performance" ? "Performance" : t === "goals" ? "Goals" : "Pay"}
          </button>
        ))}
      </div>
      {error ? (
        <div className="error" role="alert">
          {error}
        </div>
      ) : null}
      {msg ? <div className="ok">{msg}</div> : null}

      {tab === "performance" && (
        <>
          <div className="card">
            <h3 style={{ marginTop: 0 }}>Open a review cycle</h3>
            <form onSubmit={createCycle}>
              <div className="grid cols2">
                <div>
                  <label>Name</label>
                  <input
                    value={cyName}
                    onChange={(e) => setCyName(e.target.value)}
                    required
                    placeholder="2026 annual review"
                  />
                </div>
                <div />
                <div>
                  <label>Period starts</label>
                  <input
                    type="date"
                    value={cyStart}
                    onChange={(e) => setCyStart(e.target.value)}
                    required
                  />
                </div>
                <div>
                  <label>Period ends</label>
                  <input
                    type="date"
                    value={cyEnd}
                    onChange={(e) => setCyEnd(e.target.value)}
                    required
                  />
                </div>
              </div>
              <button
                className="primary btn-sm"
                disabled={busy === "cycle"}
                type="submit"
                style={{ justifySelf: "start", marginTop: 10 }}
              >
                Open cycle
              </button>
            </form>
          </div>

          <div className="card">
            <h3>Cycles</h3>
            {cycles.length === 0 ? (
              <p className="muted">No cycles yet.</p>
            ) : (
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>Name</th>
                      <th>Period</th>
                      <th>Status</th>
                      <th>Reviews</th>
                      <th></th>
                    </tr>
                  </thead>
                  <tbody>
                    {cycles.map((c) => (
                      <tr key={c.id}>
                        <td>
                          <b>{c.name}</b>
                        </td>
                        <td>
                          {c.period_start} to {c.period_end}
                        </td>
                        <td>
                          <span className={`badge ${badgeClass(c.status)}`}>{c.status}</span>
                        </td>
                        <td>{c.review_count ?? 0}</td>
                        <td>
                          {c.status === "open" && (
                            <button
                              type="button"
                              className="ghost btn-sm"
                              disabled={busy === c.id}
                              onClick={() =>
                                run(c.id, () => hrApi.closeCycle(c.id), "Cycle closed.")
                              }
                            >
                              Close cycle
                            </button>
                          )}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
            <p className="muted">
              A cycle can close only when no review is still draft or submitted.
            </p>
          </div>

          <div className="card">
            <h3 style={{ marginTop: 0 }}>Write a review</h3>
            <form onSubmit={saveReview}>
              <div className="grid cols2">
                <div>
                  <label>Cycle</label>
                  <select value={rvCycle} onChange={(e) => setRvCycle(e.target.value)} required>
                    <option value="">Choose a cycle</option>
                    {cycles
                      .filter((c) => c.status === "open")
                      .map((c) => (
                        <option key={c.id} value={c.id}>
                          {c.name}
                        </option>
                      ))}
                  </select>
                </div>
                <div>
                  <label>Employee</label>
                  <select value={rvEmp} onChange={(e) => setRvEmp(e.target.value)} required>
                    <option value="">Choose an employee</option>
                    {employees.map((e) => (
                      <option key={e.id} value={e.id}>
                        {e.first_name} {e.last_name}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label>Reviewer</label>
                  <select value={rvKind} onChange={(e) => setRvKind(e.target.value)}>
                    <option value="manager">Manager</option>
                    <option value="self">Employee self review</option>
                    <option value="peer">Peer</option>
                    <option value="final">Final</option>
                  </select>
                </div>
                <div>
                  <label>Rating (1 to 5)</label>
                  <select value={rvRating} onChange={(e) => setRvRating(e.target.value)}>
                    {[1, 2, 3, 4, 5].map((n) => (
                      <option key={n} value={n}>
                        {n}
                      </option>
                    ))}
                  </select>
                </div>
              </div>
              <label>Summary</label>
              <textarea value={rvSummary} onChange={(e) => setRvSummary(e.target.value)} rows={3} />
              <div className="grid cols2">
                <div>
                  <label>Strengths</label>
                  <textarea
                    value={rvStrengths}
                    onChange={(e) => setRvStrengths(e.target.value)}
                    rows={2}
                  />
                </div>
                <div>
                  <label>Improvements</label>
                  <textarea
                    value={rvImprove}
                    onChange={(e) => setRvImprove(e.target.value)}
                    rows={2}
                  />
                </div>
              </div>
              <label style={{ display: "flex", gap: 8, alignItems: "center", marginTop: 10 }}>
                <input
                  type="checkbox"
                  checked={rvPip}
                  onChange={(e) => setRvPip(e.target.checked)}
                />{" "}
                Start a performance improvement plan (PIP)
              </label>
              <button
                className="primary btn-sm"
                disabled={busy === "review"}
                type="submit"
                style={{ justifySelf: "start", marginTop: 10 }}
              >
                Save review
              </button>
            </form>
          </div>

          <div className="card">
            <h3>Review forms</h3>
            {reviews.length === 0 ? (
              <p className="muted">No review forms yet.</p>
            ) : (
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>Employee</th>
                      <th>Reviewer</th>
                      <th>Kind</th>
                      <th>Rating</th>
                      <th>Status</th>
                      <th>Action</th>
                    </tr>
                  </thead>
                  <tbody>
                    {reviews.map((r) => (
                      <tr key={r.id}>
                        <td>
                          <b>{r.employee_name || "—"}</b>
                          {r.pip ? (
                            <span className="badge bad" style={{ marginLeft: 6 }}>
                              PIP
                            </span>
                          ) : null}
                        </td>
                        <td>{r.reviewer_name || "—"}</td>
                        <td>{r.reviewer_kind}</td>
                        <td>{r.rating || "—"}</td>
                        <td>
                          <span className={`badge ${badgeClass(r.status)}`}>{r.status}</span>
                        </td>
                        <td>
                          <span style={{ display: "flex", gap: 6, flexWrap: "wrap" }}>
                            {(r.status === "submitted" || r.status === "manager_draft") && (
                              <button
                                type="button"
                                className="primary btn-sm"
                                disabled={busy === r.id}
                                onClick={() => decideReview(r.id, "calibrate")}
                              >
                                Calibrate
                              </button>
                            )}
                            {(r.status === "calibrated" || r.status === "submitted") && (
                              <button
                                type="button"
                                className="ghost btn-sm"
                                disabled={busy === r.id}
                                onClick={() => decideReview(r.id, "acknowledge")}
                              >
                                Acknowledge
                              </button>
                            )}
                            {(r.status === "acknowledged" || r.status === "calibrated") && (
                              <button
                                type="button"
                                className="ghost btn-sm"
                                disabled={busy === r.id}
                                onClick={() => decideReview(r.id, "close")}
                              >
                                Close
                              </button>
                            )}
                          </span>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
            <p className="muted">
              The reviewer cannot calibrate or close their own review. Ask another manager.
            </p>
          </div>

          <div className="card">
            <h3 style={{ marginTop: 0 }}>Review criteria</h3>
            <form
              onSubmit={createCriterion}
              style={{
                display: "flex",
                gap: 10,
                alignItems: "end",
                flexWrap: "wrap",
                marginBottom: 10,
              }}
            >
              <div>
                <label>Code</label>
                <input
                  value={crCode}
                  onChange={(e) => setCrCode(e.target.value)}
                  required
                  placeholder="impact"
                />
              </div>
              <div style={{ flex: 1, minWidth: 180 }}>
                <label>Name</label>
                <input
                  value={crName}
                  onChange={(e) => setCrName(e.target.value)}
                  required
                  placeholder="Impact"
                />
              </div>
              <div style={{ width: 90 }}>
                <label>Weight</label>
                <input
                  type="number"
                  min="1"
                  value={crWeight}
                  onChange={(e) => setCrWeight(e.target.value)}
                />
              </div>
              <button className="primary btn-sm" disabled={busy === "criterion"} type="submit">
                Save
              </button>
            </form>
            {criteria.length === 0 ? (
              <p className="muted">No criteria yet.</p>
            ) : (
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>Code</th>
                      <th>Name</th>
                      <th>Weight</th>
                      <th>Guidance</th>
                    </tr>
                  </thead>
                  <tbody>
                    {criteria.map((c) => (
                      <tr key={c.id}>
                        <td>{c.code}</td>
                        <td>{c.name}</td>
                        <td>{c.weight}</td>
                        <td>{c.guidance || "—"}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>
        </>
      )}

      {tab === "goals" && (
        <>
          <div className="card">
            <h3 style={{ marginTop: 0 }}>Add a goal</h3>
            <form onSubmit={createGoal}>
              <div className="grid cols2">
                <div>
                  <label>Title</label>
                  <input
                    value={glTitle}
                    onChange={(e) => setGlTitle(e.target.value)}
                    required
                    placeholder="Close the monthly books in 3 days"
                  />
                </div>
                <div>
                  <label>Employee</label>
                  <select value={glEmp} onChange={(e) => setGlEmp(e.target.value)} required>
                    <option value="">Choose an employee</option>
                    {employees.map((e) => (
                      <option key={e.id} value={e.id}>
                        {e.first_name} {e.last_name}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label>Kind</label>
                  <select value={glKind} onChange={(e) => setGlKind(e.target.value)}>
                    <option value="individual">Individual</option>
                    <option value="team">Team</option>
                    <option value="company">Company</option>
                  </select>
                </div>
                <div>
                  <label>Cycle (optional)</label>
                  <select value={glCycle} onChange={(e) => setGlCycle(e.target.value)}>
                    <option value="">None</option>
                    {cycles.map((c) => (
                      <option key={c.id} value={c.id}>
                        {c.name}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label>Due date (optional)</label>
                  <input type="date" value={glDue} onChange={(e) => setGlDue(e.target.value)} />
                </div>
              </div>
              <button
                className="primary btn-sm"
                disabled={busy === "goal"}
                type="submit"
                style={{ justifySelf: "start", marginTop: 10 }}
              >
                Add goal
              </button>
            </form>
          </div>

          <div className="card">
            <h3>Goals</h3>
            {goals.length === 0 ? (
              <p className="muted">No goals yet.</p>
            ) : (
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>Goal</th>
                      <th>Employee</th>
                      <th>Kind</th>
                      <th>Cycle</th>
                      <th>Due</th>
                      <th>Progress</th>
                      <th></th>
                    </tr>
                  </thead>
                  <tbody>
                    {goals.map((g) => {
                      const pct = Math.round((g.progress_hundredths ?? 0) / 100);
                      return (
                        <tr key={g.id}>
                          <td>
                            <b>{g.title}</b>
                            {g.parent_title ? (
                              <>
                                <br />
                                <span className="muted">Part of {g.parent_title}</span>
                              </>
                            ) : null}
                          </td>
                          <td>{g.employee_name || empName(g.employee_id)}</td>
                          <td>{g.kind || "individual"}</td>
                          <td>{g.cycle_name || "—"}</td>
                          <td>{g.due_on || "—"}</td>
                          <td>
                            <span style={{ display: "flex", alignItems: "center", gap: 8 }}>
                              <span style={{ width: 60 }}>{pct}%</span>
                              <span
                                style={{
                                  height: 6,
                                  width: 80,
                                  background: "var(--line, #ddd)",
                                  borderRadius: 3,
                                  overflow: "hidden",
                                }}
                              >
                                <span
                                  style={{
                                    display: "block",
                                    height: "100%",
                                    width: `${Math.min(100, Math.max(0, pct))}%`,
                                    background: "var(--accent, #2563eb)",
                                  }}
                                />
                              </span>
                            </span>
                          </td>
                          <td>
                            <button
                              type="button"
                              className="ghost btn-sm"
                              disabled={busy === g.id}
                              onClick={() => updateProgress(g)}
                            >
                              Update
                            </button>
                          </td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              </div>
            )}
          </div>
        </>
      )}

      {tab === "pay" && (
        <>
          <div className="card">
            <h3 style={{ marginTop: 0 }}>Add a salary band</h3>
            <form onSubmit={createBand}>
              <div className="grid cols2">
                <div>
                  <label>Job level</label>
                  <input
                    value={bdLevel}
                    onChange={(e) => setBdLevel(e.target.value)}
                    required
                    placeholder="L4"
                  />
                </div>
                <div />
                <div>
                  <label>Minimum yearly salary</label>
                  <input
                    type="number"
                    min="0"
                    step={amountStep()}
                    value={bdMin}
                    onChange={(e) => setBdMin(e.target.value)}
                    required
                  />
                </div>
                <div>
                  <label>Maximum yearly salary</label>
                  <input
                    type="number"
                    min="0"
                    step={amountStep()}
                    value={bdMax}
                    onChange={(e) => setBdMax(e.target.value)}
                    required
                  />
                </div>
              </div>
              <button
                className="primary btn-sm"
                disabled={busy === "band"}
                type="submit"
                style={{ justifySelf: "start", marginTop: 10 }}
              >
                Save band
              </button>
            </form>
          </div>

          <div className="card">
            <h3>Salary bands</h3>
            {bands.length === 0 ? (
              <p className="muted">No salary bands yet.</p>
            ) : (
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>Job level</th>
                      <th>Department</th>
                      <th>Minimum</th>
                      <th>Maximum</th>
                    </tr>
                  </thead>
                  <tbody>
                    {bands.map((b) => (
                      <tr key={b.id}>
                        <td>
                          <b>{b.job_level}</b>
                        </td>
                        <td>{b.department || "All departments"}</td>
                        <td>{moneyFmt(b.min_cents ?? 0)}</td>
                        <td>{moneyFmt(b.max_cents ?? 0)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>

          <div className="card">
            <h3 style={{ marginTop: 0 }}>Propose a raise</h3>
            <form onSubmit={proposeRaise}>
              <div className="grid cols2">
                <div>
                  <label>Employee</label>
                  <select value={rsEmp} onChange={(e) => setRsEmp(e.target.value)} required>
                    <option value="">Choose an employee</option>
                    {employees.map((e) => (
                      <option key={e.id} value={e.id}>
                        {e.first_name} {e.last_name}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label>New monthly salary</label>
                  <input
                    type="number"
                    min="0"
                    step={amountStep()}
                    value={rsAmount}
                    onChange={(e) => setRsAmount(e.target.value)}
                    required
                  />
                </div>
                <div>
                  <label>Effective from</label>
                  <input
                    type="date"
                    value={rsFrom}
                    onChange={(e) => setRsFrom(e.target.value)}
                    required
                  />
                </div>
              </div>
              <button
                className="primary btn-sm"
                disabled={busy === "raise"}
                type="submit"
                style={{ justifySelf: "start", marginTop: 10 }}
              >
                Propose raise
              </button>
            </form>
            <p className="muted">
              The system checks the new salary against the employee&apos;s band. A proposal outside
              the band is marked.
            </p>
          </div>

          <div className="card">
            <h3>Raise proposals</h3>
            {raises.length === 0 ? (
              <p className="muted">No raise proposals yet.</p>
            ) : (
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>Employee</th>
                      <th>New monthly salary</th>
                      <th>Effective</th>
                      <th>Band check</th>
                      <th>Status</th>
                      <th></th>
                    </tr>
                  </thead>
                  <tbody>
                    {raises.map((r) => (
                      <tr key={r.id}>
                        <td>
                          <b>{r.employee_name || empName(r.employee_id)}</b>
                        </td>
                        <td>{moneyFmt(r.propose_cents ?? 0)}</td>
                        <td>{r.effective_from}</td>
                        <td>
                          {r.outside_band ? (
                            <span className="badge bad">Outside band</span>
                          ) : (
                            <span className="badge good">In band</span>
                          )}
                        </td>
                        <td>
                          <span className={`badge ${badgeClass(r.status)}`}>{r.status}</span>
                        </td>
                        <td>
                          {r.status !== "applied" && (
                            <button
                              type="button"
                              className="primary btn-sm"
                              disabled={busy === r.id}
                              onClick={() =>
                                run(
                                  r.id,
                                  () => hrApi.applyRaise(r.id),
                                  "Raise applied to the salary record.",
                                )
                              }
                            >
                              Apply
                            </button>
                          )}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
            <p className="muted">
              Applying a raise adds a new salary term and closes the old one. Future payroll uses
              the new salary.
            </p>
          </div>
        </>
      )}
    </div>
  );
}
