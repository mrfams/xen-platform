"use client";

import * as React from "react";
import { validateUiPayload } from "../schema";
import { getComponent } from "../registry";
import type { UiNode, UiLayout, UiEnvelope } from "../schema";

class RenderErrorBoundary extends React.Component<
  { children: React.ReactNode; fallback: React.ReactNode },
  { hasError: boolean }
> {
  constructor(props: any) {
    super(props);
    this.state = { hasError: false };
  }
  static getDerivedStateFromError() {
    return { hasError: true };
  }
  componentDidCatch(err: any) {
    console.error("[genui] render error", err);
  }
  render() {
    return this.state.hasError ? this.props.fallback : this.props.children;
  }
}

function renderNode(node: UiNode, idx: number, onAction?: (a: any) => void): React.ReactNode {
  const desc = getComponent(node.type);
  if (!desc) {
    if (node.layout)
      return (
        <React.Fragment key={idx}>
          {renderLayout(node.layout, node.children ?? [], onAction)}
        </React.Fragment>
      );
    return (
      <div key={idx} className="text-sm text-muted">
        Unknown component: {node.type}
      </div>
    );
  }
  const Comp = desc.component;
  const inner = node.layout
    ? renderLayout(node.layout, node.children ?? [], onAction)
    : (node.children?.map((c, i) => renderNode(c, i, onAction)) ?? null);
  return (
    <RenderErrorBoundary
      key={node.id ?? idx}
      fallback={<div className="text-sm text-muted">Component failed to render.</div>}
    >
      <Comp
        {...(node.props ?? {})}
        data={node.data !== undefined ? node.data : (node.props as any)?.data}
        actions={node.actions}
        interaction={node.interaction}
        onAction={onAction}
      >
        {inner}
        {Array.isArray(node.actions) && node.actions.length > 0 && (
          <div className="flex gap-2 flex-wrap mt-2">
            {node.actions.map((a: any) => (
              <button
                key={a.id}
                className="px-3 py-1.5 text-sm rounded-md border border-line hover:bg-surface-2"
                onClick={() => onAction?.(a)}
              >
                {a.label ?? a.verb}
              </button>
            ))}
          </div>
        )}
      </Comp>
    </RenderErrorBoundary>
  );
}

function renderLayout(
  layout: UiLayout | undefined,
  children: UiNode[],
  onAction?: (a: any) => void,
): React.ReactNode {
  if (!layout) return null;
  switch (layout.kind) {
    case "vertical":
      return (
        <div className="flex flex-col gap-3">
          {children.map((c, i) => renderNode(c, i, onAction))}
        </div>
      );
    case "horizontal":
      return (
        <div className="flex flex-row flex-wrap gap-3">
          {children.map((c, i) => renderNode(c, i, onAction))}
        </div>
      );
    case "grid":
      return (
        <div className={`grid gap-3 grid-cols-1 sm:grid-cols-${Math.min(layout.columns, 4)}`}>
          {children.map((c, i) => renderNode(c, i, onAction))}
        </div>
      );
    case "tabs":
      return (
        <div className="flex flex-col gap-2">
          {layout.tabs.map((t) => (
            <details key={t.id} className="border border-line rounded-lg p-2">
              <summary className="cursor-pointer font-medium">{t.label}</summary>
              <div className="mt-2 flex flex-col gap-2">
                {t.children.map((c, i) => renderNode(c, i, onAction))}
              </div>
            </details>
          ))}
        </div>
      );
    case "accordion":
      return (
        <div className="flex flex-col gap-2">
          {layout.items.map((it) => (
            <details key={it.id} className="border border-line rounded-lg p-2">
              <summary className="cursor-pointer font-medium">{it.label}</summary>
              <div className="mt-2 flex flex-col gap-2">
                {it.children.map((c, i) => renderNode(c, i, onAction))}
              </div>
            </details>
          ))}
        </div>
      );
    default:
      return null;
  }
}

export function GenUIRenderer({
  payload,
  textFallback,
  onAction,
}: {
  payload: unknown;
  textFallback?: string;
  onAction?: (action: any) => void;
}) {
  const result = validateUiPayload(payload);
  if (!result.ok) {
    console.warn("[genui] validation failed", result.errors);
    return (
      <div className="text-sm text-muted">{textFallback ?? "Could not render this interface."}</div>
    );
  }
  const env = result.data as UiEnvelope;
  return (
    <div className="flex flex-col gap-4">
      {env.text && <div className="text-sm">{env.text}</div>}
      {env.components.map((c, i) => renderNode(c, i, onAction))}
    </div>
  );
}

export default GenUIRenderer;
