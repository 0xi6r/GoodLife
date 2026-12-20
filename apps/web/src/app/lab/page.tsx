import { AppShell } from '../../components/app-shell';

export default function LabOrders() {
  return <AppShell role="lab" title="Lab orders"><div className="queue-layout lab-layout"><section className="card table-card"><div className="queue-summary"><span>Active laboratory orders</span><button className="text-link">Priority first ⌄</button></div><div className="empty-pane"><span className="empty-icon">⌁</span><h2>No active orders</h2><p>Laboratory orders routed to this facility will appear here.</p></div></section><aside className="queue-detail card"><div className="empty-pane"><h2>Select an order</h2><p>Order details and result entry will appear here.</p></div></aside></div></AppShell>;
}
