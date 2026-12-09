// Package dashboard is the start page of Kontor. A-1 registers the empty state of the area; A-7 builds the page
// (figures, charts, the two tables) in this package.
package dashboard

import (
	"net/http"

	"github.com/mind-vm/tabler-templ/examples/admin/web/frame"
)

// Register mounts the area's routes.
func Register(mux *http.ServeMux, f *frame.Frame) {
	mux.HandleFunc("GET "+frame.PathDashboard+"{$}", f.Placeholder(frame.AreaDashboard)) // TODO(A-7)
}
