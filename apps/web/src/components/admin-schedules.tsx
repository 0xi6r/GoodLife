'use client';

import { useState } from 'react';
import { ApiState, useApiData, type ApiList } from './api-data';
import { AppShell } from './app-shell';
import { apiRequest } from '../lib/api';

type Branch={id:string;name:string;active:boolean};
type Doctor={id:string;full_name:string;role:string;status:string;branch_ids:string[]};
type Schedule={id:string;provider_id:string;provider_name:string;branch_id:string;weekday:number;start_time:string;end_time:string;slot_minutes:number};
const weekdays=['Sunday','Monday','Tuesday','Wednesday','Thursday','Friday','Saturday'];

export function AdminSchedules(){
  const branches=useApiData<ApiList<Branch>>('/branches');
  const doctors=useApiData<ApiList<Doctor>>('/users');
  const [branchID,setBranchID]=useState('');const [providerID,setProviderID]=useState('');const [days,setDays]=useState<number[]>([]);const [start,setStart]=useState('09:00');const [end,setEnd]=useState('17:00');const [minutes,setMinutes]=useState(20);const [message,setMessage]=useState('');const [saving,setSaving]=useState(false);
  const selectedBranch=branchID||branches.data?.data.find(item=>item.active)?.id||'';
  const schedules=useApiData<ApiList<Schedule>>(selectedBranch?`/provider-schedules?branch_id=${encodeURIComponent(selectedBranch)}`:'');
  const availableDoctors=(doctors.data?.data||[]).filter(item=>item.role==='doctor'&&item.status==='active'&&item.branch_ids.includes(selectedBranch));
  async function add(event:React.FormEvent<HTMLFormElement>){event.preventDefault();setSaving(true);setMessage('');try{const result=await apiRequest<{created:number}>('/provider-schedules',{method:'POST',body:{provider_id:providerID,branch_id:selectedBranch,weekdays:days,start_time:start,end_time:end,slot_minutes:minutes}});schedules.reload();setDays([]);setMessage(result.created?`Appointment hours added for ${result.created} day${result.created===1?'':'s'}.`:'These hours already exist.')}catch(error){setMessage(error instanceof Error?error.message:'Appointment hours could not be saved.')}finally{setSaving(false)}}
  async function remove(item:Schedule){try{await apiRequest(`/provider-schedules/${item.id}`,{method:'DELETE'});schedules.reload();setMessage('Appointment hours removed.')}catch(error){setMessage(error instanceof Error?error.message:'Hours could not be removed.')}}
  function toggleDay(day:number){setDays(current=>current.includes(day)?current.filter(item=>item!==day):current.concat(day).sort((a,b)=>a-b))}
  return <AppShell role="admin" title="Appointment hours"><div className="admin-schedule-layout">
    <section className="card table-card admin-schedule-form"><div className="table-toolbar"><h2>Set weekly hours</h2></div>{(branches.error||doctors.error)&&<ApiState error={branches.error||doctors.error} onRetry={()=>{branches.reload();doctors.reload()}}/>}<form className="api-form" onSubmit={add}>
      <label className="form-field">Facility<select value={selectedBranch} onChange={event=>{setBranchID(event.target.value);setProviderID('')}} required><option value="">Choose a facility</option>{(branches.data?.data||[]).filter(item=>item.active).map(item=><option key={item.id} value={item.id}>{item.name}</option>)}</select></label>
      <label className="form-field">Doctor<select value={providerID} onChange={event=>setProviderID(event.target.value)} required disabled={!selectedBranch}><option value="">Choose a doctor</option>{availableDoctors.map(item=><option key={item.id} value={item.id}>{item.full_name}</option>)}</select></label>
      {selectedBranch&&availableDoctors.length===0&&<p className="muted">No active doctors are assigned to this facility. Assign a doctor in User management first.</p>}
      <fieldset className="schedule-weekdays"><legend>Days</legend>{weekdays.map((day,index)=><label key={day}><input type="checkbox" checked={days.includes(index)} onChange={()=>toggleDay(index)}/>{day}</label>)}</fieldset>
      <div className="form-grid"><label className="form-field">Opens<input type="time" value={start} onChange={event=>setStart(event.target.value)} required/></label><label className="form-field">Closes<input type="time" value={end} onChange={event=>setEnd(event.target.value)} required/></label><label className="form-field">Appointment length<select value={minutes} onChange={event=>setMinutes(Number(event.target.value))}>{[10,15,20,30,45,60].map(value=><option key={value} value={value}>{value} minutes</option>)}</select></label></div>
      {message&&<div className="api-alert" role="status">{message}</div>}<button className="button button-primary" disabled={saving||!providerID||days.length===0}>{saving?'Saving…':'Add hours'}</button>
    </form></section>
    <section className="card table-card"><div className="table-toolbar"><div><h2>Weekly schedule</h2><p className="muted">{branches.data?.data.find(item=>item.id===selectedBranch)?.name||'Select a facility'}</p></div><button className="button button-secondary button-small" onClick={schedules.reload} disabled={!selectedBranch}>Refresh</button></div><ApiState loading={schedules.loading} error={schedules.error} empty={!schedules.loading&&!schedules.error&&!schedules.data?.data.length} onRetry={schedules.reload}/><div className="table-scroll"><table className="data-table"><thead><tr><th>Doctor</th><th>Day</th><th>Hours</th><th>Slot</th><th></th></tr></thead><tbody>{(schedules.data?.data||[]).map(item=><tr key={item.id}><td>{item.provider_name}</td><td>{weekdays[item.weekday]}</td><td>{item.start_time}–{item.end_time}</td><td>{item.slot_minutes} min</td><td><button className="button button-secondary button-small" onClick={()=>remove(item)}>Remove</button></td></tr>)}</tbody></table></div></section>
  </div></AppShell>;
}
