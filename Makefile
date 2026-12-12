.PHONY: run build test lint tidy migrate-up migrate-down

-include .env
export

DATABASE_URL ?= postgresql://postgres:postgres@localhost:5432/ledgerflow?sslmode=disable

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test -race -v ./...

lint:
	golangci-lint run ./...

tidy:
	go mod tidy

migrate-up:
	goose -dir migrations postgres "$(DATABASE_URL)" up

migrate-down:
	goose -dir migrations postgres "$(DATABASE_URL)" down
