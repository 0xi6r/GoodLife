'use client';

import { notFound } from 'next/navigation';
import { useState } from 'react';
import { ApiState, formatDate, StatusPill, useApiData, type ApiList } from '../../../components/api-data';
import { AppShell } from '../../../components/app-shell';
import { apiRequest } from '../../../lib/api';
import { RestockRequestForm } from '../../../components/restock-request-form';

type InventoryItem={id:string;drug_id:string;drug_name:string;generic_name:string;batch_no:string;expiry_date:string;quantity_on_hand:number;reorder_level:number};
type Alert={id:string;drug_name:string;batch_no:string;expiry_date:string;quantity_on_hand:number;reorder_level:number;kind:string};
type Drug={id:string;name:string;generic_name:string;form:string;strength:string|null};
type Restock={id:string;drug_name:string;requested_quantity:number;reason:string;status:string;created_at:string};

export default function PharmacyScreen({params}:{params:{screen:string}}){
  if(params.screen!=='inventory'&&params.screen!=='alerts')notFound();
  const alertsOnly=params.screen==='alerts';
  const [message,setMessage]=useState('');
  const [showReceive,setShowReceive]=useState(false);
  const [working,setWorking]=useState(false);
  const [drugQuery,setDrugQuery]=useState('');
  const [receiveDrugID,setReceiveDrugID]=useState('');
  const [catalogQuery,setCatalogQuery]=useState('');
  const path=alertsOnly?'/inventory/alerts':'/inventory';
  const inventory=useApiData<ApiList<InventoryItem|Alert>>(path);
  const drugLookup=drugQuery.split(' · ')[0].trim();
  const drugs=useApiData<ApiList<Drug>>(drugLookup.length>=2?`/drugs?q=${encodeURIComponent(drugLookup)}`:'/drugs');
  const catalogLookup=catalogQuery.trim();
  const catalog=useApiData<ApiList<Drug>>(catalogLookup.length>=2?`/drugs?q=${encodeURIComponent(catalogLookup)}`:'');
  const requests=useApiData<ApiList<Restock>>('/inventory/restock-requests');

  async function receive(event:React.FormEvent<HTMLFormElement>){event.preventDefault();if(!receiveDrugID){setMessage('Search and select a medicine from the facility catalog.');return}setWorking(true);setMessage('');const form=new FormData(event.currentTarget);try{await apiRequest('/inventory/receive',{method:'POST',body:{drug_id:receiveDrugID,batch_no:String(form.get('batch_no')),expiry_date:String(form.get('expiry_date')),quantity:Number(form.get('quantity')),reorder_level:Number(form.get('reorder_level'))}});setShowReceive(false);setDrugQuery('');setReceiveDrugID('');inventory.reload();setMessage('Stock receipt recorded.')}catch(error){setMessage(error instanceof Error?error.message:'Stock could not be received.')}finally{setWorking(false)}}
  async function adjust(item:InventoryItem|Alert){const delta=window.prompt(`Stock adjustment for ${item.drug_name}. Enter a positive or negative quantity:`);if(delta===null)return;const reason=window.prompt('Reason for adjustment (at least 5 characters):');if(reason===null)return;const amount=Number(delta);if(!Number.isInteger(amount)||amount===0){setMessage('Adjustment must be a non-zero whole number.');return}try{await apiRequest(`/inventory/${item.id}/adjust`,{method:'POST',body:{delta:amount,reason}});inventory.reload();setMessage('Inventory adjustment recorded.')}catch(error){setMessage(error instanceof Error?error.message:'Stock could not be adjusted.')}}

  const entries=inventory.data?.data||[];
  return <AppShell role="pharmacy" title={alertsOnly?'Inventory alerts':'Inventory'} action={!alertsOnly?<button className="button button-primary" onClick={()=>setShowReceive(true)}>+ Receive stock</button>:undefined}>
    <section className="card table-card"><div className="table-toolbar"><div><p className="eyebrow">FACILITY STOCK</p><h2>{alertsOnly?'Items requiring attention':'Medicine inventory'}</h2></div><button className="button button-secondary" onClick={inventory.reload}>Refresh</button></div>{message&&<div className="api-alert" role="status">{message}</div>}<ApiState loading={inventory.loading} error={inventory.error} empty={!inventory.loading&&!inventory.error&&!entries.length} onRetry={inventory.reload}/><div className="table-scroll"><table className="data-table"><thead><tr><th>Medicine</th><th>Batch</th><th>Expiry</th><th>On hand</th><th>Reorder level</th>{alertsOnly&&<th>Alert</th>}<th>Action</th></tr></thead><tbody>{entries.map(entry=><tr key={entry.id}><td><strong>{entry.drug_name}</strong>{'generic_name'in entry&&<small>{entry.generic_name}</small>}</td><td>{entry.batch_no}</td><td>{formatDate(entry.expiry_date)}</td><td>{entry.quantity_on_hand}</td><td>{entry.reorder_level}</td>{alertsOnly&&<td>{'kind'in entry?entry.kind:'—'}</td>}<td><button className="button button-secondary button-small" onClick={()=>adjust(entry)}>Adjust</button></td></tr>)}</tbody></table></div></section>
    <details className="card pharmacy-catalog"><summary>Facility medicine catalog</summary><label className="form-field">Search medicines<input value={catalogQuery} onChange={event=>setCatalogQuery(event.target.value)} placeholder="Name or generic name"/></label><ApiState loading={catalog.loading} error={catalog.error} empty={catalogLookup.length>=2&&!catalog.loading&&!catalog.error&&!catalog.data?.data.length} onRetry={catalog.reload}/><div className="catalog-drug-list">{(catalog.data?.data||[]).map(drug=><div key={drug.id}><strong>{drug.name}</strong><span>{drug.generic_name} · {drug.form} {drug.strength||''}</span></div>)}</div></details>
    <RestockRequestForm drugs={drugs.data?.data||[]} onRequested={requests.reload}/>
    <section className="card table-card"><div className="table-toolbar"><h2>My restock requests</h2><button className="button button-secondary button-small" onClick={requests.reload}>Refresh</button></div><ApiState loading={requests.loading} error={requests.error} empty={!requests.loading&&!requests.error&&!requests.data?.data.length} onRetry={requests.reload}/><div className="api-record-list">{(requests.data?.data||[]).map(item=><article className="api-record" key={item.id}><div><strong>{item.drug_name} · {item.requested_quantity}</strong><small>{formatDate(item.created_at,true)}</small><small>{item.reason}</small></div><StatusPill value={item.status}/></article>)}</div></section>
    {showReceive&&<div className="modal-overlay" role="dialog" aria-modal="true" aria-labelledby="receive-title"><section className="booking-modal"><button className="modal-close" onClick={()=>setShowReceive(false)} aria-label="Close">×</button><h2 id="receive-title">Receive stock</h2>{drugs.error&&<ApiState error={drugs.error} onRetry={drugs.reload}/>}<form className="api-form" onSubmit={receive}><label className="form-field">Medicine<input list="pharmacy-medicine-options" value={drugQuery} onChange={event=>{const value=event.target.value;setDrugQuery(value);setReceiveDrugID((drugs.data?.data||[]).find(drug=>`${drug.name} · ${drug.generic_name} ${drug.strength||''}`===value)?.id||'')}} placeholder="Search facility medicines" required/><datalist id="pharmacy-medicine-options">{(drugs.data?.data||[]).map(drug=><option key={drug.id} value={`${drug.name} · ${drug.generic_name} ${drug.strength||''}`}/>)}</datalist></label><div className="form-grid"><label className="form-field">Batch number<input name="batch_no" required/></label><label className="form-field">Expiry date<input name="expiry_date" type="date" required min={new Date().toISOString().slice(0,10)}/></label><label className="form-field">Quantity<input name="quantity" type="number" min="1" required/></label><label className="form-field">Reorder level<input name="reorder_level" type="number" min="0" defaultValue="0" required/></label></div><div className="modal-actions"><button type="button" className="button button-secondary" onClick={()=>{setShowReceive(false);setDrugQuery('');setReceiveDrugID('')}}>Cancel</button><button className="button button-primary" disabled={working}>{working?'Saving…':'Receive stock'}</button></div></form></section></div>}
  </AppShell>;
}
