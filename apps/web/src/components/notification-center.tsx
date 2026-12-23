'use client';

import Link from 'next/link';
import { useEffect, useMemo, useRef, useState } from 'react';
import { formatDate, useApiData, type ApiList } from './api-data';
import { apiRequest } from '../lib/api';

type Notification = { id:string; kind:string; title:string; body:string|null; read_at:string|null; created_at:string };

export function NotificationCenter() {
  const { data, error, loading, reload } = useApiData<ApiList<Notification>>('/notifications');
  const [open, setOpen] = useState(false);
  const [unreadOnly, setUnreadOnly] = useState(false);
  const [selected, setSelected] = useState<string[]>([]);
  const [message, setMessage] = useState('');
  const [working, setWorking] = useState(false);
  const root = useRef<HTMLDivElement>(null);
  const notifications = data?.data || [];
  const unreadCount = notifications.filter(item => !item.read_at).length;
  const visible = useMemo(() => unreadOnly ? notifications.filter(item => !item.read_at) : notifications, [notifications, unreadOnly]);
  const allSelected = visible.length > 0 && visible.every(item => selected.includes(item.id));

  useEffect(() => {
    const outside = (event: MouseEvent) => { if (!root.current?.contains(event.target as Node)) setOpen(false); };
    const escape = (event: KeyboardEvent) => { if (event.key === 'Escape') setOpen(false); };
    document.addEventListener('mousedown', outside);
    document.addEventListener('keydown', escape);
    return () => { document.removeEventListener('mousedown', outside); document.removeEventListener('keydown', escape); };
  }, []);

  useEffect(() => setSelected(current => current.filter(id => notifications.some(item => item.id === id))), [data]);

  async function action(run: () => Promise<unknown>, success: string) {
    setWorking(true); setMessage('');
    try { await run(); setSelected([]); reload(); setMessage(success); }
    catch (reason) { setMessage(reason instanceof Error ? reason.message : 'The notification action could not be completed.'); }
    finally { setWorking(false); }
  }

  function toggle(id: string) { setSelected(current => current.includes(id) ? current.filter(item => item !== id) : [...current, id]); }
  function toggleAll() { setSelected(current => allSelected ? current.filter(id => !visible.some(item => item.id === id)) : current.concat(visible.map(item => item.id).filter(id => !current.includes(id)))); }
  function markSelected() { return action(async () => { await Promise.all(selected.map(id => apiRequest(`/notifications/${id}/read`, { method:'POST' }))); }, 'Selected notifications marked as read.'); }
  function deleteSelected() { return action(async () => { await Promise.all(selected.map(id => apiRequest(`/notifications/${id}`, { method:'DELETE' }))); }, 'Selected notifications deleted.'); }

  return <div className="notification-center" ref={root}>
    <button className="icon-button notification" type="button" aria-label={`Notifications${unreadCount ? `, ${unreadCount} unread` : ''}`} aria-expanded={open} aria-controls="notification-popover" onClick={() => { setOpen(value => !value); setMessage(''); }}>
      ♧{unreadCount > 0 && <span>{unreadCount > 99 ? '99+' : unreadCount}</span>}
    </button>
    {open && <section className="notification-popover" id="notification-popover" aria-label="Notifications">
      <header className="notification-popover-header"><div><h2>Notifications</h2><p>{unreadCount ? `${unreadCount} unread` : 'You’re all caught up'}</p></div><button type="button" className="icon-button notification-close" aria-label="Close notifications" onClick={() => setOpen(false)}>×</button></header>
      <div className="notification-toolbar"><button type="button" className={unreadOnly ? 'active' : ''} onClick={() => setUnreadOnly(value => !value)}>{unreadOnly ? 'Unread' : 'All'}</button><button type="button" onClick={toggleAll} disabled={!visible.length}>{allSelected ? 'Clear selection' : 'Select all'}</button></div>
      {selected.length > 0 && <div className="notification-bulk"><span>{selected.length} selected</span><button type="button" onClick={markSelected} disabled={working}>Mark read</button><button type="button" onClick={deleteSelected} disabled={working}>Delete</button></div>}
      {message && <p className="notification-message" role="status">{message}</p>}
      <div className="notification-list" aria-live="polite">
        {loading && <p className="notification-empty">Loading notifications…</p>}
        {error && <div className="notification-empty"><p>{error}</p><button type="button" onClick={reload}>Try again</button></div>}
        {!loading && !error && visible.map(item => <article className={`notification-item ${item.read_at ? '' : 'unread'}`} key={item.id}>
          <input type="checkbox" aria-label={`Select ${item.title}`} checked={selected.includes(item.id)} onChange={() => toggle(item.id)}/>
          <div className="notification-item-content"><strong>{item.title}</strong>{item.body && <p>{item.body}</p>}<small>{item.kind.replaceAll('_', ' ')} · {formatDate(item.created_at, true)}</small></div>
          {!item.read_at && <button type="button" className="notification-mark-one" aria-label={`Mark ${item.title} as read`} onClick={() => action(() => apiRequest(`/notifications/${item.id}/read`, { method:'POST' }), 'Notification marked as read.')}>●</button>}
        </article>)}
        {!loading && !error && visible.length === 0 && <p className="notification-empty">{unreadOnly ? 'No unread notifications.' : 'No notifications yet.'}</p>}
      </div>
      <footer className="notification-popover-footer"><button type="button" onClick={() => action(() => apiRequest('/notifications/read-all', { method:'POST' }), 'All notifications marked as read.')} disabled={working || unreadCount === 0}>Mark all as read</button><Link href="/notifications" onClick={() => setOpen(false)}>Open notification page →</Link></footer>
    </section>}
  </div>;
}
