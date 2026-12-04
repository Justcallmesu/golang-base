.PHONY: dev prod build seed migrate test cover lint run

MIGRATIONS_DIR := ./internal/database/migrations

dev:
	air ./cmd/server/main.go

run: build
	./bin/server

create:
	@test -n "$(name)" || (echo "usage: make create name=add_something db=postgres|mysql" && exit 1)
	@test "$(db)" = postgres -o "$(db)" = mysql || (echo "db must be postgres or mysql, got '$(db)'" && exit 1)
	goose -dir $(MIGRATIONS_DIR)/$(db) create $(name) sql

prod:
	./bin/server

test:
	go test  ./...

cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

build:
	go build -o bin/server ./cmd/server

lint:
	golangci-lint run ./...

seed:
	go run ./cmd/seeder/main.go

migrate:
	go run ./cmd/migrations $(or $(cmd),up) $(args)

	
