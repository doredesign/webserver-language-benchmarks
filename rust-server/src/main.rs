use axum::{
    extract::{Path, Query, State},
    http::StatusCode,
    response::IntoResponse,
    routing::{delete, get, post, put},
    Json, Router,
};
use serde::{Deserialize, Serialize};
use sqlx::postgres::PgPoolOptions;
use sqlx::{FromRow, PgPool};
use std::sync::Arc;
use tower_http::cors::{Any, CorsLayer};
use tracing_subscriber::{layer::SubscriberExt, util::SubscriberInitExt};
use uuid::Uuid;

// Database models
#[derive(Debug, Serialize, Deserialize, FromRow)]
struct User {
    id: Uuid,
    name: String,
    email: String,
    bio: Option<String>,
    metadata: Option<serde_json::Value>,
    created_at: chrono::DateTime<chrono::Utc>,
    updated_at: chrono::DateTime<chrono::Utc>,
}

#[derive(Debug, Serialize, Deserialize, FromRow)]
struct Product {
    id: Uuid,
    sku: String,
    name: String,
    description: Option<String>,
    category: String,
    price: f64,
    cost: f64,
    stock_quantity: i32,
    weight_kg: Option<f64>,
    dimensions_cm: Option<String>,
    manufacturer: Option<String>,
    brand: Option<String>,
    barcode: Option<String>,
    is_active: bool,
    tax_rate: f64,
    metadata: Option<serde_json::Value>,
    created_at: chrono::DateTime<chrono::Utc>,
    updated_at: chrono::DateTime<chrono::Utc>,
}

#[derive(Debug, Serialize, Deserialize, FromRow)]
struct Order {
    id: Uuid,
    user_id: Uuid,
    order_number: String,
    status: String,
    payment_status: String,
    payment_method: Option<String>,
    subtotal: f64,
    tax_amount: f64,
    shipping_cost: f64,
    discount_amount: f64,
    total_amount: f64,
    currency: String,
    shipping_address: Option<String>,
    billing_address: Option<String>,
    tracking_number: Option<String>,
    notes: Option<String>,
    metadata: Option<serde_json::Value>,
    ordered_at: chrono::DateTime<chrono::Utc>,
    shipped_at: Option<chrono::DateTime<chrono::Utc>>,
    delivered_at: Option<chrono::DateTime<chrono::Utc>>,
    created_at: chrono::DateTime<chrono::Utc>,
    updated_at: chrono::DateTime<chrono::Utc>,
}

#[derive(Debug, Serialize, Deserialize, FromRow)]
struct OrderItem {
    id: Uuid,
    order_id: Uuid,
    product_id: Uuid,
    quantity: i32,
    unit_price: f64,
    tax_rate: f64,
    discount_amount: f64,
    subtotal: f64,
    created_at: chrono::DateTime<chrono::Utc>,
    updated_at: chrono::DateTime<chrono::Utc>,
}

// Request/Response DTOs
#[derive(Debug, Deserialize)]
struct CreateUser {
    name: String,
    email: String,
    bio: Option<String>,
    metadata: Option<serde_json::Value>,
}

#[derive(Debug, Deserialize)]
struct UpdateUser {
    name: Option<String>,
    email: Option<String>,
    bio: Option<String>,
    metadata: Option<serde_json::Value>,
}

#[derive(Debug, Deserialize)]
struct CreateOrderItem {
    product_sku: String,
    quantity: i32,
    unit_price: f64,
}

#[derive(Debug, Deserialize)]
struct CreateOrder {
    user_email: String,
    order_number: String,
    status: String,
    payment_status: String,
    payment_method: String,
    shipping_address: String,
    billing_address: String,
    items: Vec<CreateOrderItem>,
}

#[derive(Debug, Deserialize)]
struct PaginationParams {
    #[serde(default = "default_page")]
    page: i64,
    #[serde(default = "default_limit")]
    limit: i64,
}

fn default_page() -> i64 {
    1
}

fn default_limit() -> i64 {
    10
}

#[derive(Debug, Deserialize)]
struct CpuBenchRequest {
    #[serde(default = "default_iterations")]
    iterations: usize,
}

