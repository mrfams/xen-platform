"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { api, userActionFor } from "../../../lib/api";

// Shown when the signed-in person has no active company. A paused or closed
// company keeps its rows for 30 days; an owner can open it again from here.
export default function RestorePage() {
  const [orgs, setOrgs] = useState<any[]>([]);
  const [busy, setBusy] = useState("");
  const [err, setErr] = useState("");
  const [loaded, setLoaded] = useState(false);

  useEffect(() => {
    api
      .organizations()
      .then((list) => setOrgs(Array.isArray(list) ? list : []))
      .catch((e) => setErr(userActionFor(e)))
      .finally(() => setLoaded(true));
  }, []);

  async function restore(tenantId: string) {
    setBusy(tenantId);
    setErr("");
    try {
      await api.restoreOrganization(tenantId);
      await api.switchOrg(tenantId);
      localStorage.setItem("xeem_tenant", tenantId);
      window.location.assign("/home");
    } catch (e: any) {
      setErr(userActionFor(e));
      setBusy("");
    }
  }

  return (
    <div className="pane-inner" style={{ maxWidth: 640 }}>
      <h1>Your company is paused or closed</h1>
      <p className="muted">
        Xeem still keeps every record. An owner can open the company again for 30 days after it was
        closed. After that, ask support for a full export before the company is removed.
      </p>
      {err && (
        <p role="alert" className="form-error">
          {err}
        </p>
      )}
      {!loaded && (
        <p className="muted" role="status">
          Loading your companies…
        </p>
      )}
      {loaded && orgs.length === 0 && (
        <p className="muted">
          No company is linked to your account. <Link href="/organizations/new">Create one</Link>.
        </p>
      )}
      <div aria-busy={!loaded || busy !== ""}>
        {orgs.map((o) => {
          const state = String(o.status ?? "active");
          const canRestore = o.role === "owner" && state !== "active";
          return (
            <div key={o.tenant_id} className="card" style={{ marginBottom: 12 }}>
              <div className="settings-row">
                <div className="settings-row-text">
                  <b>{o.name}</b>
                  <p>
                    {state === "active"
                      ? "Open."
                      : state === "suspended"
                        ? "Paused by an owner. Nobody can sign in to it."
                        : "Closed. An owner can restore it for 30 days."}
                    {o.deleted_at ? ` Closed on ${String(o.deleted_at).slice(0, 10)}.` : ""}
                  </p>
                </div>
                {state === "active" ? (
                  <button
                    className="primary btn-sm"
                    onClick={() => void restore(o.tenant_id)}
                    disabled={busy !== ""}
                  >
                    Continue
                  </button>
                ) : canRestore ? (
                  <button
                    className="primary btn-sm"
                    onClick={() => void restore(o.tenant_id)}
                    disabled={busy !== ""}
                    aria-label={`Restore ${o.name}`}
                  >
                    {busy === o.tenant_id ? "Restoring…" : "Restore"}
                  </button>
                ) : (
                  <span className="muted">Ask an owner to restore it.</span>
                )}
              </div>
            </div>
          );
        })}
      </div>
      <p className="muted">
        Need help? <Link href="/contact?topic=restore">Contact support</Link>.
      </p>
    </div>
  );
}
