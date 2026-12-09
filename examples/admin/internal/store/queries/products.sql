-- name: ProductByID :one
SELECT id, sku, name, price_cents, stock FROM products WHERE id = ?;

-- name: InsertProduct :one
INSERT INTO products (sku, name, price_cents, stock, created_at) VALUES (?, ?, ?, ?, ?) RETURNING id;

-- name: UpdateProduct :execrows
UPDATE products SET sku = ?, name = ?, price_cents = ?, stock = ? WHERE id = ?;
