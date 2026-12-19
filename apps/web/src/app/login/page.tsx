'use client';

import { useRouter } from 'next/navigation';
import Link from 'next/link';
import { FormEvent, useState } from 'react';

const roles = [
  ['patient', 'Patient portal'], ['doctor', 'Doctor workspace'], ['nurse', 'Nurse workspace'],
  ['pharmacy', 'Pharmacy workspace'], ['lab', 'Lab workspace'], ['admin', 'Admin workspace'],
];

export default function LoginPage() {
  const router = useRouter();
  const [role, setRole] = useState('patient');
  const [showPassword, setShowPassword] = useState(false);
  const [error, setError] = useState(false);
  function login(event: FormEvent) { event.preventDefault(); setError(false); router.push(`/${role}`); }
  return <main className="auth-page">
    <section className="auth-intro"><div className="auth-brand"><span className="brand-mark">+</span>GoodLife</div><div><p className="intro-kicker">CARE, CONNECTED</p><h1>Healthcare that<br />moves with you.</h1><p>One secure place for every step of your care journey — from appointments to prescriptions and results.</p></div><div className="intro-note"><span>✓</span><div><strong>Your information, protected.</strong><br />Your health data is encrypted and only available to people involved in your care.</div></div></section>
    <section className="auth-form-wrap"><form className="auth-form" onSubmit={login}><div className="mobile-brand"><span className="brand-mark">+</span>GoodLife</div><div className="form-intro"><h2>Welcome back</h2><p>Sign in to continue to GoodLife.</p></div>{error && <div className="form-error" role="alert">Email or password is incorrect.</div>}<label>Email address <input type="email" defaultValue="jane.wanjiru@example.com" autoComplete="email" required /></label><label>Password <span className="label-action">required</span><span className="password-field"><input type={showPassword ? 'text' : 'password'} defaultValue="goodlife-demo" autoComplete="current-password" required /><button type="button" onClick={() => setShowPassword(!showPassword)}>{showPassword ? 'Hide' : 'Show'}</button></span></label><div className="login-options"><label className="check-label"><input type="checkbox" /> Remember this device</label><a href="#">Forgot password?</a></div><button className="button button-primary button-full" data-testid="login-submit">Sign in</button><div className="demo-login"><span>Demo role</span><select aria-label="Select demo role" value={role} onChange={e => setRole(e.target.value)}>{roles.map(([value, label]) => <option key={value} value={value}>{label}</option>)}</select></div><p className="auth-footer">New to GoodLife? <Link href="/register">Create a patient account</Link></p></form></section>
  </main>;
}
