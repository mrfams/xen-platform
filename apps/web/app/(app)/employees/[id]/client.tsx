"use client";

// Employee profile: one person, everything Flow knows, in one screen.
// Reads GET /v1/employees/{id}/profile (one call, tenant-guarded).

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { hrApi, userActionFor } from "../../../../lib/api";
import { badgeClass } from "../../../../lib/ui";

type TabId =
  | "overview"
  | "contracts"
  | "documents"
  | "leave"
  | "permits"
  | "onboarding"
  | "changes"
  | "growth"
  | "pay";

const TABS: { id: TabId; label: string }[] = [
  { id: "overview", label: "Overview" },
  { id: "contracts", label: "Contracts" },
  { id: "documents", label: "Documents" },
  { id: "leave", label: "Time off" },
  { id: "permits", label: "Permits" },
  { id: "onboarding", label: "Onboarding" },
  { id: "changes", label: "Changes" },
  { id: "growth", label: "Growth" },
  { id: "pay", label: "Pay and benefits" },
];

function humanize(key: string): string {
  const s = key.replace(/_/g, " ").replace(/([a-z])([A-Z])/g, "$1 $2");
  return s.charAt(0).toUpperCase() + s.slice(1);
}

function fmtDate(v: any): string {
  if (!v) return "—";
  return String(v).slice(0, 10);
}

function days(n: any): string {
  const v = Number(n);
  if (!Number.isFinite(v)) return "—";
  return (v / 100).toFixed(2);
}

function Badge({ value }: { value: any }) {
  if (!value) return <>—</>;
  const s = String(value);
  return <span className={`badge ${badgeClass(s)}`}>{s}</span>;
}

function Empty({ children }: { children: string }) {
  return <p className="muted">{children}</p>;
}

function formatValue(v: any): string {
  if (Array.isArray(v)) {
    return v.map((x) => (typeof x === "object" ? formatValue(x) : String(x))).join(", ");
  }
  if (v && typeof v === "object") {
    return Object.entries(v)
      .filter(([, val]) => val !== null && val !== undefined && val !== "")
      .map(
        ([key, val]) =>
          `${humanize(key)}: ${typeof val === "object" ? formatValue(val) : String(val)}`,
      )
      .join("; ");
  }
  return String(v);
}

function KeyValues({ row }: { row: Record<string, any> }) {
  const entries = Object.entries(row).filter(
    ([k, v]) => v !== null && v !== undefined && v !== "" && k !== "id" && k !== "tenant_id",
  );
  if (entries.length === 0) return <Empty>No details recorded.</Empty>;
  return (
    <dl className="org-entity-meta">
      {entries.map(([k, v]) => (
        <div key={k}>
          <dt>{humanize(k)}</dt>
          <dd>
            {typeof v === "object"
              ? formatValue(v)
              : typeof v === "boolean"
                ? v
                  ? "Yes"
                  : "No"
                : String(v)}
          </dd>
        </div>
      ))}
    </dl>
  );
}

