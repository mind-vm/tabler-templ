// Package orders is the area of orders: the list with search, filters, sort and bulk status changes
// (list.go, list.templ, texts.go; A-3) and, in separate files of this package, the detail page with status
// changes and history (detail*.go; A-4).
package orders

import (
	"net/http"

	"github.com/mind-vm/tabler-templ/examples/admin/web/frame"
)

// Register mounts the area's routes.
func Register(mux *http.ServeMux, f *frame.Frame) {
	h := &handler{f: f}
	mux.HandleFunc("GET "+frame.PathOrders, h.list)
	// The bulk form posts here. Whoever may do none of the actions gets 403 (the handler checks the role of the
	// action asked for; the buttons a role may not use are not shown, which is a courtesy).
	mux.HandleFunc("POST "+PathBulk, h.bulk)

	// Hook for A-4: the detail page is "GET /orders/{id}" (the list links to it with OrderPath) and its status
	// changes "POST /orders/{id}/status" go through f.Require / f.Allow with shop.ActionFor(to). Register them
	// here, handlers in detail*.go of this package.
	//
	//	mux.HandleFunc("GET "+frame.PathOrders+"/{id}", h.detail)
}
