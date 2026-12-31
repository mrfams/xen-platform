"use client";

import { useEffect, useState } from "react";
import { api } from "./api";
import { setCurrencyMinorUnits } from "./money";
export { setCurrencyMinorUnits };

export type RefCountry = { code: string; name: string; default_currency?: string };
export type RefCurrency = { code: string; name: string; minor_units: number };
export type ReferenceData = {
  countries: RefCountry[];
  currencies: RefCurrency[];
  timezones: string[];
};

let cache: ReferenceData | null = null;
let inflight: Promise<ReferenceData> | null = null;

// Load the server's fixed country, currency and time-zone lists once.
export function loadReference(): Promise<ReferenceData> {
  if (cache) return Promise.resolve(cache);
  if (!inflight) {
    inflight = api
      .reference()
      .then((d: any) => {
        const out: ReferenceData = {
          countries: Array.isArray(d?.countries) ? d.countries : [],
          currencies: Array.isArray(d?.currencies) ? d.currencies : [],
          timezones: Array.isArray(d?.timezones) ? d.timezones : [],
        };
        setCurrencyMinorUnits(out.currencies);
        cache = out;
        inflight = null;
        return out;
      })
      .catch((e) => {
        inflight = null;
        throw e;
      });
  }
  return inflight;
}

export function useReference(): { ref: ReferenceData | null; error: string } {
  const [ref, setRef] = useState<ReferenceData | null>(cache);
  const [error, setError] = useState("");
  useEffect(() => {
    if (cache) {
      setRef(cache);
      return;
    }
    let alive = true;
    loadReference()
      .then((d) => {
        if (alive) setRef(d);
      })
      .catch(() => {
        if (alive)
          setError("Could not load the country, currency, and time-zone lists. Reload the page.");
      });
    return () => {
      alive = false;
    };
  }, []);
  return { ref, error };
}

export function defaultCurrencyFor(ref: ReferenceData | null, countryCode: string): string {
  if (!ref) return "";
  const found = ref.countries.find((c) => c.code === countryCode.toUpperCase());
  return found?.default_currency ?? "";
}

export function countryName(ref: ReferenceData | null, code: string): string {
  return ref?.countries.find((c) => c.code === code)?.name ?? code;
}

export function currencyLabel(c: RefCurrency): string {
  return `${c.code} — ${c.name}`;
}

export function countryLabel(c: RefCountry): string {
  return `${c.name} (${c.code})`;
}
