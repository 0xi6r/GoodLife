'use client';

import Link from 'next/link';
import { FormEvent, useState } from 'react';

type MockPatient = {
  id: string;
  name: string;
  email: string;
  phone: string;
  createdAt: string;
  verificationStatus: 'pending_facility_verification';
};

export default function RegisterPage() {
  const [showPassword, setShowPassword] = useState(false);
  const [error, setError] = useState('');
  const [patient, setPatient] = useState<MockPatient | null>(null);

  function register(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    const password = String(form.get('password') ?? '');
    const confirmPassword = String(form.get('confirmPassword') ?? '');

    if (password.length < 8) {
      setError('Use a password with at least 8 characters.');
      return;
    }
    if (password !== confirmPassword) {
      setError('Your passwords do not match.');
      return;
    }

    const mockPatient: MockPatient = {
      id: `PT-${String(Date.now()).slice(-6)}`,
      name: String(form.get('name') ?? ''),
      email: String(form.get('email') ?? ''),
      phone: String(form.get('phone') ?? ''),
      createdAt: new Date().toISOString(),
      verificationStatus: 'pending_facility_verification',
    };

    window.sessionStorage.setItem('goodlife.mockPatient', JSON.stringify(mockPatient));
    setError('');
    setPatient(mockPatient);
  }

  return <main className="auth-page">
    <section className="auth-intro"><div className="auth-brand"><span className="brand-mark">+</span>GoodLife</div><div><p className="intro-kicker">PATIENT PORTAL</p><h1>Your care, in<br />one place.</h1><p>Create an account to manage appointments, prescriptions, lab results, and your health information.</p></div><div className="intro-note"><span>✓</span><div><strong>Set up in minutes.</strong><br />Your account will be linked to your medical record after verification at the facility.</div></div></section>
    <section className="auth-form-wrap">
      {patient ? <div className="auth-form confirmation"><span>✓</span><h2>Account created</h2><p>Thanks, {patient.name}. Your demo account is ready. Verify your account at the facility to link your medical record.</p><p className="muted">Reference: <code>{patient.id}</code></p><Link className="button button-primary button-full" href="/patient">Continue to patient portal</Link><p className="auth-footer"><Link href="/login">Back to sign in</Link></p></div> : <form className="auth-form" onSubmit={register}>
        <div className="mobile-brand"><span className="brand-mark">+</span>GoodLife</div>
        <div className="form-intro"><h2>Create your account</h2><p>Start managing your care online.</p></div>
        {error && <div className="form-error" role="alert">{error}</div>}
        <label>Full name <input name="name" type="text" autoComplete="name" placeholder="Jane Wanjiru" required /></label>
        <label>Email address <input name="email" type="email" autoComplete="email" placeholder="jane@example.com" required /></label>
        <label>Phone number <input name="phone" type="tel" autoComplete="tel" placeholder="+254 700 000 000" required /></label>
        <label>Password <span className="label-action">8+ characters</span><span className="password-field"><input name="password" type={showPassword ? 'text' : 'password'} autoComplete="new-password" required /><button type="button" onClick={() => setShowPassword(!showPassword)}>{showPassword ? 'Hide' : 'Show'}</button></span></label>
        <label>Confirm password <input name="confirmPassword" type={showPassword ? 'text' : 'password'} autoComplete="new-password" required /></label>
        <label className="check-label terms-check"><input name="terms" type="checkbox" required /> I agree to the patient portal terms and privacy notice.</label>
        <button className="button button-primary button-full">Create patient account</button>
        <p className="auth-footer">Already have an account? <Link href="/login">Sign in</Link></p>
      </form>}
    </section>
  </main>;
}