#[derive(Debug, Deserialize)]
struct MemoryBenchRequest {
    #[serde(default = "default_size")]
    size: usize,
}

#[derive(Debug, Deserialize)]
struct IoBenchRequest {
    #[serde(default = "default_queries")]
    queries: i32,
}

#[derive(Debug, Deserialize)]
struct MixedParallelRequest {
    #[serde(default = "default_parallelism")]
    parallelism: usize,
}

fn default_iterations() -> usize {
    10
}

fn default_size() -> usize {
    100000
}

fn default_queries() -> i32 {
    10
}

fn default_parallelism() -> usize {
    4
}

#[derive(Debug, Serialize)]
struct BenchResult {
    message: String,
    duration_ms: u128,
    #[serde(skip_serializing_if = "Option::is_none")]
    result: Option<serde_json::Value>,
}

// Application state
#[derive(Clone)]
struct AppState {
    db: PgPool,
}

#[tokio::main]
async fn main() {
    // Initialize tracing
    tracing_subscriber::registry()
        .with(
            tracing_subscriber::EnvFilter::try_from_default_env()
                .unwrap_or_else(|_| "rust_server=debug,tower_http=debug".into()),
        )
        .with(tracing_subscriber::fmt::layer())
        .init();

    // Load environment variables
    dotenv::dotenv().ok();

    // Database connection
    let database_url = std::env::var("DATABASE_URL")
        .unwrap_or_else(|_| "postgres://postgres:postgres@localhost:5432/benchmark".to_string());

    let pool = PgPoolOptions::new()
        .max_connections(20)
        .connect(&database_url)
        .await
        .expect("Failed to connect to Postgres");

    let state = AppState { db: pool };

    // CORS layer
    let cors = CorsLayer::new()
        .allow_origin(Any)
        .allow_methods(Any)
        .allow_headers(Any);

    // Build router
    let app = Router::new()
        // CRUD endpoints
        .route("/users", post(create_user))
        .route("/users", get(list_users))
        .route("/users/:id", get(get_user))
        .route("/users/:id", put(update_user))
        .route("/users/:id", delete(delete_user))
        // Order endpoints
        .route("/orders", post(create_order))
        // Benchmark endpoints
        .route("/bench/cpu", post(bench_cpu))
        .route("/bench/memory", post(bench_memory))
        .route("/bench/io", post(bench_io))
        .route("/bench/mixed", post(bench_mixed))
        .route("/bench/mixed-parallel", post(bench_mixed_parallel))
        // Health check
        .route("/health", get(health))
        .layer(cors)
        .with_state(state);

    let port = std::env::var("PORT").unwrap_or_else(|_| "8080".to_string());
    let addr = format!("0.0.0.0:{}", port);
    let listener = tokio::net::TcpListener::bind(&addr)
        .await
        .expect("Failed to bind");

    tracing::info!("Rust server listening on {}", addr);

    axum::serve(listener, app).await.expect("Server failed");
}

// Health check
async fn health() -> impl IntoResponse {
    Json(serde_json::json!({"status": "ok"}))
}

