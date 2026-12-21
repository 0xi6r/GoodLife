/** @type {import('next').NextConfig} */
const nextConfig = {
  output: 'standalone',
  reactStrictMode: true,
  async rewrites() {
    const backendURL = (process.env.GOODLIFE_API_URL || 'https://droplet-matchbox-psychic.ngrok-free.dev').replace(/\/$/, '');
    return [{
      source: '/api/v1/:path*',
      destination: `${backendURL}/api/v1/:path*`,
    }];
  },
};

export default nextConfig;
