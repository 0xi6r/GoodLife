import Link from 'next/link';
import { AppShell } from '../../components/app-shell';

const metrics = [
  ['1,248', 'Active patient accounts', '+8.4% this month', 'people'],
  ['84', 'Active staff members', '4 pending invitations', 'staff'],
  ['96%', 'Profile completion', '+2.1% this month', 'profile'],
  ['12', 'Items need review', 'Across 3 workspaces', 'review'],
];

const activity = [
  ['AR', 'Alex Morgan', 'updated access for 4 clinical team members', '12 min ago'],
  ['ST', 'Sam Taylor', 'completed intake for a new patient account', '38 min ago'],
  ['CR', 'Casey Quinn', 'acknowledged a low-stock medication alert', '1 hr ago'],
  ['SYS', 'System', 'completed the overnight record integrity check', '3 hrs ago'],
];

const reviews = [
  ['Staff access', '4 invitations awaiting acceptance', 'Review users', '/admin/users'],
  ['Inventory alerts', '3 medication items below preferred stock', 'Open pharmacy', '/pharmacy/alerts'],
  ['Lab turnaround', '2 orders approaching their target time', 'Open laboratory', '/lab'],
];

export default function AdminDashboard() {
  return <AppShell role="admin" title="Operations overview" action={<Link className="button button-primary" href="/admin/users">+ Invite team member</Link>}>
    <div className="admin-dashboard">
      <section className="admin-welcome"><div><p className="eyebrow">GOOD MORNING, ALEX</p><h2>A clearer view of your facility.</h2><p>Monitor people, access, and the details that help your teams deliver coordinated care.</p></div><div className="admin-period"><span>18</span><div><strong>December</strong><small>Facility overview · This month</small></div></div></section>

      <section className="admin-metrics" aria-label="Facility metrics">{metrics.map(([value, label, change, icon]) => <article className={`admin-metric ${icon}`} key={label}><div><span>{icon === 'people' ? '♙' : icon === 'staff' ? '✚' : icon === 'profile' ? '◌' : '!'}</span><small>{label}</small></div><strong>{value}</strong><p>{change}</p></article>)}</section>

      <section className="admin-grid">
        <article className="admin-card admin-pulse"><div className="admin-card-heading"><div><p className="eyebrow">FACILITY PULSE</p><h2>Care operations</h2></div><button className="admin-period-button">Last 30 days <span>⌄</span></button></div><div className="pulse-bars"><div><div><span>Appointments completed</span><b>428 <small>+12%</small></b></div><i><em className="pulse-appointment" /></i></div><div><div><span>Records updated</span><b>312 <small>+7%</small></b></div><i><em className="pulse-records" /></i></div><div><div><span>Prescriptions dispensed</span><b>196 <small>+5%</small></b></div><i><em className="pulse-prescriptions" /></i></div><div><div><span>Results released</span><b>174 <small>+9%</small></b></div><i><em className="pulse-results" /></i></div></div><footer><span>Activity is trending positively across your facility.</span><Link href="/admin/audit">View detailed reporting →</Link></footer></article>

        <article className="admin-card admin-review"><div className="admin-card-heading"><div><p className="eyebrow">NEEDS ATTENTION</p><h2>Review queue</h2></div><span className="review-count">3</span></div><div className="review-list">{reviews.map(([title, description, action, href]) => <div key={title}><span className="review-icon">!</span><div><strong>{title}</strong><small>{description}</small></div><Link href={href} aria-label={`${action}: ${title}`}>›</Link></div>)}</div></article>

        <article className="admin-card admin-activity"><div className="admin-card-heading"><div><p className="eyebrow">RECENT ACTIVITY</p><h2>Access & audit trail</h2></div><Link href="/admin/audit">View all</Link></div><div className="activity-list">{activity.map(([initials, name, action, time]) => <div key={`${name}-${time}`}><span className={initials === 'SYS' ? 'activity-avatar system' : 'activity-avatar'}>{initials}</span><p><b>{name}</b> {action}<small>{time}</small></p></div>)}</div></article>

        <article className="admin-card admin-quick-actions"><p className="eyebrow">QUICK ACTIONS</p><h2>Keep your facility moving.</h2><div><Link href="/admin/users"><span>+</span> Invite a team member</Link><Link href="/admin/branches"><span>⌖</span> Manage facility settings</Link><Link href="/admin/tariffs"><span>₭</span> Review service tariffs</Link></div></article>
      </section>
    </div>
  </AppShell>;
}
