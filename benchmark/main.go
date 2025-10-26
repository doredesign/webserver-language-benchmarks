package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/fatih/color"
	_ "github.com/lib/pq"
	"github.com/olekukonko/tablewriter"
)

type BenchmarkConfig struct {
	RustURL        string
	GoURL          string
	RailsURL       string
	NodeURL        string
	Concurrency    int
	Requests       int
	Endpoint       string
	CpuIterations  int
	MemorySize     int
	IoQueries      int
	Parallelism    int
}

type Result struct {
	Latencies      []time.Duration
	Errors         int64
	TotalRequests  int64
	TotalDuration  time.Duration
	RequestsPerSec float64
}

type CreateUserRequest struct {
	Name     string          `json:"name"`
	Email    string          `json:"email"`
	Bio      *string         `json:"bio,omitempty"`
	Metadata json.RawMessage `json:"metadata,omitempty"`
}

type OrderItem struct {
	ProductID string  `json:"product_id"`
	Quantity  int     `json:"quantity"`
	UnitPrice float64 `json:"unit_price"`
}

type CreateOrderRequest struct {
	UserID          string      `json:"user_id"`
	OrderNumber     string      `json:"order_number"`
	Status          string      `json:"status"`
	PaymentStatus   string      `json:"payment_status"`
	PaymentMethod   string      `json:"payment_method"`
	ShippingAddress string      `json:"shipping_address"`
	BillingAddress  string      `json:"billing_address"`
	Items           []OrderItem `json:"items"`
}

func main() {
	rustURL := flag.String("rust", "http://localhost:8080", "Rust server URL")
	goURL := flag.String("go", "http://localhost:8081", "Go server URL")
	railsURL := flag.String("rails", "http://localhost:8082", "Rails server URL")
	nodeURL := flag.String("node", "http://localhost:8083", "Node server URL")
	concurrency := flag.Int("c", 100, "Number of concurrent requests")
	requests := flag.Int("n", 1000, "Total number of requests")
	endpoint := flag.String("e", "all", "Endpoint to test (crud, cpu, memory, io, mixed, mixed-parallel, all)")
	cpuIterations := flag.Int("cpu-iterations", 2, "CPU benchmark iterations (default: 2)")
	memorySize := flag.Int("memory-size", 100000, "Memory benchmark array size (default: 100000)")
	ioQueries := flag.Int("io-queries", 10, "I/O benchmark query count (default: 10)")
	parallelism := flag.Int("parallelism", 4, "Mixed-parallel benchmark parallelism (default: 4)")
	flag.Parse()

	config := BenchmarkConfig{
		RustURL:       *rustURL,
		GoURL:         *goURL,
		RailsURL:      *railsURL,
		NodeURL:       *nodeURL,
		Concurrency:   *concurrency,
		Requests:      *requests,
		Endpoint:      *endpoint,
		CpuIterations: *cpuIterations,
		MemorySize:    *memorySize,
		IoQueries:     *ioQueries,
		Parallelism:   *parallelism,
	}

	printHeader()

	// Wait for servers to be ready
	fmt.Println("Checking server availability...")
	if !waitForServer(config.RustURL+"/health", 30) {
		fmt.Println(color.RedString("❌ Rust server not available"))
		os.Exit(1)
	}
	fmt.Println(color.GreenString("✓ Rust server ready"))

	if !waitForServer(config.GoURL+"/health", 30) {
		fmt.Println(color.RedString("❌ Go server not available"))
		os.Exit(1)
	}
	fmt.Println(color.GreenString("✓ Go server ready"))

	if !waitForServer(config.RailsURL+"/health", 30) {
		fmt.Println(color.RedString("❌ Rails server not available"))
		os.Exit(1)
	}
	fmt.Println(color.GreenString("✓ Rails server ready"))

	if !waitForServer(config.NodeURL+"/health", 30) {
		fmt.Println(color.RedString("❌ Node server not available"))
		os.Exit(1)
	}
	fmt.Println(color.GreenString("✓ Node server ready"))
	fmt.Println()

	// Run benchmarks based on endpoint selection
	endpoints := []string{}
	if config.Endpoint == "all" {
		endpoints = []string{"crud", "cpu", "memory", "io", "mixed", "mixed-parallel"}
	} else {
		endpoints = []string{config.Endpoint}
	}

	for _, ep := range endpoints {
		runBenchmarkForEndpoint(config, ep)
		fmt.Println()
	}
}

