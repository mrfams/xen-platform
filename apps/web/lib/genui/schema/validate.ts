import { uiEnvelopeSchema, uiNodeSchema } from "./zod";
import { hasComponent, getComponent } from "../registry";
import type { UiEnvelope, ValidationResult } from "./types";

function collectErrors(node: unknown, path: string, errors: string[]): void {
  const parsed = uiNodeSchema.safeParse(node);
  if (!parsed.success) {
    for (const issue of parsed.error.issues) {
      errors.push(`${path}: ${issue.message}`);
    }
    return;
  }
  const n = parsed.data as {
    type: string;
    props?: Record<string, unknown>;
    children?: unknown[];
    layout?: any;
  };
  if (!hasComponent(n.type)) {
    errors.push(`${path}: unknown component type "${n.type}"`);
    return;
  }
  const desc = getComponent(n.type);
  if (desc?.propsSchema) {
    const r = desc.propsSchema.safeParse(n.props ?? {});
    if (!r.success) {
      for (const issue of r.error.issues) errors.push(`${path}.props: ${issue.message}`);
    }
  }
  if (Array.isArray(n.children)) {
    n.children.forEach((c, i) => collectErrors(c, `${path}.children[${i}]`, errors));
  }
  if (n.layout?.tabs) {
    n.layout.tabs.forEach((t: any, i: number) =>
      (t.children ?? []).forEach((c: any, j: number) =>
        collectErrors(c, `${path}.layout.tabs[${i}].children[${j}]`, errors),
      ),
    );
  }
  if (n.layout?.items) {
    n.layout.items.forEach((it: any, i: number) =>
      (it.children ?? []).forEach((c: any, j: number) =>
        collectErrors(c, `${path}.layout.items[${i}].children[${j}]`, errors),
      ),
    );
  }
  if (n.layout?.steps) {
    n.layout.steps.forEach((s: any, i: number) =>
      (s.children ?? []).forEach((c: any, j: number) =>
        collectErrors(c, `${path}.layout.steps[${i}].children[${j}]`, errors),
      ),
    );
  }
}

export function validateUiPayload(input: unknown): ValidationResult<UiEnvelope> {
  const errors: string[] = [];
  const env = uiEnvelopeSchema.safeParse(input);
  if (!env.success) {
    for (const issue of env.error.issues) errors.push(issue.message);
    return { ok: false, data: null, errors };
  }
  const data = env.data as UiEnvelope;
  if (!Array.isArray(data.components)) {
    return { ok: false, data: null, errors: ["components must be an array"] };
  }
  data.components.forEach((c, i) => collectErrors(c, `components[${i}]`, errors));
  if (errors.length) return { ok: false, data: null, errors };
  return { ok: true, data, errors: [] };
}
