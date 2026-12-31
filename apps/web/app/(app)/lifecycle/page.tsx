"use client";

// Onboarding checklist and offboarding exit plans for HR and managers.
// Offboarding cannot complete while a required task is still open.
import { useEffect, useState } from "react";
import Link from "next/link";
import { api, hrApi, userActionFor } from "../../../lib/api";
import { askConfirm, askReason } from "../../../lib/dialog";
import { badgeClass } from "../../../lib/ui";

type Tab = "onboarding" | "offboarding";

export default function LifecyclePage() {
  const [tab, setTab] = useState<Tab>("onboarding");
  const [people, setPeople] = useState<any[]>([]);
  const [steps, setSteps] = useState<any[]>([]);
  const [cases, setCases] = useState<any[]>([]);
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState("");

  const [stepEmp, setStepEmp] = useState("");
  const [stepLabel, setStepLabel] = useState("");
  const [stepKey, setStepKey] = useState("");
  const [stepDue, setStepDue] = useState("");

  const [exitEmp, setExitEmp] = useState("");
  const [exitDate, setExitDate] = useState("");
  const [exitReason, setExitReason] = useState("resignation");
  const [exitNote, setExitNote] = useState("");

  const empName = (id: string) => {
    const e = people.find((p) => p.id === id);
    return e ? `${e.first_name} ${e.last_name}` : id || "—";
  };

  async function load() {
    setError("");
    try {
      const [p, s, c] = await Promise.all([
        api
          .employees("")
          .then((r) => r.items ?? [])
          .catch(() => []),
        hrApi.onboardingSteps("").catch(() => []),
        hrApi.offboarding("").catch(() => []),
      ]);
      setPeople(p ?? []);
      setSteps(s ?? []);
      setCases(c ?? []);
    } catch (e: any) {
      setError(userActionFor(e));
    }
  }
  useEffect(() => {
    void load();
  }, []);

  async function addStep(e: React.FormEvent) {
    e.preventDefault();
    setBusy("step");
    setError("");
    setMsg("");
    try {
      await hrApi.setOnboardingStep({
        employee_id: stepEmp,
        step_key: stepKey.trim() || "step_" + Date.now(),
        label: stepLabel.trim(),
        due_date: stepDue,
        status: "pending",
      });
      setMsg("Onboarding step added.");
      setStepLabel("");
      setStepKey("");
      setStepDue("");
      await load();
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }

  async function markStep(s: any, status: "done" | "skipped") {
    setBusy(s.id);
    setError("");
    setMsg("");
    try {
      await hrApi.setOnboardingStep({
        employee_id: s.employee_id,
        step_key: s.step_key,
        label: s.label,
        due_date: s.due_date ?? "",
        status,
        note: status === "skipped" ? "Skipped in Flow" : "",
      });
      setMsg(status === "done" ? "Step marked done." : "Step skipped.");
      await load();
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }

  async function startExit(e: React.FormEvent) {
    e.preventDefault();
    setBusy("exit");
    setError("");
    setMsg("");
    try {
      await hrApi.startOffboarding({
        employee_id: exitEmp,
        last_working_day: exitDate,
        reason: exitReason,
        note: exitNote.trim(),
      });
      setMsg("Exit plan started with the default checklist.");
      setExitNote("");
      setExitDate("");
      await load();
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }

  async function taskAction(task: any, done: boolean) {
    setBusy(task.id);
    setError("");
    setMsg("");
    try {
      if (done) await hrApi.taskDone(task.id, "Done in Flow");
      else {
        const reason = await askReason({
          title: "Waive this task?",
          text: "The task is skipped and the reason is kept with the checklist.",
          confirmLabel: "Waive task",
        });
        if (!reason) {
          setBusy("");
          return;
        }
        await hrApi.taskWaive(task.id, reason);
      }
      setMsg(done ? "Task marked done." : "Task waived.");
      await load();
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }

  async function completeCase(c: any) {
    const ok = await askConfirm({
      title: `Complete the exit for ${c.employee_name}?`,
      text: "This ends their active contracts and sets their end date. History stays in Flow.",
      confirmLabel: "Complete exit",
      danger: true,
    });
    if (!ok) return;
    setBusy(c.id);
    setError("");
    setMsg("");
    try {
      await hrApi.completeOffboarding(c.id);
      setMsg("Exit completed. History is kept.");
      await load();
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }

  async function cancelCase(c: any) {
    const reason = await askReason({
      title: "Cancel this exit plan?",
      text: "The person stays. The reason is kept with the plan.",
      confirmLabel: "Cancel plan",
      danger: true,
    });
    if (!reason) return;
    setBusy(c.id);
    setError("");
    setMsg("");
    try {
      await hrApi.cancelOffboarding(c.id, reason.trim());
      setMsg("Exit plan cancelled.");
      await load();
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }

  const openCases = cases.filter((c) => c.status !== "completed" && c.status !== "cancelled");

  return (
    <div>
      <div className="rec-head">
        <div>
          <span className="eyebrow">People</span>
          <h1 style={{ marginTop: 0 }}>Onboarding and exits</h1>
          <p>Track first-day checklists and plan a safe, complete handover when someone leaves.</p>
        </div>
        <Link className="ghost btn-sm" href="/records">
          Back to records
        </Link>
      </div>
      <div className="rec-tabs" role="tablist" aria-label="Lifecycle views">
        <button
          type="button"
          role="tab"
          aria-selected={tab === "onboarding"}
          className={`rec-tab${tab === "onboarding" ? " on" : ""}`}
          onClick={() => setTab("onboarding")}
        >
          Onboarding
        </button>
        <button
          type="button"
          role="tab"
          aria-selected={tab === "offboarding"}
          className={`rec-tab${tab === "offboarding" ? " on" : ""}`}
          onClick={() => setTab("offboarding")}
        >
          Offboarding
        </button>
      </div>
      {error ? (
        <div className="error" role="alert">
          {error}
        </div>
      ) : null}
      {msg ? <div className="ok">{msg}</div> : null}

      {tab === "onboarding" && (
        <>
          <div className="card">
            <h3 style={{ marginTop: 0 }}>Add an onboarding step</h3>
            <form onSubmit={addStep}>
              <div className="grid cols2">
                <div>
                  <label>Person</label>
                  <select value={stepEmp} onChange={(e) => setStepEmp(e.target.value)} required>
                    <option value="">Choose a person</option>
                    {people.map((p) => (
                      <option key={p.id} value={p.id}>
                        {p.first_name} {p.last_name}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label>Due date</label>
                  <input type="date" value={stepDue} onChange={(e) => setStepDue(e.target.value)} />
                </div>
                <div>
                  <label>Step label</label>
                  <input
                    value={stepLabel}
                    onChange={(e) => setStepLabel(e.target.value)}
                    required
                    placeholder="Sign contract"
                  />
                </div>
                <div>
                  <label>Step key (optional)</label>
                  <input
                    value={stepKey}
                    onChange={(e) => setStepKey(e.target.value)}
                    placeholder="hr_contract"
                  />
                </div>
              </div>
              <p className="muted">
                Step keys starting with <code>hr_</code>, <code>it_</code>, <code>fin_</code> or{" "}
                <code>mgr_</code> assign an owner department.
              </p>
              <button
                className="primary btn-sm"
                disabled={busy === "step"}
                type="submit"
                style={{ justifySelf: "start" }}
              >
                Add step
              </button>
            </form>
          </div>

          <div className="card">
            <h3>Checklist</h3>
            {steps.length === 0 ? (
              <p className="muted">No onboarding steps yet. Add the first step above.</p>
            ) : (
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>Person</th>
                      <th>Step</th>
                      <th>Owner</th>
                      <th>Due</th>
                      <th>Status</th>
                      <th>Action</th>
                    </tr>
                  </thead>
                  <tbody>
                    {steps.map((s) => (
                      <tr key={s.id}>
                        <td>{empName(s.employee_id)}</td>
                        <td>
                          <b>{s.label}</b>
                          <br />
                          <span className="muted">{s.step_key}</span>
                        </td>
                        <td>{s.owner_role || "—"}</td>
                        <td>{s.due_date || "—"}</td>
                        <td>
                          <span className={`badge ${badgeClass(s.status)}`}>{s.status}</span>
                        </td>
                        <td style={{ display: "flex", gap: 6 }}>
                          {s.status === "pending" && (
                            <>
                              <button
                                type="button"
                                className="primary btn-sm"
                                disabled={busy === s.id}
                                onClick={() => markStep(s, "done")}
                              >
                                Done
                              </button>
                              <button
                                type="button"
                                className="ghost btn-sm"
                                disabled={busy === s.id}
                                onClick={() => markStep(s, "skipped")}
                              >
                                Skip
                              </button>
                            </>
                          )}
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

      {tab === "offboarding" && (
        <>
          <div className="card">
            <h3 style={{ marginTop: 0 }}>Start an exit plan</h3>
            <form onSubmit={startExit}>
              <div className="grid cols2">
                <div>
                  <label>Person</label>
                  <select value={exitEmp} onChange={(e) => setExitEmp(e.target.value)} required>
                    <option value="">Choose a person</option>
                    {people.map((p) => (
                      <option key={p.id} value={p.id}>
                        {p.first_name} {p.last_name}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label>Last working day</label>
                  <input
                    type="date"
                    value={exitDate}
                    onChange={(e) => setExitDate(e.target.value)}
                    required
                  />
                </div>
                <div>
                  <label>Reason</label>
                  <select value={exitReason} onChange={(e) => setExitReason(e.target.value)}>
                    <option value="resignation">Resignation</option>
                    <option value="dismissal">Dismissal</option>
                    <option value="redundancy">Redundancy</option>
                    <option value="retirement">Retirement</option>
                    <option value="end_of_contract">End of contract</option>
                    <option value="mutual">Mutual agreement</option>
                    <option value="other">Other</option>
                  </select>
                </div>
                <div>
                  <label>Note (optional)</label>
                  <input value={exitNote} onChange={(e) => setExitNote(e.target.value)} />
                </div>
              </div>
              <p className="muted">
                Flow creates a default checklist: handover, assets, access, final pay, leave payout,
                certificate and more.
              </p>
              <button
                className="primary btn-sm"
                disabled={busy === "exit"}
                type="submit"
                style={{ justifySelf: "start" }}
              >
                Start exit plan
              </button>
            </form>
          </div>

          {openCases.length === 0 && cases.length === 0 ? (
            <div className="card">
              <p className="muted" style={{ margin: 0 }}>
                No exit plans yet.
              </p>
            </div>
          ) : null}
          {cases.map((c) => {
            const open = c.status !== "completed" && c.status !== "cancelled";
            const tasks = c.tasks ?? [];
            return (
              <div className="card" key={c.id}>
                <div
                  style={{
                    display: "flex",
                    justifyContent: "space-between",
                    gap: 12,
                    flexWrap: "wrap",
                  }}
                >
                  <div>
                    <h3 style={{ margin: 0 }}>
                      {c.employee_name || empName(c.employee_id)}{" "}
                      <span className={`badge ${badgeClass(c.status)}`}>{c.status}</span>
                    </h3>
                    <p className="muted" style={{ margin: "4px 0" }}>
                      Last working day {c.last_working_day} · {c.reason}
                      {c.note ? ` · ${c.note}` : ""}
                    </p>
                    {open && (
                      <p style={{ margin: "4px 0" }}>
                        <b>{c.open_required ?? 0}</b> required and {c.open_optional ?? 0} optional
                        tasks open
                      </p>
                    )}
                  </div>
                  {open && (
                    <div style={{ display: "flex", gap: 8, alignItems: "start", flexWrap: "wrap" }}>
                      <button
                        type="button"
                        className="primary btn-sm"
                        disabled={busy === c.id || (c.open_required ?? 0) > 0}
                        onClick={() => completeCase(c)}
                      >
                        Complete exit
                      </button>
                      <button
                        type="button"
                        className="ghost btn-sm"
                        disabled={busy === c.id}
                        onClick={() => cancelCase(c)}
                      >
                        Cancel plan
                      </button>
                    </div>
                  )}
                </div>
                <div className="table-wrap" style={{ marginTop: 12 }}>
                  <table>
                    <thead>
                      <tr>
                        <th>Task</th>
                        <th>Owner</th>
                        <th>Due</th>
                        <th>Required</th>
                        <th>Status</th>
                        <th>Action</th>
                      </tr>
                    </thead>
                    <tbody>
                      {tasks.map((t: any) => (
                        <tr key={t.id}>
                          <td>
                            {t.label}
                            {t.note ? (
                              <>
                                <br />
                                <span className="muted">{t.note}</span>
                              </>
                            ) : null}
                          </td>
                          <td>{t.owner_role || "—"}</td>
                          <td>{t.due_date || "—"}</td>
                          <td>{t.required ? "Yes" : "No"}</td>
                          <td>
                            <span className={`badge ${badgeClass(t.status)}`}>{t.status}</span>
                          </td>
                          <td style={{ display: "flex", gap: 6 }}>
                            {open && t.status === "pending" && (
                              <>
                                <button
                                  type="button"
                                  className="primary btn-sm"
                                  disabled={busy === t.id}
                                  onClick={() => taskAction(t, true)}
                                >
                                  Done
                                </button>
                                <button
                                  type="button"
                                  className="ghost btn-sm"
                                  disabled={busy === t.id}
                                  onClick={() => taskAction(t, false)}
                                >
                                  Waive
                                </button>
                              </>
                            )}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </div>
            );
          })}
        </>
      )}
    </div>
  );
}
