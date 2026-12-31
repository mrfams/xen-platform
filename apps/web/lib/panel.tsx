"use client";

import { useId, useState } from "react";

// A create form that stays hidden until its button opens it.
// Close keeps entered values. Submit stays the page's own handler.
export function Panel({
  title,
  button,
  children,
  defaultOpen = false,
}: {
  title: string;
  button: string;
  children: React.ReactNode;
  defaultOpen?: boolean;
}) {
  const [open, setOpen] = useState(defaultOpen);
  const id = useId();
  return (
    <div>
      <div className="panel-head">
        <h3 style={{ margin: 0 }}>{title}</h3>
        <button
          type="button"
          className="primary"
          onClick={() => setOpen((v) => !v)}
          aria-expanded={open}
          aria-controls={id}
        >
          {open ? "Cancel" : button}
        </button>
      </div>
      {open && (
        <div className="panel" id={id}>
          {children}
          <div className="panel-actions">
            <button type="button" className="ghost" onClick={() => setOpen(false)}>
              Cancel
            </button>
          </div>
        </div>
      )}
    </div>
  );
}
