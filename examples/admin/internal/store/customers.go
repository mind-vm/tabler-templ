package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/mind-vm/tabler-templ/blocks/listpage"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/shop"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/store/db"
)

var _ shop.CustomerStore = (*Store)(nil)

// customerSearch is the text a search looks in. SQLite's lower() leaves Ä, Ö and Ü as they are, so they are
// written out first; FoldSQL then lower-cases and writes out the small ones the same way listpage.Fold does.
var customerSearch = listpage.FoldSQL(`replace(replace(replace(c.name || ' ' || c.email || ' ' || c.city, 'Ä', 'Ae'), 'Ö', 'Oe'), 'Ü', 'Ue')`)

// customerOrder maps a sort key of the list to its ORDER BY expression. The URL only ever picks a key from this
// map (listpage drops any other); the SQL is written here.
var customerOrder = map[string]string{
	shop.CustomerSortName:   "c.name COLLATE NOCASE",
	shop.CustomerSortOrders: "n_orders",
	shop.CustomerSortSpent:  "spent",
	shop.CustomerSortSince:  "c.created_at",
}

// customerWhere is the WHERE of a search: one LIKE per pattern, every one must match.
func customerWhere(patterns []string) (string, []any) {
	if len(patterns) == 0 {
		return "", nil
	}
	args := make([]any, len(patterns))
	parts := make([]string, len(patterns))
	for i, p := range patterns {
		parts[i] = customerSearch + ` LIKE ? ESCAPE '\'`
		args[i] = p
	}
	return " WHERE " + strings.Join(parts, " AND "), args
}

// CountCustomers counts the customers a search finds.
func (s *Store) CountCustomers(ctx context.Context, patterns []string) (int, error) {
	where, args := customerWhere(patterns)
	var n int
	err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM customers c`+where, args...).Scan(&n)
	return n, err
}

// Customers returns a page of the customer list. The totals come from one LEFT JOIN over the orders that bring
// revenue (not cancelled, not refunded), so a customer without any has 0 and 0 and is still listed.
func (s *Store) Customers(ctx context.Context, q shop.CustomerQuery) ([]shop.CustomerRow, error) {
	where, args := customerWhere(q.Patterns)
	order, ok := customerOrder[q.Sort]
	if !ok {
		order = customerOrder[shop.CustomerSortName]
	}
	dir := " ASC"
	if q.Desc {
		dir = " DESC"
	}
	query := `SELECT c.id, c.name, c.email, c.city, c.country, c.created_at,
	       COUNT(o.id) AS n_orders, CAST(COALESCE(SUM(o.total_cents), 0) AS INTEGER) AS spent
	FROM customers c
	LEFT JOIN orders o ON o.customer_id = c.id AND o.status NOT IN ('cancelled', 'refunded')` + where + `
	GROUP BY c.id
	ORDER BY ` + order + dir + `, c.name COLLATE NOCASE, c.id
	LIMIT ? OFFSET ?`
	rows, err := s.DB.QueryContext(ctx, query, append(args, q.Limit, q.Offset)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []shop.CustomerRow{}
	for rows.Next() {
		var r shop.CustomerRow
		if err := rows.Scan(&r.ID, &r.Name, &r.Email, &r.City, &r.Country, &r.CreatedAt, &r.Orders, &r.SpentCents); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Customer finds one customer.
func (s *Store) Customer(ctx context.Context, id int64) (shop.Customer, error) {
	c, err := s.Q.GetCustomer(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return shop.Customer{}, shop.ErrNotFound
	}
	if err != nil {
		return shop.Customer{}, err
	}
	return shop.Customer{ID: c.ID, Name: c.Name, Email: c.Email, City: c.City, Country: c.Country, CreatedAt: c.CreatedAt}, nil
}

// CustomerTotals are the figures of one customer, without cancelled and refunded orders.
func (s *Store) CustomerTotals(ctx context.Context, id int64) (shop.CustomerTotals, error) {
	t, err := s.Q.GetCustomerTotals(ctx, id)
	return shop.CustomerTotals{Orders: int(t.Orders), SpentCents: t.SpentCents}, err
}

// CountCustomerOrders counts all orders of a customer.
func (s *Store) CountCustomerOrders(ctx context.Context, id int64) (int, error) {
	n, err := s.Q.CountCustomerOrders(ctx, id)
	return int(n), err
}

// CustomerOrders returns a page of a customer's order history.
func (s *Store) CustomerOrders(ctx context.Context, id int64, sort string, offset, limit int) ([]shop.CustomerOrder, error) {
	rows, err := s.Q.ListCustomerOrders(ctx, db.ListCustomerOrdersParams{Sort: sort, CustomerID: id, Off: int64(offset), Lim: int64(limit)})
	if err != nil {
		return nil, err
	}
	out := make([]shop.CustomerOrder, len(rows))
	for i, r := range rows {
		out[i] = shop.CustomerOrder{ID: r.ID, Status: shop.OrderStatus(r.Status), TotalCents: r.TotalCents, PlacedAt: r.PlacedAt}
	}
	return out, nil
}
