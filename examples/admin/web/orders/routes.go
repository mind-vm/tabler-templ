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

	// The order page and its status changes (A-4, detail.go): the status handler checks the role itself (403 for a
	// role that may change nothing or not this kind of move).
	mux.HandleFunc("GET "+frame.PathOrders+"/{id}", h.detail)
	mux.HandleFunc("POST "+frame.PathOrders+"/{id}/status", h.status)
}
