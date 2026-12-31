// Central GenUI component registry.
// Modules register components via registerComponent without editing core.

export type RiskLevel = "read" | "change" | "destructive";

export type UiAction = {
  id: string;
  label: string;
  verb: string;
  risk: RiskLevel;
  requiresConfirm: boolean;
  payload?: Record<string, unknown>;
};

export type ComponentDescriptor = {
  type: string;
  title: string;
  description: string;
  propsSchema: any;
  dataSchema?: any;
  actionsSchema?: any;
  interactionSchema?: any;
  component: React.ComponentType<any>;
};

const registry = new Map<string, ComponentDescriptor>();

export function registerComponent(desc: ComponentDescriptor): void {
  if (registry.has(desc.type)) {
    console.warn(`[genui] component type "${desc.type}" already registered; overwriting.`);
  }
  registry.set(desc.type, desc);
}

export function getComponent(type: string): ComponentDescriptor | undefined {
  return registry.get(type);
}

export function listComponents(): ComponentDescriptor[] {
  return Array.from(registry.values());
}

export function hasComponent(type: string): boolean {
  return registry.has(type);
}

export { registry };
