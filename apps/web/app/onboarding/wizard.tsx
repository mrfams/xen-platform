"use client";

import { useEffect, useMemo, useRef, useState } from "react";
import Link from "next/link";
import { agentApi } from "../../lib/api";
import { IconCheck, IconSend } from "../../lib/icons";

// The start is a conversation, not a form. Flow writes one short question,
// a small card under it holds the choices, and every card has a free-text
// line so the options never trap you. Answers fold into one quiet line and
// Flow asks the next thing. Only the parts the user asked for get asked.

// Country and currency lists come from the browser itself, so no country
// is missing and nobody types a code by hand.
const COUNTRY_CURRENCY: Record<string, string> = {
  US: "USD",
  GB: "GBP",
  KE: "KES",
  GM: "GMD",
  NG: "NGN",
  GH: "GHS",
  ZA: "ZAR",
  TZ: "TZS",
  UG: "UGX",
  RW: "RWF",
  ET: "ETB",
  EG: "EGP",
  DE: "EUR",
  FR: "EUR",
  IE: "EUR",
  NL: "EUR",
  ES: "EUR",
  IT: "EUR",
  SE: "SEK",
  CH: "CHF",
  CA: "CAD",
  AU: "AUD",
  IN: "INR",
  AE: "AED",
  SG: "SGD",
  JP: "JPY",
  BR: "BRL",
  MX: "MXN",
};

type NamedCode = { code: string; name: string };
type Opt = { v: string; label: string; note?: string };
type Q =
  | { id: string; ask: string; kind: "multi" | "pick"; opts: Opt[]; other: string }
  | { id: string; ask: string; kind: "text"; field: string; hint: string }
  | { id: string; ask: string; kind: "place" }
  | { id: string; ask: string; kind: "summary" };

function allCountries(): NamedCode[] {
  try {
    const region = new Intl.DisplayNames(["en"], { type: "region" });
    const list: NamedCode[] = [];
    for (let a = 65; a <= 90; a++) {
      for (let b = 65; b <= 90; b++) {
        const code = String.fromCharCode(a, b);
        const name = region.of(code);
        if (name && name !== code) list.push({ code, name });
      }
    }
    if (list.length > 100) return list.sort((x, y) => x.name.localeCompare(y.name));
  } catch {
    /* fall through */
  }
  return Object.keys(COUNTRY_CURRENCY).map((code) => ({ code, name: code }));
}

function allCurrencies(): NamedCode[] {
  try {
    const cur = new Intl.DisplayNames(["en"], { type: "currency" });
    const codes: string[] = (Intl as any).supportedValuesOf?.("currency") ?? [];
    const list = codes.map((code) => ({ code, name: cur.of(code) ?? code }));
    if (list.length > 100) return list.sort((a, b) => a.code.localeCompare(b.code));
  } catch {
    /* fall through */
  }
  return [...new Set(Object.values(COUNTRY_CURRENCY))].map((code) => ({ code, name: code }));
}

const WHO: Opt[] = [
  { v: "myself", label: "Myself" },
  { v: "team", label: "My team" },
  { v: "team_contractors", label: "My team and contractors" },
  { v: "contractors", label: "Contractors only", note: "Paid by invoice, not by a pay run" },
];
const FREQ: Opt[] = [
  { v: "monthly", label: "Once a month" },
  { v: "semimonthly", label: "Twice a month" },
  { v: "biweekly", label: "Every two weeks" },
  { v: "weekly", label: "Every week" },
];
const BOOKS: Opt[] = [
  { v: "yes", label: "Yes, this is a new start" },
  { v: "no", label: "No, we traded before" },
  { v: "unsure", label: "Not sure yet" },
];
const NEEDS: Opt[] = [
  { v: "payroll", label: "Payroll", note: "Pay people, payslips, tax" },
  { v: "hr", label: "HR", note: "People, terms, leave" },
  { v: "accounting", label: "Accounting", note: "Books, invoices, reports" },
];

function plainError(e: any): string {
  if (e?.status === 401) return "Please sign in again.";
  if (e?.status === 403) return "You do not have access to do that.";
  return "Something went wrong. Try again.";
}

function needsList(a: Record<string, string>): string[] {
  return String(a.needs ?? "")
    .split(",")
    .map((x) => x.trim())
    .filter(Boolean);
}