// CRUD Handlers
async fn create_user(
    State(state): State<AppState>,
    Json(payload): Json<CreateUser>,
) -> Result<(StatusCode, Json<User>), (StatusCode, String)> {
    let user = sqlx::query_as::<_, User>(
        r#"
        INSERT INTO users (id, name, email, bio, metadata, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
        RETURNING *
        "#,
    )
    .bind(Uuid::new_v4())
    .bind(&payload.name)
    .bind(&payload.email)
    .bind(&payload.bio)
    .bind(&payload.metadata)
    .fetch_one(&state.db)
    .await
    .map_err(|e| (StatusCode::INTERNAL_SERVER_ERROR, e.to_string()))?;

    Ok((StatusCode::CREATED, Json(user)))
}

async fn get_user(
    State(state): State<AppState>,
    Path(id): Path<Uuid>,
) -> Result<Json<User>, (StatusCode, String)> {
    let user = sqlx::query_as::<_, User>("SELECT * FROM users WHERE id = $1")
        .bind(id)
        .fetch_one(&state.db)
        .await
        .map_err(|e| match e {
            sqlx::Error::RowNotFound => (StatusCode::NOT_FOUND, "User not found".to_string()),
            _ => (StatusCode::INTERNAL_SERVER_ERROR, e.to_string()),
        })?;

    Ok(Json(user))
}

async fn list_users(
    State(state): State<AppState>,
    Query(params): Query<PaginationParams>,
) -> Result<Json<Vec<User>>, (StatusCode, String)> {
    let offset = (params.page - 1) * params.limit;

    let users = sqlx::query_as::<_, User>(
        "SELECT * FROM users ORDER BY created_at DESC LIMIT $1 OFFSET $2",
    )
    .bind(params.limit)
    .bind(offset)
    .fetch_all(&state.db)
    .await
    .map_err(|e| (StatusCode::INTERNAL_SERVER_ERROR, e.to_string()))?;

    Ok(Json(users))
}

async fn update_user(
    State(state): State<AppState>,
    Path(id): Path<Uuid>,
    Json(payload): Json<UpdateUser>,
) -> Result<Json<User>, (StatusCode, String)> {
    // First check if user exists
    let existing = sqlx::query_as::<_, User>("SELECT * FROM users WHERE id = $1")
        .bind(id)
        .fetch_one(&state.db)
        .await
        .map_err(|e| match e {
            sqlx::Error::RowNotFound => (StatusCode::NOT_FOUND, "User not found".to_string()),
            _ => (StatusCode::INTERNAL_SERVER_ERROR, e.to_string()),
        })?;

    let user = sqlx::query_as::<_, User>(
        r#"
        UPDATE users
        SET name = COALESCE($1, name),
            email = COALESCE($2, email),
            bio = COALESCE($3, bio),
            metadata = COALESCE($4, metadata),
            updated_at = NOW()
        WHERE id = $5
        RETURNING *
        "#,
    )
    .bind(payload.name)
    .bind(payload.email)
    .bind(payload.bio)
    .bind(payload.metadata)
    .bind(id)
    .fetch_one(&state.db)
    .await
    .map_err(|e| (StatusCode::INTERNAL_SERVER_ERROR, e.to_string()))?;

    Ok(Json(user))
}

async fn delete_user(
    State(state): State<AppState>,
    Path(id): Path<Uuid>,
) -> Result<StatusCode, (StatusCode, String)> {
    let result = sqlx::query("DELETE FROM users WHERE id = $1")
        .bind(id)
        .execute(&state.db)
        .await
        .map_err(|e| (StatusCode::INTERNAL_SERVER_ERROR, e.to_string()))?;

    if result.rows_affected() == 0 {
        return Err((StatusCode::NOT_FOUND, "User not found".to_string()));
    }

    Ok(StatusCode::NO_CONTENT)
}

// Order Handlers
async fn create_order(
    State(state): State<AppState>,
    Json(payload): Json<CreateOrder>,
) -> Result<Json<Order>, (StatusCode, String)> {
    // Start a transaction
    let mut tx = state
        .db
        .begin()
        .await
        .map_err(|e| (StatusCode::INTERNAL_SERVER_ERROR, e.to_string()))?;

    // 1. Look up user by email
    let user: User = sqlx::query_as("SELECT * FROM users WHERE email = $1")
        .bind(&payload.user_email)
        .fetch_one(&mut *tx)
        .await
        .map_err(|e| (StatusCode::BAD_REQUEST, format!("User not found: {}", e)))?;

    // 2. Look up products and calculate totals
    let mut subtotal = 0.0;
    let mut product_ids = Vec::new();

    for item in &payload.items {
        let product: Product = sqlx::query_as(
            "SELECT id, sku, name, description, category,
             price::float8 as price, cost::float8 as cost, stock_quantity,
             weight_kg::float8 as weight_kg, dimensions_cm, manufacturer, brand, barcode,
             is_active, tax_rate::float8 as tax_rate, metadata, created_at, updated_at
             FROM products WHERE sku = $1"
        )
            .bind(&item.product_sku)
            .fetch_one(&mut *tx)
            .await
            .map_err(|e| (StatusCode::BAD_REQUEST, format!("Product {} not found: {}", item.product_sku, e)))?;

        product_ids.push((product.id, item.quantity, product.price));
        subtotal += product.price * (item.quantity as f64);
    }

    // Calculate tax and total
    let tax_rate = 0.085; // 8.5%
    let tax_amount = subtotal * tax_rate;
    let shipping_cost = 9.95; // $9.95
    let discount_amount = 0.0;
    let total_amount = subtotal + tax_amount + shipping_cost - discount_amount;

    // 3. Create order
    let order: Order = sqlx::query_as(
        "INSERT INTO orders (user_id, order_number, status, payment_status, payment_method,
         subtotal, tax_amount, shipping_cost, discount_amount, total_amount, currency,
         shipping_address, billing_address)
         VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
         RETURNING id, user_id, order_number, status, payment_status, payment_method,
         subtotal::float8 as subtotal, tax_amount::float8 as tax_amount,
         shipping_cost::float8 as shipping_cost, discount_amount::float8 as discount_amount,
         total_amount::float8 as total_amount, currency,
         shipping_address, billing_address, tracking_number, notes, metadata,
         ordered_at, shipped_at, delivered_at, created_at, updated_at"
    )
    .bind(user.id)
    .bind(&payload.order_number)
    .bind(&payload.status)
    .bind(&payload.payment_status)
    .bind(&payload.payment_method)
    .bind(subtotal)
    .bind(tax_amount)
    .bind(shipping_cost)
    .bind(discount_amount)
    .bind(total_amount)
    .bind("USD")
    .bind(&payload.shipping_address)
    .bind(&payload.billing_address)
    .fetch_one(&mut *tx)
    .await
    .map_err(|e| (StatusCode::INTERNAL_SERVER_ERROR, e.to_string()))?;

    // 4. Create order items
    for (product_id, quantity, unit_price) in product_ids {
        let item_subtotal = unit_price * (quantity as f64);
        sqlx::query(
            "INSERT INTO order_items (order_id, product_id, quantity, unit_price, tax_rate, discount_amount, subtotal)
             VALUES ($1, $2, $3, $4, $5, $6, $7)"
        )
        .bind(order.id)
        .bind(product_id)
        .bind(quantity)
        .bind(unit_price)
        .bind(tax_rate)
        .bind(0.0)
        .bind(item_subtotal)
        .execute(&mut *tx)
        .await
        .map_err(|e| (StatusCode::INTERNAL_SERVER_ERROR, e.to_string()))?;
    }

    // Commit transaction
    tx.commit()
        .await
        .map_err(|e| (StatusCode::INTERNAL_SERVER_ERROR, e.to_string()))?;

    Ok(Json(order))
}

