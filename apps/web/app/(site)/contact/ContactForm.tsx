"use client";

import { useState } from "react";

export default function ContactForm({ initialTopic = "general" }: { initialTopic?: string }) {
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [organisation, setOrganisation] = useState("");
  const [topic, setTopic] = useState(initialTopic);
  const [message, setMessage] = useState("");
  const [website, setWebsite] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [done, setDone] = useState(false);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    setBusy(true);
    try {
      const res = await fetch("/v1/contact", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ name, email, organisation, topic, message, website }),
      });
      const body = await res.json().catch(() => ({}));
      if (!res.ok) {
        const msg = typeof body?.error === "string" ? body.error : body?.error?.message;
        setError(msg || "We could not send the message. Please try again.");
        return;
      }
      setDone(true);
    } catch {
      setError("We could not reach the server. Check your connection and try again.");
    } finally {
      setBusy(false);
    }
  }

  if (done) {
    return (
      <div className="s-contact-done" role="status">
        <span className="s-contact-done-ic" aria-hidden>
          <svg
            width="26"
            height="26"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="2.2"
            strokeLinecap="round"
            strokeLinejoin="round"
          >
            <path d="M4 12.5 9.5 18 20 6.5" />
          </svg>
        </span>
        <h2>Message sent.</h2>
        <p>
          Thank you, {name.split(" ")[0] || "there"}. Your message is with the Xeem team. We reply
          on business days to the email address you gave us.
        </p>
        <button
          type="button"
          className="s-btn s-btn-ghost"
          onClick={() => {
            setDone(false);
            setMessage("");
          }}
        >
          Send another message
        </button>
      </div>
    );
  }

  return (
    <form className="s-contact-form" onSubmit={submit} noValidate={false}>
      <div className="s-contact-row">
        <div className="s-field">
          <label htmlFor="c-name">Your name</label>
          <input
            id="c-name"
            value={name}
            onChange={(e) => setName(e.target.value)}
            required
            autoComplete="name"
            placeholder="Ada Okafor"
          />
        </div>
        <div className="s-field">
          <label htmlFor="c-email">Work email</label>
          <input
            id="c-email"
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            required
            autoComplete="email"
            placeholder="ada@your-org.org"
          />
        </div>
      </div>
      <div className="s-contact-row">
        <div className="s-field">
          <label htmlFor="c-org">
            Organisation <span>optional</span>
          </label>
          <input
            id="c-org"
            value={organisation}
            onChange={(e) => setOrganisation(e.target.value)}
            autoComplete="organization"
            placeholder="Halcyon Studio"
          />
        </div>
        <div className="s-field">
          <label htmlFor="c-topic">What is this about?</label>
          <select id="c-topic" value={topic} onChange={(e) => setTopic(e.target.value)}>
            <option value="general">General question</option>
            <option value="sales">Sales &amp; pricing</option>
            <option value="security">Security review</option>
            <option value="support">Support</option>
            <option value="partner">Partnership</option>
          </select>
        </div>
      </div>
      <div className="s-field">
        <label htmlFor="c-message">Your message</label>
        <textarea
          id="c-message"
          value={message}
          onChange={(e) => setMessage(e.target.value)}
          required
          rows={6}
          minLength={10}
          maxLength={5000}
          placeholder="Tell us about your organisation, the countries you run in, and what you need Xeem to do."
        />
        <small className="s-field-hint">
          Do not include passwords, API keys, or full payment details.
        </small>
      </div>
      <div className="s-hp" aria-hidden>
        <label htmlFor="c-website">Website</label>
        <input
          id="c-website"
          tabIndex={-1}
          autoComplete="off"
          value={website}
          onChange={(e) => setWebsite(e.target.value)}
        />
      </div>
      {error && (
        <div className="s-form-error" role="alert">
          {error}
        </div>
      )}
      <div className="s-contact-submit">
        <button type="submit" className="s-btn s-btn-ink s-btn-lg" disabled={busy}>
          {busy ? "Sending…" : "Send message"} {!busy && <span aria-hidden>→</span>}
        </button>
        <p>
          By sending this form you agree to our <a href="/privacy">privacy policy</a>. We use your
          details only to reply to this request.
        </p>
      </div>
    </form>
  );
}
