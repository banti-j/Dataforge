-- Phase 1: Commerce360 Core Relational Schema (PostgreSQL)
-- Covers: Products, Customers, Suppliers, Branches, Employees, Orders,
--         Payments, Service/Repairs, Stock Movements, Audit Logs, and Transactional Outbox.

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE branches (
    branch_id   SERIAL PRIMARY KEY,
    name        TEXT NOT NULL,
    city        TEXT NOT NULL,
    phone       TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE suppliers (
    supplier_id SERIAL PRIMARY KEY,
    name        TEXT NOT NULL,
    contact_email TEXT,
    phone       TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE products (
    product_id  SERIAL PRIMARY KEY,
    sku         TEXT NOT NULL UNIQUE,
    name        TEXT NOT NULL,
    category    TEXT NOT NULL,
    price_inr   NUMERIC(12, 2) NOT NULL CHECK (price_inr >= 0),
    specs       JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Branch-level inventory prevents overselling across disconnected/online branches
CREATE TABLE branch_inventory (
    branch_id   INT NOT NULL REFERENCES branches(branch_id) ON DELETE CASCADE,
    product_id  INT NOT NULL REFERENCES products(product_id) ON DELETE CASCADE,
    stock       INT NOT NULL CHECK (stock >= 0),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (branch_id, product_id)
);

CREATE TABLE customers (
    customer_id SERIAL PRIMARY KEY,
    full_name   TEXT NOT NULL,
    email       TEXT UNIQUE,
    phone       TEXT NOT NULL UNIQUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE employees (
    employee_id SERIAL PRIMARY KEY,
    branch_id   INT NOT NULL REFERENCES branches(branch_id),
    full_name   TEXT NOT NULL,
    role        TEXT NOT NULL CHECK (role IN ('owner', 'manager', 'cashier', 'mechanic')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE orders (
    order_id    UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    branch_id   INT NOT NULL REFERENCES branches(branch_id),
    customer_id INT REFERENCES customers(customer_id),
    employee_id INT REFERENCES employees(employee_id),
    status      TEXT NOT NULL CHECK (status IN ('pending', 'paid', 'cancelled', 'refunded')),
    total_inr   NUMERIC(12, 2) NOT NULL CHECK (total_inr >= 0),
    idempotency_key TEXT UNIQUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE order_items (
    order_item_id SERIAL PRIMARY KEY,
    order_id      UUID NOT NULL REFERENCES orders(order_id) ON DELETE CASCADE,
    product_id    INT NOT NULL REFERENCES products(product_id),
    quantity      INT NOT NULL CHECK (quantity > 0),
    unit_price_inr NUMERIC(12, 2) NOT NULL CHECK (unit_price_inr >= 0)
);

CREATE TABLE payments (
    payment_id  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    order_id    UUID NOT NULL REFERENCES orders(order_id),
    method      TEXT NOT NULL CHECK (method IN ('cash', 'upi', 'card', 'credit')),
    amount_inr  NUMERIC(12, 2) NOT NULL CHECK (amount_inr > 0),
    status      TEXT NOT NULL CHECK (status IN ('captured', 'failed', 'refunded')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE repair_jobs (
    repair_id   SERIAL PRIMARY KEY,
    branch_id   INT NOT NULL REFERENCES branches(branch_id),
    customer_id INT NOT NULL REFERENCES customers(customer_id),
    mechanic_id INT REFERENCES employees(employee_id),
    bicycle_desc TEXT NOT NULL,
    issue_notes TEXT NOT NULL,
    status      TEXT NOT NULL CHECK (status IN ('queued', 'in_progress', 'completed', 'delivered')),
    fee_inr     NUMERIC(10, 2) NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE stock_movements (
    movement_id BIGSERIAL PRIMARY KEY,
    branch_id   INT NOT NULL REFERENCES branches(branch_id),
    product_id  INT NOT NULL REFERENCES products(product_id),
    delta       INT NOT NULL,
    reason      TEXT NOT NULL CHECK (reason IN ('sale', 'purchase', 'return', 'adjustment')),
    reference_id TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Transactional Outbox for Phase 5-12 async sync (Redis, OpenSearch, Qdrant, ClickHouse)
CREATE TABLE outbox_events (
    event_id    UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    aggregate_type TEXT NOT NULL,
    aggregate_id   TEXT NOT NULL,
    event_type     TEXT NOT NULL,
    payload        JSONB NOT NULL,
    published_at   TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_orders_customer ON orders(customer_id, created_at DESC);
CREATE INDEX idx_outbox_unpublished ON outbox_events(created_at) WHERE published_at IS NULL;
CREATE INDEX idx_products_specs_gin ON products USING GIN (specs);

-- Seed initial data
INSERT INTO branches (name, city, phone) VALUES
('Main Showroom', 'Kolkata', '+91-9000000001'),
('North Service Hub', 'Howrah', '+91-9000000002');

INSERT INTO products (sku, name, category, price_inr, specs) VALUES
('BIKE-HERO-101', 'Hero Sprint', 'Mountain', 8500.00, '{"frame_size":"18in","wheel_size":26,"gears":21,"brake":"disc"}'),
('BIKE-ATLAS-102', 'Atlas Classic', 'Road', 6500.00, '{"frame_size":"20in","wheel_size":28,"gears":1,"brake":"caliper"}'),
('BIKE-RODEO-103', 'Hercules Roadeo', 'Mountain', 9500.00, '{"frame_size":"18in","wheel_size":27.5,"gears":21,"brake":"disc"}'),
('EBIKE-EM-105', 'EMotorad X1', 'Electric', 24999.00, '{"battery":"36V 7.65Ah","motor_w":250,"range_km":35}');

INSERT INTO branch_inventory (branch_id, product_id, stock) VALUES
(1, 1, 15), (1, 2, 20), (1, 3, 10), (1, 4, 5),
(2, 1, 6),  (2, 4, 2);
