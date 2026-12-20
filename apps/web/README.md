# GoodLife Web

The GoodLife web application is a responsive, role-based healthcare management frontend built with Next.js and TypeScript. It is currently a frontend-only implementation using realistic in-memory screen data; it does not yet call the Go API.

## Prerequisites

- [Bun](https://bun.sh/) installed

## Run locally

From the repository root:

```bash
bun install
bun --cwd apps/web run dev
```

Open [http://localhost:3000](http://localhost:3000).

To make a production build:

```bash
bun --cwd apps/web run build
bun --cwd apps/web run start
```

## Demo access

At `/login`, use the following values:

| Field | Value |
| --- | --- |
| Email | `jane.wanjiru@example.com` |
| Password | `goodlife-demo` |

Choose a workspace using the **Demo role** selector before selecting **Sign in**.

> This is a UI-only demo. Authentication is not connected to an API yet, so the supplied fields are not validated.

## Available workspaces

| Role | Main route | Included experience |
| --- | --- | --- |
| Patient | `/patient` | Home dashboard, health summary, appointments, booking dialog |
| Doctor | `/doctor` | Daily schedule, patient search, patient visit workspace |
| Nurse | `/nurse` | Daily queue |
| Pharmacy | `/pharmacy` | Prescription queue and dispensing review panel |
| Lab | `/lab` | Lab order queue and results entry panel |
| Admin | `/admin/users` | User management table |

Navigation destinations that are not yet full data views provide an intentional placeholder instead of a missing route.

## Project structure

```text
src/
├── app/
│   ├── patient/         # Patient portal routes
│   ├── doctor/          # Doctor routes
│   ├── nurse/           # Nurse routes
│   ├── pharmacy/        # Pharmacy routes
│   ├── lab/             # Lab routes
│   ├── admin/           # Admin routes
│   ├── login/           # Public sign-in screen
│   └── globals.css      # Tokens, layouts, components, responsive rules
└── components/
    ├── app-shell.tsx    # Shared role navigation, top bar, responsive shell
    ├── status-badge.tsx # Shared status labels and accessible colour treatment
    └── feature-placeholder.tsx
```

## Design and accessibility

The interface follows the frontend design reference in [`../../docs/frontend-design.md`](../../docs/frontend-design.md):

- GoodLife teal design tokens and light theme
- Role-based navigation and staff branch context
- Responsive staff sidebar, mobile drawer, and patient bottom navigation
- Status badges with text in addition to colour
- Keyboard-visible focus states, programmatic labels, and semantic tables
- No patient data in routes or document titles

## Backend connection

The login and patient registration forms call the Go API. The API base URL is set in `GOODLIFE_API_URL`; Next.js proxies `/api/v1` requests to that host so browser requests stay same-origin. The default points to the current test backend at `https://droplet-matchbox-psychic.ngrok-free.dev`.

To change the backend host, copy `.env.example` to `.env.local`, edit `GOODLIFE_API_URL`, and restart the Next.js development server:

```bash
cp apps/web/.env.example apps/web/.env.local
```

Set the same variable in the frontend hosting environment before building/deploying. Never add credentials or signing keys to this frontend variable. The shared client at `src/lib/api.ts` stores the short-lived access token in `sessionStorage` and sends staff requests with the first branch in the token. The refresh token remains in the API's HTTP-only cookie.

The dashboard pages still need their data and actions connected to API endpoints; current API integration covers login and patient registration.

## Scripts

Run these from `apps/web`:

| Command | Purpose |
| --- | --- |
| `bun run dev` | Start the Next.js development server |
| `bun run build` | Create a production build |
| `bun run start` | Serve the production build |
| `bun run lint` | Run the configured Next.js lint command |
