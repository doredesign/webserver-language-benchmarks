package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand"
	"net/http"
	"os"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Models
type User struct {
	ID        uuid.UUID       `gorm:"type:uuid;primary_key" json:"id"`
	Name      string          `gorm:"not null" json:"name"`
	Email     string          `gorm:"not null" json:"email"`
	Bio       *string         `json:"bio"`
	Metadata  json.RawMessage `gorm:"type:jsonb" json:"metadata"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

type Product struct {
	ID            uuid.UUID       `gorm:"type:uuid;primary_key" json:"id"`
	SKU           string          `gorm:"not null;unique" json:"sku"`
	Name          string          `gorm:"not null" json:"name"`
	Description   *string         `json:"description"`
	Category      string          `gorm:"not null" json:"category"`
	Price         float64         `gorm:"type:decimal(10,2);not null" json:"price"`
	Cost          float64         `gorm:"type:decimal(10,2);not null" json:"cost"`
	StockQuantity int             `gorm:"not null;default:0" json:"stock_quantity"`
	WeightKg      *float64        `gorm:"type:decimal(8,3)" json:"weight_kg"`
	DimensionsCm  *string         `json:"dimensions_cm"`
	Manufacturer  *string         `json:"manufacturer"`
	Brand         *string         `json:"brand"`
	Barcode       *string         `json:"barcode"`
	IsActive      bool            `gorm:"default:true" json:"is_active"`
	TaxRate       float64         `gorm:"type:decimal(5,2);default:0" json:"tax_rate"`
	Metadata      json.RawMessage `gorm:"type:jsonb" json:"metadata"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

type Order struct {
	ID              uuid.UUID       `gorm:"type:uuid;primary_key" json:"id"`
	UserID          uuid.UUID       `gorm:"type:uuid;not null" json:"user_id"`
	OrderNumber     string          `gorm:"not null;unique" json:"order_number"`
	Status          string          `gorm:"not null" json:"status"`
	PaymentStatus   string          `gorm:"not null" json:"payment_status"`
	PaymentMethod   *string         `json:"payment_method"`
	Subtotal        float64         `gorm:"type:decimal(10,2);not null" json:"subtotal"`
	TaxAmount       float64         `gorm:"type:decimal(10,2);not null;default:0" json:"tax_amount"`
	ShippingCost    float64         `gorm:"type:decimal(10,2);not null;default:0" json:"shipping_cost"`
	DiscountAmount  float64         `gorm:"type:decimal(10,2);not null;default:0" json:"discount_amount"`
	TotalAmount     float64         `gorm:"type:decimal(10,2);not null" json:"total_amount"`
	Currency        string          `gorm:"default:USD" json:"currency"`
	ShippingAddress *string         `json:"shipping_address"`
	BillingAddress  *string         `json:"billing_address"`
	TrackingNumber  *string         `json:"tracking_number"`
	Notes           *string         `json:"notes"`
	Metadata        json.RawMessage `gorm:"type:jsonb" json:"metadata"`
	OrderedAt       time.Time       `json:"ordered_at"`
	ShippedAt       *time.Time      `json:"shipped_at"`
	DeliveredAt     *time.Time      `json:"delivered_at"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

type OrderItem struct {
	ID             uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
	OrderID        uuid.UUID `gorm:"type:uuid;not null" json:"order_id"`
	ProductID      uuid.UUID `gorm:"type:uuid;not null" json:"product_id"`
	Quantity       int       `gorm:"not null" json:"quantity"`
	UnitPrice      float64   `gorm:"type:decimal(10,2);not null" json:"unit_price"`
	TaxRate        float64   `gorm:"type:decimal(5,2);default:0" json:"tax_rate"`
	DiscountAmount float64   `gorm:"type:decimal(10,2);default:0" json:"discount_amount"`
	Subtotal       float64   `gorm:"type:decimal(10,2);not null" json:"subtotal"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type CreateUserRequest struct {
	Name     string          `json:"name" validate:"required"`
	Email    string          `json:"email" validate:"required,email"`
	Bio      *string         `json:"bio"`
	Metadata json.RawMessage `json:"metadata"`
}

type UpdateUserRequest struct {
	Name     *string         `json:"name"`
	Email    *string         `json:"email"`
	Bio      *string         `json:"bio"`
	Metadata json.RawMessage `json:"metadata"`
}

type CreateOrderItemRequest struct {
	ProductSKU string  `json:"product_sku"`
	Quantity   int     `json:"quantity"`
	UnitPrice  float64 `json:"unit_price"`
}

type CreateOrderRequest struct {
	UserEmail       string                   `json:"user_email"`
	OrderNumber     string                   `json:"order_number"`
	Status          string                   `json:"status"`
	PaymentStatus   string                   `json:"payment_status"`
	PaymentMethod   string                   `json:"payment_method"`
	ShippingAddress string                   `json:"shipping_address"`
	BillingAddress  string                   `json:"billing_address"`
	Items           []CreateOrderItemRequest `json:"items"`
}

type CpuBenchRequest struct {
	Iterations int `json:"iterations"`
}

type MemoryBenchRequest struct {
	Size int `json:"size"`
}

type IoBenchRequest struct {
	Queries int `json:"queries"`
}

type MixedParallelRequest struct {
	Parallelism int `json:"parallelism"`
}

type BenchResult struct {
	Message    string      `json:"message"`
	DurationMs int64       `json:"duration_ms"`
	Result     interface{} `json:"result,omitempty"`
}

// Database connection
var db *gorm.DB

func main() {
	// Initialize database
	var err error
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://postgres:postgres@localhost:5432/benchmark?sslmode=disable"
	}

	db, err = gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("Failed to get database instance:", err)
	}
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// Initialize Echo
	e := echo.New()

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// Routes - CRUD
	e.POST("/users", createUser)
	e.GET("/users", listUsers)
	e.GET("/users/:id", getUser)
	e.PUT("/users/:id", updateUser)
	e.DELETE("/users/:id", deleteUser)

	// Order endpoints
	e.POST("/orders", createOrder)

	// Routes - Benchmarks
	e.POST("/bench/cpu", benchCPU)
	e.POST("/bench/memory", benchMemory)
	e.POST("/bench/io", benchIO)
	e.POST("/bench/mixed", benchMixed)
	e.POST("/bench/mixed-parallel", benchMixedParallel)

	// Health check
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	log.Printf("Go server listening on :%s", port)
	e.Logger.Fatal(e.Start(":" + port))
}

