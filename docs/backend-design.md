# GoodLife Backend Design

Status: draft for MVP development. Builds on `backend-architecture.md` and matches `frontend-design.md`. Use this as the build reference: decisions, permissions, schema, API contracts, service rules, and code patterns.

## 0. Decisions applied in this doc

| # | Decision | Effect |
|---|---|---|
| A1 | Staff can open a patient with a visit or appointment relationship in their branches. Otherwise access requires a `reason`, which is audited. | `AccessReason` check in `ehr` service |
| A2 | Lab results are not visible to patients until a doctor releases them. | `lab_results.released_at` |
| A3 | Patients self-register, then a nurse or admin links the account to a patient record. | `patients.user_id` nullable, `POST /patients/{id}/link-account` |
| A4 | All timestamps stored UTC. Branch has an IANA timezone, default `Africa/Nairobi`. | `branches.timezone` |
| A5 | One role per user. | `users.role` column |
| A6 | IDs are UUIDv7 generated in the application. | `uuid.NewV7()` |
| A7 | Money in integer minor units (KES cents) with currency code. | `amount_minor bigint` |
| A8 | Permissions defined in code, role mapping in code. | `internal/platform/authz` |

## 1. Conventions

- Go 1.22+, module `github.com/<org>/goodlife/apps/api`.
- JSON field names `snake_case`. Go fields `PascalCase` with explicit `json` tags.
- Times are RFC 3339 UTC strings in the API.
- Enumerations are stored as `text` with `CHECK` constraints and mirrored as Go string types.
- Every table: `id uuid primary key`, `created_at timestamptz not null default now()`, `updated_at timestamptz not null default now()`. Mutable aggregates add `version int not null default 1`.
- No hard deletes for clinical, stock, billing, or audit data.
- Errors are returned, wrapped with context, and mapped to HTTP only at the handler boundary.

## 2. Authorisation design

### 2.1 Roles and permissions

```go
package authz

type Role string
const (
    RolePatient    Role = "patient"
    RoleDoctor     Role = "doctor"
    RoleNurse      Role = "nurse"
    RolePharmacist Role = "pharmacist"
    RoleLab        Role = "lab"
    RoleInsurance  Role = "insurance"
    RoleAdmin      Role = "admin"
)

type Permission string
const (
    PermPatientReadOwn     Permission = "patient.read_own"
    PermPatientRead        Permission = "patient.read"
    PermPatientWrite       Permission = "patient.write"
    PermPatientLink        Permission = "patient.link_account"
    PermAppointmentOwn     Permission = "appointment.own"
    PermAppointmentManage  Permission = "appointment.manage"
    PermVisitRead          Permission = "visit.read"
    PermVisitWrite         Permission = "visit.write"
    PermVitalsWrite        Permission = "vitals.write"
    PermPrescribe          Permission = "prescription.create"
    PermPrescriptionRead   Permission = "prescription.read"
    PermDispense           Permission = "prescription.dispense"
    PermInventoryRead      Permission = "inventory.read"
    PermInventoryManage    Permission = "inventory.manage"
    PermLabOrder           Permission = "lab.order"
    PermLabRead            Permission = "lab.read"
    PermLabResultWrite     Permission = "lab.result_write"
    PermLabResultRelease   Permission = "lab.result_release"
    PermClaimReadOwn       Permission = "claim.read_own"
    PermClaimManage        Permission = "claim.manage"
    PermTariffManage       Permission = "tariff.manage"
    PermUserManage         Permission = "user.manage"
    PermBranchManage       Permission = "branch.manage"
    PermAuditRead          Permission = "audit.read"
)
```

### 2.2 Role to permission map

| Permission | Patient | Doctor | Nurse | Pharmacist | Lab | Insurance | Admin |
|---|:-:|:-:|:-:|:-:|:-:|:-:|:-:|
| patient.read_own | ✓ | | | | | | |
| patient.read | | ✓ | ✓ | ✓ | ✓ | | |
| patient.write | | ✓ | ✓ | | | | |
| patient.link_account | | | ✓ | | | | ✓ |
| appointment.own | ✓ | | | | | | |
| appointment.manage | | ✓ | ✓ | | | | ✓ |
| visit.read | | ✓ | ✓ | | | | |
| visit.write | | ✓ | | | | | |
| vitals.write | | ✓ | ✓ | | | | |
| prescription.create | | ✓ | | | | | |
| prescription.read | | ✓ | | ✓ | | | |
| prescription.dispense | | | | ✓ | | | |
| inventory.read | | | | ✓ | | | ✓ |
| inventory.manage | | | | ✓ | | | ✓ |
| lab.order | | ✓ | | | | | |
| lab.read | | ✓ | ✓ | | ✓ | | |
| lab.result_write | | | | | ✓ | | |
| lab.result_release | | ✓ | | | | | |
| claim.read_own | ✓ | | | | | | |
| claim.manage | | | | | | ✓ | ✓ |
| tariff.manage | | | | | | | ✓ |
| user.manage | | | | | | | ✓ |
| branch.manage | | | | | | | ✓ |
| audit.read | | | | | | | ✓ |

`patient.read` for pharmacists and lab is limited by the DTO to demographic and relevant clinical fields (allergies, the prescription or order in hand). They never receive notes.

### 2.3 Identity and request context

```go
type Identity struct {
    UserID       uuid.UUID
    Role         Role
    BranchIDs    []uuid.UUID   // assigned branches (empty for patients)
    ActiveBranch uuid.UUID     // validated X-Branch-ID, zero for patients
    PatientID    uuid.UUID     // set for linked patient accounts
}

func FromContext(ctx context.Context) (Identity, bool)
func (i Identity) Can(p Permission) bool
```

Route registration declares its permission:

```go
r.With(mw.Require(authz.PermPrescribe)).Post("/visits/{id}/prescriptions", h.Create)
```

### 2.4 Access rules (service layer)

| Rule | Where | Behaviour |
|---|---|---|
| Patient sees own data only | all patient-scoped reads | Compare `identity.PatientID` to the resource's patient. Mismatch returns `404` (do not reveal existence). |
| Staff relationship (A1) | `ehr.GetPatient`, visits, vitals | Allowed if a visit or appointment links the patient to one of the staff member's branches within the last 12 months. Otherwise require `reason` (min 10 chars) in `X-Access-Reason` header, allow and audit with `outcome = "reason_override"`. |
| Pharmacist scope | prescription reads | Only prescriptions whose `branch_id` is the active branch. |
| Lab scope | lab order reads | Only orders whose `branch_id` is the active branch. |
| Patient result visibility (A2) | lab result reads for patients | Only results with `released_at is not null`. |
| Closed visit | all visit writes | Return `visit_closed`; amendments use the amend endpoints. |

## 3. Database schema (MVP)

