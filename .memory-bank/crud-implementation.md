# CRUD Implementation Details

## Order Creation Flow

### Overview

The CRUD benchmark creates realistic e-commerce orders with:
- User lookup by email
- Product lookups by SKU (2-5 products per order)
- Tax and shipping calculations
- Transactional order + order items creation

### Fixture Generator (`benchmark/fixtures.go`)

**Purpose**: Generate deterministic but random-looking order data that is **identical** for both Rust and Go servers.

**Key Function**:
```go
func GenerateOrderFixture(seed int64, server string) OrderFixture
```

**Parameters**:
- `seed`: Request number (1, 2, 3, ...) - ensures reproducible randomness
- `server`: "rust" or "go" - used only for unique order numbers

**How It Works**:
1. Creates seeded RNG: `rand.New(rand.NewSource(seed))`
2. Selects random user from 5 seed users
3. Generates 2-5 order items with random products (no duplicates)
4. Selects random addresses, payment methods, statuses
5. **Critical**: Same seed always produces same order except for order_number

**Order Number Format**:
```
ORD-{server}-{seed}-{random6digits}
```
Examples:
- Rust: `ORD-rust-1-814072`
- Go: `ORD-go-1-814072`

### Why Server Prefix is Needed

**Problem**: Both servers run sequentially in benchmark:
1. Rust processes requests 1-100 (creates orders with seeds 1-100)
2. Go processes requests 1-100 (tries to create orders with same seeds 1-100)

Without server prefix:
- Rust creates: `ORD-1-814072`
- Go tries to create: `ORD-1-814072` ❌ **DUPLICATE KEY ERROR**

With server prefix:
- Rust creates: `ORD-rust-1-814072`
- Go creates: `ORD-go-1-814072` ✅ **UNIQUE**

### Database Cleanup Strategy

**Problem**: Running benchmarks multiple times causes duplicate order numbers.

**Solution**: Automatic cleanup in `benchmark/main.go`

```go
func runBenchmarkForEndpoint(config BenchmarkConfig, endpoint string) {
    if endpoint == "crud" {
        cleanDatabase()
    }
    // ... run benchmarks
}

func cleanDatabase() {
    db, _ := sql.Open("postgres", "host=postgres port=5432 ...")
    db.Exec("TRUNCATE TABLE order_items, orders CASCADE")
}
```

**When It Runs**:
- Before each CRUD benchmark (not other benchmarks)
- Automatically via database connection from benchmark container
- Fails gracefully if database unreachable

**Why CASCADE**:
- `order_items` has foreign key to `orders`
- Must truncate in correct order or use CASCADE
- CASCADE deletes child rows automatically

## Rust Implementation (`rust-server/src/main.rs`)

### Models

```rust
#[derive(Debug, Serialize, Deserialize, sqlx::FromRow)]
struct Product {
    id: Uuid,
    sku: String,
    name: String,
    price: f64,  // Not Decimal! PostgreSQL DECIMAL → Rust f64
    // ... 14 more fields
}

#[derive(Debug, Serialize, Deserialize, sqlx::FromRow)]
struct Order {
    id: Uuid,
    user_id: Uuid,
    order_number: String,
    subtotal: f64,
    tax_amount: f64,
    // ... 15 more fields
}
```

### Endpoint Handler

```rust
async fn create_order(
    State(state): State<AppState>,
    Json(payload): Json<CreateOrder>,
) -> Result<Json<Order>, (StatusCode, String)>
```

**Steps**:
1. Begin transaction: `state.db.begin().await`
2. Look up user by email
3. Look up each product by SKU (with `::float8` casting!)
4. Calculate subtotal, tax (8.5%), shipping ($9.95), total
5. Insert order with RETURNING (must cast DECIMAL columns!)
6. Insert each order item
7. Commit transaction
8. Return created order

**Critical Type Casting**:

Product lookup:
```rust
let product: Product = sqlx::query_as(
    "SELECT id, sku, name, description, category,
     price::float8 as price, cost::float8 as cost, stock_quantity,
     weight_kg::float8 as weight_kg, dimensions_cm, manufacturer, brand, barcode,
     is_active, tax_rate::float8 as tax_rate, metadata, created_at, updated_at
     FROM products WHERE sku = $1"
)
```

