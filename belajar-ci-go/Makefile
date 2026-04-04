.PHONY: build run dev docker-up docker-down docker-build migrate-up migrate-down migrate-create sqlc-generate templ-generate test clean

# Local development
build: templ-generate
	go build -o tmp/server ./cmd/server

run: build
	./tmp/server

dev: templ-generate
	go run ./cmd/server

# Docker
docker-up:
	docker compose up --build -d

docker-down:
	docker compose down

docker-clean:
	docker compose down -v

# Database migrations (local)
migrate-up:
	migrate -path db/migrations -database "mysql://$(DB_USER):$(DB_PASSWORD)@tcp($(DB_HOST):$(DB_PORT))/$(DB_NAME)" up

migrate-down:
	migrate -path db/migrations -database "mysql://$(DB_USER):$(DB_PASSWORD)@tcp($(DB_HOST):$(DB_PORT))/$(DB_NAME)" down 1

migrate-create:
	@read -p "Migration name: " name; \
	migrate create -ext sql -dir db/migrations -seq $$name

# Code generation
sqlc-generate:
	cd db && sqlc generate

templ-generate:
	templ generate

# Testing
test:
	go test ./...

# Cleanup
clean:
	rm -rf tmp/