function questions(a: Record<string, string>): Q[] {
  const has = needsList(a);
  const askedNothing = has.length === 0;
  const pay = askedNothing || has.includes("payroll") || has.includes("hr");
  const books = askedNothing || has.includes("accounting");
  const qs: Q[] = [];
  qs.push({
    id: "needs",
    ask: "What do you need Flow for?",
    kind: "multi",
    opts: NEEDS,
    other: "Something else",
  });
  qs.push({
    id: "legal_name",
    ask: "What is your company called?",
    kind: "text",
    field: "legal_name",
    hint: "Example: Lake View Tours Ltd",
  });
  qs.push({ id: "place", ask: "Where is your company, and in which money?", kind: "place" });
  if (pay) {
    qs.push({ id: "who", ask: "Who will I pay?", kind: "pick", opts: WHO, other: "Someone else" });
    if (a.who !== "contractors")
      qs.push({
        id: "pay_frequency",
        ask: "How often do you pay?",
        kind: "pick",
        opts: FREQ,
        other: "Another rhythm",
      });
  }
  if (books)
    qs.push({
      id: "books_fresh",
      ask: "Have your books already started?",
      kind: "pick",
      opts: BOOKS,
      other: "Something else",
    });
  qs.push({ id: "summary", ask: "", kind: "summary" });
  return qs;
}

function isAnswered(q: Q, a: Record<string, string>, done: boolean): boolean {
  switch (q.id) {
    case "needs":
      return Boolean(a.needs || a.needs_note);
    case "legal_name":
      return Boolean(a.legal_name);
    case "place":
      return Boolean(a.country);
    case "who":
      return Boolean(a.who || a.who_note);
    case "pay_frequency":
      return Boolean(a.pay_frequency || a.pay_note);
    case "books_fresh":
      return Boolean(a.books_fresh);
    case "summary":
      return done;
    default:
      return false;
  }
}

function labelOf(opts: Opt[], v: string): string {
  return opts.find((o) => o.v === v)?.label ?? v;
}

function answerLine(q: Q, a: Record<string, string>): string {
  switch (q.id) {
    case "needs": {
      const picked = needsList(a).map((v) => labelOf(NEEDS, v));
      if (picked.length) return picked.join(", ");
      return a.needs_note ?? "";
    }
    case "legal_name":
      return a.legal_name ?? "";
    case "place":
      return [a.country_name || a.country, a.currency].filter(Boolean).join(" · ");
    case "who":
      return a.who ? labelOf(WHO, a.who) : (a.who_note ?? "");
    case "pay_frequency":
      return a.pay_frequency ? labelOf(FREQ, a.pay_frequency) : (a.pay_note ?? "");
    case "books_fresh":
      return a.books_fresh ? labelOf(BOOKS, a.books_fresh) : "";
    default:
      return "";
  }
}

// Old links that came from saved onboarding data. Keep them useful.
function safeHref(href: unknown): string {
  const h = String(href ?? "/onboarding");
  if (h === "/flex" || h.startsWith("/flex?")) return "/settings";
  if (h === "/accounting" || h.startsWith("/accounting?")) return "/records";
  if (h === "/employees" || h.startsWith("/employees?")) return "/access";
  if (h === "/dashboard" || h.startsWith("/dashboard?")) return "/home";
  if (h.includes("start=1")) return "/onboarding";
  return h;
}

