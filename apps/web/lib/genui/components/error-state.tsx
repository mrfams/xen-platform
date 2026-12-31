import * as React from "react";
import { cn } from "../../utils";

export function ErrorState({
  title = "Something went wrong",
  description,
  className,
}: {
  title?: string;
  description?: string;
  className?: string;
}) {
  return (
    <div className={cn("border border-bad/30 bg-bad-bg rounded-lg p-4 text-bad", className)}>
      <div className="font-semibold">{title}</div>
      {description && <div className="text-sm mt-1 opacity-80">{description}</div>}
    </div>
  );
}
