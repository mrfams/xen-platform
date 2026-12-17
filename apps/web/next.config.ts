import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  cacheComponents: true,
  experimental: { cpus: 1 },
  partialPrefetching: true,
  async redirects() {
    return [
      { source: "/books/:path*", destination: "/home", permanent: false },
      { source: "/accounting/:path*", destination: "/home", permanent: false },
    ];
  },
    async rewrites() {
    const api = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";
    const agent = process.env.NEXT_PUBLIC_AGENT_URL ?? "http://localhost:8199";
    return [
      { source: "/v1/agent/:path*", destination: `${agent.replace(/\/$/, "")}/v1/agent/:path*` },
      { source: "/v1/:path*", destination: `${api.replace(/\/$/, "")}/v1/:path*` },
    ];
  },
};

export default nextConfig;
