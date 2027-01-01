"use client";

import { useEffect, useState } from "react";
import { minorToNumber, numberToMinor, currencyMinorUnits, amountStep } from "../lib/money";

export type MoneyInputProps = {
  value: number | string | null | undefined; // minor units (cents)
  onChange: (minor: number) => void;
  currency?: string | null;
  className?: string;
  placeholder?: string;
  disabled?: boolean;
  step?: string;
  id?: string;
};

export function MoneyInput({
  value,
  onChange,
  currency,
  className,
  placeholder,
  disabled,
  step,
  id,
}: MoneyInputProps) {
  const [text, setText] = useState<string>(() =>
    value == null || value === ""
      ? ""
      : minorToNumber(Number(value), currency).toFixed(currencyMinorUnits(currency)),
  );
  // sync external value
  useEffect(() => {
    if (value == null || value === "") {
      setText("");
      return;
    }
    const n = Number(value);
    if (Number.isFinite(n)) {
      setText(minorToNumber(n, currency).toFixed(currencyMinorUnits(currency)));
    }
  }, [value, currency]);

  return (
    <input
      id={id}
      type="number"
      inputMode="decimal"
      step={step ?? amountStep(currency)}
      className={className}
      placeholder={placeholder}
      disabled={disabled}
      value={text}
      onChange={(e) => {
        setText(e.target.value);
        onChange(numberToMinor(e.target.value, currency));
      }}
    />
  );
}

export default MoneyInput;
