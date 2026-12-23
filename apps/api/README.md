# GoodLife API

The backend is a Go HTTP API backed by PostgreSQL and is intended to run on a Linux environment.
The API contract and architecture are described in [`../../docs/backend-design.md`](../../docs/backend-design.md) and [`../../docs/backend-architecture.md`](../../docs/backend-architecture.md).

## Prerequisites

- Go 1.22 or newer
- PostgreSQL with permission to create the `citext`, `btree_gist`, and `pg_trgm` extensions
- `psql` available on your `PATH` to apply the SQL migration
- A Linux service manager such as `systemd` for a persistent deployment

## 1. Create a database and the `.env` file

Create an empty PostgreSQL database for GoodLife.

Then, from the backend directory (`apps/api`), create your environment file from the template:

```bash
cp .env.example .env
```

Edit `.env` and set at least `DATABASE_URL` and `JWT_SIGNING_KEY`:

```text
APP_ENV=development
HTTP_ADDR=:8080
DATABASE_URL='postgres://psql:replace-with-password@localhost:5432/goodlife?sslmode=disable'
JWT_SIGNING_KEY='replace-with-a-private-random-secret-of-at-least-32-bytes'
ACCESS_TOKEN_TTL=15m
REFRESH_TOKEN_TTL=168h
COOKIE_DOMAIN=
COOKIE_SECURE=false
RATE_LIMIT_AUTH=10
```

Generate a signing key with `openssl rand -hex 32`. Do not use the example value above.

Rules for the file:

- **Never commit `.env`.** Add it to `.gitignore`. Commit only `.env.example`, which holds placeholder values and no secrets.
- **Format:** one `KEY=value` per line, no `export` prefix. Wrap values containing special characters (`$`, `#`, spaces, `&`) in single quotes, as above. This quoting works for both the API and Bash.
- **Location:** the API reads `.env` from its working directory, so run it from `apps/api` (or set the service `WorkingDirectory`, see step 5).
- **Precedence:** variables already set in the process environment override values in `.env`. This lets a deployment inject secrets without a file.
- **Permissions:** restrict the file to your user: `chmod 600 .env`.

Use credentials and TLS settings appropriate for your environment. Keep secrets out of source control and shell history.

## 2. Apply the schema

`psql` does not read `.env`, so load the file into your shell first. On a fresh database, apply the migrations from `apps/api`:

```bash
set -a; source .env; set +a
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0001_init.up.sql
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0002_user_profile_photos.up.sql
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0003_medicine_catalog_restock.up.sql
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0004_staff_messaging.up.sql
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0005_patient_account_details.up.sql
```

`set -a` exports every variable the file defines, and `set +a` turns that off again. The variables last only for the current shell session.

For an existing database, apply only new migrations that have not already been run. Apply unapplied migrations in order. If the API uses a separate database role from the migration owner, grant it access to new tables and schemas:

```sql
GRANT SELECT, INSERT, UPDATE, DELETE ON auth.user_profile_photos TO goodlife_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA medications TO goodlife_app;
GRANT USAGE ON SCHEMA messaging TO goodlife_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA messaging TO goodlife_app;
```

Replace `goodlife_app` with the role in the API's `DATABASE_URL`.

This creates the application schemas and tables, including private profile photo storage and patient account details used to prefill first appointment bookings. Apply later numbered migrations in order when updating an existing database. It intentionally adds no sample users, patients, facilities, catalogue entries, or other demo records. The down migration drops all application schemas and their data; use it only when deliberately resetting a disposable database.

When using the full reset script in step 4, you do not need to apply this migration manually; the script drops and recreates the schema itself.

## 3. Configure the API

The API loads `.env` from its working directory at startup, then reads configuration from process environment variables. A missing `.env` is fine. A malformed one stops startup with an error.

Required: the database URL and a private signing key of 32 bytes or more (set in step 1).

| Variable | Default | Purpose |
| --- | --- | --- |
| `DATABASE_URL` | none (required) | PostgreSQL connection string |
| `JWT_SIGNING_KEY` | none (required) | Token signing secret, at least 32 bytes |
| `APP_ENV` | `development` | Environment name, use `production` when deployed |
| `HTTP_ADDR` | `:8080` | Address the server listens on |
| `ACCESS_TOKEN_TTL` | `15m` | Access token lifetime; Go duration format |
| `REFRESH_TOKEN_TTL` | `168h` | Refresh token lifetime; Go duration format |
| `COOKIE_DOMAIN` | Empty | Domain for the refresh cookie |
| `COOKIE_SECURE` | `false` | Set to `true` when serving over HTTPS |
| `RATE_LIMIT_AUTH` | `10` | Requests per minute per client for public authentication routes |

