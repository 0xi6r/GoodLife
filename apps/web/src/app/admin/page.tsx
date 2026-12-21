'use client';

import Link from 'next/link';
import { AppShell } from '../../components/app-shell';
import { ApiState, formatDate, useApiData, type ApiList } from '../../components/api-data';

type User={id:string;role:string;status:string;created_at:string};
type Branch={id:string;name:string;active:boolean};
type Audit={id:string;at:string;action:string;actor_role:string;outcome:string};

export default function AdminDashboard(){
  const users=useApiData<ApiList<User>>('/users');const branches=useApiData<ApiList<Branch>>('/branches');const audit=useApiData<ApiList<Audit>>('/audit-logs');
  const error=users.error||branches.error||audit.error;const loading=users.loading||branches.loading||audit.loading;
  const people=users.data?.data||[];const facility=branches.data?.data||[];const activity=audit.data?.data||[];
  const activeStaff=people.filter(user=>user.status==='active'&&user.role!=='patient').length;
  return <AppShell role="admin" title="Operations overview" action={<Link className="button button-primary" href="/admin/users">+ Add team member</Link>}>
    {error&&<ApiState error={error} onRetry={()=>{users.reload();branches.reload();audit.reload()}}/>}{loading&&!error&&<ApiState loading/>}
    <div className="admin-dashboard"><section className="admin-welcome"><div><p className="eyebrow">FACILITY ADMINISTRATION</p><h2>Operations at a glance.</h2><p>Live account and facility data from this workspace.</p></div><div className="admin-period"><span>⌖</span><div><strong>{facility.find(item=>item.active)?.name||'Active facility'}</strong><small>{facility.length} facilities configured</small></div></div></section>
      <section className="admin-metrics" aria-label="Facility metrics"><Metric label="Staff accounts" value={String(activeStaff)} detail={`${people.length} total accounts`}/><Metric label="Facilities" value={String(facility.filter(item=>item.active).length)} detail={`${facility.length} configured`}/><Metric label="Recent audit events" value={String(activity.length)} detail="Most recent 200 events"/><Metric label="Disabled accounts" value={String(people.filter(item=>item.status==='disabled'||item.status==='locked').length)} detail="Require review"/></section>
      <section className="admin-grid"><article className="admin-card admin-pulse"><div className="admin-card-heading"><div><p className="eyebrow">FACILITY PULSE</p><h2>Recent system activity</h2></div><Link href="/admin/audit">View audit log</Link></div><ApiState loading={audit.loading} error={audit.error} empty={!audit.loading&&!audit.error&&!activity.length} onRetry={audit.reload}/><div className="api-record-list">{activity.slice(0,6).map(item=><div className="api-record" key={item.id}><div><strong>{item.action.replaceAll('.',' ')}</strong><small>{item.actor_role} · {formatDate(item.at,true)}</small></div><span>{item.outcome}</span></div>)}</div></article>
      <article className="admin-card admin-review"><div className="admin-card-heading"><div><p className="eyebrow">ACCOUNT REVIEW</p><h2>Accounts requiring attention</h2></div></div>{people.filter(item=>item.status==='locked'||item.status==='disabled').slice(0,5).map(item=><div className="api-record" key={item.id}><div><strong>{item.role} account</strong><small>{formatDate(item.created_at)}</small></div><Link href="/admin/users">Manage</Link></div>)}{!people.some(item=>item.status==='locked'||item.status==='disabled')&&<p className="api-state">No accounts require attention.</p>}</article>
      <article className="admin-card admin-quick-actions"><p className="eyebrow">QUICK ACTIONS</p><h2>Facility administration</h2><div><Link href="/admin/users"><span>+</span> Manage team access</Link><Link href="/admin/branches"><span>⌖</span> Manage facilities</Link><Link href="/admin/tariffs"><span>₭</span> Manage service tariffs</Link></div></article></section>
    </div>
  </AppShell>;
}
function Metric({label,value,detail}:{label:string;value:string;detail:string}){return <article className="admin-metric"><div><span>•</span><small>{label}</small></div><strong>{value}</strong><p>{detail}</p></article>}
