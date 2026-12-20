# GoodLife API

The backend is a Go HTTP API backed by PostgreSQL and is intended to run on a Linux VPS. This folder is the backend root. The API contract and architecture are described in [`../../docs/backend-design.md`](../../docs/backend-design.md) and [`../../docs/backend-architecture.md`](../../docs/backend-architecture.md).

## Prerequisites

- Go 1.22 or newer
- PostgreSQL with permission to create the `citext`, `btree_gist`, and `pg_trgm` extensions
- `psql` available on your `PATH` to apply the SQL migration
- A Linux service manager such as `systemd` for a persistent VPS deployment (optional for local setup)

## 1. Create a database

Create an empty PostgreSQL database for GoodLife, then set `DATABASE_URL` in your shell. For example, in Bash:

```bash
export DATABASE_URL='postgres://goodlife_user:your-password@localhost:5432/goodlife?sslmode=disable'
```

Use credentials and TLS settings appropriate for your environment. Keep secrets out of source control and shell history.

## 2. Apply the schema

From the backend directory (`apps/api`), apply the initial migration:

```bash
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0001_init.up.sql
```

This creates the application schemas and tables. It intentionally adds no sample users, patients, facilities, catalogue entries, or other demo records. The down migration drops all application schemas and their data; use it only when deliberately resetting a disposable database.

## 3. Configure the API

The API reads configuration from process environment variables. It does not load a `.env` file. Set at least the database URL and a private signing key of 32 bytes or more:

```bash
export JWT_SIGNING_KEY='replace-with-a-private-random-secret-of-at-least-32-bytes'
export HTTP_ADDR=':8080'
export APP_ENV='production'
export COOKIE_SECURE='true'
```

Generate a signing key on the VPS with `openssl rand -hex 32` and store it in your secret manager or service environment file. Do not use the example value above.

Optional settings:

| Variable | Default | Purpose |
| --- | --- | --- |
| `ACCESS_TOKEN_TTL` | `15m` | Access token lifetime; Go duration format |
| `REFRESH_TOKEN_TTL` | `168h` | Refresh token lifetime; Go duration format |
| `COOKIE_DOMAIN` | Empty | Domain for the refresh cookie |
| `COOKIE_SECURE` | `false` | Set to `true` when serving over HTTPS |
| `RATE_LIMIT_AUTH` | `10` | Requests per minute per client for public authentication routes |

For a deployed environment, set a strong secret using your platform's secret manager, enable secure cookies, and provide the deployment's PostgreSQL TLS settings in `DATABASE_URL`.

## 4. Provision the first administrator

The API does not create a default administrator or facility. Run this one-time bootstrap from the `apps/api` directory after applying the migration. It creates an initial facility and administrator, hashes the password with bcrypt in PostgreSQL, and assigns that facility to the administrator. Use a unique facility code and a strong password. The password is entered through a silent prompt and is not stored in the SQL file.

Start an interactive `psql` session:

```bash
psql "$DATABASE_URL" -v ON_ERROR_STOP=1
```

Paste the following into the `psql` prompt, replacing the example facility values before running it:

```sql
CREATE EXTENSION IF NOT EXISTS pgcrypto;
\prompt 'Administrator email: ' admin_email
\prompt 'Administrator full name: ' admin_name
\prompt -s 'Administrator password: ' admin_password
\echo

BEGIN;
INSERT INTO admin.branches (id, code, name, timezone)
VALUES (gen_random_uuid(), 'TEST', 'Testing Facility', 'UTC')
RETURNING id AS branch_id \gset

INSERT INTO auth.users (id, email, password_hash, role, full_name)
VALUES (
  gen_random_uuid(),
  :'admin_email',
  crypt(:'admin_password', gen_salt('bf', 12)),
  'admin',
  :'admin_name'
)
RETURNING id AS admin_id \gset

\unset admin_password
INSERT INTO auth.user_branches (user_id, branch_id)
VALUES (:'admin_id', :'branch_id');
COMMIT;
```

Exit `psql` with `\q`. Then sign in through the frontend using the administrator email and password. The login response includes the facility assignment, which the frontend uses for the admin's active branch. Run this bootstrap only once per database; choose a different facility code if `TEST` is already in use.

## 5. Start the service

From `apps/api`, download the Go module dependencies and start the API:

```bash
go mod download
go run ./cmd/api
```

For a VPS deployment, build a Linux binary during deployment and run it under a service manager such as `systemd` or a container runtime. For example, from `apps/api`:

```bash
go build -o goodlife-api ./cmd/api
```

Store production values in a root-managed environment file such as `/etc/goodlife-api.env`, with permissions restricted to root and the service account. Do not put signing keys or database passwords in the repository. A minimal systemd unit can load that file:

```ini
[Unit]
Description=GoodLife API
After=network-online.target
Wants=network-online.target

[Service]
User=goodlife
Group=goodlife
WorkingDirectory=/opt/goodlife-api
EnvironmentFile=/etc/goodlife-api.env
ExecStart=/opt/goodlife-api/goodlife-api
Restart=on-failure
RestartSec=5
NoNewPrivileges=true
PrivateTmp=true

[Install]
WantedBy=multi-user.target
```

Install the binary at `/opt/goodlife-api/goodlife-api`, make it executable by the service account, then reload systemd and enable/start `goodlife-api.service`. Run the process behind a TLS reverse proxy and expose only the required HTTP port. The server listens on `HTTP_ADDR` (default `:8080`). The health endpoints are:

- `GET /healthz` — process health
- `GET /readyz` — database readiness

Check that the service is reachable from the VPS:

```bash
curl -i http://127.0.0.1:8080/healthz
curl -i http://127.0.0.1:8080/readyz
```

When the service is behind a TLS reverse proxy, check the public host as well:

```bash
curl -i https://droplet-matchbox-psychic.ngrok-free.dev/healthz
curl -i https://droplet-matchbox-psychic.ngrok-free.dev/readyz
```

Both endpoints return JSON with HTTP `200` when healthy and ready. `/readyz` returns an error response when PostgreSQL cannot be reached.

Protected API routes are under `/api/v1`. Staff requests must include a bearer access token and an `X-Branch-ID` matching one of the staff member's assigned facilities. Patient requests use the bearer token and are scoped to the linked patient account.

## Current scope and integration notes

The initial API includes authentication, user and facility administration, patient records, visits and notes, appointments, vitals, prescriptions and inventory, laboratory orders and results, insurance claims, audit logs, and notifications. There are no external payment, insurer, messaging, or file-storage adapters yet. Backend deployment URLs and frontend connection details should be configured once those environments are provided.
