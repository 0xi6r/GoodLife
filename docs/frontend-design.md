# GoodLife Frontend Design

Status: draft for MVP development. Builds on `frontend-architecture.md`. Use this as the build reference: tokens, layouts, screen specs, component contracts, and patterns.

## 0. Decisions applied in this doc

These close open items from the architecture doc. Change them here first if you disagree.

| # | Decision | Effect on UI |
|---|---|---|
| A1 | Doctors search patients within their active branch and open any patient they have a visit or appointment with. Opening another patient requires a reason (logged). | Patient search shows "Open with reason" dialog when no relationship exists |
| A2 | Lab results are hidden from patients until a doctor releases them. | Patient result rows show "Awaiting doctor review" until released; doctor gets a "Release" action |
| A3 | Patients self-register with email and phone, and are linked to a patient record by front desk (nurse) verification. | Patient sees "Verify your account at the facility" state until linked |
| A4 | Facility timezone is `Africa/Nairobi`; all times display in the branch timezone. | `format.ts` takes the branch timezone |
| A5 | Single role per user. | No role switcher |
| A6 | Light theme only. English only, strings in one file for later localisation. | `src/lib/strings.ts` |

## 1. Design tokens

Defined once in `packages/ui/tokens` and exposed as Tailwind theme values and CSS variables.

### Colour

| Token | Value | Use |
|---|---|---|
| `brand-600` | `#0F766E` | Primary actions, active nav |
| `brand-700` | `#115E59` | Primary hover |
| `brand-50` | `#F0FDFA` | Selected row, subtle highlight |
| `neutral-900` | `#111827` | Body text |
| `neutral-600` | `#4B5563` | Secondary text |
| `neutral-300` | `#D1D5DB` | Borders |
| `neutral-50` | `#F9FAFB` | App background |
| `white` | `#FFFFFF` | Surfaces |
| `danger-600` | `#B91C1C` | Destructive, allergies, critical results |
| `warning-600` | `#B45309` | Warnings, abnormal results, low stock |
| `success-600` | `#15803D` | Completed, normal |
| `info-600` | `#1D4ED8` | Informational, in progress |

Contrast: text on surfaces meets 4.5:1. Status is never conveyed by colour alone (always paired with text or icon).

### Status colour map (single source for `StatusBadge`)

| Domain | State | Tone | Label |
|---|---|---|---|
| Appointment | requested | neutral | Requested |
| | confirmed | info | Confirmed |
| | checked_in | info | Checked in |
| | completed | success | Completed |
| | cancelled | neutral | Cancelled |
| | no_show | warning | No show |
| Prescription | issued | info | Issued |
| | partially_dispensed | warning | Partly dispensed |
| | dispensed | success | Dispensed |
| | cancelled / expired | neutral | Cancelled / Expired |
| Lab order | ordered | neutral | Ordered |
| | sample_collected | info | Sample collected |
| | in_progress | info | In progress |
| | resulted | success | Resulted |
| Claim | draft | neutral | Draft |
| | submitted | info | Submitted |
| | approved | success | Approved |
| | rejected | danger | Rejected |
| | paid | success | Paid |
| Result flag | normal | success | Normal |
| | high / low | warning | High / Low |
| | critical | danger | Critical |

### Typography, spacing, shape

- Font: Inter (system sans fallback). Mono for IDs and batch numbers.
- Scale: 12 caption, 14 body (default for staff screens), 16 body (patient portal), 20 heading-3, 24 heading-2, 30 heading-1.
- Spacing: 4px base grid (4, 8, 12, 16, 24, 32, 48).
- Radius: 6px controls, 10px cards. Shadow: one subtle card shadow, one overlay shadow.
- Tap targets: 44px minimum on the patient portal, 36px minimum on staff screens.
- Breakpoints: 640 (sm), 768 (md), 1024 (lg), 1280 (xl).

## 2. App shell

```text
┌──────────────────────────────────────────────────────────────┐
│ ☰  GoodLife        [Branch: Kisumu Main ▾]   🔔3   User ▾    │  topbar 56px
├───────────┬──────────────────────────────────────────────────┤
│ Dashboard │  Page title                         [Primary btn]│
│ Schedule  │  ───────────────────────────────────────────────│
│ Patients  │                                                  │
│ Labs      │   page content                                   │
│ ...       │                                                  │
│           │                                                  │
└───────────┴──────────────────────────────────────────────────┘
 sidebar 240px (collapses to icons at md, drawer on mobile)
```

