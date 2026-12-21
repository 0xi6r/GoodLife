'use client';

import { notFound } from 'next/navigation';
import { AppShell } from '../../../components/app-shell';
import { ApiState, formatDate, StatusPill, useApiData, type ApiList } from '../../../components/api-data';
import { ProfilePhotoManager } from '../../../components/profile-photo';
import type { Profile } from '../../../lib/api';

type Visit={id:string;branch_id:string;provider_id:string;status:string;started_at:string;closed_at:string|null};
type Prescription={id:string;status:string;prescriber_id:string;created_at:string;version:number};
type Claim={id:string;visit_id:string;status:string;total_minor:number;currency:string;created_at:string;rejection_reason:string|null};

const pages:Record<string,{title:string;description:string}>={
  visits:{title:'Visit history',description:'Your recorded visits and care history.'},
  medications:{title:'Medications',description:'Prescriptions connected to your patient record.'},
  insurance:{title:'Insurance & claims',description:'Follow the status of claims submitted for your care.'},
  profile:{title:'Your profile',description:'Your sign-in account details and linked patient record.'},
};

export default function PatientFeature({params}:{params:{screen:string}}){
  const screen=params.screen;
  const page=pages[screen];
  const profile=useApiData<Profile>('/me');
  const visitPath=profile.data?.patient_id?`/patients/${profile.data.patient_id}/visits`:'';
  const visits=useApiData<ApiList<Visit>>(visitPath);
  const prescriptions=useApiData<ApiList<Prescription>>('/prescriptions');
  const claims=useApiData<ApiList<Claim>>('/claims');
  if(!page)notFound();
  const records=screen==='visits'?visits:screen==='medications'?prescriptions:claims;
  const loading=screen==='visits'?visits.loading:screen==='medications'?prescriptions.loading:claims.loading;
  const error=screen==='visits'?visits.error:screen==='medications'?prescriptions.error:claims.error;
  const reload=screen==='visits'?visits.reload:screen==='medications'?prescriptions.reload:claims.reload;
  const list=records.data?.data||[];
  return <AppShell role="patient" title={page.title}><section className="card table-card"><p className="muted">{page.description}</p>
    {screen==='profile'?<ProfileCard profile={profile.data} loading={profile.loading} error={profile.error} onRetry={profile.reload}/>:<>
      {!profile.data?.patient_id&&screen==='visits'&&<div className="api-alert">Your account is not linked to a patient record yet. Ask your care facility to link it.</div>}
      <ApiState loading={loading} error={error} empty={!loading&&!error&&list.length===0} onRetry={reload}/>
      {screen==='visits'&&<div className="api-record-list">{(visits.data?.data||[]).map(item=><article className="api-record card" key={item.id}><div><strong>Visit · {formatDate(item.started_at,true)}</strong><small>Provider record · {item.provider_id}</small>{item.closed_at&&<small>Closed {formatDate(item.closed_at,true)}</small>}</div><StatusPill value={item.status}/></article>)}</div>}
      {screen==='medications'&&<div className="api-record-list">{(prescriptions.data?.data||[]).map(item=><article className="api-record card" key={item.id}><div><strong>Prescription</strong><small>Issued {formatDate(item.created_at)} · {item.id}</small></div><StatusPill value={item.status}/></article>)}</div>}
      {screen==='insurance'&&<div className="api-record-list">{(claims.data?.data||[]).map(item=><article className="api-record card" key={item.id}><div><strong>Claim · {item.currency} {(item.total_minor/100).toFixed(2)}</strong><small>Created {formatDate(item.created_at)} · Visit {item.visit_id}</small>{item.rejection_reason&&<small>Decision note: {item.rejection_reason}</small>}</div><StatusPill value={item.status}/></article>)}</div>}
    </>}
  </section></AppShell>;
}

function ProfileCard({profile,loading,error,onRetry}:{profile:Profile|null;loading:boolean;error:string;onRetry:()=>void}){
  return <div className="api-record-list"><ApiState loading={loading} error={error} onRetry={onRetry}/>{profile&&<><ProfilePhotoManager profile={profile} onUpdated={onRetry}/><div className="profile-row"><span>Full name</span><strong>{profile.full_name}</strong></div><div className="profile-row"><span>Email</span><strong>{profile.email}</strong></div><div className="profile-row"><span>Patient record</span><strong>{profile.patient_id?'Linked':'Not linked'}</strong></div><p className="muted">Contact your care facility to update patient-record demographics or link a medical record.</p></>}</div>;
}
