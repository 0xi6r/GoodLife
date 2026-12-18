import Link from 'next/link';
import { AppShell } from '../../../components/app-shell';
import { StatusBadge } from '../../../components/status-badge';

const appointments = [
  ['09:00', 'Mary Atieno', 'Follow-up consultation', 'checked_in', 'MA'],
  ['10:30', 'Jane Wanjiru', 'General consultation', 'confirmed', 'JW'],
  ['11:15', 'Peter Okello', 'Diabetes review', 'confirmed', 'PO'],
  ['14:00', 'Amina Hassan', 'Follow-up consultation', 'requested', 'AH'],
];

export default function DoctorToday() {
  return <AppShell role="doctor" title="Today"><div className="dashboard-grid"><section className="card schedule-card"><div className="section-title"><div><p className="eyebrow">FRIDAY, 18 DECEMBER</p><h2>Today&apos;s schedule</h2></div><button className="button button-secondary">View calendar</button></div><div className="schedule-list">{appointments.map(([time, name, reason, status, initials]) => <div className="schedule-row" key={time}><time>{time}<small>AM</small></time><span className="timeline-dot" /><span className="patient-avatar">{initials}</span><div><Link href="/doctor/visits/visit-001"><strong>{name}</strong></Link><small>{reason}</small></div><StatusBadge status={status} /><Link href="/doctor/visits/visit-001" className="button button-small">{status === 'checked_in' ? 'Start visit' : 'View'}</Link></div>)}</div></section><aside className="doctor-side"><section className="stat-grid"><div className="stat-card"><small>APPOINTMENTS</small><strong>8</strong><span>4 remaining</span></div><div className="stat-card alert"><small>LAB RESULTS</small><strong>3</strong><span>Need review</span></div></section><section className="card task-card"><div className="section-title"><h2>Needs attention</h2><Link href="/doctor/labs">See all</Link></div><div className="task"><span className="task-icon warning">!</span><div><strong>Critical result</strong><small>Jane Wanjiru · Hb 6.8 g/dL</small></div><span>›</span></div><div className="task"><span className="task-icon teal">⌁</span><div><strong>Lab results ready</strong><small>2 results awaiting release</small></div><span>›</span></div><div className="task"><span className="task-icon blue">◷</span><div><strong>Appointment request</strong><small>Amina Hassan · 2:00 PM</small></div><span>›</span></div></section></aside></div></AppShell>;
}
