// Package customers is the area of customers. A-1 registers the empty state; A-6 builds the list with totals
// and the detail page with the order history.
package customers

import (
	"net/http"

	"github.com/mind-vm/tabler-templ/examples/admin/web/frame"
)

// Register mounts the area's routes.
func Register(mux *http.ServeMux, f *frame.Frame) {
	mux.HandleFunc("GET "+frame.PathCustomers, f.Placeholder(frame.AreaCustomers)) // TODO(A-6)
}
