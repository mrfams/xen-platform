"use client";

// Recruiting: jobs, candidates, interviews, and offers. An offer moves
// draft -> pending approval -> approved -> sent -> accepted/declined -> hired.
import { useEffect, useState } from "react";
import Link from "next/link";
import { api, hrApi, userActionFor } from "../../../lib/api";
import { currencyLabel, useReference } from "../../../lib/reference";
import { askConfirm } from "../../../lib/dialog";
import { badgeClass, moneyFmt } from "../../../lib/ui";
import { numberToMinor, amountStep } from "../../../lib/money";

type Tab = "jobs" | "candidates" | "offers";

const NEXT_STAGES: Record<string, string[]> = {
  applied: ["screening", "rejected", "withdrawn"],
  screening: ["interview", "rejected", "withdrawn"],
  interview: ["offer", "rejected", "withdrawn"],
  offer: ["hired", "rejected", "withdrawn"],
};

export default function HiringPage() {
  const { ref, error: refError } = useReference();
  const [tab, setTab] = useState<Tab>("jobs");
  const [jobs, setJobs] = useState<any[]>([]);
  const [candidates, setCandidates] = useState<any[]>([]);
  const [offers, setOffers] = useState<any[]>([]);
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState("");

  const [jobTitle, setJobTitle] = useState("");
  const [candJob, setCandJob] = useState("");
  const [candFirst, setCandFirst] = useState("");
  const [candLast, setCandLast] = useState("");
  const [candEmail, setCandEmail] = useState("");
  const [jobFilter, setJobFilter] = useState("");
  const [stageChoices, setStageChoices] = useState<Record<string, string>>({});
  const [ivCand, setIvCand] = useState("");
  const [ivWhen, setIvWhen] = useState("");
  const [ivWho, setIvWho] = useState("");
  const [offerCand, setOfferCand] = useState("");
  const [offerAnnual, setOfferAnnual] = useState("");
  const [offerCurrency, setOfferCurrency] = useState("");
  const [offerStart, setOfferStart] = useState("");
  const [offerType, setOfferType] = useState("permanent");

  async function load() {
    setError("");
    try {
      const [j, c, o, org] = await Promise.all([
        hrApi.jobs(),
        hrApi.candidates(jobFilter),
        hrApi.offers(),
        api.organization().catch(() => null),
      ]);
      setJobs(j ?? []);
      setCandidates(c ?? []);
      setOffers(o ?? []);
      if (org?.currency) setOfferCurrency((cur) => cur || org.currency);
    } catch (e: any) {
      setError(userActionFor(e));
    }
  }
  useEffect(() => {
    void load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [jobFilter]);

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

  async function createJob(e: React.FormEvent) {
    e.preventDefault();
    await run(
      "job",
      async () => {
        await hrApi.createJob({ title: jobTitle.trim() });
        setJobTitle("");
      },
      "Job opened.",
    );
  }

  async function createCandidate(e: React.FormEvent) {
    e.preventDefault();
    await run(
      "cand",
      async () => {
        await hrApi.createCandidate({
          job_id: candJob,
          first_name: candFirst.trim(),
          last_name: candLast.trim(),
          email: candEmail.trim(),
        });
        setCandFirst("");
        setCandLast("");
        setCandEmail("");
      },
      "Candidate added.",
    );
  }

  async function moveStage(c: any) {
    const next = stageChoices[c.id] || NEXT_STAGES[c.stage]?.[0];
    if (!next) return;
    await run(c.id, () => hrApi.candidateStage(c.id, next), `Moved to ${next}.`);
  }

  async function addInterview(e: React.FormEvent) {
    e.preventDefault();
    await run(
      "interview",
      async () => {
        await hrApi.addInterview(ivCand, {
          scheduled_at: new Date(ivWhen).toISOString(),
          interviewer: ivWho.trim(),
        });
        setIvWhen("");
        setIvWho("");
      },
      "Interview scheduled.",
    );
  }

  async function createOffer(e: React.FormEvent) {
    e.preventDefault();
    const cents = numberToMinor(offerAnnual, offerCurrency);
    await run(
      "offer",
      async () => {
        await hrApi.createOffer({
          candidate_id: offerCand,
          annual_cents: Number.isFinite(cents) ? cents : 0,
          currency: offerCurrency.trim(),
          start_date: offerStart,
          contract_type_code: offerType,
        });
        setOfferAnnual("");
        setOfferStart("");
      },
      "Offer created as a draft.",
    );
  }

  async function hireOffer(o: any) {
    const ok = await askConfirm({
      title: `Hire ${o.candidate_name || "this candidate"}?`,
      text: "This creates the employee record from the offer. You can change the record after it exists.",
      confirmLabel: "Hire candidate",
    });
    if (!ok) return;
    await run(o.id, () => hrApi.hireFromOffer(o.id), "Candidate hired as an employee.");
  }

  return (
    <div>
      <div className="rec-head">
        <div>
          <span className="eyebrow">People</span>
          <h1 style={{ marginTop: 0 }}>Hiring</h1>
          <p>Open roles, move candidates through stages, schedule interviews, and manage offers.</p>
        </div>
        <Link className="ghost btn-sm" href="/records">
          Back to records
        </Link>
      </div>
      <div className="rec-tabs" role="tablist" aria-label="Hiring views">
        {(["jobs", "candidates", "offers"] as Tab[]).map((t) => (
          <button
            key={t}
            type="button"
            role="tab"
            aria-selected={tab === t}
            className={`rec-tab${tab === t ? " on" : ""}`}
            onClick={() => setTab(t)}
          >
            {t === "jobs" ? "Jobs" : t === "candidates" ? "Candidates" : "Offers"}
          </button>
        ))}
      </div>
      {error ? (
        <div className="error" role="alert">
          {error}
        </div>
      ) : null}
      {msg ? <div className="ok">{msg}</div> : null}

      {tab === "jobs" && (
        <>
          <div className="card">
            <h3 style={{ marginTop: 0 }}>Open a job</h3>
            <form
              onSubmit={createJob}
              style={{ display: "flex", gap: 10, alignItems: "end", flexWrap: "wrap" }}
            >
              <div style={{ flex: 1, minWidth: 220 }}>
                <label>Job title</label>
                <input
                  value={jobTitle}
                  onChange={(e) => setJobTitle(e.target.value)}
                  required
                  placeholder="Senior Accountant"
                />
              </div>
              <button className="primary btn-sm" disabled={busy === "job"} type="submit">
                Create job
              </button>
            </form>
          </div>
          <div className="card">
            <h3>Jobs</h3>
            {jobs.length === 0 ? (
              <p className="muted">No jobs yet.</p>
            ) : (
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>Title</th>
                      <th>Department</th>
                      <th>Status</th>
                      <th>Candidates</th>
                      <th>Opened</th>
                    </tr>
                  </thead>
                  <tbody>
                    {jobs.map((j) => (
                      <tr key={j.id}>
                        <td>
                          <b>{j.title}</b>
                        </td>
                        <td>{j.department || "—"}</td>
                        <td>
                          <span className={`badge ${badgeClass(j.status)}`}>{j.status}</span>
                        </td>
                        <td>{j.candidate_count ?? 0}</td>
                        <td>{String(j.created_at ?? "").slice(0, 10)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>
        </>
      )}

      {tab === "candidates" && (
        <>
          <div className="card">
            <h3 style={{ marginTop: 0 }}>Add a candidate</h3>
            <form onSubmit={createCandidate}>
              <div className="grid cols2">
                <div>
                  <label>Job</label>
                  <select value={candJob} onChange={(e) => setCandJob(e.target.value)} required>
                    <option value="">Choose a job</option>
                    {jobs.map((j) => (
                      <option key={j.id} value={j.id}>
                        {j.title}
                      </option>
                    ))}
                  </select>
                </div>
                <div />
                <div>
                  <label>First name</label>
                  <input
                    value={candFirst}
                    onChange={(e) => setCandFirst(e.target.value)}
                    required
                  />
                </div>
                <div>
                  <label>Last name</label>
                  <input value={candLast} onChange={(e) => setCandLast(e.target.value)} required />
                </div>
                <div>
                  <label>Email</label>
                  <input
                    type="email"
                    value={candEmail}
                    onChange={(e) => setCandEmail(e.target.value)}
                    required
                  />
                </div>
              </div>
              <button
                className="primary btn-sm"
                disabled={busy === "cand"}
                type="submit"
                style={{ justifySelf: "start", marginTop: 10 }}
              >
                Add candidate
              </button>
            </form>
          </div>

          <div className="card">
            <div
              style={{
                display: "flex",
                justifyContent: "space-between",
                alignItems: "end",
                gap: 12,
                flexWrap: "wrap",
              }}
            >
              <h3 style={{ margin: 0 }}>Candidates</h3>
              <label>
                Job filter{" "}
                <select value={jobFilter} onChange={(e) => setJobFilter(e.target.value)}>
                  <option value="">All jobs</option>
                  {jobs.map((j) => (
                    <option key={j.id} value={j.id}>
                      {j.title}
                    </option>
                  ))}
                </select>
              </label>
            </div>
            {candidates.length === 0 ? (
              <p className="muted">No candidates yet.</p>
            ) : (
              <div className="table-wrap" style={{ marginTop: 10 }}>
                <table>
                  <thead>
                    <tr>
                      <th>Candidate</th>
                      <th>Job</th>
                      <th>Stage</th>
                      <th>Interviews</th>
                      <th>Move to</th>
                    </tr>
                  </thead>
                  <tbody>
                    {candidates.map((c) => {
                      const nexts = NEXT_STAGES[c.stage] ?? [];
                      return (
                        <tr key={c.id}>
                          <td>
                            <b>
                              {c.first_name} {c.last_name}
                            </b>
                            <br />
                            <span className="muted">{c.email}</span>
                          </td>
                          <td>{c.job_title || "—"}</td>
                          <td>
                            <span className={`badge ${badgeClass(c.stage)}`}>{c.stage}</span>
                          </td>
                          <td>{c.interview_count ?? 0}</td>
                          <td>
                            {nexts.length > 0 ? (
                              <span style={{ display: "flex", gap: 6, alignItems: "center" }}>
                                <select
                                  value={stageChoices[c.id] ?? nexts[0]}
                                  onChange={(e) =>
                                    setStageChoices({ ...stageChoices, [c.id]: e.target.value })
                                  }
                                >
                                  {nexts.map((n) => (
                                    <option key={n} value={n}>
                                      {n}
                                    </option>
                                  ))}
                                </select>
                                <button
                                  type="button"
                                  className="primary btn-sm"
                                  disabled={busy === c.id}
                                  onClick={() => moveStage(c)}
                                >
                                  Move
                                </button>
                              </span>
                            ) : (
                              "—"
                            )}
                          </td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              </div>
            )}
          </div>

          <div className="card">
            <h3 style={{ marginTop: 0 }}>Schedule an interview</h3>
            <form onSubmit={addInterview}>
              <div className="grid cols2">
                <div>
                  <label>Candidate</label>
                  <select value={ivCand} onChange={(e) => setIvCand(e.target.value)} required>
                    <option value="">Choose a candidate</option>
                    {candidates.map((c) => (
                      <option key={c.id} value={c.id}>
                        {c.first_name} {c.last_name}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label>When</label>
                  <input
                    type="datetime-local"
                    value={ivWhen}
                    onChange={(e) => setIvWhen(e.target.value)}
                    required
                  />
                </div>
                <div>
                  <label>Interviewer</label>
                  <input
                    value={ivWho}
                    onChange={(e) => setIvWho(e.target.value)}
                    required
                    placeholder="Hiring manager"
                  />
                </div>
              </div>
              <button
                className="primary btn-sm"
                disabled={busy === "interview"}
                type="submit"
                style={{ justifySelf: "start", marginTop: 10 }}
              >
                Schedule
              </button>
            </form>
          </div>
        </>
      )}

      {tab === "offers" && (
        <>
          <div className="card">
            <h3 style={{ marginTop: 0 }}>Create an offer (draft)</h3>
            <form onSubmit={createOffer}>
              <div className="grid cols2">
                <div>
                  <label>Candidate</label>
                  <select value={offerCand} onChange={(e) => setOfferCand(e.target.value)} required>
                    <option value="">Choose a candidate</option>
                    {candidates.map((c) => (
                      <option key={c.id} value={c.id}>
                        {c.first_name} {c.last_name}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label>Annual salary</label>
                  <input
                    type="number"
                    min="0"
                    step={amountStep(offerCurrency)}
                    value={offerAnnual}
                    onChange={(e) => setOfferAnnual(e.target.value)}
                    required
                  />
                </div>
                <div>
                  <label>Currency</label>
                  <select
                    value={offerCurrency}
                    onChange={(e) => setOfferCurrency(e.target.value)}
                    required
                  >
                    <option value="">Choose a currency</option>
                    {(ref?.currencies ?? []).map((c) => (
                      <option key={c.code} value={c.code}>
                        {currencyLabel(c)}
                      </option>
                    ))}
                    {offerCurrency &&
                      !(ref?.currencies ?? []).some((c) => c.code === offerCurrency) && (
                        <option value={offerCurrency}>{offerCurrency}</option>
                      )}
                  </select>
                  {refError && <p className="acc-note">{refError}</p>}
                </div>
                <div>
                  <label>Start date</label>
                  <input
                    type="date"
                    value={offerStart}
                    onChange={(e) => setOfferStart(e.target.value)}
                    required
                  />
                </div>
                <div>
                  <label>Contract type</label>
                  <select value={offerType} onChange={(e) => setOfferType(e.target.value)}>
                    <option value="permanent">Permanent</option>
                    <option value="fixed_term">Fixed term</option>
                    <option value="part_time">Part time</option>
                    <option value="contractor">Contractor</option>
                  </select>
                </div>
              </div>
              <button
                className="primary btn-sm"
                disabled={busy === "offer"}
                type="submit"
                style={{ justifySelf: "start", marginTop: 10 }}
              >
                Create draft offer
              </button>
            </form>
          </div>

          <div className="card">
            <h3>Offers</h3>
            {offers.length === 0 ? (
              <p className="muted">No offers yet.</p>
            ) : (
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>Candidate</th>
                      <th>Job</th>
                      <th>Salary</th>
                      <th>Start</th>
                      <th>Status</th>
                      <th>Action</th>
                    </tr>
                  </thead>
                  <tbody>
                    {offers.map((o) => (
                      <tr key={o.id}>
                        <td>
                          <b>{o.candidate_name || o.candidate_id}</b>
                        </td>
                        <td>{o.job_title || "—"}</td>
                        <td>{moneyFmt(o.annual_cents ?? 0, o.currency)} / year</td>
                        <td>{o.start_date || "—"}</td>
                        <td>
                          <span className={`badge ${badgeClass(o.status)}`}>{o.status}</span>
                        </td>
                        <td>
                          <span style={{ display: "flex", gap: 6, flexWrap: "wrap" }}>
                            {o.status === "draft" && (
                              <button
                                type="button"
                                className="primary btn-sm"
                                disabled={busy === o.id}
                                onClick={() =>
                                  run(
                                    o.id,
                                    () => hrApi.decideOffer(o.id, "submit"),
                                    "Offer sent for approval.",
                                  )
                                }
                              >
                                Submit
                              </button>
                            )}
                            {o.status === "pending_approval" && (
                              <>
                                <button
                                  type="button"
                                  className="primary btn-sm"
                                  disabled={busy === o.id}
                                  onClick={() =>
                                    run(
                                      o.id,
                                      () => hrApi.decideOffer(o.id, "approve"),
                                      "Offer approved.",
                                    )
                                  }
                                >
                                  Approve
                                </button>
                                <button
                                  type="button"
                                  className="ghost btn-sm"
                                  disabled={busy === o.id}
                                  onClick={() =>
                                    run(
                                      o.id,
                                      () => hrApi.decideOffer(o.id, "reject"),
                                      "Offer rejected.",
                                    )
                                  }
                                >
                                  Reject
                                </button>
                              </>
                            )}
                            {o.status === "approved" && (
                              <button
                                type="button"
                                className="primary btn-sm"
                                disabled={busy === o.id}
                                onClick={() =>
                                  run(o.id, () => hrApi.sendOffer(o.id), "Offer marked sent.")
                                }
                              >
                                Send
                              </button>
                            )}
                            {o.status === "sent" && (
                              <>
                                <button
                                  type="button"
                                  className="primary btn-sm"
                                  disabled={busy === o.id}
                                  onClick={() =>
                                    run(
                                      o.id,
                                      () => hrApi.candidateDecision(o.id, true),
                                      "Candidate accepted.",
                                    )
                                  }
                                >
                                  Accepted
                                </button>
                                <button
                                  type="button"
                                  className="ghost btn-sm"
                                  disabled={busy === o.id}
                                  onClick={() =>
                                    run(
                                      o.id,
                                      () => hrApi.candidateDecision(o.id, false),
                                      "Candidate declined.",
                                    )
                                  }
                                >
                                  Declined
                                </button>
                              </>
                            )}
                            {o.status === "accepted" && (
                              <button
                                type="button"
                                className="primary btn-sm"
                                disabled={busy === o.id}
                                onClick={() => hireOffer(o)}
                              >
                                Hire
                              </button>
                            )}
                            {o.status === "hired" && (
                              <span className="muted">Employee created</span>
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
              Separation of duties: the person who created an offer cannot approve it. Ask another
              manager or an admin.
            </p>
          </div>
        </>
      )}
    </div>
  );
}
