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
│   ├── (patient)/       # Patient portal routes
│   ├── (doctor)/        # Doctor routes
│   ├── (nurse)/         # Nurse routes
│   ├── (pharmacy)/      # Pharmacy routes
│   ├── (lab)/           # Lab routes
│   ├── (admin)/         # Admin routes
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

## API integration status

The screen flows currently use mock presentation data so they can be reviewed before the API is available. When the backend OpenAPI contract is added, replace the mock data with the generated API client and add the documented session, route guard, permissions, TanStack Query, and form-validation layers.

## Scripts

Run these from `apps/web`:

| Command | Purpose |
| --- | --- |
| `bun run dev` | Start the Next.js development server |
| `bun run build` | Create a production build |
| `bun run start` | Serve the production build |
| `bun run lint` | Run the configured Next.js lint command |
