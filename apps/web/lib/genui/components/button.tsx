"use client";
import * as React from "react";
import { cn } from "../../utils";
import { registerComponent } from "../registry";
import { z } from "zod";

export interface ButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: "primary" | "ghost" | "danger" | "quiet";
  size?: "sm" | "md";
}

export function Button({
  className,
  variant = "primary",
  size = "md",
  onAction: _onAction,
  ...props
}: ButtonProps & { onAction?: any }) {
  const v = {
    primary: "bg-accent text-white hover:bg-accent-hover",
    ghost: "bg-surface text-text border border-line-strong hover:bg-surface-2",
    danger: "bg-bad text-white hover:opacity-90",
    quiet: "bg-transparent text-muted hover:bg-surface-2 hover:text-text",
  }[variant];
  const s = size === "sm" ? "px-3 py-1.5 text-xs" : "px-4 py-2 text-sm";
  return (
    <button
      className={cn(
        "rounded-md font-medium transition-colors disabled:opacity-50 self-start",
        v,
        s,
        className,
      )}
      {...props}
    />
  );
}

registerComponent({
  type: "Button",
  title: "Button",
  description: "Action button",
  propsSchema: z.object({ label: z.string().optional(), variant: z.string().optional() }),
  component: ({ label, onAction: _onAction, children, ...rest }: any) => (
    <Button {...rest}>{label ?? children}</Button>
  ),
});
