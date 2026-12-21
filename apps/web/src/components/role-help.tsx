import Link from 'next/link';
import { AppShell, type Role } from './app-shell';

type Guide = { title: string; summary: string; steps: string[]; note: string };
type HelpContent = { label: string; intro: string; notice: string; quickStart: string[]; guides: Guide[]; faqs: Array<[string, string]> };

const help: Record<Role, HelpContent> = {
  patient: {
    label: 'Patient portal', intro: 'A guide to managing appointments, health information, and follow-up care in one secure place.', notice: 'Only you can access your personal health information from this portal.',
    quickStart: ['Confirm your contact details in Profile.', 'Review your next appointment before you travel.', 'Check new results and prescriptions after a visit.'],
    guides: [
      { title: 'Book and manage an appointment', summary: 'Choose a suitable time and keep your care team informed if plans change.', steps: ['Open Appointments and select Book appointment.', 'Choose a preferred date, time, and reason for your visit.', 'Review the request and submit it. Check the appointment status before attending.'], note: 'If you cannot attend, cancel or reschedule as early as possible so the time can be offered to another patient.' },
      { title: 'Understand your visit history', summary: 'Your visit timeline keeps the information released to you in one place.', steps: ['Open Visits from the main menu.', 'Select a visit to review the available summary, diagnoses, and care plan.', 'Use the linked items to open released results or medications.'], note: 'Some notes and results may appear only after your care team has reviewed and released them.' },
      { title: 'Follow your medications', summary: 'Use the medication area to see current prescriptions and their dispensing progress.', steps: ['Open Medications to see active and past prescriptions.', 'Check the directions and dispensing status for each item.', 'Contact your care team if the instructions are unclear or your medication changes.'], note: 'The portal supports your care—it does not replace urgent medical advice.' },
    ],
    faqs: [['Why is some information missing?', 'Information appears when it has been reviewed and released by your care team.'], ['How do I update my details?', 'Open Profile to review your contact details. Ask your care team if a record needs correction.'], ['Can someone else use my account?', 'No. Keep your sign-in details private and sign out when you use a shared device.']],
  },
  doctor: {
    label: 'Clinical workspace', intro: 'A focused guide to reviewing patient context, documenting visits, coordinating orders, and closing the clinical loop.', notice: 'Use the clinical workspace only for patients and records you are authorised to access.',
    quickStart: ['Review your schedule and priority items at the start of a session.', 'Confirm patient identity before documenting or ordering.', 'Close each visit with clear notes and next steps.'],
    guides: [
      { title: 'Prepare for a consultation', summary: 'Start each visit with the context needed for safe, continuous care.', steps: ['Open Today and select the scheduled patient.', 'Review the patient header, allergies, current medication, and recent results.', 'Confirm the patient identity and reason for the visit before entering notes.'], note: 'Use the patient record only for care activities within your authorised assignment.' },
      { title: 'Document and close a visit', summary: 'Record a concise clinical narrative that supports the next person in the care journey.', steps: ['Capture consultation notes and relevant diagnoses.', 'Review orders, follow-up actions, and patient instructions before closing.', 'Save the draft as you work, then close the visit when documentation is complete.'], note: 'Avoid entering sensitive information that is not relevant to the patient’s care.' },
      { title: 'Coordinate prescriptions and lab orders', summary: 'Create clear orders so pharmacy and laboratory teams can act without unnecessary clarification.', steps: ['Check allergies and current medication before prescribing.', 'Record the clinical reason and any relevant instructions for the order.', 'Review returned results and communicate the next step to the patient when appropriate.'], note: 'Treat critical results according to your facility escalation process.' },
    ],
    faqs: [['Where can I find past visits?', 'Open Patients, search for the record, then review the patient timeline and visit details.'], ['When should I release a result?', 'Release or communicate results only after the appropriate clinical review.'], ['How is access recorded?', 'Care activity is logged in the audit trail to support accountability and continuity.']],
  },
  nurse: {
    label: 'Nursing workspace', intro: 'A practical guide to intake, queue coordination, vital signs, and patient hand-offs.', notice: 'Confirm patient identity before recording, changing, or viewing care information.',
    quickStart: ['Review the daily queue and expected appointments.', 'Record intake and vital signs at the point of care.', 'Escalate abnormal observations using your facility process.'],
    guides: [
      { title: 'Manage the daily queue', summary: 'Keep the patient journey moving by maintaining an accurate arrival and intake status.', steps: ['Open Queue to see scheduled and walk-in patients.', 'Confirm the patient identity and update their arrival status.', 'Use the patient record to prepare the relevant hand-off for the clinician.'], note: 'Do not mark a patient as checked in until their identity has been confirmed.' },
      { title: 'Record vital signs', summary: 'Capture observations accurately and in the right clinical context.', steps: ['Open the relevant patient visit from the queue.', 'Enter each measurement, checking units and values before saving.', 'Escalate abnormal observations according to facility guidance.'], note: 'Correct an entry through the approved workflow rather than overwriting clinical history.' },
      { title: 'Support appointments and follow-up', summary: 'Help patients understand their next practical step in the care journey.', steps: ['Use Appointments to book, reschedule, or cancel on a patient’s behalf.', 'Confirm the preferred contact method and visit details.', 'Document any relevant hand-off information for the care team.'], note: 'Only share appointment details with the patient or a verified authorised representative.' },
    ],
    faqs: [['How do I register a walk-in?', 'Use Patients to begin the approved registration process, then add the visit to the queue.'], ['What if a measurement is incorrect?', 'Follow your facility correction process so the original clinical audit trail is preserved.'], ['Can I view another branch’s queue?', 'Access is controlled by your assignment and facility permissions.']],
  },
  pharmacy: {
    label: 'Pharmacy workspace', intro: 'A role-specific guide to reviewing prescriptions, dispensing safely, and responding to inventory signals.', notice: 'Verify the prescription, patient, allergies, and selected stock before every dispensing action.',
    quickStart: ['Start with the oldest or highest-priority prescription.', 'Review allergy and interaction warnings before dispensing.', 'Record the exact stock batch and quantity supplied.'],
    guides: [
      { title: 'Review a prescription', summary: 'Make sure the prescription is complete and safe to act on before selecting stock.', steps: ['Open the prescription from the queue.', 'Confirm patient identity, medicine, dose, directions, and prescribing details.', 'Review visible allergy and safety warnings before proceeding.'], note: 'Pause and seek clarification when a prescription is incomplete or clinically concerning.' },
      { title: 'Dispense from the correct stock', summary: 'Link every supply to the selected batch and the quantity actually given.', steps: ['Choose the appropriate in-stock batch and verify expiry information.', 'Enter the quantity supplied and review the dispensing summary.', 'Complete dispensing only after the final patient and medicine check.'], note: 'Use the approved substitution process when the prescribed item is unavailable.' },
      { title: 'Respond to inventory alerts', summary: 'Keep care uninterrupted by acting early on low or expiring stock.', steps: ['Open Alerts to review low-stock and expiry notifications.', 'Confirm the stock count or batch details where required.', 'Escalate or replenish stock according to your facility inventory process.'], note: 'Do not adjust inventory without an approved reason and audit record.' },
    ],
    faqs: [['What does partly dispensed mean?', 'It indicates that some, but not all, prescribed items or quantities have been supplied.'], ['Can I change a prescription?', 'No. Contact the prescriber for clarification or an approved change.'], ['Why is a warning displayed?', 'Warnings surface information that should be checked before a medicine is supplied.']],
  },
  lab: {
    label: 'Laboratory workspace', intro: 'A practical guide to receiving orders, tracking samples, recording results, and maintaining a clear laboratory hand-off.', notice: 'Enter results carefully and release them only through your approved laboratory workflow.',
    quickStart: ['Review priority and ageing items in the active order queue.', 'Confirm the order and sample details before processing.', 'Check values and reference units before submitting a result.'],
    guides: [
      { title: 'Work the active order queue', summary: 'Use the queue to keep urgent and ageing work visible.', steps: ['Open Orders and review the current priority, status, and order age.', 'Select an order and confirm the requested tests and patient details.', 'Update the sample or processing status at the appropriate point.'], note: 'Use your facility escalation process for delayed, unsuitable, or missing samples.' },
      { title: 'Record and submit results', summary: 'Enter results in a way that supports safe clinical interpretation.', steps: ['Open the order and enter each result with the correct unit and reference context.', 'Review the entry for transcription errors before saving or submitting.', 'Attach the required report when it forms part of the result.'], note: 'Follow the critical-result notification policy in addition to submitting the result.' },
      { title: 'Maintain result integrity', summary: 'Result history must remain clear, traceable, and clinically reliable.', steps: ['Use the approved amendment workflow if a released result requires correction.', 'Record the reason for the amendment where required.', 'Do not remove or replace prior clinical values outside the approved process.'], note: 'Laboratory activity is part of the patient audit trail.' },
    ],
    faqs: [['What does order age mean?', 'It shows how long an order has been active, helping the team identify delayed work.'], ['Can I release a result immediately?', 'Release timing follows your laboratory quality and clinical review process.'], ['How do I report a critical value?', 'Follow the facility’s critical-result escalation procedure and document the required action.']],
  },
  insurance: {
    label: 'Claims workspace', intro: 'Review submitted claims, record decisions, and track settlement.', notice: 'Use claim information only for authorised coverage and payment decisions.',
    quickStart: ['Review submitted claims in the queue.', 'Check claim items and supporting visit details.', 'Record a decision with a reason when required.'],
    guides: [
      { title: 'Review a claim', summary: 'Check the claim details before making a decision.', steps: ['Open Claims and select a submitted claim.', 'Review the visit, policy, billed items, and totals.', 'Submit or decide the claim according to your organisation’s process.'], note: 'Request clarification through approved channels when information is incomplete.' },
      { title: 'Record decisions and payment', summary: 'Keep claim outcomes and settlement status current.', steps: ['Approve or reject a submitted claim.', 'Include a clear reason when rejecting.', 'Mark an approved claim paid after settlement is confirmed.'], note: 'Claim actions are recorded in the audit trail.' },
    ],
    faqs: [['Why can’t I see a claim?', 'Claims are limited by your role and organisation access.'], ['Can I change a decision?', 'Follow your organisation’s claim correction process.'], ['When should I mark a claim paid?', 'Only after settlement has been confirmed.']],
  },
  admin: {
    label: 'Administration workspace', intro: 'A secure guide to managing access, facility configuration, oversight, and operational accountability.', notice: 'Administrative access is powerful. Use it only for authorised operational tasks and keep every change accountable.',
    quickStart: ['Review the operations overview and items needing attention.', 'Invite staff with the least access needed for their role.', 'Use the audit trail to investigate changes, not personal curiosity.'],
    guides: [
      { title: 'Manage team access', summary: 'Give people only the access they need to carry out their assigned work.', steps: ['Open Users and search for the relevant team member.', 'Confirm their role, facility assignment, and access scope before making a change.', 'Invite, update, or deactivate access and review the confirmation carefully.'], note: 'Never share accounts. Each person needs an individual, traceable sign-in.' },
      { title: 'Maintain facility settings', summary: 'Keep the operational information that teams depend on accurate and current.', steps: ['Open Branches to review facility details and configuration.', 'Confirm the intended facility before changing operational settings.', 'Record changes through the approved governance process when required.'], note: 'Configuration changes can affect multiple teams. Plan and communicate them appropriately.' },
      { title: 'Use audit and operational oversight', summary: 'Use the overview and audit trail to spot risks, confirm accountability, and improve operations.', steps: ['Start on Operations overview to review access, alerts, and workflow indicators.', 'Open Audit log to filter activity by person, action, or date when investigating an authorised issue.', 'Escalate unexpected access or security concerns through the approved incident process.'], note: 'Audit information is confidential and should only be used for legitimate operational or security purposes.' },
    ],
    faqs: [['Why can’t I see every record?', 'Access is role- and facility-scoped to protect patient and operational information.'], ['How should I handle a security concern?', 'Preserve the available details and use your organisation’s security escalation process immediately.'], ['Can I edit a historical audit event?', 'No. Audit events are designed to be immutable records of activity.']],
  },
};