func printHeader() {
	fmt.Println()
	fmt.Println(color.CyanString("╔════════════════════════════════════════════════════════════╗"))
	fmt.Println(color.CyanString("║   Rust vs Go vs Rails vs Node Benchmark Tool              ║"))
	fmt.Println(color.CyanString("╚════════════════════════════════════════════════════════════╝"))
	fmt.Println()
}

func waitForServer(url string, timeoutSec int) bool {
	for i := 0; i < timeoutSec; i++ {
		resp, err := http.Get(url)
		if err == nil && resp.StatusCode == 200 {
			resp.Body.Close()
			return true
		}
		time.Sleep(1 * time.Second)
	}
	return false
}

func runBenchmarkForEndpoint(config BenchmarkConfig, endpoint string) {
	// Apply endpoint-specific defaults for requests and concurrency
	requests := config.Requests
	concurrency := config.Concurrency

	// For CPU and mixed workloads, use lower defaults (100 requests, 10 concurrent)
	// unless explicitly overridden by user
	if (endpoint == "cpu" || endpoint == "mixed" || endpoint == "mixed-parallel") &&
	   config.Requests == 1000 && config.Concurrency == 100 {
		requests = 100
		concurrency = 10
	}

	fmt.Println(color.YellowString("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"))
	fmt.Printf(color.YellowString("Testing: %s\n"), endpoint)
	fmt.Println(color.YellowString("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"))
	fmt.Printf("Requests: %d | Concurrency: %d\n\n", requests, concurrency)

	// Clean database before CRUD tests to avoid duplicate order numbers
	if endpoint == "crud" {
		cleanDatabase()
	}

	// Benchmark Rust
	fmt.Print(color.MagentaString("🦀 Rust Server: "))
	rustResult := runBenchmark(config, config.RustURL, endpoint, concurrency, requests)

	// Benchmark Go
	fmt.Print(color.CyanString("🐹 Go Server: "))
	goResult := runBenchmark(config, config.GoURL, endpoint, concurrency, requests)

	// Benchmark Rails
	fmt.Print(color.RedString("💎 Rails Server: "))
	railsResult := runBenchmark(config, config.RailsURL, endpoint, concurrency, requests)

	// Benchmark Node
	fmt.Print(color.GreenString("🟢 Node Server: "))
	nodeResult := runBenchmark(config, config.NodeURL, endpoint, concurrency, requests)

	// Display results
	displayComparison(rustResult, goResult, railsResult, nodeResult, endpoint)
}

func runBenchmark(config BenchmarkConfig, baseURL, endpoint string, concurrency, totalRequests int) *Result {
	result := &Result{
		Latencies: make([]time.Duration, 0, totalRequests),
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	var requestCounter int64 // Counter for deterministic fixtures
	requestsPerWorker := totalRequests / concurrency
	remainder := totalRequests % concurrency

	startTime := time.Now()

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		requests := requestsPerWorker
		if i < remainder {
			requests++
		}

		go func(numRequests int) {
			defer wg.Done()
			for j := 0; j < numRequests; j++ {
				reqNum := atomic.AddInt64(&requestCounter, 1)
				latency, err := makeRequestWithSeed(config, baseURL, endpoint, reqNum)
				mu.Lock()
				if err != nil {
					atomic.AddInt64(&result.Errors, 1)
				} else {
					result.Latencies = append(result.Latencies, latency)
				}
				atomic.AddInt64(&result.TotalRequests, 1)
				mu.Unlock()
			}
		}(requests)
	}

	wg.Wait()
	result.TotalDuration = time.Since(startTime)
	result.RequestsPerSec = float64(result.TotalRequests) / result.TotalDuration.Seconds()

	sort.Slice(result.Latencies, func(i, j int) bool {
		return result.Latencies[i] < result.Latencies[j]
	})

	fmt.Println(color.GreenString("Done"))
	return result
}