// Benchmark Handlers
async fn bench_cpu(
    Json(payload): Json<CpuBenchRequest>,
) -> Result<Json<BenchResult>, (StatusCode, String)> {
    let start = std::time::Instant::now();

    // CPU-intensive: bcrypt hashing and prime calculation
    let mut results = Vec::new();
    for i in 0..payload.iterations {
        let password = format!("password{}", i);
        let hash = bcrypt::hash(&password, bcrypt::DEFAULT_COST)
            .map_err(|e| (StatusCode::INTERNAL_SERVER_ERROR, e.to_string()))?;
        results.push(hash);

        // Calculate primes up to 10000
        let primes = calculate_primes(10000);
        results.push(format!("Found {} primes", primes.len()));
    }

    let duration = start.elapsed();

    Ok(Json(BenchResult {
        message: format!("Completed {} CPU-intensive iterations", payload.iterations),
        duration_ms: duration.as_millis(),
        result: Some(serde_json::json!({
            "operations": results.len(),
        })),
    }))
}

async fn bench_memory(
    Json(payload): Json<MemoryBenchRequest>,
) -> Result<Json<BenchResult>, (StatusCode, String)> {
    let start = std::time::Instant::now();

    // Memory-intensive: large array operations and sorting
    let mut data: Vec<i32> = (0..payload.size as i32).map(|i| rand::random::<i32>()).collect();
    data.sort();

    // Create large JSON structures
    let mut json_data = Vec::new();
    for i in 0..1000 {
        json_data.push(serde_json::json!({
            "id": i,
            "name": format!("Item {}", i),
            "description": "A".repeat(100),
            "metadata": {
                "tags": vec!["tag1", "tag2", "tag3"],
                "values": vec![1, 2, 3, 4, 5],
            }
        }));
    }

    let serialized = serde_json::to_string(&json_data)
        .map_err(|e| (StatusCode::INTERNAL_SERVER_ERROR, e.to_string()))?;
    let _deserialized: Vec<serde_json::Value> = serde_json::from_str(&serialized)
        .map_err(|e| (StatusCode::INTERNAL_SERVER_ERROR, e.to_string()))?;

    let duration = start.elapsed();

    Ok(Json(BenchResult {
        message: format!("Processed {} items in memory", payload.size),
        duration_ms: duration.as_millis(),
        result: Some(serde_json::json!({
            "sorted_items": data.len(),
            "json_objects": json_data.len(),
        })),
    }))
}

