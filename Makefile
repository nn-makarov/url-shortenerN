.PHONY: help secret setup up down logs ps clean test test-cover lint run-api run-web build

help: ## Показать список команд
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}'

secret: ## Сгенерировать значение для JWT_SECRET
	@openssl rand -base64 48

setup: ## Создать .env со свежим секретом
	@test -f .env && echo ".env уже существует — не трогаю" || ( \
		sed "s|^JWT_SECRET=.*|JWT_SECRET=$$(openssl rand -base64 48 | tr -d '\n')|" .env.example > .env && \
		echo "Создан .env со сгенерированным JWT_SECRET" )

up: setup ## Поднять всё в Docker
	docker compose up -d --build
	@echo ""
	@echo "  Интерфейс: http://localhost:$${FRONTEND_PORT:-3000}"
	@echo "  API:       http://localhost:$${API_PORT:-8080}/health"

down: ## Остановить контейнеры
	docker compose down

clean: ## Остановить и удалить данные БД
	docker compose down -v

logs: ## Смотреть логи
	docker compose logs -f

ps: ## Статус контейнеров
	docker compose ps

test: ## Прогнать тесты бэкенда
	cd backend && go test ./... -v

test-cover: ## Тесты с отчётом о покрытии
	cd backend && go test ./... -coverprofile=coverage.out && go tool cover -func=coverage.out

lint: ## go vet + проверка форматирования
	cd backend && go vet ./...
	@cd backend && files="$$(gofmt -l .)"; \
		if [ -n "$$files" ]; then \
			echo "Не отформатировано:"; echo "$$files"; \
			echo "Почините: cd backend && gofmt -w ."; \
			exit 1; \
		fi

build: ## Собрать бинарник бэкенда
	cd backend && go build -o bin/api ./cmd/api

run-api: ## Запустить бэкенд локально
	cd backend && go run ./cmd/api

run-web: ## Запустить фронтенд локально
	cd frontend && npm run dev
