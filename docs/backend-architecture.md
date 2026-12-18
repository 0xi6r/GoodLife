# GoodLife Backend Architecture

Status: draft for MVP. Companion to `frontend-architecture.md`.

## 1. Purpose and scope

The backend in `apps/api` is a Go REST API backed by PostgreSQL. It owns all business rules, authorisation, audit logging, and integrations. The frontend and any future client (including an AI service) go through it.

## 2. Principles

1. **Modular monolith.** One deployable service, strict module boundaries. Modules can be split into services later if needed.
2. **Authorise every request.** Role, permission, and branch checks run in middleware and again in services where the rule depends on data.
3. **Audit all access to patient data.** Reads and writes, not only writes.
4. **Never delete clinical data.** Records are corrected by amendment or marked void, with history kept.
5. **Transactions for anything that moves stock, money, or clinical state.**
6. **Contract first.** `api/openapi.yaml` is the source of truth.

## 3. Stack

| Concern | Choice |
|---|---|
| Language | Go |
| Router | chi |
| Database driver | pgx/v5 (pgxpool) |
| Queries | sqlc for typed SQL, hand-written SQL in repositories |
| Migrations | golang-migrate |
| Auth | golang-jwt, bcrypt |
| Config | viper (env vars first, file optional) |
| Logging | zap (structured, PHI-free) |
| Validation | go-playground/validator at the handler boundary |
| API docs | OpenAPI 3, request and response validation in tests |
| Tests | `testing`, testify, testcontainers-go for Postgres |

sqlc is a proposal, since it keeps SQL explicit and typed and suits a relational domain like this. If the team prefers plain pgx, the layering below does not change.

## 4. Architecture overview

```text
Client (SPA)
   │  HTTPS, JSON
   ▼
Reverse proxy ──► Go API (single binary)
                    │
                    ├─ HTTP layer: router, middleware, handlers
                    ├─ Service layer: business rules, transactions
                    ├─ Repository layer: SQL (pgx / sqlc)
                    ├─ Event bus (in-process) + outbox worker
                    └─ Integration adapters (insurers, agencies, providers)
                    │
                    ▼
               PostgreSQL (one database, one schema per module)
```

### Layering rules

- **Handler:** decode, validate, call one service method, encode. No business logic, no SQL.
- **Service:** business rules, authorisation that depends on data, transaction boundaries, domain events.
- **Repository:** SQL only. Accepts a `DBTX` so it can run inside a service-owned transaction.
- A module's service interface is its public API. Other modules call it, never its repository or tables.

## 5. Project layout

```text
apps/api/
├── cmd/api/main.go              # wiring: config, db, modules, server
├── internal/
│   ├── config/
│   ├── platform/
│   │   ├── database/            # pool, transaction helper
│   │   ├── httpx/               # server, response and error helpers, pagination
│   │   ├── middleware/          # request id, logging, recover, authn, rbac, branch scope, audit
│   │   ├── events/              # in-process bus, outbox
│   │   ├── logger/
│   │   └── clock/               # injectable time for tests
│   ├── auth/
│   ├── admin/
│   ├── ehr/
│   ├── appointments/
│   ├── vitals/
│   ├── medications/
│   ├── lab/
│   ├── insurance/
│   ├── notifications/
│   └── integrations/
├── migrations/                  # NNNN_name.up.sql / .down.sql, grouped by schema
├── api/openapi.yaml
└── go.mod
```

Each module follows the same shape:

```text
internal/<module>/
├── handler.go       # HTTP handlers and route registration
├── service.go       # interface + implementation
├── repository.go    # SQL
├── model.go         # domain types
├── dto.go           # request and response types
├── events.go        # events this module publishes
└── <module>_test.go
```

## 6. Request lifecycle

Middleware order for authenticated routes:

