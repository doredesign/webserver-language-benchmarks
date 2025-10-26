# Memory Bank

This directory contains detailed technical documentation for the Rust vs Go vs Rails vs Node Web Server Benchmark project.

## Files

### [`database-schema.md`](database-schema.md)
Complete database schema documentation:
- Table structures (Users, Products, Orders, OrderItems)
- Column details and data types
- Indexes and foreign keys
- Type mapping issues (PostgreSQL DECIMAL → Rust f64)
- Connection pool configuration
- Migration history

**Key Topics**:
- Why `::float8` casting is needed in Rust SQLx queries
- Seed data details
- Index strategy

### [`crud-implementation.md`](crud-implementation.md)
Implementation details for the CRUD benchmark:
- Fixture generator (how deterministic orders work)
- Why server prefixes are needed in order numbers
- Database cleanup strategy
- Rust implementation with type casting
- Go implementation with GORM
- Common issues and solutions

**Key Topics**:
- How identical order data is generated for both servers
- Transaction handling patterns
- Deadlock troubleshooting
- Type mismatch errors in Rust

### [`benchmarking-guide.md`](benchmarking-guide.md)
Comprehensive benchmarking guide:
- How to run CRUD benchmarks effectively
- Parameter selection (`-n`, `-c`)
- Interpreting results (metrics explained)
- Performance expectations
- Common issues (deadlocks, timeouts, connection pool exhaustion)
- Tips for accurate benchmarks

**Key Topics**:
- What "good" performance looks like
- Rust vs Go performance patterns
- Troubleshooting guide
- Sample benchmark session

### [`benchmark-workloads.md`](benchmark-workloads.md)
Detailed workload implementation and balancing:
- CPU, Memory, I/O benchmark designs
- Mixed workload balancing strategy
- Why each workload type contributes ~400ms
- Sequential vs parallel execution patterns
- Implementation differences between Rust, Go, Rails, and Node.js
- Performance expectations and troubleshooting

**Key Topics**:
- Workload balance rationale (2 hashes, 200K sort, 40 queries)
- Previous unbalanced design (CPU dominated at 93%)
- Parallelism strategy and expected speedups
- Rust `spawn_blocking` vs Go goroutines vs Rails Concurrent Ruby vs Node async
- Rails routing fix (namespace vs scope)

## Quick Links

**Need to understand...**
- Database schema? → [`database-schema.md`](database-schema.md)
- How orders are created? → [`crud-implementation.md`](crud-implementation.md)
- How to run benchmarks? → [`benchmarking-guide.md`](benchmarking-guide.md)
- Mixed workload balancing? → [`benchmark-workloads.md`](benchmark-workloads.md)
- Type casting errors? → [`database-schema.md#type-mapping-issues`](database-schema.md#type-mapping-issues)
- Fixture generation? → [`crud-implementation.md#fixture-generator`](crud-implementation.md#fixture-generator)
- Performance metrics? → [`benchmarking-guide.md#interpreting-results`](benchmarking-guide.md#interpreting-results)
- Why 2 bcrypt hashes? → [`benchmark-workloads.md#mixed-workloads`](benchmark-workloads.md#mixed-workloads)

## Recent Changes

**2025-10-25**: Expanded to 4-server comparison
- Added Rails (Ruby on Rails with Puma + ActiveRecord) server
- Added Node.js (Express + Sequelize) server
- Fixed Rails routing issue (namespace → scope for non-namespaced controller)
- Fixed Rails SECRET_KEY_BASE for production mode
- Fixed port mappings for Rails (8082:8082) and Node (8083:8083)
- All four servers now implement identical balanced workloads

**2025-10-25**: Rebalanced mixed benchmark workloads
- Added `benchmark-workloads.md` documenting workload balancing strategy
- Changed mixed benchmarks: 2 hashes (was 5), 200K sort (was 50K), 40 queries (was 2)
- Reason: CPU was dominating at 93% of total time, now balanced at ~33% each
- Updated all servers: Rust, Go, Rails, Node.js
- Updated both sequential and parallel mixed benchmarks

**2025-10-26**: Initial memory bank creation
- Documented complete database schema with 4 tables
- Explained CRUD implementation with fixture generator
- Created comprehensive benchmarking guide
- Added troubleshooting for common issues (deadlocks, type mismatches)
