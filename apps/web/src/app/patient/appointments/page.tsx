'use client';

import { useEffect, useMemo, useRef, useState } from 'react';
import { ApiState, formatDate, StatusPill, useApiData, type ApiList } from '../../../components/api-data';
import { AppShell } from '../../../components/app-shell';
import { apiRequest, type Profile } from '../../../lib/api';

type Appointment = { id:string; provider_id:string; branch_id:string; starts_at:string; ends_at:string; status:string; reason:string|null };
type Facility = { id:string; name:string; timezone:string };
type Provider = { id:string; full_name:string; branch_id:string; branch_name:string };
type Slot = { starts_at:string; ends_at:string };

export default function Appointments() {
  const [tab,setTab]=useState<'upcoming'|'past'>('upcoming');
  const [open,setOpen]=useState(false);
  const [branchID,setBranchID]=useState('');
  const [providerID,setProviderID]=useState('');
  const [date,setDate]=useState(new Date(Date.now()+86400000).toISOString().slice(0,10));
  const [reason,setReason]=useState('');
  const [firstName,setFirstName]=useState('');const [lastName,setLastName]=useState('');const [dob,setDob]=useState('');const [sex,setSex]=useState('');const [phone,setPhone]=useState('');
  const [selectedSlot,setSelectedSlot]=useState('');
  const [message,setMessage]=useState('');
  const [saving,setSaving]=useState(false);
  const [slots,setSlots]=useState<Slot[]>([]);
  const [slotError,setSlotError]=useState('');
  const prefilledProfile=useRef('');
  const path=tab==='upcoming'?'/appointments?upcoming=true':'/appointments';
  const appointments=useApiData<ApiList<Appointment>>(path);
  const profile=useApiData<Profile>('/me');
  const facilities=useApiData<ApiList<Facility>>('/facilities');
  const providers=useApiData<ApiList<Provider>>(branchID?`/providers?branch_id=${encodeURIComponent(branchID)}`:'/providers?branch_id=00000000-0000-0000-0000-000000000000');

  const shownAppointments=useMemo(()=>{
    const items=appointments.data?.data||[];
    if(tab==='upcoming') return items;
    return items.filter(item=>new Date(item.starts_at).getTime()<Date.now()||['completed','cancelled','no_show'].includes(item.status));
  },[appointments.data,tab]);

  useEffect(()=>{
    if(!open||!branchID||!providerID||!date){setSlots([]);return}
    let active=true;setSlotError('');setSelectedSlot('');
    const query=new URLSearchParams({branch_id:branchID,from:date,to:date});
    apiRequest<ApiList<Slot>>(`/providers/${providerID}/availability?${query}`)
      .then(result=>{if(active)setSlots(result.data)})
      .catch(error=>{if(active)setSlotError(error instanceof Error?error.message:'Availability could not be loaded.')});
    return()=>{active=false};
  },[open,branchID,providerID,date]);

  useEffect(()=>{if(!branchID&&facilities.data?.data.length)setBranchID(facilities.data.data[0].id)},[facilities.data,branchID]);

  useEffect(()=>{
    if(!profile.data||profile.data.patient_id||prefilledProfile.current===profile.data.id)return;
    prefilledProfile.current=profile.data.id;
    const name=profile.data.full_name.trim().split(/\s+/);
    setFirstName(name.shift()||'');
    setLastName(name.join(' '));
    setPhone(profile.data.phone||'');
    setDob(profile.data.date_of_birth||'');
    setSex(profile.data.sex||'');
  },[profile.data]);

  async function book(){
    setMessage('');
    if(!profile.data?.patient_id){
      const missing=[!firstName.trim()&&!lastName.trim()?'name':!firstName.trim()?'first name':!lastName.trim()?'last name':'',!dob?'date of birth':'',!sex?'sex':''].filter(Boolean);
      if(missing.length){setMessage(`Add your ${missing.join(', ')} to create your patient record.`);return}
    }
    if(!providerID||!selectedSlot){setMessage('Choose a provider and an available time.');return}
    setSaving(true);
    try{await apiRequest('/appointments',{method:'POST',body:{provider_id:providerID,branch_id:branchID,starts_at:selectedSlot,reason:reason.trim(),...(!profile.data?.patient_id?{patient_profile:{first_name:firstName.trim(),last_name:lastName.trim(),dob,sex,phone:phone.trim()}}:{})}});setOpen(false);setReason('');setSelectedSlot('');profile.reload();appointments.reload()}
    catch(error){setMessage(error instanceof Error?error.message:'The appointment could not be booked.')}
    finally{setSaving(false)}
  }

  async function cancel(id:string){
    const cancellationReason=window.prompt('Reason for cancelling this appointment:');
    if(cancellationReason===null)return;
    try{await apiRequest(`/appointments/${id}/cancel`,{method:'POST',body:{reason:cancellationReason}});appointments.reload()}
    catch(error){setMessage(error instanceof Error?error.message:'The appointment could not be cancelled.')}
  }

  return <AppShell role="patient" title="Appointments" action={<button className="button button-primary" onClick={()=>{setMessage('');setOpen(true)}}>+ Book appointment</button>}>
    <div className="tab-list" role="tablist"><button className={tab==='upcoming'?'active':''} onClick={()=>setTab('upcoming')}>Upcoming</button><button className={tab==='past'?'active':''} onClick={()=>setTab('past')}>Past appointments</button></div>
    {message&&<div className="api-alert" role="alert">{message}</div>}
    {profile.error&&<ApiState error={profile.error} onRetry={profile.reload}/>}
    <ApiState loading={appointments.loading} error={appointments.error} empty={!appointments.loading&&!appointments.error&&shownAppointments.length===0} onRetry={appointments.reload}/>
    <section className="appointment-list">{shownAppointments.map(item=><article className="appointment-row card" key={item.id}><div className="appointment-main"><div className="row-heading"><h2>Appointment</h2><StatusPill value={item.status}/></div><p>{formatDate(item.starts_at,true)} <span>·</span> Facility appointment</p><small>{item.reason||'No reason provided'}</small></div>{['requested','confirmed'].includes(item.status)&&<button className="button button-secondary button-small" onClick={()=>cancel(item.id)}>Cancel</button>}</article>)}</section>
    {open&&<div className="modal-overlay" role="dialog" aria-modal="true" aria-labelledby="book-title"><section className="booking-modal"><button className="modal-close" onClick={()=>setOpen(false)} aria-label="Close">×</button><p className="eyebrow">NEW APPOINTMENT</p><h2 id="book-title">Request an appointment</h2>
      {message&&<div className="api-alert" role="alert">{message}</div>}
      <label className="form-field">Facility<select value={branchID} onChange={event=>{setBranchID(event.target.value);setProviderID('')}}><option value="">Choose a facility</option>{(facilities.data?.data||[]).map(item=><option key={item.id} value={item.id}>{item.name}</option>)}</select></label>
      {profile.loading&&<ApiState loading/>}{profile.error&&<ApiState error={profile.error} onRetry={profile.reload}/>}
      {!profile.loading&&!profile.error&&!profile.data?.patient_id&&<><p className="patient-record-intro">Add a few details to create your patient record with this booking.</p><div className="form-grid"><label className="form-field">First name<input autoComplete="given-name" value={firstName} onChange={event=>setFirstName(event.target.value)} required/></label><label className="form-field">Last name<input autoComplete="family-name" value={lastName} onChange={event=>setLastName(event.target.value)} required/></label><label className="form-field">Date of birth<input type="date" max={new Date().toISOString().slice(0,10)} value={dob} onChange={event=>setDob(event.target.value)} required/></label><label className="form-field">Sex<select value={sex} onChange={event=>setSex(event.target.value)} required><option value="">Select</option><option value="F">Female</option><option value="M">Male</option><option value="O">Another / unspecified</option></select></label><label className="form-field form-field-wide">Phone<input type="tel" autoComplete="tel" value={phone} onChange={event=>setPhone(event.target.value)}/></label></div></>}
      <label className="form-field">Doctor<select value={providerID} onChange={event=>setProviderID(event.target.value)} disabled={!branchID||providers.loading}><option value="">Choose a doctor</option>{(providers.data?.data||[]).map(item=><option key={item.id} value={item.id}>{item.full_name}</option>)}</select></label>
      <p className="muted">Choose the doctor you would like to see. Only doctors with appointment times at this facility are listed.</p>
      <label className="form-field">Date<input type="date" value={date} min={new Date().toISOString().slice(0,10)} onChange={event=>setDate(event.target.value)}/></label>
      <label className="reason-label">Reason for visit<textarea value={reason} onChange={event=>setReason(event.target.value)} placeholder="What would you like help with?" rows={3}/></label>
      {(facilities.error||providers.error||slotError)&&<div className="api-alert" role="alert">{facilities.error||providers.error||slotError}</div>}
      {providers.data&&providers.data.data.length===0&&branchID&&<div className="api-state">No doctors have appointment times at this facility yet. Please choose another facility or contact this facility.</div>}
      <div className="slot-grid">{slots.map(slot=><button type="button" className={selectedSlot===slot.starts_at?'selected':''} key={slot.starts_at} onClick={()=>setSelectedSlot(slot.starts_at)}>{new Intl.DateTimeFormat(undefined,{hour:'numeric',minute:'2-digit'}).format(new Date(slot.starts_at))}</button>)}</div>
      {providerID&&slots.length===0&&!slotError&&<p className="muted">No available times for this date. Try another date.</p>}
      <div className="modal-actions"><button className="button button-secondary" onClick={()=>setOpen(false)}>Close</button><button className="button button-primary" onClick={book} disabled={saving||!selectedSlot}>{saving?'Booking…':'Request appointment'}</button></div>
    </section></div>}
  </AppShell>;
}
