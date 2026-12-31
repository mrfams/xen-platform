"use client";

import Link from "next/link";
import { useEffect } from "react";

// Shown when a screen throws while rendering. The workspace is not changed by
// a render error, so the person can retry the same screen safely.
export default function AppError({
  error,
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  useEffect(() => {
    // Keep the message out of the screen; the reference helps support.
    console.error("app screen error", error);
  }, [error]);

  return (
    <div className="pane-inner" style={{ maxWidth: 560 }}>
      <h1>This screen could not load</h1>
      <p className="muted">
        Nothing was changed. Try the screen again. If it keeps failing, send the reference below to
        support.
      </p>
      {error.digest && (
        <p className="muted">
          Reference: <code>{error.digest}</code>
        </p>
      )}
      <div className="row" style={{ gap: 8 }}>
        <button className="primary btn-sm" onClick={() => reset()}>
          Try again
        </button>
        <Link className="ghost btn-sm" href="/home" style={{ textDecoration: "none" }}>
          Go to Home
        </Link>
      </div>
    </div>
  );
}
