.PHONY: help build run test lint fmt structure tidy migrate-up migrate-down sqlc docker-up docker-down

SHELL := /bin/bash
BINARY := bin/api

help: ## Muestra la ayuda
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

build: ## Compila el binario
	@mkdir -p bin
	go build -o $(BINARY) ./cmd/api

run: ## Levanta la API
	go run ./cmd/api

test: ## Ejecuta los tests
	go test ./... -count=1

test-race: ## Ejecuta los tests con detector de carreras
	go test ./... -race -count=1

lint: structure ## Verifica estructura y corre vet
	@bash scripts/check-structure.sh
	go vet ./...

fmt: ## Formatea el codigo
	go fmt ./...

tidy: ## Ordena go.mod
	go mod tidy

structure: ## Verifica la regla de no-archivos-monoliticos
	@bash scripts/check-structure.sh

migrate-up: ## Aplica las migraciones
	@go run ./cmd/migrate up

migrate-down: ## Revierte la ultima migracion
	@go run ./cmd/migrate down

docker-up: ## Levanta Postgres y Redis de desarrollo
	docker compose -f deploy/docker-compose.dev.yml up -d

docker-down: ## Detiene los servicios de desarrollo
	docker compose -f deploy/docker-compose.dev.yml down
