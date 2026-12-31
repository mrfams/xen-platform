// GenUI structured output contract types.
// Money is always integer cents from the backend; frontend never computes.

export type RiskLevel = "read" | "change" | "destructive";

export type UiAction = {
  id: string;
  label: string;
  verb: string;
  risk: RiskLevel;
  requiresConfirm: boolean;
  payload?: Record<string, unknown>;
};

export type UiLayout =
  | { kind: "vertical" }
  | { kind: "horizontal" }
  | { kind: "grid"; columns: number }
  | { kind: "tabs"; tabs: { id: string; label: string; children: UiNode[] }[] }
  | { kind: "accordion"; items: { id: string; label: string; children: UiNode[] }[] };

export type UiInteraction =
  | { kind: "single_select"; options: { value: string; label: string }[] }
  | { kind: "multi_select"; options: { value: string; label: string }[] }
  | { kind: "text"; placeholder?: string }
  | { kind: "textarea"; placeholder?: string }
  | { kind: "number"; min?: number; max?: number }
  | { kind: "date" }
  | { kind: "dropdown"; options: { value: string; label: string }[] }
  | { kind: "conditional"; field: string; value: unknown; children: UiNode[] }
  | { kind: "multi_step"; steps: { id: string; label: string; children: UiNode[] }[] };

export type UiNode = {
  type: string;
  id?: string;
  props?: Record<string, unknown>;
  data?: unknown;
  layout?: UiLayout;
  actions?: UiAction[];
  interaction?: UiInteraction;
  children?: UiNode[];
};

export type UiEnvelope = {
  text?: string;
  components: UiNode[];
};

export type ValidationResult<T> =
  { ok: true; data: T; errors: [] } | { ok: false; data: null; errors: string[] };
