import { z } from "zod";

export const riskLevelSchema = z.enum(["read", "change", "destructive"]);

export const uiActionSchema = z.object({
  id: z.string().min(1),
  label: z.string().min(1),
  verb: z.string().min(1),
  risk: riskLevelSchema,
  requiresConfirm: z.boolean(),
  payload: z.record(z.string(), z.unknown()).optional(),
});

export const uiLayoutSchema: z.ZodType<any> = z.lazy(() =>
  z.discriminatedUnion("kind", [
    z.object({ kind: z.literal("vertical") }),
    z.object({ kind: z.literal("horizontal") }),
    z.object({ kind: z.literal("grid"), columns: z.number().int().positive() }),
    z.object({
      kind: z.literal("tabs"),
      tabs: z.array(
        z.object({ id: z.string(), label: z.string(), children: z.array(uiNodeSchema) }),
      ),
    }),
    z.object({
      kind: z.literal("accordion"),
      items: z.array(
        z.object({ id: z.string(), label: z.string(), children: z.array(uiNodeSchema) }),
      ),
    }),
  ]),
);

export const uiInteractionSchema: z.ZodType<any> = z.lazy(() =>
  z.discriminatedUnion("kind", [
    z.object({
      kind: z.literal("single_select"),
      options: z.array(z.object({ value: z.string(), label: z.string() })),
    }),
    z.object({
      kind: z.literal("multi_select"),
      options: z.array(z.object({ value: z.string(), label: z.string() })),
    }),
    z.object({ kind: z.literal("text"), placeholder: z.string().optional() }),
    z.object({ kind: z.literal("textarea"), placeholder: z.string().optional() }),
    z.object({ kind: z.literal("number"), min: z.number().optional(), max: z.number().optional() }),
    z.object({ kind: z.literal("date") }),
    z.object({
      kind: z.literal("dropdown"),
      options: z.array(z.object({ value: z.string(), label: z.string() })),
    }),
    z.object({
      kind: z.literal("conditional"),
      field: z.string(),
      value: z.unknown(),
      children: z.array(uiNodeSchema),
    }),
    z.object({
      kind: z.literal("multi_step"),
      steps: z.array(
        z.object({ id: z.string(), label: z.string(), children: z.array(uiNodeSchema) }),
      ),
    }),
  ]),
);

export const uiNodeSchema: z.ZodType<any> = z.lazy(() =>
  z.object({
    type: z.string().min(1),
    id: z.string().optional(),
    props: z.record(z.string(), z.unknown()).optional(),
    data: z.unknown().optional(),
    layout: uiLayoutSchema.optional(),
    actions: z.array(uiActionSchema).optional(),
    interaction: uiInteractionSchema.optional(),
    children: z.array(uiNodeSchema).optional(),
  }),
);

export const uiEnvelopeSchema = z.object({
  text: z.string().optional(),
  components: z.array(uiNodeSchema),
});
