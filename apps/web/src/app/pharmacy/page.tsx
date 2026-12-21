'use client';

import { useState } from 'react';
import { ApiState, formatDate, StatusPill, useApiData, type ApiList } from '../../components/api-data';
import { AppShell } from '../../components/app-shell';
import { apiRequest } from '../../lib/api';

type Prescription={id:string;patient_id:string;prescriber_id:string;branch_id:string;status:string;created_at:string;version:number};
type Batch={batch_id:string;batch_no:string;expiry_date:string;quantity_on_hand:number};
type Item={id:string;drug:{id:string;name:string};dose:string;frequency:string;duration_days:number;quantity:number;quantity_dispensed:number;instructions:string|null;suggested_batches:Batch[]};
type Detail={id:string;status:string;version:number;patient:{id:string;full_name:string;age:number;sex:string}|null;warnings:Array<{severity:string;message:string}>;items:Item[]};
type DispenseInput={batchID:string;quantity:string;ack:string};

export default function PharmacyQueue(){
  const prescriptions=useApiData<ApiList<Prescription>>('/prescriptions?status=issued,partially_dispensed');
  const [selected,setSelected]=useState('');
  const [message,setMessage]=useState('');
  const [lines,setLines]=useState<Record<string,DispenseInput>>({});
  const detail=useApiData<Detail>(selected?`/prescriptions/${selected}`:'');

  async function dispense(){
    if(!detail.data)return;
    const payload=detail.data.items.map(item=>({item_id:item.id,batch_id:lines[item.id]?.batchID,quantity:Number(lines[item.id]?.quantity||0),warning_ack_note:lines[item.id]?.ack||''})).filter(item=>item.quantity>0);
    if(!payload.length){setMessage('Enter a quantity for at least one item.');return}
    try{await apiRequest(`/prescriptions/${selected}/dispense`,{method:'POST',headers:{'Idempotency-Key':crypto.randomUUID()},body:{lines:payload}});setMessage('Dispensing recorded and stock updated.');detail.reload();prescriptions.reload()}
    catch(error){setMessage(error instanceof Error?error.message:'Dispensing could not be recorded.')}
  }

  function changeLine(itemID:string,field:keyof DispenseInput,value:string){setLines(current=>{const line=current[itemID]??{batchID:'',quantity:'',ack:''};return{...current,[itemID]:{...line,[field]:value}}})}

  return <AppShell role="pharmacy" title="Prescription queue"><div className="split-panel"><section className="card table-card"><div className="table-toolbar"><div><p className="eyebrow">ACTIVE FACILITY</p><h2>Prescriptions to dispense</h2></div><button className="button button-secondary" onClick={prescriptions.reload}>Refresh</button></div><ApiState loading={prescriptions.loading} error={prescriptions.error} empty={!prescriptions.loading&&!prescriptions.error&&!prescriptions.data?.data.length} onRetry={prescriptions.reload}/><div className="api-record-list">{(prescriptions.data?.data||[]).map(item=><button className={`api-select-row ${selected===item.id?'selected':''}`} key={item.id} onClick={()=>{setSelected(item.id);setMessage('');setLines({})}}><span><strong>Prescription</strong><small>{formatDate(item.created_at,true)} · {item.patient_id}</small></span><StatusPill value={item.status}/></button>)}</div></section><section className="card detail-panel"><h2>Dispensing</h2>{message&&<div className="api-alert" role="status">{message}</div>}{!selected?<p className="api-state">Select a prescription to view the patient-safe dispensing details.</p>:<><ApiState loading={detail.loading} error={detail.error} onRetry={detail.reload}/>{detail.data&&<><div className="patient-header compact"><div><strong>{detail.data.patient?.full_name||'Patient'}</strong><small>{detail.data.patient?.sex||''} {detail.data.patient?.age?`· ${detail.data.patient.age} years`:''}</small></div><StatusPill value={detail.data.status}/></div>{detail.data.warnings.length>0&&<div className="api-alert"><strong>Warnings require acknowledgement.</strong><p>{detail.data.warnings.map(warning=>warning.message).join(' · ')}</p></div>}<div className="api-record-list">{detail.data.items.map(item=>{const remaining=item.quantity-item.quantity_dispensed;return <article className="inline-form" key={item.id}><h3>{item.drug.name}</h3><p>{item.dose} · {item.frequency} · {item.duration_days} days</p><p>{remaining} remaining of {item.quantity}</p>{remaining>0&&<div className="form-grid"><label className="form-field">Batch<select value={lines[item.id]?.batchID||''} onChange={event=>changeLine(item.id,'batchID',event.target.value)}><option value="">Select stock batch</option>{item.suggested_batches.map(batch=><option key={batch.batch_id} value={batch.batch_id}>{batch.batch_no} · expires {formatDate(batch.expiry_date)} · stock {batch.quantity_on_hand}</option>)}</select></label><label className="form-field">Quantity<input type="number" min="1" max={remaining} value={lines[item.id]?.quantity||''} onChange={event=>changeLine(item.id,'quantity',event.target.value)}/></label>{detail.data!.warnings.length>0&&<label className="form-field form-field-wide">Warning review note<input value={lines[item.id]?.ack||''} onChange={event=>changeLine(item.id,'ack',event.target.value)} placeholder="Confirm the warning review"/></label>}</div>}</article>})}</div><button className="button button-primary" onClick={dispense} disabled={detail.data.status==='dispensed'||detail.data.status==='cancelled'}>Record dispensing</button></>}</>}</section></div></AppShell>;
}
