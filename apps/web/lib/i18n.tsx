"use client";

import React, { createContext, useContext, useEffect, useState } from "react";

export type Locale = "en" | "es" | "fr";

const STORAGE_KEY = "xeem.locale";

const messages: Record<Locale, Record<string, string>> = {
  en: {},
  es: {},
  fr: {},
};

// Lazy-load locale JSON so the bundle stays small.
async function loadLocale(locale: Locale): Promise<Record<string, string>> {
  try {
    const mod = await import(`../locales/${locale}.json`);
    return (mod.default ?? mod) as Record<string, string>;
  } catch {
    return {};
  }
}

interface I18nContextValue {
  locale: Locale;
  setLocale: (l: Locale) => void;
  t: (key: string, fallback?: string) => string;
}

const I18nContext = createContext<I18nContextValue>({
  locale: "en",
  setLocale: () => {},
  t: (k, f) => f ?? k,
});

export function I18nProvider({ children }: { children: React.ReactNode }) {
  const [locale, setLocaleState] = useState<Locale>("en");
  const [dict, setDict] = useState<Record<string, string>>({});

  useEffect(() => {
    const saved =
      (typeof window !== "undefined" && (localStorage.getItem(STORAGE_KEY) as Locale)) || "en";
    setLocaleState(saved);
  }, []);

  useEffect(() => {
    let cancelled = false;
    loadLocale(locale).then((d) => {
      if (!cancelled) setDict(d);
    });
    return () => {
      cancelled = true;
    };
  }, [locale]);

  const setLocale = (l: Locale) => {
    setLocaleState(l);
    if (typeof window !== "undefined") localStorage.setItem(STORAGE_KEY, l);
    document.documentElement.lang = l;
  };

  const t = (key: string, fallback?: string) =>
    dict[key] ?? messages[locale][key] ?? fallback ?? key;

  return <I18nContext.Provider value={{ locale, setLocale, t }}>{children}</I18nContext.Provider>;
}

export function useI18n() {
  return useContext(I18nContext);
}

export function useT() {
  return useContext(I18nContext).t;
}
