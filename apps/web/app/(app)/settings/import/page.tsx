"use client";

// CSV import wizard with per-row errors, plus tenant exports.
// Import runs on the API; a failed row never hides the rest of the batch.
import { useRef, useState } from "react";
import Link from "next/link";
import { API_URL, api } from "../../../../lib/api";

type Kind = "employees" | "accounts" | "parties" | "bank" | "payroll_history";
type ImportResult = {
  batch_id?: string;
  kind?: string;
  total_rows?: number;
  ok_rows?: number;
  error_rows?: number;
  errors?: { row?: number; message?: string }[];
};
type ImportError = { row?: number; message?: string };

const TEMPLATES: Record<Kind, string> = {
  employees:
    "first_name,last_name,email,phone,job_title,start_date,employee_number,pay_frequency,amount_cents,kind\nAda,Lovelace,ada@example.com,,Engineer,2026-01-01,E-001,monthly,600000,employee\n",
  accounts:
    "code,name,type,normal\n1200,Accounts receivable,asset,debit\n4000,Sales revenue,revenue,credit\n",
  parties:
    "kind,name,email,tax_id,address,currency,terms_days\ncustomer,Acme Ltd,billing@acme.example,GB123456789,1 Main Street,GBP,30\n",
  bank: "date,description,amount_cents,bank_account_id,statement_balance_cents,statement_date\n2026-01-31,Card payment,-1050,<bank account id>,500000,2026-01-31\n",
  payroll_history:
    "employee_number,email,period_start,period_end,pay_date,gross_cents,pretax_cents,federal_tax_cents,state_tax_cents,fica_cents,other_deductions_cents,net_cents\nE-001,ada@example.com,2025-01-01,2025-01-31,2025-01-31,500000,0,50000,0,38250,0,411750\n",
};

const KIND_LABEL: Record<Kind, string> = {
  employees: "People",
  accounts: "Chart of accounts",
  parties: "Customers and vendors",
  bank: "Bank statement lines",
  payroll_history: "Prior payroll history (YTD)",
};

function downloadText(name: string, text: string) {
  const url = URL.createObjectURL(new Blob([text], { type: "text/csv" }));
  const a = document.createElement("a");
  a.href = url;
  a.download = name;
  a.click();
  URL.revokeObjectURL(url);
}

