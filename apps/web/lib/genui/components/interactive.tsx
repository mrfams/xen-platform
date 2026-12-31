"use client";

import * as React from "react";
import { useState } from "react";
import { cn } from "../../utils";
import { registerComponent } from "../registry";
import { z } from "zod";

export function ChoiceGroup({
  options,
  multiple = false,
  value,
  onChange: _onChange,
  onSubmit,
  onAction,
  id,
}: any) {
  const [sel, setSel] = useState<string[]>(Array.isArray(value) ? value : value ? [value] : []);
  const [other, setOther] = useState("");
  const toggle = (v: string) => {
    setSel((prev) => {
      if (multiple) return prev.includes(v) ? prev.filter((x) => x !== v) : [...prev, v];
      return [v];
    });
  };
  return (
    <div className="space-y-3">
      <div className="space-y-2">
        {options.map((o: any) => {
          const checked = sel.includes(o.value);
          return (
            <label
              key={o.value}
              className={cn(
                "flex items-center gap-4 px-4 py-2.5 rounded-lg border text-sm cursor-pointer transition",
                checked
                  ? "border-accent bg-accent-soft"
                  : "border-line bg-surface hover:bg-surface-2",
              )}
              onClick={() => toggle(o.value)}
            >
              <span
                className={cn(
                  "w-5 h-5 flex items-center justify-center border-2 transition-colors",
                  multiple ? "rounded" : "rounded-full",
                  checked ? "bg-accent border-accent" : "bg-white border-gray-400",
                )}
              >
                {checked &&
                  (multiple ? (
                    <svg
                      className="w-3.5 h-3.5 text-white"
                      viewBox="0 0 24 24"
                      fill="none"
                      stroke="currentColor"
                      strokeWidth="3"
                      strokeLinecap="round"
                      strokeLinejoin="round"
                    >
                      <polyline points="20 6 9 17 4 12" />
                    </svg>
                  ) : (
                    <span className="w-2.5 h-2.5 rounded-full bg-white" />
                  ))}
              </span>
              <span className={cn("leading-none", checked ? "text-accent" : "text-text")}>
                {o.label}
              </span>
            </label>
          );
        })}
      </div>
      <input
        className="border border-line-strong rounded-lg px-3 py-2 text-sm bg-surface w-full focus:outline-none focus:ring-2 focus:ring-accent/30"
        placeholder="Other…"
        value={other}
        onChange={(e) => setOther(e.target.value)}
      />
      <button
        type="button"
        className="px-4 py-2 rounded-lg bg-accent text-white text-sm font-medium hover:opacity-90 transition"
        onClick={() => {
          const v = { values: sel, other };
          onSubmit?.(v);
          onAction?.({ type: "ui_input", componentId: id, value: v });
        }}
      >
        Submit
      </button>
    </div>
  );
}

export function InteractiveForm({ fields, onSubmit, onAction, id }: any) {
  const [vals, setVals] = useState<Record<string, any>>({});
  return (
    <form
      className="space-y-3"
      onSubmit={(e) => {
        e.preventDefault();
        onSubmit?.(vals);
        onAction?.({ type: "ui_input", componentId: id, value: vals });
      }}
    >
      {fields.map((f: any) => (
        <label key={f.name} className="flex flex-col gap-1.5 text-sm">
          <span className="text-muted font-medium">{f.label}</span>
          {f.type === "textarea" ? (
            <textarea
              className="border border-line-strong rounded-lg px-3 py-2 bg-surface focus:outline-none focus:ring-2 focus:ring-accent/30"
              value={vals[f.name] ?? ""}
              onChange={(e) => setVals((v) => ({ ...v, [f.name]: e.target.value }))}
            />
          ) : f.type === "checkbox" ? (
            <input
              type="checkbox"
              className="w-4 h-4"
              checked={!!vals[f.name]}
              onChange={(e) => setVals((v) => ({ ...v, [f.name]: e.target.checked }))}
            />
          ) : (
            <input
              type={f.type ?? "text"}
              placeholder={f.placeholder}
              value={vals[f.name] ?? ""}
              className="border border-line-strong rounded-lg px-3 py-2 bg-surface focus:outline-none focus:ring-2 focus:ring-accent/30"
              onChange={(e) => setVals((v) => ({ ...v, [f.name]: e.target.value }))}
            />
          )}
        </label>
      ))}
      <div className="flex items-center gap-3 pt-1">
        <button
          type="submit"
          className="px-4 py-2 rounded-lg bg-accent text-white text-sm font-medium hover:opacity-90 transition"
        >
          Submit
        </button>
      </div>
    </form>
  );
}

