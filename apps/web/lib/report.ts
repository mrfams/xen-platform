// Client-side error reporting. Errors go to the same-origin intake route,
// which forwards to Sentry when SENTRY_DSN_WEB is set. No secrets here.
export function reportClientError(error: unknown, extra: Record<string, string> = {}): void {
  if (typeof window === "undefined") return;
  try {
    const message = error instanceof Error ? `${error.name}: ${error.message}` : String(error);
    const stack = error instanceof Error ? error.stack?.slice(0, 4000) : undefined;
    const payload = JSON.stringify({
      message: message.slice(0, 500),
      stack,
      path: window.location.pathname + extra.path,
    });
    fetch("/api/client-error", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: payload,
      keepalive: true,
    }).catch(() => {});
  } catch {
    /* never throw from the reporter */
  }
}