1. Request ID and panic recovery
2. Structured request logging (no bodies)
3. Rate limiting (stricter on `/auth/*`)
4. Authentication: validate JWT, load identity (user id, role, branch ids)
5. Branch scope: validate `X-Branch-ID` against the user's branches, place in context
6. Permission check: route declares the permission it needs
7. Handler and service
8. Audit: record access to patient data (see section 9)

## 7. Authentication and authorisation

### Authentication
- Passwords hashed with bcrypt (cost 12 or higher), minimum length and breach-list check on set.
- Access token: JWT, 15 minutes, claims `sub`, `role`, `branches`, `exp`, `jti`.
- Refresh token: random opaque value, stored hashed in the database, delivered as an `HttpOnly` cookie, rotated on every use. Reuse of a rotated token revokes the whole token family.
- Account lockout and rising delay after repeated failed logins. Failed and successful logins are audited.
- Staff accounts are created by an admin. Patients self-register, then are linked to or create a patient record (identity verification rule is an open decision).

### Authorisation
Three layers, all required:

1. **Role to permission.** Permissions are defined in code for MVP (`patient.read`, `prescription.create`, and so on) and mapped to roles. Moving this mapping to the database is a later option.
2. **Branch scope.** Staff access is limited to their assigned branches. Patient records are cross-branch, but a staff member may only act on patients through a visit or appointment at one of their branches, or through an explicit grant.
3. **Resource rules in services.** Examples: a patient sees only their own data, a doctor sees patients they have an appointment or visit with (or per branch policy), a pharmacist sees only prescriptions routed to their branch.

Indicative permission matrix:

| Capability | Patient | Doctor | Nurse | Pharmacist | Lab | Admin |
|---|---|---|---|---|---|---|
| View own record | yes | | | | | |
| View patient record | | yes | limited | prescriptions only | orders only | no (audit only) |
| Book or manage appointments | own | yes | yes | | | |
| Write visit notes and diagnoses | | yes | | | | |
| Record vitals | | yes | yes | | | |
| Prescribe | | yes | | | | |
| Dispense | | | | yes | | |
| Order lab tests | | yes | | | | |
| Enter lab results | | | | | yes | |
| Manage users, branches | | | | | | yes |
| View audit log | | | | | | yes |

Admin does not receive clinical read access by default. Admin changes are themselves audited.

### Break-glass
Emergency access outside normal scope (for example a doctor at another branch) is an open decision. If adopted: requires a reason, is time-limited, and raises an alert to admin.

## 8. Data model

PostgreSQL, one schema per module. IDs are UUIDs (v7 preferred for index locality). Every table has `created_at`, `updated_at`; clinical tables also have `created_by`. Money is stored as integer minor units with a currency code. Times are `timestamptz` stored in UTC.

Indicative tables (columns abbreviated):

**auth**
- `users` (id, email, phone, password_hash, role, status, last_login_at)
- `user_branches` (user_id, branch_id)
- `refresh_tokens` (id, user_id, family_id, token_hash, expires_at, revoked_at, replaced_by)

**admin**
- `branches` (id, name, address, timezone, active)
- `departments` (id, branch_id, name)

**ehr**
- `patients` (id, user_id nullable, mrn, national_id (encrypted), first_name, last_name, dob, sex, phone, address, emergency_contact)
- `allergies` (id, patient_id, substance, reaction, severity, status)
- `visits` (id, patient_id, branch_id, provider_id, appointment_id nullable, status, started_at, ended_at)
- `clinical_notes` (id, visit_id, author_id, kind, body, version, amends_note_id nullable)
- `diagnoses` (id, visit_id, code, description, type)

**appointments**
- `provider_schedules` (provider_id, branch_id, weekday, start_time, end_time, slot_minutes)
- `schedule_exceptions` (provider_id, branch_id, date, reason)
- `appointments` (id, patient_id, provider_id, branch_id, starts_at, ends_at, status, reason, created_by)

**vitals**
- `vitals` (id, patient_id, visit_id, recorded_by, recorded_at, systolic, diastolic, heart_rate, temperature, spo2, weight, height)

