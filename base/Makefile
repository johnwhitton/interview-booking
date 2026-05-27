COMPOSE ?= docker compose
DB_ADDR ?= localhost:5433
DB_USER ?= booking
DB_PASSWORD ?= booking
DB_NAME ?= booking
API_ADDR ?= :8080

.PHONY: serve db-up db-wait db-reset clean

serve: db-up
	@$(MAKE) db-wait
	DB_ADDR=$(DB_ADDR) DB_USER=$(DB_USER) DB_PASSWORD=$(DB_PASSWORD) DB_NAME=$(DB_NAME) API_ADDR=$(API_ADDR) go run ./cmd/server

db-up:
	$(COMPOSE) up -d postgres

db-wait:
	@echo "Waiting for PostgreSQL..."
	@until $(COMPOSE) exec -T postgres pg_isready -U $(DB_USER) -d $(DB_NAME) >/dev/null 2>&1; do sleep 1; done

db-reset:
	$(COMPOSE) down -v

clean: db-reset
