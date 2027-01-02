"use client";

import { useState } from "react";

type Tab = "waiting" | "agents" | "books";

const tabs: { id: Tab; label: string }[] = [
  { id: "waiting", label: "Waiting for you" },
  { id: "agents", label: "Xeem agents" },
  { id: "books", label: "Books" },
];

export default function HeroDemo() {
  const [tab, setTab] = useState<Tab>("waiting");

  return (
    <div className="s-demo">
      <div className="s-demo-head">
        <div className="s-demo-tabs" role="tablist" aria-label="Product preview">
          {tabs.map((t) => (
            <button
              key={t.id}
              type="button"
              role="tab"
              aria-selected={tab === t.id}
              className={tab === t.id ? "is-on" : ""}
              onClick={() => setTab(t.id)}
            >
              {t.label}
            </button>
          ))}
        </div>
        <span className="s-demo-cap">Illustrative preview</span>
      </div>

      <div className="s-window" data-tab={tab}>
        <div className="s-win-top">
          <span className="s-win-dots" aria-hidden>
            <i />
            <i />
            <i />
          </span>
          <span className="s-win-url">
            app.xeem / {tab === "waiting" ? "Home" : tab === "agents" ? "Chat" : "Books"}
          </span>
          <span className="s-win-avatar" aria-hidden>
            AO
          </span>
        </div>

        <div className="s-win-body">
          <aside className="s-win-side" aria-hidden>
            <div className="s-win-brand">
              <span className="s-win-mark">F</span> Xeem
            </div>
            <div className="s-win-navrow is-on">
              <i className="s-dot" /> Home
            </div>
            <div className="s-win-navrow">
              <i className="s-dot" /> Waiting <b>2</b>
            </div>
            <div className="s-win-navrow">
              <i className="s-dot" /> Chat
            </div>
            <div className="s-win-navrow">
              <i className="s-dot" /> Records
            </div>
            <div className="s-win-navrow">
              <i className="s-dot" /> Access
            </div>
            <div className="s-win-sidefoot">
              <span className="s-win-org">Halcyon Studio</span>
              <span className="s-win-plan">Owner · Growth</span>
            </div>
          </aside>

          {tab === "waiting" && (
            <>
              <div className="s-win-main">
                <div className="s-win-hello">
                  <span className="s-win-kicker">Tuesday, 16 December</span>
                  <b>Good morning, Ada.</b>
                  <p>2 items wait for your call.</p>
                </div>
                <div className="s-win-wait is-primary">
                  <span className="s-win-ic">€</span>
                  <div>
                    <b>Bill · Meridian Print</b>
                    <small>
                      INV-2041 · due 28 Dec · <span className="s-win-money">$4,830.00</span>
                    </small>
                  </div>
                </div>
                <div className="s-win-wait">
                  <span className="s-win-ic">↻</span>
                  <div>
                    <b>Payroll · December</b>
                    <small>18 people · draft ready · 2 flags</small>
                  </div>
                </div>
                <div className="s-win-clear">
                  <span>✓</span> Nothing else needs you today.
                </div>
              </div>
              <div className="s-win-artifact">
                <div className="s-art-head">
                  <div>
                    <span className="s-art-kicker">Bill</span>
                    <b>INV-2041</b>
                  </div>
                  <span className="s-art-status">Draft</span>
                </div>
                <div className="s-art-party">
                  <small>From</small>
                  <b>Meridian Print Ltd</b>
                  <span>14 Kairaba Avenue · Due 28 Dec</span>
                </div>
                <div className="s-art-lines">
                  <div>
                    <span>Brand print run × 2,000</span>
                    <b>$3,400.00</b>
                  </div>
                  <div>
                    <span>Packaging &amp; delivery</span>
                    <b>$800.00</b>
                  </div>
                  <div>
                    <span>Sales tax (15%)</span>
                    <b>$630.00</b>
                  </div>
                </div>
                <div className="s-art-total">
                  <span>Total</span>
                  <b>$4,830.00</b>
                </div>
                <div className="s-art-actions">
                  <span className="s-art-btn is-dark">Approve bill</span>
                  <span className="s-art-btn">Ask Xeem to change</span>
                </div>
                <span className="s-art-foot">Drafted by Xeem · needs your OK</span>
              </div>
            </>
          )}

          {tab === "agents" && (
            <div className="s-win-chat">
              <div className="s-win-chathead">
                <b>December payroll</b>
                <span className="s-art-status">Draft</span>
              </div>
              <div className="s-chat-bubble is-user">
                Prepare December payroll for the team. Check for anything odd before I review it.
              </div>
              <div className="s-chat-bubble is-agent">
                <span className="s-chat-name">Xeem</span>
                <p>
                  I have calculated the December run for 18 people on the December calendar. Two
                  items need a look before you approve:
                </p>
                <div className="s-chat-steps">
                  <div>
                    <i>✓</i> Read active people and pay terms
                  </div>
                  <div>
                    <i>✓</i> Applied the Kenya 2026 pack to each line
                  </div>
                  <div>
                    <i>!</i> One mid-month hire has no tax number
                  </div>
                  <div>
                    <i>!</i> One overtime line is above the usual range
                  </div>
                </div>
                <div className="s-chat-card">
                  <div>
                    <b>Draft pay run · December 2026</b>
                    <span>18 people · gross $86,420.00</span>
                  </div>
                  <span className="s-art-btn is-dark">Review pay run</span>
                </div>
              </div>
              <span className="s-chat-note">Nothing is posted until you approve it.</span>
            </div>
          )}

          {tab === "books" && (
            <div className="s-win-books">
              <div className="s-win-hello">
                <span className="s-win-kicker">Books · December 2026</span>
                <b>Current as of today.</b>
              </div>
              <div className="s-win-stats">
                <div>
                  <small>Cash</small>
                  <b>$248,320</b>
                  <span className="is-up">+4.2%</span>
                </div>
                <div>
                  <small>Revenue</small>
                  <b>$182,400</b>
                  <span className="is-up">+9.8%</span>
                </div>
                <div>
                  <small>Expenses</small>
                  <b>$96,140</b>
                  <span>on plan</span>
                </div>
              </div>
              <div className="s-win-chart">
                <div className="s-win-chart-head">
                  <b>Cash in and out</b>
                  <span>Last 6 months</span>
                </div>
                <svg viewBox="0 0 360 108" role="img" aria-label="Illustrative cash chart">
                  <defs>
                    <linearGradient id="fillA" x1="0" x2="0" y1="0" y2="1">
                      <stop offset="0%" stopColor="#5b5ff0" stopOpacity="0.32" />
                      <stop offset="100%" stopColor="#5b5ff0" stopOpacity="0" />
                    </linearGradient>
                  </defs>
                  <path d="M0 84 60 72 60 108 0 108Z" fill="#dfe3ff" />
                  <path
                    d="M60 72 120 66 180 54 240 58 300 34 360 22 360 100 0 100Z"
                    fill="url(#fillA)"
                  />
                  <path
                    d="M0 84 60 72 120 66 180 54 240 58 300 34 360 22"
                    fill="none"
                    stroke="#4f52e3"
                    strokeWidth="2.4"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                  />
                  <circle cx="300" cy="34" r="4" fill="#fff" stroke="#4f52e3" strokeWidth="2.4" />
                </svg>
              </div>
              <div className="s-win-activity">
                <div>
                  <span className="s-win-act-ic">✓</span>
                  <span>
                    <b>Bill posted</b>
                    <small>Meridian Print · $4,830.00</small>
                  </span>
                </div>
                <div>
                  <span className="s-win-act-ic">↻</span>
                  <span>
                    <b>Journal posted</b>
                    <small>Payroll accrual · $86,420.00</small>
                  </span>
                </div>
              </div>
            </div>
          )}
        </div>
      </div>

      <div className="s-demo-float s-demo-float-a">
        <span className="s-float-ic">✓</span>
        <div>
          <b>Human approved</b>
          <small>Recorded in the audit trail</small>
        </div>
      </div>
      <div className="s-demo-float s-demo-float-b">
        <span className="s-float-ic is-lock">⌁</span>
        <div>
          <b>Agent guardrails on</b>
          <small>Cannot post or pay money</small>
        </div>
      </div>
    </div>
  );
}