- Patient portal uses a bottom tab bar on mobile, sidebar on desktop.
- Branch switcher shows only for staff with more than one branch. Changing branch clears cached queries.
- Notification bell opens a popover with the latest 10 and a link to the full list.
- User menu: profile, change password, sign out.
- Idle warning dialog 60 seconds before timeout with "Stay signed in".

### Navigation per role

| Role | Items |
|---|---|
| Patient | Home, Appointments, Visits, Medications, Insurance, Profile |
| Doctor | Today, Patients, Lab results, Prescriptions |
| Nurse | Queue, Patients, Appointments |
| Pharmacy | Queue, Inventory, Alerts |
| Lab | Orders, Completed |
| Admin | Users, Branches, Tariffs, Audit log |

## 3. Shared patterns

### Page states (every data view implements all four)

| State | Pattern |
|---|---|
| Loading | Skeleton matching final layout, no spinners over content |
| Empty | Icon, one-line explanation, one primary action where relevant |
| Error | Inline panel: plain message, "Try again" button, request ID shown small for support |
| Forbidden | "You don't have access to this page." with link home |

### Messages
- Success toast for non-clinical actions. Clinical writes show an inline confirmation with timestamp (for example "Prescription issued at 14:32").
- Destructive or irreversible actions (cancel appointment, dispense, release result) use a confirm dialog that restates the object.
- Field errors appear under the field; a summary at the top of the form for long forms.

### Tables
- Server-paginated, cursor-based, 25 rows default.
- Search input debounced at 300 ms. Filters reflected in the URL query string (non-PHI filters only: status, date range). Patient names and IDs are never put in the URL.
- Row click opens the detail; row actions in a kebab menu.

### Forms
- Labels above inputs, required marked in the label text ("required" word, not only an asterisk).
- Submit button disabled while pending, shows pending text.
- Unsaved changes prompt on navigation for clinical forms.

## 4. Key user flows

1. **Patient books an appointment:** Appointments → Book → choose branch and provider → pick date → pick slot → reason → confirm → appears as Requested/Confirmed.
2. **Doctor visit:** Today → open appointment → Start visit → record or review vitals → write notes → add diagnoses → prescribe and/or order labs → Close visit.
3. **Pharmacy dispense:** Queue → open prescription → review patient, allergies, items → choose batch per item (suggested by expiry) → confirm quantities → Dispense.
4. **Lab result:** Orders queue → open order → mark sample collected → enter result per test → submit → doctor notified → doctor reviews and releases to patient.
5. **Claim tracking:** Visit closes → claim draft appears for insurance staff or admin → status updated → patient sees status.

## 5. Screen specifications

Notation: **API** lists calls made on load and on action. Permissions are those from `/me`.

### 5.1 Public

| Screen | Route | Notes |
|---|---|---|
| Login | `/login` | Email, password, submit. Generic error "Email or password is incorrect". Lockout message after repeated failures. |
| Register (patient) | `/register` | Name, email, phone, password. After submit shows "Verify your account at the facility" |
| Forgot / reset password | `/forgot`, `/reset?token=` | Always show the same confirmation after request |

### 5.2 Patient portal

| Screen | Route | API | Content and actions |
|---|---|---|---|
| Home | `/patient` | `GET /me`, `GET /appointments?upcoming=true`, `GET /notifications` | Next appointment card, recent results released, quick action "Book appointment" |
| Appointments | `/patient/appointments` | `GET /appointments` | Tabs Upcoming / Past, cancel (confirm), book button |
| Book | `/patient/appointments/new` | `GET /branches`, `GET /providers`, `GET /providers/{id}/availability` | Stepper: branch → provider → date and slot → reason → confirm |
| Visits | `/patient/visits` | `GET /patients/{id}/visits` | Timeline of visits, status, provider |
| Visit detail | `/patient/visits/[visitId]` | `GET /visits/{id}` | Summary, diagnoses, vitals, prescriptions, released lab results |
| Medications | `/patient/medications` | `GET /patients/{id}/prescriptions` | Current and past prescriptions with dispensing status |
| Insurance | `/patient/insurance` | `GET /patients/{id}/policies`, `GET /claims?patient=me` | Policies, claims list with status badge |
| Profile | `/patient/profile` | `GET/PATCH /me`, `GET /patients/{id}` | Contact details editable; allergies read-only with note to tell staff |

