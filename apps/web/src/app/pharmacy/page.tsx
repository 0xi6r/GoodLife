import { AppShell } from '../../components/app-shell';

export default function PharmacyQueue() {
  return <AppShell role="pharmacy" title="Prescription queue" action={<button className="button button-secondary">⌕ Search</button>}><div className="queue-layout"><section className="card table-card"><div className="queue-summary"><span>Prescriptions requiring review</span><button className="text-link">Oldest first ⌄</button></div><div className="empty-pane"><span className="empty-icon">▣</span><h2>No prescriptions to review</h2><p>Prescriptions routed to this facility will appear here.</p></div></section><aside className="queue-detail card"><div className="empty-pane"><h2>Select a prescription</h2><p>Prescription and dispensing details will appear here.</p></div></aside></div></AppShell>;
}
