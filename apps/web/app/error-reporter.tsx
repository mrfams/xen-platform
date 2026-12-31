"use client";

import { useEffect } from "react";
import { reportClientError } from "../lib/report";

// Listens for uncaught errors and unhandled promise rejections and reports
// them once per page load. Render inside <body> in the root layout.
export default function ErrorReporter() {
  useEffect(() => {
    const onError = (e: ErrorEvent) => reportClientError(e.error ?? new Error(e.message));
    const onReject = (e: PromiseRejectionEvent) => reportClientError(e.reason);
    window.addEventListener("error", onError);
    window.addEventListener("unhandledrejection", onReject);
    return () => {
      window.removeEventListener("error", onError);
      window.removeEventListener("unhandledrejection", onReject);
    };
  }, []);
  return null;
}