**medications**
- `drugs` (id, name, generic_name, form, strength, active)
- `inventory_batches` (id, branch_id, drug_id, batch_no, expiry_date, quantity_on_hand, reorder_level)
- `stock_movements` (id, batch_id, kind, quantity, reference_type, reference_id, actor_id)
- `prescriptions` (id, visit_id, patient_id, prescriber_id, branch_id, status)
- `prescription_items` (id, prescription_id, drug_id, dose, frequency, duration_days, quantity, instructions)
- `dispensations` (id, prescription_item_id, batch_id, pharmacist_id, quantity, dispensed_at)

**lab**
- `lab_tests` (id, name, code, specimen, reference_range, unit)
- `lab_orders` (id, visit_id, patient_id, ordered_by, branch_id, status)
- `lab_order_items` (id, order_id, test_id, status)
- `lab_results` (id, order_item_id, value, unit, reference_range, flag, reported_by, reported_at, attachment_ref, amends_result_id nullable)

**insurance**
- `insurers` (id, name, contact, integration_kind)
- `patient_policies` (id, patient_id, insurer_id, member_no, valid_from, valid_to)
- `claims` (id, visit_id, policy_id, status, total_amount, currency, submitted_at)
- `claim_items` (id, claim_id, source_type, source_id, description, amount)
- `tariffs` (id, item_type, item_ref, amount, currency, branch_id nullable)

**notifications**
- `notifications` (id, user_id, kind, payload, read_at)

**audit**
- `audit_log` (id, at, actor_id, actor_role, action, resource_type, resource_id, patient_id, branch_id, ip, request_id, outcome). Append-only: the application role has insert and select only.

**integrations**
- `outbox` (id, topic, payload, status, attempts, next_attempt_at)
- `integration_logs` (id, partner, direction, reference, status, at)

Conventions:
- **No cross-schema foreign keys** between modules beyond IDs that are validated through the owning module's service. This keeps modules separable.
- **Immutability:** notes, diagnoses, results, and dispensations are never updated in place. A correction creates a new version linked by `amends_*`.
- **Optimistic locking:** mutable aggregates (appointments, prescriptions) carry a `version` column checked on update.
- **Sensitive fields:** national ID and similar are encrypted at the application level. Disk and backup encryption are also required.

## 9. Audit logging

- Middleware records every request to a route tagged as patient data: who, what resource, which patient, which branch, outcome.
- Services record domain actions (prescription created, drug dispensed, result amended, admin changes).
- Audit writes are synchronous for writes and may be batched for reads. A failed audit write on a clinical write fails the request.
- No PHI in log messages or audit metadata beyond IDs.
- Admin has an audit viewer with filters by patient, actor, action, and date. Patients can see who accessed their record in a later phase.

## 10. API conventions

- Base path `/api/v1`. JSON only.
- Resource-oriented REST, plural nouns. Actions that are not CRUD use sub-resources, for example `POST /prescriptions/{id}/dispense`.
- **Errors:** RFC 7807 problem details (`type`, `title`, `status`, `detail`, `errors[]` for field-level). Stable machine-readable codes.
- **Pagination:** cursor-based (`limit`, `cursor`), response includes `next_cursor`.
- **Idempotency:** `Idempotency-Key` header required on dispensing, claim submission, and other non-repeatable POSTs.
- **Concurrency:** `ETag` or `version` field with `If-Match` on updates.
- **Branch context:** `X-Branch-ID` header for staff.
- **IDs:** opaque UUIDs only in paths.
- Responses never include fields the caller is not permitted to see (separate DTOs per audience where needed).

MVP endpoint groups:

