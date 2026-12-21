create table auth.user_profile_photos (
 user_id uuid primary key references auth.users(id) on delete cascade,
 mime_type text not null check (mime_type in ('image/jpeg','image/png')),
 photo bytea not null,
 updated_at timestamptz not null default now()
);