export default function EmployeeProfileClient({ employeeId }: { employeeId: string }) {
  const id = employeeId;
  const [profile, setProfile] = useState<any>(null);
  const [tab, setTab] = useState<TabId>("overview");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  const load = useCallback(async () => {
    if (!id) return;
    setLoading(true);
    setError("");
    try {
      const p = await hrApi.profile(id);
      setProfile(p);
    } catch (e: any) {
      setProfile(null);
      setError(userActionFor(e));
    } finally {
      setLoading(false);
    }
  }, [id]);

  useEffect(() => {
    void load();
  }, [load]);

  if (loading) {
    return (
      <div className="card">
        <p className="muted" style={{ margin: 0 }}>
          Loading person…
        </p>
      </div>
    );
  }

  if (error || !profile) {
    return (
      <div>
        <div className="rec-head">
          <div>
            <span className="eyebrow">People</span>
            <h1>Person</h1>
          </div>
          <Link className="ghost btn-sm" href="/records">
            Back to records
          </Link>
        </div>
        <div className="error" role="alert">
          {error || "This person could not be loaded."}
        </div>
      </div>
    );
  }

  const p = profile.person ?? {};
  const name = `${p.first_name ?? ""} ${p.last_name ?? ""}`.trim() || "Unnamed person";
  const contracts: any[] = profile.contracts ?? [];
  const documents: any[] = profile.documents ?? [];
  const leave: any[] = profile.leave_balances ?? [];
  const permits: any[] = profile.permits ?? [];
  const onboarding: any[] = profile.onboarding ?? [];
  const changes: any[] = profile.changes ?? [];
  const statusHistory: any[] = profile.status_history ?? [];
  const employments: any[] = profile.employments ?? [];
  const assignments: any[] = profile.assignments ?? [];
  const goals: any[] = profile.goals ?? [];
  const enrolments: any[] = profile.enrolments ?? [];
  const reviews: any[] = profile.reviews ?? [];
  const skills: any[] = profile.skills ?? [];
  const loans: any[] = profile.loans ?? [];
  const benefits: any[] = profile.benefits ?? [];
  const pension: any[] = profile.pension ?? [];

  return (
    <div>
      <div className="rec-head">
        <div>
          <span className="eyebrow">Person</span>
          <h1 style={{ marginTop: 0 }}>{name}</h1>
          <p>
            {p.job_title || "No job title"}
            {p.employee_number ? ` · ${p.employee_number}` : ""}
            {p.location ? ` · ${p.location}` : ""}
          </p>
        </div>
        <div className="row" style={{ gap: 8 }}>
          <Badge value={p.status} />
          <Link className="ghost btn-sm" href="/records">
            Back to records
          </Link>
        </div>
      </div>

      <div className="acc-tabs" role="tablist" aria-label="Person sections">
        {TABS.map((t) => (
          <button
            key={t.id}
            type="button"
            role="tab"
            aria-selected={tab === t.id}
            className={`acc-tab${tab === t.id ? " on" : ""}`}
            onClick={() => setTab(t.id)}
          >
            {t.label}
          </button>
        ))}
      </div>

      {tab === "overview" && (
        <>
          <section className="card">
            <h2 style={{ marginTop: 0 }}>Details</h2>
            <dl className="org-entity-meta">
              <div>
                <dt>Email</dt>
                <dd>{p.email || "Not set"}</dd>
              </div>
              <div>
                <dt>Phone</dt>
                <dd>{p.phone || "Not set"}</dd>
              </div>
              <div>
                <dt>Start date</dt>
                <dd>{fmtDate(p.start_date)}</dd>
              </div>
              <div>
                <dt>End date</dt>
                <dd>{fmtDate(p.end_date)}</dd>
              </div>
              <div>
                <dt>Worker type</dt>
                <dd>{p.worker_type || "Not set"}</dd>
              </div>
              <div>
                <dt>Nationality</dt>
                <dd>{p.nationality || "Not set"}</dd>
              </div>
              <div>
                <dt>Date of birth</dt>
                <dd>{fmtDate(p.date_of_birth)}</dd>
              </div>
              <div>
                <dt>Bank account</dt>
                <dd>{p.bank_last4 ? `•••• ${p.bank_last4}` : "Not set"}</dd>
              </div>
              <div>
                <dt>Open contracts</dt>
                <dd>{Number(profile.open_contracts ?? 0)}</dd>
              </div>
            </dl>
          </section>

          <section className="card">
            <h2 style={{ marginTop: 0 }}>Employments</h2>
            {employments.length === 0 ? (
              <Empty>No employments recorded.</Empty>
            ) : (
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>From</th>
                      <th>To</th>
                      <th>Type</th>
                      <th>Department</th>
                      <th>Position</th>
                      <th>Manager</th>
                      <th>Entity</th>
                      <th>FTE</th>
                    </tr>
                  </thead>
                  <tbody>
                    {employments.map((m, i) => (
                      <tr key={String(m.id ?? i)}>
                        <td>{fmtDate(m.effective_from)}</td>
                        <td>{fmtDate(m.effective_to)}</td>
                        <td>{m.worker_type || "—"}</td>
                        <td>{m.department_name || "—"}</td>
                        <td>{m.position_title || "—"}</td>
                        <td>{m.manager_name || "—"}</td>
                        <td>{m.legal_entity_name || "—"}</td>
                        <td>{m.fte_hundredths ? days(m.fte_hundredths) : "—"}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </section>

          <section className="card">
            <h2 style={{ marginTop: 0 }}>Assignments</h2>
            {assignments.length === 0 ? (
              <Empty>No dated assignments recorded.</Empty>
            ) : (
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>From</th>
                      <th>To</th>
                      <th>Department</th>
                      <th>Entity</th>
                      <th>Cost centre</th>
                      <th>Project</th>
                      <th>Position</th>
                    </tr>
                  </thead>
                  <tbody>
                    {assignments.map((a, i) => (
                      <tr key={String(a.id ?? i)}>
                        <td>{fmtDate(a.effective_from)}</td>
                        <td>{fmtDate(a.effective_to)}</td>
                        <td>{a.department || "—"}</td>
                        <td>{a.entity || "—"}</td>
                        <td>{a.cost_center || "—"}</td>
                        <td>{a.project || "—"}</td>
                        <td>{a.position || "—"}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </section>

          <section className="card">
            <h2 style={{ marginTop: 0 }}>Status history</h2>
            {statusHistory.length === 0 ? (
              <Empty>No status changes recorded.</Empty>
            ) : (
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>Date</th>
                      <th>From</th>
                      <th>To</th>
                      <th>Reason</th>
                    </tr>
                  </thead>
                  <tbody>
                    {statusHistory.map((s, i) => (
                      <tr key={i}>
                        <td>{fmtDate(s.created_at)}</td>
                        <td>
                          <Badge value={s.old_status} />
                        </td>
                        <td>
                          <Badge value={s.new_status} />
                        </td>
                        <td>{s.reason || "—"}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </section>
        </>
      )}

      {tab === "contracts" && (
        <section className="card">
          <h2 style={{ marginTop: 0 }}>Contracts</h2>
          {contracts.length === 0 ? (
            <Empty>No contracts recorded.</Empty>
          ) : (
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Type</th>
                    <th>Title</th>
                    <th>Start</th>
                    <th>End</th>
                    <th>Status</th>
                    <th>Notice days</th>
                    <th>Days to expiry</th>
                  </tr>
                </thead>
                <tbody>
                  {contracts.map((c, i) => (
                    <tr key={String(c.id ?? i)}>
                      <td>{c.contract_type_code || "—"}</td>
                      <td>{c.title || c.reference || "—"}</td>
                      <td>{fmtDate(c.start_date)}</td>
                      <td>{fmtDate(c.end_date)}</td>
                      <td>
                        <Badge value={c.status} />
                      </td>
                      <td>{c.notice_days ?? "—"}</td>
                      <td>
                        {c.end_date && Number(c.days_to_expiry) <= 60
                          ? `${c.days_to_expiry}`
                          : c.end_date
                            ? `${c.days_to_expiry}`
                            : "—"}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </section>
      )}

      {tab === "documents" && (
        <section className="card">
          <h2 style={{ marginTop: 0 }}>Documents</h2>
          {documents.length === 0 ? (
            <Empty>No documents recorded.</Empty>
          ) : (
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Type</th>
                    <th>Title</th>
                    <th>Issuer</th>
                    <th>Issued</th>
                    <th>Expires</th>
                    <th>Days left</th>
                    <th>E-sign</th>
                  </tr>
                </thead>
                <tbody>
                  {documents.map((d, i) => (
                    <tr key={String(d.id ?? i)}>
                      <td>{d.doc_type || "—"}</td>
                      <td>{d.title || "—"}</td>
                      <td>{d.issuer || "—"}</td>
                      <td>{fmtDate(d.issue_date)}</td>
                      <td>{fmtDate(d.expiry_date)}</td>
                      <td>{d.expiry_date ? String(d.days_to_expiry ?? "—") : "—"}</td>
                      <td>{d.esign_status || "—"}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </section>
      )}

      {tab === "leave" && (
        <section className="card">
          <h2 style={{ marginTop: 0 }}>Time-off balances</h2>
          {leave.length === 0 ? (
            <Empty>No leave balances recorded.</Empty>
          ) : (
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Kind</th>
                    <th>Year</th>
                    <th>Entitlement (days)</th>
                    <th>Carry-over (days)</th>
                  </tr>
                </thead>
                <tbody>
                  {leave.map((b, i) => (
                    <tr key={i}>
                      <td>{b.kind || "—"}</td>
                      <td>{b.year ?? "—"}</td>
                      <td className="num">{days(b.ent_hundredths)}</td>
                      <td className="num">{days(b.carryover_hundredths)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </section>
      )}

      {tab === "permits" && (
        <section className="card">
          <h2 style={{ marginTop: 0 }}>Permits and residence documents</h2>
          {permits.length === 0 ? (
            <Empty>No permits recorded.</Empty>
          ) : (
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Type</th>
                    <th>Number</th>
                    <th>Country</th>
                    <th>Status</th>
                    <th>Issued</th>
                    <th>Expires</th>
                    <th>Days left</th>
                  </tr>
                </thead>
                <tbody>
                  {permits.map((r, i) => (
                    <tr key={i}>
                      <td>{r.doc_type || "—"}</td>
                      <td>{r.doc_number || "—"}</td>
                      <td>{r.issuing_country || "—"}</td>
                      <td>
                        <Badge value={r.status} />
                      </td>
                      <td>{fmtDate(r.issued_on)}</td>
                      <td>{fmtDate(r.expires_on)}</td>
                      <td>{r.expires_on ? String(r.days_to_expiry ?? "—") : "—"}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </section>
      )}

      {tab === "onboarding" && (
        <section className="card">
          <h2 style={{ marginTop: 0 }}>Onboarding</h2>
          {onboarding.length === 0 ? (
            <Empty>No onboarding steps recorded.</Empty>
          ) : (
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Step</th>
                    <th>Status</th>
                    <th>Due</th>
                    <th>Completed</th>
                  </tr>
                </thead>
                <tbody>
                  {onboarding.map((s, i) => (
                    <tr key={String(s.id ?? i)}>
                      <td>{s.label || s.step_key || "—"}</td>
                      <td>
                        <Badge value={s.status} />
                      </td>
                      <td>{fmtDate(s.due_date)}</td>
                      <td>{fmtDate(s.completed_at)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </section>
      )}

      {tab === "changes" && (
        <section className="card">
          <h2 style={{ marginTop: 0 }}>Effective-dated changes</h2>
          {changes.length === 0 ? (
            <Empty>No changes recorded.</Empty>
          ) : (
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Kind</th>
                    <th>Effective from</th>
                    <th>Status</th>
                    <th>Reason</th>
                    <th>Applied</th>
                  </tr>
                </thead>
                <tbody>
                  {changes.map((c, i) => (
                    <tr key={String(c.id ?? i)}>
                      <td>{c.kind || "—"}</td>
                      <td>{fmtDate(c.effective_from)}</td>
                      <td>
                        <Badge value={c.status} />
                      </td>
                      <td>{c.reason || "—"}</td>
                      <td>{fmtDate(c.applied_at)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </section>
      )}

      {tab === "growth" && (
        <>
          <section className="card">
            <h2 style={{ marginTop: 0 }}>Goals</h2>
            {goals.length === 0 ? (
              <Empty>No goals recorded.</Empty>
            ) : (
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>Goal</th>
                      <th>Progress</th>
                      <th>Created</th>
                    </tr>
                  </thead>
                  <tbody>
                    {goals.map((g, i) => (
                      <tr key={String(g.id ?? i)}>
                        <td>{g.title || "—"}</td>
                        <td>{days(g.progress_hundredths)}%</td>
                        <td>{fmtDate(g.created_at)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </section>
          <section className="card">
            <h2 style={{ marginTop: 0 }}>Courses</h2>
            {enrolments.length === 0 ? (
              <Empty>No course enrolments recorded.</Empty>
            ) : (
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>Course</th>
                      <th>Status</th>
                      <th>Required</th>
                      <th>Due</th>
                      <th>Completed</th>
                    </tr>
                  </thead>
                  <tbody>
                    {enrolments.map((e, i) => (
                      <tr key={String(e.id ?? i)}>
                        <td>{e.title || "—"}</td>
                        <td>
                          <Badge value={e.status} />
                        </td>
                        <td>{e.required ? "Yes" : "No"}</td>
                        <td>{fmtDate(e.due_on)}</td>
                        <td>{fmtDate(e.completed_at)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </section>
          <section className="card">
            <h2 style={{ marginTop: 0 }}>Reviews</h2>
            {reviews.length === 0 ? (
              <Empty>No reviews recorded.</Empty>
            ) : (
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>Cycle</th>
                      <th>Reviewer</th>
                      <th>Status</th>
                      <th>Rating</th>
                      <th>Summary</th>
                    </tr>
                  </thead>
                  <tbody>
                    {reviews.map((r, i) => (
                      <tr key={String(r.id ?? i)}>
                        <td>{r.cycle_name || "—"}</td>
                        <td>{r.reviewer_kind || "—"}</td>
                        <td>
                          <Badge value={r.status} />
                        </td>
                        <td>{r.rating ?? "—"}</td>
                        <td>{r.summary || r.manager_summary || r.self_summary || "—"}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </section>
          <section className="card">
            <h2 style={{ marginTop: 0 }}>Skills</h2>
            {skills.length === 0 ? (
              <Empty>No skills recorded.</Empty>
            ) : (
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>Skill</th>
                      <th>Level</th>
                      <th>Expires</th>
                    </tr>
                  </thead>
                  <tbody>
                    {skills.map((s, i) => (
                      <tr key={String(s.id ?? i)}>
                        <td>{s.skill || s.name || "—"}</td>
                        <td>{s.level || "—"}</td>
                        <td>{fmtDate(s.expires_on ?? s.expiry_date)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </section>
        </>
      )}

      {tab === "pay" && (
        <>
          <section className="card">
            <h2 style={{ marginTop: 0 }}>Loans</h2>
            {loans.length === 0 ? (
              <Empty>No loans recorded.</Empty>
            ) : (
              loans.map((l, i) => <KeyValues key={String(l.id ?? i)} row={l} />)
            )}
          </section>
          <section className="card">
            <h2 style={{ marginTop: 0 }}>Benefits</h2>
            {benefits.length === 0 ? (
              <Empty>No benefits recorded.</Empty>
            ) : (
              benefits.map((b, i) => <KeyValues key={String(b.id ?? i)} row={b} />)
            )}
          </section>
          <section className="card">
            <h2 style={{ marginTop: 0 }}>Pension</h2>
            {pension.length === 0 ? (
              <Empty>No pension enrolment recorded.</Empty>
            ) : (
              pension.map((x, i) => <KeyValues key={String(x.id ?? i)} row={x} />)
            )}
          </section>
        </>
      )}
    </div>
  );
}
