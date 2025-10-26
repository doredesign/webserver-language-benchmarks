# Benchmarking Guide

## Quick Reference

### Running Benchmarks

**Via Docker (recommended)**:
```bash
# Quick test (50 requests, 5 concurrent)
docker-compose run --rm benchmark ./bench -n 50 -c 5 -e crud \
  -rust http://rust-server:8080 -go http://go-server:8081

# Standard benchmark (100 requests, 10 concurrent)
docker-compose run --rm benchmark ./bench -n 100 -c 10 -e crud \
  -rust http://rust-server:8080 -go http://go-server:8081

# Heavy load (1000 requests, 50 concurrent)
docker-compose run --rm benchmark ./bench -n 1000 -c 50 -e crud \
  -rust http://rust-server:8080 -go http://go-server:8081
```

**Via Makefile**:
```bash
make benchmark-crud           # 100 requests, 10 concurrent
make benchmark-custom ARGS="-n 500 -c 25 -e crud"
```

### Important: Always Include Server URLs in Docker

When using `docker-compose run` with custom parameters, you **must** include the server URLs:

```bash
# ❌ WRONG - will fail
docker-compose run --rm benchmark ./bench -n 100 -c 10

# ✅ CORRECT
docker-compose run --rm benchmark ./bench -n 100 -c 10 \
  -rust http://rust-server:8080 -go http://go-server:8081
```

Why? The Dockerfile CMD includes default URLs, but when you override the command, those defaults are lost.

## CRUD Benchmark Details

### What It Tests

The CRUD benchmark (`-e crud`) tests realistic e-commerce order creation:

1. **Database Lookups**:
   - User lookup by email (foreign key validation)
   - Product lookups by SKU (2-5 products per order)

2. **Business Logic**:
   - Tax calculation: 8.5% of subtotal
   - Shipping: $9.95 flat rate
   - Total: subtotal + tax + shipping - discounts

3. **Database Operations**:
   - Begin transaction
   - 1 user SELECT
   - 2-5 product SELECTs
   - 1 order INSERT
   - 2-5 order_item INSERTs
   - Commit transaction

4. **Concurrency**:
   - Multiple concurrent requests sharing same connection pool
   - Database lock contention on user/product lookups
   - Transaction isolation

### How Data Is Generated

**Deterministic Fixtures**:
- Each request gets a unique seed (1, 2, 3, ...)
- Seed determines: user, products, quantities, addresses, payment method, status
- **Same seed = same order** (except order_number has server prefix)
- Ensures fair comparison: both servers process identical workloads

**Automatic Cleanup**:
- Database is automatically truncated before each CRUD benchmark
- No manual cleanup needed
- Prevents duplicate order number errors

### Performance Expectations

**Typical Results** (100 requests, 10 concurrent):

| Metric | Rust | Go | Notes |
|--------|------|-----|-------|
| Requests/sec | 3000-4000 | 2500-3500 | Rust often faster |
| P50 Latency | 1-2ms | 1-3ms | Very close |
| P95 Latency | 5-10ms | 8-15ms | Rust better tail latency |
| P99 Latency | 10-20ms | 15-25ms | Rust better worst case |
| Errors | 0 | 0 | Should be zero |

**Factors Affecting Performance**:
- **Connection pool size**: 20 max connections
- **Concurrency level**: Higher concurrency = more contention
- **Database performance**: Shared PostgreSQL instance
- **Docker resources**: CPU/memory limits (2 cores, 1GB each)
- **Number of products per order**: 2-5 (random)

## Choosing Parameters

### Request Count (`-n`)

- **50-100**: Quick tests, development
- **500-1000**: Standard benchmarks
- **5000+**: Heavy load testing

Higher request counts:
- ✅ More stable statistics (less variance)
- ✅ Better P99 latency measurements
- ❌ Longer benchmark runtime
- ❌ More database stress

### Concurrency Level (`-c`)

- **5-10**: Low concurrency, minimal contention
- **25-50**: Medium concurrency, realistic load
- **100+**: High concurrency, stress testing

Higher concurrency:
- ✅ Tests connection pooling
- ✅ Reveals race conditions
- ✅ Shows scalability limits
- ❌ May cause timeouts if too high
- ❌ May hit connection pool limits

**Connection Pool Math**:
- Each server has 20 max connections
- Concurrency 50 = 50 workers trying to make requests
- Workers block when pool exhausted
- Sweet spot: concurrency ≤ pool size * 2

### Recommended Combinations

```bash
# Development - Fast feedback
-n 50 -c 5

# Standard - Balanced
-n 100 -c 10

# Production simulation - Realistic load
-n 1000 -c 50

# Stress test - Find limits
-n 5000 -c 100
```

## Interpreting Results

### Metrics Explained

**Total Duration**:
- Wall-clock time to complete all requests
- Lower is better
- Affected by concurrency (higher = more parallel work)

**Requests/sec (Throughput)**:
- Total requests / Total duration
- Higher is better
- Primary performance indicator
- Example: 3000 req/sec means server handles 3000 orders per second

**P50 Latency (Median)**:
- 50% of requests complete faster than this
- Typical user experience
- Lower is better
- Example: 2ms means half the requests finish in under 2ms

