import * as React from "react";
import { cn } from "../../utils";

const variants: Record<string, string> = {
  success: "bg-good-bg text-good border-good/30",
  warning: "bg-warn-bg text-warn border-warn/30",
  danger: "bg-bad-bg text-bad border-bad/30",
  info: "bg-accent-soft text-accent border-accent/30",
  neutral: "bg-surface-2 text-muted border-line",
};

export function StatusBadge({
  status = "neutral",
  children,
  className,
}: {
  status?: keyof typeof variants;
  children: React.ReactNode;
  className?: string;
}) {
  return (
    <span
      className={cn(
        "inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-xs font-medium whitespace-nowrap self-start",
        variants[status] ?? variants.neutral,
        className,
      )}
    >
      {children}
    </span>
  );
}
