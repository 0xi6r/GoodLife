create table medications.branch_drugs (
 branch_id uuid not null references admin.branches(id) on delete cascade,
 drug_id uuid not null references medications.drugs(id) on delete cascade,
 added_by uuid not null references auth.users(id),
 created_at timestamptz not null default now(),
 primary key(branch_id,drug_id)
);
create table medications.restock_requests (
 id uuid primary key,
 branch_id uuid not null references admin.branches(id),
 drug_id uuid references medications.drugs(id),
 drug_name text not null,
 requested_quantity int not null check(requested_quantity>0),
 reason text not null,
 status text not null default 'open' check(status in ('open','ordered','fulfilled','declined')),
 requested_by uuid not null references auth.users(id),
 resolved_by uuid references auth.users(id),
 resolution_note text,
 created_at timestamptz not null default now(),
 updated_at timestamptz not null default now()
);
create index restock_requests_branch_status on medications.restock_requests(branch_id,status,created_at desc);
