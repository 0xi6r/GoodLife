import { AppShell } from '../../components/app-shell';

export default function NurseQueue() {
  return <AppShell role="nurse" title="Today&apos;s queue"><section className="card table-card"><div className="queue-summary"><span>Appointments and arrivals</span><button className="button button-primary">+ Register walk-in</button></div><div className="empty-pane"><span className="empty-icon">♙</span><h2>No patients in the queue</h2><p>Scheduled appointments and registered arrivals will appear here.</p></div></section></AppShell>;
}
