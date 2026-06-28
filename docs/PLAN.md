# Implementation Plan & Architecture
## TaskFlow — To-Do List & Calendar Web Application

Dokumen ini menjelaskan **tech stack**, **arsitektur**, **desain database**, **kontrak API**,
dan **rencana eksekusi bertahap** untuk membangun aplikasi sesuai [PRD.md](./PRD.md).

---

## 1. Technology Stack

| Layer | Pilihan | Alasan |
|---|---|---|
| **Frontend** | React 18 + **Vite** + **TypeScript** | Build cepat, type-safety, ekosistem matang. |
| UI | **TailwindCSS** + **shadcn/ui** + lucide-icons | Mencocokkan desain referensi dengan cepat & konsisten. |
| Data fetching | **TanStack Query** + **axios** | Cache server-state, retry, invalidation otomatis. |
| Routing | **React Router v6** | Protected routes, nested layout. |
| Forms | **react-hook-form** + **zod** | Validasi deklaratif, DX baik. |
| Calendar | **react-day-picker** | Ringan, dapat di-style sesuai desain. |
| Drag & drop | **dnd-kit** | Modern, aksesibel, untuk Board view. |
| **Backend** | **Go 1.22+** | Performa, deployment statis, sesuai requirement. |
| HTTP router | **chi** | Idiomatic, middleware bersih, ringan. |
| DB access | **sqlc** + **pgx v5** | SQL type-safe (generate Go dari SQL), performa tinggi. |
| Migrasi | **golang-migrate** | Versioned schema migration. |
| Auth | **golang-jwt/jwt v5** + **bcrypt** | JWT access token + password hashing. |
| Session | **Redis** (go-redis v9) | Refresh token store, blacklist, rate limit. |
| Validation | **go-playground/validator** | Validasi struct request. |
| Config | **env** (caarlos0/env) + `.env` | 12-factor config. |
| Logging | **slog** (stdlib) | Structured logging native Go. |
| API docs | **swaggo/swag** | Generate OpenAPI/Swagger dari anotasi. |
| **Database** | **PostgreSQL 16** | Relational, robust, sesuai requirement. |
| Testing (BE) | **testify** + **testcontainers-go** | Unit + integration test nyata. |
| Testing (FE) | **Vitest** + **Testing Library** | Unit/component test. |
| **DevOps** | Docker, docker-compose, Makefile, GitHub Actions | Reproducible, CI/CD. |

---

## 2. Arsitektur Sistem

### 2.1 High-Level

```
┌──────────────┐      HTTPS/JSON      ┌─────────────────────────┐
│   React SPA  │  ───────────────▶    │   Go API (chi)          │
│  (Vite)      │  ◀───────────────    │                         │
│              │   JWT (Bearer)       │  ┌───────────────────┐  │
└──────────────┘                      │  │ Handler (HTTP)    │  │
       │                              │  ├───────────────────┤  │
       │ access token (memory)        │  │ Service (logic)   │  │
       │ refresh token (httpOnly)     │  ├───────────────────┤  │
       ▼                              │  │ Repository (sqlc) │  │
  Browser storage                     │  └─────────┬─────────┘  │
                                      └────────────┼────────────┘
                                                   │
                              ┌────────────────────┼─────────────┐
                              ▼                                  ▼
                       ┌─────────────┐                   ┌──────────────┐
                       │ PostgreSQL  │                   │   Redis      │
                       │ users,tasks │                   │ sessions,    │
                       └─────────────┘                   │ rate-limit   │
                                                         └──────────────┘
```

### 2.2 Backend — Layered (Clean) Architecture

```
internal/
  domain/         # entitas & interface (User, Task, repository interfaces)
  handler/        # HTTP layer (chi handlers, request/response DTO, validation)
  service/        # business logic (auth, task) — bergantung pada interface domain
  repository/     # implementasi akses data (sqlc + pgx, redis)
  middleware/     # auth (JWT), logging, recovery, rate-limit, CORS, request-id
  config/         # load env config
  pkg/
    jwt/          # token generate/parse
    hash/         # bcrypt
    response/     # error envelope & json helpers
db/
  migrations/     # golang-migrate (.up.sql / .down.sql)
  queries/        # *.sql untuk sqlc
cmd/
  api/main.go     # entrypoint: wiring, server, graceful shutdown
```

