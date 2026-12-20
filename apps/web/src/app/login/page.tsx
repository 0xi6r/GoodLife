'use client';

import Link from 'next/link';
import { FormEvent, useState } from 'react';

export default function LoginPage() {
  const [showPassword, setShowPassword] = useState(false);
  const [message, setMessage] = useState('');
  function login(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setMessage('Authentication service is not connected. No sign-in was attempted.');
  }
  return <main className="auth-page">
    <section className="auth-intro"><div className="auth-brand"><span className="brand-mark">+</span>GoodLife</div><div><p className="intro-kicker">CARE, CONNECTED</p><h1>Healthcare that<br />moves with you.</h1><p>One secure place for every step of your care journey—from appointments to prescriptions and results.</p></div><div className="intro-note"><span>✓</span><div><strong>Your information, protected.</strong><br />Your health information is available to authorised members of your care team.</div></div></section>
    <section className="auth-form-wrap"><form className="auth-form" onSubmit={login}><div className="mobile-brand"><span className="brand-mark">+</span>GoodLife</div><div className="form-intro"><h2>Welcome back</h2><p>Sign in to continue to GoodLife.</p></div>{message && <div className="form-error" role="status">{message}</div>}<label>Email address <input name="email" type="email" autoComplete="email" required /></label><label>Password <span className="password-field"><input name="password" type={showPassword ? 'text' : 'password'} autoComplete="current-password" required /><button type="button" onClick={() => setShowPassword(!showPassword)}>{showPassword ? 'Hide' : 'Show'}</button></span></label><div className="login-options"><label className="check-label"><input type="checkbox" name="remember" /> Remember this device</label><span className="muted">Forgot password?</span></div><button className="button button-primary button-full" data-testid="login-submit">Sign in</button><p className="auth-footer">New to GoodLife? <Link href="/register">Create a patient account</Link></p></form></section>
  </main>;
}