Unverified patient (A3): all pages except Profile show an empty-state panel explaining verification.

### 5.3 Doctor

| Screen | Route | API | Content and actions |
|---|---|---|---|
| Today | `/doctor` | `GET /appointments?provider=me&date=today` | Timeline of today's appointments with status, "Start visit" |
| Patients | `/doctor/patients` | `GET /patients?q=` | Search by name, MRN, phone. Table, row opens record |
| Patient record | `/doctor/patients/[patientId]` | `GET /patients/{id}`, `/allergies`, `/visits`, `/vitals` | Header, tabs Overview, Visits, Vitals, Labs, Medications |
| Visit workspace | `/doctor/visits/[visitId]` | `GET /visits/{id}`; writes to notes, diagnoses, vitals, prescriptions, lab-orders | See 6.1 |
| Lab results | `/doctor/labs` | `GET /lab-orders?orderedBy=me&status=resulted` | Inbox with unreviewed first, review and release |
| Prescriptions | `/doctor/prescriptions` | `GET /prescriptions?prescriber=me` | List with dispensing status |

### 5.4 Nurse

| Screen | Route | API | Content and actions |
|---|---|---|---|
| Queue | `/nurse` | `GET /appointments?branch=active&date=today` | Check in patients, open vitals form |
| Patients | `/nurse/patients` | `GET /patients?q=` | Search, verify and link patient accounts (A3), register walk-in patient |
| Record vitals | `/nurse/visits/[visitId]/vitals` | `POST /visits/{id}/vitals` | Vitals form (7.3) |
| Appointments | `/nurse/appointments` | `GET/POST /appointments` | Book on behalf, reschedule, cancel |

### 5.5 Pharmacy

| Screen | Route | API | Content and actions |
|---|---|---|---|
| Queue | `/pharmacy` | `GET /prescriptions?status=issued,partially_dispensed&branch=active` | Oldest first, patient, prescriber, item count, age |
| Dispense | `/pharmacy/prescriptions/[id]` | `GET /prescriptions/{id}`, `GET /inventory?drug=` , `POST /prescriptions/{id}/dispense` | See 6.2 |
| Inventory | `/pharmacy/inventory` | `GET /inventory`, `POST /inventory/{id}/adjust`, `POST /inventory/receive` | Table by drug and batch, expiry highlighting, receive stock, adjust with reason |
| Alerts | `/pharmacy/alerts` | `GET /inventory/alerts` | Low stock, expiring within 60 days, expired |

### 5.6 Lab

| Screen | Route | API | Content and actions |
|---|---|---|---|
| Orders | `/lab` | `GET /lab-orders?status=ordered,sample_collected,in_progress` | Queue with priority and age |
| Order detail | `/lab/orders/[id]` | `GET /lab-orders/{id}`, `POST /lab-orders/{id}/results` | See 6.3 |
| Completed | `/lab/completed` | `GET /lab-orders?status=resulted` | History, amend a result (reason required) |

### 5.7 Admin

| Screen | Route | API | Content and actions |
|---|---|---|---|
| Users | `/admin/users` | `GET/POST/PATCH /users` | Create staff, assign role and branches, deactivate, reset password |
| Branches | `/admin/branches` | `GET/POST/PATCH /branches` | Branch details, timezone |
| Tariffs | `/admin/tariffs` | `GET/POST/PATCH /tariffs` | Price list for consultations, lab tests, drugs |
| Audit log | `/admin/audit` | `GET /audit-logs` | Filters actor, patient, action, date range, export |

## 6. Key screen layouts

### 6.1 Doctor visit workspace

```text
┌────────────────────────────────────────────────────────────────┐
│ PatientHeader: Jane Wanjiru · 34 F · MRN 000123                │
│ ⚠ ALLERGIES: Penicillin (severe), Sulfa (mild)                 │
├──────────────────────────────┬─────────────────────────────────┤
│ Tabs: Notes | Diagnoses |    │ Side panel                      │
│       Orders | History       │  Vitals today (BP 120/80 …)     │
│                              │  Last visit summary             │
│ [ Note editor           ]    │  Recent lab results             │
│ [ autosaves as draft    ]    │  Active medications             │
│                              │                                 │
│ Orders tab:                  │                                 │
│  + Prescribe   + Order lab   │                                 │
├──────────────────────────────┴─────────────────────────────────┤
│ Draft saved 14:31                       [Save]  [Close visit]  │
└────────────────────────────────────────────────────────────────┘
```

