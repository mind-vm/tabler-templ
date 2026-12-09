package shop

import (
	"context"
	"errors"
	"time"
)

// LowStock is the stock at or below which a product is "low": it should be ordered again. Zero is "out".
const LowStock = 10

// StockLevel is how much of a product is left, in the three steps the product list filters by.
type StockLevel string

const (
	LevelOK  StockLevel = "ok"  // more than LowStock
	LevelLow StockLevel = "low" // 1 .. LowStock
	LevelOut StockLevel = "out" // none
)

// StockLevels lists the levels, the best first.
var StockLevels = []StockLevel{LevelOK, LevelLow, LevelOut}

// LevelOf is the level of a stock count.
func LevelOf(stock int) StockLevel {
	switch {
	case stock <= 0:
		return LevelOut
	case stock <= LowStock:
		return LevelLow
	}
	return LevelOK
}

// StoredProduct is a product as the database holds it.
type StoredProduct struct {
	ID int64
	Product
}

// Level is the stock level of the product.
func (p StoredProduct) Level() StockLevel { return LevelOf(p.Stock) }

// Sort keys of the product list; a sort key from the URL is looked up in this set, never put into SQL.
const (
	ProductSortName  = "name"
	ProductSortSKU   = "sku"
	ProductSortPrice = "price"
	ProductSortStock = "stock"
)

// ProductQuery asks for one page of the product list.
type ProductQuery struct {
	Patterns []string   // LIKE patterns (listpage's Patterns): the folded name and SKU match every one
	Level    StockLevel // "" for all
	Sort     string     // one of the ProductSort keys, "" for the name
	Desc     bool
	Offset   int
	Limit    int
}

// ErrSKUTaken is returned when another product has the SKU already.
var ErrSKUTaken = errors.New("shop: the SKU belongs to another product")

// ProductStore is what the product pages need of the database (SP-16). internal/store implements it;
// web/products asserts that the frame's shop.Store has it.
type ProductStore interface {
	// Product returns one product, ErrNotFound when there is none.
	Product(ctx context.Context, id int64) (StoredProduct, error)
	// Products returns the page q asks for and the number of all products that match, regardless of paging.
	Products(ctx context.Context, q ProductQuery) ([]StoredProduct, int, error)
	// CreateProduct saves a valid product, created at at, and returns its id; ErrSKUTaken for a SKU in use.
	CreateProduct(ctx context.Context, p Product, at time.Time) (int64, error)
	// UpdateProduct changes a product; ErrNotFound when it is gone, ErrSKUTaken for a SKU in use.
	UpdateProduct(ctx context.Context, id int64, p Product) error
}
