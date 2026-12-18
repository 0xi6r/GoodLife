# GoodLife Frontend Architecture

Status: draft for MVP. Companion to `backend-architecture.md`.

## 1. Purpose and scope

The frontend is a role-based single-page application (SPA) in `apps/web`. It renders a different interface per user role and talks to the Go API only. It holds no business rules that the backend does not also enforce.

In scope for MVP: patient portal, doctor, nurse, pharmacy, lab, and admin interfaces. Insurance staff and third-party interfaces are deferred (see section 12).

## 2. Principles

1. **The backend is the authority.** Hiding a button is usability, not security. Every permission is enforced by the API.
2. **Contract first.** Types and the API client are generated from `openapi.yaml`. No hand-written request or response types.
3. **One app, many roles.** Shared shell, shared components, role-specific route groups.
4. **Minimise PHI in the browser.** Patient data is held in memory only, never in localStorage, URLs, or logs.
5. **Boring and consistent.** Few libraries, one pattern per concern.

## 3. Stack

| Concern | Choice | Notes |
|---|---|---|
| Framework | Next.js (App Router), TypeScript | Used as a client-rendered SPA. See decision D1 |
| Styling | Tailwind CSS | Tokens defined in `packages/ui` |
| Components | `packages/ui` on Radix primitives | Accessible by default |
| Server state | TanStack Query | Caching, retries, invalidation |
| Forms | React Hook Form + Zod | Schemas shared in `packages/api-client` |
| API client | Generated from OpenAPI (`openapi-typescript` + `openapi-fetch`) | Typed paths and bodies |
| Dates | `date-fns` with explicit timezone handling | Facility timezone, not browser default |
| Tests | Vitest, Testing Library, Playwright | Unit, component, e2e |
| Package manager | pnpm workspaces | Shared with `packages/*` |

### D1. How Next.js is used

Next.js runs in standalone mode as a thin shell that serves the app. Pages are client components and fetch all data from the Go API in the browser. There is no server-side data fetching and no Next.js API routes.

Reason: a static export cannot handle dynamic IDs such as `/patients/[id]` without workarounds. Running the Next server avoids this and still keeps the app a SPA in behaviour.

Fallback: if Next.js adds no value in practice, migrate to Vite + React Router. Because all logic lives in components, hooks, and `packages/*`, this is a contained change.

## 4. Structure

```text
apps/web/src/
├── app/
│   ├── (public)/             # login, forgot password, reset password
│   ├── (patient)/            # patient portal
│   ├── (doctor)/
│   ├── (nurse)/
│   ├── (pharmacy)/
│   ├── (lab)/
│   ├── (admin)/
│   ├── layout.tsx            # providers: query client, auth, theme
│   └── not-found.tsx
├── components/
│   ├── shell/                # app frame, sidebar, topbar, branch switcher
│   ├── patient/              # patient summary, timeline, health info cards
│   ├── appointments/         # calendar, slot picker, appointment card
│   ├── records/              # visit view, notes editor, diagnoses, vitals chart
│   ├── prescriptions/        # prescription builder, pharmacy queue item
│   ├── lab/                  # order form, result entry, result table
│   └── shared/               # data table, empty state, confirm dialog, status badge
├── hooks/                    # useSession, usePermission, usePatient, useIdleTimeout
├── lib/
│   ├── api.ts                # configured API client instance
│   ├── auth/                 # session, token refresh, route guards
│   ├── permissions.ts        # permission constants and helpers
│   └── format.ts             # dates, names, units
└── types/                    # frontend-only types (generated API types are not here)
```

Rules:
- Feature components in `components/<feature>` do not import from another feature. Shared pieces move to `shared/` or `packages/ui`.
- Pages are thin. They compose components and hooks.
- Anything reusable across apps goes to `packages/ui` (visual) or `packages/api-client` (API and schemas).

## 5. Roles and routes

Each role has a route group. Layout for the group sets navigation and guards access.

| Role | Base path | MVP screens |
|---|---|---|
| Patient | `/patient` | Dashboard, appointments (list, book), visit history, visit detail with lab results, medications, insurance and claims, profile |
| Doctor | `/doctor` | Today's schedule, patient search, patient record, visit workspace (notes, diagnoses, vitals, prescribe, order labs), lab results inbox |
| Nurse | `/nurse` | Schedule and queue, patient search, record vitals, patient record (limited) |
| Pharmacy | `/pharmacy` | Prescription queue, prescription detail and dispense, inventory list, low stock and expiry alerts |
| Lab | `/lab` | Order queue, order detail and result entry, completed orders |
| Admin | `/admin` | Users, roles, branches, audit log viewer |

Dynamic routes use IDs: `/doctor/patients/[patientId]`, `/doctor/visits/[visitId]`, `/pharmacy/prescriptions/[id]`, `/lab/orders/[id]`. IDs are opaque UUIDs, never national IDs or names.

After login the user is redirected to their role's home. A user with multiple roles is not supported in MVP.

## 6. Authentication and session

Flow:
1. `POST /auth/login` returns a short-lived access token in the body and sets a refresh token as an `HttpOnly`, `Secure`, `SameSite=Strict` cookie.
2. The access token is kept in memory only (a module variable or context), never in localStorage or sessionStorage.
3. The API client attaches `Authorization: Bearer <token>` to each request.
4. On a `401`, the client calls `POST /auth/refresh` once, then retries the request. If refresh fails, clear state and redirect to login.
5. On page reload the app calls `/auth/refresh` to restore the session, then `GET /me`.
6. `useIdleTimeout` logs the user out after inactivity (default 15 minutes, configurable), with a warning dialog before expiry.

