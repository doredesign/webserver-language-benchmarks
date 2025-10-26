# Benchmark Workloads

## Overview

This document describes the implementation details of the benchmark endpoints, particularly the workload balancing decisions made to ensure fair comparisons between Rust, Go, Rails, and Node.js servers.

## Workload Balance Strategy

All benchmark endpoints are designed to test specific aspects of server performance while avoiding bottlenecks that would make one workload type dominate the results.

### Key Principle: Equal Contribution

For mixed workloads, each component (CPU, Memory, I/O) should contribute roughly **equal time** (~400ms each in Go) to ensure the benchmark tests all three capabilities fairly, rather than being dominated by a single factor.

## Individual Benchmark Endpoints

### CPU Benchmark (`/bench/cpu`)

**Default Parameters:**
- Iterations: 2 (configurable via request body)
- Default requests: 100 (instead of 1000)
- Default concurrency: 10 (instead of 100)

**Workload:**
- Bcrypt password hashing (bcrypt::DEFAULT_COST)
- Prime number calculation up to 10,000
- Each iteration does both operations

**Performance:**
- ~200ms per iteration in Go/Node/Rails
- Slightly faster in Rust due to no GC overhead (~150-180ms)

**Why reduced defaults?**
CPU-intensive workloads take significantly longer than Memory/I/O. Using 100 requests with 10 concurrent workers prevents timeouts while still providing meaningful benchmark data.

### Memory Benchmark (`/bench/memory`)

**Default Parameters:**
- Size: 100,000 integers (configurable)
- Default requests: 1000
- Default concurrency: 100

**Workload:**
- Sort large array of random integers
- Create 1000 JSON objects and serialize/deserialize

**Performance:**
- ~180ms for 100K integers in Go
- ~400ms for 200K integers

### I/O Benchmark (`/bench/io`)

**Default Parameters:**
- Queries: 10 (configurable)
- Default requests: 1000
- Default concurrency: 100

**Workload:**
- Database COUNT queries on users table
- Database SELECT queries (LIMIT 5)

**Performance:**
- ~10ms per query cycle in Go
- ~100ms for 10 queries
- ~400ms for 40 queries

## Mixed Workloads

### Sequential Mixed (`/bench/mixed`)

**Design Philosophy:**
Combines all three workload types executed **sequentially** to simulate real-world applications that perform multiple operations per request.

**Balanced Workload (Current):**
```
CPU:    2 bcrypt hashes          = ~400ms
Memory: Sort 200,000 integers    = ~400ms
I/O:    40 database queries      = ~400ms
Total:                             ~1200ms
```

**Previous (Unbalanced) Workload:**
```
CPU:    5 bcrypt hashes          = ~1000ms  ❌ Dominated
Memory: Sort 50,000 integers     = ~50ms
I/O:    2 database queries       = ~20ms
Total:                             ~1070ms
```

**Problem with Old Balance:**
The CPU portion took ~93% of total time, making the benchmark essentially a pure CPU test. Memory and I/O performance had negligible impact on results.

**Implementation Details:**

**Go (`go-server/main.go:587-637`):**
```go
// 1. CPU: 2 bcrypt hashes
for i := 0; i < 2; i++ {
    hash, _ := bcrypt.GenerateFromPassword(...)
}

// 2. Memory: 200K sort
data := make([]int, 200000)
sort.Ints(data)

// 3. I/O: 40 queries
for i := 0; i < 40; i++ {
    db.Model(&User{}).Count(&count)
    db.Limit(5).Find(&users)
}
```

**Rust (`rust-server/src/main.rs:589-637`):**
```rust
// 1. CPU: 2 bcrypt hashes
for i in 0..2 {
    let hash = bcrypt::hash(&format!("pass{}", i), bcrypt::DEFAULT_COST)?;
}

// 2. Memory: 200K sort
let mut data: Vec<i32> = (0..200000).map(|_| rand::random()).collect();
data.sort();

// 3. I/O: 40 queries
for _ in 0..40 {
    sqlx::query_as("SELECT COUNT(*) FROM users").fetch_one(&db).await?;
    sqlx::query_as("SELECT * FROM users LIMIT 5").fetch_all(&db).await?;
}
```

**Rails (`rails-server/app/controllers/bench_controller.rb:100-139`):**
```ruby
# 1. CPU: 2 bcrypt hashes
2.times do |i|
  hash = BCrypt::Password.create("pass#{i}")
  hashes << hash
end

# 2. Memory: 200K sort
data = Array.new(200000) { rand(1_000_000_000) }
data.sort!

# 3. I/O: 40 queries
40.times do
  count = User.count
  users = User.limit(5).to_a
end
```

**Node.js** - Similar implementation using bcrypt, array sorting, and Sequelize queries

### Parallel Mixed (`/bench/mixed-parallel`)

**Design Philosophy:**
Does the **same total work** as sequential mixed, but uses parallelism to execute tasks concurrently. This tests how well each language/framework handles concurrent workloads.

**Workload (Same as Sequential):**
```
CPU:    2 bcrypt hashes (split across workers)
Memory: Sort 200,000 integers (single task)
I/O:    40 database queries (split across workers)
```

