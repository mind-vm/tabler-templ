package shop

import "time"

// OrderDetail is one order as the detail page shows it: the header, the lines and the history.
type OrderDetail struct {
	ID            int64
	Status        OrderStatus
	TotalCents    int64
	ShipTo        string
	PlacedAt      time.Time
	CustomerID    int64
	CustomerName  string
	CustomerEmail string
	Items         []OrderItem
	Events        []OrderEvent // newest first
}

// OrderItem is one line of an order. The price is the one at the time of the order, not the product's today.
type OrderItem struct {
	ProductID      int64
	SKU, Name      string
	Quantity       int64
	UnitPriceCents int64
}

// LineCents is the line's amount.
func (i OrderItem) LineCents() int64 { return i.Quantity * i.UnitPriceCents }

// OrderEvent is one step in an order's life: the order being placed (From empty, Who empty) or a status change.
type OrderEvent struct {
	At       time.Time
	From, To OrderStatus
	Who      string // the staff member's name; empty when nobody made it
}