async fn bench_io(
    State(state): State<AppState>,
    Json(payload): Json<IoBenchRequest>,
) -> Result<Json<BenchResult>, (StatusCode, String)> {
    let start = std::time::Instant::now();

    // I/O-intensive: multiple database queries
    let mut total_users = 0;

    for _ in 0..payload.queries {
        let count: (i64,) = sqlx::query_as("SELECT COUNT(*) FROM users")
            .fetch_one(&state.db)
            .await
            .map_err(|e| (StatusCode::INTERNAL_SERVER_ERROR, e.to_string()))?;

        total_users += count.0;

        // Do some aggregation queries
        let _users = sqlx::query_as::<_, User>("SELECT * FROM users LIMIT 10")
            .fetch_all(&state.db)
            .await
            .map_err(|e| (StatusCode::INTERNAL_SERVER_ERROR, e.to_string()))?;
    }

    let duration = start.elapsed();

    Ok(Json(BenchResult {
        message: format!("Executed {} database queries", payload.queries),
        duration_ms: duration.as_millis(),
        result: Some(serde_json::json!({
            "queries_executed": payload.queries,
            "total_count": total_users,
        })),
    }))
}

async fn bench_mixed(
    State(state): State<AppState>,
) -> Result<Json<BenchResult>, (StatusCode, String)> {
    let start = std::time::Instant::now();

    // Combined workload - balanced for ~400ms each
    // 1. CPU: Hash passwords (2 hashes = ~400ms)
    let mut hashes = Vec::new();
    for i in 0..2 {
        let hash = bcrypt::hash(&format!("pass{}", i), bcrypt::DEFAULT_COST)
            .map_err(|e| (StatusCode::INTERNAL_SERVER_ERROR, e.to_string()))?;
        hashes.push(hash);
    }

    // 2. Memory: Sort a large array (200k integers = ~400ms)
    let mut data: Vec<i32> = (0..200000).map(|_| rand::random::<i32>()).collect();
    data.sort();

    // 3. I/O: Database queries (40 queries = ~400ms)
    let mut total_count = 0i64;
    let mut all_users = Vec::new();

    for _ in 0..40 {
        let count: (i64,) = sqlx::query_as("SELECT COUNT(*) FROM users")
            .fetch_one(&state.db)
            .await
            .map_err(|e| (StatusCode::INTERNAL_SERVER_ERROR, e.to_string()))?;
        total_count += count.0;

        let users = sqlx::query_as::<_, User>("SELECT * FROM users LIMIT 5")
            .fetch_all(&state.db)
            .await
            .map_err(|e| (StatusCode::INTERNAL_SERVER_ERROR, e.to_string()))?;
        all_users.extend(users);
    }

    let duration = start.elapsed();

    Ok(Json(BenchResult {
        message: "Completed mixed workload".to_string(),
        duration_ms: duration.as_millis(),
        result: Some(serde_json::json!({
            "hashes": hashes.len(),
            "sorted_items": data.len(),
            "total_count": total_count,
            "users_fetched": all_users.len(),
        })),
    }))
}