func makeRequestWithSeed(config BenchmarkConfig, baseURL, endpoint string, seed int64) (time.Duration, error) {
	var req *http.Request
	var err error

	// Determine server name from URL for unique order numbers
	server := "unknown"
	if baseURL == config.RustURL {
		server = "rust"
	} else if baseURL == config.GoURL {
		server = "go"
	} else if baseURL == config.RailsURL {
		server = "rails"
	} else if baseURL == config.NodeURL {
		server = "node"
	}

	switch endpoint {
	case "crud":
		// Test CREATE operation - create orders with deterministic fixtures
		// Use seed to ensure both Rust and Go get identical orders (except order number)
		fixture := GenerateOrderFixture(seed, server)

		body, _ := json.Marshal(fixture)
		req, err = http.NewRequest("POST", baseURL+"/orders", bytes.NewBuffer(body))
		if err != nil {
			return 0, err
		}
		req.Header.Set("Content-Type", "application/json")

	case "cpu":
		body, _ := json.Marshal(map[string]int{"iterations": config.CpuIterations})
		req, err = http.NewRequest("POST", baseURL+"/bench/cpu", bytes.NewBuffer(body))
		if err != nil {
			return 0, err
		}
		req.Header.Set("Content-Type", "application/json")

	case "memory":
		body, _ := json.Marshal(map[string]int{"size": config.MemorySize})
		req, err = http.NewRequest("POST", baseURL+"/bench/memory", bytes.NewBuffer(body))
		if err != nil {
			return 0, err
		}
		req.Header.Set("Content-Type", "application/json")

	case "io":
		body, _ := json.Marshal(map[string]int{"queries": config.IoQueries})
		req, err = http.NewRequest("POST", baseURL+"/bench/io", bytes.NewBuffer(body))
		if err != nil {
			return 0, err
		}
		req.Header.Set("Content-Type", "application/json")

	case "mixed":
		body := []byte(`{}`)
		req, err = http.NewRequest("POST", baseURL+"/bench/mixed", bytes.NewBuffer(body))
		if err != nil {
			return 0, err
		}
		req.Header.Set("Content-Type", "application/json")

	case "mixed-parallel":
		body, _ := json.Marshal(map[string]int{"parallelism": config.Parallelism})
		req, err = http.NewRequest("POST", baseURL+"/bench/mixed-parallel", bytes.NewBuffer(body))
		if err != nil {
			return 0, err
		}
		req.Header.Set("Content-Type", "application/json")

	default:
		return 0, fmt.Errorf("unknown endpoint: %s", endpoint)
	}

	start := time.Now()
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	latency := time.Since(start)

	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	// Read the response body to ensure full request completion
	io.ReadAll(resp.Body)

	if resp.StatusCode >= 400 {
		return 0, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	return latency, nil
}

func displayComparison(rustResult, goResult, railsResult, nodeResult *Result, endpoint string) {
	fmt.Println()

	// Create table
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"Metric", "Rust", "Go", "Rails", "Node", "Winner"})
	table.SetBorder(true)
	table.SetRowLine(true)
	table.SetHeaderColor(
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgHiWhiteColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgHiMagentaColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgHiCyanColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgHiRedColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgHiGreenColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgHiYellowColor},
	)

	// Total Requests
	table.Append([]string{
		"Total Requests",
		fmt.Sprintf("%d", rustResult.TotalRequests),
		fmt.Sprintf("%d", goResult.TotalRequests),
		fmt.Sprintf("%d", railsResult.TotalRequests),
		fmt.Sprintf("%d", nodeResult.TotalRequests),
		"-",
	})

	// Errors
	rustErrorColor := color.GreenString
	goErrorColor := color.GreenString
	railsErrorColor := color.GreenString
	nodeErrorColor := color.GreenString
	if rustResult.Errors > 0 {
		rustErrorColor = color.RedString
	}
	if goResult.Errors > 0 {
		goErrorColor = color.RedString
	}
	if railsResult.Errors > 0 {
		railsErrorColor = color.RedString
	}
	if nodeResult.Errors > 0 {
		nodeErrorColor = color.RedString
	}
	table.Append([]string{
		"Errors",
		rustErrorColor("%d", rustResult.Errors),
		goErrorColor("%d", goResult.Errors),
		railsErrorColor("%d", railsResult.Errors),
		nodeErrorColor("%d", nodeResult.Errors),
		"-",
	})

	// Total Duration
	durations := map[string]time.Duration{
		"Rust": rustResult.TotalDuration,
		"Go": goResult.TotalDuration,
		"Rails": railsResult.TotalDuration,
		"Node": nodeResult.TotalDuration,
	}
	winner := findFastestDuration(durations)
	table.Append([]string{
		"Total Duration",
		fmt.Sprintf("%.2fs", rustResult.TotalDuration.Seconds()),
		fmt.Sprintf("%.2fs", goResult.TotalDuration.Seconds()),
		fmt.Sprintf("%.2fs", railsResult.TotalDuration.Seconds()),
		fmt.Sprintf("%.2fs", nodeResult.TotalDuration.Seconds()),
		winner,
	})

	// Requests/sec
	rps := map[string]float64{
		"Rust": rustResult.RequestsPerSec,
		"Go": goResult.RequestsPerSec,
		"Rails": railsResult.RequestsPerSec,
		"Node": nodeResult.RequestsPerSec,
	}
	winner = findHighestFloat(rps)
	table.Append([]string{
		"Requests/sec",
		fmt.Sprintf("%.2f", rustResult.RequestsPerSec),
		fmt.Sprintf("%.2f", goResult.RequestsPerSec),
		fmt.Sprintf("%.2f", railsResult.RequestsPerSec),
		fmt.Sprintf("%.2f", nodeResult.RequestsPerSec),
		winner,
	})

	// P50 Latency
	rustP50 := percentile(rustResult.Latencies, 50)
	goP50 := percentile(goResult.Latencies, 50)
	railsP50 := percentile(railsResult.Latencies, 50)
	nodeP50 := percentile(nodeResult.Latencies, 50)
	p50s := map[string]time.Duration{
		"Rust": rustP50,
		"Go": goP50,
		"Rails": railsP50,
		"Node": nodeP50,
	}
	winner = findFastestDuration(p50s)
	table.Append([]string{
		"P50 Latency",
		fmt.Sprintf("%.2fms", float64(rustP50.Microseconds())/1000.0),
		fmt.Sprintf("%.2fms", float64(goP50.Microseconds())/1000.0),
		fmt.Sprintf("%.2fms", float64(railsP50.Microseconds())/1000.0),
		fmt.Sprintf("%.2fms", float64(nodeP50.Microseconds())/1000.0),
		winner,
	})

	// P95 Latency
	rustP95 := percentile(rustResult.Latencies, 95)
	goP95 := percentile(goResult.Latencies, 95)
	railsP95 := percentile(railsResult.Latencies, 95)
	nodeP95 := percentile(nodeResult.Latencies, 95)
	p95s := map[string]time.Duration{
		"Rust": rustP95,
		"Go": goP95,
		"Rails": railsP95,
		"Node": nodeP95,
	}
	winner = findFastestDuration(p95s)
	table.Append([]string{
		"P95 Latency",
		fmt.Sprintf("%.2fms", float64(rustP95.Microseconds())/1000.0),
		fmt.Sprintf("%.2fms", float64(goP95.Microseconds())/1000.0),
		fmt.Sprintf("%.2fms", float64(railsP95.Microseconds())/1000.0),
		fmt.Sprintf("%.2fms", float64(nodeP95.Microseconds())/1000.0),
		winner,
	})

	// P99 Latency
	rustP99 := percentile(rustResult.Latencies, 99)
	goP99 := percentile(goResult.Latencies, 99)
	railsP99 := percentile(railsResult.Latencies, 99)
	nodeP99 := percentile(nodeResult.Latencies, 99)
	p99s := map[string]time.Duration{
		"Rust": rustP99,
		"Go": goP99,
		"Rails": railsP99,
		"Node": nodeP99,
	}
	winner = findFastestDuration(p99s)
	table.Append([]string{
		"P99 Latency",
		fmt.Sprintf("%.2fms", float64(rustP99.Microseconds())/1000.0),
		fmt.Sprintf("%.2fms", float64(goP99.Microseconds())/1000.0),
		fmt.Sprintf("%.2fms", float64(railsP99.Microseconds())/1000.0),
		fmt.Sprintf("%.2fms", float64(nodeP99.Microseconds())/1000.0),
		winner,
	})

	// Average Latency
	rustAvg := average(rustResult.Latencies)
	goAvg := average(goResult.Latencies)
	railsAvg := average(railsResult.Latencies)
	nodeAvg := average(nodeResult.Latencies)
	avgs := map[string]time.Duration{
		"Rust": rustAvg,
		"Go": goAvg,
		"Rails": railsAvg,
		"Node": nodeAvg,
	}
	winner = findFastestDuration(avgs)
	table.Append([]string{
		"Avg Latency",
		fmt.Sprintf("%.2fms", float64(rustAvg.Microseconds())/1000.0),
		fmt.Sprintf("%.2fms", float64(goAvg.Microseconds())/1000.0),
		fmt.Sprintf("%.2fms", float64(railsAvg.Microseconds())/1000.0),
		fmt.Sprintf("%.2fms", float64(nodeAvg.Microseconds())/1000.0),
		winner,
	})

	table.Render()

	// Performance summary
	fmt.Println()
	wins := map[string]int{
		"Rust": 0,
		"Go": 0,
		"Rails": 0,
		"Node": 0,
	}

	// Count wins for each metric
	wins[findFastestDuration(durations)]++
	wins[findHighestFloat(rps)]++
	wins[findFastestDuration(p50s)]++
	wins[findFastestDuration(p95s)]++
	wins[findFastestDuration(p99s)]++
	wins[findFastestDuration(avgs)]++

	// Find overall winner
	maxWins := 0
	winners := []string{}
	for server, count := range wins {
		if count > maxWins {
			maxWins = count
			winners = []string{server}
		} else if count == maxWins {
			winners = append(winners, server)
		}
	}

	fmt.Printf("Performance Summary:\n")
	fmt.Printf("  Rust: %d/6 metrics\n", wins["Rust"])
	fmt.Printf("  Go: %d/6 metrics\n", wins["Go"])
	fmt.Printf("  Rails: %d/6 metrics\n", wins["Rails"])
	fmt.Printf("  Node: %d/6 metrics\n\n", wins["Node"])

	if len(winners) == 1 {
		fmt.Printf(color.YellowString("🏆 Overall Winner: %s\n", winners[0]))
	} else {
		fmt.Printf(color.YellowString("🏆 Tied: %v\n", winners))
	}
}

