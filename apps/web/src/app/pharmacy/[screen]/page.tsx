'use client';

import { notFound } from 'next/navigation';
import { useState } from 'react';
import { ApiState, formatDate, useApiData, type ApiList } from '../../../components/api-data';
import { AppShell } from '../../../components/app-shell';
import { apiRequest } from '../../../lib/api';

type InventoryItem={id:string;drug_id:string;drug_name:string;generic_name:string;batch_no:string;expiry_date:string;quantity_on_hand:number;reorder_level:number};
type Alert={id:string;drug_name:string;batch_no:string;expiry_date:string;quantity_on_hand:number;reorder_level:number;kind:string};
type Drug={id:string;name:string;generic_name:string;form:string;strength:string|null};

export default function PharmacyScreen({params}:{params:{screen:string}}){
  if(params.screen!=='inventory'&&params.screen!=='alerts')notFound();
  const alertsOnly=params.screen==='alerts';
  const [message,setMessage]=useState('');
  const [showReceive,setShowReceive]=useState(false);
  const [working,setWorking]=useState(false);
  const path=alertsOnly?'/inventory/alerts':'/inventory';
  const inventory=useApiData<ApiList<InventoryItem|Alert>>(path);
  const drugs=useApiData<ApiList<Drug>>('/drugs');

  async function receive(event:React.FormEvent<HTMLFormElement>){event.preventDefault();setWorking(true);setMessage('');const form=new FormData(event.currentTarget);try{await apiRequest('/inventory/receive',{method:'POST',body:{drug_id:String(form.get('drug_id')),batch_no:String(form.get('batch_no')),expiry_date:String(form.get('expiry_date')),quantity:Number(form.get('quantity')),reorder_level:Number(form.get('reorder_level'))}});setShowReceive(false);inventory.reload();setMessage('Stock receipt recorded.')}catch(error){setMessage(error instanceof Error?error.message:'Stock could not be received.')}finally{setWorking(false)}}
  async function adjust(item:InventoryItem|Alert){const delta=window.prompt(`Stock adjustment for ${item.drug_name}. Enter a positive or negative quantity:`);if(delta===null)return;const reason=window.prompt('Reason for adjustment (at least 5 characters):');if(reason===null)return;const amount=Number(delta);if(!Number.isInteger(amount)||amount===0){setMessage('Adjustment must be a non-zero whole number.');return}try{await apiRequest(`/inventory/${item.id}/adjust`,{method:'POST',body:{delta:amount,reason}});inventory.reload();setMessage('Inventory adjustment recorded.')}catch(error){setMessage(error instanceof Error?error.message:'Stock could not be adjusted.')}}

  const entries=inventory.data?.data||[];
  return <AppShell role="pharmacy" title={alertsOnly?'Inventory alerts':'Inventory'} action={!alertsOnly?<button className="button button-primary" onClick={()=>setShowReceive(true)}>+ Receive stock</button>:undefined}>
    <section className="card table-card"><div className="table-toolbar"><div><p className="eyebrow">FACILITY STOCK</p><h2>{alertsOnly?'Items requiring attention':'Medicine inventory'}</h2></div><button className="button button-secondary" onClick={inventory.reload}>Refresh</button></div>{message&&<div className="api-alert" role="status">{message}</div>}<ApiState loading={inventory.loading} error={inventory.error} empty={!inventory.loading&&!inventory.error&&!entries.length} onRetry={inventory.reload}/><div className="table-scroll"><table className="data-table"><thead><tr><th>Medicine</th><th>Batch</th><th>Expiry</th><th>On hand</th><th>Reorder level</th>{alertsOnly&&<th>Alert</th>}<th>Action</th></tr></thead><tbody>{entries.map(entry=><tr key={entry.id}><td><strong>{entry.drug_name}</strong>{'generic_name'in entry&&<small>{entry.generic_name}</small>}</td><td>{entry.batch_no}</td><td>{formatDate(entry.expiry_date)}</td><td>{entry.quantity_on_hand}</td><td>{entry.reorder_level}</td>{alertsOnly&&<td>{'kind'in entry?entry.kind:'—'}</td>}<td><button className="button button-secondary button-small" onClick={()=>adjust(entry)}>Adjust</button></td></tr>)}</tbody></table></div></section>
    {showReceive&&<div className="modal-overlay" role="dialog" aria-modal="true" aria-labelledby="receive-title"><section className="booking-modal"><button className="modal-close" onClick={()=>setShowReceive(false)} aria-label="Close">×</button><h2 id="receive-title">Receive stock</h2>{drugs.error&&<ApiState error={drugs.error} onRetry={drugs.reload}/>}<form className="api-form" onSubmit={receive}><label className="form-field">Medicine<select name="drug_id" required><option value="">Choose medicine</option>{(drugs.data?.data||[]).map(drug=><option key={drug.id} value={drug.id}>{drug.name} · {drug.generic_name}</option>)}</select></label><div className="form-grid"><label className="form-field">Batch number<input name="batch_no" required/></label><label className="form-field">Expiry date<input name="expiry_date" type="date" required min={new Date().toISOString().slice(0,10)}/></label><label className="form-field">Quantity<input name="quantity" type="number" min="1" required/></label><label className="form-field">Reorder level<input name="reorder_level" type="number" min="0" defaultValue="0" required/></label></div><div className="modal-actions"><button type="button" className="button button-secondary" onClick={()=>setShowReceive(false)}>Cancel</button><button className="button button-primary" disabled={working}>{working?'Saving…':'Receive stock'}</button></div></form></section></div>}
  </AppShell>;
}