Run order: extensions, schemas, tables per module in the order below. Migrations are numbered per schema, for example `admin/0001_init.up.sql`.

```sql
create extension if not exists pgcrypto;
create extension if not exists btree_gist;
create extension if not exists pg_trgm;

create schema if not exists auth;
create schema if not exists admin;
create schema if not exists ehr;
create schema if not exists appointments;
create schema if not exists vitals;
create schema if not exists medications;
create schema if not exists lab;
create schema if not exists insurance;
create schema if not exists notifications;
create schema if not exists audit;
create schema if not exists platform;
```

### 3.1 admin

```sql
create table admin.branches (
  id uuid primary key,
  name text not null,
  address text,
  timezone text not null default 'Africa/Nairobi',
  active boolean not null default true,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table admin.tariffs (
  id uuid primary key,
  item_type text not null check (item_type in ('consultation','lab_test','drug')),
  item_ref uuid,                         -- lab_tests.id or drugs.id, null for consultation
  branch_id uuid references admin.branches(id),   -- null = all branches
  amount_minor bigint not null check (amount_minor >= 0),
  currency char(3) not null default 'KES',
  valid_from date not null default current_date,
  valid_to date,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);
create index on admin.tariffs (item_type, item_ref);
```

### 3.2 auth

```sql
create table auth.users (
  id uuid primary key,
  email citext unique not null,
  phone text,
  password_hash text not null,
  role text not null check (role in ('patient','doctor','nurse','pharmacist','lab','insurance','admin')),
  full_name text not null,
  status text not null default 'active' check (status in ('active','locked','disabled')),
  failed_logins int not null default 0,
  locked_until timestamptz,
  last_login_at timestamptz,
  must_change_password boolean not null default false,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table auth.user_branches (
  user_id uuid not null references auth.users(id),
  branch_id uuid not null,               -- validated via admin service, no cross-schema FK
  primary key (user_id, branch_id)
);

create table auth.refresh_tokens (
  id uuid primary key,
  user_id uuid not null references auth.users(id),
  family_id uuid not null,
  token_hash bytea not null unique,
  expires_at timestamptz not null,
  revoked_at timestamptz,
  replaced_by uuid,
  user_agent text,
  created_at timestamptz not null default now()
);
create index on auth.refresh_tokens (family_id);

create table auth.password_resets (
  id uuid primary key,
  user_id uuid not null references auth.users(id),
  token_hash bytea not null unique,
  expires_at timestamptz not null,
  used_at timestamptz
);
```

`citext` requires `create extension citext;` in the init migration.

### 3.3 ehr

```sql
create table ehr.patients (
  id uuid primary key,
  user_id uuid unique,                    -- linked patient account (A3)
  mrn text unique not null,               -- generated, e.g. branch prefix + sequence
  national_id_enc bytea,                  -- application-level encryption
  national_id_hash bytea,                 -- keyed hash for exact-match lookup
  first_name text not null,
  last_name text not null,
  dob date not null,
  sex text not null check (sex in ('F','M','O')),
  phone text,
  address text,
  emergency_contact jsonb,
  registered_branch_id uuid not null,
  active boolean not null default true,
  version int not null default 1,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);
create index on ehr.patients using gin ((first_name || ' ' || last_name) gin_trgm_ops);
create index on ehr.patients (phone);
create index on ehr.patients (national_id_hash);

create table ehr.allergies (
  id uuid primary key,
  patient_id uuid not null references ehr.patients(id),
  substance text not null,
  drug_id uuid,                           -- optional link to catalogue for matching
  reaction text,
  severity text not null check (severity in ('mild','moderate','severe')),
  status text not null default 'active' check (status in ('active','resolved')),
  recorded_by uuid not null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);
create index on ehr.allergies (patient_id);

create table ehr.visits (
  id uuid primary key,
  patient_id uuid not null references ehr.patients(id),
  branch_id uuid not null,
  provider_id uuid not null,
  appointment_id uuid,
  status text not null default 'open' check (status in ('open','closed')),
  started_at timestamptz not null default now(),
  closed_at timestamptz,
  version int not null default 1,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);
create index on ehr.visits (patient_id, started_at desc);
create index on ehr.visits (branch_id, status);

create table ehr.clinical_notes (
  id uuid primary key,
  visit_id uuid not null references ehr.visits(id),
  author_id uuid not null,
  kind text not null check (kind in ('draft','note','amendment')),
  body text not null,
  amends_note_id uuid references ehr.clinical_notes(id),
  amendment_reason text,
  created_at timestamptz not null default now()
);
create unique index one_draft_per_visit_author on ehr.clinical_notes (visit_id, author_id) where kind = 'draft';

create table ehr.diagnoses (
  id uuid primary key,
  visit_id uuid not null references ehr.visits(id),
  code text,                              -- ICD-10 when available
  description text not null,
  type text not null default 'primary' check (type in ('primary','secondary')),
  created_by uuid not null,
  created_at timestamptz not null default now()
);

create table ehr.access_grants (          -- relationship cache and reason overrides
  id uuid primary key,
  staff_user_id uuid not null,
  patient_id uuid not null references ehr.patients(id),
  reason text,
  expires_at timestamptz not null,
  created_at timestamptz not null default now()
);
```

### 3.3.1 Patient number

`mrn` is generated by the application as `<branch code>-<yyyy>-<6 digit sequence>` using a Postgres sequence per branch code. Never reused.

### 3.4 appointments

```sql
create table appointments.provider_schedules (
  id uuid primary key,
  provider_id uuid not null,
  branch_id uuid not null,
  weekday smallint not null check (weekday between 0 and 6),   -- 0 = Sunday
  start_time time not null,
  end_time time not null check (end_time > start_time),
  slot_minutes smallint not null default 20 check (slot_minutes between 5 and 120),
  active boolean not null default true
);

create table appointments.schedule_exceptions (
  id uuid primary key,
  provider_id uuid not null,
  branch_id uuid not null,
  on_date date not null,
  reason text,
  unique (provider_id, branch_id, on_date)
);

create table appointments.appointments (
  id uuid primary key,
  patient_id uuid not null,
  provider_id uuid not null,
  branch_id uuid not null,
  starts_at timestamptz not null,
  ends_at timestamptz not null check (ends_at > starts_at),
  during tstzrange generated always as (tstzrange(starts_at, ends_at)) stored,
  status text not null default 'requested'
    check (status in ('requested','confirmed','checked_in','completed','cancelled','no_show')),
  reason text,
  cancel_reason text,
  created_by uuid not null,
  version int not null default 1,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  exclude using gist (provider_id with =, during with &&)
    where (status in ('requested','confirmed','checked_in'))
);
create index on appointments.appointments (patient_id, starts_at);
create index on appointments.appointments (branch_id, starts_at);
```

