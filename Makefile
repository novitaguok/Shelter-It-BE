.PHONY: up down reset run test

up:
	docker compose up -d
down:
	docker compose down
reset:
	docker compose down -v && docker compose up -d
run:
	go run ./cmd/api/main.go
test:
	go test -v ./...
