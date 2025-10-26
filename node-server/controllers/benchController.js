const bcrypt = require('bcrypt');
const { User } = require('../models');

// Helper: Calculate primes
function calculatePrimes(max) {
  const primes = [];
  for (let num = 2; num <= max; num++) {
    if (isPrime(num)) {
      primes.push(num);
    }
  }
  return primes;
}

function isPrime(n) {
  if (n < 2) return false;
  for (let i = 2; i <= Math.sqrt(n); i++) {
    if (n % i === 0) return false;
  }
  return true;
}

// POST /bench/cpu
exports.cpu = async (req, res) => {
  try {
    const iterations = parseInt(req.body.iterations) || 10;
    const startTime = Date.now();

    // CPU-intensive: bcrypt hashing and prime calculation
    const results = [];
    for (let i = 0; i < iterations; i++) {
      const password = `password${i}`;
      const hash = await bcrypt.hash(password, 10);
      results.push(hash);

      // Calculate primes up to 10000
      const primes = calculatePrimes(10000);
      results.push(`Found ${primes.length} primes`);
    }

    const duration = Date.now() - startTime;

    res.json({
      message: `Completed ${iterations} CPU-intensive iterations`,
      duration_ms: duration,
      result: {
        operations: results.length
      }
    });
  } catch (error) {
    res.status(500).json({ error: error.message });
  }
};

// POST /bench/memory
exports.memory = async (req, res) => {
  try {
    const size = parseInt(req.body.size) || 100000;
    const startTime = Date.now();

    // Memory-intensive: large array operations and sorting
    const data = Array.from({ length: size }, () => Math.floor(Math.random() * 1000000000));
    data.sort((a, b) => a - b);

    // Create large JSON structures
    const jsonData = [];
    for (let i = 0; i < 1000; i++) {
      jsonData.push({
        id: i,
        name: `Item ${i}`,
        description: 'A'.repeat(100),
        metadata: {
          tags: ['tag1', 'tag2', 'tag3'],
          values: [1, 2, 3, 4, 5]
        }
      });
    }

    const serialized = JSON.stringify(jsonData);
    const deserialized = JSON.parse(serialized);

    const duration = Date.now() - startTime;

    res.json({
      message: `Processed ${size} items in memory`,
      duration_ms: duration,
      result: {
        sorted_items: data.length,
        json_objects: jsonData.length
      }
    });
  } catch (error) {
    res.status(500).json({ error: error.message });
  }
};

// POST /bench/io
exports.io = async (req, res) => {
  try {
    const queries = parseInt(req.body.queries) || 10;
    const startTime = Date.now();

    // I/O-intensive: multiple database queries
    let totalUsers = 0;

    for (let i = 0; i < queries; i++) {
      const count = await User.count();
      totalUsers += count;

      // Do some aggregation queries
      const users = await User.findAll({ limit: 10 });
    }

    const duration = Date.now() - startTime;

    res.json({
      message: `Executed ${queries} database queries`,
      duration_ms: duration,
      result: {
        queries_executed: queries,
        total_count: totalUsers
      }
    });
  } catch (error) {
    res.status(500).json({ error: error.message });
  }
};

// POST /bench/mixed
exports.mixed = async (req, res) => {
  try {
    const startTime = Date.now();

    // Combined workload
    // 1. CPU: Hash some passwords
    const hashes = [];
    for (let i = 0; i < 5; i++) {
      const hash = await bcrypt.hash(`pass${i}`, 10);
      hashes.push(hash);
    }

    // 2. Memory: Sort a large array
    const data = Array.from({ length: 50000 }, () => Math.floor(Math.random() * 1000000000));
    data.sort((a, b) => a - b);

    // 3. I/O: Database queries
    const count = await User.count();
    const users = await User.findAll({ limit: 5 });

    const duration = Date.now() - startTime;

    res.json({
      message: 'Completed mixed workload',
      duration_ms: duration,
      result: {
        hashes: hashes.length,
        sorted_items: data.length,
        user_count: count,
        users_fetched: users.length
      }
    });
  } catch (error) {
    res.status(500).json({ error: error.message });
  }
};

// POST /bench/mixed-parallel
exports.mixedParallel = async (req, res) => {
  try {
    const parallelism = parseInt(req.body.parallelism) || 4;
    const startTime = Date.now();

    // 1. CPU: Hash 5 passwords in parallel using 'parallelism' workers
    const hashesToDo = 5;
    const hashesPerWorker = Math.floor(hashesToDo / parallelism);
    const remainder = hashesToDo % parallelism;

    const cpuPromises = [];
    for (let i = 0; i < parallelism; i++) {
      const count = hashesPerWorker + (i < remainder ? 1 : 0);
      const startIdx = i * hashesPerWorker + Math.min(i, remainder);

      cpuPromises.push(
        (async () => {
          const localHashes = [];
          for (let j = 0; j < count; j++) {
            const hash = await bcrypt.hash(`pass${startIdx + j}`, 10);
            localHashes.push(hash);
          }
          return localHashes;
        })()
      );
    }

    // 2. Memory: Sort array (single task)
    const memoryPromise = (async () => {
      const data = Array.from({ length: 50000 }, () => Math.floor(Math.random() * 1000000000));
      data.sort((a, b) => a - b);
      return data;
    })();

    // 3. I/O: Database queries in parallel using 'parallelism' workers
    const ioPromises = [];
    for (let i = 0; i < parallelism; i++) {
      ioPromises.push(
        (async () => {
          const count = await User.count();
          const users = await User.findAll({ limit: 5 });
          return { count, users };
        })()
      );
    }

    // Wait for all tasks
    const cpuResults = await Promise.all(cpuPromises);
    const allHashes = cpuResults.flat();

    const sortedData = await memoryPromise;

    const ioResults = await Promise.all(ioPromises);
    const userCount = ioResults[0].count;
    const users = ioResults[0].users;

    const duration = Date.now() - startTime;

    res.json({
      message: `Completed mixed workload with parallelism=${parallelism}`,
      duration_ms: duration,
      result: {
        parallelism,
        hashes: allHashes.length,
        sorted_items: sortedData.length,
        user_count: userCount,
        users_fetched: users.length
      }
    });
  } catch (error) {
    res.status(500).json({ error: error.message });
  }
};
