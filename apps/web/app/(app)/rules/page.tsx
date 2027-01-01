"use client";

// Rules: author dated rules as data, test the expression before approving,
// and approve or deactivate versions. The agent can never approve a rule.

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { api, userActionFor } from "../../../lib/api";
import { askConfirm } from "../../../lib/dialog";
import { badgeClass } from "../../../lib/ui";

type TestCase = { input: string; expected: string; tol: string };

const SAMPLE = "base * rate_bps / 10000";

export default function RulesPage() {
  const [rules, setRules] = useState<any[]>([]);
  const [err, setErr] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState("");

  // New rule form
  const [code, setCode] = useState("");
  const [expr, setExpr] = useState("");
  const [country, setCountry] = useState("");
  const [dept, setDept] = useState("");

  // Test runner
  const [testExpr, setTestExpr] = useState("");
  const [cases, setCases] = useState<TestCase[]>([
    { input: '{"base": 1000, "rate_bps": 500}', expected: "50", tol: "0.001" },
  ]);
  const [testResult, setTestResult] = useState("");

  const load = useCallback(async () => {
    setErr("");
    try {
      const r = await api.rules();
      setRules(Array.isArray(r) ? r : []);
    } catch (e: any) {
      setErr(userActionFor(e));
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

  async function runTest() {
    setTestResult("");
    setErr("");
    const parsed: { input: any; expected: number; tol?: number }[] = [];
    for (let i = 0; i < cases.length; i++) {
      const c = cases[i];
      let input: any;
      try {
        input = JSON.parse(c.input || "{}");
      } catch {
        setErr(`Case ${i + 1}: input must be valid JSON.`);
        return;
      }
      const expected = Number(c.expected);
      if (!Number.isFinite(expected)) {
        setErr(`Case ${i + 1}: expected must be a number.`);
        return;
      }
      const tol = c.tol.trim() ? Number(c.tol) : undefined;
      parsed.push({ input, expected, tol });
    }
    await withBusy("test", async () => {
      await api.testRule(testExpr.trim(), parsed);
      setTestResult(`Pass: ${parsed.length} case${parsed.length === 1 ? "" : "s"} matched.`);
    });
  }

  async function createRule() {
    if (!code.trim() || !expr.trim()) {
      setErr("Code and expression are required.");
      return;
    }
    await withBusy("create", async () => {
      await api.createRule({
        code: code.trim(),
        expression: expr.trim(),
        country: country.trim() || undefined,
        department_id: dept.trim() || undefined,
        scope: "tenant",
      });
      setMsg(`Rule ${code.trim()} created as a draft.`);
      setCode("");
      setExpr("");
      setCountry("");
      setDept("");
      await load();
    });
  }

  async function approveRule(id: string, code: string) {
    await withBusy(id, async () => {
      await api.approveRule(id);
      setMsg(`Rule ${code} approved.`);
      await load();
    });
  }

  async function deactivateRule(id: string, code: string) {
    const ok = await askConfirm({
      title: `Deactivate ${code}?`,
      text: "The rule stops applying to new calculations. Past results stay as they are.",
      confirmLabel: "Deactivate rule",
      danger: true,
    });
    if (!ok) return;
    await withBusy(id, async () => {
      await api.deactivateRule(id);
      setMsg(`Rule ${code} deactivated.`);
      await load();
    });
  }

  return (
    <div>
      <div className="rec-head">
        <div>
          <span className="eyebrow">Rules</span>
          <h1 style={{ marginTop: 0 }}>Rules</h1>
          <p>Dated, scoped rules as data. Test the expression, then a person approves it.</p>
        </div>
        <Link className="ghost btn-sm" href="/settings">
          Settings
        </Link>
      </div>

      {err ? (
        <div className="error" role="alert">
          {err}
        </div>
      ) : null}
      {msg ? <div className="ok">{msg}</div> : null}

      <section className="card" style={{ marginBottom: 16 }}>
        <h2 style={{ marginTop: 0 }}>Test runner</h2>
        <label>
          Expression
          <input
            className="input"
            value={testExpr}
            onChange={(e) => setTestExpr(e.target.value)}
            placeholder={SAMPLE}
            style={{ width: "100%", fontFamily: "var(--mono)" }}
          />
        </label>
        <div style={{ marginTop: 8 }}>
          {cases.map((c, i) => (
            <div
              key={i}
              className="row"
              style={{ flexWrap: "wrap", alignItems: "flex-end", gap: 8, marginBottom: 6 }}
            >
              <label>
                Case {i + 1} input (JSON)
                <input
                  className="input"
                  value={c.input}
                  onChange={(e) =>
                    setCases((prev) =>
                      prev.map((x, idx) => (idx === i ? { ...x, input: e.target.value } : x)),
                    )
                  }
                  placeholder='{"base": 1000}'
                />
              </label>
              <label>
                Expected
                <input
                  className="input"
                  value={c.expected}
                  onChange={(e) =>
                    setCases((prev) =>
                      prev.map((x, idx) => (idx === i ? { ...x, expected: e.target.value } : x)),
                    )
                  }
                />
              </label>
              <label>
                Tolerance
                <input
                  className="input"
                  value={c.tol}
                  onChange={(e) =>
                    setCases((prev) =>
                      prev.map((x, idx) => (idx === i ? { ...x, tol: e.target.value } : x)),
                    )
                  }
                />
              </label>
              <button
                type="button"
                className="ghost btn-sm"
                disabled={cases.length <= 1}
                onClick={() => setCases((prev) => prev.filter((_, idx) => idx !== i))}
              >
                Remove
              </button>
            </div>
          ))}
          <div style={{ display: "flex", gap: 8, flexWrap: "wrap", alignItems: "center" }}>
            <button
              type="button"
              className="ghost btn-sm"
              onClick={() =>
                setCases((prev) => [...prev, { input: "{}", expected: "0", tol: "0.001" }])
              }
            >
              Add case
            </button>
            <button
              type="button"
              className="primary btn-sm"
              disabled={busy !== "" || !testExpr.trim() || cases.length === 0}
              onClick={() => void runTest()}
            >
              Run tests
            </button>
            {testResult ? <span className="ok">{testResult}</span> : null}
          </div>
        </div>
      </section>

      <section className="card" style={{ marginBottom: 16 }}>
        <h2 style={{ marginTop: 0 }}>New tenant rule</h2>
        <div className="row" style={{ flexWrap: "wrap", alignItems: "flex-end", gap: 10 }}>
          <label>
            Code
            <input
              className="input"
              value={code}
              onChange={(e) => setCode(e.target.value)}
              placeholder="e.g. overtime_multiplier"
            />
          </label>
          <label>
            Expression
            <input
              className="input"
              value={expr}
              onChange={(e) => setExpr(e.target.value)}
              placeholder={SAMPLE}
              style={{ minWidth: 280, fontFamily: "var(--mono)" }}
            />
          </label>
          <label>
            Country (optional)
            <input
              className="input"
              value={country}
              onChange={(e) => setCountry(e.target.value)}
              placeholder="GM"
            />
          </label>
          <label>
            Department ID (optional)
            <input className="input" value={dept} onChange={(e) => setDept(e.target.value)} />
          </label>
          <button
            type="button"
            className="primary btn-sm"
            disabled={busy !== "" || !code.trim() || !expr.trim()}
            onClick={() => void createRule()}
          >
            Create draft
          </button>
        </div>
        <p className="muted" style={{ marginBottom: 0 }}>
          Drafts become active after a person approves them. The agent cannot approve rules.
        </p>
      </section>

      <div className="card">
        <h2 style={{ marginTop: 0 }}>Rules</h2>
        {rules.length === 0 ? (
          <p className="muted" style={{ margin: 0 }}>
            No rules yet.
          </p>
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Code</th>
                  <th>Status</th>
                  <th>Country</th>
                  <th>Version</th>
                  <th>Actions</th>
                </tr>
              </thead>
              <tbody>
                {rules.map((r) => (
                  <tr key={r.id}>
                    <td>{r.code}</td>
                    <td>
                      <span className={`badge ${badgeClass(String(r.status || ""))}`}>
                        {r.status}
                      </span>
                    </td>
                    <td>{r.country || "—"}</td>
                    <td>{r.version ?? "—"}</td>
                    <td>
                      <div style={{ display: "flex", gap: 6, flexWrap: "wrap" }}>
                        <button
                          type="button"
                          className="ghost btn-sm"
                          onClick={() => setTestExpr(String(r.expression || r.code || ""))}
                        >
                          Test
                        </button>
                        {r.status === "draft" && (
                          <button
                            type="button"
                            className="primary btn-sm"
                            disabled={busy === r.id}
                            onClick={() => void approveRule(r.id, r.code)}
                          >
                            Approve
                          </button>
                        )}
                        {r.status === "approved" && (
                          <button
                            type="button"
                            className="ghost btn-sm"
                            disabled={busy === r.id}
                            onClick={() => void deactivateRule(r.id, r.code)}
                          >
                            Deactivate
                          </button>
                        )}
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
