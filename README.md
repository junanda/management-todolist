# TaskFlow — To-Do List & Calendar Web Application

A production-grade task manager with an interactive calendar. Users authenticate,
then organize their daily tasks across **List**, **Board (Kanban)**, and **Calendar**
views with full status tracking. Built for the AI Engineer take-home assignment.

> **Demo credentials** (after seeding): `demo@taskflow.app` / `Password123!`

---

## ✨ Features

**Core**
- 🔐 Authentication — register, login, logout, protected routes; JWT access tokens
  with Redis-backed refresh-token rotation; each user only sees their own data
- ✅ Task management — create, edit, delete, and view tasks (title, description,
  date, status, priority, tags)
- 📅 Calendar — view tasks by date, select any date, see that day's tasks, and
  create tasks for the selected date
- 📊 Dashboard — calendar + selected-date task list + live status summary
  (Not Started / In Progress / Done)
- 🗄️ PostgreSQL persistence for all user and task data; Redis for sessions

**Bonus**
- 🔎 Filter by status & search by title/description
- 🖱️ Drag-and-drop task management (Kanban board)
- 🌗 Dark mode · 📱 responsive UI · 🎨 modern UI/UX (List & Board views)
- 📚 API documentation (OpenAPI/Swagger)
- 🧪 Unit & integration tests (backend with testcontainers; frontend with Vitest)
- 🐳 Docker support · ⚙️ CI (GitHub Actions) · 🌱 demo seed data

## 🧱 Tech Stack

| Layer | Technology |
|---|---|
| Frontend | React 19, Vite, TypeScript, Tailwind CSS v4, TanStack Query, React Router, react-hook-form + zod, dnd-kit, react-day-picker |
| Backend | Go 1.25+, chi, sqlc + pgx, golang-migrate (embedded), slog |
| Database | PostgreSQL 16 |
| Session / cache | Redis 7 |
| Auth | JWT (access) + Redis refresh-token rotation, bcrypt |
| Tooling | Docker, docker-compose, GitHub Actions, swaggo |

## 🏗️ Architecture

```
┌────────────┐   JSON / JWT    ┌──────────────────────────────┐
│ React SPA  │ ───────────────▶│ Go API (chi)                 │
│ (nginx)    │ ◀───────────────│ handler → service → repository│
└────────────┘                 └───────────┬──────────────────┘
                                   ┌────────┴────────┐
                                   ▼                 ▼
                            ┌────────────┐    ┌────────────┐
                            │ PostgreSQL │    │   Redis    │
                            └────────────┘    └────────────┘
```

- **Backend** follows a layered (clean) architecture: `handler` (HTTP) →
  `service` (business logic) → `repository` (data access via sqlc/pgx + Redis),
  depending inward on `domain` interfaces. Migrations are embedded and applied on
  startup.
- **Frontend** is feature-based (`features/auth`, `features/tasks`,
  `features/calendar`) with shared UI primitives and an axios layer that handles
  silent token refresh.

## 🚀 Quick Start (Docker)

Prerequisites: Docker + Docker Compose.

```bash
cp .env.example .env            # adjust secrets/ports if needed
docker compose --profile app up --build
```

- Web app → http://localhost:5173
- API → http://localhost:8080  ·  Swagger UI → http://localhost:8080/swagger/index.html

Seed a demo user and sample tasks:

```bash
docker compose exec api /app/seed
# then log in with demo@taskflow.app / Password123!
```

Stop everything: `docker compose --profile app down` (add `-v` to wipe data).

## 🛠️ Local Development (without Docker for the apps)

Requires Go 1.25+, Node 22+, and Docker (for Postgres + Redis).

```bash
# 1. Start infra
docker compose up -d postgres redis

# 2. Backend
cd backend
cp .env.example .env             # ensure DATABASE_URL / REDIS_URL match your ports
make seed                        # optional: demo user + sample tasks
make run                         # API on :8080 (migrations auto-apply)

# 3. Frontend (new terminal)
cd frontend
cp .env.example .env.local       # VITE_API_BASE_URL=http://localhost:8080/api/v1
npm install
npm run dev                      # http://localhost:5173
```

> **Port note:** defaults are Postgres `5432` and Redis `6379`. If those are taken
> on your machine, change `POSTGRES_PORT` / `REDIS_PORT` in `.env` and update
> `backend/.env`'s `DATABASE_URL` / `REDIS_URL` accordingly (container-internal
> ports stay the same).

