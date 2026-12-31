"use client";

// Compact activity feed for the agent's steps. Shows plain labels,
// a working state, and a quiet done mark. No raw JSON.
import { prettyTool } from "./ui";
import { IconCheck } from "./icons";

export type StepTool = { name?: string; live?: boolean; result?: any };

export function Steps({ tools }: { tools: StepTool[] }) {
  if (!tools || tools.length === 0) return null;
  return (
    <div className="steps" role="log" aria-label="Agent activity">
      <div className="steps-head">
        Activity <span className="steps-count">{tools.length}</span>
      </div>
      {tools.map((t, j) => {
        const live = Boolean(t.live) && t.result === undefined;
        return (
          <div key={j} className={`step${live ? " live" : " done"}`}>
            <span className="step-dot">{!live && <IconCheck width={11} height={11} />}</span>
            <span className="step-label">{prettyTool(String(t.name ?? "step"))}</span>
            {live && <span className="step-live">working…</span>}
          </div>
        );
      })}
    </div>
  );
}
