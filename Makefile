# ============================================================
# TaskFlow — root Makefile (orchestrates infra + sub-projects)
# ============================================================
.DEFAULT_GOAL := help

COMPOSE := docker compose

.PHONY: help
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

# ---- Environment ----
.PHONY: env
env: ## Create .env from .env.example if missing
	@test -f .env || (cp .env.example .env && echo "Created .env from .env.example")

# ---- Infrastructure (Postgres + Redis) ----
.PHONY: up
up: env ## Start dev infra (postgres + redis)
	$(COMPOSE) up -d postgres redis

.PHONY: down
down: ## Stop all containers
	$(COMPOSE) down

.PHONY: stack-up
stack-up: env ## Start full stack (api + web + infra)
	$(COMPOSE) --profile app up -d --build

.PHONY: logs
logs: ## Tail container logs
	$(COMPOSE) logs -f

.PHONY: ps
ps: ## List running containers
	$(COMPOSE) ps

.PHONY: clean
clean: ## Stop and remove volumes (DESTROYS data)
	$(COMPOSE) down -v

# ---- Sub-project passthrough (available from later phases) ----
.PHONY: backend
backend: ## Run backend make target: make backend t=run
	$(MAKE) -C backend $(t)

.PHONY: frontend
frontend: ## Run frontend npm script: make frontend t=dev
	cd frontend && npm run $(t)
