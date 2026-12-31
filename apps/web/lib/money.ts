"use client";

import type { RefCurrency } from "./reference";

let activeCurrency = "USD";
const minorUnitsByCode: Record<string, number> = {};

export function setMoneyCurrency(code: string | null | undefined): void {
  const c = String(code ?? "")
    .trim()
    .toUpperCase();
  activeCurrency = /^[A-Z]{3}$/.test(c) ? c : "USD";
}

export function moneyCurrency(): string {
  return activeCurrency;
}

export function setCurrencyMinorUnits(currencies: RefCurrency[] | null | undefined): void {
  for (const c of currencies ?? []) {
    if (!c?.code) continue;
    const u = Number(c.minor_units);
    if (Number.isInteger(u) && u >= 0 && u <= 4) minorUnitsByCode[c.code.toUpperCase()] = u;
  }
}

export function currencyMinorUnits(code?: string | null): number {
  const c = String(code ?? activeCurrency ?? "USD")
    .trim()
    .toUpperCase();
  if (minorUnitsByCode[c] != null) return minorUnitsByCode[c];
  try {
    const digits = new Intl.NumberFormat("en", { style: "currency", currency: c }).resolvedOptions()
      .maximumFractionDigits;
    if (typeof digits === "number" && digits >= 0) return digits;
  } catch {
    // Fall back to two decimals.
  }
  return 2;
}

export function amountStep(code?: string | null): string {
  const d = currencyMinorUnits(code);
  return d === 0 ? "1" : (10 ** -d).toFixed(d);
}

export function minorToNumber(minor: number | null | undefined, code?: string | null): number {
  return Number(minor ?? 0) / 10 ** currencyMinorUnits(code);
}

export function numberToMinor(value: number | string, code?: string | null): number {
  const text = String(value ?? "")
    .trim()
    .replace(/[,\s]/g, "");
  const n = Number(text);
  if (!Number.isFinite(n)) return 0;
  const d = currencyMinorUnits(code);
  return Math.round(n * 10 ** d);
}

export function formatMoney(minor: number | null | undefined, code?: string | null): string {
  if (typeof minor !== "number" || !Number.isFinite(minor)) return "—";
  const c = String(code ?? activeCurrency ?? "USD")
    .trim()
    .toUpperCase();
  const d = currencyMinorUnits(c);
  const major = Number(minor) / 10 ** d;
  try {
    return new Intl.NumberFormat(undefined, {
      style: "currency",
      currency: c,
      minimumFractionDigits: d,
      maximumFractionDigits: d,
    }).format(major);
  } catch {
    const sign = major < 0 ? "-" : "";
    const a = Math.abs(major);
    return `${sign}${c} ${a.toFixed(d)}`;
  }
}

export function minorToPlain(minor: number | null | undefined, code?: string | null): string {
  if (typeof minor !== "number" || !Number.isFinite(minor)) return "";
  const d = currencyMinorUnits(code);
  return (Number(minor) / 10 ** d).toFixed(d);
}
