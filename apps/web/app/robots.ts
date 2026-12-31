import type { MetadataRoute } from "next";

export default function robots(): MetadataRoute.Robots {
  const base = (process.env.NEXT_PUBLIC_SITE_URL ?? "http://localhost:3000").replace(/\/$/, "");
  return {
    rules: [
      {
        userAgent: "*",
        allow: "/",
        disallow: [
          "/home",
          "/waiting",
          "/chat",
          "/records",
          "/access",
          "/settings",
          "/me",
          "/onboarding",
          "/employees",
          "/payroll",
          "/accounting",
          "/reports",
          "/approvals",
          "/agents",
          "/needs-you",
          "/today",
          "/dashboard",
          "/flex",
          "/books",
        ],
      },
    ],
    sitemap: `${base}/sitemap.xml`,
  };
}
