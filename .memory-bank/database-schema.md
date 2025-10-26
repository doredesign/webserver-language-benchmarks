# Database Schema

## Overview

The benchmark uses PostgreSQL 16-alpine with a shared database instance (`benchmark`) accessed by both Rust and Go servers.

## Tables

### Users Table
**Migration**: `001_init.sql`

```sql
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    bio TEXT,
    metadata JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
```

**Seed Data**: 5 users (Alice, Bob, Carol, David, Eve) with emails `@example.com`

### Products Table
**Migration**: `002_orders_products.sql`

**Columns** (18 total):
- `id` - UUID primary key
- `sku` - VARCHAR(50), unique product identifier
- `name` - VARCHAR(255)
- `description` - TEXT
- `category` - VARCHAR(100)
- `price` - DECIMAL(10,2) **Note: Requires `::float8` casting in Rust SQLx queries**
- `cost` - DECIMAL(10,2)
- `stock_quantity` - INTEGER
- `weight_kg` - DECIMAL(8,3)
- `dimensions_cm` - VARCHAR(50) (e.g., "35x25x2")
- `manufacturer` - VARCHAR(255)
- `brand` - VARCHAR(255)
- `barcode` - VARCHAR(100)
- `is_active` - BOOLEAN
- `tax_rate` - DECIMAL(5,4)
- `metadata` - JSONB
- `created_at` - TIMESTAMP WITH TIME ZONE
- `updated_at` - TIMESTAMP WITH TIME ZONE

**Seed Data**: 10 products
- LAPTOP-001 ($1299.99)
- MOUSE-001 ($29.99)
- DESK-001 ($599.99)
- CHAIR-001 ($399.99)
- MONITOR-001 ($449.99)
- KEYBOARD-001 ($129.99)
- HEADSET-001 ($249.99)
- WEBCAM-001 ($89.99)
- LAMP-001 ($49.99)
- CABLE-001 ($19.99)

### Orders Table
**Migration**: `002_orders_products.sql`

**Columns** (20 total):
- `id` - UUID primary key
- `user_id` - UUID, foreign key to users(id) ON DELETE CASCADE
- `order_number` - VARCHAR(50), unique
- `status` - VARCHAR(50) (pending, processing, shipped, delivered)
- `payment_status` - VARCHAR(50) (pending, paid, failed, refunded)
- `payment_method` - VARCHAR(50) (credit_card, paypal, bank_transfer)
- `subtotal` - DECIMAL(12,2)
- `tax_amount` - DECIMAL(12,2)
- `shipping_cost` - DECIMAL(10,2)
- `discount_amount` - DECIMAL(12,2)
- `total_amount` - DECIMAL(12,2)
- `currency` - VARCHAR(3) (default: 'USD')
- `shipping_address` - TEXT
- `billing_address` - TEXT
- `tracking_number` - VARCHAR(100), nullable
- `notes` - TEXT, nullable
- `metadata` - JSONB, nullable
- `ordered_at` - TIMESTAMP WITH TIME ZONE
- `shipped_at` - TIMESTAMP WITH TIME ZONE, nullable
- `delivered_at` - TIMESTAMP WITH TIME ZONE, nullable
- `created_at` - TIMESTAMP WITH TIME ZONE
- `updated_at` - TIMESTAMP WITH TIME ZONE

**Indexes**:
- Primary key on `id`
- Foreign key index on `user_id`
- Unique constraint on `order_number`
- Index on `status`
- Index on `created_at`

### Order Items Table
**Migration**: `002_orders_products.sql`

**Columns**:
- `id` - UUID primary key
- `order_id` - UUID, foreign key to orders(id) ON DELETE CASCADE
- `product_id` - UUID, foreign key to products(id) ON DELETE RESTRICT
- `quantity` - INTEGER NOT NULL
- `unit_price` - DECIMAL(10,2) NOT NULL
- `tax_rate` - DECIMAL(5,4)
- `discount_amount` - DECIMAL(10,2)
- `subtotal` - DECIMAL(12,2)
- `created_at` - TIMESTAMP WITH TIME ZONE

**Indexes**:
- Primary key on `id`
- Foreign key index on `order_id`
- Foreign key index on `product_id`
- Composite index on `(order_id, product_id)`

## Important Implementation Notes

### Type Mapping Issues

**PostgreSQL DECIMAL/NUMERIC → Rust f64**

SQLx 0.7 does not have a `decimal` feature (only `bigdecimal`). To avoid adding the rust_decimal dependency, we use `f64` for all decimal fields in Rust.

**Problem**: SQLx cannot automatically convert PostgreSQL NUMERIC to Rust f64.

**Solution**: Explicitly cast NUMERIC columns to `float8` in SQL queries:

```rust
// ❌ WRONG - Type mismatch error
sqlx::query_as("SELECT * FROM products WHERE sku = $1")

// ✅ CORRECT - Cast NUMERIC columns
sqlx::query_as(
    "SELECT id, sku, name, description, category,
     price::float8 as price, cost::float8 as cost, stock_quantity,
     weight_kg::float8 as weight_kg, dimensions_cm, manufacturer, brand, barcode,
     is_active, tax_rate::float8 as tax_rate, metadata, created_at, updated_at
     FROM products WHERE sku = $1"
)
```

**Required for**:
- All SELECT queries that return DECIMAL columns
- INSERT...RETURNING queries (must cast in RETURNING clause)

**Not required for**:
- INSERT/UPDATE parameter bindings (Rust f64 → PostgreSQL NUMERIC works automatically)

### Go Implementation

GORM handles type conversion automatically:
```go
type Product struct {
    Price float64 `gorm:"type:decimal(10,2)"`
}
```

No special handling needed.

## Connection Pools

Both servers configured with:
- **Max Connections**: 20
- **Idle Connections**: 5
- **Connection Lifetime**: 30 minutes

Total database max_connections should be set to accommodate both servers + benchmark tool:
- Default PostgreSQL: 100 connections
- Rust server: 20
- Go server: 20
- Benchmark: ~10
- Overhead: ~50

## Migration History

1. **001_init.sql** (Initial setup)
   - Created `users` table
   - Added 5 seed users
   - Enabled UUID extension

2. **002_orders_products.sql** (E-commerce tables)
   - Created `products` table (18 columns)
   - Created `orders` table (20 columns)
   - Created `order_items` join table
   - Added 10 seed products
   - Added indexes and foreign keys