// CRUD Handlers
func createUser(c echo.Context) error {
	var req CreateUserRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	user := User{
		ID:        uuid.New(),
		Name:      req.Name,
		Email:     req.Email,
		Bio:       req.Bio,
		Metadata:  req.Metadata,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := db.Create(&user).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, user)
}

func getUser(c echo.Context) error {
	id := c.Param("id")
	userID, err := uuid.Parse(id)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid UUID"})
	}

	var user User
	if err := db.First(&user, "id = ?", userID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "User not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, user)
}

func listUsers(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page < 1 {
		page = 1
	}

	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	var users []User
	if err := db.Order("created_at DESC").Limit(limit).Offset(offset).Find(&users).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, users)
}

func updateUser(c echo.Context) error {
	id := c.Param("id")
	userID, err := uuid.Parse(id)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid UUID"})
	}

	var user User
	if err := db.First(&user, "id = ?", userID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "User not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	var req UpdateUserRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	updates := make(map[string]interface{})
	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.Email != nil {
		updates["email"] = *req.Email
	}
	if req.Bio != nil {
		updates["bio"] = *req.Bio
	}
	if req.Metadata != nil {
		updates["metadata"] = req.Metadata
	}
	updates["updated_at"] = time.Now()

	if err := db.Model(&user).Updates(updates).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// Fetch updated user
	if err := db.First(&user, "id = ?", userID).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, user)
}