The exclusion constraint prevents double booking at the database level. The service maps SQLSTATE `23P01` to the `slot_unavailable` error.

### 3.5 vitals

```sql
create table vitals.vitals (
  id uuid primary key,
  patient_id uuid not null,
  visit_id uuid not null,
  recorded_by uuid not null,
  recorded_at timestamptz not null default now(),
  systolic smallint check (systolic between 40 and 300),
  diastolic smallint check (diastolic between 20 and 200),
  heart_rate smallint check (heart_rate between 20 and 250),
  temperature_c numeric(3,1) check (temperature_c between 30 and 45),
  spo2 smallint check (spo2 between 50 and 100),
  weight_kg numeric(5,1) check (weight_kg between 0.5 and 400),
  height_cm numeric(4,1) check (height_cm between 20 and 260),
  check (num_nonnulls(systolic, diastolic, heart_rate, temperature_c, spo2, weight_kg, height_cm) > 0)
);
create index on vitals.vitals (patient_id, recorded_at desc);
```

### 3.6 medications

```sql
create table medications.drugs (
  id uuid primary key,
  name text not null,
  generic_name text not null,
  form text not null,                     -- tablet, syrup, injection...
  strength text,
  active boolean not null default true,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);
create index on medications.drugs using gin ((name || ' ' || generic_name) gin_trgm_ops);

create table medications.inventory_batches (
  id uuid primary key,
  branch_id uuid not null,
  drug_id uuid not null references medications.drugs(id),
  batch_no text not null,
  expiry_date date not null,
  quantity_on_hand int not null check (quantity_on_hand >= 0),
  reorder_level int not null default 0,
  version int not null default 1,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (branch_id, drug_id, batch_no)
);
create index on medications.inventory_batches (branch_id, drug_id, expiry_date);

create table medications.stock_movements (
  id uuid primary key,
  batch_id uuid not null references medications.inventory_batches(id),
  kind text not null check (kind in ('receive','dispense','adjust','expire_writeoff')),
  quantity int not null,                  -- signed: negative reduces stock
  reason text,
  reference_type text,
  reference_id uuid,
  actor_id uuid not null,
  created_at timestamptz not null default now()
);

create table medications.prescriptions (
  id uuid primary key,
  visit_id uuid not null,
  patient_id uuid not null,
  prescriber_id uuid not null,
  branch_id uuid not null,
  status text not null default 'issued'
    check (status in ('issued','partially_dispensed','dispensed','cancelled','expired')),
  warnings jsonb not null default '[]',   -- allergy and interaction warnings at issue time
  override_reason text,
  expires_at timestamptz not null,
  version int not null default 1,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);
create index on medications.prescriptions (branch_id, status, created_at);
create index on medications.prescriptions (patient_id, created_at desc);

create table medications.prescription_items (
  id uuid primary key,
  prescription_id uuid not null references medications.prescriptions(id),
  drug_id uuid not null references medications.drugs(id),
  dose text not null,
  frequency text not null,
  duration_days int not null check (duration_days > 0),
  quantity int not null check (quantity > 0),
  quantity_dispensed int not null default 0 check (quantity_dispensed <= quantity),
  instructions text
);

create table medications.dispensations (
  id uuid primary key,
  prescription_item_id uuid not null references medications.prescription_items(id),
  batch_id uuid not null references medications.inventory_batches(id),
  pharmacist_id uuid not null,
  quantity int not null check (quantity > 0),
  warning_ack_note text,
  idempotency_key text not null,
  dispensed_at timestamptz not null default now(),
  unique (idempotency_key, prescription_item_id)
);
```

### 3.7 lab

```sql
create table lab.lab_tests (
  id uuid primary key,
  code text unique not null,
  name text not null,
  specimen text,
  unit text,
  ref_low numeric,
  ref_high numeric,
  ref_text text,                          -- for non-numeric ranges
  critical_low numeric,
  critical_high numeric,
  active boolean not null default true
);

create table lab.lab_orders (
  id uuid primary key,
  visit_id uuid not null,
  patient_id uuid not null,
  ordered_by uuid not null,
  branch_id uuid not null,
  priority text not null default 'routine' check (priority in ('routine','urgent')),
  status text not null default 'ordered'
    check (status in ('ordered','sample_collected','in_progress','resulted','cancelled')),
  clinical_info text,
  version int not null default 1,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);
create index on lab.lab_orders (branch_id, status, created_at);

create table lab.lab_order_items (
  id uuid primary key,
  order_id uuid not null references lab.lab_orders(id),
  test_id uuid not null references lab.lab_tests(id),
  status text not null default 'pending' check (status in ('pending','resulted','cancelled'))
);

create table lab.lab_results (
  id uuid primary key,
  order_item_id uuid not null references lab.lab_order_items(id),
  value text not null,
  unit text,
  ref_range text,
  flag text not null check (flag in ('normal','low','high','critical')),
  flag_override_reason text,
  reported_by uuid not null,
  reported_at timestamptz not null default now(),
  attachment_ref text,                    -- object storage key
  amends_result_id uuid references lab.lab_results(id),
  amendment_reason text,
  released_at timestamptz,                -- A2
  released_by uuid
);
create index on lab.lab_results (order_item_id, reported_at desc);
```

The current result for an item is the latest non-amended row; queries use a view `lab.current_results`.

### 3.8 insurance

```sql
create table insurance.insurers (
  id uuid primary key,
  name text not null,
  contact jsonb,
  integration_kind text not null default 'manual' check (integration_kind in ('manual','api')),
  active boolean not null default true
);

create table insurance.patient_policies (
  id uuid primary key,
  patient_id uuid not null,
  insurer_id uuid not null references insurance.insurers(id),
  member_no text not null,
  plan text,
  valid_from date not null,
  valid_to date,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table insurance.claims (
  id uuid primary key,
  visit_id uuid not null unique,
  patient_id uuid not null,
  policy_id uuid not null references insurance.patient_policies(id),
  status text not null default 'draft'
    check (status in ('draft','submitted','approved','rejected','paid')),
  total_minor bigint not null default 0,
  currency char(3) not null default 'KES',
  rejection_reason text,
  submitted_at timestamptz,
  decided_at timestamptz,
  paid_at timestamptz,
  version int not null default 1,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table insurance.claim_items (
  id uuid primary key,
  claim_id uuid not null references insurance.claims(id),
  source_type text not null check (source_type in ('consultation','lab_test','drug')),
  source_id uuid not null,
  description text not null,
  quantity int not null default 1,
  amount_minor bigint not null
);
```

Patients without a valid policy at visit close get no claim.

### 3.9 notifications, audit, platform

