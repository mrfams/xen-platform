"use client";

import { useCallback, useState } from "react";
import { api } from "../../../lib/api";

export default function PacksPage() {
  const [json, setJson] = useState("");
  const [msg, setMsg] = useState("");
  const [err, setErr] = useState("");
  const [key, setKey] = useState("");
  const [version, setVersion] = useState(1);
  const [busy, setBusy] = useState(false);

  const upload = useCallback(async () => {
    setBusy(true);
    setErr("");
    setMsg("");
    try {
      const parsed = JSON.parse(json);
      const r: any = await api.uploadPack(parsed);
      setMsg(`Uploaded ${r?.pack ?? parsed?.key} as draft.`);
      setKey(parsed?.key ?? "");
    } catch (e: any) {
      setErr(e?.message ?? String(e));
    } finally {
      setBusy(false);
    }
  }, [json]);

  const approve = useCallback(async () => {
    if (!key) return;
    setBusy(true);
    setErr("");
    setMsg("");
    try {
      await api.approvePackVersion(key, version);
      setMsg(`Approved ${key} v${version}.`);
    } catch (e: any) {
      setErr(e?.message ?? String(e));
    } finally {
      setBusy(false);
    }
  }, [key, version]);

  const install = useCallback(async () => {
    if (!key) return;
    setBusy(true);
    setErr("");
    setMsg("");
    try {
      await api.installPackByKey(key);
      setMsg(`Installed ${key}.`);
    } catch (e: any) {
      setErr(e?.message ?? String(e));
    } finally {
      setBusy(false);
    }
  }, [key]);

  return (
    <div style={{ padding: 24, maxWidth: 900 }}>
      <h1>Country packs</h1>
      <p>
        Paste a pack JSON. It is validated and tested first; a draft version is created. A human
        must approve before install.
      </p>
      <textarea
        value={json}
        onChange={(e) => setJson(e.target.value)}
        rows={16}
        style={{ width: "100%", fontFamily: "monospace", fontSize: 12 }}
        placeholder='{"key":"...","version":1,...}'
      />
      <div style={{ marginTop: 8, display: "flex", gap: 8 }}>
        <button onClick={upload} disabled={busy || !json.trim()}>
          Upload (draft)
        </button>
        <input
          type="text"
          placeholder="pack key"
          value={key}
          onChange={(e) => setKey(e.target.value)}
        />
        <input
          type="number"
          value={version}
          onChange={(e) => setVersion(Number(e.target.value) || 1)}
          style={{ width: 80 }}
        />
        <button onClick={approve} disabled={busy || !key}>
          Approve version
        </button>
        <button onClick={install} disabled={busy || !key}>
          Install
        </button>
      </div>
      {msg && <p style={{ color: "green" }}>{msg}</p>}
      {err && <p style={{ color: "red" }}>{err}</p>}
    </div>
  );
}
