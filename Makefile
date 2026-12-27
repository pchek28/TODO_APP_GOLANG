include .env
export

export UID := $(shell id -u)
export GID := $(shell id -g)
export PROJECT_ROOT := $(shell pwd)

.PHONY: env-up env-down env-cleanup env-port-forwarder env-port-close migrate-create migrate-up migrate-down migrate-action migrate-force-up todoapp-run

env-up:
	@mkdir -p .out/logs .out/pgdata
	@docker compose up -d todoapp-postgres

env-down:
	@docker compose down --remove-orphans todoapp-postgres port-forwarder

env-cleanup:
	@read -p "Are you sure you want to remove the database volume? (y/n): " confirm; \
	if [ "$$confirm" = "y" ] || [ "$$confirm" = "Y" ]; then \
		docker compose down -v; \
		docker run --rm -v $(PROJECT_ROOT):/app alpine rm -rf /app/.out/pgdata; \
		echo "Database volume removed."; \
	else \
		echo "Operation canceled."; \
	fi

env-port-forwarder:
	@docker compose up -d port-forwarder


env-port-close:
	@docker compose down port-forwarder

migrate-create:
	@if [ -z "$(seq)" ]; then \
		echo "Error: Please provide a migration name using 'make migrate-create seq=<migration_name>'"; \
		exit 1; \
	fi; \
	docker compose run --rm todoapp-postgres-migrate \
		create \
		-ext sql \
		-dir /migrations \
		-seq "$(seq)"

migrate-up:
	@make migrate-action action=up

migrate-down:
	@make migrate-action action=down

migrate-action:
	@if [ -z "$(action)" ]; then \
		echo "Error: Please provide a migration action using 'make migrate-action action=<up|down>'"; \
		exit 1; \
	fi; \
	echo "Waiting for PostgreSQL to be ready..."; \
	until docker compose exec todoapp-postgres pg_isready -U $(POSTGRES_USER) -d $(POSTGRES_DB) > /dev/null 2>&1; do \
		sleep 1; \
	done; \
	echo "PostgreSQL is ready! Running migration..."; \
	docker compose run --rm todoapp-postgres-migrate \
		-path /migrations \
		-database "postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@todoapp-postgres:5432/$(POSTGRES_DB)?sslmode=disable" \
		$(action)

migrate-force-up:
	@docker compose run --rm todoapp-postgres-migrate \
		-path /migrations \
		-database "postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@todoapp-postgres:5432/$(POSTGRES_DB)?sslmode=disable" \
		force 1

logs-cleanup:
	@read -p "Are you sure you want to remove the log files? (y/n): " confirm; \
	if [ "$$confirm" = "y" ] || [ "$$confirm" = "Y" ]; then \
		rm -rf ${PROJECT_ROOT}/.out/logs; \
		echo "Log files removed."; \
	else \
		echo "Operation canceled."; \
	fi

todoapp-run:
	@export LOGGER_FOLDER=${PROJECT_ROOT}/.out/logs; \
	export POSTGRES_HOST=localhost; \
	go mod tidy; \
	go run ${PROJECT_ROOT}/cmd/todoapp/main.go

todoapp-deploy:
	@docker compose up -d --build todoapp

todoapp-undeploy:
	@docker compose down --remove-orphans todoapp

swagger-gen:
	@docker compose run --rm swagger \
		init \
		-g cmd/todoapp/main.go \
		-o docs \
		--parseInternal \
		--parseDependency

ps:
	@docker compose ps

all-run:
	make env-up 
	make migrate-up 
	make env-port-forwarder 
