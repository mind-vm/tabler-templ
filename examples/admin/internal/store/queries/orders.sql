-- name: CountOrdersByStatus :many
SELECT status, COUNT(*) AS n FROM orders GROUP BY status ORDER BY status;

-- name: CountOpenOrders :one
SELECT COUNT(*) FROM orders WHERE status = 'open';
