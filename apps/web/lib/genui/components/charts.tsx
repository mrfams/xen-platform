"use client";

import * as React from "react";
import {
  LineChart,
  Line,
  BarChart,
  Bar,
  AreaChart,
  Area,
  PieChart,
  Pie,
  Cell,
  XAxis,
  YAxis,
  Tooltip,
  Legend,
  ResponsiveContainer,
  CartesianGrid,
} from "recharts";
import { registerComponent } from "../registry";
import { z } from "zod";

const COLORS = ["#4f46e5", "#10b981", "#f59e0b", "#ef4444", "#6366f1"];

export function ChartCard({
  title,
  subtitle,
  children,
}: {
  title?: string;
  subtitle?: string;
  children: React.ReactNode;
}) {
  return (
    <div className="rounded-xl border border-line bg-surface p-5 shadow-sm">
      {title && <div className="text-sm font-semibold text-text mb-1 tracking-tight">{title}</div>}
      {subtitle && <div className="text-xs text-muted mb-3">{subtitle}</div>}
      <div className="h-56 min-h-[14rem] w-full">{children}</div>
    </div>
  );
}

const tooltipStyle = {
  backgroundColor: "var(--surface, #fff)",
  border: "1px solid var(--line, #e5e7eb)",
  borderRadius: 8,
  fontSize: 12,
};

export function LineChartComp({ data, xKey = "name", yKey = "value", title }: any) {
  return (
    <ChartCard title={title}>
      <ResponsiveContainer width="100%" height="100%">
        <LineChart data={data} margin={{ top: 5, right: 10, left: 0, bottom: 0 }}>
          <CartesianGrid strokeDasharray="3 3" stroke="var(--line, #e5e7eb)" />
          <XAxis dataKey={xKey} tick={{ fontSize: 11, fill: "#6b7280" }} />
          <YAxis tick={{ fontSize: 11, fill: "#6b7280" }} />
          <Tooltip contentStyle={tooltipStyle} />
          <Line
            type="monotone"
            dataKey={yKey}
            stroke={COLORS[0]}
            strokeWidth={2}
            dot={{ r: 3 }}
            activeDot={{ r: 5 }}
          />
        </LineChart>
      </ResponsiveContainer>
    </ChartCard>
  );
}
export function BarChartComp({ data, xKey = "name", yKey = "value", title }: any) {
  return (
    <ChartCard title={title}>
      <ResponsiveContainer width="100%" height="100%">
        <BarChart data={data} margin={{ top: 5, right: 10, left: 0, bottom: 0 }}>
          <CartesianGrid strokeDasharray="3 3" stroke="var(--line, #e5e7eb)" />
          <XAxis dataKey={xKey} tick={{ fontSize: 11, fill: "#6b7280" }} />
          <YAxis tick={{ fontSize: 11, fill: "#6b7280" }} />
          <Tooltip contentStyle={tooltipStyle} cursor={false} />
          <Bar dataKey={yKey} fill={COLORS[0]} radius={[4, 4, 0, 0]} />
        </BarChart>
      </ResponsiveContainer>
    </ChartCard>
  );
}
export function AreaChartComp({ data, xKey = "name", yKey = "value", title }: any) {
  return (
    <ChartCard title={title}>
      <ResponsiveContainer width="100%" height="100%">
        <AreaChart data={data} margin={{ top: 5, right: 10, left: 0, bottom: 0 }}>
          <defs>
            <linearGradient id="areaGrad" x1="0" y1="0" x2="0" y2="1">
              <stop offset="5%" stopColor={COLORS[0]} stopOpacity={0.3} />
              <stop offset="95%" stopColor={COLORS[0]} stopOpacity={0} />
            </linearGradient>
          </defs>
          <CartesianGrid strokeDasharray="3 3" stroke="var(--line, #e5e7eb)" />
          <XAxis dataKey={xKey} tick={{ fontSize: 11, fill: "#6b7280" }} />
          <YAxis tick={{ fontSize: 11, fill: "#6b7280" }} />
          <Tooltip contentStyle={tooltipStyle} />
          <Area
            type="monotone"
            dataKey={yKey}
            stroke={COLORS[0]}
            strokeWidth={2}
            fill="url(#areaGrad)"
          />
        </AreaChart>
      </ResponsiveContainer>
    </ChartCard>
  );
}
export function PieChartComp({ data, nameKey = "name", valueKey = "value", title }: any) {
  return (
    <ChartCard title={title}>
      <ResponsiveContainer width="100%" height="100%">
        <PieChart>
          <Pie
            data={data}
            dataKey={valueKey}
            nameKey={nameKey}
            outerRadius="80%"
            innerRadius="55%"
            paddingAngle={2}
          >
            {(data ?? []).map((_: any, i: number) => (
              <Cell key={i} fill={COLORS[i % COLORS.length]} />
            ))}
          </Pie>
          <Tooltip contentStyle={tooltipStyle} />
          <Legend iconType="circle" wrapperStyle={{ fontSize: 12 }} />
        </PieChart>
      </ResponsiveContainer>
    </ChartCard>
  );
}

registerComponent({
  type: "ChartCard",
  title: "Chart card",
  description: "Chart wrapper",
  propsSchema: z.object({ title: z.string().optional(), subtitle: z.string().optional() }),
  component: ({ children, onAction: _onAction, ...rest }: any) => (
    <ChartCard {...rest}>{children}</ChartCard>
  ),
});
registerComponent({
  type: "LineChart",
  title: "Line chart",
  description: "Line chart",
  propsSchema: z.object({
    data: z.array(z.any()),
    xKey: z.string().optional(),
    yKey: z.string().optional(),
    title: z.string().optional(),
  }),
  component: LineChartComp,
});
registerComponent({
  type: "BarChart",
  title: "Bar chart",
  description: "Bar chart",
  propsSchema: z.object({
    data: z.array(z.any()),
    xKey: z.string().optional(),
    yKey: z.string().optional(),
    title: z.string().optional(),
  }),
  component: BarChartComp,
});
registerComponent({
  type: "AreaChart",
  title: "Area chart",
  description: "Area chart",
  propsSchema: z.object({
    data: z.array(z.any()),
    xKey: z.string().optional(),
    yKey: z.string().optional(),
    title: z.string().optional(),
  }),
  component: AreaChartComp,
});
registerComponent({
  type: "PieChart",
  title: "Pie chart",
  description: "Pie chart",
  propsSchema: z.object({
    data: z.array(z.any()),
    nameKey: z.string().optional(),
    valueKey: z.string().optional(),
    title: z.string().optional(),
  }),
  component: PieChartComp,
});
