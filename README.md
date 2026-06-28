# TaskFlow — To-Do List & Calendar Web Application

A production-grade task management app with an interactive calendar, built for the
AI Engineer take-home assignment. Users authenticate, then organize daily tasks across
**List**, **Board (Kanban)**, and **Calendar** views with full status tracking.

> 🚧 **Status:** under active development. See the phased roadmap in
> [docs/PLAN.md](docs/PLAN.md). Current phase: **Fase 0 — Project Setup ✅**

## Tech Stack

| Layer | Technology |
|---|---|
| Frontend | React 18, Vite, TypeScript, TailwindCSS, shadcn/ui, TanStack Query |
| Backend | Go 1.22, chi, sqlc + pgx, golang-migrate |
| Database | PostgreSQL 16 |
| Session/Cache | Redis 7 |
| Auth | JWT (access) + Redis-backed refresh tokens, bcrypt |
| DevOps | Docker, docker-compose, GitHub Actions |

## Documentation

- 📋 [Product Requirements (PRD)](docs/PRD.md) — features, scope, design, evaluation mapping
- 🏗️ [Implementation Plan & Architecture](docs/PLAN.md) — stack, DB design, API contract, phases

## Repository Structure

```
aidece/
├─ docs/            # PRD.md, PLAN.md
├─ backend/         # Go API (chi, sqlc, layered architecture)
├─ frontend/        # React + Vite SPA
├─ .github/         # CI/CD workflows
├─ docker-compose.yml
├─ Makefile
└─ .env.example
```

## Quick Start (Fase 0 — infrastructure)

Prerequisites: Docker + Docker Compose.

```bash
# 1. Create your local env file
cp .env.example .env        # or: make env

# 2. Start Postgres + Redis
make up                     # or: docker compose up -d postgres redis

# 3. Verify
make ps
```

Postgres listens on `:5432`, Redis on `:6379` (configurable via `.env`).

```bash
make down                   # stop containers
make clean                  # stop + remove volumes (destroys data)
```

Full-stack run (`api` + `web` + infra) becomes available once their Dockerfiles land in
**Fase 8**: `make stack-up`.

## Development

Common tasks are exposed via the root `Makefile` (`make help`) and per-project Makefiles
(`backend/Makefile`) / npm scripts (`frontend/`).

## License

For evaluation purposes.
