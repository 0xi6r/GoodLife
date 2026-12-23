alter table auth.users
  add column date_of_birth date,
  add column sex text check (sex in ('F', 'M', 'O'));
