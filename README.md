# Rust vs Go vs Rails vs Node Web Server Benchmark

A comprehensive benchmark comparing Rust (Axum + SQLx), Go (Echo + GORM), Ruby on Rails (Puma + ActiveRecord), and Node.js (Express + Sequelize) web servers with identical API endpoints and workloads.

## Quick Start

**Get running in one command:**

```bash
./run-benchmark.sh
```

**Or use Make commands:**

```bash
make up          # Start all services
make benchmark   # Run benchmarks
make down        # Stop services
```

**Manual approach:**

```bash
docker-compose up -d --build
cd benchmark && go build -o bench
./bench -n 1000 -c 100
```

For more options, see the [Running the Benchmark](#running-the-benchmark) section below.

## Architecture

### Rust Server (Port 8080)

- **Rust Version**: 1.90.0 (latest stable, Oct 2025)
- **Framework**: Axum 0.7 (async, built on Tokio)
- **ORM**: SQLx 0.7 (compile-time checked queries)
- **Database Driver**: PostgreSQL with tokio-rustls
- **Features**: Type-safe, zero-cost abstractions, compile-time SQL validation

### Go Server (Port 8081)

- **Go Version**: 1.25.3 (latest stable, Oct 2025)
- **Framework**: Echo v4.11
- **ORM**: GORM v1.25
- **Database Driver**: pgx v5 (via GORM)
- **Features**: Simple, idiomatic Go patterns, runtime flexibility

### Rails Server (Port 8082)

- **Ruby Version**: 3.3.0 (latest stable)
- **Rails Version**: 8.1.0 (latest stable, Oct 2025)
- **ORM**: ActiveRecord (built-in)
- **Web Server**: Puma (Rails default)
- **Database Driver**: pg gem for PostgreSQL
- **Features**: Convention over configuration, mature ORM, full-stack framework

### Node.js Server (Port 8083)

- **Node.js Version**: 22.x LTS (Jod - Active LTS until April 2027)
- **Framework**: Express 5.1.0 (latest stable)
- **ORM**: Sequelize 6.37.7
- **Database Driver**: pg npm package
- **Features**: Event-driven, non-blocking I/O, JavaScript ecosystem

### Database

- **PostgreSQL**: 16-alpine (latest stable)
- **Shared Instance**: All four servers use the same database
- **Schema**:
  - **Users**: UUID primary keys, JSONB metadata (5 seed users)
  - **Products**: 18 columns including SKU, pricing, inventory, dimensions (10 seed products)
  - **Orders**: 20 columns with payment info, shipping, billing, totals
  - **OrderItems**: Many-to-many join table linking orders to products
- **Connection Pool**: 20 max connections per server
- **Migrations**: `001_init.sql` (users), `002_orders_products.sql` (e-commerce tables)

## Project Structure

```
.
├── rust-server/          # Rust web server
│   ├── src/
│   │   └── main.rs      # Main application
│   ├── Cargo.toml       # Dependencies
│   └── Dockerfile       # Multi-stage build
├── go-server/           # Go web server
│   ├── main.go          # Main application
│   ├── go.mod           # Dependencies
│   └── Dockerfile       # Multi-stage build
├── rails-server/        # Rails web server
│   ├── app/
│   │   ├── models/      # ActiveRecord models
│   │   └── controllers/ # API controllers
│   ├── config/          # Rails configuration
│   ├── Gemfile          # Dependencies
│   └── Dockerfile       # Multi-stage build
├── node-server/         # Node.js/Express web server
│   ├── models/          # Sequelize models
│   ├── controllers/     # Request handlers
│   ├── routes/          # Route definitions
│   ├── package.json     # Dependencies
│   └── Dockerfile       # Multi-stage build
├── benchmark/           # Benchmark tool
│   ├── main.go          # CLI tool
│   ├── fixtures.go      # Test data generation
│   └── go.mod
├── migrations/          # Database migrations
│   ├── 001_init.sql    # Users table + seed data
│   └── 002_orders_products.sql  # Products, Orders, OrderItems + seed data
└── docker-compose.yml   # Orchestration
```

## API Endpoints

All four servers implement identical endpoints:

### CRUD Operations

**Users**:
- `POST /users` - Create user
- `GET /users` - List users (with pagination: `?page=1&limit=10`)
- `GET /users/:id` - Get user by ID
- `PUT /users/:id` - Update user
- `DELETE /users/:id` - Delete user

**Orders** (E-commerce):
- `POST /orders` - Create order with products (realistic transactional endpoint)
  - Validates user and product lookups
  - Calculates tax, shipping, totals
  - Creates order and order items in database transaction
  - Tests: foreign keys, joins, complex inserts, ACID compliance

### Benchmark Endpoints

- `POST /bench/cpu` - CPU-intensive workload (bcrypt hashing, prime calculation)
- `POST /bench/memory` - Memory-intensive workload (sorting large arrays, JSON processing)
- `POST /bench/io` - I/O-bound workload (multiple database queries)
- `POST /bench/mixed` - Combined workload (CPU + Memory + I/O, sequential)
- `POST /bench/mixed-parallel` - Combined workload (CPU + Memory + I/O, parallel execution)

### Health Check

- `GET /health` - Server health status

## Quick Start

### Prerequisites

- Docker & Docker Compose
- (Optional) Rust toolchain for local development
- (Optional) Go 1.21+ for local development

### Running with Docker Compose

1. **Start all services**:

```bash
docker-compose up --build
```

This will start:

- PostgreSQL on port 5432
- Rust server on port 8080
- Go server on port 8081

2. **Verify servers are running**:

```bash
# Check Rust server
curl http://localhost:8080/health

# Check Go server
curl http://localhost:8081/health
```

### Running the Benchmark

The benchmark tool is a Go CLI application that sends concurrent requests to both servers and compares performance. It uses goroutines to simulate multiple clients making requests simultaneously, testing how well each server handles concurrent load.

**Note**: The CRUD benchmark automatically cleans the database before each run to avoid duplicate order numbers and ensure consistent test conditions.

**Option 1: Run via Docker (no Go installation required)**:

```bash
# Run default benchmark (1000 requests, 100 concurrent)
make benchmark
# or
docker-compose run --rm benchmark

# Run quick test
make benchmark-quick

# Run specific workloads
make benchmark-cpu
make benchmark-memory
make benchmark-io
make benchmark-crud
make benchmark-mixed

# Run heavy load test
make benchmark-heavy  # 10,000 requests, 1000 concurrent

# Custom parameters via Docker
# IMPORTANT: When overriding the command, you MUST include server URLs
docker-compose run --rm benchmark ./bench -n 5000 -c 500 -e all \
  -rust http://rust-server:8080 -go http://go-server:8081

# Or use the Makefile helper for easier custom benchmarks
make benchmark-custom ARGS="-n 5000 -c 500 -e all"
```

**⚠️ Important**: When using Docker and overriding the benchmark command, you **must** include the server URLs:

```bash
# ❌ WRONG - will fail (uses localhost URLs)
docker-compose run --rm benchmark ./bench -n 5000 -c 500 -e all

# ✅ CORRECT - includes Docker service names
docker-compose run --rm benchmark ./bench -n 5000 -c 500 -e all \
  -rust http://rust-server:8080 -go http://go-server:8081

# ✅ EASIEST - use Makefile helper
make benchmark-custom ARGS="-n 5000 -c 500 -e all"
```

**Why?** The Dockerfile sets default URLs (`http://rust-server:8080`), but when you override the command with `./bench -n ...`, those defaults are lost. You must re-specify the URLs using the Docker service names, not `localhost`.

**Option 2: Run locally (requires Go)**:

```bash
cd benchmark
go mod download
go build -o bench

# Run all benchmarks with default settings
# (1000 req/100 conc for crud/memory/io, 100 req/10 conc for cpu/mixed/mixed-parallel)
./bench

# Custom settings
./bench -n 5000 -c 500

# Test specific endpoint (uses endpoint-specific defaults)
./bench -e cpu
./bench -e memory
./bench -e io
./bench -e crud
./bench -e mixed
```

**Benchmark Options**:

- `-n`: Total number of requests to send to each server (default: 1000 for crud/memory/io, 100 for cpu/mixed/mixed-parallel)
- `-c`: Number of concurrent workers sending requests simultaneously (default: 100 for crud/memory/io, 10 for cpu/mixed/mixed-parallel)
  - Controls how many goroutines in the benchmark tool make requests at the same time
  - Does NOT control server worker threads - servers use their own async runtimes
  - Higher values = more simultaneous load on the servers
  - **Note**: CPU and mixed workloads automatically use lower defaults (100 requests, 10 concurrent) to prevent timeouts
- `-e`: Endpoint to test: `crud`, `cpu`, `memory`, `io`, `mixed`, `mixed-parallel`, or `all` (default: all)
- `-rust`: Rust server URL (default: http://localhost:8080)
- `-go`: Go server URL (default: http://localhost:8081)

**Workload Intensity Options**:

- `-cpu-iterations`: CPU benchmark iterations (default: 2)
- `-memory-size`: Memory benchmark array size (default: 100000)
- `-io-queries`: I/O benchmark query count (default: 10)
- `-parallelism`: Mixed-parallel benchmark parallelism level (default: 4)

**Examples**:

```bash
# CPU benchmark with default settings (100 requests, 10 concurrent, 2 iterations)
./bench -e cpu

# CPU benchmark with custom iterations
./bench -e cpu -cpu-iterations 5

# Heavy memory workload with low concurrency
./bench -n 100 -c 10 -e memory -memory-size 500000

# Custom I/O benchmark
./bench -n 500 -c 50 -e io -io-queries 5

# Mixed benchmark with custom parallelism (uses 100 req/10 conc by default)
./bench -e mixed-parallel -parallelism 8

# Full custom benchmark
make benchmark-custom ARGS="-n 1000 -c 100 -e all -cpu-iterations 5 -memory-size 50000 -io-queries 5"
```

## Benchmark Workloads

### Configuring Workload Intensity

All benchmark endpoints accept parameters to control the workload intensity. This is useful for:
- **Avoiding timeouts** under high concurrency (reduce iterations/size/queries)
- **Testing specific scenarios** (light load vs heavy load)
- **Matching your hardware** (fewer iterations on slower machines)

**Note**: CPU and mixed workloads automatically use **100 requests with 10 concurrent** workers by default (instead of 1000/100) to prevent timeouts with the default CPU iteration count.

**Recommendation**: When using high concurrency (50+ concurrent requests), use lighter workloads to avoid request timeouts:

```bash
# ✅ GOOD: Default settings for CPU benchmark (100 req, 10 conc, 2 iterations)
./bench -e cpu

# ✅ GOOD: High concurrency + light workload
./bench -e cpu -n 1000 -c 100 -cpu-iterations 1

# ❌ BAD: High concurrency + heavy workload (will timeout)
./bench -e cpu -n 1000 -c 100 -cpu-iterations 20
```

### CPU-Intensive (`/bench/cpu`)

- Bcrypt password hashing (configurable iterations)
- Prime number calculation up to 10,000
- Tests raw CPU performance and algorithmic efficiency

**Request**: `{"iterations": 2}` (default: 2)

**Parameters**:
- `iterations`: Number of bcrypt hash + prime calculation cycles (default: 2)
  - Light load: `{"iterations": 1}` (~200ms per request)
  - Medium load: `{"iterations": 5}` (~900ms per request)
  - Heavy load: `{"iterations": 10}` (~1700ms per request)
  - Extreme load: `{"iterations": 20}` (~3400ms per request)

**Example**:
```bash
# Light CPU load
curl -X POST http://localhost:8080/bench/cpu \
  -H "Content-Type: application/json" \
  -d '{"iterations": 1}'
```

### Memory-Intensive (`/bench/memory`)

- Sorting large integer arrays (configurable size)
- JSON serialization/deserialization of 1000 complex objects
- Tests memory allocation and GC performance

**Request**: `{"size": 100000}` (default: 100000)

**Parameters**:
- `size`: Number of integers to sort (default: 100000)
  - Light load: `{"size": 10000}` (~20ms per request)
  - Medium load: `{"size": 50000}` (~80ms per request)
  - Heavy load: `{"size": 100000}` (~180ms per request)
  - Extreme load: `{"size": 500000}` (~1200ms per request)

**Example**:
```bash
# Light memory load
curl -X POST http://localhost:8080/bench/memory \
  -H "Content-Type: application/json" \
  -d '{"size": 10000}'
```

### I/O-Bound (`/bench/io`)

- Multiple database COUNT queries
- Fetching records from PostgreSQL
- Tests database driver efficiency and connection pooling

**Request**: `{"queries": 10}` (default: 10)

**Parameters**:
- `queries`: Number of database query cycles (default: 10)
  - Light load: `{"queries": 1}` (~10ms per request)
  - Medium load: `{"queries": 5}` (~50ms per request)
  - Heavy load: `{"queries": 10}` (~100ms per request)
  - Extreme load: `{"queries": 50}` (~500ms per request)

**Example**:
```bash
# Light I/O load
curl -X POST http://localhost:8080/bench/io \
  -H "Content-Type: application/json" \
  -d '{"queries": 1}'
```

### Mixed Workload (`/bench/mixed`)

- Combines all three workload types sequentially
- Balanced workload: each type contributes ~400ms
- **CPU**: 2 bcrypt hashes (~400ms)
- **Memory**: Sort 200K integers (~400ms)
- **I/O**: 40 database queries (~400ms)
- Executes tasks one after another
- Total expected time: ~1200ms

**Request**: `{}`

### Mixed Parallel Workload (`/bench/mixed-parallel`)

- Combines all three workload types with intelligent parallelism
- Same total work as `mixed` but parallelized for better performance
- Tests concurrent execution capabilities
- **CPU (bcrypt)**: 2 hashes split across `parallelism` workers running in parallel
  - Example: parallelism=2 → each worker does 1 hash simultaneously (~200ms vs ~400ms sequential)
- **Memory (sorting)**: Sort 200K integers, single task (doesn't benefit from parallelism) (~400ms)
- **I/O (database)**: 40 queries split across `parallelism` workers making parallel requests
  - Example: parallelism=4 → each worker does 10 queries (~100ms vs ~400ms sequential)
- **Rust**: Uses `spawn_blocking` for CPU work on thread pool, async tasks for I/O
- **Go**: Uses goroutines for all parallel work
- Configurable parallelism level (default: 4)
- **Expected**: Faster than sequential `mixed` endpoint (~400-800ms vs ~1200ms depending on parallelism)

**Request**: `{"parallelism": 4}`

**Example**:

```bash
# Test with default parallelism (4)
curl -X POST http://localhost:8080/bench/mixed-parallel \
  -H "Content-Type: application/json" \
  -d '{}'

# Test with custom parallelism
curl -X POST http://localhost:8080/bench/mixed-parallel \
  -H "Content-Type: application/json" \
  -d '{"parallelism": 8}'
```

### CRUD Operations (`POST /orders`)

The CRUD benchmark tests realistic e-commerce order creation with complex database interactions:

**Order Complexity**:
- **Orders**: 20 columns (order_number, status, payment_status, payment_method, subtotal, tax_amount, shipping_cost, discount_amount, total_amount, currency, addresses, timestamps, etc.)
- **Products**: 18 columns (SKU, name, price, cost, stock, weight, dimensions, manufacturer, brand, barcode, tax_rate, metadata, etc.)
- **Order Items**: Join table with quantity, unit_price, tax_rate, discount, subtotal
- **Business Logic**: Tax calculation (8.5%), shipping costs ($9.95), automatic total calculations

**Database Operations**:
- User lookup by email (foreign key validation)
- Product lookups by SKU (2-5 products per order)
- Order creation with full ACID transaction
- Multiple order item inserts
- Rollback on any failure

**Deterministic Fixtures**:
- Both Rust and Go servers receive **identical order data** using seeded random number generator
- Request seed ensures reproducible orders: same users, products, quantities, addresses
- Server prefix in order numbers (`ORD-rust-*` vs `ORD-go-*`) prevents database conflicts
- Automatic database cleanup before each benchmark run

**Implementation Details**:
- **Rust**: SQLx with compile-time query validation, manual `::float8` type casting for DECIMAL columns
- **Go**: GORM with runtime query building, automatic type handling
- Both use database transactions with proper error handling and rollback

**Example Request**:
```json
{
  "user_email": "alice@example.com",
  "order_number": "ORD-rust-1-814072",
  "status": "pending",
  "payment_status": "pending",
  "payment_method": "credit_card",
  "shipping_address": "123 Main St, New York, NY 10001",
  "billing_address": "123 Main St, New York, NY 10001",
  "items": [
    {"product_sku": "LAPTOP-001", "quantity": 1, "unit_price": 1299.99},
    {"product_sku": "MOUSE-001", "quantity": 2, "unit_price": 29.99}
  ]
}
```

**Example Response**:
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "user_id": "d13c053c-7d4f-4bd6-8f1b-e95994234c9f",
  "order_number": "ORD-rust-1-814072",
  "subtotal": 1359.97,
  "tax_amount": 115.60,
  "shipping_cost": 9.95,
  "total_amount": 1485.52,
  "status": "pending",
  "created_at": "2025-10-26T01:52:38.280308Z"
}
```

**What This Tests**:
- Foreign key lookups and validation
- Complex multi-table inserts
- Transaction handling and rollback
- Type conversion (DECIMAL ↔ float)
- JSON serialization of complex objects
- Database connection pooling under load
- Real-world e-commerce patterns

## Performance Metrics

The benchmark tool measures:

- **Total Duration**: Time to complete all requests
- **Requests/sec**: Throughput
- **P50 Latency**: Median response time
- **P95 Latency**: 95th percentile
- **P99 Latency**: 99th percentile
- **Average Latency**: Mean response time
- **Error Rate**: Failed requests

## Example Output

```
╔═══════════════════════════════════════════════════════╗
║      Rust vs Go Web Server Benchmark Tool             ║
╚═══════════════════════════════════════════════════════╝

Checking server availability...
✓ Rust server ready
✓ Go server ready

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
Testing: cpu
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
Requests: 100 | Concurrency: 10

🦀 Rust Server: Done
🐹 Go Server: Done

+----------------+--------+--------+--------+
|     Metric     |  Rust  |   Go   | Winner |
+----------------+--------+--------+--------+
| Total Requests |    100 |    100 |   -    |
| Errors         |      0 |      0 |   -    |
| Total Duration |  5.23s |  6.14s |  Rust  |
| Requests/sec   | 191.20 | 162.87 |  Rust  |
| P50 Latency    | 45.32ms| 52.11ms|  Rust  |
| P95 Latency    | 89.45ms| 98.23ms|  Rust  |
| P99 Latency    | 105.2ms| 125.4ms|  Rust  |
| Avg Latency    | 48.76ms| 55.91ms|  Rust  |
+----------------+--------+--------+--------+

Performance Summary: Rust wins 6/6 metrics
Rust is 1.17x faster than Go
```

## Development

### Local Development (Without Docker)

**Rust Server**:

```bash
cd rust-server

# Install dependencies and build
cargo build --release

# Run migrations on local Postgres
psql -h localhost -U postgres -d benchmark -f ../migrations/001_init.sql

# Set environment variables
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/benchmark"
export PORT=8080

# Run server
cargo run --release
```

**Go Server**:

```bash
cd go-server

# Download dependencies
go mod download

# Run migrations on local Postgres (if not already done)
psql -h localhost -U postgres -d benchmark -f ../migrations/001_init.sql

# Set environment variables
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/benchmark?sslmode=disable"
export PORT=8081

# Run server
go run main.go
```

### Manual Testing

**Create a user**:

```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"john@example.com","bio":"Developer"}'
```

**List users**:

```bash
curl http://localhost:8080/users?page=1&limit=10
```

**Test CPU benchmark**:

```bash
curl -X POST http://localhost:8080/bench/cpu \
  -H "Content-Type: application/json" \
  -d '{"iterations":5}'
```

**Test memory benchmark**:

```bash
curl -X POST http://localhost:8080/bench/memory \
  -H "Content-Type: application/json" \
  -d '{"size":50000}'
```

**Test I/O benchmark**:

```bash
curl -X POST http://localhost:8080/bench/io \
  -H "Content-Type: application/json" \
  -d '{"queries":5}'
```

**Create an order**:

```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{
    "user_email": "alice@example.com",
    "order_number": "TEST-001",
    "status": "pending",
    "payment_status": "pending",
    "payment_method": "credit_card",
    "shipping_address": "123 Main St, New York, NY 10001",
    "billing_address": "123 Main St, New York, NY 10001",
    "items": [
      {"product_sku": "LAPTOP-001", "quantity": 1, "unit_price": 1299.99},
      {"product_sku": "MOUSE-001", "quantity": 2, "unit_price": 29.99}
    ]
  }'
```

## Resource Limits

All four servers have identical Docker resource limits for fair comparison:

- **CPU Limit**: 2 cores
- **Memory Limit**: 1GB
- **CPU Reservation**: 1 core
- **Memory Reservation**: 512MB

## Database Configuration

All four servers use:

- **Max Connections**: 20
- **Connection Pool**: Configured for optimal performance
- **Same Postgres Instance**: Ensures database is not the bottleneck

## Key Differences

### Rust (Axum + SQLx)

- **Compile-time safety**: SQL queries checked at compile time
- **Zero-cost abstractions**: Minimal runtime overhead
- **Async runtime**: Tokio for efficient concurrency
- **Memory safety**: No garbage collector

### Go (Echo + GORM)

- **Runtime flexibility**: Dynamic query building
- **Garbage collection**: Automatic memory management
- **Goroutines**: Lightweight concurrency
- **Simpler syntax**: Faster development

### Rails (Puma + ActiveRecord)

- **Convention over configuration**: Rapid development with sensible defaults
- **Mature ORM**: ActiveRecord with decades of optimization
- **Ruby ecosystem**: Rich set of gems and tools
- **Full-stack framework**: Built-in solutions for common web tasks

### Node.js (Express + Sequelize)

- **Event-driven**: Non-blocking I/O for high concurrency
- **JavaScript everywhere**: Same language for frontend and backend
- **NPM ecosystem**: Largest package registry
- **Promise-based ORM**: Modern async/await patterns with Sequelize

## Troubleshooting

**Servers not starting**:

```bash
# Check logs
docker-compose logs rust-server
docker-compose logs go-server
docker-compose logs rails-server
docker-compose logs node-server

# Restart services
docker-compose restart
```

**Database connection errors**:

```bash
# Check Postgres is running
docker-compose ps postgres

# Verify database exists
docker-compose exec postgres psql -U postgres -l
```

**Port conflicts**:

```bash
# Check what's using the ports
lsof -i :8080
lsof -i :8081
lsof -i :8082
lsof -i :8083
lsof -i :5432

# Stop conflicting services or change ports in docker-compose.yml
```

## Cleanup & Rebuild

### Quick Commands (Makefile)

```bash
make clean      # Remove all containers, volumes, and images
make restart    # Restart all services
make rebuild    # Rebuild and restart all services
make db-reset   # Reset database only (keeps containers)
```

### Manual Commands

```bash
# Stop all services
docker-compose down

# Stop and remove volumes (clears database)
docker-compose down -v

# Stop, remove volumes, and remove all images
docker-compose down -v --rmi all

# Rebuild specific service
docker-compose build rust-server
docker-compose build go-server
docker-compose build benchmark

# Rebuild all services
docker-compose build

# Full rebuild and restart
docker-compose down
docker-compose build --no-cache
docker-compose up -d
```

## Interpreting Results

- **Lower latency is better**: Faster response times
- **Higher throughput is better**: More requests per second
- **P99 latency**: Shows tail latency (worst case scenarios)
- **CPU-intensive**: Tests algorithmic performance
- **Memory-intensive**: Tests GC and allocation efficiency
- **I/O-bound**: Tests database driver and async I/O
- **Mixed**: Most realistic workload

## Fair Comparison

All four implementations:

- Use similar architectural patterns
- Implement identical business logic
- Share the same database
- Have the same resource constraints
- Use production-ready frameworks
- Follow language best practices

The goal is an apples-to-apples comparison of Rust, Go, Rails, and Node.js for web server workloads.

## License

MIT
