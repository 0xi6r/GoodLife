import Link from 'next/link';

const moments = [
  ['01', 'Know what is next', 'Appointments, follow-ups, and reminders are all in one considered timeline.'],
  ['02', 'Understand your care', 'See medications, results, and visit notes in language that feels clear—not clinical.'],
  ['03', 'Stay connected', 'The people caring for you can work from the same current information, across every branch.'],
];

const essentials = [
  ['Appointments', 'Choose a time that works, receive updates, and arrive prepared.', '◷'],
  ['Health record', 'Keep your visits, results, and care history within easy reach.', '✦'],
  ['Medications', 'Follow current prescriptions and see exactly what to take next.', '⊞'],
];

export default function Home() {
  return <main className="goodlife">
    <header className="site-header">
      <Link className="wordmark" href="/" aria-label="GoodLife home"><span>+</span>GoodLife</Link>
      <nav className="site-nav" aria-label="Main navigation"><a href="#experience">Experience</a><a href="#essentials">For you</a><a href="#care-teams">Care teams</a></nav>
      <div className="header-actions"><Link className="quiet-link" href="/login">Sign in</Link><Link className="button button-primary header-cta" href="/register">Get started</Link></div>
    </header>

    <section className="hero">
      <div className="hero-copy"><p className="overline">GOODLIFE HEALTH PLATFORM</p><h1>Care feels better<br />when it <em>flows.</em></h1><p className="hero-intro">A calmer, more connected way to manage every part of your health—from booking a visit to understanding what comes next.</p><div className="hero-actions"><Link className="button button-primary hero-button" href="/register">Create your account <span>→</span></Link><Link className="text-action" href="#experience">See how it works <span>↓</span></Link></div><p className="hero-assurance"><i>✓</i> Private by design. Built around your care journey.</p></div>
      <div className="hero-art" aria-label="Preview of the GoodLife patient experience">
        <div className="orb orb-one" /><div className="orb orb-two" />
        <div className="device-shadow" />
        <div className="product-window"><div className="window-bar"><div className="window-dots"><i /><i /><i /></div><span>goodlife.health</span><b>⌄</b></div><div className="product-content"><div className="product-top"><div><p>THURSDAY, DECEMBER 18</p><h2>Good morning, Jane.</h2></div><span className="profile-chip">JW</span></div><section className="next-visit"><div className="visit-calendar"><b>22</b><small>DEC</small></div><div><p>YOUR NEXT VISIT</p><h3>General consultation</h3><span>Tuesday · 10:30 AM · Kisumu Main</span></div><button aria-label="View appointment">→</button></section><div className="product-grid"><section className="health-card"><p>YOUR HEALTH</p><h3>Everything is looking up to date.</h3><div className="health-lines"><div><span className="line-icon teal">♥</span><p><b>Blood pressure</b><small>118 / 76 mmHg · Normal</small></p></div><div><span className="line-icon purple">⊞</span><p><b>Active medications</b><small>2 prescriptions in progress</small></p></div></div></section><section className="result-card"><span>✦</span><p>NEW RESULT</p><b>Lab result ready</b><small>View details securely</small></section></div></div></div>
      </div>
    </section>

    <section className="confidence-strip" aria-label="GoodLife benefits"><p><span>One place</span> for your care, your questions, and your next step.</p><div><span>Private</span><i /> <span>Connected</span><i /> <span>Made for people</span></div></section>

    <section className="moments-section" id="experience"><div className="section-intro"><p className="overline">DESIGNED AROUND REAL LIFE</p><h2>Less time managing care.<br />More time living it.</h2></div><div className="moments">{moments.map(([number, title, text]) => <article key={number}><span>{number}</span><h3>{title}</h3><p>{text}</p></article>)}</div></section>

    <section className="essentials-section" id="essentials"><div className="essentials-panel"><div className="essentials-copy"><p className="overline">ALL THE ESSENTIALS, BEAUTIFULLY ORGANISED</p><h2>Your health,<br />with more context.</h2><p>GoodLife gathers the small details that make care easier to follow—then puts them where you expect to find them.</p><Link className="text-action" href="/register">Explore the patient experience <span>→</span></Link></div><div className="essentials-list">{essentials.map(([title, text, icon]) => <article key={title}><span className="essential-icon">{icon}</span><div><h3>{title}</h3><p>{text}</p></div><b>→</b></article>)}</div></div></section>

    <section className="team-section" id="care-teams"><div className="team-index"><span>FOR THE PEOPLE BEHIND YOUR CARE</span><b>01—</b></div><div><p className="overline">CONNECTED CARE TEAMS</p><h2>When your care team is in sync, you feel it.</h2><p>GoodLife gives clinical teams, pharmacies, and labs a shared view of the care that matters—so every hand-off is more thoughtful, and every visit begins with context.</p><Link className="text-action" href="/login">Sign in to your workspace <span>→</span></Link></div><div className="team-stat"><span>ONE CONTINUOUS RECORD</span><strong>Every person.<br />Every branch.<br /><em>One clearer story.</em></strong></div></section>

    <section className="closing"><div><p className="overline">BEGIN WITH A BETTER VIEW OF CARE</p><h2>Health is personal.<br />Your platform should be too.</h2></div><div><Link className="button closing-button" href="/register">Create a patient account <span>→</span></Link><p>Already using GoodLife? <Link href="/login">Sign in</Link></p></div></section>

    <footer className="site-footer">
      <div className="footer-main">
        <section className="footer-intro"><Link className="wordmark" href="/"><span>+</span>GoodLife</Link><p>One connected platform for better care, from the first appointment to every next step.</p><a className="footer-contact" href="mailto:support@goodlife.health">support@goodlife.health <span>↗</span></a><small>GoodLife Health Platform is currently in beta.</small></section>
        <nav className="footer-links" aria-label="Footer navigation">
          <div><h2>Platform</h2><Link href="/patient">Patient portal</Link><Link href="/doctor">Clinical workspace</Link><Link href="/pharmacy">Pharmacy</Link><Link href="/lab">Laboratory</Link></div>
          <div><h2>Care journey</h2><Link href="/patient/appointments">Appointments</Link><Link href="/patient/visits">Health records</Link><Link href="/patient/medications">Medications</Link><Link href="/patient/insurance">Insurance & claims</Link></div>
          <div><h2>GoodLife</h2><a href="#care-teams">For care teams</a><a href="#experience">How it works</a><Link href="/register">Create an account</Link><Link href="/login">Sign in</Link></div>
          <div><h2>Trust & support</h2><a href="mailto:support@goodlife.health">Help centre</a><a href="mailto:privacy@goodlife.health">Privacy</a><a href="mailto:security@goodlife.health">Security</a><a href="mailto:feedback@goodlife.health">Send feedback</a></div>
        </nav>
      </div>
      <div className="footer-assurance"><div><span>✓</span><p><b>Care information, handled with respect.</b> Your health data is protected with role-based access and a complete audit trail.</p></div><div><span>⌖</span><p><b>Built for connected facilities.</b> One care experience across every GoodLife branch.</p></div></div>
      <div className="footer-legal"><small>© 2026 GoodLife Health. All rights reserved.</small><div><a href="mailto:privacy@goodlife.health">Privacy notice</a><a href="mailto:security@goodlife.health">Security</a><a href="mailto:support@goodlife.health">Accessibility</a></div><small>Kenya</small></div>
    </footer>
  </main>;
}
