'use client';

import { notFound } from 'next/navigation';
import { useState } from 'react';
import { ApiState, formatDate, StatusPill, useApiData, type ApiList } from '../../../components/api-data';
import { AppShell } from '../../../components/app-shell';
import { apiRequest } from '../../../lib/api';

type LabOrder={id:string;visit_id:string;patient_id:string;priority:string;status:string;created_at:string;version:number};
type Prescription={id:string;patient_id:string;prescriber_id:string;status:string;created_at:string;version:number};
type OrderDetail={id:string;status:string;items:Array<{id:string;name:string;status:string;result_value?:string|null;flag?:string|null;released_at?:string|null}>};
type RxDetail={id:string;status:string;items:Array<{id:string;drug:{name:string};dose:string;frequency:string;duration_days:number;quantity:number;quantity_dispensed:number}>};

export default function DoctorFeature({params}:{params:{screen:string}}){
  if(params.screen==='labs')return <DoctorLabs/>;
  if(params.screen==='prescriptions')return <DoctorPrescriptions/>;
  notFound();
}

function DoctorLabs(){
  const orders=useApiData<ApiList<LabOrder>>('/lab/orders');
  const [selected,setSelected]=useState('');
  const [message,setMessage]=useState('');
  const detail=useApiData<OrderDetail>(selected?`/lab/orders/${selected}`:'');
  async function release(){if(!selected)return;try{await apiRequest(`/lab/orders/${selected}/release`,{method:'POST'});setMessage('Results released to the patient.');orders.reload();detail.reload()}catch(error){setMessage(error instanceof Error?error.message:'Results could not be released.')}}
  return <AppShell role="doctor" title="Lab results"><div className="split-panel"><section className="card table-card"><h2>Laboratory orders</h2><ApiState loading={orders.loading} error={orders.error} empty={!orders.loading&&!orders.error&&!orders.data?.data.length} onRetry={orders.reload}/><div className="api-record-list">{(orders.data?.data||[]).map(order=><button className={`api-select-row ${selected===order.id?'selected':''}`} key={order.id} onClick={()=>setSelected(order.id)}><span><strong>{order.priority==='urgent'?'Urgent lab order':'Lab order'}</strong><small>{formatDate(order.created_at,true)} · {order.patient_id}</small></span><StatusPill value={order.status}/></button>)}</div></section><section className="card detail-panel"><h2>Result review</h2>{message&&<div className="api-alert" role="status">{message}</div>}{!selected?<p className="api-state">Select an order to review results.</p>:<><ApiState loading={detail.loading} error={detail.error} onRetry={detail.reload}/>{detail.data?.items.map(item=><div className="api-record" key={item.id}><div><strong>{item.name}</strong><small>{item.result_value||'Result not entered'} {item.flag&&`· ${item.flag}`}</small></div><StatusPill value={item.released_at?'released':item.status}/></div>)}{detail.data?.status==='resulted'&&<button className="button button-primary" onClick={release}>Release results</button>}</>}</section></div></AppShell>;
}

function DoctorPrescriptions(){
  const list=useApiData<ApiList<Prescription>>('/prescriptions');
  const [selected,setSelected]=useState('');
  const detail=useApiData<RxDetail>(selected?`/prescriptions/${selected}`:'');
  return <AppShell role="doctor" title="Prescriptions"><section className="card table-card"><h2>Issued prescriptions</h2><ApiState loading={list.loading} error={list.error} empty={!list.loading&&!list.error&&!list.data?.data.length} onRetry={list.reload}/><div className="api-record-list">{(list.data?.data||[]).map(item=><button className={`api-select-row ${selected===item.id?'selected':''}`} key={item.id} onClick={()=>setSelected(item.id)}><span><strong>Patient prescription</strong><small>{formatDate(item.created_at,true)} · {item.patient_id}</small></span><StatusPill value={item.status}/></button>)}</div>{selected&&<section className="inline-detail"><ApiState loading={detail.loading} error={detail.error} onRetry={detail.reload}/>{detail.data?.items.map(item=><article className="api-record card" key={item.id}><div><strong>{item.drug.name}</strong><small>{item.dose} · {item.frequency} · {item.duration_days} days</small><small>{item.quantity_dispensed} of {item.quantity} dispensed</small></div></article>)}</section>}</section></AppShell>;
}
