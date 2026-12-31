"use client";

import * as React from "react";
import { useMemo, useState } from "react";
import { registerComponent } from "../registry";
import { z } from "zod";

export function DataTable({
  columns,
  rows,
  pageSize = 10,
}: {
  columns: { header: string; accessorKey: string }[];
  rows: any[];
  pageSize?: number;
}) {
  const [sortKey, setSortKey] = useState<string | null>(null);
  const [sortDir, setSortDir] = useState<"asc" | "desc">("asc");
  const [filter, setFilter] = useState("");
  const [page, setPage] = useState(0);
  const filtered = useMemo(() => {
    const q = filter.toLowerCase();
    let r = (rows ?? []).filter(
      (row) =>
        !q ||
        columns.some((c) =>
          String(row?.[c.accessorKey] ?? "")
            .toLowerCase()
            .includes(q),
        ),
    );
    if (sortKey)
      r = [...r].sort((a, b) => {
        const va = a?.[sortKey],
          vb = b?.[sortKey];
        if (va == null) return 1;
        if (vb == null) return -1;
        const cmp = typeof va === "number" ? va - vb : String(va).localeCompare(String(vb));
        return sortDir === "asc" ? cmp : -cmp;
      });
    return r;
  }, [rows, columns, filter, sortKey, sortDir]);
  const totalPages = Math.max(1, Math.ceil(filtered.length / pageSize));
  const pageRows = filtered.slice(page * pageSize, (page + 1) * pageSize);
  const toggleSort = (k: string) => {
    if (sortKey === k) setSortDir((d) => (d === "asc" ? "desc" : "asc"));
    else {
      setSortKey(k);
      setSortDir("asc");
    }
  };
  return (
    <div className="flex flex-col gap-2">
      <input
        className="border border-line-strong rounded-md px-3 py-1.5 text-sm bg-surface"
        placeholder="Filter…"
        value={filter}
        onChange={(e) => {
          setFilter(e.target.value);
          setPage(0);
        }}
      />
      <div className="overflow-x-auto border border-line rounded-lg">
        <table className="w-full text-sm">
          <thead className="bg-surface-2">
            <tr>
              {columns.map((c) => (
                <th
                  key={c.accessorKey}
                  className="px-3 py-2 text-left font-semibold text-muted cursor-pointer select-none"
                  onClick={() => toggleSort(c.accessorKey)}
                >
                  {c.header}
                  {sortKey === c.accessorKey ? (sortDir === "asc" ? " ↑" : " ↓") : ""}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {pageRows.map((r, i) => (
              <tr key={i} className="border-t border-line hover:bg-surface-2">
                {columns.map((c) => (
                  <td key={c.accessorKey} className="px-3 py-2">
                    {String(r?.[c.accessorKey] ?? "")}
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <div className="flex items-center justify-between text-xs text-muted">
        <span>
          Page {page + 1} of {totalPages} · {filtered.length} rows
        </span>
        <div className="flex gap-2">
          <button
            className="px-2 py-1 border border-line rounded"
            onClick={() => setPage((p) => Math.max(0, p - 1))}
            disabled={page === 0}
          >
            Prev
          </button>
          <button
            className="px-2 py-1 border border-line rounded"
            onClick={() => setPage((p) => Math.min(totalPages - 1, p + 1))}
            disabled={page >= totalPages - 1}
          >
            Next
          </button>
        </div>
      </div>
    </div>
  );
}

registerComponent({
  type: "DataTable",
  title: "Data table",
  description: "Sortable/filterable/paginated table",
  propsSchema: z.object({
    columns: z.array(z.object({ header: z.string(), accessorKey: z.string() })),
    rows: z.array(z.any()),
    pageSize: z.number().optional(),
  }),
  component: DataTable,
});
