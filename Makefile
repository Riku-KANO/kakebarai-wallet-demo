.PHONY: help
help: ## Show this help message
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

.PHONY: dev
dev: ## Start development environment with hot reload
	docker-compose -f docker-compose.dev.yml up

.PHONY: dev-build
dev-build: ## Build and start development environment
	docker-compose -f docker-compose.dev.yml up --build

.PHONY: dev-down
dev-down: ## Stop development environment
	docker-compose -f docker-compose.dev.yml down

.PHONY: dev-clean
dev-clean: ## Stop development environment and remove volumes
	docker-compose -f docker-compose.dev.yml down -v

.PHONY: prod
prod: ## Start production environment
	docker-compose up -d

.PHONY: prod-build
prod-build: ## Build and start production environment
	docker-compose up --build -d

.PHONY: prod-down
prod-down: ## Stop production environment
	docker-compose down

.PHONY: prod-clean
prod-clean: ## Stop production environment and remove volumes
	docker-compose down -v

.PHONY: logs
logs: ## View logs for all services
	docker-compose logs -f

.PHONY: logs-backend
logs-backend: ## View backend logs
	docker-compose logs -f backend

.PHONY: logs-frontend
logs-frontend: ## View frontend logs
	docker-compose logs -f frontend

.PHONY: logs-db
logs-db: ## View database logs
	docker-compose logs -f postgres

.PHONY: db-shell
db-shell: ## Connect to database shell
	docker-compose exec postgres psql -U kakebarai -d kakebarai_wallet

.PHONY: backend-shell
backend-shell: ## Connect to backend container shell
	docker-compose exec backend /bin/sh

.PHONY: frontend-shell
frontend-shell: ## Connect to frontend container shell
	docker-compose exec frontend /bin/sh

.PHONY: test-backend
test-backend: ## Run backend tests
	cd backend && go test ./...

.PHONY: test-backend-verbose
test-backend-verbose: ## Run backend tests with verbose output
	cd backend && go test -v ./...

.PHONY: migrate-up
migrate-up: ## Run database migrations
	docker-compose exec postgres psql -U kakebarai -d kakebarai_wallet -f /docker-entrypoint-initdb.d/001_initial_schema.sql
	docker-compose exec postgres psql -U kakebarai -d kakebarai_wallet -f /docker-entrypoint-initdb.d/002_reconciliation_schema.sql

.PHONY: migrate-down
migrate-down: ## Rollback database migrations
	@echo "Manual rollback required - connect to DB and run DROP statements"

.PHONY: build-backend
build-backend: ## Build backend Docker image
	docker build -t kakebarai-backend ./backend

.PHONY: build-frontend
build-frontend: ## Build frontend Docker image
	docker build -t kakebarai-frontend ./frontend

.PHONY: build-all
build-all: build-backend build-frontend ## Build all Docker images

.PHONY: clean
clean: prod-clean dev-clean ## Clean all Docker resources
	docker system prune -f