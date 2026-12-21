'use client';

import Link from 'next/link';
import { ApiState, formatDate, StatusPill, useApiData, type ApiList } from '../../components/api-data';
import { AppShell } from '../../components/app-shell';
import type { Profile } from '../../lib/api';

type Appointment={id:string;starts_at:string;ends_at:string;status:string;reason:string|null};
type Prescription={id:string;status:string;created_at:string;version:number};
type Visit={id:string;branch_id:string;provider_id:string;status:string;started_at:string;closed_at:string|null};

export default function PatientHome() {
  const profile=useApiData<Profile>('/me');
  const appointments=useApiData<ApiList<Appointment>>('/appointments?upcoming=true');
  const prescriptions=useApiData<ApiList<Prescription>>('/prescriptions');
  const visits=useApiData<ApiList<Visit>>(profile.data?.patient_id?`/patients/${profile.data.patient_id}/visits`:'');
  const nextAppointment=appointments.data?.data.find(item=>['requested','confirmed','checked_in'].includes(item.status));
  const medications=prescriptions.data?.data.filter(item=>['issued','partially_dispensed'].includes(item.status))||[];

  return <AppShell role="patient" title="Overview" action={<Link className="button button-primary" href="/patient/appointments">+ Book appointment</Link>}>
    <div className="patient-grid">
      <section className="next-appointment card"><div className="card-kicker"><span className="calendar-icon">◷</span><div><p>YOUR NEXT APPOINTMENT</p></div></div>{appointments.loading?<ApiState loading/>:appointments.error?<ApiState error={appointments.error} onRetry={appointments.reload}/>:nextAppointment?<><div className="appointment-details"><div><span>◷</span><div><strong>{formatDate(nextAppointment.starts_at,true)}</strong><small>{nextAppointment.reason||'Appointment'}</small></div></div><StatusPill value={nextAppointment.status}/></div><Link className="text-link" href="/patient/appointments">Manage appointments →</Link></>:<div className="empty-pane"><h2>No upcoming appointments</h2><p>Book an appointment with an available provider.</p><Link className="button button-primary" href="/patient/appointments">Book an appointment</Link></div>}</section>
      <section className="health-snapshot card"><div className="section-title"><div><p className="eyebrow">YOUR HEALTH</p><h2>At a glance</h2></div><Link href="/patient/visits">Health record</Link></div><div className="snapshot-list">{!profile.data?.patient_id?<div className="api-state">Your patient record has not been linked yet. Ask your care facility to connect it to your account.</div>:<><div><span className="snapshot-icon teal">▤</span><div><strong>Visits</strong><small>{visits.loading?'Loading…':visits.error?'Unavailable':`${visits.data?.data.length||0} recorded visits`}</small></div><Link href="/patient/visits">View</Link></div><div><span className="snapshot-icon blue">◇</span><div><strong>Claims</strong><small>Follow submitted claim decisions</small></div><Link href="/patient/insurance">View</Link></div></>}</div></section>
      <section className="active-medications card"><div className="section-title"><div><p className="eyebrow">YOUR TREATMENT</p><h2>Active prescriptions</h2></div><Link href="/patient/medications">View all</Link></div>{prescriptions.loading?<ApiState loading/>:prescriptions.error?<ApiState error={prescriptions.error} onRetry={prescriptions.reload}/>:medications.length?<div className="api-record-list">{medications.slice(0,3).map(item=><div className="api-record" key={item.id}><div><strong>Prescription</strong><small>Issued {formatDate(item.created_at)}</small></div><StatusPill value={item.status}/></div>)}</div>:<div className="api-state">No active prescriptions are linked to your account.</div>}</section>
      <section className="patient-shortcuts"><Link href="/patient/appointments"><span>◷</span><strong>Appointments</strong><small>Book or manage visits</small></Link><Link href="/patient/visits"><span>▤</span><strong>Visit history</strong><small>Records and results</small></Link><Link href="/patient/medications"><span>⊞</span><strong>Medications</strong><small>Prescriptions and dispensing</small></Link></section>
      <section className="notice-card"><span>i</span><div><strong>Keep your details up to date</strong><p>Review your account details and patient record status.</p></div><Link href="/patient/profile">Review profile</Link></section>
    </div>
  </AppShell>;
}
