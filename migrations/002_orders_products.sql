-- Create products table (standalone, not linked to users)
CREATE TABLE IF NOT EXISTS products (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    sku VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    category VARCHAR(100) NOT NULL,
    price DECIMAL(10, 2) NOT NULL,
    cost DECIMAL(10, 2) NOT NULL,
    stock_quantity INTEGER NOT NULL DEFAULT 0,
    weight_kg DECIMAL(8, 3),
    dimensions_cm VARCHAR(50), -- e.g., "10x20x30"
    manufacturer VARCHAR(255),
    brand VARCHAR(100),
    barcode VARCHAR(100),
    is_active BOOLEAN DEFAULT true,
    tax_rate DECIMAL(5, 2) DEFAULT 0.00,
    metadata JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create orders table (belongs to users)
CREATE TABLE IF NOT EXISTS orders (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    order_number VARCHAR(50) NOT NULL UNIQUE,
    status VARCHAR(50) NOT NULL, -- pending, processing, shipped, delivered, cancelled
    payment_status VARCHAR(50) NOT NULL, -- pending, paid, refunded, failed
    payment_method VARCHAR(50), -- credit_card, paypal, bank_transfer, etc.
    subtotal DECIMAL(10, 2) NOT NULL,
    tax_amount DECIMAL(10, 2) NOT NULL DEFAULT 0.00,
    shipping_cost DECIMAL(10, 2) NOT NULL DEFAULT 0.00,
    discount_amount DECIMAL(10, 2) NOT NULL DEFAULT 0.00,
    total_amount DECIMAL(10, 2) NOT NULL,
    currency VARCHAR(3) DEFAULT 'USD',
    shipping_address TEXT,
    billing_address TEXT,
    tracking_number VARCHAR(100),
    notes TEXT,
    metadata JSONB,
    ordered_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    shipped_at TIMESTAMP WITH TIME ZONE,
    delivered_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create order_items join table (orders have many products through order_items)
CREATE TABLE IF NOT EXISTS order_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    quantity INTEGER NOT NULL,
    unit_price DECIMAL(10, 2) NOT NULL,
    tax_rate DECIMAL(5, 2) DEFAULT 0.00,
    discount_amount DECIMAL(10, 2) DEFAULT 0.00,
    subtotal DECIMAL(10, 2) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_products_sku ON products(sku);
CREATE INDEX IF NOT EXISTS idx_products_category ON products(category);
CREATE INDEX IF NOT EXISTS idx_products_is_active ON products(is_active);
CREATE INDEX IF NOT EXISTS idx_products_created_at ON products(created_at DESC);

CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id);
CREATE INDEX IF NOT EXISTS idx_orders_order_number ON orders(order_number);
CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);
CREATE INDEX IF NOT EXISTS idx_orders_payment_status ON orders(payment_status);
CREATE INDEX IF NOT EXISTS idx_orders_created_at ON orders(created_at DESC);

CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON order_items(order_id);
CREATE INDEX IF NOT EXISTS idx_order_items_product_id ON order_items(product_id);

-- Insert seed products
INSERT INTO products (sku, name, description, category, price, cost, stock_quantity, weight_kg, dimensions_cm, manufacturer, brand, barcode, is_active, tax_rate, metadata) VALUES
    ('LAPTOP-001', 'Professional Laptop 15"', 'High-performance laptop for professionals', 'Electronics', 1299.99, 899.00, 50, 2.1, '35x24x2', 'TechCorp', 'TechBrand', '123456789012', true, 8.5, '{"warranty_months": 24, "color": "silver"}'),
    ('MOUSE-001', 'Wireless Mouse', 'Ergonomic wireless mouse', 'Electronics', 29.99, 12.00, 200, 0.15, '12x7x4', 'TechCorp', 'TechBrand', '123456789013', true, 8.5, '{"warranty_months": 12, "color": "black"}'),
    ('DESK-001', 'Standing Desk', 'Adjustable height standing desk', 'Furniture', 599.99, 350.00, 30, 35.0, '150x75x5', 'FurnitureCo', 'DeskMaster', '123456789014', true, 8.5, '{"warranty_months": 60, "color": "oak"}'),
    ('CHAIR-001', 'Ergonomic Office Chair', 'Comfortable office chair with lumbar support', 'Furniture', 399.99, 200.00, 45, 18.5, '65x65x120', 'FurnitureCo', 'ChairPro', '123456789015', true, 8.5, '{"warranty_months": 36, "color": "black"}'),
    ('MONITOR-001', '27" 4K Monitor', 'Ultra HD 4K monitor', 'Electronics', 449.99, 280.00, 75, 6.2, '61x52x20', 'TechCorp', 'ScreenMax', '123456789016', true, 8.5, '{"warranty_months": 24, "resolution": "3840x2160"}'),
    ('KEYBOARD-001', 'Mechanical Keyboard', 'RGB mechanical gaming keyboard', 'Electronics', 129.99, 65.00, 150, 1.2, '45x15x4', 'TechCorp', 'TechBrand', '123456789017', true, 8.5, '{"warranty_months": 12, "switch_type": "cherry_mx"}'),
    ('HEADSET-001', 'Noise-Canceling Headset', 'Premium noise-canceling headset', 'Electronics', 249.99, 120.00, 100, 0.35, '20x18x8', 'AudioCorp', 'SoundPro', '123456789018', true, 8.5, '{"warranty_months": 24, "wireless": true}'),
    ('WEBCAM-001', '1080p Webcam', 'Full HD webcam with microphone', 'Electronics', 89.99, 45.00, 120, 0.25, '10x8x6', 'TechCorp', 'WebCam', '123456789019', true, 8.5, '{"warranty_months": 12, "resolution": "1920x1080"}'),
    ('LAMP-001', 'LED Desk Lamp', 'Adjustable LED desk lamp', 'Furniture', 49.99, 18.00, 200, 0.8, '15x15x45', 'LightCo', 'BrightDesk', '123456789020', true, 8.5, '{"warranty_months": 24, "color_temp": "adjustable"}'),
    ('CABLE-001', 'USB-C Cable 2m', 'High-speed USB-C charging cable', 'Electronics', 19.99, 4.00, 500, 0.08, '5x5x2', 'TechCorp', 'TechBrand', '123456789021', true, 8.5, '{"warranty_months": 6, "length_m": 2}')
ON CONFLICT DO NOTHING;