| Module | Endpoints (indicative) |
|---|---|
| auth | `POST /auth/login`, `/auth/refresh`, `/auth/logout`, `/auth/password/forgot`, `/auth/password/reset`; `GET /me` |
| admin | `/users`, `/branches`, `/departments`, `GET /audit-logs` |
| ehr | `/patients`, `/patients/{id}`, `/patients/{id}/allergies`, `/patients/{id}/visits`, `/visits/{id}`, `/visits/{id}/notes`, `/visits/{id}/diagnoses` |
| appointments | `GET /providers/{id}/availability`, `/appointments`, `/appointments/{id}`, `POST /appointments/{id}/cancel` |
| vitals | `POST /visits/{id}/vitals`, `GET /patients/{id}/vitals` |
| medications | `/drugs`, `POST /visits/{id}/prescriptions`, `GET /prescriptions` (queue), `POST /prescriptions/{id}/dispense`, `/inventory`, `POST /inventory/{id}/adjust` |
| lab | `/lab-tests`, `POST /visits/{id}/lab-orders`, `GET /lab-orders` (queue), `POST /lab-orders/{id}/results` |
| insurance | `/patients/{id}/policies`, `/claims`, `/claims/{id}` |
| notifications | `GET /notifications`, `POST /notifications/{id}/read` |

## 11. Key workflows and state machines

### Appointment
`requested → confirmed → checked_in → completed`, with `cancelled` and `no_show` as terminal exits. Booking checks provider availability and prevents double booking with a database constraint (exclusion constraint on provider and time range), not only in code.

### Visit
`open → closed`. Opening a visit from a checked-in appointment links them. Closing locks notes (later changes are amendments) and triggers claim item generation.

### Prescription
`issued → partially_dispensed → dispensed`, plus `cancelled` and `expired`. The pharmacy queue lists prescriptions for the pharmacist's branch.

Dispensing runs in one transaction:
1. Lock the chosen inventory batch row (`SELECT ... FOR UPDATE`).
2. Check quantity, expiry, and patient allergies against the drug.
3. Insert the dispensation and a `stock_movement`, decrement the batch.
4. Update prescription state.
5. Write audit and publish `drug.dispensed`.

Batch selection defaults to first-expiry-first-out. Out-of-stock items can be flagged back to the prescriber for a substitution request.

### Lab order
`ordered → sample_collected → in_progress → resulted`, with `cancelled`. Entering a result:
1. Insert the result (amendments create a new row).
2. Mark the item and order status.
3. Publish `lab.result_published`.

Subscribers: ehr attaches the result to the visit and patient profile; notifications alerts the ordering doctor; the patient sees it once released (release rule is an open decision, for example doctor review before patient visibility).

### Claim
`draft → submitted → approved | rejected → paid`. On visit close, insurance collects billable items (consultation, lab tests, dispensed drugs) priced from `tariffs`. MVP: claims are created and status is updated manually by insurance or admin staff. Automated submission comes with integrations.

## 12. Cross-module communication

- **Synchronous:** a module calls another's service interface (for example appointments asks ehr to open a visit).
- **Asynchronous, in-process events:** the platform event bus delivers domain events to subscribers. Used for side effects that must not block or fail the main action.
- **Outbox:** events that must reach external systems or must not be lost are written to the `outbox` table in the same transaction as the change, and a worker delivers them with retries and backoff.

Initial events: `appointment.confirmed`, `visit.closed`, `prescription.issued`, `drug.dispensed`, `lab.order_created`, `lab.result_published`, `claim.status_changed`.

## 13. Integrations

Integration code sits behind ports (Go interfaces) so partners can be swapped, mocked, or added without touching module logic.

```text
internal/integrations/
├── ports.go                # InsuranceGateway, GovReporting, ProviderExchange
├── insurance/<insurer>/    # one adapter per insurer
├── government/<agency>/
├── providers/              # referrals, record exchange
└── worker.go               # outbox consumer, retries, dead-letter handling
```

Rules:
- Outbound calls go through the outbox worker, with timeouts, retries, and idempotency keys.
- Each partner has its own credentials and scoped permission. Inbound calls (callbacks, webhooks) are authenticated separately from user JWTs and verified by signature.
- Every exchange is recorded in `integration_logs` with a reference, never the full payload.
- Record sharing with other providers requires recorded patient consent.
- A standard such as HL7 FHIR is the preferred exchange format (open decision).

