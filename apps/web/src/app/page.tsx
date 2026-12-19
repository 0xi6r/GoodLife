import Link from 'next/link';

const benefits = [
  ['For patients', 'Keep appointments, prescriptions, results, and care information together in one clear, secure place.', '⌂'],
  ['For care teams', 'Move confidently from check-in to consultation, lab orders, and dispensing without losing the patient story.', '✚'],
  ['For facilities', 'Give every branch one connected view of care while keeping access controlled, traceable, and accountable.', '▦'],
];

const workflow = [
  ['1', 'Plan your visit', 'Book appointments and receive updates in one place.'],
  ['2', 'Get coordinated care', 'Your care team can act on the right information at the right time.'],
  ['3', 'Stay informed', 'Review prescriptions, results, and follow-up information after your visit.'],
];

export default function Home() {
  return <main className="landing-page">
    <header className="landing-nav">
      <Link className="landing-brand" href="/"><span className="brand-mark">+</span>GoodLife</Link>
      <nav aria-label="Main navigation"><a href="#how-it-works">How it works</a><a href="#benefits">Who it helps</a></nav>
      <div className="landing-nav-actions"><Link className="landing-sign-in" href="/login">Sign in</Link><Link className="button button-primary" href="/register">Create account</Link></div>
    </header>

    <section className="landing-hero">
      <div className="landing-hero-copy"><p className="landing-kicker">HEALTHCARE, CONNECTED</p><h1>Care that stays<br />with you.</h1><p className="landing-lede">GoodLife brings appointments, care records, prescriptions, lab results, and care teams into one simple healthcare experience.</p><div className="landing-hero-actions"><Link className="button button-primary landing-cta" href="/register">Create a patient account <span>→</span></Link><Link className="landing-secondary-action" href="/login">Sign in to GoodLife</Link></div><p className="landing-note"><span>✓</span> Built to keep your health information private and accessible when it matters.</p></div>
      <div className="landing-preview" aria-label="Example GoodLife care overview">
        <div className="preview-top"><span className="preview-brand"><b>+</b> GoodLife</span><span className="preview-avatar">JW</span></div>
        <div className="preview-body"><p>GOOD MORNING, JANE</p><h2>Your care, at a glance</h2><section className="preview-appointment"><div className="preview-date"><b>22</b><span>DEC</span></div><div><small>UPCOMING APPOINTMENT</small><strong>General consultation</strong><span>10:30 AM · Kisumu Main</span></div><i>›</i></section><div className="preview-stats"><div><span>⌁</span><b>1</b><small>Result ready</small></div><div><span>⊞</span><b>2</b><small>Active medicines</small></div><div><span>✓</span><b>1</b><small>Confirmed visit</small></div></div><section className="preview-message"><span>i</span><div><strong>Your care team is up to date</strong><small>Your latest visit information is available securely.</small></div></section></div>
      </div>
    </section>

    <section className="landing-trust"><span>ONE CONNECTED PLATFORM</span><p>Designed for patients, clinical teams, pharmacies, labs, and the facilities that bring them together.</p></section>

    <section className="landing-section" id="benefits"><div className="landing-section-heading"><p className="landing-kicker">MADE FOR THE WHOLE CARE JOURNEY</p><h2>Less chasing information.<br />More time for care.</h2><p>GoodLife makes the essentials of healthcare easier to find, understand, and act on—whether you are receiving care or providing it.</p></div><div className="benefit-grid">{benefits.map(([title, description, icon]) => <article className="benefit-card" key={title}><span className="benefit-icon">{icon}</span><h3>{title}</h3><p>{description}</p></article>)}</div></section>

    <section className="landing-workflow" id="how-it-works"><div><p className="landing-kicker">HOW GOODLIFE HELPS</p><h2>One connected journey,<br />from visit to follow-up.</h2><p>Instead of relying on paper hand-offs and disconnected systems, GoodLife gives the people involved in your care a shared, up-to-date view.</p><Link className="landing-inline-link" href="/register">Start with a patient account <span>→</span></Link></div><ol>{workflow.map(([number, title, description]) => <li key={number}><span>{number}</span><div><h3>{title}</h3><p>{description}</p></div></li>)}</ol></section>

    <section className="landing-final"><div><p className="landing-kicker">YOUR HEALTH, IN ONE PLACE</p><h2>Ready to make care simpler?</h2><p>Create your patient account to get started with GoodLife.</p></div><div><Link className="button button-primary landing-cta" href="/register">Create account <span>→</span></Link><Link className="landing-footer-sign-in" href="/login">Already have an account? Sign in</Link></div></section>

    <footer className="landing-footer"><Link className="landing-brand" href="/"><span className="brand-mark">+</span>GoodLife</Link><span>Connected care for every step of your journey.</span><span>© 2026 GoodLife</span></footer>
  </main>;
}
