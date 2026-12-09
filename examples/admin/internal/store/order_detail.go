package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/mind-vm/tabler-templ/examples/admin/internal/shop"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/store/db"
)

// GetOrder returns the order with its lines and its history (newest event first).
func (s *Store) GetOrder(ctx context.Context, id int64) (shop.OrderDetail, error) {
	o, err := s.Q.GetOrder(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return shop.OrderDetail{}, shop.ErrNotFound
	}
	if err != nil {
		return shop.OrderDetail{}, err
	}
	d := shop.OrderDetail{
		ID: o.ID, Status: shop.OrderStatus(o.Status), TotalCents: o.TotalCents, ShipTo: o.ShipTo, PlacedAt: o.PlacedAt,
		CustomerID: o.CustomerID, CustomerName: o.CustomerName, CustomerEmail: o.CustomerEmail,
	}
	items, err := s.Q.ListOrderItems(ctx, id)
	if err != nil {
		return shop.OrderDetail{}, err
	}
	for _, i := range items {
		d.Items = append(d.Items, shop.OrderItem{ProductID: i.ProductID, SKU: i.Sku, Name: i.Name, Quantity: i.Quantity, UnitPriceCents: i.UnitPriceCents})
	}
	events, err := s.Q.ListOrderEvents(ctx, id)
	if err != nil {
		return shop.OrderDetail{}, err
	}
	for _, e := range events {
		d.Events = append(d.Events, shop.OrderEvent{At: e.At, From: shop.OrderStatus(e.FromStatus.String), To: shop.OrderStatus(e.ToStatus), Who: e.UserName.String})
	}
	return d, nil
}

// MoveOrder is the single move of the detail page. The update only applies to the status the caller saw
// (AD-8): when somebody else moved the order first, no row changes and the answer is shop.ErrConflict, with
// nothing written. The status machine is checked here too, so a forged form cannot skip a step.
func (s *Store) MoveOrder(ctx context.Context, user shop.User, id int64, from, to shop.OrderStatus, at time.Time) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	q := s.Q.WithTx(tx)
	var n int64
	if from.CanMoveTo(to) {
		if n, err = q.MoveOrderStatus(ctx, db.MoveOrderStatusParams{ToStatus: string(to), ID: id, FromStatus: string(from)}); err != nil {
			return err
		}
	}
	if n == 0 {
		if _, err := q.OrderStatusByID(ctx, id); errors.Is(err, sql.ErrNoRows) {
			return shop.ErrNotFound
		}
		return shop.ErrConflict
	}
	err = q.CreateOrderEvent(ctx, db.CreateOrderEventParams{
		OrderID: id, UserID: sql.NullInt64{Int64: user.ID, Valid: true}, At: at,
		FromStatus: sql.NullString{String: string(from), Valid: true}, ToStatus: string(to),
	})
	if err != nil {
		return fmt.Errorf("event of order %d: %w", id, err)
	}
	return tx.Commit()
}