export function RoleHelp({ role }: { role: Role }) {
  const content = help[role];
  return <AppShell role={role} title={`${content.label} help`}>
    <div className="role-help">
      <section className="help-hero"><div><p className="eyebrow">HELP CENTRE · {content.label.toUpperCase()}</p><h2>Guidance for the work<br />you do every day.</h2><p>{content.intro}</p></div><div className="help-notice"><span>i</span><p>{content.notice}</p></div></section>
      <nav className="help-jump" aria-label="Help centre sections"><a href="#getting-started">Getting started</a><a href="#guides">Step-by-step guides</a><a href="#questions">Common questions</a></nav>
      <section className="help-start" id="getting-started"><div><p className="eyebrow">START HERE</p><h2>Your first few minutes</h2><p>Use this short checklist to get oriented before you begin.</p></div><ol>{content.quickStart.map((item, index) => <li key={item}><span>{String(index + 1).padStart(2, '0')}</span><p>{item}</p></li>)}</ol></section>
      <section className="help-guides" id="guides"><div className="help-section-heading"><p className="eyebrow">HOW TO USE GOODLIFE</p><h2>Guides for your workspace</h2><p>Follow these workflows to keep care information clear, current, and useful for the next person.</p></div><div className="guide-list">{content.guides.map((guide, index) => <article className="help-guide" key={guide.title}><header><span>{String(index + 1).padStart(2, '0')}</span><div><h3>{guide.title}</h3><p>{guide.summary}</p></div></header><ol>{guide.steps.map(step => <li key={step}>{step}</li>)}</ol><aside><b>Good practice</b><p>{guide.note}</p></aside></article>)}</div></section>
      <section className="help-faq" id="questions"><div><p className="eyebrow">COMMON QUESTIONS</p><h2>Answers when you need them.</h2><p>These answers cover the most common tasks in your workspace.</p></div><div>{content.faqs.map(([question, answer]) => <details key={question}><summary>{question}<span>+</span></summary><p>{answer}</p></details>)}</div></section>
      <section className="help-support"><div><span>?</span><div><h2>Still need help?</h2><p>Use your facility’s approved support channel for account, access, or workflow questions.</p></div></div><Link href="/login">Return to sign in →</Link></section>
    </div>
  </AppShell>;
}
