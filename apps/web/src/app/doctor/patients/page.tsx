'use client';

import { useState } from 'react';
import { AppShell } from '../../../components/app-shell';

export default function Patients() {
  const [query, setQuery] = useState('');
  return <AppShell role="doctor" title="Patients"><section className="card table-card"><div className="table-toolbar"><div className="search-box"><span>⌕</span><input aria-label="Search patients" placeholder="Search by name, record number, or phone" value={query} onChange={event => setQuery(event.target.value)} /></div><button className="button button-secondary">Filters <span>⌄</span></button></div><div className="empty-pane"><span className="empty-icon">♙</span><h2>{query ? 'No matching patients' : 'No patient records to display'}</h2><p>{query ? 'Try another search term or clear your search.' : 'Patients available to your workspace will appear here.'}</p></div></section></AppShell>;
}
