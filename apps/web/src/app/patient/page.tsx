import Link from 'next/link';
import { AppShell } from '../../components/app-shell';

export default function PatientHome() {
  return <AppShell role="patient" title="Overview" action={<Link className="button button-primary" href="/patient/appointments">+ Book appointment</Link>}>
    <div className="patient-grid">
      <section className="next-appointment card"><div className="card-kicker"><span className="calendar-icon">◷</span><div><p>YOUR NEXT APPOINTMENT</p></div></div><div className="empty-pane"><h2>No upcoming appointments</h2><p>When an appointment is booked, its details will appear here.</p><Link className="button button-primary" href="/patient/appointments">Book an appointment</Link></div></section>
      <section className="health-snapshot card"><div className="section-title"><div><p className="eyebrow">YOUR HEALTH</p><h2>At a glance</h2></div><Link href="/patient/visits">Health record</Link></div><div className="snapshot-list empty-pane"><p>Your health information will appear here when available.</p></div></section>
      <section className="active-medications card" aria-labelledby="active-medications-title"><div className="section-title"><div><p className="eyebrow">YOUR TREATMENT</p><h2 id="active-medications-title">Active medications</h2></div><Link href="/patient/medications">View all</Link></div><div className="empty-pane"><p>No active medications to display.</p></div></section>
      <section className="patient-shortcuts"><Link href="/patient/appointments"><span>◷</span><strong>Appointments</strong><small>Book or manage visits</small></Link><Link href="/patient/visits"><span>▤</span><strong>Visit history</strong><small>Records and results</small></Link><Link href="/patient/medications"><span>⊞</span><strong>Medications</strong><small>Prescriptions and refills</small></Link></section>
      <section className="notice-card"><span>i</span><div><strong>Keep your details up to date</strong><p>Review your contact and emergency information in your profile.</p></div><Link href="/patient/profile">Review profile</Link></section>
    </div>
  </AppShell>;
}
