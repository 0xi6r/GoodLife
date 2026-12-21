/** @type {import('next').NextConfig} */
const nextConfig = {
  output: 'standalone',
  reactStrictMode: true,
  async rewrites() {
    const backendURL = (process.env.GOODLIFE_API_URL).replace(/\/$/, '');
    return [{
      source: '/api/v1/:path*',
      destination: `${backendURL}/api/v1/:path*`,
    }];
  },
};

export default nextConfig;