async fn bench_mixed_parallel(
    State(state): State<AppState>,
    Json(payload): Json<MixedParallelRequest>,
) -> Result<Json<BenchResult>, (StatusCode, String)> {
    let start = std::time::Instant::now();
    let parallelism = payload.parallelism;

    // 1. CPU: Hash 2 passwords in parallel using 'parallelism' workers
    let hashes_to_do = 2;
    let hashes_per_worker = hashes_to_do / parallelism as usize;
    let remainder = hashes_to_do % parallelism as usize;

    let cpu_handles: Vec<_> = (0..parallelism as usize)
        .map(|i| {
            let count = if i < remainder {
                hashes_per_worker + 1
            } else {
                hashes_per_worker
            };
            let start_idx = i * hashes_per_worker + std::cmp::min(i, remainder);

            tokio::task::spawn_blocking(move || {
                let mut local_hashes = Vec::new();
                for j in 0..count {
                    match bcrypt::hash(&format!("pass{}", start_idx + j), bcrypt::DEFAULT_COST) {
                        Ok(hash) => local_hashes.push(hash),
                        Err(e) => return Err(e.to_string()),
                    }
                }
                Ok::<Vec<String>, String>(local_hashes)
            })
        })
        .collect();

    // 2. Memory: Sort array (single task, doesn't benefit from parallelism)
    let memory_handle = tokio::task::spawn_blocking(move || {
        let mut data: Vec<i32> = (0..200000).map(|_| rand::random::<i32>()).collect();
        data.sort();
        Ok::<Vec<i32>, String>(data)
    });

    // 3. I/O: Database queries in parallel (40 total queries split across workers)
    let total_queries = 40;
    let queries_per_worker = total_queries / parallelism as usize;
    let io_remainder = total_queries % parallelism as usize;

    let io_handles: Vec<_> = (0..parallelism as usize)
        .map(|i| {
            let db = state.db.clone();
            let query_count = if i < io_remainder {
                queries_per_worker + 1
            } else {
                queries_per_worker
            };

            async move {
                let mut local_count = 0i64;
                let mut local_users = Vec::new();

                for _ in 0..query_count {
                    let count: (i64,) = sqlx::query_as("SELECT COUNT(*) FROM users")
                        .fetch_one(&db)
                        .await
                        .map_err(|e| e.to_string())?;
                    local_count += count.0;

                    let users = sqlx::query_as::<_, User>("SELECT * FROM users LIMIT 5")
                        .fetch_all(&db)
                        .await
                        .map_err(|e| e.to_string())?;
                    local_users.extend(users);
                }

                Ok::<(i64, Vec<User>), String>((local_count, local_users))
            }
        })
        .collect();

    // Wait for all CPU tasks
    let mut all_hashes = Vec::new();
    for handle in cpu_handles {
        let local_hashes = handle
            .await
            .map_err(|e| (StatusCode::INTERNAL_SERVER_ERROR, e.to_string()))?
            .map_err(|e| (StatusCode::INTERNAL_SERVER_ERROR, e))?;
        all_hashes.extend(local_hashes);
    }

    // Wait for memory task
    let data = memory_handle
        .await
        .map_err(|e| (StatusCode::INTERNAL_SERVER_ERROR, e.to_string()))?
        .map_err(|e| (StatusCode::INTERNAL_SERVER_ERROR, e))?;

    // Wait for I/O tasks and collect all results
    let mut total_user_count = 0;
    let mut all_users = Vec::new();
    for handle in io_handles {
        match handle.await {
            Ok((count, user_list)) => {
                total_user_count += count;
                all_users.extend(user_list);
            }
            Err(e) => return Err((StatusCode::INTERNAL_SERVER_ERROR, e)),
        }
    }

    let hashes = all_hashes;

    let duration = start.elapsed();

    Ok(Json(BenchResult {
        message: format!("Completed mixed workload with parallelism={}", parallelism),
        duration_ms: duration.as_millis(),
        result: Some(serde_json::json!({
            "parallelism": parallelism,
            "hashes": hashes.len(),
            "sorted_items": data.len(),
            "total_count": total_user_count,
            "users_fetched": all_users.len(),
        })),
    }))
}

// Helper functions
fn calculate_primes(max: usize) -> Vec<usize> {
    let mut primes = Vec::new();
    for num in 2..=max {
        if is_prime(num) {
            primes.push(num);
        }
    }
    primes
}

fn is_prime(n: usize) -> bool {
    if n < 2 {
        return false;
    }
    for i in 2..=(n as f64).sqrt() as usize {
        if n % i == 0 {
            return false;
        }
    }
    true
}
