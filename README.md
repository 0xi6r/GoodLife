# GoodLife

A multi-branch facility health management system. GoodLife gives patients, clinical staff, pharmacy, lab, and administrators one shared platform for appointments, medical records, prescriptions, lab results, and insurance claims, with integrations to insurers, government agencies, and other medical providers.

![home page](/apps/web/public/home.png)

## Goals

- Keep one authoritative record per patient, accessible across all branches.
- Remove paper and manual hand-offs between consultation, lab, and pharmacy.
- Give patients direct access to their own health information, visits, and claims.
- Make insurance claims traceable from visit to settlement.
- Enforce strict role-based access to sensitive health data, with a full audit trail.
- Expose a clean API so external systems can integrate without touching internals.

## Non-goals (initial release)

- Telemedicine / video consultation.
- Payments processing beyond recording billing and claim status.
- Native mobile apps (the web SPA is responsive).
- Medical device integration.

## Users and roles

| Role | Description |
|---|---|
| Patient | Receives care; manages appointments; views own records, lab results, and claims |
| Doctor | Treats patients; reviews records; prescribes drugs; orders lab tests |
| Nurse | Supports care; records vitals; manages schedules and patient intake |
| Pharmacist | Receives prescriptions and dispenses drugs |
| Lab technician | Processes test orders and publishes results |
| Insurance | Insurer accounts that receive and respond to claims |
| Third party | Gov agencies and external medical providers with scoped, audited access |
| Drug store | Pharmacy inventory (stock, batches, expiry, reorder levels) |
| Admin (privileged) | Manages users, roles, branches, and system configuration |

Access is enforced per role and per branch. Staff only see patients and data they are authorised for.

## Functionality

### Patients
- Register, log in, and manage their profile.
- Book, reschedule, and cancel appointments.
- View health information: visit history, diagnoses, vitals, allergies, and medications.
- View lab test records per visit.
- View insurance details and claim status.
- Miscellaneous info: facility details, branch locations, notices, and contact information.

### Medical staff (doctors and nurses)
- Search for and view patient information.
- Schedule and manage appointments and their own availability.
- Record visit notes, diagnoses, and reviews of patient visits.
- Record vitals (nurses).
- Prescribe drugs and send them directly to the pharmacy (doctors).
- Order lab tests and receive results (doctors).
- Refer patients to other providers.

### Pharmacy
- Receive prescriptions issued by doctors.
- Verify and issue (dispense) prescribed drugs, and record each dispensing against the prescription.
- Flag out-of-stock items and substitutions for doctor approval.
- Manage drug store inventory: stock levels, batches, expiry dates, and reorder alerts.
- Check drug interaction and allergy warnings before dispensing.

### Lab
- Receive test orders from doctors.
- Record results and attach reports.
- Send results to the ordering doctor and update the patient profile automatically.
- Track sample status from collection to result.

### Insurance
- Link patients to insurance providers and policies.
- Generate claims from visits, procedures, lab tests, and dispensed drugs.
- Submit claims to insurers and track status (submitted, approved, rejected, paid).
- Receive approvals and rejections back from insurers.

### Admin (privileged)
- Create and manage users, roles, and permissions.
- Manage branches, departments, and facility settings.
- Configure integrations and access for third parties.
- View audit logs and system reports.
- Make system-level changes; every admin action is logged.

## Integrations

- **Insurance companies:** eligibility checks, claim submission, and claim status updates.
- **Government agencies:** statutory reporting, disease notifications, and patient identity or registry lookups where applicable.
- **Other medical providers:** referrals and sharing of records, with patient consent.

Integrations go through a dedicated integration layer. Each external party gets its own credentials and scoped permissions, and every exchange is logged.

## Architecture

### Frontend
- Single-page application (SPA).
- UI is driven by user type: each role gets its own views and navigation after login.
- Talks to the backend only through the API.

### Backend
- Written in Go, API-based.
- Stateless HTTP service; authentication with JWT and role-based access control (RBAC).
- Planned stack: chi (routing), pgx/v5 (database), golang-jwt (auth), golang-migrate (migrations), zap (logging), viper (configuration).
- Organised into modules, each owning its domain logic and schema.

### Database
- Relational, PostgreSQL.
- Domain-scoped schemas per module.
- Versioned migrations.

### Modules

| Module | Responsibility |
|---|---|
| Auth | Accounts, login, JWT, roles and permissions |
| EHR | Patient records, visits, diagnoses, notes |
| Appointments | Booking, scheduling, availability |
| Vitals | Vital sign capture and history |
| Medications | Prescriptions, dispensing, drug store inventory |
| Lab | Test orders, results, sample tracking |
| Insurance | Policies, claims, claim status |
| Integrations | External APIs for insurers, agencies, providers |
| Admin | Users, branches, configuration, audit |

Auth, EHR, Appointments, Vitals, and Medications are scaffolded. Lab, Insurance, Integrations, and Admin are next.

## Core workflow

