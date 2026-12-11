package store

import (
	"context"
	"time"

	"github.com/mind-vm/tabler-templ/examples/admin/internal/shop"
)

var _ shop.DashboardStore = (*Store)(nil)

// Dashboard computes the figures of the start page for the day of today (hand-written: the day buckets and the
// windows are arguments, which sqlc would only repeat). Every figure comes from the orders, customers and
// products as they are now; nothing is stored aside. Times are compared as the text the driver writes
// ("2006-01-02 15:04:05", UTC), which sorts like time. Revenue leaves out cancelled and refunded orders
// (shop.OrderStatus.CountsAsRevenue), like the customer totals.
func (s *Store) Dashboard(ctx context.Context, today time.Time) (shop.Dashboard, error) {
	today = day(today)
	from := today.AddDate(0, 0, -(shop.DashboardDays - 1))
	to := today.AddDate(0, 0, 1) // exclusive
	d := shop.Dashboard{Today: today, Status: map[shop.OrderStatus]int{}}
	f := func(t time.Time) string { return t.Format(time.DateTime) }

	// revenue and orders per day, with the days that had none filled in
	byDay := map[string]shop.DayFigure{}
	rows, err := s.DB.QueryContext(ctx, `SELECT substr(placed_at, 1, 10), COUNT(*), CAST(COALESCE(SUM(total_cents), 0) AS INTEGER)
FROM orders WHERE placed_at >= ? AND placed_at < ? AND status NOT IN ('cancelled', 'refunded') GROUP BY 1`, f(from), f(to))
	if err != nil {
		return d, err
	}
	for rows.Next() {
		var key string
		var fig shop.DayFigure
		if err := rows.Scan(&key, &fig.Orders, &fig.RevenueCents); err != nil {
			rows.Close()
			return d, err
		}
		byDay[key] = fig
	}
	if err := closeRows(rows); err != nil {
		return d, err
	}
	for i := 0; i < shop.DashboardDays; i++ {
		t := from.AddDate(0, 0, i)
		fig := byDay[t.Format(time.DateOnly)]
		fig.Day = t
		d.Days = append(d.Days, fig)
	}

	// every order of the window by status
	rows, err = s.DB.QueryContext(ctx, `SELECT status, COUNT(*) FROM orders WHERE placed_at >= ? AND placed_at < ? GROUP BY status`, f(from), f(to))
	if err != nil {
		return d, err
	}
	for rows.Next() {
		var st string
		var n int
		if err := rows.Scan(&st, &n); err != nil {
			rows.Close()
			return d, err
		}
		d.Status[shop.OrderStatus(st)] = n
	}
	if err := closeRows(rows); err != nil {
		return d, err
	}

	// new customers: this window and the one before it
	prev := from.AddDate(0, 0, -shop.DashboardDays)
	if err := s.DB.QueryRowContext(ctx, `SELECT
  COALESCE(SUM(created_at >= ? AND created_at < ?), 0), COALESCE(SUM(created_at >= ? AND created_at < ?), 0)
FROM customers`, f(from), f(to), f(prev), f(from)).Scan(&d.NewCustomers, &d.PrevNewCustomers); err != nil {
		return d, err
	}

	// what waits for somebody
	if err := s.DB.QueryRowContext(ctx, `SELECT COALESCE(SUM(status = 'open'), 0), COUNT(*) FROM orders WHERE status IN ('open', 'paid')`).
		Scan(&d.OpenOrders, &d.WaitingTotal); err != nil {
		return d, err
	}
	rows, err = s.DB.QueryContext(ctx, `SELECT o.id, o.status, o.total_cents, o.placed_at, c.name
FROM orders o JOIN customers c ON c.id = o.customer_id WHERE o.status IN ('open', 'paid')
ORDER BY o.placed_at, o.id LIMIT ?`, shop.DashboardRows)
	if err != nil {
		return d, err
	}
	for rows.Next() {
		var w shop.WaitingOrder
		var st string
		if err := rows.Scan(&w.ID, &st, &w.TotalCents, &w.PlacedAt, &w.CustomerName); err != nil {
			rows.Close()
			return d, err
		}
		w.Status = shop.OrderStatus(st)
		d.Waiting = append(d.Waiting, w)
	}
	if err := closeRows(rows); err != nil {
		return d, err
	}

	// what is nearly gone
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(stock = 0), 0) FROM products WHERE stock <= ?`, shop.LowStock).
		Scan(&d.LowTotal, &d.OutTotal); err != nil {
		return d, err
	}
	rows, err = s.DB.QueryContext(ctx, `SELECT id, sku, name, stock FROM products WHERE stock <= ? ORDER BY stock, name COLLATE NOCASE, id LIMIT ?`,
		shop.LowStock, shop.DashboardRows)
	if err != nil {
		return d, err
	}
	for rows.Next() {
		var p shop.LowProduct
		if err := rows.Scan(&p.ID, &p.SKU, &p.Name, &p.Stock); err != nil {
			rows.Close()
			return d, err
		}
		d.Low = append(d.Low, p)
	}
	return d, closeRows(rows)
}

// closeRows closes rows and returns the error that ended the iteration, or the close's.
func closeRows(rows interface {
	Err() error
	Close() error
}) error {
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	return rows.Close()
}
