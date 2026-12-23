create schema if not exists messaging;
create table messaging.threads (
 id uuid primary key,
 created_by uuid not null references auth.users(id),
 created_at timestamptz not null default now(),
 updated_at timestamptz not null default now()
);
create table messaging.participants (
 thread_id uuid not null references messaging.threads(id) on delete cascade,
 user_id uuid not null references auth.users(id) on delete cascade,
 joined_at timestamptz not null default now(),
 primary key(thread_id,user_id)
);
create table messaging.messages (
 id uuid primary key,
 thread_id uuid not null references messaging.threads(id) on delete cascade,
 sender_id uuid not null references auth.users(id),
 body text not null check(length(body) between 1 and 5000),
 created_at timestamptz not null default now(),
 read_at timestamptz
);
create index messaging_messages_thread on messaging.messages(thread_id,created_at desc);
create index messaging_participant_user on messaging.participants(user_id,thread_id);
