import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  cacheComponents: true,
  experimental: { cpus: 1 },
  partialPrefetching: true,
  async headers() {
    return [
      {
        source: "/:path*",
        headers: [
          { key: "X-Content-Type-Options", value: "nosniff" },
          { key: "X-Frame-Options", value: "DENY" },
          { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
          { key: "Permissions-Policy", value: "camera=(), microphone=(), geolocation=()" },
          { key: "Strict-Transport-Security", value: "max-age=63072000; includeSubDomains" },
          {
            key: "Content-Security-Policy",
            value: [
              "default-src 'self'",
              "base-uri 'self'",
              "object-src 'none'",
              "frame-ancestors 'none'",
              "form-action 'self'",
              "img-src 'self' data: blob: https:",
              "font-src 'self' data:",
              "style-src 'self' 'unsafe-inline'",
              "script-src 'self' 'unsafe-inline'",
              "connect-src 'self' https:",
            ].join("; "),
          },
        ],
      },
    ];
  },
  async redirects() {
    return [
      { source: "/books/:path*", destination: "/home", permanent: false },
      { source: "/accounting/:path*", destination: "/home", permanent: false },
    ];
  },
  async rewrites() {
    const api =
      process.env.API_UPSTREAM_URL ?? process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";
    const agent = process.env.NEXT_PUBLIC_AGENT_URL ?? "http://localhost:8199";
    return [
      { source: "/v1/agent/:path*", destination: `${agent.replace(/\/$/, "")}/v1/agent/:path*` },
      { source: "/v1/:path*", destination: `${api.replace(/\/$/, "")}/v1/:path*` },
    ];
  },
};

export default nextConfig;
