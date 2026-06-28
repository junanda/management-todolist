# TaskFlow — Frontend

React 19 + Vite + TypeScript + Tailwind CSS v4. Talks to the Go API for auth and
tasks; access token kept in memory, refresh token in an httpOnly cookie with
silent refresh.

## Stack

- **React 19** + **Vite 8** + **TypeScript**
- **Tailwind CSS v4** (class-based dark mode) with small shadcn-style UI primitives
- **React Router** (protected routes) · **TanStack Query** · **axios** (auth interceptors)
- **react-hook-form** + **zod** for forms

## Scripts

```bash
npm install
npm run dev      # dev server on http://localhost:5173
npm run build    # type-check + production build
npm run lint     # oxlint
npm run preview  # preview the production build
```

## Environment

Copy `.env.example` → `.env.local` and set the API base URL:

```
VITE_API_BASE_URL=http://localhost:8080/api/v1
```

The API must allow the frontend origin via `CORS_ALLOWED_ORIGINS` (already set to
`http://localhost:5173` in the backend `.env.example`).

## Structure

```
src/
  app/ (App.tsx router)
  components/        # layout (Sidebar, Topbar, AppLayout), ui/ primitives, theme
  features/auth/     # AuthContext, api, Login/Register pages
  pages/             # Dashboard (and placeholders filled in later phases)
  lib/               # axios instance + interceptors, query client, utils
  types/             # shared API types
```
