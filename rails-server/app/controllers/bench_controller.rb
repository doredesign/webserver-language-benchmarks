require 'bcrypt'
require 'concurrent'
require 'json'

class BenchController < ApplicationController
  # POST /bench/cpu
  def cpu
    iterations = params[:iterations]&.to_i || 10
    start_time = Time.current

    # CPU-intensive: bcrypt hashing and prime calculation
    results = []
    iterations.times do |i|
      password = "password#{i}"
      hash = BCrypt::Password.create(password)
      results << hash

      # Calculate primes up to 10000
      primes = calculate_primes(10000)
      results << "Found #{primes.length} primes"
    end

    duration = ((Time.current - start_time) * 1000).to_i

    render json: {
      message: "Completed #{iterations} CPU-intensive iterations",
      duration_ms: duration,
      result: {
        operations: results.length
      }
    }
  end

  # POST /bench/memory
  def memory
    size = params[:size]&.to_i || 100000
    start_time = Time.current

    # Memory-intensive: large array operations and sorting
    data = Array.new(size) { rand(1_000_000_000) }
    data.sort!

    # Create large JSON structures
    json_data = []
    1000.times do |i|
      json_data << {
        id: i,
        name: "Item #{i}",
        description: 'A' * 100,
        metadata: {
          tags: ['tag1', 'tag2', 'tag3'],
          values: [1, 2, 3, 4, 5]
        }
      }
    end

    serialized = json_data.to_json
    deserialized = JSON.parse(serialized)

    duration = ((Time.current - start_time) * 1000).to_i

    render json: {
      message: "Processed #{size} items in memory",
      duration_ms: duration,
      result: {
        sorted_items: data.length,
        json_objects: json_data.length
      }
    }
  end

  # POST /bench/io
  def io
    queries = params[:queries]&.to_i || 10
    start_time = Time.current

    # I/O-intensive: multiple database queries
    total_users = 0

    queries.times do
      count = User.count
      total_users += count

      # Do some aggregation queries
      users = User.limit(10).to_a
    end

    duration = ((Time.current - start_time) * 1000).to_i

    render json: {
      message: "Executed #{queries} database queries",
      duration_ms: duration,
      result: {
        queries_executed: queries,
        total_count: total_users
      }
    }
  end

  # POST /bench/mixed
  def mixed
    start_time = Time.current

    # Combined workload - balanced for ~400ms each
    # 1. CPU: Hash passwords (2 hashes = ~400ms)
    hashes = []
    2.times do |i|
      hash = BCrypt::Password.create("pass#{i}")
      hashes << hash
    end

    # 2. Memory: Sort a large array (200k integers = ~400ms)
    data = Array.new(200000) { rand(1_000_000_000) }
    data.sort!

    # 3. I/O: Database queries (40 queries = ~400ms)
    total_count = 0
    all_users = []
    40.times do
      count = User.count
      total_count += count

      users = User.limit(5).to_a
      all_users.concat(users)
    end

    duration = ((Time.current - start_time) * 1000).to_i

    render json: {
      message: 'Completed mixed workload',
      duration_ms: duration,
      result: {
        hashes: hashes.length,
        sorted_items: data.length,
        total_count: total_count,
        users_fetched: all_users.length
      }
    }
  end

  # POST /bench/mixed-parallel
  def mixed_parallel
    parallelism = params[:parallelism]&.to_i || 4
    start_time = Time.current

    # Thread pool for parallel execution
    pool = Concurrent::FixedThreadPool.new(parallelism)

    # 1. CPU: Hash 2 passwords in parallel using 'parallelism' workers
    hashes_to_do = 2
    hashes_per_worker = hashes_to_do / parallelism
    remainder = hashes_to_do % parallelism

    cpu_futures = []
    parallelism.times do |i|
      count = hashes_per_worker
      count += 1 if i < remainder
      start_idx = i * hashes_per_worker + [i, remainder].min

      cpu_futures << Concurrent::Future.execute(executor: pool) do
        local_hashes = []
        count.times do |j|
          hash = BCrypt::Password.create("pass#{start_idx + j}")
          local_hashes << hash
        end
        local_hashes
      end
    end

    # 2. Memory: Sort array (single task, doesn't benefit from parallelism)
    memory_future = Concurrent::Future.execute(executor: pool) do
      data = Array.new(200000) { rand(1_000_000_000) }
      data.sort!
      data
    end

    # 3. I/O: Database queries in parallel (40 total queries split across workers)
    total_queries = 40
    queries_per_worker = total_queries / parallelism
    io_remainder = total_queries % parallelism

    io_futures = []
    parallelism.times do |i|
      query_count = queries_per_worker
      query_count += 1 if i < io_remainder

      io_futures << Concurrent::Future.execute(executor: pool) do
        local_count = 0
        local_users = []

        query_count.times do
          count = User.count
          local_count += count

          users = User.limit(5).to_a
          local_users.concat(users)
        end

        { count: local_count, users: local_users }
      end
    end

    # Wait for all CPU tasks
    all_hashes = cpu_futures.flat_map(&:value)

    # Wait for memory task
    sorted_data = memory_future.value

    # Wait for I/O tasks and collect all results
    total_user_count = 0
    all_users = []
    io_futures.each do |future|
      io_result = future.value
      total_user_count += io_result[:count]
      all_users.concat(io_result[:users])
    end

    pool.shutdown
    pool.wait_for_termination

    duration = ((Time.current - start_time) * 1000).to_i

    render json: {
      message: "Completed mixed workload with parallelism=#{parallelism}",
      duration_ms: duration,
      result: {
        parallelism: parallelism,
        hashes: all_hashes.length,
        sorted_items: sorted_data.length,
        total_count: total_user_count,
        users_fetched: all_users.length
      }
    }
  ensure
    pool.shutdown if pool
  end

  private

  def calculate_primes(max)
    primes = []
    (2..max).each do |num|
      primes << num if is_prime?(num)
    end
    primes
  end

  def is_prime?(n)
    return false if n < 2
    (2..Math.sqrt(n).to_i).each do |i|
      return false if n % i == 0
    end
    true
  end
end
