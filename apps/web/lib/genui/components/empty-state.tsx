import * as React from "react";
import { cn } from "../../utils";

export function EmptyState({
  title,
  description,
  className,
}: {
  title: string;
  description?: string;
  className?: string;
}) {
  return (
    <div
      className={cn(
        "border border-dashed border-line-strong rounded-lg p-6 text-center text-muted",
        className,
      )}
    >
      <div className="font-semibold text-text">{title}</div>
      {description && <div className="text-sm mt-1">{description}</div>}
    </div>
  );
}
