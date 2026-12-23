'use client';

import { useState } from 'react';
import { useRouter } from 'next/navigation';
import { ApiState, formatDate, StatusPill, useApiData, type ApiList } from './api-data';
import { apiRequest } from '../lib/api';

type Appointment={id:string;patient_id:string;patient_name:string;patient_mrn:string;provider_id:string;starts_at:string;ends_at:string;status:string;reason:string|null};

export function StaffAppointments({role}:{role:'doctor'|'nurse'}){
  const router=useRouter();
  const [filter,setFilter]=useState('');
  const [message,setMessage]=useState('');
  const [working,setWorking]=useState('');
  const {data,error,loading,reload}=useApiData<ApiList<Appointment>>(`/appointments${filter?`?status=${encodeURIComponent(filter)}`:''}`);

  async function transition(id:string,action:'confirm'|'check-in'|'no-show'){
    setWorking(id);setMessage('');
    try{await apiRequest(`/appointments/${id}/${action}`,{method:'POST'});reload()}
    catch(reason){setMessage(reason instanceof Error?reason.message:'Appointment could not be updated.')}
    finally{setWorking('')}
  }

  async function openVisit(item:Appointment){
    setWorking(item.id);setMessage('');
    try{const visit=await apiRequest<{id:string}>('/visits',{method:'POST',body:{patient_id:item.patient_id,appointment_id:item.id}});router.push(`/doctor/visits/${visit.id}`)}
    catch(reason){setMessage(reason instanceof Error?reason.message:'Visit could not be opened.')}
    finally{setWorking('')}
  }

  const items=data?.data||[];
  return <section className="card table-card">
    <div className="table-toolbar"><div><p className="eyebrow">FACILITY SCHEDULE</p><h2>{role==='doctor'?'Your appointments':'Appointments and arrivals'}</h2></div><label className="filter-field">Status<select value={filter} onChange={event=>setFilter(event.target.value)}><option value="">All statuses</option><option value="requested">Requested</option><option value="confirmed">Confirmed</option><option value="checked_in">Checked in</option><option value="completed">Completed</option></select></label></div>
    {message&&<div className="api-alert" role="alert">{message}</div>}
    <ApiState loading={loading} error={error} empty={!loading&&!error&&items.length===0} onRetry={reload}/>
    <div className="api-record-list">{items.map(item=><article className="api-record card" key={item.id}><div className="api-record-main"><div className="row-heading"><h3>{formatDate(item.starts_at,true)}</h3><StatusPill value={item.status}/></div><p>{item.patient_name} <span className="record-id">· {item.patient_mrn}</span></p><small>{item.reason||'No reason provided'}</small></div><div className="api-record-actions">{item.status==='requested'&&<button className="button button-secondary button-small" disabled={working===item.id} onClick={()=>transition(item.id,'confirm')}>Confirm</button>}{item.status==='confirmed'&&<button className="button button-secondary button-small" disabled={working===item.id} onClick={()=>transition(item.id,'check-in')}>Check in</button>}{item.status==='confirmed'&&<button className="button button-secondary button-small" disabled={working===item.id} onClick={()=>transition(item.id,'no-show')}>No show</button>}{role==='doctor'&&item.status==='checked_in'&&<button className="button button-primary button-small" disabled={working===item.id} onClick={()=>openVisit(item)}>{working===item.id?'Opening…':'Open visit'}</button>}</div></article>)}</div>
  </section>;
}
