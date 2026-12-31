"use client";

import { createContext, useContext, useEffect, useState } from "react";

export type ThemeMode = "light" | "dark" | "system" | "custom";

const KEY = "flow_theme";
const CUSTOM_KEY = "flow_theme_custom";

type CtxT = {
  mode: ThemeMode;
  setMode: (m: ThemeMode) => void;
  custom: Record<string, string> | null;
  setCustom: (c: Record<string, string> | null) => void;
};
const Ctx = createContext<CtxT>({
  mode: "light",
  setMode: () => {},
  custom: null,
  setCustom: () => {},
});

function applyCustom(vars: Record<string, string> | null) {
  const root = document.documentElement;
  const keys = [
    "--bg",
    "--surface",
    "--surface-2",
    "--surface-3",
    "--line",
    "--line-strong",
    "--text",
    "--muted",
    "--faint",
    "--accent",
    "--accent-hover",
    "--accent-soft",
    "--sidebar-bg",
  ];
  for (const k of keys) root.style.removeProperty(k);
  if (!vars) return;
  for (const [k, v] of Object.entries(vars)) if (v) root.style.setProperty(k, v);
}

export function ThemeProvider({ children }: { children: React.ReactNode }) {
  const [mode, setMode] = useState<ThemeMode>("light");
  const [custom, setCustomState] = useState<Record<string, string> | null>(null);

  useEffect(() => {
    const saved = (localStorage.getItem(KEY) as ThemeMode | null) ?? "light";
    setMode(saved === "dark" || saved === "system" || saved === "custom" ? saved : "light");
    try {
      const raw = localStorage.getItem(CUSTOM_KEY);
      if (raw) setCustomState(JSON.parse(raw));
    } catch {
      /* ignore bad saved theme */
    }
  }, []);

  useEffect(() => {
    const mq = window.matchMedia("(prefers-color-scheme: dark)");
    const apply = () => {
      const dark = mode === "dark" || (mode === "system" && mq.matches);
      document.documentElement.dataset.theme = dark ? "dark" : "light";
    };
    apply();
    mq.addEventListener("change", apply);
    return () => mq.removeEventListener("change", apply);
  }, [mode]);

  useEffect(() => {
    applyCustom(mode === "custom" ? custom : null);
  }, [mode, custom]);

  function change(m: ThemeMode) {
    setMode(m);
    localStorage.setItem(KEY, m);
  }

  function setCustom(c: Record<string, string> | null) {
    setCustomState(c);
    if (c) localStorage.setItem(CUSTOM_KEY, JSON.stringify(c));
    else localStorage.removeItem(CUSTOM_KEY);
    if (c) change("custom");
  }

  return (
    <Ctx.Provider value={{ mode, setMode: change, custom, setCustom }}>{children}</Ctx.Provider>
  );
}

export function useTheme() {
  return useContext(Ctx);
}