func deleteUser(c echo.Context) error {
	id := c.Param("id")
	userID, err := uuid.Parse(id)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid UUID"})
	}

	result := db.Delete(&User{}, "id = ?", userID)
	if result.Error != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": result.Error.Error()})
	}

	if result.RowsAffected == 0 {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "User not found"})
	}

	return c.NoContent(http.StatusNoContent)
}

// Order Handlers
func createOrder(c echo.Context) error {
	var req CreateOrderRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	// Start transaction
	tx := db.Begin()
	if tx.Error != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": tx.Error.Error()})
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 1. Look up user by email
	var user User
	if err := tx.Where("email = ?", req.UserEmail).First(&user).Error; err != nil {
		tx.Rollback()
		return c.JSON(http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("User not found: %v", err)})
	}

	// 2. Look up products and calculate totals
	subtotal := 0.0
	var productItems []struct {
		ID       uuid.UUID
		Quantity int
		Price    float64
	}

	for _, item := range req.Items {
		var product Product
		if err := tx.Where("sku = ?", item.ProductSKU).First(&product).Error; err != nil {
			tx.Rollback()
			return c.JSON(http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("Product %s not found: %v", item.ProductSKU, err)})
		}

		productItems = append(productItems, struct {
			ID       uuid.UUID
			Quantity int
			Price    float64
		}{
			ID:       product.ID,
			Quantity: item.Quantity,
			Price:    product.Price,
		})
		subtotal += product.Price * float64(item.Quantity)
	}

	// Calculate tax and total
	taxRate := 0.085      // 8.5%
	taxAmount := subtotal * taxRate
	shippingCost := 9.95
	discountAmount := 0.0
	totalAmount := subtotal + taxAmount + shippingCost - discountAmount

	// 3. Create order
	order := Order{
		ID:              uuid.New(),
		UserID:          user.ID,
		OrderNumber:     req.OrderNumber,
		Status:          req.Status,
		PaymentStatus:   req.PaymentStatus,
		PaymentMethod:   &req.PaymentMethod,
		Subtotal:        subtotal,
		TaxAmount:       taxAmount,
		ShippingCost:    shippingCost,
		DiscountAmount:  discountAmount,
		TotalAmount:     totalAmount,
		Currency:        "USD",
		ShippingAddress: &req.ShippingAddress,
		BillingAddress:  &req.BillingAddress,
		OrderedAt:       time.Now(),
	}

	if err := tx.Create(&order).Error; err != nil {
		tx.Rollback()
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// 4. Create order items
	for _, item := range productItems {
		itemSubtotal := item.Price * float64(item.Quantity)
		orderItem := OrderItem{
			ID:             uuid.New(),
			OrderID:        order.ID,
			ProductID:      item.ID,
			Quantity:       item.Quantity,
			UnitPrice:      item.Price,
			TaxRate:        taxRate,
			DiscountAmount: 0.0,
			Subtotal:       itemSubtotal,
		}

		if err := tx.Create(&orderItem).Error; err != nil {
			tx.Rollback()
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, order)
}

// Benchmark Handlers
func benchCPU(c echo.Context) error {
	var req CpuBenchRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	if req.Iterations == 0 {
		req.Iterations = 10
	}

	start := time.Now()

	// CPU-intensive: bcrypt hashing and prime calculation
	results := make([]string, 0)
	for i := 0; i < req.Iterations; i++ {
		password := fmt.Sprintf("password%d", i)
		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		results = append(results, string(hash))

		// Calculate primes up to 10000
		primes := calculatePrimes(10000)
		results = append(results, fmt.Sprintf("Found %d primes", len(primes)))
	}

	duration := time.Since(start)

	return c.JSON(http.StatusOK, BenchResult{
		Message:    fmt.Sprintf("Completed %d CPU-intensive iterations", req.Iterations),
		DurationMs: duration.Milliseconds(),
		Result: map[string]interface{}{
			"operations": len(results),
		},
	})
}

func benchMemory(c echo.Context) error {
	var req MemoryBenchRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	if req.Size == 0 {
		req.Size = 100000
	}

	start := time.Now()

	// Memory-intensive: large array operations and sorting
	data := make([]int, req.Size)
	for i := range data {
		data[i] = rand.Int()
	}
	sort.Ints(data)

	// Create large JSON structures
	jsonData := make([]map[string]interface{}, 1000)
	for i := 0; i < 1000; i++ {
		jsonData[i] = map[string]interface{}{
			"id":          i,
			"name":        fmt.Sprintf("Item %d", i),
			"description": repeatString("A", 100),
			"metadata": map[string]interface{}{
				"tags":   []string{"tag1", "tag2", "tag3"},
				"values": []int{1, 2, 3, 4, 5},
			},
		}
	}

	serialized, err := json.Marshal(jsonData)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	var deserialized []map[string]interface{}
	if err := json.Unmarshal(serialized, &deserialized); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	duration := time.Since(start)

	return c.JSON(http.StatusOK, BenchResult{
		Message:    fmt.Sprintf("Processed %d items in memory", req.Size),
		DurationMs: duration.Milliseconds(),
		Result: map[string]interface{}{
			"sorted_items": len(data),
			"json_objects": len(jsonData),
		},
	})
}

func benchIO(c echo.Context) error {
	var req IoBenchRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	if req.Queries == 0 {
		req.Queries = 10
	}

	start := time.Now()

	// I/O-intensive: multiple database queries
	var totalUsers int64 = 0

	for i := 0; i < req.Queries; i++ {
		var count int64
		if err := db.Model(&User{}).Count(&count).Error; err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		totalUsers += count

		// Do some aggregation queries
		var users []User
		if err := db.Limit(10).Find(&users).Error; err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
	}

	duration := time.Since(start)

	return c.JSON(http.StatusOK, BenchResult{
		Message:    fmt.Sprintf("Executed %d database queries", req.Queries),
		DurationMs: duration.Milliseconds(),
		Result: map[string]interface{}{
			"queries_executed": req.Queries,
			"total_count":      totalUsers,
		},
	})
}

func benchMixed(c echo.Context) error {
	start := time.Now()

	// Combined workload - balanced for ~400ms each
	// 1. CPU: Hash passwords (2 hashes = ~400ms)
	hashes := make([]string, 0)
	for i := 0; i < 2; i++ {
		hash, err := bcrypt.GenerateFromPassword([]byte(fmt.Sprintf("pass%d", i)), bcrypt.DefaultCost)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		hashes = append(hashes, string(hash))
	}

	// 2. Memory: Sort a large array (200k integers = ~400ms)
	data := make([]int, 200000)
	for i := range data {
		data[i] = rand.Int()
	}
	sort.Ints(data)

	// 3. I/O: Database queries (40 queries = ~400ms)
	var totalCount int64
	var allUsers []User
	for i := 0; i < 40; i++ {
		var count int64
		if err := db.Model(&User{}).Count(&count).Error; err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		totalCount += count

		var users []User
		if err := db.Limit(5).Find(&users).Error; err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		allUsers = append(allUsers, users...)
	}

	duration := time.Since(start)

	return c.JSON(http.StatusOK, BenchResult{
		Message:    "Completed mixed workload",
		DurationMs: duration.Milliseconds(),
		Result: map[string]interface{}{
			"hashes":        len(hashes),
			"sorted_items":  len(data),
			"total_count":   totalCount,
			"users_fetched": len(allUsers),
		},
	})
}

func benchMixedParallel(c echo.Context) error {
	var req MixedParallelRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	if req.Parallelism == 0 {
		req.Parallelism = 4
	}

	start := time.Now()

	var wg sync.WaitGroup
	var mu sync.Mutex
	var allHashes []string
	var cpuErr error

	// 1. CPU: Hash 2 passwords in parallel using 'parallelism' workers
	hashesToDo := 2
	hashesPerWorker := hashesToDo / req.Parallelism
	remainder := hashesToDo % req.Parallelism

	for i := 0; i < req.Parallelism; i++ {
		wg.Add(1)
		hashes := hashesPerWorker
		if i < remainder {
			hashes++
		}
		startIdx := i * hashesPerWorker
		if i > 0 {
			startIdx += min(i, remainder)
		}

		go func(start, count int) {
			defer wg.Done()
			localHashes := make([]string, 0, count)
			for j := 0; j < count; j++ {
				hash, err := bcrypt.GenerateFromPassword([]byte(fmt.Sprintf("pass%d", start+j)), bcrypt.DefaultCost)
				if err != nil {
					mu.Lock()
					cpuErr = err
					mu.Unlock()
					return
				}
				localHashes = append(localHashes, string(hash))
			}
			mu.Lock()
			allHashes = append(allHashes, localHashes...)
			mu.Unlock()
		}(startIdx, hashes)
	}

	// 2. Memory: Sort array (single task, doesn't benefit from parallelism)
	wg.Add(1)
	var sortedData []int
	var memErr error
	go func() {
		defer wg.Done()
		data := make([]int, 200000)
		for i := range data {
			data[i] = rand.Int()
		}
		sort.Ints(data)
		sortedData = data
	}()

	// 3. I/O: Database queries in parallel (40 total queries split across workers)
	wg.Add(1)
	var totalUserCount int64
	var allUsers []User
	var ioErr error
	go func() {
		defer wg.Done()
		var ioWg sync.WaitGroup
		var ioMu sync.Mutex

		// 40 total queries split across parallelism workers
		totalQueries := 40
		queriesPerWorker := totalQueries / req.Parallelism
		remainder := totalQueries % req.Parallelism

		for i := 0; i < req.Parallelism; i++ {
			queries := queriesPerWorker
			if i < remainder {
				queries++
			}

			ioWg.Add(1)
			go func(queryCount int) {
				defer ioWg.Done()
				var localCount int64
				var localUsers []User

				for j := 0; j < queryCount; j++ {
					var count int64
					if err := db.Model(&User{}).Count(&count).Error; err != nil {
						ioMu.Lock()
						ioErr = err
						ioMu.Unlock()
						return
					}
					localCount += count

					var users []User
					if err := db.Limit(5).Find(&users).Error; err != nil {
						ioMu.Lock()
						ioErr = err
						ioMu.Unlock()
						return
					}
					localUsers = append(localUsers, users...)
				}

				ioMu.Lock()
				totalUserCount += localCount
				allUsers = append(allUsers, localUsers...)
				ioMu.Unlock()
			}(queries)
		}

		ioWg.Wait()
	}()

	// Wait for all tasks to complete
	wg.Wait()

	// Check for errors
	if cpuErr != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": cpuErr.Error()})
	}
	if memErr != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": memErr.Error()})
	}
	if ioErr != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": ioErr.Error()})
	}

	duration := time.Since(start)

	return c.JSON(http.StatusOK, BenchResult{
		Message:    fmt.Sprintf("Completed mixed workload with parallelism=%d", req.Parallelism),
		DurationMs: duration.Milliseconds(),
		Result: map[string]interface{}{
			"parallelism":   req.Parallelism,
			"hashes":        len(allHashes),
			"sorted_items":  len(sortedData),
			"total_count":   totalUserCount,
			"users_fetched": len(allUsers),
		},
	})
}

// Helper functions
func calculatePrimes(max int) []int {
	primes := make([]int, 0)
	for num := 2; num <= max; num++ {
		if isPrime(num) {
			primes = append(primes, num)
		}
	}
	return primes
}

func isPrime(n int) bool {
	if n < 2 {
		return false
	}
	for i := 2; i <= int(math.Sqrt(float64(n))); i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}

func repeatString(s string, count int) string {
	result := ""
	for i := 0; i < count; i++ {
		result += s
	}
	return result
}
