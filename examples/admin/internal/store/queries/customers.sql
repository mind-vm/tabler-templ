-- name: GetCustomer :one
SELECT id, name, email, city, country, created_at FROM customers WHERE id = ?;

-- Totals count the orders that bring revenue, not the cancelled and the refunded ones
-- (shop.OrderStatus.CountsAsRevenue); the list of customers in internal/store/customers.go says the same.
-- name: GetCustomerTotals :one
SELECT COUNT(*) AS orders, CAST(COALESCE(SUM(total_cents), 0) AS INTEGER) AS spent_cents
FROM orders
WHERE customer_id = ? AND status NOT IN ('cancelled', 'refunded');

-- name: CountCustomerOrders :one
SELECT COUNT(*) FROM orders WHERE customer_id = ?;

-- The customer's history: every order, whatever its status. sort is "placed", "total" or "-total"
-- (listpage.List.SortValue); anything else gives the newest first. The sort sits in a derived table because
-- sqlc does not take a parameter inside ORDER BY.
-- name: ListCustomerOrders :many
SELECT o.id, o.status, o.total_cents, o.placed_at
FROM orders o
JOIN (SELECT CAST(@sort AS TEXT) AS sort) s
WHERE o.customer_id = @customer_id
ORDER BY
    CASE WHEN s.sort = 'placed' THEN o.placed_at END ASC,
    CASE WHEN s.sort = 'total' THEN o.total_cents END ASC,
    CASE WHEN s.sort = '-total' THEN o.total_cents END DESC,
    o.placed_at DESC, o.id DESC
LIMIT @lim OFFSET @off;
