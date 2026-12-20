'use client';

import { useState } from 'react';
import { AppShell } from '../../../components/app-shell';

export default function Appointments() {
  const [book, setBook] = useState(false);
  const [tab, setTab] = useState<'upcoming' | 'past'>('upcoming');
  return <AppShell role="patient" title="Appointments" action={<button className="button button-primary" onClick={() => setBook(true)}>+ Book appointment</button>}>
    <div className="tab-list" role="tablist"><button className={tab === 'upcoming' ? 'active' : ''} onClick={() => setTab('upcoming')}>Upcoming</button><button className={tab === 'past' ? 'active' : ''} onClick={() => setTab('past')}>Past appointments</button></div>
    <section className="appointment-list"><div className="empty-pane card"><span className="empty-icon">◷</span><h2>No {tab} appointments</h2><p>{tab === 'upcoming' ? 'Appointments will appear here after they are booked.' : 'Completed appointments will appear here.'}</p>{tab === 'upcoming' && <button className="button button-primary" onClick={() => setBook(true)}>Book an appointment</button>}</div></section>
    {book && <div className="modal-overlay" role="dialog" aria-modal="true" aria-labelledby="book-title"><section className="booking-modal"><button className="modal-close" onClick={() => setBook(false)} aria-label="Close">×</button><p className="eyebrow">NEW APPOINTMENT</p><h2 id="book-title">Request an appointment</h2><p className="muted">Select your preferred care team and availability when facility scheduling is connected.</p><label className="reason-label">Reason for visit <span>required</span><textarea placeholder="Tell us what you would like help with" rows={3} /></label><div className="availability-empty"><span>◷</span><p>Available providers and appointment times will appear here.</p></div><div className="modal-actions"><button className="button button-secondary" onClick={() => setBook(false)}>Close</button><button className="button button-primary" disabled>Continue</button></div></section></div>}
  </AppShell>;
}
