import * as React from "react";
import { cn } from "../../utils";

export function Card({
  className,
  onAction: _onAction,
  ...props
}: React.HTMLAttributes<HTMLDivElement> & { onAction?: any }) {
  return (
    <div
      className={cn(
        "rounded-lg border border-border bg-card text-card-foreground shadow-sm",
        className,
      )}
      {...props}
    />
  );
}
export function CardHeader({
  className,
  onAction: _onAction,
  ...props
}: React.HTMLAttributes<HTMLDivElement> & { onAction?: any }) {
  return <div className={cn("flex flex-col space-y-1.5 p-4", className)} {...props} />;
}
export function CardTitle({
  className,
  onAction: _onAction,
  ...props
}: React.HTMLAttributes<HTMLHeadingElement> & { onAction?: any }) {
  return (
    <h3
      className={cn("text-base font-semibold leading-none tracking-tight", className)}
      {...props}
    />
  );
}
export function CardDescription({
  className,
  onAction: _onAction,
  ...props
}: React.HTMLAttributes<HTMLParagraphElement> & { onAction?: any }) {
  return <p className={cn("text-sm text-muted-foreground", className)} {...props} />;
}
export function CardContent({
  className,
  onAction: _onAction,
  ...props
}: React.HTMLAttributes<HTMLDivElement> & { onAction?: any }) {
  return <div className={cn("p-4 pt-0", className)} {...props} />;
}
export function CardFooter({
  className,
  onAction: _onAction,
  ...props
}: React.HTMLAttributes<HTMLDivElement> & { onAction?: any }) {
  return <div className={cn("flex items-center p-4 pt-0", className)} {...props} />;
}
