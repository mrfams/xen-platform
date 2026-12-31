"use client";

import * as React from "react";
import { useState } from "react";
import { registerComponent } from "../registry";
import { z } from "zod";
import * as SelectPrimitive from "@radix-ui/react-select";
import { DayPicker } from "react-day-picker";
import "react-day-picker/style.css";
import { ChevronDown, Check } from "lucide-react";
import { cn } from "../../utils";

export function Select({ options, value, onChange, placeholder = "Select…" }: any) {
  return (
    <SelectPrimitive.Root value={value ?? ""} onValueChange={onChange}>
      <SelectPrimitive.Trigger className="inline-flex items-center justify-between gap-2 rounded-lg border border-line-strong bg-surface px-3 py-2 text-sm w-full">
        <SelectPrimitive.Value placeholder={placeholder} />
        <SelectPrimitive.Icon>
          <ChevronDown className="h-4 w-4 text-muted" />
        </SelectPrimitive.Icon>
      </SelectPrimitive.Trigger>
      <SelectPrimitive.Portal>
        <SelectPrimitive.Content className="z-50 rounded-lg border border-line bg-surface shadow-md p-1">
          <SelectPrimitive.Viewport>
            {(options ?? []).map((o: any) => (
              <SelectPrimitive.Item
                key={o.value}
                value={o.value}
                className="relative flex items-center px-3 py-2 text-sm rounded-md cursor-pointer hover:bg-surface-2 outline-none data-[highlighted]:bg-surface-2"
              >
                <SelectPrimitive.ItemText>{o.label}</SelectPrimitive.ItemText>
                <SelectPrimitive.ItemIndicator className="absolute right-2">
                  <Check className="h-4 w-4" />
                </SelectPrimitive.ItemIndicator>
              </SelectPrimitive.Item>
            ))}
          </SelectPrimitive.Viewport>
        </SelectPrimitive.Content>
      </SelectPrimitive.Portal>
    </SelectPrimitive.Root>
  );
}

export function Checkbox({ label, checked: checkedProp, onChange }: any) {
  const [internal, setInternal] = useState(!!checkedProp);
  const checked = checkedProp !== undefined ? !!checkedProp : internal;
  const toggle = () => {
    const next = !checked;
    setInternal(next);
    onChange?.(next);
  };
  return (
    <label className="flex items-center gap-3 text-sm cursor-pointer select-none" onClick={toggle}>
      <span
        className={cn(
          "w-6 h-6 rounded-sm border-2 flex items-center justify-center transition-colors cursor-pointer",
          checked ? "bg-accent border-accent" : "bg-white border-gray-400 hover:border-gray-500",
        )}
      >
        {checked && (
          <svg
            className="w-4 h-4 text-white"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="3"
            strokeLinecap="round"
            strokeLinejoin="round"
          >
            <polyline points="20 6 9 17 4 12" />
          </svg>
        )}
      </span>
      <span className="text-text">{label}</span>
    </label>
  );
}

export function RadioGroup({ options, value: valueProp, onChange }: any) {
  const [internal, setInternal] = useState(valueProp);
  const value = valueProp !== undefined ? valueProp : internal;
  return (
    <div className="space-y-2">
      {(options ?? []).map((o: any) => {
        const selected = value === o.value;
        return (
          <label
            key={o.value}
            className="flex items-center gap-3 text-sm cursor-pointer select-none"
            onClick={() => {
              setInternal(o.value);
              onChange?.(o.value);
            }}
          >
            <span
              className={cn(
                "w-6 h-6 rounded-full border-2 flex items-center justify-center transition-colors cursor-pointer",
                selected ? "border-accent" : "border-gray-400 hover:border-gray-500",
              )}
            >
              {selected && <span className="w-3 h-3 rounded-full bg-accent" />}
            </span>
            <span className={selected ? "text-accent" : "text-text"}>{o.label}</span>
          </label>
        );
      })}
    </div>
  );
}

export function DatePicker({ value: valueProp, onChange }: any) {
  const [internal, setInternal] = useState(valueProp);
  const value = valueProp !== undefined ? valueProp : internal;
  const [open, setOpen] = useState(false);
  const ref = React.useRef<HTMLDivElement>(null);
  const selected = value ? new Date(value) : undefined;
  React.useEffect(() => {
    if (!open) return;
    const handler = (e: MouseEvent) => {
      if (ref.current && !ref.current.contains(e.target as Node)) setOpen(false);
    };
    document.addEventListener("mousedown", handler);
    return () => document.removeEventListener("mousedown", handler);
  }, [open]);
  return (
    <div className="relative inline-block" ref={ref}>
      <button
        type="button"
        className="rounded-lg border border-line-strong bg-surface px-3 py-2 text-sm"
        onClick={() => setOpen((o) => !o)}
      >
        {selected ? selected.toLocaleDateString() : "Pick a date"}
      </button>
      {open && (
        <div className="absolute z-50 mt-2 rounded-xl border border-line bg-surface p-2 shadow-md">
          <DayPicker
            mode="single"
            selected={selected}
            defaultMonth={selected ?? new Date()}
            onSelect={(d: any) => {
              const v = d?.toISOString?.() ?? d;
              setInternal(v);
              onChange?.(v);
              setOpen(false);
            }}
          />
        </div>
      )}
    </div>
  );
}

export function Form({ fields, onSubmit, onAction, id }: any) {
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
          {f.type === "select" ? (
            <Select
              options={f.options}
              value={vals[f.name]}
              onChange={(v: any) => setVals((x) => ({ ...x, [f.name]: v }))}
            />
          ) : f.type === "checkbox" ? (
            <Checkbox
              label={f.label}
              checked={!!vals[f.name]}
              onChange={(c: any) => setVals((x) => ({ ...x, [f.name]: c }))}
            />
          ) : f.type === "date" ? (
            <DatePicker
              value={vals[f.name]}
              onChange={(v: any) => setVals((x) => ({ ...x, [f.name]: v }))}
            />
          ) : (
            <input
              type={f.type ?? "text"}
              placeholder={f.placeholder}
              value={vals[f.name] ?? ""}
              className="border border-line-strong rounded-lg px-3 py-2 bg-surface focus:outline-none focus:ring-2 focus:ring-accent/30"
              onChange={(e) => setVals((x) => ({ ...x, [f.name]: e.target.value }))}
            />
          )}
        </label>
      ))}
      <button
        type="submit"
        className="px-4 py-2 rounded-lg bg-accent text-white text-sm font-medium hover:opacity-90 transition"
      >
        Submit
      </button>
    </form>
  );
}

const reg = (type: string, comp: any) =>
  registerComponent({
    type,
    title: type,
    description: type,
    propsSchema: z.record(z.string(), z.any()),
    component: comp,
  });
reg("Select", Select);
reg("Checkbox", Checkbox);
reg("RadioGroup", RadioGroup);
reg("DatePicker", DatePicker);
reg("Form", Form);
