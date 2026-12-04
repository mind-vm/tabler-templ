package htmx

import (
	"bytes"
	"context"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/kit"
)

func render(t *testing.T, ctx context.Context, c templ.Component) string {
	t.Helper()
	var b strings.Builder
	if err := c.Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestDialogParts(t *testing.T) {
	bg := context.Background()
	h := render(t, bg, DialogHeader(DialogHeaderProps{Title: "New <contact>", Class: "x", Attributes: templ.Attributes{"id": "hd"}}))
	for _, want := range []string{`class="modal-header x"`, `id="hd"`, `<h5 class="modal-title">New &lt;contact&gt;</h5>`,
		`class="btn-close"`, `data-bs-dismiss="modal"`, `aria-label="Close"`} {
		if !strings.Contains(h, want) {
			t.Errorf("header lacks %q in %s", want, h)
		}
	}
	kids := templ.WithChildren(bg, templ.Raw("<p>hi</p>"))
	if out := render(t, kids, DialogBody(DialogBodyProps{Class: "py-4"})); !strings.Contains(out, `<div class="modal-body py-4"><p>hi</p></div>`) {
		t.Errorf("body %s", out)
	}
	out := render(t, kids, DialogFooter(DialogFooterProps{Cancel: true}))
	if !strings.Contains(out, `class="modal-footer"`) || !strings.Contains(out, `data-bs-dismiss="modal">Cancel</button>`) || strings.Index(out, "Cancel") > strings.Index(out, "<p>hi</p>") {
		t.Errorf("footer %s", out)
	}
	if out := render(t, kids, DialogFooter()); strings.Contains(out, "Cancel") || !strings.Contains(out, "<p>hi</p>") {
		t.Errorf("footer without Cancel: %s", out)
	}
	// Texts come from the locale.
	de := kit.WithMessages(bg, kit.German)
	if out := render(t, de, DialogHeader(DialogHeaderProps{Title: "t"})); !strings.Contains(out, `aria-label="Schließen"`) {
		t.Errorf("German header %s", out)
	}
	if out := render(t, templ.WithChildren(de, templ.Raw("")), DialogFooter(DialogFooterProps{Cancel: true})); !strings.Contains(out, "Abbrechen") {
		t.Errorf("German footer %s", out)
	}
}

func TestErrorLog(t *testing.T) {
	r := httptest.NewRequest("GET", "/x", nil)
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	w := httptest.NewRecorder()
	ErrorLog(w, r, context.DeadlineExceeded, logger)
	if w.Code != 500 || !strings.Contains(buf.String(), "request failed") || !strings.Contains(buf.String(), "path=/x") {
		t.Errorf("code %d log %q", w.Code, buf.String())
	}
	buf.Reset()
	w = httptest.NewRecorder()
	ErrorLog(w, r, context.DeadlineExceeded, nil) // no logging, no panic
	if w.Code != 500 || buf.Len() != 0 {
		t.Errorf("nil logger: code %d log %q", w.Code, buf.String())
	}
	w = httptest.NewRecorder()
	ErrorLog(w, r, Fail(404, "Not found"), logger)
	if w.Code != 404 || buf.Len() != 0 {
		t.Errorf("404: code %d log %q", w.Code, buf.String())
	}
}

func TestSSE(t *testing.T) {
	out := render(t, templ.WithNonce(context.Background(), "n"), SSE())
	if !strings.Contains(out, "<script") || !strings.Contains(out, `nonce="n"`) || !strings.Contains(out, "htmx-ext-sse@"+SSEVersion+"/dist/sse.min.js") {
		t.Errorf("SSE renders %s", out)
	}
}