export default function StartWizard({ onAsk }: { onAsk: (text: string) => void }) {
  const [data, setData] = useState<any>(null);
  const [loaded, setLoaded] = useState(false);
  const [answers, setAnswers] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [typed, setTyped] = useState("");
  const [picked, setPicked] = useState<string[]>([]);
  const [search, setSearch] = useState("");
  const [moneyMode, setMoneyMode] = useState(false);
  const [reask, setReask] = useState<string>("");
  const [loadError, setLoadError] = useState("");
  const endRef = useRef<HTMLDivElement>(null);
  const countries = useMemo(allCountries, []);
  const currencies = useMemo(allCurrencies, []);

  function reload() {
    setLoadError("");
    (async () => {
      try {
        let onb = await agentApi.onboarding();
        let a = onb?.answers ?? {};
        // A new organization sends its name, country, and money in the URL.
        // Fill only the answers that are still empty, so a return visit keeps
        // what the user already chose.
        if (onb?.status !== "done_for_now") {
          const params = new URLSearchParams(window.location.search);
          const seed: Record<string, string> = {};
          const name = (params.get("name") ?? "").trim();
          const country = (params.get("country") ?? "").trim().toUpperCase();
          const currency = (params.get("currency") ?? "").trim().toUpperCase();
          if (name && !a.legal_name) seed.legal_name = name;
          if (country && !a.country) {
            seed.country = country;
            const found = allCountries().find((c) => c.code === country);
            if (found) seed.country_name = found.name;
            if (!a.currency) {
              const cur = currency || COUNTRY_CURRENCY[country];
              if (cur) seed.currency = cur;
            }
          } else if (currency && !a.currency) {
            seed.currency = currency;
          }
          if (Object.keys(seed).length > 0) {
            onb = await agentApi.onboardingAnswers(seed);
            a = onb?.answers ?? {};
          }
        }
        setData(onb);
        setAnswers(a);
        setPicked(needsList(a));
      } catch {
        setLoadError("Could not load your setup. Try again.");
      }
      setLoaded(true);
    })();
  }

  useEffect(() => {
    reload();
  }, []);

  const done = data?.status === "done_for_now";

  const qs = questions(answers);
  const firstOpen = qs.findIndex((q) => !isAnswered(q, answers, done));
  const forceIdx = qs.findIndex((q) => q.id === reask);
  const nowIdx = forceIdx >= 0 ? forceIdx : firstOpen;

  useEffect(() => {
    if (done) return;
    endRef.current?.scrollIntoView({ block: "nearest", behavior: "smooth" });
  }, [nowIdx, busy, done]);

  if (!loaded) return <p className="muted onboarding-loading">Loading your setup…</p>;
  if (loadError)
    return (
      <div className="error" role="alert">
        {loadError}{" "}
        <button type="button" className="quiet btn-sm" onClick={reload}>
          Try again
        </button>
      </div>
    );

  const steps: any[] = Array.isArray(data?.steps) ? data.steps : [];
  const later: any[] = Array.isArray(data?.later) ? data.later : [];
  const pending = steps.filter((s) => s.state === "pending");
  const addSteps = pending.filter((s) => !/^No /.test(String(s.title)));
  const offSteps = pending.filter((s) => /^No /.test(String(s.title)));
  const addedCount = steps.filter(
    (s) => s.state === "done" && !/^No /.test(String(s.title)),
  ).length;

  async function save(patch: Record<string, string>) {
    setError("");
    setBusy(true);
    try {
      const onb = await agentApi.onboardingAnswers(patch);
      setData(onb);
      setAnswers(onb?.answers ?? {});
      setTyped("");
      setSearch("");
      setReask("");
      window.dispatchEvent(new CustomEvent("flow-onboarding-changed"));
    } catch (e: any) {
      setError(plainError(e));
    } finally {
      setBusy(false);
    }
  }

  async function build() {
    setError("");
    setBusy(true);
    try {
      for (const s of pending) {
        const out = await agentApi.onboardingStep(s.id, "approve");
        if (out?.onboarding) setData(out.onboarding);
        if (out?.ok === false) {
          setError(out?.message || "One part could not be added. Nothing changed for that part.");
          return;
        }
      }
      const saved = await agentApi.onboardingFinish();
      setData(saved);
      window.dispatchEvent(new CustomEvent("flow-onboarding-changed"));
    } catch (e: any) {
      setError(plainError(e));
    } finally {
      setBusy(false);
    }
  }

  async function laterDone(id: string) {
    setBusy(true);
    try {
      setData(await agentApi.onboardingLaterDone(id));
    } catch (e: any) {
      setError(plainError(e));
    } finally {
      setBusy(false);
    }
  }

  function askAbout(question: string) {
    onAsk(question);
  }

  function toggleNeed(v: string) {
    setPicked((prev) => (prev.includes(v) ? prev.filter((x) => x !== v) : [...prev, v]));
  }

  function otherFor(q: Q) {
    if (busy) return;
    const t = typed.trim();
    if (q.id === "needs") {
      if (!t && picked.length === 0) return;
      return void save({ needs: picked.join(","), ...(t ? { needs_note: t } : {}) });
    }
    if (!t) return;
    if (q.id === "who") return void save({ who_note: t });
    if (q.id === "pay_frequency") return void save({ pay_note: t });
    if (q.id === "books_fresh")
      return void save({
        books_fresh: /fresh|new|first|start|never|not yet/i.test(t) ? "yes" : "no",
      });
  }

  function onTypedKey(e: React.KeyboardEvent<HTMLInputElement>, q: Q) {
    if (e.key !== "Enter") return;
    e.preventDefault();
    otherFor(q);
  }

  const flowSay = done
    ? "Your start is saved. I can keep going whenever you like."
    : "Hello. I will set up Flow with you. A few short questions. You can skip any of them.";

  return (
    <div className="co-wrap">
      <div className="co-turn">
        <div className="co-head">
          <span className="co-ava" aria-hidden>
            F
          </span>
          <span>Flow</span>
        </div>
        <p className="co-text">{flowSay}</p>
      </div>

      {error && <div className="error">{error}</div>}

      {qs.map((q, i) => {
        if (i > nowIdx && nowIdx >= 0) return null;
        if (q.id === "summary" && !done && nowIdx !== i) return null;
        const force = forceIdx >= 0 && i === forceIdx;
        const answered = isAnswered(q, answers, done) && !force;
        const active = !answered && i === nowIdx;

        if (answered && q.id !== "summary") {
          return (
            <div key={q.id} className="co-turn co-done">
              <p className="co-asked">{q.ask}</p>
              <button
                type="button"
                className="co-answer"
                title="Change this answer"
                onClick={() => {
                  setReask(q.id);
                  setTyped("");
                }}
              >
                <IconCheck width={13} height={13} /> {answerLine(q, answers)}
              </button>
            </div>
          );
        }

        if (q.kind === "summary") {
          if (!done && nowIdx !== i) return null;
          return (
            <div key={q.id} className="co-turn">
              {done ? (
                <>
                  <p className="co-text">
                    {addedCount
                      ? `Done. I added ${addedCount} ${addedCount === 1 ? "part" : "parts"} to your company.`
                      : "Your answers are saved. No part was added yet."}
                    {offSteps.length > 0 ? " I left the parts you did not ask for alone." : ""}
                    {later.length
                      ? ` ${later.length} ${later.length === 1 ? "item waits" : "items wait"} on your Later list.`
                      : ""}
                  </p>
                  {later.length > 0 && (
                    <div className="co-card">
                      {later.map((item: any) => (
                        <div key={item.id} className="co-later">
                          <div style={{ flex: 1, minWidth: 0 }}>
                            <b>{item.title}</b>
                            <div className="co-note">
                              {String(item.detail ?? "").replace(
                                "I can walk you through this in chat when you are ready.",
                                "Add them on Access or ask Flow in chat when you are ready.",
                              )}
                            </div>
                          </div>
                          <div className="row">
                            <Link href={safeHref(item.href)} className="ghost btn-sm">
                              Open
                            </Link>
                            <button
                              type="button"
                              className="ghost btn-sm"
                              disabled={busy}
                              onClick={() => void laterDone(item.id)}
                            >
                              Done
                            </button>
                          </div>
                        </div>
                      ))}
                    </div>
                  )}
                  <div className="row" style={{ marginTop: 10 }}>
                    <button
                      type="button"
                      className="quiet"
                      onClick={() => {
                        setReask("needs");
                        setTyped("");
                      }}
                    >
                      Change an answer
                    </button>
                    <span style={{ flex: 1 }} />
                    <Link href="/home" className="quiet">
                      Go to Home
                    </Link>
                    <button
                      type="button"
                      className="primary"
                      onClick={() => onAsk("My company is set up. What should I do next?")}
                    >
                      Ask me to continue
                    </button>
                  </div>
                </>
              ) : (
                <>
                  <p className="co-text">
                    Here is what I will add. Nothing is written until you say so.
                  </p>
                  <div className="co-card">
                    {addSteps.length === 0 && (
                      <div className="co-later">
                        <span className="co-note">Nothing to add here.</span>
                      </div>
                    )}
                    {addSteps.map((s: any) => (
                      <div key={s.id} className="co-row">
                        <div style={{ flex: 1, minWidth: 0 }}>
                          <b>{s.title}</b>
                          <div className="co-note">{s.detail}</div>
                        </div>
                      </div>
                    ))}
                    {offSteps.map((s: any) => (
                      <div key={s.id} className="co-row co-row-later">
                        <div style={{ flex: 1, minWidth: 0 }}>
                          <span className="co-note">
                            Not now · {s.title.replace(/^No /, "").replace(/ needed$/, "")} — say
                            the word in chat and I will add it.
                          </span>
                        </div>
                      </div>
                    ))}
                    {later.map((l: any) => (
                      <div key={l.id} className="co-row co-row-later">
                        <div style={{ flex: 1, minWidth: 0 }}>
                          <span className="co-note">Later · {l.title}</span>
                        </div>
                      </div>
                    ))}
                  </div>
                  <div className="row" style={{ marginTop: 10 }}>
                    <button
                      type="button"
                      className="quiet"
                      onClick={() => {
                        setReask("needs");
                        setTyped("");
                      }}
                    >
                      Change an answer
                    </button>
                    <span style={{ flex: 1 }} />
                    <button
                      type="button"
                      className="primary"
                      disabled={busy}
                      onClick={() => void build()}
                    >
                      {busy ? "Building…" : "Add these"}
                    </button>
                  </div>
                </>
              )}
            </div>
          );
        }

        if (!active) return null;

        return (
          <div key={q.id} className="co-turn">
            <p className="co-text">{q.ask}</p>

            {q.kind === "multi" && (
              <div className="co-card">
                {q.opts.map((o) => {
                  const on = picked.includes(o.v);
                  return (
                    <button
                      key={o.v}
                      type="button"
                      className={`co-opt${on ? " on" : ""}`}
                      aria-pressed={on}
                      onClick={() => toggleNeed(o.v)}
                    >
                      <span className="co-box" aria-hidden>
                        {on ? <IconCheck width={12} height={12} /> : null}
                      </span>
                      <span style={{ flex: 1, minWidth: 0 }}>
                        <b>{o.label}</b>
                        {o.note && <span className="co-note">{o.note}</span>}
                      </span>
                    </button>
                  );
                })}
                <form
                  className="co-typed"
                  onSubmit={(e) => {
                    e.preventDefault();
                    otherFor(q);
                  }}
                >
                  <input
                    value={typed}
                    onChange={(e) => setTyped(e.target.value)}
                    onKeyDown={(e) => onTypedKey(e, q)}
                    placeholder="Something else — type it"
                    aria-label="Something else"
                  />
                  <button
                    type="submit"
                    className="co-send"
                    disabled={busy || (!typed.trim() && picked.length === 0)}
                    aria-label="Send"
                  >
                    {typed.trim() ? <IconSend width={15} height={15} /> : "Continue"}
                  </button>
                </form>
              </div>
            )}

            {q.kind === "pick" && (
              <div className="co-card">
                {q.opts.map((o) => (
                  <button
                    key={o.v}
                    type="button"
                    className="co-opt"
                    onClick={() => void save({ [q.id]: o.v } as any)}
                  >
                    <span style={{ flex: 1, minWidth: 0 }}>
                      <b>{o.label}</b>
                      {o.note && <span className="co-note">{o.note}</span>}
                    </span>
                  </button>
                ))}
                <form
                  className="co-typed"
                  onSubmit={(e) => {
                    e.preventDefault();
                    otherFor(q);
                  }}
                >
                  <input
                    value={typed}
                    onChange={(e) => setTyped(e.target.value)}
                    onKeyDown={(e) => onTypedKey(e, q)}
                    placeholder={q.other.replace(" — type it", "")}
                    aria-label={q.other}
                  />
                  <button
                    type="submit"
                    className="co-send"
                    disabled={busy || !typed.trim()}
                    aria-label="Send"
                  >
                    <IconSend width={15} height={15} />
                  </button>
                </form>
              </div>
            )}

            {q.kind === "text" && (
              <form
                className="co-card co-typed co-typed-first"
                onSubmit={(e) => {
                  e.preventDefault();
                  const t = typed.trim();
                  if (t) void save({ [q.field]: t });
                }}
              >
                <input
                  autoFocus
                  value={typed}
                  onChange={(e) => setTyped(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key !== "Enter") return;
                    e.preventDefault();
                    const t = typed.trim();
                    if (t) void save({ [q.field]: t });
                  }}
                  placeholder={q.hint}
                  aria-label={q.ask}
                />
                <button
                  type="submit"
                  className="co-send"
                  disabled={busy || !typed.trim()}
                  aria-label="Send"
                >
                  <IconSend width={15} height={15} />
                </button>
              </form>
            )}

            {q.kind === "place" && (
              <div className="co-card">
                {!moneyMode ? (
                  <>
                    <div className="co-typed co-typed-first">
                      <input
                        autoFocus
                        value={search}
                        onChange={(e) => setSearch(e.target.value)}
                        placeholder="Search your country"
                        aria-label="Search your country"
                      />
                    </div>
                    <div className="co-list">
                      {countries
                        .filter(
                          (c) =>
                            !search.trim() ||
                            c.name.toLowerCase().includes(search.trim().toLowerCase()),
                        )
                        .slice(0, search.trim() ? 8 : 6)
                        .map((c) => (
                          <button
                            key={c.code}
                            type="button"
                            className="co-opt co-opt-tight"
                            onClick={() =>
                              void save({
                                country: c.code,
                                country_name: c.name,
                                currency:
                                  answers.currency && answers.country
                                    ? answers.currency
                                    : (COUNTRY_CURRENCY[c.code] ?? answers.currency ?? "USD"),
                              })
                            }
                          >
                            <span style={{ flex: 1 }}>{c.name}</span>
                            {COUNTRY_CURRENCY[c.code] && (
                              <span className="co-note">{COUNTRY_CURRENCY[c.code]}</span>
                            )}
                          </button>
                        ))}
                      {countries.filter(
                        (c) =>
                          !search.trim() ||
                          c.name.toLowerCase().includes(search.trim().toLowerCase()),
                      ).length === 0 && (
                        <div className="co-later">
                          <span className="co-note">No country matches. Try fewer letters.</span>
                        </div>
                      )}
                    </div>
                  </>
                ) : (
                  <>
                    <div className="co-typed co-typed-first">
                      <input
                        autoFocus
                        value={search}
                        onChange={(e) => setSearch(e.target.value)}
                        placeholder="Search a currency, like KES"
                        aria-label="Search a currency"
                      />
                    </div>
                    <div className="co-list">
                      {currencies
                        .filter(
                          (c) =>
                            !search.trim() ||
                            c.code.toLowerCase().includes(search.trim().toLowerCase()) ||
                            c.name.toLowerCase().includes(search.trim().toLowerCase()),
                        )
                        .slice(0, 8)
                        .map((c) => (
                          <button
                            key={c.code}
                            type="button"
                            className="co-opt co-opt-tight"
                            onClick={() => {
                              setMoneyMode(false);
                              void save({
                                country: answers.country,
                                country_name: answers.country_name,
                                currency: c.code,
                              });
                            }}
                          >
                            <span style={{ flex: 1 }}>
                              {c.code} — {c.name}
                            </span>
                          </button>
                        ))}
                    </div>
                  </>
                )}
                <div className="co-typed co-money">
                  <span className="co-note" style={{ flex: 1 }}>
                    {answers.currency
                      ? `Money in ${answers.currency}`
                      : "Pick a country and I set the money for you"}
                  </span>
                  {answers.currency && (
                    <button
                      type="button"
                      className="quiet btn-sm"
                      onClick={() => {
                        setMoneyMode((m) => !m);
                        setSearch("");
                      }}
                    >
                      {moneyMode ? "Back to country" : "Change money"}
                    </button>
                  )}
                </div>
              </div>
            )}

            {q.id === "needs" && (
              <p className="co-note" style={{ marginTop: 8 }}>
                I only ask about the parts you pick.
              </p>
            )}
            {q.id === "books_fresh" && (
              <button
                type="button"
                className="quiet"
                style={{ marginTop: 8 }}
                onClick={() =>
                  askAbout(
                    "What does it mean for books to have already started, and what will you need from me?",
                  )
                }
              >
                Ask me to explain
              </button>
            )}
            {q.id === "who" && (
              <button
                type="button"
                className="quiet"
                style={{ marginTop: 8 }}
                onClick={() =>
                  askAbout(
                    "What changes if I pay only contractors, and how do contractors get paid?",
                  )
                }
              >
                Ask me to explain
              </button>
            )}
          </div>
        );
      })}
      <div ref={endRef} />
    </div>
  );
}