`GET /me` returns user id, role, name, assigned branches, and the permission list. This is the single source for client-side gating.

Deployment note: the web app and API are served from the same origin through a reverse proxy (`/api` goes to the Go service). This keeps the cookie first-party and avoids CORS.

## 7. Authorization in the UI

- Route groups check the role in their layout and redirect on mismatch.
- `usePermission('prescription.create')` and a `<Can permission="...">` component show or hide controls based on `/me`.
- Branch context: staff with several branches pick an active branch in the shell. The active branch is sent as `X-Branch-ID` on requests and the API validates it against the user's assignments.
- A `403` from the API shows a generic "not allowed" state. It never reveals whether the record exists.

## 8. Data fetching and state

- All server data goes through TanStack Query using the generated client. No ad-hoc `fetch`.
- Query keys: `[module, resource, params]`, for example `['appointments', 'list', { date, providerId }]`.
- Mutations invalidate affected keys. Where a user expects instant feedback (for example marking a notification read), use optimistic updates. Never use them for clinical writes (prescriptions, results, dispensing).
- Defaults: `staleTime` 30 seconds for lists, 0 for clinical detail views, no refetch-on-focus for forms in progress.
- Local UI state stays in components. Global client state is limited to session, active branch, and theme (React context). No Redux.
- Lists use cursor pagination from the API. Tables are server-paginated and server-searchable.

## 9. Forms and validation

- React Hook Form with Zod schemas.
- Schemas for shared shapes (patient, prescription item, vitals) live in `packages/api-client` so they match backend validation rules.
- The server remains authoritative. API validation errors (`422`, field-level) are mapped back onto form fields.
- Clinical forms (visit notes, result entry) autosave drafts to the API, not to the browser, and warn on unsaved navigation.
- Vitals inputs use unit-aware fields with plausible-range warnings (not hard blocks).

## 10. UI system and key components

`packages/ui` provides tokens, primitives (Button, Input, Select, Dialog, Table, Toast, Tabs), and layout helpers.

Healthcare-specific components in `apps/web`:
- **PatientHeader:** name, age, sex, allergies banner, active branch. Always visible in the patient record and visit workspace.
- **AllergyBanner:** persistent and prominent, shown in prescribing flows.
- **VisitTimeline:** visits with notes, vitals, lab results, and prescriptions in chronological order.
- **VitalsChart:** trends per vital sign.
- **PrescriptionBuilder:** drug search, dose, frequency, duration, quantity, with allergy and interaction warnings returned by the API.
- **ResultTable:** value, unit, reference range, and abnormal flag.
- **StatusBadge:** one component for appointment, prescription, lab order, and claim states, with colours defined once.
- **DataTable:** server-paginated, sortable, accessible.

Design requirements:
- Responsive. Patient portal is mobile-first. Staff screens are desktop-first and tablet-usable.
- WCAG 2.1 AA: keyboard navigation, focus states, labels, contrast, no colour-only meaning (abnormal results also show a text or icon flag).
- Loading skeletons, empty states, and error states on every data view.
- Light theme only for MVP.

## 11. Security and privacy in the browser

- No PHI in localStorage, sessionStorage, cookies (other than the opaque refresh token), URLs, query strings, page titles, or console logs.
- No third-party analytics or session-replay tools on authenticated pages.
- Strict Content Security Policy, no inline scripts, `frame-ancestors 'none'`.
- Sensitive views set `Cache-Control: no-store` through the reverse proxy. Query cache is cleared on logout.
- Printing or exporting records is limited to explicit actions, and each is audited by the API.
- Errors shown to users are generic. Details go to the error reporter with PHI scrubbed (error reporter is configured with a scrubbing filter before any use).

## 12. Deferred from MVP

- Insurance staff and third-party portals.
- Multi-role users.
- Notifications beyond in-app (email, SMS).
- Offline support.
- Localisation (structure strings so it can be added; English only at first).
- Dark theme.

## 13. Testing

| Level | Tool | Covers |
|---|---|---|
| Unit | Vitest | Formatters, permission helpers, schemas |
| Component | Testing Library | Forms, tables, gated controls |
| End-to-end | Playwright | Login, book appointment, doctor visit with prescription and lab order, pharmacy dispense, lab result entry |
| Accessibility | axe in Playwright | Key screens |
| Contract | Generated client compile check in CI | Fails build when `openapi.yaml` breaks the frontend |

E2E tests run against the API and a seeded Postgres in Compose. Role access is tested: each role attempts routes belonging to the others and must be refused.

## 14. Configuration and build

- Environment variables via `NEXT_PUBLIC_*` limited to non-secret values (API base path, app name, idle timeout).
- No secrets in the frontend bundle.
- `pnpm gen:api` regenerates the client from `apps/api/api/openapi.yaml`. CI fails if generated files are stale.
- Docker image built from `infra/`, served behind the same reverse proxy as the API.

## 15. MVP build order

1. Shell, theme, `packages/ui` primitives, generated client, login and session, route guards.
2. Patient portal: dashboard, book and view appointments, visit history.
3. Doctor and nurse: schedule, patient search, patient record, vitals entry, visit workspace.
4. Prescribing, pharmacy queue and dispensing, inventory view.
5. Lab orders, result entry, results shown to doctor and patient.
6. Admin: users, branches, audit log viewer.
7. Insurance view for patients (policies and claim status).

## 16. Open decisions

- Next.js standalone versus Vite (D1), confirm after first sprint.
- Design system source: build from scratch on Radix or adopt shadcn/ui as a starting point.
- Facility timezone handling when branches span timezones.
- Error reporting vendor, and how PHI scrubbing is verified.