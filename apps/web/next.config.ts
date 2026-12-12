import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  cacheComponents: true,
  partialPrefetching: true,
  async rewrites() {
    const api = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";
    return [{ source: "/v1/:path*", destination: `${api.replace(/\/$/, "")}/v1/:path*` }];
  },
};

export default nextConfig;
