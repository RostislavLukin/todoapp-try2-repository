include .env
export

export PROJECT_ROOT=${shell pwd}

env-up:
	@docker compose up -d todoapp-postgres

env-down:
	@docker compose down todoapp-postgres

migrate-create:
	@if [ -z "$(seq)" ]; then \
		echo "Required parameter 'seq' is missing. Example: make migrate-create seq=init"; \
		exit 1; \
	fi;
	docker compose run --rm postgres-migrations \
		create \
		-ext sql \
		-dir /migrations \
		-seq "$(seq)"

migrate-action:
	@if [ -z "$(action)" ]; then \
		echo "Required parameter 'action' is missing. Example: make migrate-action action=up"; \
		exit 1; \
	fi;
	@docker compose run --rm postgres-migrations \
		-path /migrations \
		-database postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@todoapp-postgres:5432/${POSTGRES_DB}?sslmode=disable \
		"$(action)"


migrate-up:
	@make migrate-action action=up 

migrate-down:
	@make migrate-action action=down

port-forward:
	@docker compose up -d port-forwarder

port-close:
	@docker compose down port-forwarder

env-cleanup:
	@read -p "Danger of data loss. Do you really want to clean environment files? [y/N]" ans; \
	if [ "$$ans" = "y" ]; then \
		docker compose down port-forwarder todoapp-postgres && \
		rm -rf ${PROJECT_ROOT}/out/pgdata && \
		echo "Environment files deleted."; \
	else \
		echo "Evnironment files cleanup canceled."; \
	fi

logs-cleanup:
	@read -p "Danger of logs loss. Do you really want to clean logs? [y/N]" ans; \
	if [ "$$ans" = "y" ]; then
		rm -rf ${PROJECT_ROOT}/out/logs && \
		echo "Log files deleted."
	else \
		echo "Logs cleanup canceled."; \
	fi

todoapp-run:
	@export POSTGRES_HOST=localhost && \
	export LOGGER_FOLDER=${PROJECT_ROOT}/out/logs && \
	go run ${PROJECT_ROOT}/cmd/todoapp/main.go
	