**Prinsip:** dependency mengarah ke dalam (handler → service → repository interface).
Service tidak tahu detail HTTP maupun SQL → mudah ditest & diganti.

### 2.3 Frontend — Feature-based

```
src/
  app/            # router, providers (QueryClient, Theme, Auth)
  features/
    auth/         # login, register, useAuth, api
    tasks/        # list view, board view, task modal, api, hooks
    calendar/     # calendar component, date selection
    dashboard/    # layout, status summary
  components/ui/   # shadcn primitives (button, card, dialog, ...)
  components/      # shared (Sidebar, Topbar, ThemeToggle)
  lib/            # axios instance, query client, utils
  types/          # shared TS types
```

---

## 3. Desain Database (PostgreSQL)

### 3.1 ERD

```
┌──────────────────────┐         ┌───────────────────────────┐
│ users                │         │ tasks                     │
├──────────────────────┤         ├───────────────────────────┤
│ id           UUID PK │ 1     n │ id            UUID PK     │
│ email        UNIQUE  │─────────│ user_id       UUID FK     │
│ password_hash        │         │ title         VARCHAR(200)│
│ name                 │         │ description   TEXT        │
│ email_verified BOOL  │         │ date          DATE        │
│ created_at           │         │ status        task_status │
│ updated_at           │         │ priority      task_priority│
└──────────────────────┘         │ tags          TEXT[]      │
                                 │ created_at    TIMESTAMPTZ │
                                 │ updated_at    TIMESTAMPTZ │
                                 └───────────────────────────┘
```

### 3.2 DDL (ringkas)

```sql
CREATE TYPE task_status   AS ENUM ('not_started', 'in_progress', 'done');
CREATE TYPE task_priority AS ENUM ('low', 'mid', 'high');

CREATE TABLE users (
  id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  email          CITEXT UNIQUE NOT NULL,
  password_hash  TEXT NOT NULL,
  name           VARCHAR(120) NOT NULL,
  email_verified BOOLEAN NOT NULL DEFAULT FALSE,
  created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE tasks (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  title       VARCHAR(200) NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  date        DATE NOT NULL,
  status      task_status   NOT NULL DEFAULT 'not_started',
  priority    task_priority NOT NULL DEFAULT 'mid',
  tags        TEXT[]        NOT NULL DEFAULT '{}',
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Index utama: query "tugas milik user pada rentang tanggal"
CREATE INDEX idx_tasks_user_date   ON tasks (user_id, date);
CREATE INDEX idx_tasks_user_status ON tasks (user_id, status);
```

### 3.3 Redis Keys

| Key | Tipe | TTL | Fungsi |
|---|---|---|---|
| `session:{userId}:{jti}` | string | = refresh TTL (7d) | Validasi refresh token aktif. |
| `blacklist:{jti}` | string | = sisa TTL access | Logout / revoke access token. |
| `ratelimit:{ip}:{route}` | counter | window (mis. 1m) | Rate limiting auth. |

---

## 4. Strategi Autentikasi (JWT + Redis)

1. **Register** → validasi → hash password (bcrypt) → simpan user. (Opsional: kirim email verifikasi.)
2. **Login** → verifikasi password →
   - **Access token** (JWT, TTL ~15 menit) berisi `sub=userId`, `jti`.
   - **Refresh token** (JWT/opaque, TTL ~7 hari) → disimpan di Redis `session:*`.
   - Access token dikirim ke client (in-memory / Authorization header).
   - Refresh token via **httpOnly Secure cookie**.
3. **Protected request** → middleware verifikasi access token + cek `blacklist:{jti}`.
4. **Refresh** → endpoint `/auth/refresh` baca cookie → validasi di Redis → **rotasi**
   (hapus lama, terbitkan baru) → cegah replay.
5. **Logout** → hapus `session:*` + tambah `blacklist:{jti}` access token.
6. **Otorisasi data** → setiap query task WAJIB difilter `WHERE user_id = $ctxUserId`.

---

## 5. Kontrak API (REST)

Base path: `/api/v1`. Format error envelope konsisten:

```json
{ "error": { "code": "VALIDATION_ERROR", "message": "...", "details": {} } }
```

