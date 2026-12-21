'use client';

import { useState } from 'react';
import { ApiState, formatDate, StatusPill, useApiData, type ApiList } from './api-data';
import { AppShell } from './app-shell';
import { apiRequest } from '../lib/api';

type Drug = { id: string; name: string; generic_name: string; form: string; strength: string | null };
type Inventory = { id: string; drug_id: string; drug_name: string; generic_name: string; batch_no: string; expiry_date: string; quantity_on_hand: number; reorder_level: number };
type Restock = { id: string; drug_id: string | null; drug_name: string; requested_quantity: number; reason: string; status: string; requested_by_name: string; created_at: string };
type Catalog = { drugs: Array<{ name: string; generic_name: string; form: string; strength?: string }> };

export function AdminMedications() {
  const [drugSearch, setDrugSearch] = useState('');
  const [receiveDrugQuery, setReceiveDrugQuery] = useState('');
  const [receiveDrugID, setReceiveDrugID] = useState('');
  const drugs = useApiData<ApiList<Drug>>(drugSearch.trim().length >= 2 ? `/drugs?q=${encodeURIComponent(drugSearch.trim())}` : '/drugs');
  const receiveDrugLookup = receiveDrugQuery.split(' · ')[0].trim();
  const receiveDrugs = useApiData<ApiList<Drug>>(receiveDrugLookup.length >= 2 ? `/drugs?q=${encodeURIComponent(receiveDrugLookup)}` : '/drugs');
  const inventory = useApiData<ApiList<Inventory>>('/inventory');
  const requests = useApiData<ApiList<Restock>>('/inventory/restock-requests');
  const [catalog, setCatalog] = useState<Catalog | null>(null);
  const [catalogName, setCatalogName] = useState('');
  const [message, setMessage] = useState('');
  const [saving, setSaving] = useState(false);
  const [showReceive, setShowReceive] = useState(false);

  async function readCatalog(event: React.ChangeEvent<HTMLInputElement>) {
    const file = event.currentTarget.files?.[0];
    event.currentTarget.value = '';
    if (!file) return;
    if (file.size > 1_000_000) {
      setCatalog(null);
      setCatalogName('');
      setMessage('Keep the medicine catalog under 1 MB.');
      return;
    }
    try {
      const parsed = JSON.parse(await file.text()) as Catalog;
      if (!Array.isArray(parsed.drugs) || !parsed.drugs.length) throw new Error('The JSON file must contain a non-empty drugs array.');
      setCatalog(parsed);
      setCatalogName(file.name);
      setMessage(`${parsed.drugs.length} medicines ready to import.`);
    } catch (error) {
      setCatalog(null);
      setCatalogName('');
      setMessage(error instanceof Error ? error.message : 'Choose a valid medicine catalog JSON file.');
    }
  }

  async function importCatalog() {
    if (!catalog) return;
    setSaving(true);
    setMessage('');
    try {
      const result = await apiRequest<{ created: number; linked: number; processed: number }>('/drugs/import', { method: 'POST', body: catalog });
      setMessage(`${result.created} new medicines added; ${result.linked} made available at this facility.`);
      setCatalog(null);
      setCatalogName('');
      drugs.reload();
      inventory.reload();
    } catch (error) {
      setMessage(error instanceof Error ? error.message : 'The medicine catalog could not be imported.');
    } finally {
      setSaving(false);
    }
  }

  async function receive(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!receiveDrugID) {
      setMessage('Search and select a medicine from the facility catalog.');
      return;
    }
    const form = new FormData(event.currentTarget);
    setSaving(true);
    setMessage('');
    try {
      await apiRequest('/inventory/receive', { method: 'POST', body: {
        drug_id: receiveDrugID, batch_no: String(form.get('batch_no')),
        expiry_date: String(form.get('expiry_date')), quantity: Number(form.get('quantity')),
        reorder_level: Number(form.get('reorder_level')),
      } });
      setShowReceive(false);
      setReceiveDrugQuery('');
      setReceiveDrugID('');
      inventory.reload();
      setMessage('Stock received and recorded.');
    } catch (error) {
      setMessage(error instanceof Error ? error.message : 'Stock could not be received.');
    } finally {
      setSaving(false);
    }
  }

  async function updateRequest(item: Restock, status: 'ordered' | 'fulfilled' | 'declined') {
    const resolution_note = status === 'declined' ? window.prompt('Reason for declining this request:') : '';
    if (resolution_note === null) return;
    if (status === 'declined' && resolution_note.trim().length < 5) {
      setMessage('Enter a decline reason of at least five characters.');
      return;
    }
    try {
      await apiRequest(`/inventory/restock-requests/${item.id}`, { method: 'PATCH', body: { status, resolution_note } });
      requests.reload();
      setMessage(`Request marked ${status}.`);
    } catch (error) {
      setMessage(error instanceof Error ? error.message : 'The request could not be updated.');
    }
  }

  return <AppShell role="admin" title="Medicines" action={<button className="button button-primary" onClick={() => setShowReceive(true)}>Receive stock</button>}>
    {message && <div className="api-alert" role="status">{message}</div>}
    <section className="admin-medicine-grid">
      <article className="card table-card"><div className="table-toolbar"><div><h2>Facility catalog</h2></div><span>{drugs.data?.data.length ?? '—'} medicines</span></div>
        <p className="muted">Upload a JSON catalog to make medicines available to this facility. Receive stock separately by batch.</p>
        <label className="catalog-upload button button-secondary">Choose JSON file<input className="sr-only" type="file" accept="application/json,.json" onChange={readCatalog}/></label>
        {catalog && <div className="catalog-preview"><strong>{catalogName}</strong><span>{catalog.drugs.length} medicines</span><button className="button button-primary button-small" onClick={importCatalog} disabled={saving}>{saving ? 'Importing…' : 'Import catalog'}</button></div>}
        <p className="catalog-example"><code>{'{ "drugs": [{ "name": "Medicine name", "generic_name": "Generic name", "form": "tablet", "strength": "500 mg" }] }'}</code></p>
        <label className="form-field catalog-search">Search facility medicines<input value={drugSearch} onChange={event=>setDrugSearch(event.target.value)} placeholder="Name or generic name"/></label>
        <ApiState loading={drugs.loading} error={drugs.error} empty={!drugs.loading&&!drugs.error&&!drugs.data?.data.length} onRetry={drugs.reload}/>
        <div className="catalog-drug-list">{(drugs.data?.data||[]).map(drug=><div key={drug.id}><strong>{drug.name}</strong><span>{drug.generic_name} · {drug.form} {drug.strength||''}</span></div>)}</div>
      </article>
      <article className="card table-card"><div className="table-toolbar"><h2>Restock requests</h2><button className="button button-secondary button-small" onClick={requests.reload}>Refresh</button></div>
        <ApiState loading={requests.loading} error={requests.error} empty={!requests.loading&&!requests.error&&!requests.data?.data.length} onRetry={requests.reload}/>
        <div className="restock-queue">{(requests.data?.data||[]).map(item=><div className="restock-queue-item" key={item.id}><div><strong>{item.drug_name}</strong><small>{item.requested_quantity} requested · {item.requested_by_name} · {formatDate(item.created_at,true)}</small><p>{item.reason}</p><StatusPill value={item.status}/></div>{['open','ordered'].includes(item.status)&&<div className="table-actions"><button className="button button-secondary button-small" onClick={()=>updateRequest(item,'ordered')}>Mark ordered</button><button className="button button-primary button-small" onClick={()=>updateRequest(item,'fulfilled')}>Fulfilled</button><button className="button button-secondary button-small" onClick={()=>updateRequest(item,'declined')}>Decline</button></div>}</div>)}</div>
      </article>
      <article className="card table-card admin-medicine-stock"><div className="table-toolbar"><h2>Facility stock</h2><button className="button button-secondary button-small" onClick={inventory.reload}>Refresh</button></div>
        <ApiState loading={inventory.loading} error={inventory.error} empty={!inventory.loading&&!inventory.error&&!inventory.data?.data.length} onRetry={inventory.reload}/>
        <div className="table-scroll"><table className="data-table"><thead><tr><th>Medicine</th><th>Batch</th><th>Expiry</th><th>On hand</th><th>Reorder at</th></tr></thead><tbody>{(inventory.data?.data||[]).map(item=><tr key={item.id}><td><strong>{item.drug_name}</strong><small>{item.generic_name}</small></td><td>{item.batch_no}</td><td>{formatDate(item.expiry_date)}</td><td>{item.quantity_on_hand}</td><td>{item.reorder_level}</td></tr>)}</tbody></table></div>
      </article>
    </section>
    {showReceive && <div className="modal-overlay" role="dialog" aria-modal="true" aria-labelledby="admin-receive-title"><section className="booking-modal"><button className="modal-close" onClick={()=>setShowReceive(false)} aria-label="Close">×</button><h2 id="admin-receive-title">Receive stock</h2>{receiveDrugs.error&&<ApiState error={receiveDrugs.error} onRetry={receiveDrugs.reload}/>}<form className="api-form" onSubmit={receive}><label className="form-field">Medicine<input list="admin-medicine-options" value={receiveDrugQuery} onChange={event=>{const value=event.target.value;setReceiveDrugQuery(value);setReceiveDrugID((receiveDrugs.data?.data||[]).find(drug=>`${drug.name} · ${drug.generic_name} ${drug.strength||''}`===value)?.id||'')}} placeholder="Search facility medicines" required/><datalist id="admin-medicine-options">{(receiveDrugs.data?.data||[]).map(drug=><option key={drug.id} value={`${drug.name} · ${drug.generic_name} ${drug.strength||''}`}/>)}</datalist></label><div className="form-grid"><label className="form-field">Batch number<input name="batch_no" required/></label><label className="form-field">Expiry date<input name="expiry_date" type="date" min={new Date().toISOString().slice(0,10)} required/></label><label className="form-field">Quantity<input name="quantity" type="number" min="1" required/></label><label className="form-field">Reorder level<input name="reorder_level" type="number" min="0" defaultValue="0" required/></label></div><div className="modal-actions"><button type="button" className="button button-secondary" onClick={()=>{setShowReceive(false);setReceiveDrugQuery('');setReceiveDrugID('')}}>Cancel</button><button className="button button-primary" disabled={saving}>{saving?'Saving…':'Receive stock'}</button></div></form></section></div>}
  </AppShell>;
}
