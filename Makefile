include .env
export


export PROJECT_ROOT := $(shell pwd)

env-up:
	docker compose up -d todoapp-postgres

env-down:
	docker compose down todoapp-postgres

env-cleanup:
	@read -p "Are you sure you want to remove the database volume? (y/n): " confirm; \
	if [ "$$confirm" = "y" ]; then \
		docker compose down -v todoapp-postgres; \
		rm -rf out/pgdata; \
		echo "Database volume removed."; \
	else \
		echo "Operation canceled."; \
	fi