Behaviour:
- Draft notes autosave every 10 seconds and on blur via `PUT /visits/{id}/notes/draft`.
- Close visit validates: at least one note and one diagnosis. Confirm dialog warns that notes become locked and later changes are amendments.
- After closing, the page becomes read-only with an "Add amendment" action.
- Prescribe and Order lab open drawers (no page change).

### 6.2 Pharmacy dispense

```text
┌────────────────────────────────────────────────────────────────┐
│ Prescription #A1B2 · Issued 14:35 by Dr. Otieno                │
│ Patient: Jane Wanjiru · 34 F        ⚠ Allergies: Penicillin    │
├────────────────────────────────────────────────────────────────┤
│ Item                 Qty  Batch (suggested)        Dispense    │
│ Amoxicillin 500mg    21   B-2291 exp 03/27 ▾       [21]  ⚠     │
│   ⚠ Conflicts with recorded allergy: Penicillin                │
│ Paracetamol 500mg    12   B-1044 exp 11/27 ▾       [12]        │
│ Out of stock? [Flag to prescriber]                             │
├────────────────────────────────────────────────────────────────┤
│                              [Cancel]   [Dispense selected]    │
└────────────────────────────────────────────────────────────────┘
```

Behaviour:
- Batch select defaults to earliest expiry with enough stock. Expired batches are not selectable.
- Allergy or interaction warnings come from the API (`warnings[]` on the prescription). A warning row requires the pharmacist to tick "I have reviewed this" and enter a note before Dispense is enabled.
- Partial dispensing allowed: quantity can be lowered; remainder stays in the queue.
- Dispense sends an `Idempotency-Key` generated when the screen opens. A double-click or retry cannot dispense twice.
- On `409 insufficient_stock`, the row refreshes with current stock and shows the message inline.

### 6.3 Lab result entry

```text
┌────────────────────────────────────────────────────────────────┐
│ Order #L778 · Ordered by Dr. Otieno · Jane Wanjiru, 34 F       │
│ Status: Sample collected  [Mark in progress]                   │
├────────────────────────────────────────────────────────────────┤
│ Test           Result   Unit    Reference     Flag     Notes   │
│ Hemoglobin     [ 9.8 ]  g/dL    12.0 – 15.5   Low ▲             │
│ WBC            [ 6.2 ]  10^9/L  4.0 – 11.0    Normal            │
│ Attach report  [ choose file ]                                 │
├────────────────────────────────────────────────────────────────┤
│                                [Save draft]  [Submit results]  │
└────────────────────────────────────────────────────────────────┘
```

Behaviour:
- Flag is computed client-side from the reference range as a suggestion and confirmed by the server on save. The technician can override with a reason.
- Critical values prompt a confirm dialog: "This value is critical. The ordering doctor will be alerted immediately."
- Submitted results are read-only; "Amend" opens a reason field.

### 6.4 Patient home (mobile-first)

```text
┌──────────────────────┐
│ Hello, Jane          │
│ ┌──────────────────┐ │
│ │ Next appointment │ │
│ │ Tue 22 Dec 10:30 │ │
│ │ Dr. Otieno       │ │
│ │ Kisumu Main      │ │
│ └──────────────────┘ │
│ Results ready (1)  › │
│ Prescriptions    ›   │
│ [ Book appointment ] │
├──────────────────────┤
│ Home Appts Visits ⋯  │
└──────────────────────┘
```

## 7. Component contracts

Types shown are the intended public props. Generated API types come from `@goodlife/api-client`.

### 7.1 Shared

```ts
// StatusBadge
type StatusDomain = 'appointment' | 'prescription' | 'labOrder' | 'claim' | 'resultFlag';
interface StatusBadgeProps { domain: StatusDomain; status: string; }

// DataTable
interface DataTableProps<T> {
  columns: ColumnDef<T>[];
  data: T[];
  isLoading: boolean;
  nextCursor?: string;
  onLoadMore: () => void;
  onRowClick?: (row: T) => void;
  emptyState: React.ReactNode;
}

// ConfirmDialog
interface ConfirmDialogProps {
  open: boolean;
  title: string;
  description: string;        // restate the object being acted on
  confirmLabel: string;
  tone?: 'default' | 'danger';
  onConfirm: () => void | Promise<void>;
  onCancel: () => void;
}

// Can
interface CanProps { permission: Permission; fallback?: React.ReactNode; children: React.ReactNode; }
```