```sql
create table notifications.notifications (
  id uuid primary key,
  user_id uuid not null,
  kind text not null,
  title text not null,
  body text,
  ref_type text,
  ref_id uuid,
  read_at timestamptz,
  created_at timestamptz not null default now()
);
create index on notifications.notifications (user_id, read_at, created_at desc);

create table audit.audit_log (
  id uuid primary key,
  at timestamptz not null default now(),
  actor_id uuid,
  actor_role text,
  action text not null,                   -- e.g. patient.read, prescription.dispense
  resource_type text,
  resource_id uuid,
  patient_id uuid,
  branch_id uuid,
  outcome text not null default 'success', -- success | denied | reason_override | error
  reason text,
  ip inet,
  request_id text,
  meta jsonb
);
create index on audit.audit_log (patient_id, at desc);
create index on audit.audit_log (actor_id, at desc);
create index on audit.audit_log (at desc);

create table platform.outbox (
  id uuid primary key,
  topic text not null,
  payload jsonb not null,
  status text not null default 'pending' check (status in ('pending','sent','failed','dead')),
  attempts int not null default 0,
  next_attempt_at timestamptz not null default now(),
  created_at timestamptz not null default now()
);
create index on platform.outbox (status, next_attempt_at);

create table platform.idempotency_keys (
  key text not null,
  actor_id uuid not null,
  route text not null,
  request_hash bytea not null,
  response_status int,
  response_body jsonb,
  created_at timestamptz not null default now(),
  primary key (key, actor_id, route)
);
```

Database roles: `goodlife_migrate` (DDL), `goodlife_app` (DML, but `insert, select` only on `audit.audit_log`), `goodlife_readonly` (reporting).

## 4. Shared Go building blocks

### 4.1 Error type

```go
package httpx

type FieldError struct {
    Field   string `json:"field"`
    Code    string `json:"code"`
    Message string `json:"message"`
}

type Error struct {
    Status int          `json:"status"`
    Code   string       `json:"code"`    // machine readable
    Title  string       `json:"title"`
    Detail string       `json:"detail,omitempty"`
    Fields []FieldError `json:"errors,omitempty"`
    Err    error        `json:"-"`
}

func (e *Error) Error() string { return e.Code + ": " + e.Title }
func (e *Error) Unwrap() error { return e.Err }
```

Response body is RFC 7807 with `type` set to `https://docs.goodlife.example/errors/<code>`. Handlers call `httpx.WriteError(w, r, err)`, which maps `*Error` directly and everything else to `500 internal_error` with a generic body (the cause is logged, never returned).

### 4.2 Error codes

| Code | HTTP | Meaning |
|---|---|---|
| `validation_failed` | 422 | Field-level errors in `errors[]` |
| `unauthenticated` | 401 | Missing or invalid token |
| `forbidden` | 403 | Authenticated but not permitted |
| `not_found` | 404 | Also used to hide existence from unauthorised callers |
| `version_conflict` | 409 | `If-Match` or `version` mismatch |
| `slot_unavailable` | 409 | Appointment overlaps an existing one or is outside the schedule |
| `insufficient_stock` | 409 | Batch lacks stock, or batch expired |
| `allergy_conflict` | 409 | Drug conflicts with allergy and no override reason supplied |
| `visit_closed` | 409 | Write to a closed visit |
| `invalid_transition` | 409 | State machine rejects the change |
| `idempotency_replay_mismatch` | 422 | Same key used with a different body |
| `rate_limited` | 429 | Too many requests |
| `account_locked` | 423 | Temporary lockout |
| `internal_error` | 500 | Unexpected |

### 4.3 Transaction helper

```go
package database

type DBTX interface {
    Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
    Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
    QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func WithTx(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
    tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
    if err != nil { return err }
    defer tx.Rollback(ctx)                       // no-op after commit
    if err := fn(tx); err != nil { return err }
    return tx.Commit(ctx)
}
```

Repositories take a `DBTX` parameter, so a service can run several repository calls (from its own module) in one transaction.

### 4.4 Event bus and outbox

```go
type Event struct {
    ID        uuid.UUID
    Topic     string          // "lab.result_published"
    Payload   json.RawMessage
    OccurredAt time.Time
}

type Bus interface {
    Publish(ctx context.Context, tx pgx.Tx, e Event) error   // writes to outbox within tx
    Subscribe(topic string, h func(ctx context.Context, e Event) error)
}
```

A worker polls `platform.outbox` (`FOR UPDATE SKIP LOCKED`), dispatches to in-process subscribers and external adapters, and marks rows sent. Subscribers must be idempotent (events can be delivered more than once). Retries use exponential backoff; after 8 attempts a row is marked `dead` and an alert metric increments.

### 4.5 Audit

```go
type Auditor interface {
    Record(ctx context.Context, tx DBTX, entry AuditEntry) error
}
```

- Middleware `mw.AuditRead("patient.read", resourceFromPath)` records successful reads of patient data after the handler returns 2xx.
- Services record writes inside the same transaction as the write, so a failed audit insert rolls back the change.
- `denied` outcomes are recorded by the authz middleware.

## 5. Module designs

Each module lists: service interface, rules, and events. Handlers are thin and follow section 6 contracts.

### 5.1 auth

```go
type Service interface {
    Login(ctx context.Context, email, password, userAgent string) (LoginResult, error)
    Refresh(ctx context.Context, refreshToken string) (LoginResult, error)
    Logout(ctx context.Context, refreshToken string) error
    RequestPasswordReset(ctx context.Context, email string) error
    ResetPassword(ctx context.Context, token, newPassword string) error
    ChangePassword(ctx context.Context, userID uuid.UUID, oldPw, newPw string) error
    RegisterPatient(ctx context.Context, in RegisterPatientInput) (User, error)
    CreateStaff(ctx context.Context, in CreateStaffInput) (User, error)      // admin
    Me(ctx context.Context, id Identity) (MeResult, error)
}
```

Rules:
- Login returns the same error for unknown email and wrong password. Do a dummy bcrypt compare on unknown email to even out timing.
- 5 failed attempts lock the account for 15 minutes (`account_locked`). Admin can unlock.
- Access token 15 min. Refresh token 7 days, rotated on each use. Presenting a revoked token revokes the whole `family_id`.
- Password rules: at least 10 characters, not in a common-password list. New staff accounts get `must_change_password = true`.
- Password reset always returns success to the caller. Tokens valid 30 minutes, single use.

`MeResult` includes: user id, full name, role, branches `[{id, name, timezone}]`, permission list, `patient_id` and `verified` flag for patients.

### 5.2 admin

Service for users, branches, tariffs, audit queries.

Rules:
- Only admin can create staff, assign roles and branches, deactivate users.
- Deactivating a user revokes all their refresh tokens.
- Branch creation seeds a branch code used for MRN prefix.
- Tariff changes never overwrite: close the old row (`valid_to`) and insert a new one.

### 5.3 ehr

