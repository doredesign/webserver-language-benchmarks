package main

import (
	"fmt"
	"math/rand"
)

// OrderFixture represents a pre-generated order for benchmarking
type OrderFixture struct {
	UserEmail       string              `json:"user_email"`       // We'll look up user by email
	OrderNumber     string              `json:"order_number"`
	Status          string              `json:"status"`
	PaymentStatus   string              `json:"payment_status"`
	PaymentMethod   string              `json:"payment_method"`
	ShippingAddress string              `json:"shipping_address"`
	BillingAddress  string              `json:"billing_address"`
	Items           []OrderItemFixture  `json:"items"`
}

type OrderItemFixture struct {
	ProductSKU string  `json:"product_sku"` // We'll look up product by SKU
	Quantity   int     `json:"quantity"`
	UnitPrice  float64 `json:"unit_price"`
}

var (
	// Seed user emails (from 001_init.sql)
	userEmails = []string{
		"alice@example.com",
		"bob@example.com",
		"carol@example.com",
		"david@example.com",
		"eve@example.com",
	}

	// Seed product SKUs (from 002_orders_products.sql)
	productSKUs = []string{
		"LAPTOP-001",
		"MOUSE-001",
		"DESK-001",
		"CHAIR-001",
		"MONITOR-001",
		"KEYBOARD-001",
		"HEADSET-001",
		"WEBCAM-001",
		"LAMP-001",
		"CABLE-001",
	}

	// Product prices (matching the seed data)
	productPrices = map[string]float64{
		"LAPTOP-001":   1299.99,
		"MOUSE-001":    29.99,
		"DESK-001":     599.99,
		"CHAIR-001":    399.99,
		"MONITOR-001":  449.99,
		"KEYBOARD-001": 129.99,
		"HEADSET-001":  249.99,
		"WEBCAM-001":   89.99,
		"LAMP-001":     49.99,
		"CABLE-001":    19.99,
	}

	statuses = []string{"pending", "processing", "shipped", "delivered"}
	paymentStatuses = []string{"pending", "paid"}
	paymentMethods = []string{"credit_card", "paypal", "bank_transfer"}
)

// GenerateOrderFixture creates a deterministic order based on seed
// The server parameter (e.g., "rust" or "go") is used to ensure unique order numbers
func GenerateOrderFixture(seed int64, server string) OrderFixture {
	rng := rand.New(rand.NewSource(seed))

	// Pick a random user
	userEmail := userEmails[rng.Intn(len(userEmails))]

	// Generate 2-5 order items
	itemCount := 2 + rng.Intn(4) // 2-5 items
	items := make([]OrderItemFixture, itemCount)

	// Use a map to avoid duplicate products in the same order
	usedProducts := make(map[string]bool)
	for i := 0; i < itemCount; i++ {
		// Find an unused product
		var sku string
		for {
			sku = productSKUs[rng.Intn(len(productSKUs))]
			if !usedProducts[sku] {
				usedProducts[sku] = true
				break
			}
		}

		items[i] = OrderItemFixture{
			ProductSKU: sku,
			Quantity:   1 + rng.Intn(3),    // 1-3 quantity
			UnitPrice:  productPrices[sku], // Use actual price from seed data
		}
	}

	// Generate realistic addresses
	addresses := []string{
		"123 Main St, New York, NY 10001",
		"456 Oak Ave, Los Angeles, CA 90001",
		"789 Pine Rd, Chicago, IL 60601",
		"321 Elm St, Houston, TX 77001",
		"654 Maple Dr, Phoenix, AZ 85001",
	}

	return OrderFixture{
		UserEmail:       userEmail,
		OrderNumber:     fmt.Sprintf("ORD-%s-%d-%06d", server, seed, rng.Intn(1000000)),
		Status:          statuses[rng.Intn(len(statuses))],
		PaymentStatus:   paymentStatuses[rng.Intn(len(paymentStatuses))],
		PaymentMethod:   paymentMethods[rng.Intn(len(paymentMethods))],
		ShippingAddress: addresses[rng.Intn(len(addresses))],
		BillingAddress:  addresses[rng.Intn(len(addresses))],
		Items:           items,
	}
}