**P95 Latency**:
- 95% of requests complete faster than this
- Good user experience threshold
- Lower is better
- Important for SLA compliance

**P99 Latency (Tail Latency)**:
- 99% of requests complete faster than this
- Worst-case user experience (excluding outliers)
- Lower is better
- **Very important** - shows how server handles edge cases
- Large P99 = some users have bad experience

**Average Latency**:
- Mean response time
- Can be skewed by outliers
- Less useful than percentiles

**Errors**:
- Number of failed requests (HTTP 4xx/5xx, timeouts, network errors)
- Should be 0 for CRUD benchmark
- Non-zero indicates bugs or overload

### What "Good" Looks Like

**CRUD Benchmark** (100 requests, 10 concurrent):
- ✅ Throughput: > 2000 req/sec
- ✅ P50 Latency: < 5ms
- ✅ P95 Latency: < 20ms
- ✅ P99 Latency: < 50ms
- ✅ Errors: 0

**Red Flags**:
- ❌ Errors > 0 (check server logs)
- ❌ P99 > 1000ms (something is very wrong)
- ❌ Large gap between P95 and P99 (inconsistent performance)
- ❌ Throughput drops with higher concurrency (contention issues)

### Rust vs Go Comparison

**Typical Patterns**:

**Rust Advantages**:
- Usually better P99 latency (tail latency)
- More consistent performance (less GC pauses)
- Slightly higher throughput on CPU-bound tasks

**Go Advantages**:
- Sometimes better P50 latency (median)
- Better throughput on I/O-bound tasks with high concurrency
- More predictable scaling

**Similar**:
- Overall throughput usually within 10-20%
- P50 latency very close
- Error rates (should both be 0)

## Common Issues

### Deadlocks

**Symptom**:
```
Warning: Could not clean database: pq: deadlock detected
```

**Cause**: Previous benchmark still has open transactions

**Solution**:
```bash
# Kill all benchmark containers
docker ps -a | grep benchmark | awk '{print $1}' | xargs -r docker kill

# Restart PostgreSQL
docker-compose restart postgres

# Wait 5 seconds, then try again
sleep 5
docker-compose run --rm benchmark ./bench -n 50 -c 5 -e crud ...
```

### Timeouts

**Symptom**: Many errors, very slow performance

**Cause**: Concurrency too high for workload, requests timing out

**Solutions**:
1. Reduce concurrency: `-c 10` instead of `-c 100`
2. Reduce request count for quick test: `-n 50`
3. Increase timeout (30s default should be enough for CRUD)

### Connection Pool Exhaustion

**Symptom**: High latency, blocking, timeouts under high concurrency

**Cause**: More concurrent workers than available connections

**Math**:
- Server has 20 max connections
- Concurrency 100 = 100 workers
- 80 workers waiting for connections

**Solutions**:
1. Reduce concurrency to ≤ 40 (2x pool size)
2. Increase pool size in server config (may hurt performance)
3. Accept that blocking is normal at high concurrency

### Servers Not Responding

**Symptom**: Benchmark fails health check

**Solution**:
```bash
# Check server status
docker-compose ps

# Check server logs
docker-compose logs rust-server
docker-compose logs go-server

# Restart servers
docker-compose restart rust-server go-server

# Wait for health checks
sleep 10
```

## Tips for Accurate Benchmarks

1. **Warm-up run**: Do a small run first to warm up servers and database
   ```bash
   docker-compose run --rm benchmark ./bench -n 10 -c 2 -e crud ...
   ```

2. **Multiple runs**: Run 3-5 times and average results for stability

3. **Clean state**: Restart everything between major benchmark changes
   ```bash
   docker-compose restart
   sleep 10
   ```

4. **Isolate workload**: Don't run other heavy processes during benchmark

5. **Check Docker resources**: Ensure Docker has enough CPU/memory allocated

6. **Monitor database**: High database CPU = database is bottleneck, not servers
   ```bash
   docker stats
   ```

## Sample Benchmark Session

```bash
# 1. Start fresh
docker-compose down
docker-compose up -d --build
sleep 10

# 2. Warm-up
docker-compose run --rm benchmark ./bench -n 10 -c 2 -e crud \
  -rust http://rust-server:8080 -go http://go-server:8081

# 3. Quick test
docker-compose run --rm benchmark ./bench -n 50 -c 5 -e crud \
  -rust http://rust-server:8080 -go http://go-server:8081

# 4. Standard benchmark
docker-compose run --rm benchmark ./bench -n 100 -c 10 -e crud \
  -rust http://rust-server:8080 -go http://go-server:8081

# 5. Heavy load
docker-compose run --rm benchmark ./bench -n 1000 -c 50 -e crud \
  -rust http://rust-server:8080 -go http://go-server:8081

# 6. Check what was created
docker-compose exec postgres psql -U postgres -d benchmark \
  -c "SELECT COUNT(*) as rust_orders FROM orders WHERE order_number LIKE 'ORD-rust%';"
docker-compose exec postgres psql -U postgres -d benchmark \
  -c "SELECT COUNT(*) as go_orders FROM orders WHERE order_number LIKE 'ORD-go%';"
```
