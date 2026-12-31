"use client";

// Bootstrap: importing this module registers all built-in components.
import "./components/button";
import "./components/stat-card";
import "./components/data-table";
import "./components/charts";
import "./components/interactive";
import "./components/forms";
import "./components/feedback";
import "./components/erp";
import "./components/hr";
import "./components/payroll";
import "./components/accounting";
import "./components/general";
import "./components/card";
import "./components/skeleton";
import "./components/empty-state";
import "./components/error-state";
import "./components/status-badge";

export * from "./registry";
export type {
  UiNode,
  UiEnvelope,
  UiLayout,
  UiInteraction,
  UiAction as UiActionNode,
  RiskLevel as UiRiskLevel,
} from "./schema";
export { validateUiPayload, uiEnvelopeSchema, uiNodeSchema } from "./schema";
export * from "./renderer";
export * from "./components/card";
export * from "./components/skeleton";
export * from "./components/empty-state";
export * from "./components/error-state";
export * from "./components/status-badge";
