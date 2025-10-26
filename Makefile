.PHONY: help list build up down logs test benchmark clean

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

list: help ## List all available make commands (alias for help)

build: ## Build all Docker images
	docker-compose build

up: ## Start all services
	docker-compose up -d
	@echo "Waiting for services to be ready..."
	@sleep 5
	@echo "✓ Services started!"
	@echo "  Rust server: http://localhost:8080"
	@echo "  Go server: http://localhost:8081"

down: ## Stop all services
	docker-compose down

logs: ## Show logs from all services
	docker-compose logs -f

logs-rust: ## Show Rust server logs
	docker-compose logs -f rust-server

logs-go: ## Show Go server logs
	docker-compose logs -f go-server

logs-db: ## Show PostgreSQL logs
	docker-compose logs -f postgres

test: ## Run a quick test on both servers
	@echo "Testing Rust server..."
	@curl -s http://localhost:8080/health | grep -q "ok" && echo "✓ Rust server OK" || echo "✗ Rust server failed"
	@echo "Testing Go server..."
	@curl -s http://localhost:8081/health | grep -q "ok" && echo "✓ Go server OK" || echo "✗ Go server failed"

benchmark: ## Run benchmark via Docker (no local Go needed)
	docker-compose run --rm benchmark

benchmark-local: ## Run benchmark tool locally (requires Go)
	@echo "Building benchmark tool..."
	@cd benchmark && go build -o bench
	@echo "Running benchmarks..."
	@cd benchmark && ./bench

benchmark-quick: ## Run quick benchmark via Docker (100 requests)
	docker-compose run --rm benchmark ./bench -n 100 -c 10 -rust http://rust-server:8080 -go http://go-server:8081 -rails http://rails-server:8082 -node http://node-server:8083

benchmark-cpu: ## Run CPU benchmark only via Docker
	docker-compose run --rm benchmark ./bench -e cpu -rust http://rust-server:8080 -go http://go-server:8081 -rails http://rails-server:8082 -node http://node-server:8083

benchmark-memory: ## Run memory benchmark only via Docker
	docker-compose run --rm benchmark ./bench -e memory -rust http://rust-server:8080 -go http://go-server:8081 -rails http://rails-server:8082 -node http://node-server:8083

benchmark-io: ## Run I/O benchmark only via Docker
	docker-compose run --rm benchmark ./bench -e io -rust http://rust-server:8080 -go http://go-server:8081 -rails http://rails-server:8082 -node http://node-server:8083

benchmark-crud: ## Run CRUD benchmark only via Docker
	docker-compose run --rm benchmark ./bench -e crud -rust http://rust-server:8080 -go http://go-server:8081 -rails http://rails-server:8082 -node http://node-server:8083

benchmark-mixed: ## Run mixed workload benchmark via Docker
	docker-compose run --rm benchmark ./bench -e mixed -rust http://rust-server:8080 -go http://go-server:8081 -rails http://rails-server:8082 -node http://node-server:8083

benchmark-heavy: ## Run heavy load test (10000 requests, 1000 concurrent)
	docker-compose run --rm benchmark ./bench -n 10000 -c 1000 -rust http://rust-server:8080 -go http://go-server:8081 -rails http://rails-server:8082 -node http://node-server:8083

benchmark-custom: ## Run custom benchmark (use: make benchmark-custom ARGS="-n 5000 -c 500 -e all")
	docker-compose run --rm benchmark ./bench $(ARGS) -rust http://rust-server:8080 -go http://go-server:8081 -rails http://rails-server:8082 -node http://node-server:8083

db-shell: ## Open PostgreSQL shell
	docker-compose exec postgres psql -U postgres -d benchmark

db-reset: ## Reset database (WARNING: destroys all data)
	docker-compose down -v
	docker-compose up -d postgres
	@sleep 3
	@echo "Database reset complete"

clean: ## Remove all containers, volumes, and images
	docker-compose down -v --rmi all
	@rm -f benchmark/bench
	@echo "Cleanup complete"

restart: down up ## Restart all services

rebuild: down build up ## Rebuild and restart all services