```go
type Service interface {
    SearchPatients(ctx context.Context, id Identity, q string, cursor string, limit int) (Page[PatientSummary], error)
    GetPatient(ctx context.Context, id Identity, patientID uuid.UUID, reason string) (Patient, error)
    CreatePatient(ctx context.Context, id Identity, in CreatePatientInput) (Patient, error)
    UpdatePatient(ctx context.Context, id Identity, patientID uuid.UUID, ifVersion int, in UpdatePatientInput) (Patient, error)
    LinkAccount(ctx context.Context, id Identity, patientID, userID uuid.UUID) error      // A3
    ListAllergies(ctx context.Context, id Identity, patientID uuid.UUID) ([]Allergy, error)
    AddAllergy(ctx context.Context, id Identity, patientID uuid.UUID, in AddAllergyInput) (Allergy, error)

    OpenVisit(ctx context.Context, id Identity, in OpenVisitInput) (Visit, error)
    GetVisit(ctx context.Context, id Identity, visitID uuid.UUID) (VisitDetail, error)
    ListVisits(ctx context.Context, id Identity, patientID uuid.UUID, cursor string, limit int) (Page[VisitSummary], error)
    SaveDraftNote(ctx context.Context, id Identity, visitID uuid.UUID, body string) error
    AddNote(ctx context.Context, id Identity, visitID uuid.UUID, body string) (Note, error)
    AddDiagnosis(ctx context.Context, id Identity, visitID uuid.UUID, in DiagnosisInput) (Diagnosis, error)
    CloseVisit(ctx context.Context, id Identity, visitID uuid.UUID) (Visit, error)
    AmendNote(ctx context.Context, id Identity, noteID uuid.UUID, body, reason string) (Note, error)

    // Used by other modules
    PatientExists(ctx context.Context, patientID uuid.UUID) (bool, error)
    Allergies(ctx context.Context, patientID uuid.UUID) ([]Allergy, error)
    VisitSummary(ctx context.Context, visitID uuid.UUID) (VisitRef, error)   // patient, branch, provider, status
}
```

Rules:
- Search matches name (trigram), phone, MRN, and exact national ID via `national_id_hash`. Search results are limited to the active branch's registered patients plus patients with a relationship; minimum query length 3.
- `CloseVisit` requires at least one non-draft note and one diagnosis; promotes the draft into a `note` row when present; sets `closed_at`; publishes `visit.closed` in the same transaction.
- Only the visit's provider can write notes and diagnoses.
- Visit closes are idempotent: closing a closed visit returns the visit unchanged.

### 5.4 appointments

```go
type Service interface {
    Availability(ctx context.Context, id Identity, providerID, branchID uuid.UUID, from, to time.Time) ([]Slot, error)
    Book(ctx context.Context, id Identity, in BookInput) (Appointment, error)
    Get(ctx context.Context, id Identity, appointmentID uuid.UUID) (Appointment, error)
    List(ctx context.Context, id Identity, f ListFilter) (Page[Appointment], error)
    Confirm(ctx context.Context, id Identity, appointmentID uuid.UUID) (Appointment, error)
    CheckIn(ctx context.Context, id Identity, appointmentID uuid.UUID) (Appointment, error)
    Cancel(ctx context.Context, id Identity, appointmentID uuid.UUID, reason string) (Appointment, error)
    MarkNoShow(ctx context.Context, id Identity, appointmentID uuid.UUID) (Appointment, error)
    SetSchedule(ctx context.Context, id Identity, providerID uuid.UUID, rules []ScheduleRule) error
    AddException(ctx context.Context, id Identity, in ExceptionInput) error
}
```

Rules:
- Availability: expand `provider_schedules` for the date range in the branch timezone, remove `schedule_exceptions`, remove slots overlapping active appointments, remove slots in the past.
- Booking validates the slot lies inside the provider's schedule and aligns to the slot grid. The database exclusion constraint is the final guard; `23P01` returns `slot_unavailable`.
- Patients book as `requested`; staff booking creates `confirmed`. A confirm action is required for requested ones (doctor, nurse, admin).
- Patients can cancel up to 2 hours before start. Staff can cancel any time with a reason.
- Check-in only on the appointment date.
- A job marks confirmed appointments still unchecked-in 2 hours after start as `no_show`.

Appointment transitions:

| From | To | By |
|---|---|---|
| requested | confirmed, cancelled | staff, patient (cancel own) |
| confirmed | checked_in, cancelled, no_show | nurse, staff, system |
| checked_in | completed, cancelled | system on visit close, staff |
| completed, cancelled, no_show | none | |

Events: `appointment.confirmed`, `appointment.cancelled` (notifies patient and provider).

### 5.5 vitals

```go
type Service interface {
    Record(ctx context.Context, id Identity, visitID uuid.UUID, in VitalsInput) (Vitals, error)
    ListForPatient(ctx context.Context, id Identity, patientID uuid.UUID, from, to time.Time) ([]Vitals, error)
}
```

Rules: visit must be open; range checks mirror the table checks; vitals are insert-only. A correction is a new reading.

### 5.6 medications

```go
type Service interface {
    SearchDrugs(ctx context.Context, q string, limit int) ([]Drug, error)
    ValidatePrescription(ctx context.Context, id Identity, visitID uuid.UUID, items []ItemInput) (ValidationResult, error)
    Prescribe(ctx context.Context, id Identity, visitID uuid.UUID, in PrescribeInput) (Prescription, error)
    GetPrescription(ctx context.Context, id Identity, prescriptionID uuid.UUID) (PrescriptionDetail, error)
    Queue(ctx context.Context, id Identity, f QueueFilter) (Page[PrescriptionSummary], error)
    Dispense(ctx context.Context, id Identity, prescriptionID uuid.UUID, idemKey string, in DispenseInput) (PrescriptionDetail, error)
    Cancel(ctx context.Context, id Identity, prescriptionID uuid.UUID, reason string) error

    ListInventory(ctx context.Context, id Identity, f InventoryFilter) (Page[Batch], error)
    ReceiveStock(ctx context.Context, id Identity, in ReceiveInput) (Batch, error)
    AdjustStock(ctx context.Context, id Identity, batchID uuid.UUID, delta int, reason string) (Batch, error)
    Alerts(ctx context.Context, id Identity) (InventoryAlerts, error)
}
```

Prescribing rules:
- Visit must be open and owned by the prescriber.
- `ValidatePrescription` returns `warnings[]` of type `allergy` (matches an active allergy by `drug_id` or substance name) and `duplicate` (same drug already active for the patient). Severe allergy conflicts need `override_reason` on `Prescribe`, else `allergy_conflict`.
- Prescription expires after 30 days by default (`prescription.default_expiry_days`).

Dispensing (single transaction, idempotent):

