.PHONY: build run run-cli test test-verbose test-cover vet clean fmt docker-build docker-up docker-down docker-logs docker-restart

APP_NAME     := redis-clone
SERVER_BIN   := bin/redis-server
CLI_BIN      := bin/redis-cli
DOCKER_IMAGE := $(APP_NAME):latest

build:
	@echo "Building server..."
	@go build -o $(SERVER_BIN) ./cmd/server
	@echo "Building CLI..."
	@go build -o $(CLI_BIN) ./cmd/cli
	@echo "Build complete → bin/"

run: build
	@./$(SERVER_BIN)

run-cli: build
	@./$(CLI_BIN)

test:
	@go test -race ./...

test-verbose:
	@go test -race -v ./...

test-cover:
	@go test -race -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated → coverage.html"

vet:
	@go vet ./...

fmt:
	@gofmt -w .

clean:
	@rm -rf bin/
	@rm -f appendonly.aof
	@echo "Cleaned."

docker-build:
	@docker build -t $(DOCKER_IMAGE) .

docker-up:
	@docker compose up -d --build

docker-down:
	@docker compose down

docker-logs:
	@docker compose logs -f redis-server

docker-restart:
	@docker compose down
	@docker compose up -d --build

docker-clean:
	@docker compose down -v --rmi local
