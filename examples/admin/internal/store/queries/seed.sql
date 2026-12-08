-- name: CreateCustomer :one
INSERT INTO customers (name, email, city, country, created_at) VALUES (?, ?, ?, ?, ?) RETURNING id;

-- name: CreateProduct :one
INSERT INTO products (sku, name, price_cents, stock, created_at) VALUES (?, ?, ?, ?, ?) RETURNING id;

-- name: CreateOrder :one
INSERT INTO orders (customer_id, status, total_cents, ship_to, placed_at) VALUES (?, ?, ?, ?, ?) RETURNING id;

-- name: CreateOrderItem :exec
INSERT INTO order_items (order_id, product_id, quantity, unit_price_cents) VALUES (?, ?, ?, ?);

-- name: CreateOrderEvent :exec
INSERT INTO order_events (order_id, user_id, at, from_status, to_status) VALUES (?, ?, ?, ?, ?);