Order creation:
```rust
let order: Order = sqlx::query_as(
    "INSERT INTO orders (...) VALUES (...)
     RETURNING id, user_id, order_number, status, payment_status, payment_method,
     subtotal::float8 as subtotal, tax_amount::float8 as tax_amount,
     shipping_cost::float8 as shipping_cost, discount_amount::float8 as discount_amount,
     total_amount::float8 as total_amount, currency,
     shipping_address, billing_address, tracking_number, notes, metadata,
     ordered_at, shipped_at, delivered_at, created_at, updated_at"
)
```

**Why Casting Needed**:
- SQLx 0.7 doesn't have `decimal` feature (only `bigdecimal`)
- Rust model uses `f64` for simplicity
- PostgreSQL NUMERIC type incompatible with Rust f64 without casting
- Must cast in SELECT and RETURNING clauses
- Parameter binding (INSERT values) works automatically

### Transaction Handling

```rust
let mut tx = state.db.begin().await.map_err(|e| ...)?;

// ... do work with &mut *tx ...

tx.commit().await?;  // Commit on success
// Auto-rollback on error (Drop trait)
```

## Go Implementation (`go-server/main.go`)

### Models

```go
type Product struct {
    ID          uuid.UUID      `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
    SKU         string         `gorm:"type:varchar(50);uniqueIndex;not null"`
    Name        string         `gorm:"type:varchar(255);not null"`
    Price       float64        `gorm:"type:decimal(10,2);not null"`
    // ... 14 more fields
}

type Order struct {
    ID            uuid.UUID      `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
    UserID        uuid.UUID      `gorm:"type:uuid;not null"`
    OrderNumber   string         `gorm:"type:varchar(50);uniqueIndex;not null"`
    Subtotal      float64        `gorm:"type:decimal(12,2);not null"`
    // ... 15 more fields
}
```

### Endpoint Handler

```go
func createOrder(c echo.Context) error {
    var req CreateOrderRequest
    c.Bind(&req)

    tx := db.Begin()
    defer func() {
        if r := recover(); r != nil {
            tx.Rollback()
        }
    }()

    // Look up user
    var user User
    tx.Where("email = ?", req.UserEmail).First(&user)

    // Look up products, calculate totals
    // Create order
    tx.Create(&order)

    // Create order items
    for _, item := range productItems {
        tx.Create(&orderItem)
    }

    tx.Commit()
    return c.JSON(http.StatusCreated, order)
}
```

**Type Handling**:
- GORM handles DECIMAL ↔ float64 automatically
- No special casting needed
- Just specify `gorm:"type:decimal(10,2)"`

### Transaction Handling

```go
tx := db.Begin()
defer func() {
    if r := recover(); r != nil {
        tx.Rollback()
    }
}()

// ... do work ...

if err := tx.Commit().Error; err != nil {
    return err
}
```

## Benchmark Integration (`benchmark/main.go`)

### Request Flow

```go
func makeRequestWithSeed(config BenchmarkConfig, baseURL, endpoint string, seed int64) {
    // Determine server from URL
    server := "rust" // or "go"

    // Generate fixture
    fixture := GenerateOrderFixture(seed, server)

    // Marshal to JSON
    body, _ := json.Marshal(fixture)

    // POST to /orders
    req, _ := http.NewRequest("POST", baseURL+"/orders", bytes.NewBuffer(body))
    req.Header.Set("Content-Type", "application/json")

    client.Do(req)
}
```

### Seed Distribution

For 100 requests with 10 concurrency:
- 10 workers each handle 10 requests
- Seeds: 1, 2, 3, ..., 100 (atomic counter ensures uniqueness)
- Both Rust and Go use same seeds
- Results in identical order data except order_number prefix

## Common Issues

### Deadlock on Database Cleanup

**Symptom**: `pq: deadlock detected` when truncating tables

**Cause**: Previous benchmark still has open transactions

**Solution**:
1. Kill all running benchmark containers
2. Restart PostgreSQL: `docker-compose restart postgres`
3. Run benchmark again

### Duplicate Key Violations

**Symptom**: `ERROR: duplicate key value violates unique constraint "orders_order_number_key"`

**Cause**: Database not cleaned before benchmark

**Solution**: Automatic cleanup should handle this. If not:
```bash
docker-compose exec postgres psql -U postgres -d benchmark \
  -c "TRUNCATE TABLE order_items, orders CASCADE"
```

### Type Mismatch in Rust

**Symptom**: `mismatched types; Rust type 'f64' (as SQL type 'FLOAT8') is not compatible with SQL type 'NUMERIC'`

**Cause**: Forgot to cast DECIMAL columns in SQL query

**Solution**: Add `::float8` casting to all DECIMAL columns in SELECT/RETURNING clauses
