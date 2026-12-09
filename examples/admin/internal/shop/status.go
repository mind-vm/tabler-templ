// Package shop holds Kontor's rules: what an order status may become, what a role may do, what a valid
// product is, how money is read. It knows nothing about SQL or HTTP, so every rule is tested without a
// database (AD-5); internal/store implements the Store interface below on SQLite.
package shop

import (
	"context"
	"errors"
	"time"
)

// OrderStatus is where an order stands. The values are what the database stores (CHECK constraint).
type OrderStatus string

// The statuses. open -> paid | cancelled; paid -> shipped | refunded; shipped -> delivered.
const (
	StatusOpen      OrderStatus = "open"
	StatusPaid      OrderStatus = "paid"
	StatusShipped   OrderStatus = "shipped"
	StatusDelivered OrderStatus = "delivered"
	StatusCancelled OrderStatus = "cancelled"
	StatusRefunded  OrderStatus = "refunded"
)

// Statuses lists every status in the order of an order's life.
var Statuses = []OrderStatus{StatusOpen, StatusPaid, StatusShipped, StatusDelivered, StatusCancelled, StatusRefunded}

// Valid reports whether s is one of the known statuses.
func (s OrderStatus) Valid() bool {
	for _, k := range Statuses {
		if s == k {
			return true
		}
	}
	return false
}

// Next returns the statuses an order in s may move to, the forward step first. Delivered, cancelled and
// refunded are final.
func (s OrderStatus) Next() []OrderStatus {
	switch s {
	case StatusOpen:
		return []OrderStatus{StatusPaid, StatusCancelled}
	case StatusPaid:
		return []OrderStatus{StatusShipped, StatusRefunded}
	case StatusShipped:
		return []OrderStatus{StatusDelivered}
	}
	return nil
}

// CanMoveTo reports whether an order in s may become to.
func (s OrderStatus) CanMoveTo(to OrderStatus) bool {
	for _, n := range s.Next() {
		if n == to {
			return true
		}
	}
	return false
}

// Final reports whether no status follows s.
func (s OrderStatus) Final() bool { return len(s.Next()) == 0 }

// CountsAsRevenue reports whether an order in s counts towards revenue: a cancelled or refunded order does
// not (customer totals, dashboard).
func (s OrderStatus) CountsAsRevenue() bool { return s != StatusCancelled && s != StatusRefunded }

// ErrConflict is returned when an update finds the order in another status than the caller saw (AD-8:
// UPDATE ... WHERE id = ? AND status = ?). The handler answers 409.
var ErrConflict = errors.New("shop: the order changed in the meantime")

// ErrNotFound is returned when a row does not exist.
var ErrNotFound = errors.New("shop: not found")

// Store is what the handlers know of the database (SP-16). The feature PRs (A-2 .. A-7) add methods;
// internal/store implements them.
type Store interface {
	// OpenOrders counts the orders in status open, for the sidebar.
	OpenOrders(ctx context.Context) (int, error)
	// UserByEmail finds a staff account, ErrNotFound when there is none.
	UserByEmail(ctx context.Context, email string) (User, error)

	// ListOrders returns one page of the order list and the number of all orders that match (A-3).
	ListOrders(ctx context.Context, q OrderQuery) (rows []OrderRow, total int, err error)
	// MoveOrders moves the orders ids to status to for user, in one transaction, each with an event row. Only
	// orders whose status may become to (and that user's role may move) change; the rest are counted as skipped (A-3).
	MoveOrders(ctx context.Context, user User, to OrderStatus, ids []int64, at time.Time) (BulkMoveResult, error)

	// GetOrder returns an order with its lines and history, ErrNotFound when there is none (A-4).
	GetOrder(ctx context.Context, id int64) (OrderDetail, error)
	// MoveOrder moves one order from the status the caller saw to to and writes the event row, in one
	// transaction. ErrNotFound: no such order. ErrConflict: the order is no longer in from, or from may not
	// become to; nothing is written (A-4).
	MoveOrder(ctx context.Context, user User, id int64, from, to OrderStatus, at time.Time) error
}

// User is a staff account of the shop.
type User struct {
	ID    int64
	Name  string
	Email string
	Role  Role
}
