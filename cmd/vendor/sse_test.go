package main

import (
	"slices"
	"testing"

	"github.com/mind-vm/tabler-templ/cdn"
	"github.com/mind-vm/tabler-templ/htmx"
)

// TestHTMXSSEGroup checks that the group htmx-sse writes the file htmx.SSE loads.
func TestHTMXSSEGroup(t *testing.T) {
	if !slices.Contains(cdn.Groups(), "htmx-sse") {
		t.Fatalf("no group htmx-sse in %v", cdn.Groups())
	}
	cdn.Base = "/static/npm/"
	defer func() { cdn.Base = cdn.JSDelivr }()
	var urls []string
	for _, f := range cdn.Registered() {
		if f.Group == "htmx-sse" {
			for _, p := range f.Paths {
				urls = append(urls, cdn.URL(f.Package, f.Version, p))
			}
		}
	}
	if !slices.Equal(urls, []string{htmx.SSEURL()}) {
		t.Errorf("group htmx-sse writes %v, SSE loads %s", urls, htmx.SSEURL())
	}
}
