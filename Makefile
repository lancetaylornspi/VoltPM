.PHONY: dev down build test migrate seed proto lint clean help

# Default target
.DEFAULT_GOAL := help

# Colors
CYAN  := \033[0;36m
RESET := \033[0m

## dev: Start the full local dev stack (builds images if needed)
dev:
	@echo "$(CYAN)Starting VoltPM dev stack...$(RESET)"
	docker compose up --build -d
	@echo "$(CYAN)Services started:$(RESET)"
	@echo "  Frontend:     http://localhost:5173"
	@echo "  API Gateway:  http://localhost:8080"
	@echo "  NATS Monitor: http://localhost:8222"
	@echo ""
	@echo "Run 'make logs' to tail logs, 'make down' to stop."

## down: Stop all services
down:
	docker compose down

## down-volumes: Stop all services and remove volumes (DATA LOSS)
down-volumes:
	docker compose down -v

## logs: Tail all service logs
logs:
	docker compose logs -f

## logs-gateway: Tail gateway logs
logs-gateway:
	docker compose logs -f gateway

## build: Build all Docker images
build:
	docker compose build

## migrate: Run DB migrations (requires projects-svc running or DB accessible)
migrate:
	@echo "$(CYAN)Running DB migrations...$(RESET)"
	docker compose exec projects-svc /app/migrate -path /app/migrations -database "$${DATABASE_URL}" up

## migrate-down: Roll back last migration
migrate-down:
	docker compose exec projects-svc /app/migrate -path /app/migrations -database "$${DATABASE_URL}" down 1

## seed: Load sample utility capital project data
seed:
	@echo "$(CYAN)Seeding database...$(RESET)"
	docker compose exec postgres psql -U voltpm -d voltpm -f /docker-entrypoint-initdb.d/99_seed.sql

## proto: Regenerate gRPC stubs from proto files
proto:
	@echo "$(CYAN)Generating protobuf stubs...$(RESET)"
	./scripts/gen-proto.sh

## test: Run all unit + integration tests
test:
	@echo "$(CYAN)Running Go tests...$(RESET)"
	go test ./services/gateway/... -v -count=1
	go test ./services/projects-svc/... -v -count=1
	go test ./services/realtime-svc/... -v -count=1
	@echo "$(CYAN)Running frontend tests...$(RESET)"
	cd web && npm run test

## test-svc: Run tests for a specific service (e.g. make test-svc SVC=projects-svc)
test-svc:
	go test ./services/$(SVC)/... -v -count=1

## lint: Lint all Go code
lint:
	golangci-lint run ./services/...

## clean: Remove build artifacts
clean:
	find . -name "*.pb.go" -delete
	find . -name "*_grpc.pb.go" -delete
	rm -rf web/node_modules web/.svelte-kit

## ps: Show running containers
ps:
	docker compose ps

## help: Show this help
help:
	@echo "VoltPM — Make targets:"
	@grep -E '^## ' Makefile | sed 's/## /  /' | column -t -s ':'
