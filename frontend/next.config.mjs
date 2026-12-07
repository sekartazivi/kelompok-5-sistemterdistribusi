/** @type {import('next').NextConfig} */
const gateway = process.env.GATEWAY_URL || "http://localhost:8080";

const nextConfig = {
  output: "standalone",
  async rewrites() {
    // Saat `npm run dev` tanpa nginx, /api diteruskan ke gateway lokal.
    return [{ source: "/api/:path*", destination: `${gateway}/api/:path*` }];
  },
};

export default nextConfig;