export function MultiStepForm({ steps, onSubmit, onAction, id }: any) {
  const [step, setStep] = useState(0);
  const [vals, setVals] = useState<Record<string, any>>({});
  const cur = steps?.[step];
  return (
    <div className="space-y-3">
      <div className="flex items-center gap-2">
        {(steps ?? []).map((_: any, i: number) => (
          <div
            key={i}
            className={cn("h-1.5 flex-1 rounded-full", i <= step ? "bg-accent" : "bg-surface-2")}
          />
        ))}
      </div>
      <div className="text-xs text-muted">
        Step {step + 1} of {steps?.length ?? 0}: {cur?.label}
      </div>
      <InteractiveForm
        fields={cur?.fields ?? []}
        onSubmit={(v: any) => {
          const next = { ...vals, ...v };
          setVals(next);
          if (step < steps.length - 1) setStep(step + 1);
          else {
            onSubmit?.(next);
            onAction?.({ type: "ui_input", componentId: id, value: next });
          }
        }}
      />
      {step > 0 && (
        <button
          type="button"
          className="text-xs text-muted hover:text-text"
          onClick={() => setStep(step - 1)}
        >
          ← Back
        </button>
      )}
    </div>
  );
}

export function ConditionalField({ condition, field: _field, value, children }: any) {
  if (value !== condition) return null;
  return <div className="space-y-2">{children}</div>;
}

export function ConfirmDialog({
  title,
  description,
  verb = "Confirm",
  onConfirm,
  onCancel,
  open = true,
}: any) {
  if (!open) return null;
  return (
    <div className="fixed inset-0 z-50 grid place-items-center bg-black/40 p-4">
      <div className="bg-surface border border-line rounded-xl p-5 max-w-md w-full shadow-lg">
        <div className="font-semibold text-text">{title}</div>
        {description && <p className="text-sm text-muted mt-1">{description}</p>}
        <div className="flex gap-2 justify-end mt-4">
          <button
            type="button"
            className="px-3 py-1.5 text-sm rounded-lg border border-line bg-surface hover:bg-surface-2"
            onClick={onCancel}
          >
            Cancel
          </button>
          <button
            type="button"
            className="px-3 py-1.5 text-sm rounded-lg bg-accent text-white font-medium hover:opacity-90"
            onClick={onConfirm}
          >
            {verb}
          </button>
        </div>
      </div>
    </div>
  );
}

registerComponent({
  type: "ChoiceGroup",
  title: "Choice group",
  description: "Single/multi select",
  propsSchema: z.object({
    options: z.array(z.object({ value: z.string(), label: z.string() })),
    multiple: z.boolean().optional(),
  }),
  component: ChoiceGroup,
});
registerComponent({
  type: "InteractiveForm",
  title: "Interactive form",
  description: "Form",
  propsSchema: z.object({ fields: z.array(z.any()) }),
  component: InteractiveForm,
});
registerComponent({
  type: "MultiStepForm",
  title: "Multi-step form",
  description: "Wizard form",
  propsSchema: z.object({ steps: z.array(z.any()) }),
  component: MultiStepForm,
});
registerComponent({
  type: "ConditionalField",
  title: "Conditional field",
  description: "Conditional wrapper",
  propsSchema: z.object({ condition: z.any(), field: z.string(), value: z.any() }),
  component: ConditionalField,
});
registerComponent({
  type: "ConfirmDialog",
  title: "Confirm dialog",
  description: "Confirmation",
  propsSchema: z.object({
    title: z.string(),
    description: z.string().optional(),
    verb: z.string().optional(),
    open: z.boolean().optional(),
  }),
  component: ConfirmDialog,
});