## 🔧 Environment Variables

| Variable | Description | Default |
|---|---|---|
| `DATABASE_URL` | PostgreSQL connection string | `postgres://taskflow:…@postgres:5432/taskflow` |
| `REDIS_URL` | Redis connection string | `redis://:…@redis:6379/0` |
| `JWT_SECRET` | HMAC secret for signing JWTs | _(set in `.env`)_ |
| `JWT_ACCESS_TTL` | Access-token lifetime | `15m` |
| `JWT_REFRESH_TTL` | Refresh-token lifetime | `168h` |
| `CORS_ALLOWED_ORIGINS` | Comma-separated allowed origins | `http://localhost:5173` |
| `API_PORT` | API listen port | `8080` |
| `VITE_API_BASE_URL` | API base URL baked into the frontend | `http://localhost:8080/api/v1` |

See [.env.example](.env.example), [backend/.env.example](backend/.env.example), and
[frontend/.env.example](frontend/.env.example).

## 📚 API

- Interactive docs: **Swagger UI** at `/swagger/index.html`
- Base path: `/api/v1`
- Auth: `POST /auth/register`, `POST /auth/login`, `POST /auth/refresh`,
  `POST /auth/logout`, `GET /auth/me`
- Tasks: `GET|POST /tasks`, `GET /tasks/summary`, `GET|PATCH|DELETE /tasks/{id}`
- Errors use a consistent envelope: `{ "error": { "code", "message", "details" } }`

## 🧪 Testing

```bash
# Backend
cd backend
make test               # unit tests (race + coverage)
make test-integration   # integration tests with real Postgres+Redis (testcontainers; needs Docker)

# Frontend
cd frontend
npm run test            # Vitest
npm run lint            # oxlint
```

## 📁 Project Structure

```
.
├─ backend/
│  ├─ cmd/api, cmd/seed         # entrypoints
│  ├─ internal/{domain,handler,service,repository,middleware,config,pkg}
│  ├─ db/{migrations,queries}   # SQL + embedded migrations
│  └─ docs/                     # generated OpenAPI spec
├─ frontend/
│  └─ src/{features,components,pages,lib,types}
├─ .github/workflows/ci.yml     # lint, test, build, docker
├─ docker-compose.yml
└─ Makefile
```

## ☁️ Deployment

### Single VPS, one subdomain (recommended — self-contained, auto HTTPS)

Runs the whole stack (Postgres + Redis + API + SPA) on one box behind **Caddy**,
which terminates TLS (Let's Encrypt) and serves everything from a single origin —
no CORS hassle, secure cookies. Sized to fit a 1 vCPU / 1 GB VPS.

```bash
# 1. DNS: point a subdomain at the VPS, e.g.
#    taskflow.example.com  A  -> <VPS_PUBLIC_IP>
# 2. Open firewall ports 80 and 443
# 3. (1 GB box) add a swap file as a safety net
sudo fallocate -l 2G /swapfile && sudo chmod 600 /swapfile
sudo mkswap /swapfile && sudo swapon /swapfile

# 4. Deploy
git clone https://github.com/junanda/management-todolist.git
cd management-todolist
cp .env.prod.example .env.prod         # set DOMAIN + strong secrets
docker compose --env-file .env.prod -f docker-compose.prod.yml up -d --build

# 5. Seed demo data (optional)
docker compose --env-file .env.prod -f docker-compose.prod.yml exec api /app/seed
```

Caddy obtains a certificate automatically on first run; the app is then live at
`https://<DOMAIN>` (API at `/api/v1`, Swagger at `/swagger/index.html`).

### Managed PaaS (alternative)

- **API** → any container host (Render / Koyeb / Fly.io / Cloud Run); provide
  `DATABASE_URL`, `REDIS_URL`, `JWT_SECRET`, `CORS_ALLOWED_ORIGINS`, and set
  `APP_ENV=production`. Migrations run on boot.
- **Frontend** → static hosting (Vercel / Netlify); set `VITE_API_BASE_URL` to the
  API URL at build time.
- **Database / Redis** → managed Postgres (e.g. Neon) and Redis (e.g. Upstash).

## ✅ Requirement Coverage

Authentication · Calendar (view/select/create by date) · Task CRUD · Dashboard
(calendar + list + status summary) · Database persistence — all implemented, plus
filtering, search, drag-and-drop, dark mode, responsive UI, API docs, tests,
Docker, and CI.

## 📄 License

For evaluation purposes.
