"use client";

export type DatePickerProps = {
  value: string;
  onChange: (value: string) => void;
  className?: string;
  id?: string;
  disabled?: boolean;
  required?: boolean;
  min?: string;
  max?: string;
  placeholder?: string;
};

export function DatePicker({
  value,
  onChange,
  className,
  id,
  disabled,
  required,
  min,
  max,
  placeholder,
}: DatePickerProps) {
  return (
    <input
      id={id}
      type="date"
      className={className ?? "input"}
      value={value}
      disabled={disabled}
      required={required}
      min={min}
      max={max}
      placeholder={placeholder}
      onChange={(e) => onChange(e.target.value)}
    />
  );
}

export default DatePicker;
