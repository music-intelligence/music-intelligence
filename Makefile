# Music Intelligence: development tasks.
# Run `make help` for the list.

PG_BIN    ?= $(shell ls -d /opt/homebrew/opt/postgresql@18/bin 2>/dev/null || dirname $$(command -v pg_ctl 2>/dev/null || echo /usr/bin/pg_ctl))
PG_DATA   := .data/postgres
PG_PORT   ?= 54329
export DATABASE_URL ?= postgres://mib@localhost:$(PG_PORT)/mib?sslmode=disable
export MEDIA_DIR    ?= $(CURDIR)/.data/media
# Local secrets for the API (gitignored), e.g. DISCORD_BOT_TOKEN for the chat's Discord bridge.
-include .env
export DISCORD_BOT_TOKEN DISCORD_BRIDGE

.PHONY: help setup db-init db-start db-stop migrate sync api web spec ratings validate check

help: ## Show this help
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  \033[1m%-10s\033[0m %s\n", $$1, $$2}'

setup: db-init db-start migrate ## First-time setup: database, dependencies, declarations
	cd cli && bun install
	cd web && pnpm install
	cd spec && npm install
	$(MAKE) sync

db-init: ## Create the local Postgres cluster in .data/postgres
	@test -d $(PG_DATA) || ( mkdir -p .data && $(PG_BIN)/initdb -D $(PG_DATA) -U mib --auth=trust -E UTF8 --locale=C >/dev/null && echo "initialised $(PG_DATA)" )

db-start: ## Start the local Postgres on port 54329
	@$(PG_BIN)/pg_ctl -D $(PG_DATA) status >/dev/null 2>&1 || LC_ALL=C $(PG_BIN)/pg_ctl -D $(PG_DATA) -l .data/postgres.log -o "-p $(PG_PORT) -k $(CURDIR)/.data -h localhost" -w start
	@$(PG_BIN)/psql -h localhost -p $(PG_PORT) -U mib -d postgres -tAc "SELECT 1 FROM pg_database WHERE datname='mib'" | grep -q 1 || $(PG_BIN)/createdb -h localhost -p $(PG_PORT) -U mib mib

db-stop: ## Stop the local Postgres
	$(PG_BIN)/pg_ctl -D $(PG_DATA) stop

migrate: ## Apply db/migrations
	cd api && go run ./cmd/migrate -dir ../db/migrations

validate: ## Validate benchmark/*.yaml against packages/schemas and the catalog
	./mib validate

sync: ## Load benchmark/*.yaml into the database
	./mib sync

api: ## Run the Go API on :8787
	cd api && go run ./cmd/api

web: ## Run the SvelteKit web app on :5173
	cd web && pnpm dev

spec: ## Run the specification site on :4321
	cd spec && npx astro dev --port 4321

ratings: ## Recompute all leaderboards now (the API also does it after votes)
	cd api && go run ./cmd/ratings

check: ## Lint and test everything
	cd api && go vet ./... && go test ./...
	./mib validate
	cd cli && bun test && bunx tsc --noEmit
	cd web && pnpm check