### 7.2 Clinical

```ts
interface PatientHeaderProps {
  patient: { id: string; mrn: string; fullName: string; dob: string; sex: 'F' | 'M' | 'O' };
  allergies: Allergy[];     // renders AllergyBanner when non-empty, "No known allergies" otherwise
  sticky?: boolean;
}

interface PrescriptionBuilderProps {
  visitId: string;
  patientId: string;
  allergies: Allergy[];
  onIssued: (prescriptionId: string) => void;
}
// Item fields: drug (async search), dose, frequency (preset or text), durationDays, quantity (auto-suggested, editable), instructions.
// Warnings returned by POST /visits/{id}/prescriptions:validate are shown before submit; severe allergy conflict requires an override reason.

interface SlotPickerProps {
  providerId: string;
  branchId: string;
  value?: { startsAt: string };
  onChange: (slot: { startsAt: string; endsAt: string }) => void;
}

interface ResultEntryRowProps {
  item: LabOrderItem;
  value: ResultDraft;
  onChange: (v: ResultDraft) => void;
}

interface VitalsFormProps { visitId: string; onSaved: () => void; }
interface VitalsChartProps { patientId: string; metric: 'bp' | 'heartRate' | 'temperature' | 'spo2' | 'weight'; range: '30d' | '6m' | '1y'; }
interface VisitTimelineProps { patientId: string; audience: 'patient' | 'staff'; }  // audience filters unreleased results and staff-only notes
```

### 7.3 Vitals form fields and ranges

| Field | Unit | Hard limits | Warn outside |
|---|---|---|---|
| Systolic BP | mmHg | 40–300 | 90–140 |
| Diastolic BP | mmHg | 20–200 | 60–90 |
| Heart rate | bpm | 20–250 | 50–100 |
| Temperature | °C | 30–45 | 36.0–37.5 |
| SpO2 | % | 50–100 | below 94 |
| Weight | kg | 0.5–400 | none |
| Height | cm | 20–260 | none |

Hard limits block submit. Warn ranges show an amber note "Outside usual range, check the value" and still allow submit.

## 8. Code patterns

### 8.1 API client

```ts
// src/lib/api.ts
import createClient from 'openapi-fetch';
import type { paths } from '@goodlife/api-client';
import { getAccessToken, refreshSession, clearSession } from './auth/session';
import { getActiveBranchId } from './auth/branch';

export const api = createClient<paths>({ baseUrl: '/api/v1' });

api.use({
  async onRequest({ request }) {
    const token = getAccessToken();
    if (token) request.headers.set('Authorization', `Bearer ${token}`);
    const branch = getActiveBranchId();
    if (branch) request.headers.set('X-Branch-ID', branch);
    return request;
  },
  async onResponse({ request, response }) {
    if (response.status === 401 && !request.url.includes('/auth/')) {
      const ok = await refreshSession();          // single in-flight refresh shared by callers
      if (ok) return fetch(new Request(request, { headers: authHeaders() }));
      clearSession();
    }
    return response;
  },
});
```

### 8.2 Query keys and hooks

```ts
// src/lib/queryKeys.ts
export const qk = {
  me: ['me'] as const,
  appointments: { list: (p: object) => ['appointments', 'list', p] as const, detail: (id: string) => ['appointments', id] as const },
  patients: { list: (q: string) => ['patients', 'list', q] as const, detail: (id: string) => ['patients', id] as const },
  visits: { detail: (id: string) => ['visits', id] as const },
  prescriptions: { queue: (branch: string) => ['prescriptions', 'queue', branch] as const },
  labOrders: { queue: (branch: string) => ['labOrders', 'queue', branch] as const },
};
```

Rule: a mutation lists the keys it invalidates next to the mutation, for example dispensing invalidates `prescriptions.queue`, `prescriptions.detail`, and inventory.

### 8.3 Route guard

