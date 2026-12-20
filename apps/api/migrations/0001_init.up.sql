create extension if not exists pgcrypto;
create extension if not exists citext;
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

create table admin.branches (
 id uuid primary key, code text unique not null, name text not null, address text,
 timezone text not null default 'UTC', active boolean not null default true,
 created_at timestamptz not null default now(), updated_at timestamptz not null default now()
);
create table admin.tariffs (
 id uuid primary key, item_type text not null check(item_type in ('consultation','lab_test','drug')),
 item_ref uuid, branch_id uuid references admin.branches(id), amount_minor bigint not null check(amount_minor>=0),
 currency char(3) not null default 'USD', valid_from date not null default current_date, valid_to date,
 created_at timestamptz not null default now(), updated_at timestamptz not null default now()
);
create index tariffs_lookup on admin.tariffs(item_type,item_ref,branch_id,valid_from);

create table auth.users (
 id uuid primary key, email citext unique not null, phone text, password_hash text not null,
 role text not null check(role in ('patient','doctor','nurse','pharmacist','lab','insurance','admin')),
 full_name text not null, status text not null default 'active' check(status in ('active','locked','disabled')),
 failed_logins int not null default 0, locked_until timestamptz, last_login_at timestamptz,
 must_change_password boolean not null default false, created_at timestamptz not null default now(), updated_at timestamptz not null default now()
);
create table auth.user_branches(user_id uuid not null references auth.users(id),branch_id uuid not null,primary key(user_id,branch_id));
create table auth.refresh_tokens (
 id uuid primary key,user_id uuid not null references auth.users(id),family_id uuid not null,token_hash bytea unique not null,
 expires_at timestamptz not null,revoked_at timestamptz,replaced_by uuid,user_agent text,created_at timestamptz not null default now()
);
create index refresh_token_family on auth.refresh_tokens(family_id);
create table auth.password_resets(id uuid primary key,user_id uuid not null references auth.users(id),token_hash bytea unique not null,expires_at timestamptz not null,used_at timestamptz);

create table ehr.mrn_sequences(branch_id uuid not null references admin.branches(id),year int not null,last_value bigint not null default 1,primary key(branch_id,year));
create table ehr.patients (
 id uuid primary key,user_id uuid unique,mrn text unique not null,national_id_enc bytea,national_id_hash bytea,
 first_name text not null,last_name text not null,dob date not null,sex text not null check(sex in ('F','M','O')),
 phone text,address text,emergency_contact jsonb,registered_branch_id uuid not null references admin.branches(id),active boolean not null default true,
 version int not null default 1,created_by uuid,created_at timestamptz not null default now(),updated_at timestamptz not null default now()
);
create index patients_name_search on ehr.patients using gin ((first_name||' '||last_name) gin_trgm_ops);
create index patients_phone on ehr.patients(phone);
create table ehr.allergies(id uuid primary key,patient_id uuid not null references ehr.patients(id),substance text not null,drug_id uuid,reaction text,severity text not null check(severity in ('mild','moderate','severe')),status text not null default 'active' check(status in ('active','resolved')),recorded_by uuid not null,created_at timestamptz not null default now(),updated_at timestamptz not null default now());
create index allergies_patient on ehr.allergies(patient_id);
create table ehr.visits(id uuid primary key,patient_id uuid not null references ehr.patients(id),branch_id uuid not null references admin.branches(id),provider_id uuid not null,appointment_id uuid,status text not null default 'open' check(status in ('open','closed')),started_at timestamptz not null default now(),closed_at timestamptz,version int not null default 1,created_at timestamptz not null default now(),updated_at timestamptz not null default now());
create index visits_patient on ehr.visits(patient_id,started_at desc);
create index visits_branch on ehr.visits(branch_id,status);
create table ehr.clinical_notes(id uuid primary key,visit_id uuid not null references ehr.visits(id),author_id uuid not null,kind text not null check(kind in ('draft','note','amendment')),body text not null,amends_note_id uuid references ehr.clinical_notes(id),amendment_reason text,created_at timestamptz not null default now());
create unique index one_draft_per_visit_author on ehr.clinical_notes(visit_id,author_id) where kind='draft';
create table ehr.diagnoses(id uuid primary key,visit_id uuid not null references ehr.visits(id),code text,description text not null,type text not null default 'primary' check(type in ('primary','secondary')),created_by uuid not null,created_at timestamptz not null default now());
create table ehr.access_grants(id uuid primary key,staff_user_id uuid not null,patient_id uuid not null references ehr.patients(id),reason text,expires_at timestamptz not null,created_at timestamptz not null default now());