```go
func (s *service) Dispense(ctx context.Context, id authz.Identity, prescriptionID uuid.UUID, key string, in DispenseInput) (PrescriptionDetail, error) {
    // 1. Replay check: if (key, actor, route) exists with same request hash, return stored response.
    // 2. Begin tx.
    // 3. Load prescription FOR UPDATE; verify branch == id.ActiveBranch, status in (issued, partially_dispensed), not expired.
    // 4. If prescription.warnings non-empty, every warned item in `in` must carry warning_ack_note.
    // 5. For each line in `in.Lines`:
    //      - load item; remaining = item.quantity - item.quantity_dispensed; reject if line.Quantity > remaining
    //      - load batch FOR UPDATE; verify branch, drug match, expiry_date >= today, quantity_on_hand >= line.Quantity
    //      - insert dispensation, insert stock_movement (negative), update batch quantity and version
    //      - update item.quantity_dispensed
    // 6. Recompute prescription status: dispensed if all items complete, else partially_dispensed.
    // 7. Record audit entry, publish "drug.dispensed" via outbox (same tx).
    // 8. Store idempotency response; commit.
}
```

Lock order is prescription, then items by id, then batches by id ascending, to avoid deadlocks between concurrent dispensers.

Inventory rules:
- Stock never goes negative (`check` constraint plus lock).
- `AdjustStock` requires a reason and records a `stock_movement`.
- Alerts: `low` when total on hand for a drug at the branch is at or below the summed `reorder_level`, `expiring` within 60 days, `expired` for past expiry with stock. An expired batch cannot be dispensed.
- Daily job writes off nothing automatically; expired stock appears in alerts until adjusted out.

Events: `prescription.issued`, `drug.dispensed`.

### 5.7 lab

```go
type Service interface {
    ListTests(ctx context.Context, q string) ([]Test, error)
    CreateOrder(ctx context.Context, id Identity, visitID uuid.UUID, in CreateOrderInput) (Order, error)
    GetOrder(ctx context.Context, id Identity, orderID uuid.UUID) (OrderDetail, error)
    Queue(ctx context.Context, id Identity, f QueueFilter) (Page[OrderSummary], error)
    MarkSampleCollected(ctx context.Context, id Identity, orderID uuid.UUID) (Order, error)
    MarkInProgress(ctx context.Context, id Identity, orderID uuid.UUID) (Order, error)
    SubmitResults(ctx context.Context, id Identity, orderID uuid.UUID, in SubmitResultsInput) (OrderDetail, error)
    AmendResult(ctx context.Context, id Identity, resultID uuid.UUID, in AmendInput) (Result, error)
    Release(ctx context.Context, id Identity, orderID uuid.UUID) (OrderDetail, error)     // doctor, A2
    CancelOrder(ctx context.Context, id Identity, orderID uuid.UUID, reason string) error
}
```

Rules:
- Order requires an open visit owned by the ordering doctor.
- `SubmitResults` must cover every pending item (partial submission is allowed per item via `POST results` called more than once; the order becomes `resulted` when all items have results).
- Server recomputes the flag from the test's reference and critical ranges. A technician override needs `flag_override_reason`.
- A `critical` flag publishes `lab.critical_result` (high-priority notification to the ordering doctor).
- `Release` sets `released_at` for all current results of the order and publishes `lab.result_released` (notifies the patient). Only the ordering doctor (or another doctor at the branch) can release.
- Amending creates a new row with `amends_result_id`. If the original was released, the new row is released immediately and the patient is notified.

Order transitions:

| From | To | By |
|---|---|---|
| ordered | sample_collected, cancelled | lab, nurse |
| sample_collected | in_progress | lab |
| in_progress | resulted | lab (when all items resulted) |
| ordered, sample_collected | cancelled | doctor |

Events: `lab.order_created`, `lab.result_published` (to ordering doctor), `lab.critical_result`, `lab.result_released`.

### 5.8 insurance

```go
type Service interface {
    ListInsurers(ctx context.Context) ([]Insurer, error)
    AddPolicy(ctx context.Context, id Identity, patientID uuid.UUID, in PolicyInput) (Policy, error)
    ListPolicies(ctx context.Context, id Identity, patientID uuid.UUID) ([]Policy, error)
    ListClaims(ctx context.Context, id Identity, f ClaimFilter) (Page[ClaimSummary], error)
    GetClaim(ctx context.Context, id Identity, claimID uuid.UUID) (ClaimDetail, error)
    Submit(ctx context.Context, id Identity, claimID uuid.UUID) (Claim, error)
    Decide(ctx context.Context, id Identity, claimID uuid.UUID, in DecisionInput) (Claim, error)
    MarkPaid(ctx context.Context, id Identity, claimID uuid.UUID) (Claim, error)
}
```

Rules:
- Subscribes to `visit.closed`: if the patient has a policy valid on the visit date, create a `draft` claim and add items: one consultation item from the tariff, one item per lab test ordered in the visit, one per dispensed drug quantity (priced from `tariffs`). Items missing a tariff are added with `amount_minor = 0` and flagged in the description so staff can price them.
- Dispensing after visit close adds items to the draft claim while status is `draft`. After submission, late items are not added automatically.
- Claim transitions: `draft → submitted → approved | rejected`, `approved → paid`. A rejected claim can return to `draft` for correction.
- Patients see their own claims read-only (`claim.read_own`), without internal notes.
- Later (post-MVP): `Submit` calls the insurer adapter through the outbox.

### 5.9 notifications

```go
type Service interface {
    List(ctx context.Context, id Identity, unreadOnly bool, cursor string, limit int) (Page[Notification], error)
    MarkRead(ctx context.Context, id Identity, notificationID uuid.UUID) error
    MarkAllRead(ctx context.Context, id Identity) error
    Notify(ctx context.Context, tx DBTX, userID uuid.UUID, n NewNotification) error   // used by subscribers
}
```

Subscriptions: `appointment.confirmed`, `appointment.cancelled`, `lab.result_published`, `lab.critical_result`, `lab.result_released`, `prescription.issued` (pharmacy branch users), `claim.status_changed`.

Notification text never includes clinical values. Example: "A lab result is ready for review", not the result.

### 5.10 integrations (MVP)

Ports and manual adapters only:

```go
type InsuranceGateway interface {
    CheckEligibility(ctx context.Context, p Policy) (Eligibility, error)
    SubmitClaim(ctx context.Context, c ClaimDetail) (Submission, error)
    ClaimStatus(ctx context.Context, ref string) (ClaimStatus, error)
}
type GovReporting interface { Report(ctx context.Context, r Report) error }
type ProviderExchange interface { Send(ctx context.Context, r Referral) error }
```

`manual` adapters return `ErrManual`, which the insurance service treats as "staff handles this outside the system".

## 6. API contracts (key endpoints)

All paths are under `/api/v1`. All authenticated requests send `Authorization: Bearer <jwt>`. Staff requests send `X-Branch-ID`. Responses are JSON. `Page[T]` is `{ "data": [T], "next_cursor": "..." | null }`.

