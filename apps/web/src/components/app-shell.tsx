'use client';

import Link from 'next/link';
import { usePathname, useRouter } from 'next/navigation';
import { useEffect, useState, type ReactNode } from 'react';
import { apiRequest, clearLoginSession, getActiveBranch, hasAccessToken, setActiveBranch, type Profile } from '../lib/api';
import { ProfilePhoto } from './profile-photo';
import { BrandLogo } from './brand-logo';
import { NotificationCenter } from './notification-center';

export type Role = 'patient' | 'doctor' | 'nurse' | 'pharmacy' | 'lab' | 'admin' | 'insurance';

const navigation: Record<Role, Array<{ label: string; href: string; icon: string }>> = {
  patient: [
    { label: 'Home', href: '/patient', icon: '⌂' },
    { label: 'Appointments', href: '/patient/appointments', icon: '◷' },
    { label: 'Visits', href: '/patient/visits', icon: '▤' },
    { label: 'Medications', href: '/patient/medications', icon: '⊞' },
    { label: 'Claims', href: '/patient/insurance', icon: '◇' },
    { label: 'Profile', href: '/profile', icon: '◉' },
  ],
  doctor: [
    { label: 'Today', href: '/doctor', icon: '⌂' },
    { label: 'Patients', href: '/doctor/patients', icon: '♙' },
    { label: 'Open visits', href: '/doctor/visits', icon: '▤' },
    { label: 'Lab results', href: '/doctor/labs', icon: '⌁' },
    { label: 'Prescriptions', href: '/doctor/prescriptions', icon: '▣' },
    { label: 'Messages', href: '/messages', icon: '✉' },
  ],
  nurse: [
    { label: 'Queue', href: '/nurse', icon: '⌂' },
    { label: 'Patients', href: '/nurse/patients', icon: '♙' },
    { label: 'Appointments', href: '/nurse/appointments', icon: '◷' },
    { label: 'Messages', href: '/messages', icon: '✉' },
  ],
  pharmacy: [
    { label: 'Queue', href: '/pharmacy', icon: '⌂' },
    { label: 'Inventory', href: '/pharmacy/inventory', icon: '▦' },
    { label: 'Alerts', href: '/pharmacy/alerts', icon: '!' },
    { label: 'Messages', href: '/messages', icon: '✉' },
  ],
  lab: [
    { label: 'Orders', href: '/lab', icon: '⌁' },
    { label: 'Completed', href: '/lab/completed', icon: '✓' },
    { label: 'Messages', href: '/messages', icon: '✉' },
  ],
  admin: [
    { label: 'Overview', href: '/admin', icon: '⌂' },
    { label: 'Users', href: '/admin/users', icon: '♙' },
    { label: 'Facilities', href: '/admin/branches', icon: '⌖' },
    { label: 'Appointment hours', href: '/admin/schedules', icon: '◷' },
    { label: 'Medicines', href: '/admin/medications', icon: '⊞' },
    { label: 'Tariffs', href: '/admin/tariffs', icon: '₭' },
    { label: 'Audit log', href: '/admin/audit', icon: '▤' },
    { label: 'Messages', href: '/messages', icon: '✉' },
  ],
  insurance: [{ label: 'Claims', href: '/insurance', icon: '◇' }, { label: 'Messages', href: '/messages', icon: '✉' }],
};

const roleLabels: Record<Role, string> = {
  patient: 'Patient', doctor: 'Clinician', nurse: 'Nurse', pharmacy: 'Pharmacy user',
  lab: 'Laboratory user', admin: 'Administrator', insurance: 'Insurance user',
};

const roleHome: Record<string, string> = {
  patient: '/patient', doctor: '/doctor', nurse: '/nurse', pharmacist: '/pharmacy',
  lab: '/lab', admin: '/admin', insurance: '/insurance',
};

function backendRole(role: Role): string {
  return role === 'pharmacy' ? 'pharmacist' : role;
}

