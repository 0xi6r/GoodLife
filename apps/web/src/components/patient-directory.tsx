'use client';

import { useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import { ApiState, formatDate, useApiData, type ApiList } from './api-data';
import { AppShell, type Role } from './app-shell';
import { apiRequest } from '../lib/api';

type Patient={id:string;mrn:string;first_name:string;last_name:string;date_of_birth:string;sex:string;phone:string|null};

export function PatientDirectory({role}:{role:'doctor'|'nurse'}){
  const [query,setQuery]=useState('');
  const [search,setSearch]=useState('');
  const [message,setMessage]=useState('');
  const [showCreate,setShowCreate]=useState(false);
  const [working,setWorking]=useState('');
  const router=useRouter();
  useEffect(()=>{const timer=setTimeout(()=>setSearch(query.trim()),250);return()=>clearTimeout(timer)},[query]);
  const result=useApiData<ApiList<Patient>>(search.length>=3?`/patients?q=${encodeURIComponent(search)}`:'');

  async function createPatient(event:React.FormEvent<HTMLFormElement>){
    event.preventDefault();setMessage('');setWorking('create');
    const form=new FormData(event.currentTarget);
    try{
      const created=await apiRequest<Patient>('/patients',{method:'POST',body:{first_name:String(form.get('first_name')),last_name:String(form.get('last_name')),dob:String(form.get('dob')),sex:String(form.get('sex')),phone:String(form.get('phone')||''),address:String(form.get('address')||'')}});
      setShowCreate(false);setQuery(`${created.first_name} ${created.last_name}`);result.reload();
    }catch(error){setMessage(error instanceof Error?error.message:'The patient record could not be created.')}
    finally{setWorking('')}
  }

  async function openVisit(patient:Patient){
    setWorking(patient.id);setMessage('');
    try{const visit=await apiRequest<{id:string}>('/visits',{method:'POST',body:{patient_id:patient.id}});router.push(`/doctor/visits/${visit.id}`)}
    catch(error){setMessage(error instanceof Error?error.message:'The visit could not be opened.')}
    finally{setWorking('')}
  }

  const patients=result.data?.data||[];
  return <AppShell role={role} title="Patients" action={<button className="button button-primary" onClick={()=>setShowCreate(true)}>+ Register patient</button>}>
    <section className="card table-card"><div className="table-toolbar"><div className="search-box"><span>⌕</span><input aria-label="Search patients" placeholder="Search by name, record number, or phone" value={query} onChange={event=>setQuery(event.target.value)}/></div></div>
      {message&&<div className="api-alert" role="alert">{message}</div>}
      {search.length<3?<div className="api-state">Enter at least three characters to search patient records.</div>:<><ApiState loading={result.loading} error={result.error} empty={!result.loading&&!result.error&&patients.length===0} onRetry={result.reload}/><div className="table-scroll"><table className="data-table"><thead><tr><th>Patient</th><th>Record number</th><th>Date of birth</th><th>Phone</th><th>Action</th></tr></thead><tbody>{patients.map(patient=><tr key={patient.id}><td><strong>{patient.first_name} {patient.last_name}</strong></td><td>{patient.mrn}</td><td>{formatDate(patient.date_of_birth)}</td><td>{patient.phone||'—'}</td><td>{role==='doctor'&&<button className="button button-primary button-small" onClick={()=>openVisit(patient)} disabled={working===patient.id}>{working===patient.id?'Opening…':'Start visit'}</button>}</td></tr>)}</tbody></table></div></>}
    </section>
    {showCreate&&<div className="modal-overlay" role="dialog" aria-modal="true" aria-labelledby="new-patient-title"><section className="booking-modal"><button className="modal-close" onClick={()=>setShowCreate(false)} aria-label="Close">×</button><p className="eyebrow">PATIENT RECORD</p><h2 id="new-patient-title">Register patient</h2>{message&&<div className="api-alert" role="alert">{message}</div>}<form className="api-form" onSubmit={createPatient}><div className="form-grid"><label className="form-field">First name<input name="first_name" required/></label><label className="form-field">Last name<input name="last_name" required/></label><label className="form-field">Date of birth<input name="dob" type="date" required max={new Date().toISOString().slice(0,10)}/></label><label className="form-field">Sex<select name="sex" required><option value="">Select</option><option value="F">Female</option><option value="M">Male</option><option value="O">Other</option></select></label><label className="form-field">Phone<input name="phone" type="tel"/></label><label className="form-field">Address<input name="address"/></label></div><div className="modal-actions"><button type="button" className="button button-secondary" onClick={()=>setShowCreate(false)}>Cancel</button><button className="button button-primary" disabled={working==='create'}>{working==='create'?'Saving…':'Create record'}</button></div></form></section></div>}
  </AppShell>;
}
