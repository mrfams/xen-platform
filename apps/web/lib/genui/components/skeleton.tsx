import * as React from "react";
import { cn } from "../../utils";

export function Skeleton({
  className,
  onAction: _onAction,
  ...props
}: React.HTMLAttributes<HTMLDivElement> & { onAction?: any }) {
  return <div className={cn("animate-pulse rounded-md bg-surface-2", className)} {...props} />;
}
