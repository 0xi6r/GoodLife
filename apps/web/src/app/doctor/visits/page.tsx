'use client';

import { useRouter } from 'next/navigation';
import { ApiState, formatDate, useApiData, type ApiList } from '../../../components/api-data';
import { AppShell } from '../../../components/app-shell';

type OpenVisit = { id: string; patient_id: string; patient_name: string; mrn: string; started_at: string };

export default function OpenVisitsPage() {
  const router = useRouter();
  const visits = useApiData<ApiList<OpenVisit>>('/visits');
  const data = visits.data?.data || [];

  return <AppShell role="doctor" title="Open visits">
    <section className="card table-card">
      <div className="table-toolbar">
        <div><p className="eyebrow">YOUR CURRENT FACILITY</p><h2>Visits in progress</h2></div>
        <button className="button button-secondary" onClick={visits.reload}>Refresh</button>
      </div>
      <ApiState loading={visits.loading} error={visits.error} onRetry={visits.reload} />
      {!visits.loading && !visits.error && data.length === 0 && <div className="api-state">No open visits. Open a checked-in appointment or start a visit from a patient record.</div>}
      {data.length > 0 && <div className="table-scroll"><table className="data-table">
        <thead><tr><th>Patient</th><th>Record number</th><th>Opened</th><th>Action</th></tr></thead>
        <tbody>{data.map(visit => <tr key={visit.id}>
          <td><strong>{visit.patient_name}</strong></td>
          <td>{visit.mrn}</td>
          <td>{formatDate(visit.started_at, true)}</td>
          <td><button className="button button-primary button-small" onClick={() => router.push(`/doctor/visits/${visit.id}`)}>Continue visit</button></td>
        </tr>)}</tbody>
      </table></div>}
    </section>
  </AppShell>;
}