**Parallelism Strategy:**

1. **CPU Work**: 2 hashes split across `parallelism` workers
   - `parallelism=1`: Each worker does 2 hashes sequentially (~400ms)
   - `parallelism=2`: Each worker does 1 hash (~200ms in parallel)
   - `parallelism=4`: Workers split 2 hashes, some get 1, some get 0

2. **Memory Work**: Single task, no splitting (sorting doesn't parallelize well)
   - Always ~400ms regardless of parallelism

3. **I/O Work**: 40 queries split across `parallelism` workers
   - `parallelism=1`: 40 queries sequential (~400ms)
   - `parallelism=4`: 10 queries per worker (~100ms in parallel)
   - `parallelism=10`: 4 queries per worker (~40ms in parallel)

**Expected Performance:**
- Sequential: ~1200ms (400 + 400 + 400)
- Parallel (p=2): ~600-800ms (CPU and I/O benefit from parallelism)
- Parallel (p=4): ~400-600ms (better I/O parallelism)
- Parallel (p=10): ~400-500ms (diminishing returns, memory becomes bottleneck)

**Implementation Details:**

**Go (`go-server/main.go:639-789`):**
Uses goroutines with WaitGroups:
- CPU: `parallelism` goroutines split 2 hashes
- Memory: 1 goroutine sorting 200K integers
- I/O: `parallelism` goroutines, each doing `40/parallelism` queries

**Rust (`rust-server/src/main.rs:639-761`):**
Uses tokio tasks:
- CPU: `spawn_blocking` tasks (runs on thread pool) split 2 hashes
- Memory: `spawn_blocking` task sorting 200K integers
- I/O: Async tasks (tokio runtime) split 40 queries

**Rails (`rails-server/app/controllers/bench_controller.rb:141-236`):**
Uses Concurrent Ruby thread pool:
- CPU: `Concurrent::Future` tasks split 2 hashes across thread pool
- Memory: `Concurrent::Future` task sorting 200K integers
- I/O: `parallelism` futures, each doing `40/parallelism` queries

**Node.js:**
Uses Promise.all with worker threads or async/await patterns

**Key Differences:**
- **Rust**: CPU work uses `spawn_blocking` to avoid blocking async runtime
- **Go**: All work uses goroutines (Go runtime handles blocking)
- **Rails**: Uses Concurrent Ruby's thread pool for parallel execution
- **Node**: Event loop with async patterns, worker threads for CPU-intensive work

## Benchmarking Tips

### Running Mixed Benchmarks

Default settings (uses endpoint-specific defaults):
```bash
./bench -e mixed          # 100 req, 10 concurrent
./bench -e mixed-parallel # 100 req, 10 concurrent
```

Custom settings:
```bash
# Higher load
./bench -e mixed -n 500 -c 50

# Test parallelism
./bench -e mixed-parallel -parallelism 8
```

### Expected Results

**Sequential vs Parallel:**
The parallel version should be 1.5-3x faster than sequential, depending on:
- Parallelism level (higher = faster, up to a point)
- Database connection pool size (20 max)
- CPU cores available (Docker limits to 2)

**Performance Comparison:**
- **Rust**: Typically fastest, 5-20% better than Go, no GC pauses, excellent tail latency
- **Go**: Very close to Rust, efficient goroutines, good overall performance
- **Node.js**: Competitive on I/O-heavy workloads, may lag on CPU-intensive tasks
- **Rails**: Generally slower due to Ruby's interpreted nature and GC, but acceptable for many use cases
- **CPU-intensive**: Rust ≈ Go > Node > Rails
- **Memory-intensive**: Rust ≈ Go ≈ Node > Rails
- **I/O-intensive**: Rust ≈ Go ≈ Node > Rails
- **Mixed**: Performance reflects balance of all three factors

### Troubleshooting

**Timeouts:**
If you see timeouts with default settings:
- Database may be slow (check `docker stats postgres`)
- Increase timeout in benchmark code (currently 30s)
- Reduce concurrency or request count

**Unexpected Performance:**
If one server is much slower (>2x):
- Check Docker resource limits (all four should have same limits)
- Check server logs for errors
- Verify all servers are using same workload amounts (2 hashes, 200K sort, 40 queries)
- Warm up servers with a small test run first
- Rails/Node may need longer warm-up due to JIT compilation

## Recent Changes

**2025-10-25**: Added Rails and Node.js servers
- Expanded benchmark to compare 4 servers: Rust, Go, Rails, Node.js
- Fixed Rails routing issue: changed from `namespace :bench` to `scope :bench`
  - Problem: `namespace` requires namespaced controller (Bench::BenchController)
  - Solution: `scope` creates URL prefix without requiring namespaced controller
- All four servers now use identical balanced workloads

**2025-10-25**: Rebalanced mixed workloads
- Changed CPU from 5 hashes → 2 hashes
- Changed Memory from 50K sort → 200K sort
- Changed I/O from ~2 queries → 40 queries
- Reason: CPU was dominating (93% of time), now each contributes ~33%
- Impact: More comprehensive testing of all three capabilities
- Applied to all servers: Rust, Go, Rails, Node.js
