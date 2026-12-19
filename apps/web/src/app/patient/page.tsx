import Link from 'next/link';
import { AppShell } from '../../components/app-shell';
import { StatusBadge } from '../../components/status-badge';

export default function PatientHome() {
  return <AppShell role="patient" title="Hello, Jane" action={<Link className="button button-primary" href="/patient/appointments">Book appointment</Link>}>
    <div className="patient-grid">
      <section className="next-appointment card"><div className="card-kicker"><span className="calendar-icon">18<br /><b>DEC</b></span><div><p>YOUR NEXT APPOINTMENT</p><StatusBadge status="confirmed" /></div></div><h2>General consultation</h2><div className="appointment-provider"><span className="doctor-avatar">DO</span><div><strong>Dr. David Otieno</strong><small>General practitioner</small></div></div><div className="appointment-details"><div><span>◷</span><div><strong>10:30 AM</strong><small>Tuesday, 22 December</small></div></div><div><span>⌖</span><div><strong>Kisumu Main</strong><small>Consultation room 4</small></div></div></div><Link href="/patient/appointments" className="text-link">View appointment details <span>→</span></Link></section>
      <section className="health-snapshot card"><div className="section-title"><div><p className="eyebrow">YOUR HEALTH</p><h2>At a glance</h2></div><Link href="/patient/visits">View all</Link></div><div className="snapshot-list"><div><span className="snapshot-icon teal">♥</span><div><strong>Last blood pressure</strong><small>118 / 76 mmHg · 12 Dec</small></div><span className="trend">Normal</span></div><div><span className="snapshot-icon blue">⌁</span><div><strong>Results ready</strong><small>1 new result from your last visit</small></div><Link href="/patient/visits">View</Link></div><div><span className="snapshot-icon violet">⊞</span><div><strong>Active medications</strong><small>2 prescriptions in progress</small></div><Link href="/patient/medications">View</Link></div></div></section>
      <section className="active-medications card" aria-labelledby="active-medications-title">
        <div className="section-title"><div><p className="eyebrow">YOUR TREATMENT</p><h2 id="active-medications-title">Active medications</h2></div><Link href="/patient/medications">View all</Link></div>
        <div className="medication-list">
          <div className="medication-item"><span className="medication-icon">⊞</span><div><strong>Paracetamol 500 mg</strong><small>1 tablet as needed for pain</small></div><span className="medication-status">Active</span></div>
          <div className="medication-item"><span className="medication-icon">⊞</span><div><strong>Vitamin D3 1,000 IU</strong><small>1 tablet once daily</small></div><span className="medication-status">Active</span></div>
        </div>
      </section>
      <section className="patient-shortcuts"><Link href="/patient/appointments"><span>◷</span><strong>Appointments</strong><small>Book or manage visits</small></Link><Link href="/patient/visits"><span>▤</span><strong>Visit history</strong><small>Records and results</small></Link><Link href="/patient/medications"><span>⊞</span><strong>Medications</strong><small>Prescriptions and refills</small></Link></section>
      <section className="notice-card"><span>i</span><div><strong>Keep your details up to date</strong><p>Confirm your phone number and emergency contact before your next visit.</p></div><Link href="/patient/profile">Review profile</Link></section>
    </div>
  </AppShell>;
}
