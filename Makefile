.PHONY: up down run test logs clean

# === Docker Compose Commands ===

# Start all services (MySQL + Redis)
up:
	docker compose up -d
	@echo "✅ Services started: MySQL, Redis, App"

# Stop all services
down:
	docker compose down
	@echo "✅ All services stopped"

# View app logs
logs:
	docker compose logs -f app

# === Local Development ===

# Run app locally (requires MySQL & Redis running)
run:
	go run main.go

# Run unit tests
test:
	go test ./... -v -count=1

# === Utilities ===

# Clean up (stop services + remove volumes)
clean:
	docker compose down -v
	rm -rf bin/
	@echo "✅ Cleanup complete"

# Tidy go modules
tidy:
	go mod tidy

