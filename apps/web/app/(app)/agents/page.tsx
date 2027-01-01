"use client";

// Agent automation: recurring jobs that ask Flow to prepare work on a
// schedule. The agent never approves, posts, or pays; a person still does.

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { agentApi, userActionFor } from "../../../lib/api";
import { askConfirm } from "../../../lib/dialog";
import { badgeClass } from "../../../lib/ui";

const SCHEDULES = ["daily", "weekly", "monthly"];

export default function AgentsPage() {
  const [jobs, setJobs] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);
  const [err, setErr] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState("");

  const [name, setName] = useState("");
  const [goal, setGoal] = useState("");
  const [schedule, setSchedule] = useState("weekly");

  const load = useCallback(async () => {
    setLoading(true);
    setErr("");
    try {
      setJobs(await agentApi.recurringJobs());
    } catch (e: any) {
      setErr(userActionFor(e));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  async function withBusy(id: string, fn: () => Promise<void>) {
    setBusy(id);
    setErr("");
    setMsg("");
    try {
      await fn();
    } catch (e: any) {
      setErr(userActionFor(e));
    } finally {
      setBusy("");
    }
  }

  async function createJob() {
    if (!name.trim() || !goal.trim()) {
      setErr("Name and goal are required.");
      return;
    }
    await withBusy("create", async () => {
      await agentApi.createRecurringJob({ name: name.trim(), goal: goal.trim(), schedule });
      setMsg(`Recurring job ${name.trim()} created.`);
      setName("");
      setGoal("");
      await load();
    });
  }

  async function toggle(job: any) {
    await withBusy(job.id, async () => {
      await agentApi.setRecurringJobEnabled(job.id, !job.enabled);
      setMsg(`${job.name} is now ${job.enabled ? "paused" : "enabled"}.`);
      await load();
    });
  }

  async function runNow(job: any) {
    await withBusy(job.id, async () => {
      await agentApi.runRecurringJob(job.id);
      setMsg(`${job.name} queued to run.`);
      await load();
    });
  }

  async function remove(job: any) {
    const ok = await askConfirm({
      title: `Delete ${job.name}?`,
      text: "The schedule stops and is removed. Work already prepared stays in chat and waiting.",
      confirmLabel: "Delete job",
      danger: true,
    });
    if (!ok) return;
    await withBusy(job.id, async () => {
      await agentApi.deleteRecurringJob(job.id);
      setMsg(`${job.name} deleted.`);
      await load();
    });
  }

  return (
    <div>
      <div className="rec-head">
        <div>
          <span className="eyebrow">Automation</span>
          <h1 style={{ marginTop: 0 }}>Agent jobs</h1>
          <p>Recurring jobs ask Flow to prepare work. People approve every money action.</p>
        </div>
        <div style={{ display: "flex", gap: 8 }}>
          <Link className="ghost btn-sm" href="/chat">
            Open chat
          </Link>
          <Link className="ghost btn-sm" href="/waiting">
            Waiting
          </Link>
        </div>
      </div>

      {err ? (
        <div className="error" role="alert">
          {err}
        </div>
      ) : null}
      {msg ? <div className="ok">{msg}</div> : null}

      <section className="card" style={{ marginBottom: 16 }}>
        <h2 style={{ marginTop: 0 }}>New recurring job</h2>
        <div className="row" style={{ flexWrap: "wrap", alignItems: "flex-end", gap: 10 }}>
          <label>
            Name
            <input
              className="input"
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="e.g. Weekly payroll check"
            />
          </label>
          <label style={{ flex: "1 1 280px" }}>
            Goal
            <input
              className="input"
              value={goal}
              onChange={(e) => setGoal(e.target.value)}
              placeholder="e.g. Check for missing payroll inputs and list who is not ready"
              style={{ width: "100%" }}
            />
          </label>
          <label>
            Schedule
            <select value={schedule} onChange={(e) => setSchedule(e.target.value)}>
              {SCHEDULES.map((s) => (
                <option key={s} value={s}>
                  {s}
                </option>
              ))}
            </select>
          </label>
          <button
            type="button"
            className="primary btn-sm"
            disabled={busy !== ""}
            onClick={() => void createJob()}
          >
            Create job
          </button>
        </div>
      </section>

      <div className="card">
        <h2 style={{ marginTop: 0 }}>Recurring jobs</h2>
        {loading ? (
          <p className="muted" style={{ margin: 0 }}>
            Loading jobs…
          </p>
        ) : jobs.length === 0 ? (
          <p className="muted" style={{ margin: 0 }}>
            No recurring jobs yet. Create one above.
          </p>
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Name</th>
                  <th>Goal</th>
                  <th>Schedule</th>
                  <th>Status</th>
                  <th>Next run</th>
                  <th>Last run</th>
                  <th />
                </tr>
              </thead>
              <tbody>
                {jobs.map((j) => (
                  <tr key={j.id}>
                    <td>{j.name}</td>
                    <td>{j.goal}</td>
                    <td>{j.schedule}</td>
                    <td>
                      <span className={`badge ${j.enabled ? badgeClass("active") : ""}`}>
                        {j.enabled ? "Enabled" : "Paused"}
                      </span>
                    </td>
                    <td>
                      {String(j.next_run_at || "—")
                        .slice(0, 16)
                        .replace("T", " ")}
                    </td>
                    <td>
                      {String(j.last_run_at || "—")
                        .slice(0, 16)
                        .replace("T", " ")}
                    </td>
                    <td>
                      <div style={{ display: "flex", gap: 6, flexWrap: "wrap" }}>
                        <button
                          type="button"
                          className="ghost btn-sm"
                          disabled={busy === j.id}
                          onClick={() => void runNow(j)}
                        >
                          Run now
                        </button>
                        <button
                          type="button"
                          className="ghost btn-sm"
                          disabled={busy === j.id}
                          onClick={() => void toggle(j)}
                        >
                          {j.enabled ? "Pause" : "Enable"}
                        </button>
                        <button
                          type="button"
                          className="ghost btn-sm"
                          disabled={busy === j.id}
                          onClick={() => void remove(j)}
                        >
                          Delete
                        </button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </div>
  );
}