For a deployed environment, use a strong secret from your platform's secret manager, set `APP_ENV=production` and `COOKIE_SECURE=true`, and provide the deployment's PostgreSQL TLS settings in `DATABASE_URL`.

## 4. Reset the database and provision an administrator

`set.sh` is a one-command fresh setup for testing. Stop the API before running it. It drops **every user-created schema and all data** in the target database, recreates the schema, grants the API role access, and provisions an administrator with an assigned facility. It does not check `APP_ENV`. Do not point it at a database whose data you need to keep. A database owner or superuser with permission to drop all user-created schemas is required.

`set.sh` loads `.env` itself, from the same directory as the script (`apps/api/.env`). Variables already set in your shell take precedence over values in the file. Set `ENV_FILE=/path/to/file` to use a different file. From `apps/api`, add the database-owner connection to `.env` for local testing (or export it in the shell):

```text
BOOTSTRAP_DATABASE_URL='postgres://db_owner:password@host:5432/goodlife?sslmode=require'
```

Then run:

```bash
bash ./set.sh
```

If the API uses a separate restricted role, `DATABASE_URL` should point to that role and `BOOTSTRAP_DATABASE_URL` to the owner so the script can grant the required table permissions. If the API connects as the database owner, `DATABASE_URL` alone is enough. Alternatively, set `APP_DATABASE_URL` to the API connection or set `APP_DB_ROLE` to its PostgreSQL role name.

On a deployed host, do not keep owner credentials in the `.env` or environment file the running API uses. Export `BOOTSTRAP_DATABASE_URL` in the shell for the setup run only.

Default test details:

| Setting | Default |
| --- | --- |
| Admin email | `admin@example.test` |
| Admin password | `GoodLifeDemo123!` |
| Facility code | `DEMO` |
| Facility name | `GoodLife Demo Facility` |
| Facility time zone | `UTC` |

Override these defaults by adding `ADMIN_EMAIL`, `ADMIN_NAME`, `ADMIN_PASSWORD`, `BRANCH_CODE`, `BRANCH_NAME`, and `BRANCH_TIMEZONE` to `.env` (or the shell) before running the script. For a deployment, provide the appropriate values and a strong password through your secret manager. The script prints the default test password when using it, but does not print a custom `ADMIN_PASSWORD`.

After setup, sign in through the frontend with the provisioned admin email and password. The frontend selects the assigned facility from the access token.

## 5. Start the service

From `apps/api`, with `.env` in place, download the Go module dependencies and start the API:

```bash
go mod download
go run ./cmd/api
```

`go run` needs no extra loading step because the API reads `.env` itself.

For a VPS deployment, build a Linux binary during deployment and run it under a service manager such as `systemd` or a container runtime. For example, from `apps/api`:

```bash
go build -o goodlife-api ./cmd/api
```

For production, prefer a root-managed environment file such as `/etc/goodlife-api.env`, with permissions restricted to root and the service account, loaded by systemd. This keeps secrets out of the application directory. Use the same `KEY=value` format as `.env`, without the `export` prefix. Do not put signing keys or database passwords in the repository. A minimal systemd unit can load that file:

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

Notes on `.env` in production:

- The binary also reads a `.env` in its `WorkingDirectory` if one exists. Values set through `EnvironmentFile` take precedence, but avoid keeping two sources that can drift. Use one: the systemd environment file on servers, `.env` for local development.
- systemd treats quotes and special characters slightly differently from Bash. After editing the environment file, check that values such as `DATABASE_URL` arrive intact with `systemctl show goodlife-api -p Environment` or by confirming that `/readyz` returns `200`.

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
curl -i https://example.com/healthz
curl -i https://example.com/readyz
```

Both endpoints return JSON with HTTP `200` when healthy and ready. `/readyz` returns an error response when PostgreSQL cannot be reached.

Protected API routes are under `/api/v1`. Staff requests must include a bearer access token and an `X-Branch-ID` matching one of the staff member's assigned facilities. Patient requests use the bearer token and are scoped to the linked patient account.

## Current scope and integration notes

The initial API includes authentication, user and facility administration, patient records, visits and notes, appointments, vitals, prescriptions and inventory, laboratory orders and results, insurance claims, audit logs, notifications, staff-only direct messaging, and private profile photos stored in PostgreSQL. There are no external payment, insurer, or file-storage adapters yet. Backend deployment URLs and frontend connection details should be configured once those environments are provided.
