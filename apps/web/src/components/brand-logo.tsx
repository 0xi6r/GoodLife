import Image from 'next/image';

export function BrandLogo({ className = '', symbolOnly = false }: { className?: string; symbolOnly?: boolean }) {
  if (symbolOnly) {
    return <span className={`brand-symbol ${className}`.trim()}>
      <Image src="/goodlife-symbol.png" alt="GoodLife" fill sizes="60px" />
    </span>;
  }

  return <span className={`brand-logo-full ${className}`.trim()}>
    <Image src="/goodlife.png" alt="GoodLife" fill sizes="160px" />
  </span>;
}
