-- name: CountOrdersByStatus :many
SELECT status, COUNT(*) AS n FROM orders GROUP BY status ORDER BY status;

-- name: CountOpenOrders :one
SELECT COUNT(*) FROM orders WHERE status = 'open';

-- name: OrderStatusByID :one
SELECT status FROM orders WHERE id = ?;

-- name: MoveOrderStatus :execrows
-- Moves an order only when it is still in the status the caller saw (AD-8): 0 rows means it changed meanwhile.
UPDATE orders SET status = sqlc.arg(to_status) WHERE id = sqlc.arg(id) AND status = sqlc.arg(from_status);

-- name: GetOrder :one
-- One order with its customer, for the detail page.
SELECT o.id, o.status, o.total_cents, o.ship_to, o.placed_at, c.id AS customer_id, c.name AS customer_name, c.email AS customer_email
FROM orders o JOIN customers c ON c.id = o.customer_id
WHERE o.id = ?;

-- name: ListOrderItems :many
-- The lines of an order in the order they were entered.
SELECT i.id, i.product_id, p.sku, p.name, i.quantity, i.unit_price_cents
FROM order_items i JOIN products p ON p.id = i.product_id
WHERE i.order_id = ?
ORDER BY i.id;

-- name: ListOrderEvents :many
-- The history of an order, newest first. user_name is NULL for events nobody made (the order being placed).
SELECT e.id, e.at, e.from_status, e.to_status, u.name AS user_name
FROM order_events e LEFT JOIN users u ON u.id = e.user_id
WHERE e.order_id = ?
ORDER BY e.at DESC, e.id DESC;
