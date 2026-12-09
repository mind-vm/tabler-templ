package shop

import "time"

// Sort keys of the order list (the ?sort= values of its sortable columns). The store maps them to columns.
const (
	OrderSortDate     = "date"
	OrderSortTotal    = "total"
	OrderSortCustomer = "customer"
)

// OrderQuery is what the order list asks the store for: the words of the search, the filters, the order and the
// window of the page. Nothing in it is SQL; the store owns the columns.
type OrderQuery struct {
	// Patterns are the search words as LIKE patterns, already folded (listpage.List.Patterns): an order matches
	// when its number, customer name and e-mail together match every one.
	Patterns []string
	Status   OrderStatus // "" for all
	Since    time.Time   // only orders placed at or after this time; the zero time for any
	// OrderBy turns the list's sort into an ORDER BY expression from the store's allow-list of columns
	// (listpage.List.OrderSQL): the URL contributes only a key to look up, never SQL.
	OrderBy       func(allow map[string]string, tiebreak ...string) string
	Offset, Limit int
}

// OrderRow is one line of the order list.
type OrderRow struct {
	ID            int64
	Status        OrderStatus
	TotalCents    int64
	PlacedAt      time.Time
	CustomerID    int64
	CustomerName  string
	CustomerEmail string
}

// BulkMoveResult says what a bulk status change did: how many orders moved and how many were left as they were
// (the status did not allow the move, the order changed meanwhile or does not exist).
type BulkMoveResult struct {
	Moved, Skipped int
}
