// Command demo rebuilds the Tabler preview (preview.tabler.io) page by page with this module's
// components and blocks. The index lists every preview page; rebuilt pages are linked, open ones grey.
//
//	go run ./cmd/demo -addr :8080
package main

import (
	"encoding/json"
	"flag"
	"log"
	"maps"
	"net/http"
	"os"
	"slices"
	"strings"

	"github.com/mind-vm/tabler-templ/cdn"
	"github.com/mind-vm/tabler-templ/compress"
	"github.com/mind-vm/tabler-templ/examples/copilot"
	"github.com/mind-vm/tabler-templ/examples/crud"
	mcpappdemo "github.com/mind-vm/tabler-templ/examples/mcpapp"
	"github.com/mind-vm/tabler-templ/examples/reference"
	"github.com/mind-vm/tabler-templ/mcpapp"

	"github.com/mind-vm/tabler-templ/versions"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/internal/catalog"
	"github.com/mind-vm/tabler-templ/meta"
)

// Tabler's CSS and JS and the icon font come from a CDN; the module itself ships none of them.
const (
	tablerVersion = versions.Tabler
	iconsVersion  = versions.Icons
)

// pages maps a preview page name to its rebuild. Keep catalog.Pages' Status in step with it.
// It is filled in init: the pages' menus link to the rebuilt pages, so they refer to the map.
var pages map[string]templ.Component

func init() {
	pages = map[string]templ.Component{
		"error-404":                error404Page(),
		"error-500":                error500Page(),
		"error-maintenance":        maintenancePage(),
		"page-loader":              pageLoaderPage(),
		"sign-in-cover":            signInCoverPage(),
		"sign-in-illustration":     signInIllustrationPage(),
		"sign-in-link":             signInLinkPage(),
		"sign-up":                  signUpPage(),
		"forgot-password":          forgotPasswordPage(),
		"auth-lock":                authLockPage(),
		"2-step-verification":      twoStepPage(),
		"2-step-verification-code": twoStepCodePage(),
		"trial-ended":              trialEndedPage(),
		"onboarding":               onboardingPage(),
		"alerts":                   alertsPage(),
		"avatars":                  avatarsPage(),
		"badges":                   badgesPage(),
		"buttons":                  buttonsPage(),
		"dropdowns":                dropdownsPage(),
		"empty":                    emptyPage(),
		"number-input":             numberInputPage(),
		"offcanvas":                offcanvasPage(),
		"tabs":                     tabsPage(),
		"toasts":                   toastsPage(),
		"modals":                   modalsPage(),
		"pagination":               paginationPage(),
		"password-strength":        passwordStrengthPage(),
		"progress":                 progressPage(),
		"sign-in":                  signInPage(),
		"steps":                    stepsPage(),
	}
	for _, batch := range []map[string]templ.Component{batchAPages(), batchBPages(), batchCPages(), batchDPages(), batchEPages(), batchFPages(), batchGPages(), batchHPages(), chartsPages(), appsAPages(), appsBPages(), appsCPages(), appsDPages(), plugin1Pages(), plugin2Pages(), marketingPages()} {
		for k, v := range batch {
			pages[k] = v
		}
	}
	for name := range layoutVariants {
		pages[name] = layoutPage(name)
	}
}

// vendorDir is the folder of -vendor.
var vendorDir string

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /{$}", templ.Handler(index()))
	// No icon of its own: answer the browser's request quietly instead of with a 404 in the console.
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	// pages.json lists the rebuilt pages, for the screenshot script.
	mux.HandleFunc("GET /pages.json", func(w http.ResponseWriter, r *http.Request) {
		names := slices.Sorted(maps.Keys(pages))
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(names)
	})
	themesRoutes(mux)
	landingRoutes(mux)
	assistantRoutes(mux)
	assistantPartsRoutes(mux)
	assistantLiveRoutes(mux)
	enterpriseRoutes(mux)
	crud.Register(mux)
	copilot.Register(mux)
	mcpappdemo.Register(mux)
	reference.Register(mux)
	motionRoutes(mux)
	flowitRoutes(mux)
	gameRoutes(mux)
	soundRoutes(mux)
	commandRoutes(mux)
	comboboxRoutes(mux)
	apikeysRoutes(mux)
	formRowsRoutes(mux)
	topologyRoutes(mux)
	if vendorDir != "" {
		mux.Handle("GET /npm/", http.StripPrefix("/npm/", http.FileServer(http.Dir(vendorDir))))
	}
	mux.HandleFunc("GET /{name...}", func(w http.ResponseWriter, r *http.Request) {
		c, ok := pages[strings.TrimSuffix(r.PathValue("name"), ".html")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		templ.Handler(c).ServeHTTP(w, r)
	})
	// Site-wide metadata; pages add their own layer (package meta).
	site := meta.Middleware(meta.Page{
		TitleTemplate: "%s · tabler-templ",
		Description:   "Tabler components for Go and templ, server-rendered, with no build step.",
		OpenGraph:     meta.OpenGraph{SiteName: "tabler-templ", Type: "website"},
	})
	return compress.Handler(withLocale(site(mux)))
}

func main() {
	addr := flag.String("addr", "localhost:8080", "listen address")
	vendored := flag.String("vendor", "", "serve Tabler and the plugins from this folder (made by cmd/vendor) instead of jsDelivr")
	bundle := flag.String("static", "", "inline Tabler into the MCP App resource from this folder (made by cmd/static) instead of linking jsDelivr")
	flag.Parse()
	if *bundle != "" {
		mcpapp.UseBundle(os.DirFS(*bundle))
	}
	if *vendored != "" {
		cdn.Base = "/npm/"
		vendorDir = *vendored
	}
	log.Printf("tabler-templ demo on http://%s (%d of %d preview pages)", *addr, len(pages), len(catalog.Pages))
	log.Fatal(http.ListenAndServe(*addr, handler()))
}