### 6.1 auth

`POST /auth/login`
```json
// request
{ "email": "doc@goodlife.example", "password": "…" }
// 200
{ "access_token": "…", "expires_in": 900 }          // refresh token in Set-Cookie
```

`POST /auth/refresh`: reads cookie, returns same shape as login. `POST /auth/logout`: clears cookie.

`GET /me`
```json
{
  "id": "…", "full_name": "Dr. Otieno", "role": "doctor",
  "branches": [{ "id": "…", "name": "Kisumu Main", "timezone": "Africa/Nairobi" }],
  "permissions": ["patient.read", "visit.write", "prescription.create"],
  "patient_id": null, "verified": null
}
```

### 6.2 appointments

`GET /providers/{id}/availability?branch_id=…&from=2026-12-22&to=2026-12-28`
```json
{ "data": [ { "starts_at": "2026-12-22T07:30:00Z", "ends_at": "2026-12-22T07:50:00Z" } ] }
```

`POST /appointments`
```json
// request (patient)
{ "branch_id": "…", "provider_id": "…", "starts_at": "2026-12-22T07:30:00Z", "reason": "Follow-up visit" }
// 201
{ "id": "…", "status": "requested", "starts_at": "…", "ends_at": "…", "provider": { "id": "…", "name": "Dr. Otieno" }, "version": 1 }
// 409
{ "status": 409, "code": "slot_unavailable", "title": "That time is no longer available" }
```

Staff create for a patient by adding `"patient_id"`. Other routes: `GET /appointments` (filters: `status`, `date`, `from`, `to`, `provider` (`me` allowed), `branch`, `upcoming`), `GET /appointments/{id}`, `POST /appointments/{id}/confirm|check-in|cancel|no-show`.

### 6.3 patients and visits

- `GET /patients?q=jane&limit=25&cursor=…`
- `GET /patients/{id}` with optional `X-Access-Reason`
- `POST /patients`, `PATCH /patients/{id}` (with `If-Match: <version>`)
- `POST /patients/{id}/link-account` `{ "user_id": "…" }`
- `GET|POST /patients/{id}/allergies`
- `GET /patients/{id}/visits`
- `POST /visits` `{ "appointment_id": "…" }` (opens a visit from a checked-in appointment) or `{ "patient_id": "…" }` for walk-ins
- `GET /visits/{id}`
- `PUT /visits/{id}/notes/draft` `{ "body": "…" }` returns 204
- `POST /visits/{id}/notes` `{ "body": "…" }`
- `POST /visits/{id}/diagnoses` `{ "code": "J06.9", "description": "Acute URTI", "type": "primary" }`
- `POST /visits/{id}/close`
- `POST /notes/{id}/amend` `{ "body": "…", "reason": "…" }`

### 6.4 vitals

`POST /visits/{id}/vitals`
```json
{ "systolic": 120, "diastolic": 80, "heart_rate": 72, "temperature_c": 36.8, "spo2": 98, "weight_kg": 64.5 }
```
`GET /patients/{id}/vitals?from=…&to=…`

### 6.5 prescriptions and inventory

`POST /visits/{id}/prescriptions:validate`
```json
// request
{ "items": [ { "drug_id": "…", "dose": "500mg", "frequency": "3 times daily", "duration_days": 7, "quantity": 21 } ] }
// 200
{ "warnings": [ { "item_index": 0, "type": "allergy", "severity": "severe", "message": "Patient has a recorded allergy to Penicillin" } ] }
```

`POST /visits/{id}/prescriptions`: same items plus optional `"override_reason"`. Returns `201` with the prescription. `409 allergy_conflict` when a severe warning exists and no override is given.

`GET /prescriptions?status=issued,partially_dispensed&branch=active&prescriber=me`

`GET /prescriptions/{id}`
```json
{
  "id": "…", "status": "issued", "version": 1,
  "patient": { "id": "…", "full_name": "Jane Wanjiru", "age": 34, "sex": "F" },
  "allergies": [ { "substance": "Penicillin", "severity": "severe" } ],
  "warnings": [ { "item_index": 0, "type": "allergy", "severity": "severe", "message": "…" } ],
  "items": [ { "id": "…", "drug": { "id": "…", "name": "Amoxicillin 500mg" }, "quantity": 21, "quantity_dispensed": 0,
               "suggested_batches": [ { "batch_id": "…", "batch_no": "B-2291", "expiry_date": "2027-03-31", "quantity_on_hand": 120 } ] } ]
}
```

`POST /prescriptions/{id}/dispense` (header `Idempotency-Key` required)
```json
{ "lines": [ { "item_id": "…", "batch_id": "…", "quantity": 21, "warning_ack_note": "Reviewed with prescriber" } ] }
```
Returns the updated prescription. Errors: `insufficient_stock`, `invalid_transition`, `forbidden`, `validation_failed`.

Inventory: `GET /inventory?drug=&branch=active&expiring_within_days=`, `POST /inventory/receive` `{ drug_id, batch_no, expiry_date, quantity, reorder_level }`, `POST /inventory/{batchId}/adjust` `{ delta, reason }`, `GET /inventory/alerts`.

### 6.6 lab

- `GET /lab-tests?q=`
- `POST /visits/{id}/lab-orders` `{ "test_ids": ["…"], "priority": "routine", "clinical_info": "…" }`
- `GET /lab-orders?status=&branch=active&orderedBy=me`
- `GET /lab-orders/{id}`
- `POST /lab-orders/{id}/sample-collected`, `POST /lab-orders/{id}/in-progress`
- `POST /lab-orders/{id}/results`
```json
{ "results": [ { "order_item_id": "…", "value": "9.8", "unit": "g/dL", "flag": "low" } ] }
```
- `POST /lab-orders/{id}/release` (doctor)
- `POST /lab-results/{id}/amend` `{ "value": "10.1", "unit": "g/dL", "flag": "low", "reason": "Transcription error" }`

### 6.7 insurance

- `GET /patients/{id}/policies`, `POST /patients/{id}/policies`
- `GET /claims?patient=me|{id}&status=`, `GET /claims/{id}`
- `POST /claims/{id}/submit`, `POST /claims/{id}/decide` `{ "decision": "approved|rejected", "reason": "…" }`, `POST /claims/{id}/mark-paid`
- `GET /insurers`

### 6.8 admin and system

- `GET|POST /users`, `PATCH /users/{id}` (role, branches, status), `POST /users/{id}/reset-password`, `POST /users/{id}/unlock`
- `GET|POST /branches`, `PATCH /branches/{id}`
- `GET|POST /tariffs`, `PATCH /tariffs/{id}`
- `GET /audit-logs?patient=&actor=&action=&from=&to=` (admin only; viewing is itself audited)
- `GET /notifications`, `POST /notifications/{id}/read`, `POST /notifications/read-all`
- `GET /healthz`, `GET /readyz` (no auth, not under `/api/v1`)

