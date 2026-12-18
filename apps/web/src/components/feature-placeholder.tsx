import { AppShell, type Role } from './app-shell';

export function FeaturePlaceholder({ role, title, description, action }: { role: Role; title: string; description: string; action?: string }) {
  return <AppShell role={role} title={title} action={action ? <button className="button button-primary">{action}</button> : undefined}>
    <section className="card feature-placeholder">
      <span className="empty-icon">✓</span><h2>{title}</h2><p>{description}</p>
      {action && <button className="button button-primary">{action}</button>}
    </section>
  </AppShell>;
}
