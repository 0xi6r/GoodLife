'use client';

import { useCallback, useEffect, useState } from 'react';
import { apiRequest } from '../lib/api';

export type ApiList<T> = { data: T[]; next_cursor?: string | null };

export function useApiData<T>(path: string) {
  const [data, setData] = useState<T | null>(null);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(true);
  const [revision, setRevision] = useState(0);
  const reload = useCallback(() => setRevision((value) => value + 1), []);

  useEffect(() => {
    let active = true;
    if (!path) {
      setData(null);
      setError('');
      setLoading(false);
      return () => { active = false; };
    }
    setLoading(true);
    setError('');
    apiRequest<T>(path)
      .then((result) => { if (active) setData(result); })
      .catch((reason: unknown) => { if (active) setError(reason instanceof Error ? reason.message : 'Could not load this information.'); })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [path, revision]);

  useEffect(() => {
    const refreshForBranch = () => setRevision((value) => value + 1);
    window.addEventListener('goodlife:branch-changed', refreshForBranch);
    return () => window.removeEventListener('goodlife:branch-changed', refreshForBranch);
  }, []);

  return { data, error, loading, reload };
}

export function ApiState({ loading, error, empty, onRetry }: { loading?: boolean; error?: string; empty?: boolean; onRetry?: () => void }) {
  if (loading) return <div className="api-state" role="status"><span className="loading-indicator" />Loading live data…</div>;
  if (error) return <div className="api-alert" role="alert"><p>{error}</p>{onRetry && <button className="button button-secondary button-small" onClick={onRetry}>Try again</button>}</div>;
  if (empty) return <div className="api-state">No records found.</div>;
  return null;
}

export function formatDate(value?: string | null, includeTime = false): string {
  if (!value) return '—';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return new Intl.DateTimeFormat(undefined, includeTime
    ? { dateStyle: 'medium', timeStyle: 'short' }
    : { dateStyle: 'medium' }).format(date);
}

export function StatusPill({ value }: { value: string }) {
  const text = value.replaceAll('_', ' ');
  const kind = ['confirmed', 'completed', 'dispensed', 'approved', 'paid', 'active', 'resulted'].includes(value)
    ? 'status-success'
    : ['cancelled', 'rejected', 'disabled', 'no_show', 'expired'].includes(value)
      ? 'status-danger'
      : ['urgent', 'requested', 'submitted', 'partially_dispensed', 'checked_in'].includes(value)
        ? 'status-warning' : 'status-neutral';
  return <span className={`status ${kind}`}><span aria-hidden>●</span>{text}</span>;
}

export function ErrorBanner({ message }: { message: string }) {
  return <div className="api-alert" role="alert">{message}</div>;
}
