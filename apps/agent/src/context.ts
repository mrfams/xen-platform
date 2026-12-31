import { AsyncLocalStorage } from "node:async_hooks";

export type UserCtx = {
  token: string;
  tenantId: string;
  userId: string;
  role: string;
  chatId: string;
  mode: "ask" | "autonomous" | "full";
  plan: boolean;
  userText: string;
  traceId?: string;
};

export const ctxStorage = new AsyncLocalStorage<UserCtx>();

export function getCtx(): UserCtx {
  const c = ctxStorage.getStore();
  if (!c) throw new Error("No request context (token missing).");
  return c;
}

export function runWithCtx<T>(ctx: UserCtx, fn: () => Promise<T>): Promise<T> {
  return ctxStorage.run(ctx, fn);
}
