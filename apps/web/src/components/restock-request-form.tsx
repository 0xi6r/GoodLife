'use client';

import { useState, type FormEvent } from 'react';
import { apiRequest } from '../lib/api';
import { useApiData, type ApiList } from './api-data';

type DrugOption = { id: string; name: string; generic_name: string; form: string; strength: string | null };

export function RestockRequestForm({ drugs = [], onRequested }: { drugs?: DrugOption[]; onRequested?: () => void }) {
  const [message, setMessage] = useState('');
  const [saving, setSaving] = useState(false);
  const [drugName, setDrugName] = useState('');
  const catalog = useApiData<ApiList<DrugOption>>(drugName.trim().length >= 2 ? `/drugs?q=${encodeURIComponent(drugName.trim())}` : '');
  const options = catalog.data?.data || drugs;

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const formElement = event.currentTarget;
    const form = new FormData(formElement);
    const drugName = String(form.get('drug_name') || '').trim();
    const matched = options.find((drug) => drug.name.toLowerCase() === drugName.toLowerCase());
    setSaving(true);
    setMessage('');
    try {
      await apiRequest('/inventory/restock-requests', {
        method: 'POST',
        body: {
          drug_id: matched?.id,
          drug_name: drugName,
          requested_quantity: Number(form.get('requested_quantity')),
          reason: String(form.get('reason') || '').trim(),
        },
      });
      formElement.reset();
      setDrugName('');
      setMessage('Request sent to your facility administrators.');
      onRequested?.();
    } catch (error) {
      setMessage(error instanceof Error ? error.message : 'The restock request could not be sent.');
    } finally {
      setSaving(false);
    }
  }

  return <details className="restock-request card"><summary>Request a medicine</summary><form className="api-form" onSubmit={submit}>
    <div className="form-grid"><label className="form-field">Medicine<input name="drug_name" list="restock-drug-options" value={drugName} onChange={event=>setDrugName(event.target.value)} required maxLength={160} placeholder="Search or enter a medicine"/><datalist id="restock-drug-options">{options.map((drug) => <option key={drug.id} value={drug.name}>{drug.generic_name} {drug.strength || ''}</option>)}</datalist></label><label className="form-field">Quantity<input name="requested_quantity" type="number" min="1" max="100000" defaultValue="1" required/></label></div>
    <label className="form-field">Reason<textarea name="reason" minLength={5} maxLength={1000} rows={2} required placeholder="Why is this medicine needed?"/></label>
    <div className="restock-submit"><button className="button button-secondary" disabled={saving}>{saving ? 'Sending…' : 'Send request'}</button>{message && <span role="status">{message}</span>}</div>
  </form></details>;
}
