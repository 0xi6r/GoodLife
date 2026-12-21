import type { Metadata } from 'next';
import './globals.css';
import './feature.css';
import './landing.css';
import './footer.css';
import './admin.css';
import './help.css';

export const metadata: Metadata = {
  title: 'GoodLife',
  description: 'GoodLife health management system',
  icons: { icon: '/goodlife-symbol.png', apple: '/goodlife-symbol.png' },
};

export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return <html lang="en"><body>{children}</body></html>;
}