MVP: define ports and ship in-memory or manual adapters only. No live partner connections.

## 14. Security

- TLS everywhere. Database access restricted to the API network. Secrets from environment or a secrets manager, never in the repository.
- Encryption at rest for the database and backups. Field-level encryption for national ID and similar identifiers.
- Input validation at the edge, parameterised SQL only, strict JSON decoding with size limits.
- Rate limiting and lockout on auth endpoints. Security headers set at the proxy.
- Least privilege database roles: migration role, application role (no DDL), audit write-only on the audit table, read-only role for reporting.
- Dependency and image scanning in CI.
- Compliance posture: Kenya Data Protection Act, 2019 and applicable health sector rules, documented in `docs/` with tests in `tests/` covering access control, audit completeness, and consent.

## 15. Observability and operations

- Structured JSON logs with request ID and user ID, no PHI.
- `/healthz` (liveness) and `/readyz` (database reachable).
- Metrics: request rate, latency, error rate, DB pool, outbox backlog. Prometheus-compatible.
- Tracing hooks via OpenTelemetry (optional in MVP).
- Daily automated backups, point-in-time recovery, and a restore test on a schedule.
- Graceful shutdown: stop accepting requests, drain in-flight work, flush the outbox worker.

## 16. Testing

| Level | Scope |
|---|---|
| Unit | Services with fake repositories, state machine transitions, permission rules |
| Repository | Real Postgres via testcontainers, migrations applied from scratch |
| API | Handler to database, including authz: every endpoint is tested with each role |
| Contract | Responses validated against `openapi.yaml` |
| Concurrency | Double booking, simultaneous dispensing of the last unit |
| Security | Token reuse, branch scope bypass attempts, audit completeness |

CI: lint (`golangci-lint`), tests, migration up and down check, OpenAPI lint, client generation check.

## 17. Deployment (MVP)

- Docker image for the API, Docker Compose for local development (API, Postgres, web, reverse proxy).
- Single environment pair to start: staging and production, with migrations run as a separate release step.
- Configuration through environment variables. Same image across environments.
- Kubernetes and Terraform in `infra/` are deferred until there is a need to scale or a hosting decision.

## 18. MVP scope and build order

MVP includes: auth and RBAC, branches, audit, patients and visits, appointments, vitals, prescriptions and dispensing with inventory, lab orders and results, in-app notifications, basic insurance records and manual claim tracking.

MVP excludes: live integrations, automated claim submission, email and SMS, AI features, reporting dashboards.

Order:
1. Platform: config, database, migrations, middleware, error format, audit, OpenAPI skeleton.
2. Auth and admin (users, branches, roles).
3. EHR (patients, visits, notes, allergies) and vitals.
4. Appointments (schedules, booking, state machine).
5. Medications (drug catalogue, inventory, prescribe, dispense).
6. Lab (catalogue, orders, results, events to ehr and notifications).
7. Insurance (policies, tariffs, claim generation, manual status).
8. Integration ports and stub adapters.

## 19. Future: AI service

An `apps/ai/` service may be added later. It calls the Go API using its own service credentials with narrowly scoped permissions, so the same authorisation and audit apply. It never reads the database directly. Its output is advisory and attributed in the audit log.

## 20. Open decisions

- Patient identity: national ID, internal MRN, or both, and how self-registered patients are verified.
- Whether doctors see all patients in a branch or only those they have a relationship with.
- Break-glass access rules.
- Lab result release: immediate to patient or after doctor review.
- Tariff ownership and price source for claims.
- Data retention periods and deletion rules.
- sqlc versus plain pgx.
- Single deployment for all branches or per-branch instances.
- Exchange standards (HL7 FHIR) and first insurer and agency targets.