package contacttable

import (
	"net/http"
	"strings"
	"testing"

	"github.com/mind-vm/tabler-templ/examples/crud/contacts"
)

// The header's sort links replace the former sort filter: the sorted column has aria-sort, the link flips
// it and keeps the other parameters, and a key that is not a sortable column shows the default order.
func TestColumnSort(t *testing.T) {
	mux := http.NewServeMux()
	Register(mux, contacts.NewStore(), Options{Page: "/list", Detail: func(id string) string { return "/c/" + id }})
	get := func(q string) string {
		return do(t, mux, "GET", List.URL()+q, "", true).Body.String()
	}
	first := func(b string) string {
		_, rest, _ := strings.Cut(b, `class="fw-medium">`)
		name, _, _ := strings.Cut(rest, "<")
		return name
	}
	def := get("")
	if strings.Contains(def, `<select name="sort" class="form-select"`) || !strings.Contains(def, `aria-sort="ascending"`) {
		t.Errorf("default: no sort filter, the name column is sorted:\n%s", def)
	}
	if !strings.Contains(def, `href="/crud/ui/contacttable?sort=-name"`) {
		t.Errorf("the sorted header flips: %s", def)
	}
	asc, desc := get("?sort=updated"), get("?sort=-updated")
	if first(asc) == first(desc) || !strings.Contains(desc, `aria-sort="descending"`) {
		t.Errorf("updated: %q, %q", first(asc), first(desc))
	}
	if !strings.Contains(get("?status=lead&sort=company"), `href="/crud/ui/contacttable?sort=-company&amp;status=lead"`) {
		t.Error("the sort link keeps the filter")
	}
	if got := get("?sort=email"); first(got) != first(def) || strings.Count(got, "aria-sort=") != 1 {
		t.Errorf("a column that cannot be sorted is ignored: %q", first(got))
	}
}