export default function ImportExportPage() {
  const fileRef = useRef<HTMLInputElement>(null);
  const [kind, setKind] = useState<Kind>("employees");
  const [csv, setCSV] = useState("");
  const [fileName, setFileName] = useState("");
  const [result, setResult] = useState<ImportResult | null>(null);
  const [errors, setErrors] = useState<ImportError[]>([]);
  const [asOf, setAsOf] = useState(() => new Date().toISOString().slice(0, 10));
  const [expFrom, setExpFrom] = useState("");
  const [expTo, setExpTo] = useState("");
  const [expSections, setExpSections] = useState<string[]>([]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  async function pickFile(file: File | undefined) {
    setError("");
    setResult(null);
    setErrors([]);
    if (!file) return;
    if (file.size > 1_000_000) {
      setError("That file is over 1 MB. Split it into smaller batches.");
      return;
    }
    const text = await file.text();
    setCSV(text);
    setFileName(file.name);
  }

  async function runImport() {
    setError("");
    setResult(null);
    setErrors([]);
    if (!csv.trim()) {
      setError("Choose a CSV file first.");
      return;
    }
    setBusy(true);
    try {
      const out = (await api.importCSV({ kind, csv })) as ImportResult;
      setResult(out);
      setErrors((out.errors ?? []) as ImportError[]);
      if (out.batch_id && out.error_rows) {
        const more = (await api.importErrors(out.batch_id).catch(() => [])) as ImportError[];
        if (more.length) setErrors(more);
      }
    } catch (e: any) {
      setError(e?.message ?? "Import failed.");
    } finally {
      setBusy(false);
    }
  }

  function exportQuery() {
    const p = new URLSearchParams();
    if (expFrom) p.set("from", expFrom);
    if (expTo) p.set("to", expTo);
    if (expSections.length) p.set("sections", expSections.join(","));
    const q = p.toString();
    return q ? `?${q}` : "";
  }

  async function download(path: string, name: string) {
    setError("");
    try {
      const res = await fetch(`${API_URL}${path}`, { credentials: "include" });
      if (!res.ok) throw new Error(`Download failed (${res.status}).`);
      const blob = await res.blob();
      const url = URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = name;
      a.click();
      URL.revokeObjectURL(url);
    } catch (e: any) {
      setError(e?.message ?? "Download failed.");
    }
  }

  return (
    <div>
      <div className="rec-head">
        <div>
          <span className="eyebrow">Data</span>
          <h1>Import and export</h1>
          <p>
            Load a CSV, see every failed row with its row number, then fix and import again. Exports
            are read-only.
          </p>
        </div>
        <Link className="ghost btn-sm" href="/records">
          Back to records
        </Link>
      </div>

      {error ? <div className="error">{error}</div> : null}

      <div className="card">
        <h3>Steps</h3>
        <ol className="muted">
          <li>Pick the record kind.</li>
          <li>Download the template or use your own CSV with the same headers.</li>
          <li>Upload the file and import. Good rows are saved. Bad rows are listed below.</li>
          <li>Fix only the bad rows and import them as a new file.</li>
        </ol>
      </div>

      <div className="card">
        <label htmlFor="kind">
          <strong>Record kind</strong>
        </label>
        <select
          id="kind"
          className="input"
          value={kind}
          onChange={(e) => {
            setKind(e.target.value as Kind);
            setResult(null);
            setErrors([]);
          }}
        >
          {Object.keys(KIND_LABEL).map((k) => (
            <option key={k} value={k}>
              {KIND_LABEL[k as Kind]}
            </option>
          ))}
        </select>
        <p className="muted">
          Expected headers:
          <code> {TEMPLATES[kind].split("\n")[0]}</code>
        </p>
        <button
          type="button"
          className="ghost btn-sm"
          onClick={() => downloadText(`${kind}-template.csv`, TEMPLATES[kind])}
        >
          Download template
        </button>
      </div>

      <div className="card">
        <h3>Upload CSV</h3>
        <input
          ref={fileRef}
          type="file"
          accept=".csv,text/csv,text/plain"
          onChange={(e) => pickFile(e.target.files?.[0])}
        />
        <p className="muted">
          {fileName
            ? `${fileName}, ${csv.split(/\r?\n/).length - 1} data rows`
            : "No file selected. Limit 1 MB."}
        </p>
        <button type="button" onClick={runImport} disabled={busy || !csv.trim()}>
          {busy ? "Importing…" : "Import rows"}
        </button>
        <p className="muted">Imports need a manager or admin role. The agent cannot import data.</p>
      </div>

      {result ? (
        <div className="card">
          <h3>Import result</h3>
          <p>
            Batch <code>{result.batch_id ?? "—"}</code>.{" "}
            <span className="badge good">{result.ok_rows ?? 0} saved</span>{" "}
            <span className={result.error_rows ? "badge bad" : "badge"}>
              {result.error_rows ?? 0} failed
            </span>{" "}
            of {result.total_rows ?? 0} rows.
          </p>
          {errors.length > 0 ? (
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Row</th>
                    <th>Problem</th>
                  </tr>
                </thead>
                <tbody>
                  {errors.map((e, i) => (
                    <tr key={`${e.row}-${i}`}>
                      <td className="num">{e.row ?? "—"}</td>
                      <td>{e.message ?? "Row failed."}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          ) : (
            <p className="muted">
              {result.error_rows ? "No error detail was returned." : "Every row was saved."}
            </p>
          )}
        </div>
      ) : null}

      <div className="card">
        <h3>Exports</h3>
        <p className="muted">
          Downloads use your current session. Exports need the right permission and may ask for an
          authenticator code.
        </p>
        <p>
          <button
            type="button"
            className="ghost btn-sm"
            onClick={() => download("/v1/exports/employees.csv", "employees.csv")}
          >
            People CSV
          </button>{" "}
          <button
            type="button"
            className="ghost btn-sm"
            onClick={() =>
              download(
                `/v1/exports/trial-balance.csv?as_of=${encodeURIComponent(asOf)}`,
                "trial-balance.csv",
              )
            }
          >
            Trial balance CSV
          </button>{" "}
          <button
            type="button"
            className="ghost btn-sm"
            onClick={() => download(`/v1/tenant/export${exportQuery()}`, "tenant-export.json")}
          >
            Tenant JSON (with filters)
          </button>
        </p>
        <label htmlFor="asof">
          <strong>Trial balance date</strong>
        </label>{" "}
        <input
          id="asof"
          className="input"
          type="date"
          value={asOf}
          onChange={(e) => setAsOf(e.target.value)}
        />
        <div style={{ marginTop: 12 }}>
          <strong>Tenant JSON filters</strong>
          <p className="muted">
            Pick sections to include and an optional date range for the audit log. No sections means
            everything.
          </p>
          <div style={{ display: "flex", gap: 12, flexWrap: "wrap" }}>
            {[
              ["tenant", "Organization"],
              ["members", "Members"],
              ["hr", "People"],
              ["payroll", "Payroll"],
              ["accounting", "Accounting"],
              ["meta", "Custom fields and rules"],
              ["audit_log", "Audit log"],
              ["webhooks", "Webhooks"],
            ].map(([key, label]) => (
              <label key={key} style={{ display: "flex", gap: 4, alignItems: "center" }}>
                <input
                  type="checkbox"
                  checked={expSections.includes(key)}
                  onChange={(e) =>
                    setExpSections(
                      e.target.checked
                        ? [...expSections, key]
                        : expSections.filter((x) => x !== key),
                    )
                  }
                />
                {label}
              </label>
            ))}
          </div>
          <div style={{ display: "flex", gap: 12, marginTop: 8, flexWrap: "wrap" }}>
            <label>
              Audit from{" "}
              <input
                className="input"
                type="date"
                value={expFrom}
                onChange={(e) => setExpFrom(e.target.value)}
              />
            </label>
            <label>
              Audit to{" "}
              <input
                className="input"
                type="date"
                value={expTo}
                onChange={(e) => setExpTo(e.target.value)}
              />
            </label>
          </div>
        </div>
      </div>
    </div>
  );
}
