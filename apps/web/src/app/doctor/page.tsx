import Link from 'next/link';
import { AppShell } from '../../components/app-shell';

export default function DoctorToday() {
  return <AppShell role="doctor" title="Today"><div className="dashboard-grid"><section className="card schedule-card"><div className="section-title"><div><p className="eyebrow">CLINICAL WORKSPACE</p><h2>Today&apos;s schedule</h2></div><button className="button button-secondary">View calendar</button></div><div className="empty-pane"><span className="empty-icon">◷</span><h2>No appointments scheduled</h2><p>Appointments assigned to you will appear here.</p></div></section><aside className="doctor-side"><section className="stat-grid"><div className="stat-card"><small>APPOINTMENTS</small><strong>—</strong><span>No schedule data</span></div><div className="stat-card alert"><small>LAB RESULTS</small><strong>—</strong><span>No results to review</span></div></section><section className="card task-card"><div className="section-title"><h2>Needs attention</h2><Link href="/doctor/labs">Lab results</Link></div><div className="empty-pane"><p>Clinical follow-ups will appear here.</p></div></section></aside></div></AppShell>;
}
