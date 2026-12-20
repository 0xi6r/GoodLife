import Link from 'next/link';
import { AppShell } from '../../components/app-shell';

const metrics = ['Patient accounts', 'Staff accounts', 'Profile completion', 'Items to review'];

export default function AdminDashboard() {
  return <AppShell role="admin" title="Operations overview" action={<Link className="button button-primary" href="/admin/users">+ Invite team member</Link>}>
    <div className="admin-dashboard">
      <section className="admin-welcome"><div><p className="eyebrow">FACILITY ADMINISTRATION</p><h2>Your facility at a glance.</h2><p>Operational activity and account information will appear here when connected.</p></div><div className="admin-period"><span>⌖</span><div><strong>Facility overview</strong><small>Select an active facility to continue</small></div></div></section>
      <section className="admin-metrics" aria-label="Facility metrics">{metrics.map(label => <article className="admin-metric" key={label}><div><span>—</span><small>{label}</small></div><strong>—</strong><p>Waiting for facility data</p></article>)}</section>
      <section className="admin-grid">
        <article className="admin-card admin-pulse"><div className="admin-card-heading"><div><p className="eyebrow">FACILITY PULSE</p><h2>Care operations</h2></div><span className="admin-period-button">Activity overview</span></div><div className="empty-pane"><span className="empty-icon">◷</span><h2>No operational data yet</h2><p>Appointments, records, prescriptions, and results will be summarised here.</p></div><footer><span>Operational reporting will be available when data is connected.</span><Link href="/admin/audit">Open audit log →</Link></footer></article>
        <article className="admin-card admin-review"><div className="admin-card-heading"><div><p className="eyebrow">NEEDS ATTENTION</p><h2>Review queue</h2></div></div><div className="empty-pane"><h2>Nothing to review</h2><p>Items needing administrative review will appear here.</p></div></article>
        <article className="admin-card admin-activity"><div className="admin-card-heading"><div><p className="eyebrow">RECENT ACTIVITY</p><h2>Access & audit trail</h2></div><Link href="/admin/audit">View all</Link></div><div className="empty-pane"><p>Recent account and facility activity will appear here.</p></div></article>
        <article className="admin-card admin-quick-actions"><p className="eyebrow">QUICK ACTIONS</p><h2>Facility administration</h2><div><Link href="/admin/users"><span>+</span> Manage team access</Link><Link href="/admin/branches"><span>⌖</span> Manage facilities</Link><Link href="/admin/tariffs"><span>₭</span> Manage service tariffs</Link></div></article>
      </section>
    </div>
  </AppShell>;
}