### 5.1 Auth

| Method | Path | Auth | Deskripsi |
|---|---|---|---|
| POST | `/auth/register` | ❌ | Registrasi. |
| POST | `/auth/login` | ❌ | Login → access token + set refresh cookie. |
| POST | `/auth/refresh` | cookie | Rotasi token. |
| POST | `/auth/logout` | ✅ | Revoke session. |
| GET  | `/auth/me` | ✅ | Profil user saat ini. |
| GET  | `/auth/verify-email?token=` | ❌ | **[BONUS]** Verifikasi email. |

### 5.2 Tasks

| Method | Path | Deskripsi |
|---|---|---|
| GET | `/tasks?date=YYYY-MM-DD&status=&q=&from=&to=` | List/filter/search tugas user. |
| POST | `/tasks` | Buat tugas. |
| GET | `/tasks/{id}` | Detail tugas. |
| PATCH | `/tasks/{id}` | Update (termasuk ubah status / drag-drop). |
| DELETE | `/tasks/{id}` | Hapus tugas. |
| GET | `/tasks/summary?from=&to=` | Ringkasan count per status (dashboard). |

Semua endpoint `/tasks*` butuh JWT & otomatis scoped ke `user_id`.

### 5.3 System

| Method | Path | Deskripsi |
|---|---|---|
| GET | `/healthz` | Liveness/readiness (cek DB & Redis). |
| GET | `/swagger/*` | Swagger UI. |

---

## 6. Rencana Eksekusi Bertahap

Estimasi dirancang agar [MUST] selesai lebih dulu, bonus inkremental.
Setiap fase = serangkaian PR kecil (Conventional Commits).

### Fase 0 — Project Setup *(fondasi)* — ✅ **SELESAI**
- [x] Inisialisasi monorepo: `/backend`, `/frontend`, `/docs`, root `docker-compose.yml`, `Makefile`.
- [x] `.gitignore`, `.editorconfig`, `.env.example` (root, BE & FE).
- [x] docker-compose: postgres 16 + redis 7 (dev), dengan healthcheck.
- [x] CI skeleton (GitHub Actions: gofmt check + build + test; job frontend auto-skip sampai `package.json` ada).
- [x] Struktur backend layered + `go.mod` (Go 1.22) + `main.go` placeholder yang buildable.
- [x] Per-project Makefile backend (run/build/test/lint/migrate/sqlc passthrough).
- **DoD:** ✅ `docker compose up` menyalakan Postgres & Redis (keduanya *healthy*, lolos smoke test); repo terstruktur.

> **Catatan environment:** service `api` & `web` di compose berada di profile `app`
> (opt-in `--profile app`) dan baru di-build saat Dockerfile mendarat di Fase 8.
> Default host port: Postgres `5432`, Redis `6379`; bila bentrok dengan service lain,
> override via `.env` (port internal container tetap, config aplikasi tidak berubah).

### Fase 1 — Backend Foundation — ✅ **SELESAI**
- [x] Setup chi server, config loader (env + godotenv), slog JSON, graceful shutdown, `/healthz` (cek DB & Redis).
- [x] golang-migrate + migrasi `000001_init` (`users`, `tasks`, enum `task_status`/`task_priority`, index).
- [x] sqlc setup + generate (pgx/v5, override uuid→google/uuid, date/timestamptz→time.Time) + query awal `users`.
- [x] Middleware: request-id, real-ip, structured logging, JSON recoverer, CORS.
- [x] Koneksi pgxpool (registrasi codec uuid) + go-redis, dengan ping verifikasi saat startup.
- [x] CI: `go-version-file` dari `go.mod`; build, vet, gofmt, test hijau.
- **DoD:** ✅ server jalan, migrasi sukses (versi 1), `/healthz` → `200 {postgres:ok, redis:ok}`.

> **Verifikasi lokal:** `migrate up` → 2 tabel + 2 enum dibuat; `go build/vet/test` bersih;
> `GET /healthz` mengembalikan 200 dengan kedua dependency `ok`.

### Fase 2 — Authentication
- [ ] bcrypt hash, JWT pkg, Redis session store.
- [ ] Endpoint register/login/refresh/logout/me + rate limit.
- [ ] Auth middleware + blacklist.
- [ ] Unit test service auth + integration test (testcontainers).
- **DoD:** flow auth lengkap teruji; data ter-scope per user.