## 7. Cross-module event contracts

| Topic | Payload | Publisher | Subscribers |
|---|---|---|---|
| `appointment.confirmed` | `appointment_id, patient_id, provider_id, starts_at` | appointments | notifications |
| `appointment.cancelled` | same plus `cancelled_by, reason` | appointments | notifications |
| `visit.closed` | `visit_id, patient_id, branch_id, provider_id, closed_at` | ehr | insurance, appointments (mark completed) |
| `prescription.issued` | `prescription_id, branch_id, patient_id` | medications | notifications (pharmacy) |
| `drug.dispensed` | `prescription_id, visit_id, items[{drug_id, quantity}]` | medications | insurance |
| `lab.order_created` | `order_id, branch_id, priority` | lab | notifications (lab) |
| `lab.result_published` | `order_id, visit_id, ordered_by` | lab | notifications (doctor), ehr |
| `lab.critical_result` | `order_id, ordered_by` | lab | notifications (doctor, high priority) |
| `lab.result_released` | `order_id, patient_id` | lab | notifications (patient) |
| `claim.status_changed` | `claim_id, patient_id, status` | insurance | notifications (patient) |

Payloads carry IDs only, never clinical values.

## 8. Configuration

Environment variables, validated at startup (fail fast).

| Variable | Example | Notes |
|---|---|---|
| `APP_ENV` | `production` | `development`, `staging`, `production` |
| `HTTP_ADDR` | `:8080` | |
| `DATABASE_URL` | `postgres://…` | Application role |
| `DB_MAX_CONNS` | `20` | |
| `JWT_SIGNING_KEY` | secret | At least 32 bytes; support key rotation via `JWT_PREVIOUS_KEY` |
| `ACCESS_TOKEN_TTL` | `15m` | |
| `REFRESH_TOKEN_TTL` | `168h` | |
| `FIELD_ENCRYPTION_KEY` | secret | National ID encryption (AES-256-GCM) |
| `FIELD_HASH_KEY` | secret | Keyed hash (HMAC-SHA256) for exact lookup |
| `COOKIE_DOMAIN`, `COOKIE_SECURE` | | |
| `RATE_LIMIT_AUTH` | `10/min` | Per IP and per account |
| `PRESCRIPTION_DEFAULT_EXPIRY_DAYS` | `30` | |
| `OBJECT_STORAGE_*` | | Lab attachments (bucket, endpoint, credentials) |
| `LOG_LEVEL` | `info` | |

## 9. Background jobs

| Job | Schedule | Action |
|---|---|---|
| Outbox worker | continuous | Dispatch events, retry with backoff |
| No-show sweeper | every 15 min | Mark unattended confirmed appointments `no_show` |
| Prescription expiry | hourly | Mark issued prescriptions past `expires_at` as `expired` |
| Token cleanup | daily | Delete expired refresh tokens and reset tokens |
| Inventory alert refresh | hourly | Compute alerts for the alerts endpoint cache |
| Idempotency cleanup | daily | Delete keys older than 48 hours |

Jobs use `pg_try_advisory_lock` so only one instance runs each.

## 10. Testing requirements

For every module:

1. **Service unit tests** with fake repositories for rules and state transitions (table-driven).
2. **Repository tests** on real Postgres (testcontainers) with migrations from scratch.
3. **Authorisation matrix test**: iterate every route and every role, assert allowed or `403`/`404` per section 2.2. The route table is generated from the router so new routes cannot skip this test.
4. **Audit test**: each patient-data read and write produces an audit row.
5. **Contract test**: responses validate against `openapi.yaml`.

Specific scenarios that must exist:

| Scenario | Expectation |
|---|---|
| Two concurrent bookings for the same slot | One succeeds, one gets `slot_unavailable` |
| Two pharmacists dispense the last 10 units simultaneously | One succeeds, one gets `insufficient_stock`; stock never negative |
| Dispense retried with same `Idempotency-Key` | Same response, stock decremented once |
| Dispense with same key and different body | `idempotency_replay_mismatch` |
| Refresh token reuse | Whole family revoked, next refresh fails |
| Patient requests another patient's record | `404` |
| Patient requests unreleased lab result | Not present in response |
| Write to closed visit | `visit_closed` |
| Severe allergy prescribe without override | `allergy_conflict` |
| Audit insert fails during dispense | Dispense rolled back |
| Outbox subscriber fails | Retried, main transaction unaffected |

## 11. Seed and local development

`make seed` creates: 2 branches, one user per role per branch, 30 drugs with batches (some near expiry, some low), 15 lab tests with reference ranges, schedules for two doctors, 10 patients with allergies and visit history, 2 insurers with policies, tariffs for consultation and all seeded tests and drugs.

Make targets: `make run`, `make test`, `make test-int`, `make migrate-up`, `make migrate-down`, `make sqlc`, `make openapi-lint`, `make gen-client` (writes `packages/api-client`), `make seed`.

## 12. Definition of done (backend module)

1. Migrations up and down tested; indexes cover the queries in repository tests.
2. OpenAPI updated first; client generation passes in CI.
3. Permissions declared on every route; authorisation matrix test passes.
4. Audit entries for all patient-data access and writes.
5. State transitions enforced in the service and covered by tests.
6. No PHI in logs or events; checked in review.
7. Errors use the codes in section 4.2; no raw database errors returned.
8. Concurrency-sensitive operations tested with parallel requests.

## 13. Build sequence with deliverables

| Sprint | Deliverables |
|---|---|
| 1 | Config, DB pool, migrations, middleware chain, error format, audit, outbox skeleton, OpenAPI skeleton, `/healthz` |
| 2 | auth (login, refresh, reset, lockout), admin (users, branches), authorisation matrix test harness |
| 3 | ehr (patients, allergies, search, link account), appointments (schedules, availability, booking, transitions) |
| 4 | visits, notes, diagnoses, close, vitals |
| 5 | medications: drugs, inventory, prescribe and validate, dispense with idempotency |
| 6 | lab: catalogue, orders, results, release, critical alerts; notifications |
| 7 | insurance: policies, tariffs, claim generation from `visit.closed`, status flow |
| 8 | Hardening: jobs, rate limiting, observability, backup and restore test, load test of booking and dispense |

## 14. Remaining open items

- Source of the drug interaction data (MVP checks allergies and duplicates only; a drug interaction dataset needs a decision before it is added).
- ICD-10 code list source for diagnoses.
- Object storage provider for lab attachments.
- MRN format confirmation with the facility.
- Whether prescriptions can be partially dispensed across branches (MVP: no, branch-bound).
- Retention periods and archival approach.
