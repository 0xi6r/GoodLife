const map: Record<string, { label: string; tone: string }> = {
  requested: { label: 'Requested', tone: 'neutral' }, confirmed: { label: 'Confirmed', tone: 'info' },
  checked_in: { label: 'Checked in', tone: 'info' }, completed: { label: 'Completed', tone: 'success' },
  cancelled: { label: 'Cancelled', tone: 'neutral' }, no_show: { label: 'No show', tone: 'warning' },
  issued: { label: 'Issued', tone: 'info' }, partially_dispensed: { label: 'Partly dispensed', tone: 'warning' },
  dispensed: { label: 'Dispensed', tone: 'success' }, ordered: { label: 'Ordered', tone: 'neutral' },
  sample_collected: { label: 'Sample collected', tone: 'info' }, in_progress: { label: 'In progress', tone: 'info' },
  resulted: { label: 'Resulted', tone: 'success' }, draft: { label: 'Draft', tone: 'neutral' },
  submitted: { label: 'Submitted', tone: 'info' }, approved: { label: 'Approved', tone: 'success' },
  rejected: { label: 'Rejected', tone: 'danger' }, paid: { label: 'Paid', tone: 'success' },
  normal: { label: 'Normal', tone: 'success' }, low: { label: 'Low', tone: 'warning' }, high: { label: 'High', tone: 'warning' }, critical: { label: 'Critical', tone: 'danger' },
};

export function StatusBadge({ status }: { status: string }) {
  const item = map[status] ?? { label: status, tone: 'neutral' };
  return <span className={`status status-${item.tone}`}><span aria-hidden>●</span>{item.label}</span>;
}
