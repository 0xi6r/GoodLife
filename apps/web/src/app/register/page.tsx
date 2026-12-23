'use client';

import Link from 'next/link';
import { FormEvent, useState } from 'react';
import { apiRequest } from '../../lib/api';
import { BrandLogo } from '../../components/brand-logo';

export default function RegisterPage() {
  const [showPassword, setShowPassword] = useState(false);
  const [error, setError] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);

  async function register(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError('');
    const form = new FormData(event.currentTarget);
    const password = String(form.get('password') ?? '');
    const confirmPassword = String(form.get('confirmPassword') ?? '');

    if (password.length < 10) {
      setError('Use a password with at least 10 characters.');
      return;
    }
    if (password !== confirmPassword) {
      setError('Your passwords do not match.');
      return;
    }

    setIsSubmitting(true);
    try {
      await apiRequest('/auth/register', {
        method: 'POST',
        authenticated: false,
        body: {
          full_name: String(form.get('name') ?? ''),
          email: String(form.get('email') ?? ''),
          phone: String(form.get('phone') ?? ''),
          date_of_birth: String(form.get('dateOfBirth') ?? ''),
          sex: String(form.get('sex') ?? ''),
          password,
        },
      });
      setError('Account created. Sign in to request an appointment. If you already have a patient record, your facility can link it to your account.');
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : 'Account registration could not be completed.');
    } finally {
      setIsSubmitting(false);
    }
  }

  return <main className="auth-page">
    <section className="auth-intro"><div className="auth-brand"><BrandLogo className="brand-logo-on-dark" /></div><div><p className="intro-kicker">PATIENT PORTAL</p><h1>Your care, in<br />one place.</h1><p>Create an account to manage appointments, prescriptions, lab results, and your health information.</p></div><div className="intro-note"><span>✓</span><div><strong>Set up in minutes.</strong><br />Create your patient record when you request your first appointment, or ask your facility to link an existing record.</div></div></section>
    <section className="auth-form-wrap">
      <form className="auth-form" onSubmit={register}>
        <div className="mobile-brand"><BrandLogo /></div>
        <div className="form-intro"><h2>Create your account</h2><p>Start managing your care online.</p></div>
        {error && <div className="form-error" role="alert">{error}</div>}
        <label>Full name <input name="name" type="text" autoComplete="name" required /></label>
        <label>Email address <input name="email" type="email" autoComplete="email" required /></label>
        <label>Phone number <input name="phone" type="tel" autoComplete="tel" required /></label>
        <label>Date of birth <input name="dateOfBirth" type="date" autoComplete="bday" max={new Date().toISOString().slice(0, 10)} required /></label>
        <label>Sex <select name="sex" required defaultValue=""><option value="" disabled>Select</option><option value="F">Female</option><option value="M">Male</option><option value="O">Another / unspecified</option></select></label>
        <label>Password <span className="label-action">10+ characters</span><span className="password-field"><input name="password" type={showPassword ? 'text' : 'password'} autoComplete="new-password" required /><button type="button" onClick={() => setShowPassword(!showPassword)}>{showPassword ? 'Hide' : 'Show'}</button></span></label>
        <label>Confirm password <input name="confirmPassword" type={showPassword ? 'text' : 'password'} autoComplete="new-password" required /></label>
        <label className="check-label terms-check"><input name="terms" type="checkbox" required /> I agree to the patient portal terms and privacy notice.</label>
        <button className="button button-primary button-full" disabled={isSubmitting}>{isSubmitting ? 'Creating account…' : 'Create patient account'}</button>
        <p className="auth-footer">Already have an account? <Link href="/login">Sign in</Link></p>
      </form>
    </section>
  </main>;
}
