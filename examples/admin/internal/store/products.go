package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"github.com/mind-vm/tabler-templ/blocks/listpage"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/shop"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/store/db"
)

var _ shop.ProductStore = (*Store)(nil)

func productOf(id int64, sku, name string, price, stock int64) shop.StoredProduct {
	return shop.StoredProduct{ID: id, Product: shop.Product{SKU: sku, Name: name, PriceCents: price, Stock: int(stock)}}
}

// Product returns one product.
func (s *Store) Product(ctx context.Context, id int64) (shop.StoredProduct, error) {
	r, err := s.Q.ProductByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return shop.StoredProduct{}, shop.ErrNotFound
	}
	if err != nil {
		return shop.StoredProduct{}, err
	}
	return productOf(r.ID, r.Sku, r.Name, r.PriceCents, r.Stock), nil
}

// isSKUTaken reports whether err is the unique constraint of products.sku.
func isSKUTaken(err error) bool {
	var se *sqlite.Error
	return errors.As(err, &se) && se.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE && strings.Contains(se.Error(), "products.sku")
}

// CreateProduct saves a product.
func (s *Store) CreateProduct(ctx context.Context, p shop.Product, at time.Time) (int64, error) {
	id, err := s.Q.InsertProduct(ctx, db.InsertProductParams{Sku: p.SKU, Name: p.Name, PriceCents: p.PriceCents, Stock: int64(p.Stock), CreatedAt: at.UTC()})
	if isSKUTaken(err) {
		return 0, shop.ErrSKUTaken
	}
	return id, err
}

// UpdateProduct changes a product.
func (s *Store) UpdateProduct(ctx context.Context, id int64, p shop.Product) error {
	n, err := s.Q.UpdateProduct(ctx, db.UpdateProductParams{Sku: p.SKU, Name: p.Name, PriceCents: p.PriceCents, Stock: int64(p.Stock), ID: id})
	if isSKUTaken(err) {
		return shop.ErrSKUTaken
	}
	if err != nil {
		return err
	}
	if n == 0 {
		return shop.ErrNotFound
	}
	return nil
}

// productOrder maps a sort key of the list to its ORDER BY expression. The URL only ever contributes a key to
// look up here (GS-51): the SQL below is written by the app.
var productOrder = map[string]string{
	shop.ProductSortName:  "lower(name)",
	shop.ProductSortSKU:   "sku",
	shop.ProductSortPrice: "price_cents",
	shop.ProductSortStock: "stock",
}

// productSearched is the text a search word must occur in: name and SKU, folded like listpage.Fold. SQLite's
// lower() knows ASCII only, so the capital umlauts are lowered first.
var productSearched = listpage.FoldSQL(`replace(replace(replace(name, 'Ä', 'ä'), 'Ö', 'ö'), 'Ü', 'ü') || ' ' || sku`)

// stockWhere is the condition of a stock level; the levels' limits are shop.LowStock and zero.
func stockWhere(l shop.StockLevel) string {
	switch l {
	case shop.LevelOut:
		return "stock <= 0"
	case shop.LevelLow:
		return fmt.Sprintf("stock > 0 AND stock <= %d", shop.LowStock)
	case shop.LevelOK:
		return fmt.Sprintf("stock > %d", shop.LowStock)
	}
	return "1"
}

// Products returns one page of the product list (hand-written: search, filter and sort change per request,
// AD-11) and the number of all products that match.
func (s *Store) Products(ctx context.Context, q shop.ProductQuery) ([]shop.StoredProduct, int, error) {
	where := []string{stockWhere(q.Level)}
	var args []any
	for _, p := range q.Patterns {
		where = append(where, productSearched+` LIKE ? ESCAPE '\'`)
		args = append(args, p)
	}
	cond := strings.Join(where, " AND ")

	var total int
	if err := s.DB.QueryRowContext(ctx, "SELECT COUNT(*) FROM products WHERE "+cond, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	order := "lower(name)"
	if expr, ok := productOrder[q.Sort]; ok {
		order = expr
	}
	if q.Desc {
		order += " DESC"
	}
	limit := q.Limit
	if limit <= 0 {
		limit = listpage.DefaultPageSize
	}
	rows, err := s.DB.QueryContext(ctx,
		"SELECT id, sku, name, price_cents, stock FROM products WHERE "+cond+" ORDER BY "+order+", id LIMIT ? OFFSET ?",
		append(args, limit, max(q.Offset, 0))...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []shop.StoredProduct{}
	for rows.Next() {
		var (
			id, price, stock int64
			sku, name        string
		)
		if err := rows.Scan(&id, &sku, &name, &price, &stock); err != nil {
			return nil, 0, err
		}
		out = append(out, productOf(id, sku, name, price, stock))
	}
	return out, total, rows.Err()
}