```tsx
// src/app/(doctor)/layout.tsx
export default function DoctorLayout({ children }: { children: React.ReactNode }) {
  return (
    <RequireRole role="doctor">
      <AppShell nav={doctorNav}>{children}</AppShell>
    </RequireRole>
  );
}
```

`RequireRole` waits for session restore (shows skeleton shell), redirects to `/login` when unauthenticated, shows Forbidden when the role does not match.

### 8.4 Error mapping

The API returns RFC 7807 problems. A single `toFormErrors(problem)` maps `errors[].field` to React Hook Form `setError`. Known `code` values map to user messages in `strings.ts`:

| API code | Message |
|---|---|
| `slot_unavailable` | That time is no longer available. Please choose another. |
| `insufficient_stock` | Not enough stock in the selected batch. |
| `allergy_conflict` | This drug conflicts with a recorded allergy. |
| `visit_closed` | This visit is closed. Add an amendment instead. |
| `version_conflict` | This record was changed by someone else. Reload to see the latest. |
| `forbidden` | You don't have access to this. |
| `rate_limited` | Too many attempts. Try again in a few minutes. |

## 9. Form schemas (Zod, shared in `packages/api-client`)

```ts
export const bookAppointmentSchema = z.object({
  branchId: z.string().uuid(),
  providerId: z.string().uuid(),
  startsAt: z.string().datetime(),
  reason: z.string().min(3).max(500),
});

export const prescriptionItemSchema = z.object({
  drugId: z.string().uuid(),
  dose: z.string().min(1).max(100),
  frequency: z.string().min(1).max(100),
  durationDays: z.number().int().min(1).max(365),
  quantity: z.number().int().min(1).max(10000),
  instructions: z.string().max(500).optional(),
});

export const vitalsSchema = z.object({
  systolic: z.number().int().min(40).max(300).optional(),
  diastolic: z.number().int().min(20).max(200).optional(),
  heartRate: z.number().int().min(20).max(250).optional(),
  temperature: z.number().min(30).max(45).optional(),
  spo2: z.number().int().min(50).max(100).optional(),
  weight: z.number().min(0.5).max(400).optional(),
  height: z.number().min(20).max(260).optional(),
}).refine(v => Object.values(v).some(x => x !== undefined), 'Enter at least one measurement');

export const labResultSchema = z.object({
  orderItemId: z.string().uuid(),
  value: z.string().min(1).max(100),
  unit: z.string().max(30),
  flag: z.enum(['normal', 'low', 'high', 'critical']),
  flagOverrideReason: z.string().max(300).optional(),
});
```

## 10. Accessibility and quality checklist (per screen)

- Keyboard-only completion of every flow, visible focus, logical tab order.
- Dialogs trap focus and return it on close. Drawers use the same primitive.
- Every input has a programmatic label. Errors are announced (`aria-live="polite"`).
- Tables have header cells with scope. Row actions reachable by keyboard.
- Status and flags have text, not colour alone.
- Works at 200% zoom and at 360px width on the patient portal.
- No PHI in `document.title`, URLs, or console output.
- `data-testid` on primary actions and key regions for Playwright.

## 11. Definition of done (frontend feature)

1. Uses generated client types, no hand-written API types.
2. Loading, empty, error, forbidden states implemented.
3. Permission-gated controls use `Can` or `usePermission`.
4. Zod schema shared where the form maps to an API body.
5. Unit and component tests for logic and forms; Playwright test for the main flow and a refusal test for another role.
6. Axe check passes.
7. Reviewed on mobile width for patient screens and tablet width for staff screens.

## 12. Build sequence with deliverables

| Sprint | Deliverables |
|---|---|
| 1 | Tokens, `packages/ui` primitives, shell, login, session and refresh, route guards, API client generation in CI |
| 2 | Patient portal: home, appointments (list, book, cancel), profile |
| 3 | Nurse queue and check-in, patient search and verification, vitals form; doctor Today and patient record |
| 4 | Visit workspace: notes autosave, diagnoses, close visit; prescription builder |
| 5 | Pharmacy queue, dispense, inventory, alerts |
| 6 | Lab queue, result entry, doctor release flow, patient results view |
| 7 | Admin users, branches, tariffs, audit log; patient insurance and claims view |
| 8 | Hardening: accessibility pass, idle timeout, error reporting with scrubbing, e2e coverage |