create table appointments.provider_schedules(id uuid primary key,provider_id uuid not null,branch_id uuid not null references admin.branches(id),weekday smallint not null check(weekday between 0 and 6),start_time time not null,end_time time not null check(end_time>start_time),slot_minutes smallint not null default 20 check(slot_minutes between 5 and 120),active boolean not null default true);
create table appointments.schedule_exceptions(id uuid primary key,provider_id uuid not null,branch_id uuid not null references admin.branches(id),on_date date not null,reason text,unique(provider_id,branch_id,on_date));
create table appointments.appointments(id uuid primary key,patient_id uuid not null references ehr.patients(id),provider_id uuid not null,branch_id uuid not null references admin.branches(id),starts_at timestamptz not null,ends_at timestamptz not null check(ends_at>starts_at),during tstzrange generated always as(tstzrange(starts_at,ends_at)) stored,status text not null default 'requested' check(status in ('requested','confirmed','checked_in','completed','cancelled','no_show')),reason text,cancel_reason text,created_by uuid not null,version int not null default 1,created_at timestamptz not null default now(),updated_at timestamptz not null default now(),exclude using gist(provider_id with =,during with &&) where(status in ('requested','confirmed','checked_in')));
create index appointments_patient on appointments.appointments(patient_id,starts_at);
create index appointments_branch on appointments.appointments(branch_id,starts_at);

create table vitals.vitals(id uuid primary key,patient_id uuid not null references ehr.patients(id),visit_id uuid not null references ehr.visits(id),recorded_by uuid not null,recorded_at timestamptz not null default now(),systolic smallint check(systolic between 40 and 300),diastolic smallint check(diastolic between 20 and 200),heart_rate smallint check(heart_rate between 20 and 250),temperature_c numeric(3,1) check(temperature_c between 30 and 45),spo2 smallint check(spo2 between 50 and 100),weight_kg numeric(5,1) check(weight_kg between .5 and 400),height_cm numeric(4,1) check(height_cm between 20 and 260),check(num_nonnulls(systolic,diastolic,heart_rate,temperature_c,spo2,weight_kg,height_cm)>0));
create index vitals_patient on vitals.vitals(patient_id,recorded_at desc);

create table medications.drugs(id uuid primary key,name text not null,generic_name text not null,form text not null,strength text,active boolean not null default true,created_at timestamptz not null default now(),updated_at timestamptz not null default now());
create index drugs_search on medications.drugs using gin((name||' '||generic_name) gin_trgm_ops);
create table medications.inventory_batches(id uuid primary key,branch_id uuid not null references admin.branches(id),drug_id uuid not null references medications.drugs(id),batch_no text not null,expiry_date date not null,quantity_on_hand int not null check(quantity_on_hand>=0),reorder_level int not null default 0,version int not null default 1,created_at timestamptz not null default now(),updated_at timestamptz not null default now(),unique(branch_id,drug_id,batch_no));
create index inventory_lookup on medications.inventory_batches(branch_id,drug_id,expiry_date);
create table medications.stock_movements(id uuid primary key,batch_id uuid not null references medications.inventory_batches(id),kind text not null check(kind in ('receive','dispense','adjust','expire_writeoff')),quantity int not null,reason text,reference_type text,reference_id uuid,actor_id uuid not null,created_at timestamptz not null default now());
create table medications.prescriptions(id uuid primary key,visit_id uuid not null references ehr.visits(id),patient_id uuid not null references ehr.patients(id),prescriber_id uuid not null,branch_id uuid not null references admin.branches(id),status text not null default 'issued' check(status in ('issued','partially_dispensed','dispensed','cancelled','expired')),warnings jsonb not null default '[]',override_reason text,expires_at timestamptz not null,version int not null default 1,created_at timestamptz not null default now(),updated_at timestamptz not null default now());
create index prescriptions_branch on medications.prescriptions(branch_id,status,created_at);
create index prescriptions_patient on medications.prescriptions(patient_id,created_at desc);
create table medications.prescription_items(id uuid primary key,prescription_id uuid not null references medications.prescriptions(id),drug_id uuid not null references medications.drugs(id),dose text not null,frequency text not null,duration_days int not null check(duration_days>0),quantity int not null check(quantity>0),quantity_dispensed int not null default 0 check(quantity_dispensed between 0 and quantity),instructions text);
create table medications.dispensations(id uuid primary key,prescription_item_id uuid not null references medications.prescription_items(id),batch_id uuid not null references medications.inventory_batches(id),pharmacist_id uuid not null,quantity int not null check(quantity>0),warning_ack_note text,idempotency_key text not null,dispensed_at timestamptz not null default now(),unique(idempotency_key,prescription_item_id));

