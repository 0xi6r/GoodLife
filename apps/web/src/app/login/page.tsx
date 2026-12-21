'use client';

import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { FormEvent, useState } from 'react';
import { apiRequest, saveLoginSession } from '../../lib/api';
import { BrandLogo } from '../../components/brand-logo';

type LoginResponse = { access_token: string };
type ProfileResponse = { role: string };

const roleRoutes: Record<string, string> = {
  patient: '/patient',
  doctor: '/doctor',
  nurse: '/nurse',
  pharmacist: '/pharmacy',
  lab: '/lab',
  admin: '/admin',
  insurance: '/insurance',
};

export default function LoginPage() {
  const router = useRouter();
  const [showPassword, setShowPassword] = useState(false);
  const [message, setMessage] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);

  async function login(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setMessage('');
    setIsSubmitting(true);
    const form = new FormData(event.currentTarget);

    try {
      const session = await apiRequest<LoginResponse>('/auth/login', {
        method: 'POST',
        authenticated: false,
        body: {
          email: String(form.get('email') ?? ''),
          password: String(form.get('password') ?? ''),
        },
      });
      saveLoginSession(session.access_token);
      const profile = await apiRequest<ProfileResponse>('/me');
      const destination = roleRoutes[profile.role];
      if (!destination) throw new Error('Your account role does not have a frontend workspace yet.');
      router.push(destination);
    } catch (error) {
      setMessage(error instanceof Error ? error.message : 'Sign in could not be completed.');
    } finally {
      setIsSubmitting(false);
    }
  }
  return <main className="auth-page">
    <section className="auth-intro"><div className="auth-brand"><BrandLogo className="brand-logo-on-dark" /></div><div><p className="intro-kicker">CARE, CONNECTED</p><h1>Healthcare that<br />moves with you.</h1><p>One secure place for every step of your care journey—from appointments to prescriptions and results.</p></div><div className="intro-note"><span>✓</span><div><strong>Your information, protected.</strong><br />Your health information is available to authorised members of your care team.</div></div></section>
    <section className="auth-form-wrap"><form className="auth-form" onSubmit={login}><div className="mobile-brand"><BrandLogo /></div><div className="form-intro"><h2>Welcome back</h2><p>Sign in to continue to GoodLife.</p></div>{message && <div className="form-error" role="status">{message}</div>}<label>Email address <input name="email" type="email" autoComplete="email" required /></label><label>Password <span className="password-field"><input name="password" type={showPassword ? 'text' : 'password'} autoComplete="current-password" required /><button type="button" onClick={() => setShowPassword(!showPassword)}>{showPassword ? 'Hide' : 'Show'}</button></span></label><div className="login-options"><label className="check-label"><input type="checkbox" name="remember" /> Remember this device</label><span className="muted">Forgot password?</span></div><button className="button button-primary button-full" data-testid="login-submit" disabled={isSubmitting}>{isSubmitting ? 'Signing in…' : 'Sign in'}</button><p className="auth-footer">New to GoodLife? <Link href="/register">Create a patient account</Link></p></form></section>
  </main>;
}
