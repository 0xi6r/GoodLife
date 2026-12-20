# GoodLife API

The backend is a Go HTTP API backed by PostgreSQL. This folder is the backend root. The API contract and architecture are described in [`../../docs/backend-design.md`](../../docs/backend-design.md) and [`../../docs/backend-architecture.md`](../../docs/backend-architecture.md).

## Prerequisites

- Go 1.22 or newer
- PostgreSQL with permission to create the `citext`, `btree_gist`, and `pg_trgm` extensions
- `psql` available on your `PATH` to apply the SQL migration

## 1. Create a database

Create an empty PostgreSQL database for GoodLife, then set `DATABASE_URL` to its connection string. For example, in PowerShell:

```powershell
$env:DATABASE_URL = "postgres://goodlife_user:your-password@localhost:5432/goodlife?sslmode=disable"
```

Use credentials and TLS settings appropriate for your environment. Keep secrets out of source control and shell history.

## 2. Apply the schema

From this directory, apply the initial migration:

```powershell
psql $env:DATABASE_URL -v ON_ERROR_STOP=1 -f .\migrations\0001_init.up.sql
```

This creates the application schemas and tables. It intentionally adds no sample users, patients, facilities, catalogue entries, or other demo records. The down migration drops all application schemas and their data; use it only when deliberately resetting a disposable database.

## 3. Configure the API

The API reads configuration from process environment variables. It does not load a `.env` file. Set at least the database URL and a private signing key of 32 bytes or more:

```powershell
$env:JWT_SIGNING_KEY = "replace-with-a-private-random-secret-of-at-least-32-bytes"
$env:HTTP_ADDR = ":8080"
$env:APP_ENV = "development"
```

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

The API does not create a default administrator or facility. Before staff can sign in, an operator must provision the first administrator account, a facility, and its branch assignment through the deployment's controlled database/bootstrap process. Do not use a shared or demo password. After bootstrap, administrators can manage staff accounts and facilities through the API.

## 5. Start the service

From `apps/api`, download the Go module dependencies and start the API:

```powershell
go mod download
go run ./cmd/api
```

The server listens on `HTTP_ADDR` (default `:8080`). The health endpoints are:

- `GET /healthz` — process health
- `GET /readyz` — database readiness

Protected API routes are under `/api/v1`. Staff requests must include a bearer access token and an `X-Branch-ID` matching one of the staff member's assigned facilities. Patient requests use the bearer token and are scoped to the linked patient account.

## Current scope and integration notes

The initial API includes authentication, user and facility administration, patient records, visits and notes, appointments, vitals, prescriptions and inventory, laboratory orders and results, insurance claims, audit logs, and notifications. There are no external payment, insurer, messaging, or file-storage adapters yet. Backend deployment URLs and frontend connection details should be configured once those environments are provided.
