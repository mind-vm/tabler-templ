// Package orders is the area of orders. A-1 registers the empty state; A-3 builds the list with filters and
// bulk actions (list*.go), A-4 the detail page with status changes and history (detail*.go).
package orders

import (
	"net/http"

	"github.com/mind-vm/tabler-templ/examples/admin/web/frame"
)

// Register mounts the area's routes.
func Register(mux *http.ServeMux, f *frame.Frame) {
	mux.HandleFunc("GET "+frame.PathOrders, f.Placeholder(frame.AreaOrders)) // TODO(A-3)
}
