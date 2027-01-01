"use client";

// Learning: courses, enrolments, required-by-role, and skills with expiry.
import { useEffect, useState } from "react";
import { api, hrApi, userActionFor } from "../../../lib/api";
import { badgeClass } from "../../../lib/ui";

export default function LearningPage() {
  const [employees, setEmployees] = useState<any[]>([]);
  const [courses, setCourses] = useState<any[]>([]);
  const [enrolments, setEnrolments] = useState<any[]>([]);
  const [skills, setSkills] = useState<any[]>([]);
  const [requirements, setRequirements] = useState<any[]>([]);
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState("");

  const [courseCode, setCourseCode] = useState("");
  const [courseTitle, setCourseTitle] = useState("");
  const [courseHours, setCourseHours] = useState("");
  const [courseValid, setCourseValid] = useState("");
  const [reqCourse, setReqCourse] = useState("");
  const [reqRole, setReqRole] = useState("");
  const [reqDays, setReqDays] = useState("30");
  const [enrolCourse, setEnrolCourse] = useState("");
  const [enrolEmp, setEnrolEmp] = useState("");
  const [skillEmp, setSkillEmp] = useState("");
  const [skillKind, setSkillKind] = useState("skill");
  const [skillCode, setSkillCode] = useState("");
  const [skillName, setSkillName] = useState("");
  const [skillExpiry, setSkillExpiry] = useState("");

  async function load() {
    setError("");
    try {
      const [e, c, en, sk, rq] = await Promise.all([
        api.employees().catch(() => ({ items: [] })),
        hrApi.courses().catch(() => []),
        hrApi.enrolments().catch(() => []),
        hrApi.skills().catch(() => []),
        hrApi.courseRequirements().catch(() => []),
      ]);
      setEmployees(e?.items ?? e ?? []);
      setCourses(c ?? []);
      setEnrolments(en ?? []);
      setSkills(sk ?? []);
      setRequirements(rq ?? []);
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

  return (
    <div className="page">
      <div className="page-head">
        <h1 className="page-title">Learning and skills</h1>
        <p className="muted">Courses, enrolments, required-by-role, and skills with expiry.</p>
      </div>
      {error ? <div className="alert error">{error}</div> : null}
      {msg ? <div className="alert success">{msg}</div> : null}

      <div className="grid cols2">
        <section className="card">
          <h3 style={{ marginTop: 0 }}>Courses</h3>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              void run(
                "course",
                async () => {
                  await hrApi.createCourse({
                    code: courseCode.trim(),
                    title: courseTitle.trim(),
                    hours: Number(courseHours) || 0,
                    valid_months: Number(courseValid) || 0,
                  });
                  setCourseCode("");
                  setCourseTitle("");
                  setCourseHours("");
                  setCourseValid("");
                },
                "Course saved.",
              );
            }}
            className="row"
            style={{ flexWrap: "wrap", gap: 8, alignItems: "flex-end" }}
          >
            <label>
              Code
              <input
                className="input"
                value={courseCode}
                onChange={(e) => setCourseCode(e.target.value)}
                style={{ width: 100 }}
              />
            </label>
            <label>
              Title
              <input
                className="input"
                value={courseTitle}
                onChange={(e) => setCourseTitle(e.target.value)}
                style={{ width: 220 }}
              />
            </label>
            <label>
              Hours
              <input
                className="input"
                value={courseHours}
                onChange={(e) => setCourseHours(e.target.value)}
                style={{ width: 80 }}
              />
            </label>
            <label>
              Valid months
              <input
                className="input"
                value={courseValid}
                onChange={(e) => setCourseValid(e.target.value)}
                style={{ width: 90 }}
              />
            </label>
            <button className="primary btn-sm" type="submit" disabled={busy !== ""}>
              Save course
            </button>
          </form>
          <div className="table-wrap" style={{ marginTop: 10 }}>
            <table>
              <thead>
                <tr>
                  <th>Code</th>
                  <th>Title</th>
                  <th>Hours</th>
                  <th>Valid months</th>
                </tr>
              </thead>
              <tbody>
                {courses.map((c) => (
                  <tr key={c.id}>
                    <td>{c.code}</td>
                    <td>{c.title}</td>
                    <td>{c.hours ?? "—"}</td>
                    <td>{c.valid_months ?? "—"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>

        <section className="card">
          <h3 style={{ marginTop: 0 }}>Course requirements</h3>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              void run(
                "req",
                async () => {
                  await hrApi.saveCourseRequirement({
                    course_id: reqCourse,
                    role_code: reqRole.trim(),
                    due_days: Number(reqDays) || 30,
                  });
                  setReqCourse("");
                  setReqRole("");
                },
                "Requirement saved.",
              );
            }}
            className="row"
            style={{ flexWrap: "wrap", gap: 8, alignItems: "flex-end" }}
          >
            <label>
              Course
              <select value={reqCourse} onChange={(e) => setReqCourse(e.target.value)}>
                <option value="">Select…</option>
                {courses.map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.code} — {c.title}
                  </option>
                ))}
              </select>
            </label>
            <label>
              Role code
              <input
                className="input"
                value={reqRole}
                onChange={(e) => setReqRole(e.target.value)}
                style={{ width: 140 }}
              />
            </label>
            <label>
              Due days
              <input
                className="input"
                value={reqDays}
                onChange={(e) => setReqDays(e.target.value)}
                style={{ width: 80 }}
              />
            </label>
            <button className="primary btn-sm" type="submit" disabled={busy !== ""}>
              Save requirement
            </button>
          </form>
          <div className="table-wrap" style={{ marginTop: 10 }}>
            <table>
              <thead>
                <tr>
                  <th>Course</th>
                  <th>Role</th>
                  <th>Due days</th>
                </tr>
              </thead>
              <tbody>
                {requirements.map((r) => (
                  <tr key={r.id}>
                    <td>{r.course_code || r.course_id}</td>
                    <td>{r.role_code || "—"}</td>
                    <td>{r.due_days ?? "—"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>
      </div>

      <div className="grid cols2" style={{ marginTop: 16 }}>
        <section className="card">
          <h3 style={{ marginTop: 0 }}>Enrolments</h3>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              void run(
                "enrol",
                async () => {
                  await hrApi.enrolCourse({ course_id: enrolCourse, employee_id: enrolEmp });
                  setEnrolCourse("");
                  setEnrolEmp("");
                },
                "Enrolment created.",
              );
            }}
            className="row"
            style={{ flexWrap: "wrap", gap: 8, alignItems: "flex-end" }}
          >
            <label>
              Course
              <select value={enrolCourse} onChange={(e) => setEnrolCourse(e.target.value)}>
                <option value="">Select…</option>
                {courses.map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.code}
                  </option>
                ))}
              </select>
            </label>
            <label>
              Employee
              <select value={enrolEmp} onChange={(e) => setEnrolEmp(e.target.value)}>
                <option value="">Select…</option>
                {employees.map((e) => (
                  <option key={e.id} value={e.id}>
                    {e.first_name} {e.last_name}
                  </option>
                ))}
              </select>
            </label>
            <button className="primary btn-sm" type="submit" disabled={busy !== ""}>
              Enrol
            </button>
          </form>
          <div className="table-wrap" style={{ marginTop: 10 }}>
            <table>
              <thead>
                <tr>
                  <th>Course</th>
                  <th>Employee</th>
                  <th>Status</th>
                  <th />
                </tr>
              </thead>
              <tbody>
                {enrolments.map((en) => (
                  <tr key={en.id}>
                    <td>{en.course_code || en.course_id}</td>
                    <td>{en.employee_name || en.employee_id}</td>
                    <td>
                      <span className={`badge ${badgeClass(en.status)}`}>{en.status}</span>
                    </td>
                    <td style={{ display: "flex", gap: 6 }}>
                      {en.status === "enrolled" ? (
                        <button
                          type="button"
                          className="ghost btn-sm"
                          disabled={busy === en.id}
                          onClick={() =>
                            void run(en.id, () => hrApi.startEnrolment(en.id), "Started.")
                          }
                        >
                          Start
                        </button>
                      ) : null}
                      {en.status === "in_progress" ? (
                        <button
                          type="button"
                          className="primary btn-sm"
                          disabled={busy === en.id}
                          onClick={() =>
                            void run(en.id, () => hrApi.completeEnrolment(en.id), "Completed.")
                          }
                        >
                          Complete
                        </button>
                      ) : null}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>

        <section className="card">
          <h3 style={{ marginTop: 0 }}>Skills and qualifications</h3>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              void run(
                "skill",
                async () => {
                  await hrApi.saveSkill({
                    employee_id: skillEmp,
                    kind: skillKind,
                    code: skillCode.trim(),
                    name: skillName.trim(),
                    expires_on: skillExpiry,
                  });
                  setSkillCode("");
                  setSkillName("");
                  setSkillExpiry("");
                },
                "Skill saved.",
              );
            }}
            className="row"
            style={{ flexWrap: "wrap", gap: 8, alignItems: "flex-end" }}
          >
            <label>
              Employee
              <select value={skillEmp} onChange={(e) => setSkillEmp(e.target.value)}>
                <option value="">Select…</option>
                {employees.map((e) => (
                  <option key={e.id} value={e.id}>
                    {e.first_name} {e.last_name}
                  </option>
                ))}
              </select>
            </label>
            <label>
              Kind
              <select value={skillKind} onChange={(e) => setSkillKind(e.target.value)}>
                <option value="skill">Skill</option>
                <option value="qualification">Qualification</option>
                <option value="certification">Certification</option>
              </select>
            </label>
            <label>
              Code
              <input
                className="input"
                value={skillCode}
                onChange={(e) => setSkillCode(e.target.value)}
                style={{ width: 120 }}
              />
            </label>
            <label>
              Name
              <input
                className="input"
                value={skillName}
                onChange={(e) => setSkillName(e.target.value)}
                style={{ width: 160 }}
              />
            </label>
            <label>
              Expires
              <input
                className="input"
                type="date"
                value={skillExpiry}
                onChange={(e) => setSkillExpiry(e.target.value)}
              />
            </label>
            <button className="primary btn-sm" type="submit" disabled={busy !== ""}>
              Save skill
            </button>
          </form>
          <div className="table-wrap" style={{ marginTop: 10 }}>
            <table>
              <thead>
                <tr>
                  <th>Person</th>
                  <th>Kind</th>
                  <th>Code</th>
                  <th>Name</th>
                  <th>Expires</th>
                </tr>
              </thead>
              <tbody>
                {skills.map((s) => (
                  <tr key={s.id}>
                    <td>{s.employee_name || s.employee_id}</td>
                    <td>{s.kind}</td>
                    <td>{s.code}</td>
                    <td>{s.name}</td>
                    <td>{s.expires_on || "—"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>
      </div>
    </div>
  );
}
