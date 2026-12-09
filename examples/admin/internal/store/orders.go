package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mind-vm/tabler-templ/blocks/listpage"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/shop"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/store/db"
)

// MaxSearchWords bounds the words of a search: more are ignored, so a long query cannot build an endless statement.
const MaxSearchWords = 8

// orderSorts is the allow-list of the order list: the sort keys of its columns and the SQL they stand for.
// The URL supplies a key; SQL comes only from here (listpage.List.OrderSQL).
var orderSorts = map[string]string{
	shop.OrderSortDate:     "o.placed_at",
	shop.OrderSortTotal:    "o.total_cents",
	shop.OrderSortCustomer: "c.name COLLATE NOCASE",
}

// orderText is what the search looks in: the number as shown ("#1042"), the customer and the e-mail address.
const orderText = `'#' || o.id || ' ' || c.name || ' ' || c.email`

// foldSQL is listpage.FoldSQL for SQLite. SQLite's lower() only knows ASCII, so a capital umlaut ("Übel") is
// written out first, or "uebel" would not find it.
func foldSQL(expr string) string {
	return listpage.FoldSQL(`replace(replace(replace(` + expr + `, 'Ä', 'ae'), 'Ö', 'oe'), 'Ü', 'ue')`)
}

// ListOrders returns one page of orders with their customers and the number of all that match: the search, the
// filters, the order and the window are in one statement, with every value as an argument.
func (s *Store) ListOrders(ctx context.Context, q shop.OrderQuery) ([]shop.OrderRow, int, error) {
	var where []string
	var args []any
	patterns := q.Patterns
	if len(patterns) > MaxSearchWords {
		patterns = patterns[:MaxSearchWords]
	}
	for _, p := range patterns {
		where = append(where, foldSQL(orderText)+` LIKE ? ESCAPE '\'`)
		args = append(args, p)
	}
	if q.Status != "" {
		where = append(where, `o.status = ?`)
		args = append(args, string(q.Status))
	}
	if !q.Since.IsZero() {
		where = append(where, `o.placed_at >= ?`)
		args = append(args, q.Since.UTC().Format(time.DateTime))
	}
	stmt := `SELECT o.id, o.status, o.total_cents, o.placed_at, c.id, c.name, c.email, count(*) OVER ()
FROM orders o JOIN customers c ON c.id = o.customer_id`
	if len(where) > 0 {
		stmt += ` WHERE ` + strings.Join(where, ` AND `)
	}
	order := "o.id DESC"
	if q.OrderBy != nil {
		if o := q.OrderBy(orderSorts, "o.id DESC"); o != "" {
			order = o
		}
	}
	stmt += ` ORDER BY ` + order + ` LIMIT ? OFFSET ?`
	args = append(args, q.Limit, q.Offset)

	rs, err := s.DB.QueryContext(ctx, stmt, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rs.Close()
	var rows []shop.OrderRow
	total := 0
	for rs.Next() {
		var r shop.OrderRow
		var status string
		if err := rs.Scan(&r.ID, &status, &r.TotalCents, &r.PlacedAt, &r.CustomerID, &r.CustomerName, &r.CustomerEmail, &total); err != nil {
			return nil, 0, err
		}
		r.Status = shop.OrderStatus(status)
		rows = append(rows, r)
	}
	return rows, total, rs.Err()
}

// MoveOrders moves each order of ids to status to, if its current status may become to and the user's role may
// make that move, and writes the event row (who, when, from -> to) with it. All in one transaction: either every
// move and its event are there, or none. An order that is not in a status that allows the move, that changed
// meanwhile (the update only applies to the status read) or does not exist is skipped.
func (s *Store) MoveOrders(ctx context.Context, user shop.User, to shop.OrderStatus, ids []int64, at time.Time) (shop.BulkMoveResult, error) {
	var res shop.BulkMoveResult
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	q := s.Q.WithTx(tx)
	seen := map[int64]bool{}
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		cur, err := q.OrderStatusByID(ctx, id)
		if errors.Is(err, sql.ErrNoRows) {
			res.Skipped++
			continue
		}
		if err != nil {
			return shop.BulkMoveResult{}, err
		}
		from := shop.OrderStatus(cur)
		if !user.Role.CanMove(from, to) {
			res.Skipped++
			continue
		}
		n, err := q.MoveOrderStatus(ctx, db.MoveOrderStatusParams{ToStatus: string(to), ID: id, FromStatus: cur})
		if err != nil {
			return shop.BulkMoveResult{}, err
		}
		if n == 0 {
			res.Skipped++
			continue
		}
		err = q.CreateOrderEvent(ctx, db.CreateOrderEventParams{
			OrderID: id, UserID: sql.NullInt64{Int64: user.ID, Valid: true}, At: at,
			FromStatus: sql.NullString{String: cur, Valid: true}, ToStatus: string(to),
		})
		if err != nil {
			return shop.BulkMoveResult{}, fmt.Errorf("event of order %d: %w", id, err)
		}
		res.Moved++
	}
	if err := tx.Commit(); err != nil {
		return shop.BulkMoveResult{}, err
	}
	return res, nil
}
