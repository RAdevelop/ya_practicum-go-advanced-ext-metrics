# Переменные
## Это конечно не стоит хранить в Git.
export POSTGRES_USER := postgres
export POSTGRES_PASSWORD := postgres
export POSTGRES_HOST := postgres
export POSTGRES_PORT := 5432
export POSTGRES_DB := praktikum

export POSTGRES_DB_TEST := praktikum_test

export DB_DSN_TEST=postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@${POSTGRES_HOST}:${POSTGRES_PORT}/${POSTGRES_DB_TEST}?sslmode=disable
DB_DSN=postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@${POSTGRES_HOST}:${POSTGRES_PORT}/${POSTGRES_DB}?sslmode=disable

# Определение команд
DOCKER_COMPOSE := docker-compose
GO_GENERATE := go generate ./internal/...
GO_TEST := go test ./...
BUILD_RESET := go build -o ./cmd/reset/reset ./cmd/reset
STATIC_LINT := go build -o ./cmd/staticlint/staticlint ./cmd/staticlint && ./cmd/staticlint/staticlint ./...


#номер инкремента
iter ?=

# Цвета для вывода
GREEN = \033[0;32m
YELLOW = \033[0;33m
NC = \033[0m # No Color

.PHONY: help
help: ## Показать справку
	@echo "$(GREEN)Доступные команды:$(NC)"
	@grep -E '^[a-zA-Z0-9_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "$(YELLOW)  make %-20s$(NC) %s\n", $$1, $$2}'

######## Tests

.PHONY: test-cover
test-cover: ## Запустить проверку покрытия тестами
	@echo "$(GREEN)=== Running tests ===$(NC)"
	@${STATIC_LINT}
	@${BUILD_RESET}
	@${GO_TEST} -cover
	@echo "$(GREEN)✅ Tests completed$(NC)"

.PHONY: test
test: ## Запустить локальные тесты
	@echo "$(GREEN)=== Running tests ===$(NC)"
	@${GO_GENERATE}
	@${STATIC_LINT}
	@${BUILD_RESET}
	@${GO_TEST}
	@echo "$(GREEN)✅ Tests completed$(NC)"

.PHONY: test-c
test-c: ## Запустить тесты без кэширования
	@echo "$(GREEN)=== Running tests (verbose) ===$(NC)"
	@${GO_GENERATE}
	@${STATIC_LINT}
	@${BUILD_RESET}
	@${GO_TEST} -count=1
	@echo "$(GREEN)✅ Tests completed$(NC)"

.PHONY: test-v
test-v: ## Запустить тесты с подробным выводом
	@echo "$(GREEN)=== Running tests (verbose) ===$(NC)"
	@${GO_GENERATE}
	@${STATIC_LINT}
	@${BUILD_RESET}
	@${GO_TEST} -v
	@echo "$(GREEN)✅ Tests completed$(NC)"

.PHONY: test-vс
test-vc: ## Запустить тесты с подробным выводом без кэширования
	@echo "$(GREEN)=== Running tests (verbose) ===$(NC)"
	@${GO_GENERATE}
	@${STATIC_LINT}
	@${BUILD_RESET}
	@${GO_TEST} -v -count=1
	@echo "$(GREEN)✅ Tests completed$(NC)"

.PHONY: test-vr
test-vr: ## Запустить тесты с подробным выводом без кэширования с проверкой race detection
	@echo "$(GREEN)=== Running tests (race detection) ===$(NC)"
	@${GO_GENERATE}
	@${STATIC_LINT}
	@${BUILD_RESET}
	@${GO_TEST} -v -race
	@echo "$(GREEN)✅ Tests completed$(NC)"

.PHONY: test-iter
test-iter: ## Запустить тесты практикума (make test-iter iter=номер_задания)
	@echo "$(GREEN)=== Running tests (practicum) ===$(NC)"
	@${GO_GENERATE}
	@${STATIC_LINT}
	@${BUILD_RESET}
	@go build -ldflags "\
        	-X main.buildVersion=v1.0.0 \
        	-X main.buildDate=$(date -u +%Y-%m-%dT%H:%M:%SZ) \
        	-X main.buildCommit=$(git rev-parse --short HEAD)" \
        	-o ./cmd/server/server ./cmd/server \
	&& go build -ldflags "\
          	-X main.buildVersion=v1.0.0 \
          	-X main.buildDate=$(date -u +%Y-%m-%dT%H:%M:%SZ) \
          	-X main.buildCommit=$(git rev-parse --short HEAD)" \
          	-o ./cmd/agent/agent ./cmd/agent \
	&& SERVER_PORT=8080 \
	&& ADDRESS="localhost:$${SERVER_PORT}" \
	&& TEMP_FILE="iter9.json" \
	&& ./metricstest_v2-darwin-amd64 -test.v -test.run=^TestIteration${iter}$$ \
		-agent-binary-path=cmd/agent/agent \
		-binary-path=cmd/server/server \
		-server-port=$${SERVER_PORT} \
		-source-path=. \
		-test.failfast \
		-file-storage-path=$${TEMP_FILE} \
	&& echo $$ADDRESS
	@echo "$(GREEN)✅ Tests completed$(NC)"

.PHONY: test-iter10x
test-iter10x: ## Запустить тесты практикума с 10 по 14 задание, они идут с БД (make test-iter10x iter=номер_задания)
	@echo "$(GREEN)=== Running tests (practicum) ===$(NC)"
	@${GO_GENERATE}
	@${STATIC_LINT}
	@${BUILD_RESET}
	@go build -ldflags "\
			-X main.buildVersion=v1.0.0 \
			-X main.buildDate=$(date -u +%Y-%m-%dT%H:%M:%SZ) \
			-X main.buildCommit=$(git rev-parse --short HEAD)" \
			-o ./cmd/server/server ./cmd/server \
	&& go build -ldflags "\
			-X main.buildVersion=v1.0.0 \
			-X main.buildDate=$(date -u +%Y-%m-%dT%H:%M:%SZ) \
			-X main.buildCommit=$(git rev-parse --short HEAD)" \
			-o ./cmd/agent/agent ./cmd/agent \
	&& SERVER_PORT=8080 \
	&& ADDRESS="localhost:$${SERVER_PORT}" \
	&& TEMP_FILE="iter9.json" \
	&& ./metricstest_v2-darwin-amd64 -test.v -test.run=^TestIteration${iter}$$ \
		-agent-binary-path=cmd/agent/agent \
		-binary-path=cmd/server/server \
		-database-dsn=${DB_DSN} \
		-key="$$TEMP_FILE" \
		-server-port=$${SERVER_PORT} \
		-source-path=. \
		-test.failfast \
		-file-storage-path=$${TEMP_FILE} \
	&& echo $$ADDRESS && rm -f $$TEMP_FILE
	@echo "$(GREEN)✅ Tests completed$(NC)"

.PHONY: unset-env
unset-env: ## Удалить ENV переменные
	@echo "$(GREEN)=== Cleaning environment ===$(NC)"
	@for var in POSTGRES_USER POSTGRES_PASSWORD POSTGRES_DB DB_DSN_TEST; do \
		unset $$var; \
	done
	@echo "$(GREEN)✅ Environment cleaned$(NC)"


######## Docker

.PHONY: down
down: ## Остановить кластер
	@echo "$(YELLOW)=== Stopping cluster ===$(NC)"
	@$(DOCKER_COMPOSE) down
	@echo "$(GREEN)✅ Cluster stopped$(NC)"

.PHONY: clean
clean: ## Остановить кластер и удалить данные (volumes)
	@echo "$(YELLOW)=== Cleaning cluster data ===$(NC)"
	@$(DOCKER_COMPOSE) down -v
	@echo "$(GREEN)✅ Cluster data cleaned$(NC)"

.PHONY: up
up: ## Запустить кластер
	@echo "$(GREEN)=== Starting cluster ===$(NC)"
	@$(DOCKER_COMPOSE) up -d
	@echo "$(GREEN)✅ Cluster started$(NC)"
	@make status

.PHONY: status
status: ## Проверить статус контейнеров
	@echo "$(GREEN)=== Cluster status ===$(NC)"
	@$(DOCKER_COMPOSE) ps

.PHONY: build
build:  ## Собрать кластер
	@make down
	@make clean
	@make up
	@make status
	@sleep 5
	@make migrate-up
	@make migrate-upt
	@make unset-env

.PHONY: rebuild
rebuild:  ## пересобрать кластер
	@make down
	@make clean
	@$(DOCKER_COMPOSE) up -d --no-deps --build
	@make status
	@sleep 5
	@make migrate-up
	@make migrate-upt
	@make unset-env


######## migrate db schema
MIGRATIONS_DIR := ./migrations

.PHONY: migrate-c
migrate-c: ## Создать миграцию (make migrate-c name=[название миграции])
	@migrate create -dir=${MIGRATIONS_DIR} -ext=sql ${name}

.PHONY: migrate-up
migrate-up: ## Применить все миграции
	@migrate -path=$(MIGRATIONS_DIR) -database=$(DB_DSN) up

.PHONY: migrate-down
migrate-down: ## Откатить одну миграцию
	@migrate -path=$(MIGRATIONS_DIR) -database=$(DB_DSN) down 1


.PHONY: migrate-upt
migrate-upt: ## Применить все миграции на тестовой БД
	@migrate -path=$(MIGRATIONS_DIR) -database=$(DB_DSN_TEST) up

.PHONY: migrate-downt
migrate-downt: ## Откатить одну миграцию на тестовой БД
	@migrate -path=$(MIGRATIONS_DIR) -database=$(DB_DSN_TEST) down 1


.PHONY: show-dsn
show-dsn: ## показать DSN
	@echo DATABASE_DSN: ${DB_DSN}
	@echo DATABASE_DSN_TEST: ${DB_DSN_TEST}

.DEFAULT_GOAL := help