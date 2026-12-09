package shop

import (
	"context"
	"time"
)

// Customer is a person who orders from the shop.
type Customer struct {
	ID        int64
	Name      string
	Email     string
	City      string
	Country   string
	CreatedAt time.Time
}

// CustomerTotals are the figures of one customer. They count the orders that bring revenue, which is every
// status but cancelled and refunded (OrderStatus.CountsAsRevenue): an order that was cancelled or paid back is
// not something the customer "spent".
type CustomerTotals struct {
	Orders     int
	SpentCents int64
}

// Average is the average order value in cents, 0 for a customer without orders.
func (t CustomerTotals) Average() int64 {
	if t.Orders == 0 {
		return 0
	}
	return t.SpentCents / int64(t.Orders)
}

// CustomerRow is a customer in the list, with their totals.
type CustomerRow struct {
	Customer
	CustomerTotals
}

// Sort keys of the customer list; the store maps them to columns (an unknown key sorts by name).
const (
	CustomerSortName   = "name"
	CustomerSortOrders = "orders"
	CustomerSortSpent  = "spent"
	CustomerSortSince  = "since"
)

// CustomerQuery is one page of the customer list.
type CustomerQuery struct {
	// Patterns are LIKE patterns (listpage.LikePattern, ESCAPE '\'): a customer matches when name, e-mail address
	// and city, folded like listpage.Fold, are LIKE every one of them.
	Patterns []string
	Sort     string // a CustomerSort key
	Desc     bool
	Offset   int
	Limit    int
}

// Sort keys of a customer's order history.
const (
	CustomerOrderSortPlaced = "placed"
	CustomerOrderSortTotal  = "total"
)

// CustomerOrder is a line of a customer's order history.
type CustomerOrder struct {
	ID         int64
	Status     OrderStatus
	TotalCents int64
	PlacedAt   time.Time
}

// CustomerStore is what the pages of customers need (A-6). The store implements it next to Store.
type CustomerStore interface {
	// CountCustomers is the number of customers that match the patterns.
	CountCustomers(ctx context.Context, patterns []string) (int, error)
	// Customers returns one page of the list, with totals.
	Customers(ctx context.Context, q CustomerQuery) ([]CustomerRow, error)
	// Customer finds one customer, ErrNotFound when there is none.
	Customer(ctx context.Context, id int64) (Customer, error)
	// CustomerTotals are the figures of one customer.
	CustomerTotals(ctx context.Context, id int64) (CustomerTotals, error)
	// CountCustomerOrders is the number of all orders of a customer, whatever their status.
	CountCustomerOrders(ctx context.Context, id int64) (int, error)
	// CustomerOrders returns one page of a customer's history; sort is "placed", "total" or "-total", newest
	// first when it is anything else.
	CustomerOrders(ctx context.Context, id int64, sort string, offset, limit int) ([]CustomerOrder, error)
}
