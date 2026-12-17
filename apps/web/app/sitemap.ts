import type { MetadataRoute } from "next";

export default function sitemap(): MetadataRoute.Sitemap {
  const base = (process.env.NEXT_PUBLIC_SITE_URL ?? "http://localhost:3000").replace(/\/$/, "");
  const now = new Date();
  const paths: { p: string; priority: number; freq: "weekly" | "monthly" }[] = [
    { p: "/", priority: 1, freq: "weekly" },
    { p: "/product", priority: 0.9, freq: "monthly" },
    { p: "/product/agents", priority: 0.9, freq: "monthly" },
    { p: "/product/finance", priority: 0.9, freq: "monthly" },
    { p: "/product/payroll", priority: 0.9, freq: "monthly" },
    { p: "/product/people", priority: 0.9, freq: "monthly" },
    { p: "/solutions", priority: 0.8, freq: "monthly" },
    { p: "/pricing", priority: 0.8, freq: "monthly" },
    { p: "/security", priority: 0.8, freq: "monthly" },
    { p: "/about", priority: 0.7, freq: "monthly" },
    { p: "/contact", priority: 0.7, freq: "monthly" },
    { p: "/terms", priority: 0.3, freq: "monthly" },
    { p: "/privacy", priority: 0.3, freq: "monthly" },
  ];
  return paths.map((x) => ({
    url: `${base}${x.p === "/" ? "" : x.p}`,
    lastModified: now,
    changeFrequency: x.freq,
    priority: x.priority,
  }));
}
