"use client";
import * as React from "react";
import { registerComponent } from "../registry";
import { z } from "zod";
import { StatusBadge } from "./status-badge";

function card(title: string, children: React.ReactNode) {
  return (
    <div className="rounded-xl border border-line bg-surface p-5 shadow-sm">
      <div className="text-sm font-semibold text-text mb-3 tracking-tight">{title}</div>
      {children}
    </div>
  );
}

export function EmployeeCard({ name, role, department, status }: any) {
  return card(
    "Employee",
    <div className="flex gap-3 items-center">
      <div className="w-10 h-10 rounded-full bg-accent-soft text-accent grid place-items-center font-semibold">
        {(name ?? "?")[0]}
      </div>
      <div className="flex-1 min-w-0">
        <div className="font-medium text-text truncate">{name}</div>
        <div className="text-xs text-muted truncate">
          {role}
          {role && department ? " · " : ""}
          {department}
        </div>
        {status && (
          <div className="mt-1">
            <StatusBadge status={status === "active" ? "success" : "neutral"}>{status}</StatusBadge>
          </div>
        )}
      </div>
    </div>,
  );
}
export function EmployeeDirectory({ employees }: any) {
  return card(
    "Employee directory",
    <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
      {(employees ?? []).map((e: any, i: number) => (
        <EmployeeCard key={i} {...e} />
      ))}
    </div>,
  );
}
export function DepartmentTable({ rows }: any) {
  const cols = rows?.length ? Object.keys(rows[0]) : ["department", "headcount"];
  return card(
    "Departments",
    <div className="overflow-x-auto">
      <table className="w-full text-sm">
        <thead className="bg-surface-2">
          <tr>
            {cols.map((c: string) => (
              <th key={c} className="px-3 py-2 text-left font-semibold text-muted">
                {c}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {(rows ?? []).map((r: any, i: number) => (
            <tr key={i} className="border-t border-line">
              {cols.map((c: string) => (
                <td key={c} className="px-3 py-2">
                  {String(r?.[c] ?? "")}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>,
  );
}
export function LeaveRequestCard({ employee, type, days, status }: any) {
  return card(
    "Leave request",
    <div className="flex items-center justify-between gap-3">
      <div>
        <div className="font-medium text-text">{employee}</div>
        <div className="text-xs text-muted mt-0.5">
          {type} · {days} days
        </div>
      </div>
      <StatusBadge
        status={status === "approved" ? "success" : status === "rejected" ? "danger" : "warning"}
      >
        {status}
      </StatusBadge>
    </div>,
  );
}
export function LeaveRequestTable({ rows }: any) {
  const cols = rows?.length ? Object.keys(rows[0]) : [];
  return card(
    "Leave requests",
    <div className="overflow-x-auto">
      <table className="w-full text-sm">
        <thead className="bg-surface-2">
          <tr>
            {cols.map((c: string) => (
              <th key={c} className="px-3 py-2 text-left font-semibold text-muted">
                {c}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {(rows ?? []).map((r: any, i: number) => (
            <tr key={i} className="border-t border-line">
              {cols.map((c: string) => (
                <td key={c} className="px-3 py-2">
                  {String(r?.[c] ?? "")}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>,
  );
}
export function AttendanceSummary({ clockedHours, lateMinutes, overtime }: any) {
  return card(
    "Attendance",
    <div className="space-y-2 text-sm">
      {[
        { label: "Clocked hours", value: clockedHours },
        { label: "Late minutes", value: lateMinutes },
        { label: "Overtime", value: overtime },
      ].map((r) => (
        <div key={r.label} className="flex items-center justify-between">
          <span className="text-muted">{r.label}</span>
          <span className="text-text font-medium tabular-nums">{r.value}</span>
        </div>
      ))}
    </div>,
  );
}
export function OnboardingChecklist({ steps }: any) {
  return card(
    "Onboarding",
    <ul className="space-y-2 text-sm">
      {(steps ?? []).map((s: any, i: number) => (
        <li key={i} className="flex items-center gap-2">
          <span className={s.status === "done" ? "text-good" : "text-muted"}>
            {s.status === "done" ? "✓" : "○"}
          </span>
          <span className={s.status === "done" ? "text-muted line-through" : "text-text"}>
            {s.label ?? s.title}
          </span>
        </li>
      ))}
    </ul>,
  );
}
export function RecruitmentSummary({ openJobs, candidatesByStage }: any) {
  return card(
    "Recruitment",
    <div className="space-y-2 text-sm">
      <div className="flex items-center justify-between">
        <span className="text-muted">Open jobs</span>
        <span className="text-text font-medium">{openJobs}</span>
      </div>
      {candidatesByStage &&
        Object.entries(candidatesByStage).map(([k, v]) => (
          <div key={k} className="flex items-center justify-between">
            <span className="text-muted">{k}</span>
            <span className="text-text font-medium tabular-nums">{String(v)}</span>
          </div>
        ))}
    </div>,
  );
}
export function HRAnalytics({ headcount, turnover, absenceRate }: any) {
  return card(
    "HR analytics",
    <div className="space-y-2 text-sm">
      {[
        { label: "Headcount", value: headcount },
        { label: "Turnover", value: turnover },
        { label: "Absence rate", value: absenceRate },
      ].map((r) => (
        <div key={r.label} className="flex items-center justify-between">
          <span className="text-muted">{r.label}</span>
          <span className="text-text font-medium tabular-nums">{r.value}</span>
        </div>
      ))}
    </div>,
  );
}

const reg = (type: string, comp: any) =>
  registerComponent({
    type,
    title: type,
    description: type,
    propsSchema: z.record(z.string(), z.any()),
    component: comp,
  });
reg("EmployeeCard", EmployeeCard);
reg("EmployeeDirectory", EmployeeDirectory);
reg("DepartmentTable", DepartmentTable);
reg("LeaveRequestCard", LeaveRequestCard);
reg("LeaveRequestTable", LeaveRequestTable);
reg("AttendanceSummary", AttendanceSummary);
reg("OnboardingChecklist", OnboardingChecklist);
reg("RecruitmentSummary", RecruitmentSummary);
reg("HRAnalytics", HRAnalytics);
