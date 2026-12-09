-- name: CountOrdersByStatus :many
SELECT status, COUNT(*) AS n FROM orders GROUP BY status ORDER BY status;

-- name: CountOpenOrders :one
SELECT COUNT(*) FROM orders WHERE status = 'open';

-- name: OrderStatusByID :one
SELECT status FROM orders WHERE id = ?;

-- name: MoveOrderStatus :execrows
-- Moves an order only when it is still in the status the caller saw (AD-8): 0 rows means it changed meanwhile.
UPDATE orders SET status = sqlc.arg(to_status) WHERE id = sqlc.arg(id) AND status = sqlc.arg(from_status);
