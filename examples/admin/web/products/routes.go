// Package products is the area of products. A-1 registers the empty state; A-5 builds the list, the edit
// form and "new product".
package products

import (
	"net/http"

	"github.com/mind-vm/tabler-templ/examples/admin/web/frame"
)

// Register mounts the area's routes.
func Register(mux *http.ServeMux, f *frame.Frame) {
	mux.HandleFunc("GET "+frame.PathProducts, f.Placeholder(frame.AreaProducts)) // TODO(A-5)
}