1. Patient books an appointment; staff confirm it.
2. Nurse records vitals; doctor consults and writes notes.
3. Doctor orders lab tests and/or prescribes drugs.
4. Lab publishes results, which go to the doctor and the patient profile.
5. Pharmacy receives the prescription, checks stock and warnings, and dispenses.
6. The visit's billable items roll up into an insurance claim.
7. Insurer responds; claim status updates on the patient's profile.

## Security and privacy

- Passwords hashed with bcrypt; short-lived JWTs.
- RBAC and branch scoping on every endpoint.
- Audit log for every read and write of patient data.
- Encryption in transit (TLS) and encryption of sensitive data at rest.
- Patient consent recorded before records are shared with external providers.
- Compliance with applicable data protection law (for Kenya, the Data Protection Act, 2019) and health sector regulations.

## Non-functional requirements

- Availability suitable for clinical use; graceful degradation if an integration is down.
- Data consistency for prescriptions, stock, and claims (transactional writes).
- Pagination and indexing for large patient and visit tables.
- Structured logging, health checks, and metrics.
- Automated backups and a tested restore procedure.

## Roadmap

1. **Foundation:** Auth, RBAC, branches, audit logging.
2. **Clinical core:** EHR, appointments, vitals.
3. **Pharmacy and lab:** prescriptions, dispensing, inventory, test orders and results.
4. **Insurance:** policies, claims, status tracking.
5. **Integrations:** insurers, government agencies, other providers.
6. **Patient portal and admin tools:** full SPA experience per role, reporting.

## Open questions for design

- Patient identity across branches and external systems (national ID, internal ID, or both).
- Which standards to adopt for data exchange (for example HL7 FHIR).
- Exact insurer and government APIs to target first.
- Emergency "break-glass" access rules for clinical staff.
- Data retention periods and deletion rules.
- Hosting model: single deployment for all branches or per-branch.

## Repository structure

Monorepo holding the frontend, backend, shared packages, and infrastructure. One repo keeps the API contract, generated client, and deployment config in sync, and leaves room for a separate AI service later.

```text
GoodLife/
├── apps/
│   ├── web/                        # Next.js (TypeScript) frontend, built as a client-rendered SPA
│   │   ├── src/app/                # Routes grouped by role: (patient) (doctor) (nurse)
│   │   │                           #   (pharmacy) (lab) (insurance) (admin)
│   │   ├── src/components/         # Role-specific views: patient dashboard, medical record,
│   │   │                           #   appointment calendar, prescription queue, lab results
│   │   ├── src/hooks/              # Custom hooks (auth session, data fetching, permissions)
│   │   ├── src/lib/                # Route guards, session handling, app config
│   │   └── src/types/              # Frontend-only types
│   └── api/                        # Go backend (REST API)
│       ├── cmd/api/                # Entry point (main.go)
│       ├── internal/
│       │   ├── config/             # Configuration (viper)
│       │   ├── platform/           # Shared infrastructure: Postgres (pgx), logging (zap),
│       │   │                       #   HTTP server, middleware (JWT, RBAC, branch scope, audit)
│       │   ├── auth/               # Accounts, login, roles, permissions
│       │   ├── ehr/                # Patient records, visits, diagnoses, notes
│       │   ├── appointments/       # Booking, scheduling, availability
│       │   ├── vitals/             # Vital signs
│       │   ├── medications/        # Prescriptions, dispensing, drug store inventory
│       │   ├── lab/                # Test orders, results, sample tracking
│       │   ├── insurance/          # Policies, claims, claim status
│       │   ├── integrations/       # Insurers, government agencies, other providers
│       │   └── admin/              # Users, branches, configuration, audit views
│       ├── migrations/             # SQL migrations (golang-migrate), one schema per module
│       └── api/openapi.yaml        # API contract: source of truth for docs and the client
├── packages/
│   ├── ui/                         # Shared UI components (design system)
│   └── api-client/                 # TypeScript client and types generated from openapi.yaml,
│                                   #   plus shared validation schemas
├── docs/                           # Architecture, API specs, data model, compliance guidelines
├── infra/                          # Docker, Compose, deployment config, CI/CD
├── tests/                          # End-to-end, integration, and access-control tests
└── scripts/                        # Dev setup, migration, seed data, and deployment scripts
```

Each backend module under `internal/` owns its handlers, service logic, repository, and schema. Modules talk to each other through service interfaces, never through another module's tables.

### Conventions

- **Tooling:** pnpm workspaces for `apps/web` and `packages/*`; Go modules for `apps/api`; a root Makefile for common tasks (run, test, migrate, generate client).
- **API contract:** `openapi.yaml` is edited first. The TypeScript client in `packages/api-client` is generated from it, so frontend and backend types do not drift.
- **Access control:** RBAC, branch scoping, and audit logging live in `platform/` middleware and apply to every route.
- **Compliance:** requirements from the Kenya Data Protection Act, 2019 and health sector rules are documented in `docs/` and checked by tests in `tests/` (access control, audit trail, consent before sharing).

### Future: AI integration

AI features are not part of the initial release. When added, they go in a separate `apps/ai/` service (for example Python) that is called by the Go API, never directly by the frontend. This keeps patient data access, authorisation, and auditing in one place, and the AI service stays optional and independently deployable.
