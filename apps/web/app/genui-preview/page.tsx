"use client";

import * as React from "react";
import { GenUIRenderer } from "../../lib/genui";

const samples: { title: string; payload: any }[] = [
  {
    title: "Stat cards",
    payload: {
      components: [
        {
          type: "StatCardGroup",
          props: {
            items: [
              { label: "Gross payroll", value: "$42,800.00", delta: "+3.2%", trend: "up" },
              { label: "Net pay", value: "$31,240.00" },
              { label: "Tax withheld", value: "$8,120.00" },
              { label: "Employer cost", value: "$47,900.00" },
            ],
          },
        },
      ],
    },
  },
  {
    title: "Buttons",
    payload: {
      components: [
        { type: "Button", props: { label: "Primary action", variant: "primary" } },
        { type: "Button", props: { label: "Ghost", variant: "ghost" } },
        { type: "Button", props: { label: "Danger", variant: "danger" } },
      ],
      layout: { kind: "horizontal" },
    },
  },
  {
    title: "Status badge / empty / error",
    payload: {
      components: [
        { type: "Badge", props: { label: "Paid", variant: "success" } },
        { type: "Badge", props: { label: "Pending", variant: "warning" } },
        { type: "Badge", props: { label: "Failed", variant: "danger" } },
        { type: "EmptyState", props: { title: "No records yet", description: "Nothing to show." } },
        { type: "ErrorState", props: { title: "Could not load", description: "Try again later." } },
        { type: "Progress", props: { value: 65, max: 100 } },
      ],
    },
  },
  {
    title: "Data table",
    payload: {
      components: [
        {
          type: "DataTable",
          props: {
            columns: [
              { header: "Employee", accessorKey: "name" },
              { header: "Department", accessorKey: "dept" },
              { header: "Salary", accessorKey: "salary" },
            ],
            rows: [
              { name: "Alice", dept: "Engineering", salary: 95000 },
              { name: "Bob", dept: "Finance", salary: 82000 },
              { name: "Carol", dept: "HR", salary: 78000 },
            ],
            pageSize: 5,
          },
        },
      ],
    },
  },
  {
    title: "Charts",
    payload: {
      components: [
        {
          type: "LineChart",
          props: {
            title: "Revenue",
            data: [
              { m: "Jan", v: 10 },
              { m: "Feb", v: 18 },
              { m: "Mar", v: 14 },
              { m: "Apr", v: 22 },
            ],
            xKey: "m",
            yKey: "v",
          },
        },
        {
          type: "BarChart",
          props: {
            title: "Headcount",
            data: [
              { d: "Eng", n: 12 },
              { d: "Sales", n: 8 },
              { d: "Ops", n: 5 },
            ],
            xKey: "d",
            yKey: "n",
          },
        },
        {
          type: "PieChart",
          props: {
            title: "Spend",
            data: [
              { name: "Payroll", value: 60 },
              { name: "Ops", value: 25 },
              { name: "Other", value: 15 },
            ],
            nameKey: "name",
            valueKey: "value",
          },
        },
      ],
    },
  },
  {
    title: "Interactive: choice group",
    payload: {
      components: [
        {
          type: "ChoiceGroup",
          props: {
            options: [
              { value: "a", label: "Option A" },
              { value: "b", label: "Option B" },
            ],
            multiple: false,
          },
        },
      ],
    },
  },
  {
    title: "Interactive: form",
    payload: {
      components: [
        {
          type: "InteractiveForm",
          props: {
            fields: [
              { name: "name", label: "Name", type: "text", placeholder: "Jane" },
              { name: "email", label: "Email", type: "text" },
            ],
          },
        },
      ],
    },
  },
  {
    title: "Payroll components",
    payload: {
      components: [
        {
          type: "PayrollSummary",
          props: {
            gross: 4280000,
            tax: 812000,
            deductions: 344000,
            net: 3124000,
            employerCost: 4790000,
          },
        },
        { type: "PayslipCard", props: { employee: "Alice", net: 3124000, downloadUrl: "#" } },
      ],
    },
  },
  {
    title: "Accounting components",
    payload: {
      components: [
        {
          type: "InvoiceCard",
          props: { number: "INV-001", customer: "Acme", total: 120000, status: "paid" },
        },
        { type: "AccountBalanceCard", props: { account: "Cash", balance: 500000 } },
        {
          type: "ExpenseSummary",
          props: {
            total: 98000,
            count: 12,
            items: [
              { label: "Office supplies", amount: 24000 },
              { label: "Travel", amount: 31000 },
              { label: "Software", amount: 43000 },
            ],
          },
        },
      ],
    },
  },
  {
    title: "HR components",
    payload: {
      components: [
        {
          type: "EmployeeCard",
          props: { name: "Alice", title: "Engineer", department: "Engineering" },
        },
        { type: "AttendanceSummary", props: { present: 20, absent: 2, leave: 3 } },
      ],
    },
  },
  {
    title: "General: timeline / key-value / accordion",
    payload: {
      components: [
        {
          type: "KeyValueList",
          props: {
            items: [
              { label: "Status", value: "Active" },
              { label: "Since", value: "2024-01-01" },
            ],
          },
        },
        { type: "Timeline", props: { items: [{ label: "Hired" }, { label: "Promoted" }] } },
        {
          type: "Accordion",
          props: { items: [{ label: "Details", children: "Some details here" }] },
        },
      ],
    },
  },
  {
    title: "Forms: select / checkbox / radio / date picker",
    payload: {
      components: [
        {
          type: "Select",
          props: {
            options: [
              { value: "a", label: "Option A" },
              { value: "b", label: "Option B" },
            ],
            placeholder: "Pick one",
          },
        },
        { type: "Checkbox", props: { label: "I agree to the terms" } },
        {
          type: "RadioGroup",
          props: {
            options: [
              { value: "a", label: "Option A" },
              { value: "b", label: "Option B" },
            ],
          },
        },
        { type: "DatePicker", props: {} },
      ],
    },
  },
  {
    title: "Form (mixed fields)",
    payload: {
      components: [
        {
          type: "Form",
          props: {
            fields: [
              { name: "name", label: "Name", type: "text", placeholder: "Jane" },
              {
                name: "role",
                label: "Role",
                type: "select",
                options: [
                  { value: "eng", label: "Engineer" },
                  { value: "hr", label: "HR" },
                ],
              },
              { name: "start", label: "Start date", type: "date" },
              { name: "remote", label: "Remote", type: "checkbox" },
            ],
          },
        },
      ],
    },
  },
  {
    title: "Feedback: popover / tooltip / toast",
    payload: {
      components: [
        { type: "Popover", props: { trigger: null, content: "More details here." } },
        { type: "Tooltip", props: { text: "Helpful hint", children: null } },
        { type: "Toast", props: { message: "Saved successfully", type: "success" } },
      ],
    },
  },
  {
    title: "ERP: tool status / diff / approval",
    payload: {
      components: [
        {
          type: "ToolStatusCard",
          props: {
            steps: [
              { label: "Reading payroll data", status: "done", detail: "42 rows" },
              { label: "Computing deductions", status: "done" },
              { label: "Drafting payslips", status: "running" },
            ],
          },
        },
        {
          type: "DiffView",
          props: {
            changes: [
              { field: "Salary", from: "$80,000", to: "$85,000" },
              { field: "Department", from: "Finance", to: "Engineering" },
            ],
          },
        },
        {
          type: "ApprovalCard",
          props: {
            title: "Approve payroll run",
            description: "Review the changes before posting.",
            risk: "change",
            changes: [{ field: "Net pay", from: "$31,000", to: "$32,500" }],
          },
        },
      ],
    },
  },
];

export default function GenUIPreview() {
  return (
    <div className="min-h-screen bg-surface p-6 max-w-4xl mx-auto">
      <h1 className="text-2xl font-semibold mb-6">GenUI component preview</h1>
      <p className="text-sm text-muted mb-6">
        Renders registered components from sample payloads. No agent or model key needed.
      </p>
      <div className="flex flex-col gap-8">
        {samples.map((s, i) => (
          <section key={i} className="border border-line rounded-lg p-4 bg-surface">
            <h2 className="text-lg font-medium mb-3">{s.title}</h2>
            <GenUIRenderer payload={s.payload} onAction={(a) => console.log("action", a)} />
          </section>
        ))}
      </div>
    </div>
  );
}
