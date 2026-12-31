"use client";

import * as React from "react";
import { registerComponent } from "../registry";
import { z } from "zod";
import * as DialogPrimitive from "@radix-ui/react-dialog";
import * as PopoverPrimitive from "@radix-ui/react-popover";
import * as TooltipPrimitive from "@radix-ui/react-tooltip";

import { cn } from "../../utils";

export function AlertDialog({
  title,
  description,
  confirmLabel = "Confirm",
  cancelLabel = "Cancel",
  onConfirm,
  onCancel,
  open = true,
}: any) {
  if (!open) return null;
  return (
    <DialogPrimitive.Root open>
      <DialogPrimitive.Portal>
        <DialogPrimitive.Overlay className="fixed inset-0 z-50 bg-black/40" />
        <DialogPrimitive.Content className="fixed left-1/2 top-1/2 z-50 w-full max-w-md -translate-x-1/2 -translate-y-1/2 rounded-xl border border-line bg-surface p-5 shadow-lg">
          <DialogPrimitive.Title className="font-semibold text-text">{title}</DialogPrimitive.Title>
          {description && (
            <DialogPrimitive.Description className="text-sm text-muted mt-1">
              {description}
            </DialogPrimitive.Description>
          )}
          <div className="flex gap-2 justify-end mt-4">
            <button
              type="button"
              className="px-3 py-1.5 text-sm rounded-lg border border-line bg-surface hover:bg-surface-2"
              onClick={onCancel}
            >
              {cancelLabel}
            </button>
            <button
              type="button"
              className="px-3 py-1.5 text-sm rounded-lg bg-accent text-white font-medium hover:opacity-90"
              onClick={onConfirm}
            >
              {confirmLabel}
            </button>
          </div>
        </DialogPrimitive.Content>
      </DialogPrimitive.Portal>
    </DialogPrimitive.Root>
  );
}

export function Popover({ trigger, content }: any) {
  return (
    <PopoverPrimitive.Root>
      <PopoverPrimitive.Trigger asChild>
        {React.isValidElement(trigger) ? (
          trigger
        ) : (
          <button className="px-3 py-1.5 text-sm rounded-lg border border-line bg-surface">
            Open
          </button>
        )}
      </PopoverPrimitive.Trigger>
      <PopoverPrimitive.Portal>
        <PopoverPrimitive.Content
          className="z-50 rounded-lg border border-line bg-surface p-3 shadow-md text-sm"
          sideOffset={4}
        >
          {content}
        </PopoverPrimitive.Content>
      </PopoverPrimitive.Portal>
    </PopoverPrimitive.Root>
  );
}

export function Tooltip({ text, children }: any) {
  return (
    <TooltipPrimitive.Provider>
      <TooltipPrimitive.Root>
        <TooltipPrimitive.Trigger asChild>
          <span className="underline cursor-help">{children ?? "hover"}</span>
        </TooltipPrimitive.Trigger>
        <TooltipPrimitive.Portal>
          <TooltipPrimitive.Content
            className="z-50 rounded-md bg-text text-surface px-2 py-1 text-xs"
            sideOffset={4}
          >
            {text}
            <TooltipPrimitive.Arrow className="fill-text" />
          </TooltipPrimitive.Content>
        </TooltipPrimitive.Portal>
      </TooltipPrimitive.Root>
    </TooltipPrimitive.Provider>
  );
}

export function Toast({ message, type = "info" }: any) {
  const color =
    type === "success"
      ? "bg-good-bg text-good border-good/30"
      : type === "error"
        ? "bg-bad-bg text-bad border-bad/30"
        : "bg-surface border-line text-text";
  return (
    <div
      className={cn("rounded-lg border px-4 py-3 text-sm shadow-md flex items-center gap-3", color)}
    >
      <span className="flex-1">{message}</span>
    </div>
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
reg("AlertDialog", AlertDialog);
reg("Popover", Popover);
reg("Tooltip", Tooltip);
reg("Toast", Toast);
