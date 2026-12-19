'use client';

import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { useState, type ReactNode } from 'react';

export type Role = 'patient' | 'doctor' | 'nurse' | 'pharmacy' | 'lab' | 'admin';

const navigation: Record<Role, Array<{ label: string; href: string; icon: string }>> = {
  patient: [
    { label: 'Home', href: '/patient', icon: '⌂' },
    { label: 'Appointments', href: '/patient/appointments', icon: '◷' },
    { label: 'Visits', href: '/patient/visits', icon: '▤' },
    { label: 'Medications', href: '/patient/medications', icon: '⊞' },
    { label: 'Insurance', href: '/patient/insurance', icon: '◇' },
    { label: 'Profile', href: '/patient/profile', icon: '◉' },
  ],
  doctor: [
    { label: 'Today', href: '/doctor', icon: '⌂' },
    { label: 'Patients', href: '/doctor/patients', icon: '♙' },
    { label: 'Lab results', href: '/doctor/labs', icon: '⌁' },
    { label: 'Prescriptions', href: '/doctor/prescriptions', icon: '▣' },
  ],
  nurse: [
    { label: 'Queue', href: '/nurse', icon: '⌂' },
    { label: 'Patients', href: '/nurse/patients', icon: '♙' },
    { label: 'Appointments', href: '/nurse/appointments', icon: '◷' },
  ],
  pharmacy: [
    { label: 'Queue', href: '/pharmacy', icon: '⌂' },
    { label: 'Inventory', href: '/pharmacy/inventory', icon: '▦' },
    { label: 'Alerts', href: '/pharmacy/alerts', icon: '!' },
  ],
  lab: [
    { label: 'Orders', href: '/lab', icon: '⌁' },
    { label: 'Completed', href: '/lab/completed', icon: '✓' },
  ],
  admin: [
    { label: 'Overview', href: '/admin', icon: '⌂' },
    { label: 'Users', href: '/admin/users', icon: '♙' },
    { label: 'Branches', href: '/admin/branches', icon: '⌂' },
    { label: 'Tariffs', href: '/admin/tariffs', icon: '₭' },
    { label: 'Audit log', href: '/admin/audit', icon: '▤' },
  ],
};

const userByRole: Record<Role, string> = {
  patient: 'Jordan Morgan', doctor: 'Dr. Avery Reed', nurse: 'Sam Taylor',
  pharmacy: 'Casey Quinn', lab: 'Riley Chen', admin: 'Alex Morgan',
};

export function AppShell({ role, title, action, children }: { role: Role; title: string; action?: ReactNode; children: ReactNode }) {
  const path = usePathname();
  const [open, setOpen] = useState(false);
  const staff = role !== 'patient';
  const items = navigation[role];

  return <div className={`app-shell ${role}`}>
    <header className="topbar">
      <button className="menu-button" aria-label="Open navigation" onClick={() => setOpen(!open)}>☰</button>
      <Link href={`/${role}`} className="brand" aria-label="GoodLife home"><span className="brand-mark">+</span>GoodLife</Link>
      {staff && <button className="branch-select">Main Care Centre <span>⌄</span></button>}
      <div className="top-actions">
        <button className="icon-button notification" aria-label="Notifications">♧<span>3</span></button>
        <button className="avatar-button" aria-label="Account menu"><span className="avatar">{userByRole[role].split(' ').map(x => x[0]).slice(-2).join('')}</span><span className="user-name">{userByRole[role]}</span><span>⌄</span></button>
      </div>
    </header>
    <aside className={`sidebar ${open ? 'open' : ''}`} aria-label="Main navigation">
      <div className="sidebar-role">{role === 'patient' ? 'Patient portal' : `${role} workspace`}</div>
      <nav>{items.map(item => <Link key={item.href} href={item.href} className={path === item.href ? 'active' : ''} onClick={() => setOpen(false)}><span aria-hidden>{item.icon}</span>{item.label}</Link>)}</nav>
      <div className="sidebar-bottom"><Link href={`/${role}/help`}>↗ Help centre</Link><Link href="/login">⇥ Sign out</Link></div>
    </aside>
    {open && <button className="backdrop" aria-label="Close navigation" onClick={() => setOpen(false)} />}
    <main className="main-content">
      <div className="page-heading"><div><p className="eyebrow">{staff ? 'Main Care Centre · Friday, 18 December' : 'Good afternoon'}</p><h1>{title}</h1></div>{action}</div>
      {children}
    </main>
    {role === 'patient' && <nav className="mobile-tabs" aria-label="Patient navigation">{items.slice(0, 4).map(item => <Link key={item.href} href={item.href} className={path === item.href ? 'active' : ''}><span>{item.icon}</span>{item.label}</Link>)}</nav>}
  </div>;
}
