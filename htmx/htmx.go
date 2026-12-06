// Package htmx is the kit's support for htmx (https://htmx.org): it loads htmx (Library), sets up the
// page's client (Setup: toasts, a dialog, hx-confirm/hx-prompt in a dialog, 422 handling, Tabler after swaps), and gives components a
// contract and their handlers a way to answer:
//
//   - Route defines an endpoint once; Pattern is its mux pattern, URL builds its links.
//   - ID, Target and Vals name a component instance's elements.
//   - Respond writes a fragment with its headers first (Vary, HX-Trigger, status …), and the whole page
//     for requests without htmx (FullPage); Error and Redirect answer failures and redirects.
//   - CheckRoutes and CheckSelectors are the contract tests: every route registered, every id unique and
//     every #id an hx-target or hx-include names present on the page.
//
// A search that requests as you type (hx-trigger="input changed delay:300ms, search") must not sit inside
// the element its response replaces: the swap would take the focus and the caret from the field. Put the
// field outside and bring its value in with hx-include.
//
// SSE (after Library) adds htmx's server-sent events extension.
//
// Library goes in the head. It turns off htmx's inline indicator styles, which a Content-Security-Policy
// with nonces would block, and puts the same rules into a <style> with the nonce instead.
//
//	<head> … @htmx.Library() </head>
//	<body> … @assets.Scripts() @htmx.Setup() </body>
package htmx

import (
	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/cdn"
	"github.com/mind-vm/tabler-templ/internal/csp"
	"github.com/mind-vm/tabler-templ/internal/plugin"
	"github.com/mind-vm/tabler-templ/versions"
)

// Version is the htmx version Library loads.
const Version = versions.HTMX

// LibraryURL is htmx on cdn.Base.
func LibraryURL() string { return cdn.URL("htmx.org", Version, "dist/htmx.min.js") }

const config = `<meta name="htmx-config" content='{"includeIndicatorStyles":false}'/>`

var indicator = csp.Sheet("htmx", `.htmx-indicator{opacity:0}.htmx-request .htmx-indicator,.htmx-request.htmx-indicator{opacity:1;transition:opacity .2s ease-in}`)

// Library loads htmx with the kit's configuration; put it in the head.
func Library() templ.Component {
	return templ.Join(templ.Raw(config), indicator, plugin.Script(LibraryURL()))
}

// SSEVersion is the version of htmx's SSE extension SSE loads (htmx-ext-sse 2.x goes with htmx 2.x).
const SSEVersion = versions.HTMXSSE

// SSEURL is the SSE extension on cdn.Base.
func SSEURL() string { return cdn.URL("htmx-ext-sse", SSEVersion, "dist/sse.min.js") }

// SSE loads htmx's SSE extension (server-sent events); put it in the head after Library. An element
// then opts in with hx-ext="sse":
//
//	<div hx-ext="sse" sse-connect="/events" sse-swap="message"> … </div>
//
// sse-connect opens the stream, sse-swap swaps the data of the named event into the element. The group
// "htmx-sse" of cmd/vendor writes the file for a self-hosted cdn.Base.
func SSE() templ.Component { return plugin.Script(SSEURL()) }

func init() {
	cdn.Register("htmx", "htmx.org", Version, "dist/htmx.min.js")
	cdn.Register("htmx-sse", "htmx-ext-sse", SSEVersion, "dist/sse.min.js")
}
