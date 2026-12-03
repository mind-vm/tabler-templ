package tablertempl_test

import (
	"context"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/blocks/detail"
	"github.com/mind-vm/tabler-templ/blocks/rowedit"
	"github.com/mind-vm/tabler-templ/blocks/sidepanel"
	"github.com/mind-vm/tabler-templ/internal/plugin"
	"github.com/mind-vm/tabler-templ/sidebar"
	"github.com/mind-vm/tabler-templ/upload"
)

// The scripts of detail, rowedit, upload, sidepanel and sidebar may be rendered in the page and again in
// swapped content (a new render, in another request): each guards its document-level code with
// window.kitInit, so a listener on document is added once per page.
func TestScriptsAreGuardedPerPage(t *testing.T) {
	scripts := map[string]templ.Component{
		"detail":    detail.Script(detail.ScriptConfig{}),
		"rowedit":   rowedit.Script(),
		"upload":    upload.Script(),
		"sidepanel": sidepanel.Script(),
		"sidebar":   sidebar.Script(),
	}
	for name, c := range scripts {
		t.Run(name, func(t *testing.T) {
			// Two renders = the page and a swapped response; each renders the script (once per render).
			for i := 0; i < 2; i++ {
				ctx := templ.WithNonce(templ.InitializeContext(context.Background()), "n1")
				h := render(t, ctx, c)
				assert.Equal(t, 1, strings.Count(h, `if (k["once:`+name+`"]) return;`), "document code guarded by name")
				assert.Contains(t, h, `window.kitInit`)
				assert.Contains(t, h, `<script nonce="n1">`)
				if strings.Contains(h, "htmx:afterSettle") {
					assert.Equal(t, 1, strings.Count(h, `if (k["start:`+name+`"]) return;`), "setup listener guarded by name")
				}
			}
		})
	}
}

// Within one render the script appears once, however often it is called.
func TestScriptsOncePerRender(t *testing.T) {
	ctx := templ.InitializeContext(context.Background())
	h := render(t, ctx, templ.Join(rowedit.Script(), rowedit.Script(), upload.Script(), upload.Script()))
	assert.Equal(t, 1, strings.Count(h, `k["once:rowedit"]) return`))
	assert.Equal(t, 1, strings.Count(h, `k["once:upload"]) return`))
	assert.Equal(t, 1, strings.Count(h, `k["start:upload"]) return`))
}

// Document-level listeners sit inside plugin.Once, never loose in a script of the package.
func TestDocumentListenersAreInsideOnce(t *testing.T) {
	ctx := templ.InitializeContext(context.Background())
	for name, c := range map[string]templ.Component{"rowedit": rowedit.Script(), "sidebar": sidebar.Script(), "upload": upload.Script(), "detail": detail.Script(detail.ScriptConfig{}), "sidepanel": sidepanel.Script()} {
		h := render(t, ctx, c)
		for _, s := range regexp.MustCompile(`(?s)<script[^>]*>.*?</script>`).FindAllString(h, -1) {
			if strings.Contains(s, "document.addEventListener(") && !strings.Contains(s, "window.kitInit") {
				t.Errorf("%s: a script with document listeners and no guard: %.80s", name, s)
			}
		}
	}
}

// The state of a failed save is data: no executable script in a region that htmx swaps.
func TestDetailStateIsDataOnly(t *testing.T) {
	h := render(t, templ.WithNonce(context.Background(), "n1"), detail.StateScript(detail.State{ID: "dialog-x", Error: "Nein", Values: url.Values{"a": {"<b>"}}}))
	require.True(t, strings.HasPrefix(h, `<script type="application/json" data-kit-dialog-state>`), h)
	assert.NotContains(t, h, "nonce")
	assert.NotContains(t, h, "window[")
	assert.Equal(t, 1, strings.Count(h, "<script"))
}

func TestPluginOnceAndStart(t *testing.T) {
	ctx := templ.WithNonce(templ.InitializeContext(context.Background()), "nn")
	h := render(t, ctx, templ.Join(plugin.Once("a", "x();"), plugin.Once("a", "x();"), plugin.Once("b", "y();"), plugin.Start("c", "function (r) {}"), plugin.Start("c", "function (r) {}")))
	assert.Equal(t, 1, strings.Count(h, "x();"))
	assert.Equal(t, 1, strings.Count(h, "y();"))
	assert.Equal(t, 1, strings.Count(h, "htmx:afterSettle"))
	assert.Equal(t, 3, strings.Count(h, `<script nonce="nn">`))
	assert.Contains(t, h, `if (k["once:a"]) return;`)
	assert.Contains(t, h, `if (k["start:c"]) return;`)
	// A name cannot end the script.
	h = render(t, templ.InitializeContext(context.Background()), plugin.Once("</script><b>", "z();"))
	assert.Equal(t, 1, strings.Count(h, "</script>"))
}
