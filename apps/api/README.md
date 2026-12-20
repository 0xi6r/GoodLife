# GoodLife API

Go HTTP API for the GoodLife frontend. The service follows `docs/backend-design.md`; it uses PostgreSQL and exposes the `/api/v1` contract.

## Configuration

Set these environment variables before starting the service:

| Variable | Required | Default | Purpose |
| --- | --- | --- | --- |
| `DATABASE_URL` | Yes | — | PostgreSQL connection string |
| `JWT_SIGNING_KEY` | Yes | — | Secret with at least 32 bytes |
| `HTTP_ADDR` | No | `:8080` | HTTP listen address |
| `APP_ENV` | No | `development` | Runtime environment label |
| `ACCESS_TOKEN_TTL` | No | `15m` | Access token lifetime |
| `REFRESH_TOKEN_TTL` | No | `168h` | Refresh token lifetime |
| `COOKIE_DOMAIN` | No | — | Refresh cookie domain |
| `COOKIE_SECURE` | No | `false` | Set secure cookies in production |
| `RATE_LIMIT_AUTH` | No | `10` | Requests per minute per client for public auth routes |

Run the SQL migrations in `migrations/` against PostgreSQL before starting the API. Provision the first administrator and facility through a controlled deployment process; the service does not seed accounts, patients, catalogues, or other demo records.

The API provides `/healthz` for process health and `/readyz` for database readiness. Use the Go toolchain to build and run it in the deployment environment. No frontend demo data or development credentials are included.

## Initial scope

Authentication, staff and facility administration, patient records, visits and notes, appointments, observations, prescriptions and inventory, laboratory orders and results, insurance claims, audit logs, and notifications. External payment, insurer, messaging, and file-storage integrations remain behind future adapters.