// Helper function to find the server with the fastest duration
func findFastestDuration(durations map[string]time.Duration) string {
	var fastest string
	var fastestDur time.Duration = 1<<63 - 1 // Max duration

	for server, dur := range durations {
		if dur < fastestDur {
			fastestDur = dur
			fastest = server
		}
	}
	return fastest
}

// Helper function to find the server with the highest float value
func findHighestFloat(values map[string]float64) string {
	var highest string
	var highestVal float64 = -1

	for server, val := range values {
		if val > highestVal {
			highestVal = val
			highest = server
		}
	}
	return highest
}

func percentile(latencies []time.Duration, p int) time.Duration {
	if len(latencies) == 0 {
		return 0
	}
	index := int(float64(len(latencies)) * float64(p) / 100.0)
	if index >= len(latencies) {
		index = len(latencies) - 1
	}
	return latencies[index]
}

func average(latencies []time.Duration) time.Duration {
	if len(latencies) == 0 {
		return 0
	}
	var sum time.Duration
	for _, lat := range latencies {
		sum += lat
	}
	return sum / time.Duration(len(latencies))
}

func cleanDatabase() {
	connStr := "host=postgres port=5432 user=postgres password=postgres dbname=benchmark sslmode=disable"

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		fmt.Printf("Warning: Could not connect to database for cleanup: %v\n", err)
		return
	}
	defer db.Close()

	_, err = db.Exec("TRUNCATE TABLE order_items, orders CASCADE")
	if err != nil {
		fmt.Printf("Warning: Could not clean database: %v\n", err)
		return
	}
}
