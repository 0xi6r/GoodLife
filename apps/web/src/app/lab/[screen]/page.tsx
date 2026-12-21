'use client';

import { notFound } from 'next/navigation';
import { useState } from 'react';
import { ApiState, formatDate, StatusPill, useApiData, type ApiList } from '../../../components/api-data';
import { AppShell } from '../../../components/app-shell';

type Order={id:string;patient_id:string;priority:string;status:string;created_at:string};
type Detail={id:string;patient_id:string;status:string;items:Array<{id:string;name:string;status:string;result_value:string|null;flag:string|null;released_at:string|null}>};

export default function LabScreen({params}:{params:{screen:string}}){if(params.screen!=='completed')notFound();return <CompletedOrders/>}
function CompletedOrders(){const all=useApiData<ApiList<Order>>('/lab/orders');const [selected,setSelected]=useState('');const detail=useApiData<Detail>(selected?`/lab/orders/${selected}`:'');const done=(all.data?.data||[]).filter(item=>['resulted','cancelled'].includes(item.status));return <AppShell role="lab" title="Completed orders"><div className="split-panel"><section className="card table-card"><h2>Resulted and cancelled</h2><ApiState loading={all.loading} error={all.error} empty={!all.loading&&!all.error&&!done.length} onRetry={all.reload}/>{done.map(item=><button className={`api-select-row ${selected===item.id?'selected':''}`} key={item.id} onClick={()=>setSelected(item.id)}><span><strong>{item.priority} order</strong><small>{formatDate(item.created_at,true)} · Patient {item.patient_id}</small></span><StatusPill value={item.status}/></button>)}</section><section className="card detail-panel"><h2>Results</h2>{!selected?<p className="api-state">Select a completed order.</p>:<><ApiState loading={detail.loading} error={detail.error}/>{detail.data?.items.map(item=><article className="api-record" key={item.id}><div><strong>{item.name}</strong><small>{item.result_value||'No value'}{item.flag?` · ${item.flag}`:''}</small></div><StatusPill value={item.released_at?'released':item.status}/></article>)}</>}</section></div></AppShell>}
