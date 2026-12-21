'use client';

import { useEffect } from 'react';
import { useRouter } from 'next/navigation';
import { AppShell, type Role } from '../../components/app-shell';
import { ApiState, useApiData } from '../../components/api-data';
import { ProfilePhotoManager } from '../../components/profile-photo';
import { hasAccessToken, type Profile } from '../../lib/api';

const roles: Record<string, Role> = {
  patient: 'patient', doctor: 'doctor', nurse: 'nurse', pharmacist: 'pharmacy',
  lab: 'lab', admin: 'admin', insurance: 'insurance',
};

export default function ProfilePage() {
  const router = useRouter();
  const profile = useApiData<Profile>('/me');

  useEffect(() => {
    if (!hasAccessToken()) router.replace('/login');
  }, [router]);

  if (profile.loading || !profile.data) {
    return <main className="auth-check"><ApiState loading={profile.loading} error={profile.error} onRetry={profile.reload} /></main>;
  }
  const role = roles[profile.data.role];
  if (!role) return <main className="auth-check"><p>This account does not have a profile workspace.</p></main>;

  return <AppShell role={role} title="Profile">
    <section className="card profile-settings">
      <ProfilePhotoManager profile={profile.data} onUpdated={profile.reload} />
      <div className="profile-details">
        <div className="profile-row"><span>Name</span><strong>{profile.data.full_name}</strong></div>
        <div className="profile-row"><span>Email</span><strong>{profile.data.email}</strong></div>
        <div className="profile-row"><span>Role</span><strong>{profile.data.role}</strong></div>
      </div>
    </section>
  </AppShell>;
}
