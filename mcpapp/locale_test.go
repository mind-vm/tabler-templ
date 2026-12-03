package mcpapp

import (
	"context"
	"strings"
	"testing"

	"github.com/mind-vm/tabler-templ/locale"
)

func TestBridgeCarriesTheHostContext(t *testing.T) {
	html := page(t, context.Background(), Props{Title: "x"})
	// The bridge sends the host's context in the _meta of every tools/call, under the key Context reads.
	for _, want := range []string{`data-host-key="` + MetaHost + `"`, "hostMeta", "p._meta = m", "context.locale", "context.theme", "context.timeZone"} {
		if !strings.Contains(html, want) {
			t.Errorf("document lacks %q", want)
		}
	}
	// The theme is applied in the view.
	if !strings.Contains(html, "setAttribute('data-bs-theme', c.theme)") {
		t.Error("the bridge does not apply the host's theme")
	}
	if strings.Contains(html, "data-refresh") {
		t.Error("the bridge refreshes without Props.RefreshOnLocale")
	}
	if !strings.Contains(html, `data-error="Error"`) {
		t.Error("English alert text missing")
	}
}

func TestRefreshOnLocale(t *testing.T) {
	html := page(t, context.Background(), Props{Title: "x", RefreshOnLocale: "refresh_orders"})
	if !strings.Contains(html, `data-refresh="refresh_orders"`) {
		t.Errorf("no refresh tool in the bridge's script:\n%s", html)
	}
	// The refresh runs after the first result and when the host's language changes, with the arguments of
	// the call that opened the view, and not when the language is the document's.
	for _, want := range []string{"toolArgs = params.arguments", "hasResult = true; refresh()", "host-context', context); refresh()", "call(refreshTool, toolArgs)", "renderedLang"} {
		if !strings.Contains(html, want) {
			t.Errorf("bridge lacks %q", want)
		}
	}
	html = page(t, context.Background(), Props{Title: "x", RefreshOnLocale: `a"b`})
	if !strings.Contains(html, `data-refresh="a&#34;b"`) {
		t.Error("the tool's name is not escaped")
	}
}

func TestBridgeTextsFollowTheLocale(t *testing.T) {
	html := page(t, locale.With(context.Background(), locale.German), Props{Title: "x"})
	if !strings.Contains(html, `data-error="Fehler"`) {
		t.Error("the bridge's alert text is not German")
	}
}
