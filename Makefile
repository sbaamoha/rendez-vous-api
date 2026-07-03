.PHONY: dev build run test tidy seed db-up db-down swag

dev:
	air

build:
	go build -o ./tmp/main ./cmd/api/

run:
	go run ./cmd/api/

test:
	go test ./...

tidy:
	go mod tidy

seed:
	go run ./cmd/seed/

db-up:
	docker compose up -d db

db-down:
	docker compose down

swag:
	swag init -g cmd/api/main.go -o docs/
