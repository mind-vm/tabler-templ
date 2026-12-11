package shop

import (
	"context"
	"time"
)

// DashboardDays is how many days the charts and the "new customers" figure look back, today included.
const DashboardDays = 30

// DashboardRows is how many rows the two tables of the dashboard show.
const DashboardRows = 8

// DayFigure is one calendar day (UTC) of the orders placed that day. Orders and RevenueCents count only
// orders that bring revenue (OrderStatus.CountsAsRevenue): a cancelled or refunded order is not revenue
// (the same rule as the customer totals).
type DayFigure struct {
	Day          time.Time
	Orders       int
	RevenueCents int64
}

// WaitingOrder is an order that needs somebody: it is open (to be paid or cancelled) or paid (to be shipped).
type WaitingOrder struct {
	ID           int64
	Status       OrderStatus
	TotalCents   int64
	PlacedAt     time.Time
	CustomerName string
}

// LowProduct is a product at or below LowStock, or sold out.
type LowProduct struct {
	ID    int64
	SKU   string
	Name  string
	Stock int
}

// Dashboard is everything the start page shows, computed for one day ("today", the app's clock).
type Dashboard struct {
	Today time.Time // the day, midnight UTC
	// Days are the last DashboardDays days ending today, oldest first, a day without orders included.
	Days []DayFigure
	// Status counts every order placed in those days by its status now, cancelled and refunded included.
	Status map[OrderStatus]int
	// NewCustomers signed up in those days, and in the same number of days before.
	NewCustomers, PrevNewCustomers int
	// OpenOrders are the orders in status open; WaitingTotal counts open and paid ones (Waiting holds the
	// oldest DashboardRows of them).
	OpenOrders, WaitingTotal int
	Waiting                  []WaitingOrder
	// LowTotal counts the products at or below LowStock, OutTotal those with none left; Low lists the
	// emptiest DashboardRows.
	LowTotal, OutTotal int
	Low                []LowProduct
}

// Last2 returns the figures of today and of yesterday; zero values when Days is short.
func (d Dashboard) Last2() (today, yesterday DayFigure) {
	n := len(d.Days)
	if n > 0 {
		today = d.Days[n-1]
	}
	if n > 1 {
		yesterday = d.Days[n-2]
	}
	return
}

// Change is the change from prev to cur in percent. ok is false without a base (prev is 0): there is
// nothing to compare with, and a trend of "+infinity %" would be wrong.
func Change(cur, prev int64) (pct float64, ok bool) {
	if prev <= 0 {
		return 0, false
	}
	return float64(cur-prev) * 100 / float64(prev), true
}

// DashboardStore is what the dashboard needs of the database.
type DashboardStore interface {
	// Dashboard computes the figures for the day of today.
	Dashboard(ctx context.Context, today time.Time) (Dashboard, error)
}
