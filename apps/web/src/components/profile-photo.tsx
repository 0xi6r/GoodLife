'use client';

import { useEffect, useState } from 'react';
import { apiBlobRequest, apiRequest, type Profile } from '../lib/api';

export function ProfilePhoto({ profile, className }: { profile: Profile; className: string }) {
  const [src, setSrc] = useState('');
  const initials = profile.full_name.split(/\s+/).filter(Boolean).map((part) => part[0]).slice(0, 2).join('').toUpperCase();

  useEffect(() => {
    let active = true;
    let objectURL = '';
    setSrc('');
    if (profile.photo_url) {
      apiBlobRequest('/me/photo')
        .then((photo) => {
          if (!active) return;
          objectURL = URL.createObjectURL(photo);
          setSrc(objectURL);
        })
        .catch(() => { if (active) setSrc(''); });
    }
    return () => {
      active = false;
      if (objectURL) URL.revokeObjectURL(objectURL);
    };
  }, [profile.photo_url, profile.photo_updated_at]);

  return src
    ? <img className={`${className} profile-photo-image`} src={src} alt={`${profile.full_name} profile`} />
    : <span className={className} aria-label={`${profile.full_name} initials`}>{initials}</span>;
}

export function ProfilePhotoManager({ profile, onUpdated }: { profile: Profile; onUpdated: () => void }) {
  const [message, setMessage] = useState('');
  const [busy, setBusy] = useState(false);

  async function upload(event: React.ChangeEvent<HTMLInputElement>) {
    const file = event.currentTarget.files?.[0];
    event.currentTarget.value = '';
    if (!file) return;
    if (!['image/jpeg', 'image/png'].includes(file.type)) {
      setMessage('Choose a JPEG or PNG image.');
      return;
    }
    if (file.size > 2 * 1024 * 1024) {
      setMessage('Choose an image smaller than 2 MB.');
      return;
    }
    const form = new FormData();
    form.append('photo', file);
    setBusy(true);
    setMessage('');
    try {
      await apiRequest('/me/photo', { method: 'PUT', body: form });
      onUpdated();
      setMessage('Profile photo updated.');
    } catch (error) {
      setMessage(error instanceof Error ? error.message : 'Profile photo could not be uploaded.');
    } finally {
      setBusy(false);
    }
  }

  async function remove() {
    setBusy(true);
    setMessage('');
    try {
      await apiRequest('/me/photo', { method: 'DELETE' });
      onUpdated();
      setMessage('Profile photo removed.');
    } catch (error) {
      setMessage(error instanceof Error ? error.message : 'Profile photo could not be removed.');
    } finally {
      setBusy(false);
    }
  }

  return <div className="profile-photo-manager">
    <ProfilePhoto profile={profile} className="profile-photo-preview" />
    <div className="profile-photo-actions">
      <label className="button button-primary">{busy ? 'Saving…' : profile.photo_url ? 'Change photo' : 'Add photo'}<input className="sr-only" type="file" accept="image/jpeg,image/png" onChange={upload} disabled={busy} /></label>
      {profile.photo_url && <button className="button button-secondary" onClick={remove} disabled={busy}>Remove</button>}
      <span>JPEG or PNG · up to 2 MB</span>
    </div>
    {message && <p className="profile-photo-message" role="status">{message}</p>}
  </div>;
}
