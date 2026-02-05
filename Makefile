.PHONY: run build test migrate-up migrate-down docker-up docker-down tidy

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test -race ./...

migrate-up:
	MIGRATIONS_DIR=migrations go run ./cmd/migrate

migrate-down:
	migrate -path ./migrations -database "$${POSTGRES_DSN}" down 1

docker-up:
	cd deployments/docker && docker compose up -d

docker-down:
	cd deployments/docker && docker compose down

tidy:
	go mod tidy