export function AppShell({ role, title, action, children }: { role: Role; title: string; action?: ReactNode; children: ReactNode }) {
  const path = usePathname();
  const router = useRouter();
  const [open, setOpen] = useState(false);
  const [profile, setProfile] = useState<Profile | null>(null);
  const [authError, setAuthError] = useState('');
  const [activeBranch, setActiveBranchState] = useState('');

  useEffect(() => {
    let active = true;
    if (!hasAccessToken()) {
      router.replace('/login');
      return () => { active = false; };
    }
    apiRequest<Profile>('/me')
      .then((result) => {
        if (!active) return;
        if (result.role !== backendRole(role)) {
          router.replace(roleHome[result.role] || '/login');
          return;
        }
        if (role !== 'patient' && result.branches.length === 0) {
          setAuthError('This account has no active facility assignment. Contact an administrator.');
          return;
        }
        const selected = getActiveBranch();
        const validBranch = result.branches.some((branch) => branch.id === selected);
        const nextBranch = validBranch ? selected : result.branches[0]?.id || '';
        if (nextBranch) setActiveBranch(nextBranch);
        setActiveBranchState(nextBranch);
        setProfile(result);
      })
      .catch((error: unknown) => {
        if (!active) return;
        if (error instanceof Error && 'status' in error && error.status === 401) {
          clearLoginSession();
          router.replace('/login');
          return;
        }
        setAuthError(error instanceof Error ? error.message : 'Your account could not be loaded.');
      });
    return () => { active = false; };
  }, [role, router]);

  async function signOut() {
    try { await apiRequest('/auth/logout', { method: 'POST', authenticated: false }); } catch { /* Clear local state even if the server is unavailable. */ }
    clearLoginSession();
    router.replace('/login');
  }

  function changeBranch(branchID: string) {
    setActiveBranch(branchID);
    setActiveBranchState(branchID);
    window.dispatchEvent(new Event('goodlife:branch-changed'));
  }

  if (!profile || authError) {
    return <main className="auth-check" role="status">
      {authError ? <><h1>Workspace unavailable</h1><p>{authError}</p><button className="button button-primary" onClick={() => window.location.reload()}>Try again</button><button className="button button-secondary" onClick={signOut}>Sign out</button></> : <><span className="loading-indicator" /><p>Loading your secure workspace…</p></>}
    </main>;
  }

  const staff = role !== 'patient';
  const items = navigation[role];
  const selectedBranch = profile.branches.find((branch) => branch.id === activeBranch);

  return <div className={`app-shell ${role}`}>
    <header className="topbar">
      <button className="menu-button" aria-label="Open navigation" onClick={() => setOpen(!open)}>☰</button>
      <Link href={`/${role}`} className="brand" aria-label="GoodLife home"><BrandLogo /></Link>
      {staff && <label className="branch-select-label"><span className="sr-only">Active facility</span><select className="branch-select" aria-label="Active facility" value={activeBranch} onChange={(event) => changeBranch(event.target.value)} disabled={profile.branches.length < 2}>{profile.branches.map((branch) => <option value={branch.id} key={branch.id}>{branch.name}</option>)}</select></label>}
      <div className="top-actions">
        <NotificationCenter />
        <Link className="avatar-button" href="/profile" aria-label="Open your profile"><ProfilePhoto profile={profile} className="avatar" /><span className="user-name">{profile.full_name}</span></Link>
        <button className="account-signout" onClick={signOut}>Sign out</button>
      </div>
    </header>
    <aside className={`sidebar ${open ? 'open' : ''}`} aria-label="Main navigation">
      <div className="sidebar-role">{role === 'patient' ? 'Patient portal' : `${roleLabels[role]} workspace`}</div>
      <nav>{items.map((item) => <Link key={item.href} href={item.href} className={path === item.href || (item.href !== `/${role}` && path.startsWith(`${item.href}/`)) ? 'active' : ''} onClick={() => setOpen(false)}><span aria-hidden>{item.icon}</span>{item.label}</Link>)}</nav>
      <div className="sidebar-bottom"><Link href={`/${role}/help`}>↗ Help centre</Link><button onClick={signOut}>⇥ Sign out</button></div>
    </aside>
    {open && <button className="backdrop" aria-label="Close navigation" onClick={() => setOpen(false)} />}
    <main className="main-content">
      <div className="page-heading"><div><p className="eyebrow">{staff ? selectedBranch?.name || 'Facility workspace' : 'Patient portal'}</p><h1>{title}</h1></div>{action}</div>
      {children}
    </main>
    {role === 'patient' && <nav className="mobile-tabs" aria-label="Patient navigation">{items.slice(0, 4).map((item) => <Link key={item.href} href={item.href} className={path === item.href ? 'active' : ''}><span>{item.icon}</span>{item.label}</Link>)}</nav>}
  </div>;
}