create table lab.lab_tests(id uuid primary key,code text unique not null,name text not null,specimen text,unit text,ref_low numeric,ref_high numeric,ref_text text,critical_low numeric,critical_high numeric,active boolean not null default true);
create table lab.lab_orders(id uuid primary key,visit_id uuid not null references ehr.visits(id),patient_id uuid not null references ehr.patients(id),ordered_by uuid not null,branch_id uuid not null references admin.branches(id),priority text not null default 'routine' check(priority in ('routine','urgent')),status text not null default 'ordered' check(status in ('ordered','sample_collected','in_progress','resulted','cancelled')),clinical_info text,version int not null default 1,created_at timestamptz not null default now(),updated_at timestamptz not null default now());
create index lab_orders_branch on lab.lab_orders(branch_id,status,created_at);
create table lab.lab_order_items(id uuid primary key,order_id uuid not null references lab.lab_orders(id),test_id uuid not null references lab.lab_tests(id),status text not null default 'ordered' check(status in ('ordered','pending','resulted','cancelled')),result_value text,result_text text,flag text,reference_range text,resulted_by uuid,resulted_at timestamptz,released_at timestamptz,released_by uuid);
create table lab.lab_results(id uuid primary key,order_item_id uuid not null references lab.lab_order_items(id),value text not null,unit text,ref_range text,flag text not null check(flag in ('normal','low','high','critical')),flag_override_reason text,reported_by uuid not null,reported_at timestamptz not null default now(),attachment_ref text,amends_result_id uuid references lab.lab_results(id),amendment_reason text,released_at timestamptz,released_by uuid);
create index lab_results_item on lab.lab_results(order_item_id,reported_at desc);
create view lab.current_results as select distinct on(order_item_id) * from lab.lab_results where amends_result_id is null order by order_item_id,reported_at desc;

create table insurance.insurers(id uuid primary key,name text not null,contact jsonb,integration_kind text not null default 'manual' check(integration_kind in ('manual','api')),active boolean not null default true);
create table insurance.patient_policies(id uuid primary key,patient_id uuid not null references ehr.patients(id),insurer_id uuid not null references insurance.insurers(id),member_no text not null,plan text,valid_from date not null,valid_to date,created_at timestamptz not null default now(),updated_at timestamptz not null default now());
create index patient_policy_lookup on insurance.patient_policies(patient_id,valid_from,valid_to);
create table insurance.claims(id uuid primary key,visit_id uuid not null unique references ehr.visits(id),patient_id uuid not null references ehr.patients(id),policy_id uuid not null references insurance.patient_policies(id),status text not null default 'draft' check(status in ('draft','submitted','approved','rejected','paid')),total_minor bigint not null default 0,currency char(3) not null default 'USD',rejection_reason text,submitted_at timestamptz,decided_at timestamptz,paid_at timestamptz,version int not null default 1,created_at timestamptz not null default now(),updated_at timestamptz not null default now());
create table insurance.claim_items(id uuid primary key,claim_id uuid not null references insurance.claims(id),source_type text not null check(source_type in ('consultation','lab_test','drug')),source_id uuid not null,description text not null,quantity int not null default 1,amount_minor bigint not null);

create table notifications.notifications(id uuid primary key,user_id uuid not null,kind text not null,title text not null,body text,ref_type text,ref_id uuid,read_at timestamptz,created_at timestamptz not null default now());
create index notifications_user_unread on notifications.notifications(user_id,read_at,created_at desc);
create table audit.audit_log(id uuid primary key,at timestamptz not null default now(),actor_id uuid,actor_role text,action text not null,resource_type text,resource_id uuid,patient_id uuid,branch_id uuid,outcome text not null default 'success',reason text,ip inet,request_id text,meta jsonb);
create index audit_patient_time on audit.audit_log(patient_id,at desc);
create index audit_actor_time on audit.audit_log(actor_id,at desc);
create table platform.idempotency_keys(key text primary key,actor_id uuid not null,request_hash bytea not null,response jsonb,status_code int,created_at timestamptz not null default now(),expires_at timestamptz not null);
create table platform.outbox(id uuid primary key,event_type text not null,payload jsonb not null,occurred_at timestamptz not null default now(),published_at timestamptz,attempts int not null default 0);
