'use client';

import { useState } from 'react';
import { AppShell } from '../../../../components/app-shell';
import { StatusBadge } from '../../../../components/status-badge';

const appointments = [
  ['22', 'DEC', '10:30 AM', 'General consultation', 'Dr. David Otieno', 'Kisumu Main', 'confirmed'],
  ['08', 'DEC', '2:00 PM', 'Follow-up consultation', 'Dr. David Otieno', 'Kisumu Main', 'completed'],
  ['21', 'NOV', '11:15 AM', 'General consultation', 'Dr. Wangari Kimani', 'Kisumu Main', 'completed'],
];

export default function Appointments() {
  const [book, setBook] = useState(false); const [tab, setTab] = useState<'upcoming' | 'past'>('upcoming'); const [done, setDone] = useState(false);
  const current = appointments.filter((_, i) => tab === 'upcoming' ? i === 0 : i > 0);
  return <AppShell role="patient" title="Appointments" action={<button className="button button-primary" onClick={() => setBook(true)}>+ Book appointment</button>}>
    <div className="tab-list" role="tablist"><button className={tab === 'upcoming' ? 'active' : ''} onClick={() => setTab('upcoming')}>Upcoming <span>1</span></button><button className={tab === 'past' ? 'active' : ''} onClick={() => setTab('past')}>Past appointments</button></div>
    <section className="appointment-list">{current.map(([day, month, time, type, doctor, branch, status]) => <article className="appointment-row card" key={day}><div className="date-chip"><strong>{day}</strong><span>{month}</span></div><div className="appointment-main"><div className="row-heading"><h2>{type}</h2><StatusBadge status={status} /></div><p>◷ {time} <span>·</span> {doctor}</p><small>⌖ {branch} · Consultation room 4</small></div><button className="more-button" aria-label="Appointment options">•••</button></article>)}</section>
    {book && <div className="modal-overlay" role="dialog" aria-modal="true" aria-labelledby="book-title"><section className="booking-modal"><button className="modal-close" onClick={() => setBook(false)} aria-label="Close">×</button>{done ? <div className="confirmation"><span>✓</span><h2>Appointment requested</h2><p>Your request for a general consultation on Tuesday, 22 December at 10:30 AM has been received.</p><button className="button button-primary" onClick={() => { setBook(false); setDone(false); }}>Done</button></div> : <><p className="eyebrow">NEW APPOINTMENT · STEP 3 OF 3</p><h2 id="book-title">Choose a time</h2><p className="muted">Dr. David Otieno · Kisumu Main</p><div className="slot-day"><button>‹</button><strong>Tuesday, 22 December</strong><button>›</button></div><div className="slot-grid">{['09:00 AM', '09:30 AM', '10:00 AM', '10:30 AM', '11:00 AM', '11:30 AM', '2:00 PM', '2:30 PM'].map((time, i) => <button className={i === 3 ? 'selected' : ''} key={time}>{time}</button>)}</div><label className="reason-label">Reason for visit <span>required</span><textarea defaultValue="General consultation" rows={3} /></label><div className="modal-actions"><button className="button button-secondary" onClick={() => setBook(false)}>Cancel</button><button className="button button-primary" onClick={() => setDone(true)}>Request appointment</button></div></>}</section></div>}
  </AppShell>;
}