### Fase 3 — Task Management API
- [ ] CRUD tasks + summary + filter/search/date query.
- [ ] Validasi request, otorisasi per-user, error envelope.
- [ ] Integration test endpoint tasks.
- [ ] Anotasi swagger → generate Swagger UI.
- **DoD:** seluruh [MUST] API tasks & dashboard summary selesai + Swagger tampil.

### Fase 4 — Frontend Foundation
- [ ] Vite + TS + Tailwind + shadcn + router + QueryClient + axios interceptor.
- [ ] Layout: Sidebar + Topbar (sesuai desain), Theme provider (dark mode).
- [ ] Halaman Login & Register + AuthContext + protected route + auto-refresh token.
- **DoD:** user bisa login/register; route terproteksi; tema berfungsi.

### Fase 5 — Tasks UI (List & Board)
- [ ] List view: grup per status, kolom Task/Due Date/Tags/Priority, checkbox done.
- [ ] Board view: kolom Kanban + kartu + dnd-kit drag-drop ubah status.
- [ ] Task modal: create/edit (react-hook-form + zod).
- [ ] Filter status + search bar.
- **DoD:** List & Board sesuai desain; CRUD lewat UI; drag-drop & filter jalan.

### Fase 6 — Calendar & Dashboard
- [ ] Calendar (react-day-picker) dengan indikator tugas per tanggal.
- [ ] Pilih tanggal → daftar tugas tanggal itu + tombol tambah (pre-fill date).
- [ ] Dashboard: kalender + list tanggal terpilih + status summary cards.
- **DoD:** seluruh [MUST] Calendar & Dashboard selesai.

### Fase 7 — Hardening & Polish
- [ ] Responsive QA (mobile→desktop), aksesibilitas, empty/loading/error states.
- [ ] Frontend tests (Vitest) untuk komponen kritis.
- [ ] Rate limit, security headers, finalisasi CORS.
- [ ] Seed script + demo user.
- **DoD:** UX halus, error handling konsisten, tests hijau.

### Fase 8 — DevOps, Docs & Deploy
- [ ] Dockerfile multi-stage (BE & FE) + docker-compose full stack.
- [ ] GitHub Actions: lint + test + build (BE & FE) + (opsional) image push.
- [ ] README komprehensif (overview, setup, env, run, stack, demo creds).
- [ ] (Opsional) Deploy: API → Railway/Render/Fly.io, FE → Vercel, DB/Redis managed.
- **DoD:** `docker compose up` menjalankan full stack; CI hijau; README lengkap; (opsional) live demo.

---

## 7. Struktur Repository (Target)

```
aidece/
├─ docs/                  # PRD.md, PLAN.md, (ARCHITECTURE diagram)
├─ backend/
│  ├─ cmd/api/main.go
│  ├─ internal/{domain,handler,service,repository,middleware,config,pkg}
│  ├─ db/{migrations,queries}
│  ├─ sqlc.yaml
│  ├─ Dockerfile
│  └─ Makefile
├─ frontend/
│  ├─ src/{app,features,components,lib,types}
│  ├─ Dockerfile
│  └─ vite.config.ts
├─ .github/workflows/ci.yml
├─ docker-compose.yml
├─ .env.example
└─ README.md
```

---

## 8. Konvensi Engineering

- **Commits:** Conventional Commits (`feat:`, `fix:`, `chore:`, `test:`, `docs:`).
- **Branching:** `feat/<scope>` → PR → review → merge. History terstruktur (kriteria evaluasi).
- **Linting:** `golangci-lint` (BE), `eslint` + `prettier` (FE) — dijalankan di CI & pre-commit.
- **Secrets:** hanya via env; `.env` tidak di-commit; `.env.example` sebagai dokumentasi.
- **Definition of Done global:** lihat Acceptance Criteria di [PRD.md](./PRD.md#8).

---

## 9. Quick Start (target setelah Fase 8)

```bash
cp .env.example .env          # isi secret
docker compose up --build     # web, api, postgres, redis
# Frontend: http://localhost:5173
# API/Swagger: http://localhost:8080/swagger
# Demo: demo@taskflow.app / Password123!
```
