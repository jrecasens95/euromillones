SHELL := /bin/sh
.DEFAULT_GOAL := help

BACKEND_DIR := apps/api
FRONTEND_DIR := apps/web

.PHONY: help deps lint build check \
	backend-env backend-deps backend-dev backend-migrate backend-lint backend-format backend-test backend-build backend-check \
	frontend-env frontend-deps frontend-dev frontend-lint frontend-build frontend-check

help: ## Muestra los comandos disponibles
	@awk 'BEGIN {FS = ":.*## "; printf "Uso: make <comando>\n\n"} /^[a-zA-Z_-]+:.*## / {printf "  %-18s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

deps: backend-deps frontend-deps ## Instala todas las dependencias

lint: backend-lint frontend-lint ## Ejecuta todos los análisis estáticos

build: backend-build frontend-build ## Compila backend y frontend

check: backend-check frontend-check ## Ejecuta todas las comprobaciones

backend-env: ## Crea el .env del backend si no existe
	@if [ ! -f "$(BACKEND_DIR)/.env" ]; then cp "$(BACKEND_DIR)/.env.example" "$(BACKEND_DIR)/.env"; echo "Creado $(BACKEND_DIR)/.env"; fi

backend-deps: ## Descarga las dependencias Go
	@cd "$(BACKEND_DIR)" && go mod download

backend-dev: backend-env ## Arranca únicamente la API
	@cd "$(BACKEND_DIR)" && set -a; . ./.env; set +a; go run ./cmd/server

backend-migrate: backend-env ## Migra PostgreSQL, importa el histórico y crea el admin
	@cd "$(BACKEND_DIR)" && set -a; . ./.env; set +a; go run ./cmd/migrate

backend-lint: ## Comprueba formato y ejecuta go vet
	@files="$$(cd "$(BACKEND_DIR)" && gofmt -l $$(find . -type f -name '*.go'))"; if [ -n "$$files" ]; then echo "Archivos Go sin formatear:"; echo "$$files"; exit 1; fi
	@cd "$(BACKEND_DIR)" && go vet ./...

backend-format: ## Formatea el código Go
	@cd "$(BACKEND_DIR)" && gofmt -w $$(find . -type f -name '*.go')

backend-test: ## Ejecuta los tests del backend
	@cd "$(BACKEND_DIR)" && go test ./...

backend-build: ## Compila el backend
	@cd "$(BACKEND_DIR)" && go build ./...

backend-check: backend-lint backend-test backend-build ## Comprueba completamente el backend

frontend-env: ## Crea el .env del frontend si no existe
	@if [ ! -f "$(FRONTEND_DIR)/.env" ]; then cp "$(FRONTEND_DIR)/.env.example" "$(FRONTEND_DIR)/.env"; echo "Creado $(FRONTEND_DIR)/.env"; fi

frontend-deps: ## Instala las dependencias npm
	@npm ci --prefix "$(FRONTEND_DIR)"

frontend-dev: frontend-env ## Arranca únicamente Vite
	@npm run dev --prefix "$(FRONTEND_DIR)"

frontend-lint: ## Comprueba TypeScript
	@cd "$(FRONTEND_DIR)" && ./node_modules/.bin/tsc -b --pretty false

frontend-build: ## Compila el frontend
	@npm run build --prefix "$(FRONTEND_DIR)"

frontend-check: frontend-lint frontend-build ## Comprueba completamente el frontend
