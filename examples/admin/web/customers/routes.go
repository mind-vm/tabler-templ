// Package customers is the area of customers: the list with search, sort and totals, and the detail page with
// the customer's data, their figures and the history of their orders. Both lists are listpage lists over the
// database (no rows are held in memory): search, sort and page live in the URL, and the history has its own
// parameters (opage, osort), so the two never touch each other's state.
//
// The totals leave out cancelled and refunded orders (shop.OrderStatus.CountsAsRevenue); the history lists every
// order with its status.
package customers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/mind-vm/tabler-templ/blocks/listpage"
	"github.com/mind-vm/tabler-templ/blocks/shell"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/shop"
	"github.com/mind-vm/tabler-templ/examples/admin/web/frame"
)

const (
	listPageSize    = 25
	historyPageSize = 10
)

// Register mounts the area's routes. The frame's store must also be a shop.CustomerStore (internal/store's is).
func Register(mux *http.ServeMux, f *frame.Frame) {
	src, ok := f.Store.(shop.CustomerStore)
	if !ok {
		panic("customers: the store does not implement shop.CustomerStore")
	}
	h := &handler{f: f, src: src}
	mux.HandleFunc("GET "+frame.PathCustomers, h.list)
	mux.HandleFunc("GET "+frame.PathCustomers+"/{id}", h.detail)
}

type handler struct {
	f   *frame.Frame
	src shop.CustomerStore
}

// customerHref is the address of a customer's page.
func customerHref(id int64) string { return frame.PathCustomers + "/" + strconv.FormatInt(id, 10) }

// orderNo is how an order is called on the page: its number with a hash.
func orderNo(id int64) string { return "#" + strconv.FormatInt(id, 10) }

// orderHref is the address of an order's page (A-4).
func orderHref(id int64) string { return frame.PathOrders + "/" + strconv.FormatInt(id, 10) }

// list is GET /customers: search over name, e-mail and city, sort by customer, orders, revenue or since, 25 a page.
func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	t := tx(ctx)
	l := listpage.New(r, listpage.Config{
		ID:          "customers",
		Placeholder: t.Search,
		PageSize:    listPageSize,
		DefaultSort: shop.CustomerSortName,
		Columns: []listpage.Column{
			{Key: shop.CustomerSortName, Label: t.Cols.Customer, Sort: true},
			{Key: "city", Label: t.Cols.City, Hide: "md"},
			{Key: shop.CustomerSortOrders, Label: t.Cols.Orders, Sort: true, DescFirst: true, Num: true},
			{Key: shop.CustomerSortSpent, Label: t.Cols.Spent, Sort: true, DescFirst: true, Num: true},
			{Key: shop.CustomerSortSince, Label: t.Cols.Since, Sort: true, DescFirst: true, Hide: "lg"},
		},
	})
	patterns := l.Patterns()
	n, err := h.src.CountCustomers(ctx, patterns)
	if err != nil {
		h.f.ServerError(w, r, err)
		return
	}
	l.SetTotal(n) // a page beyond the last becomes the last
	offset, limit := l.Window()
	rows, err := h.src.Customers(ctx, shop.CustomerQuery{Patterns: patterns, Sort: l.Sort, Desc: l.Desc, Offset: offset, Limit: limit})
	if err != nil {
		h.f.ServerError(w, r, err)
		return
	}
	h.f.Render(w, r, 0, frame.Page{
		Area:    frame.AreaCustomers,
		Heading: t.Heading,
		Crumbs:  []shell.Crumb{{Text: t.Heading}},
	}, listView(l, rows))
}

// detail is GET /customers/{id}: the customer, their figures and a page of their orders.
func (h *handler) detail(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		h.f.NotFound(w, r)
		return
	}
	c, err := h.src.Customer(ctx, id)
	if errors.Is(err, shop.ErrNotFound) {
		h.f.NotFound(w, r)
		return
	}
	if err != nil {
		h.f.ServerError(w, r, err)
		return
	}
	t := tx(ctx)
	totals, err := h.src.CustomerTotals(ctx, id)
	if err != nil {
		h.f.ServerError(w, r, err)
		return
	}
	// The history is a list of its own: its parameters (opage, osort) are not the customer list's (page, sort),
	// and every other parameter of the request is carried along by its links.
	l := listpage.New(r, listpage.Config{
		ID:          "customer-orders",
		PageSize:    historyPageSize,
		PageParam:   "opage",
		SortParam:   "osort",
		QueryParam:  "oq",
		SizeParam:   "osize",
		DefaultSort: "-" + shop.CustomerOrderSortPlaced,
		Columns: []listpage.Column{
			{Key: "order", Label: t.History.Cols.Order},
			{Key: shop.CustomerOrderSortPlaced, Label: t.History.Cols.Placed, Sort: true, DescFirst: true},
			{Key: "status", Label: t.History.Cols.Status},
			{Key: shop.CustomerOrderSortTotal, Label: t.History.Cols.Total, Sort: true, DescFirst: true, Num: true},
		},
	})
	n, err := h.src.CountCustomerOrders(ctx, id)
	if err != nil {
		h.f.ServerError(w, r, err)
		return
	}
	l.SetTotal(n)
	offset, limit := l.Window()
	orders, err := h.src.CustomerOrders(ctx, id, l.SortValue(), offset, limit)
	if err != nil {
		h.f.ServerError(w, r, err)
		return
	}
	h.f.Render(w, r, 0, frame.Page{
		Area:    frame.AreaCustomers,
		Title:   c.Name,
		Heading: c.Name,
		Crumbs:  []shell.Crumb{{Text: t.Heading, Href: frame.PathCustomers}, {Text: c.Name}},
	}, detailView(c, totals, l, orders))
}
