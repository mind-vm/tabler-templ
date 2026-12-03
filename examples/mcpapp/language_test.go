package mcpapp

import (
	"context"
	"strings"
	"testing"

	"github.com/mind-vm/tabler-templ/mcpapp"
)

// The host's language reaches the tool in _meta (mcpapp.MetaHost): the fragment is German, with German
// numbers and dates; the model's call without it stays English.
func TestHostLanguage(t *testing.T) {
	ctx := context.Background()
	a := New(NewStore())
	meta := map[string]any{mcpapp.MetaHost: map[string]any{"locale": "de-DE", "theme": "dark"}}

	h := html(t, a.Call(ctx, "refresh_orders", map[string]any{}, meta))
	for _, want := range []string{"Bestellungen", "Kunde", "Betrag", "2.400,00 €", "10.11.2026", "überfällig", "Erledigt", "Suchen", "Erinnerungen entwerfen", "Alle Status", "Zeilen pro Seite", "von 12", "Wieder öffnen", "Auswahl aufheben"} {
		if !strings.Contains(h, want) {
			t.Errorf("German fragment lacks %q", want)
		}
	}
	if strings.Contains(h, ">Customer<") || strings.Contains(h, ">overdue<") || strings.Contains(h, "Rows per page") {
		t.Errorf("English text in a German fragment:\n%s", h)
	}
	if got := html(t, a.Call(ctx, "list_orders", map[string]any{}, nil)); !strings.Contains(got, ">Customer<") || !strings.Contains(got, "2,400.00") {
		t.Errorf("the call without host locale is not English:\n%s", got)
	}
	if h := html(t, a.Call(ctx, "complete_order", map[string]any{"id": "A-1003"}, meta)); !strings.Contains(h, ">erledigt<") {
		t.Errorf("row not German: %s", h)
	}

	res, _ := a.Resource(ctx, ResourceURI)
	if !strings.Contains(res["text"].(string), `data-refresh="refresh_orders"`) {
		t.Error("the resource does not refresh on the host's language")
	}
}
