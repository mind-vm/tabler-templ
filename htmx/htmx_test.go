package htmx

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/kit"
	"github.com/mind-vm/tabler-templ/toast"
)

func TestRoute(t *testing.T) {
	toggle := Route("post", "/ui/todo/{id}/toggle")
	if toggle.Pattern() != "POST /ui/todo/{id}/toggle" || toggle.Method() != "POST" {
		t.Fatalf("pattern %q", toggle.Pattern())
	}
	if got := toggle.URL("a b/c"); got != "/ui/todo/a%20b%2Fc/toggle" {
		t.Fatalf("url %q", got)
	}
	files := Route("GET", "/files/{path...}")
	if got := files.URL("a/b c"); got != "/files/a/b%20c" {
		t.Fatalf("rest url %q", got)
	}
	if got := Route("GET", "/crud/{$}").URL(); got != "/crud/" {
		t.Fatalf("end url %q", got)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("URL with a missing value must panic")
		}
	}()
	toggle.URL()
}

func TestHelpers(t *testing.T) {
	if ID("todo", "") != "todo" || ID("todo", "side bar") != "todo-side-bar" {
		t.Fatal("ID")
	}
	if Vals("instance", "b") != `{"instance":"b"}` || Target("x") != "#x" {
		t.Fatal("Vals or Target")
	}
	if Query("q", "a b", "page", "") != "?q=a+b" || Query("q", "") != "" {
		t.Fatalf("Query %q", Query("q", "a b", "page", ""))
	}
}

type fakeT struct{ errs []string }

func (f *fakeT) Helper()                        {}
func (f *fakeT) Errorf(format string, a ...any) { f.errs = append(f.errs, fmt.Sprintf(format, a...)) }

func TestCheckRoutes(t *testing.T) {
	list, item, missing := Route("GET", "/ui/x"), Route("POST", "/ui/x/{id}"), Route("DELETE", "/ui/x/{id}")
	mux := http.NewServeMux()
	nop := func(http.ResponseWriter, *http.Request) {}
	mux.HandleFunc(list.Pattern(), nop)
	mux.HandleFunc("POST /ui/x/{name}", nop) // registered under another pattern
	f := &fakeT{}
	CheckRoutes(f, mux, list, item, missing)
	if len(f.errs) != 2 || !strings.Contains(f.errs[0], `want "POST /ui/x/{id}"`) || !strings.Contains(f.errs[1], "DELETE /ui/x/{id}") {
		t.Fatalf("errors: %q", f.errs)
	}
}

func text(s string) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error { _, err := io.WriteString(w, s); return err })
}

func frame(body templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		io.WriteString(w, "<html>")
		body.Render(ctx, w)
		_, err := io.WriteString(w, "</html>")
		return err
	})
}

func req(method string, htmx bool) *http.Request {
	r := httptest.NewRequest(method, "/ui/x", nil)
	if htmx {
		r.Header.Set("HX-Request", "true")
	}
	return r
}

func TestRespondHTMX(t *testing.T) {
	w := httptest.NewRecorder()
	Respond(w, req("POST", true), text("<div id=x></div>"), Status(422), Trigger("todo:changed"), Trigger("todo:count", 3),
		PushURL("/todos?q=a"), Toast(toast.Props{Color: "success"}, "Saved <b>"), FullPage(frame))
	h := w.Header()
	if w.Code != 422 || h.Get("Vary") != "HX-Request" || h.Get("HX-Push-Url") != "/todos?q=a" {
		t.Fatalf("status %d headers %v", w.Code, h)
	}
	if h.Get("HX-Trigger") != `{"todo:changed":null,"todo:count":3}` {
		t.Fatalf("trigger %q", h.Get("HX-Trigger"))
	}
	body := w.Body.String()
	if !strings.HasPrefix(body, "<div id=x></div>") || strings.Contains(body, "<html>") {
		t.Fatalf("fragment expected:\n%s", body)
	}
	if !strings.Contains(body, `hx-swap-oob="beforeend:#htmx-toasts"`) || !strings.Contains(body, "Saved &lt;b&gt;") || !strings.Contains(body, "toast-success") {
		t.Fatalf("toast:\n%s", body)
	}
}

func TestRespondWithoutHTMX(t *testing.T) {
	w := httptest.NewRecorder()
	Respond(w, req("GET", false), text("<div id=x></div>"), Trigger("a"), Toast(toast.Props{}, "hi"), FullPage(frame))
	if w.Header().Get("HX-Trigger") != "" || w.Header().Get("Vary") != "HX-Request" {
		t.Fatalf("headers %v", w.Header())
	}
	if w.Body.String() != "<html><div id=x></div></html>" {
		t.Fatalf("full page expected: %s", w.Body.String())
	}
	// A history restore wants the page too.
	r := req("GET", true)
	r.Header.Set("HX-History-Restore-Request", "true")
	w = httptest.NewRecorder()
	Respond(w, r, text("x"), FullPage(frame))
	if w.Body.String() != "<html>x</html>" {
		t.Fatalf("history restore: %s", w.Body.String())
	}
	w = httptest.NewRecorder()
	Respond(w, req("POST", true), text("x"), Trigger("a"), Trigger("b"))
	if w.Header().Get("HX-Trigger") != "a, b" {
		t.Fatalf("plain trigger %q", w.Header().Get("HX-Trigger"))
	}
}

func TestError(t *testing.T) {
	w := httptest.NewRecorder()
	Error(w, req("POST", true), Fail(http.StatusConflict, "Changed by someone else."))
	if w.Code != 409 || w.Header().Get("HX-Retarget") != "#htmx-toasts" || w.Header().Get("Vary") != "HX-Request" || w.Header().Get("HX-Reswap") != "beforeend" ||
		!strings.Contains(w.Body.String(), "Changed by someone else.") || !strings.Contains(w.Body.String(), "toast-danger") {
		t.Fatalf("htmx error: %d %v %s", w.Code, w.Header(), w.Body.String())
	}
	w = httptest.NewRecorder()
	Error(w, req("POST", true), errors.New("db: password=secret"))
	if strings.Contains(w.Body.String(), "secret") || !strings.Contains(w.Body.String(), "Something went wrong") {
		t.Fatalf("internal error leaked: %s", w.Body.String())
	}
	w = httptest.NewRecorder()
	Error(w, req("POST", false), Fail(http.StatusConflict, "Conflict."))
	if w.Code != 409 || !strings.Contains(w.Body.String(), "Conflict.") || w.Header().Get("Vary") != "HX-Request" {
		t.Fatalf("plain error: %d %s", w.Code, w.Body.String())
	}
	// A rule turns a domain error into a status and a message.
	notFound := errors.New("not found")
	w = httptest.NewRecorder()
	Error(w, req("GET", true), fmt.Errorf("load: %w", notFound), Is(notFound, http.StatusNotFound, "Gone."))
	if w.Code != 404 || !strings.Contains(w.Body.String(), "Gone.") {
		t.Fatalf("rule: %d %s", w.Code, w.Body.String())
	}
}

func TestLocalPath(t *testing.T) {
	for s, want := range map[string]bool{"/": true, "/c/1?next=/x": true, "": false, "c": false, "//evil.example": false,
		"/\\evil.example": false, "\\evil": false, "https://evil.example": false, "/a\nb": false} {
		if LocalPath(s) != want {
			t.Errorf("LocalPath(%q) = %v", s, !want)
		}
	}
	w := httptest.NewRecorder()
	Redirect(w, req("POST", true), "/\\evil.example")
	if w.Code != 500 || w.Header().Get("HX-Redirect") != "" {
		t.Fatalf("unsafe redirect: %d %v", w.Code, w.Header())
	}
	w = httptest.NewRecorder()
	RedirectExternal(w, req("POST", false), "https://example.com/")
	if w.Code != 303 || w.Header().Get("Location") != "https://example.com/" {
		t.Fatalf("external: %d %v", w.Code, w.Header())
	}
}

func TestOnAndFrame(t *testing.T) {
	if On("a:b", "c:d") != "a:b from:body, c:d from:body" {
		t.Fatalf("On %q", On("a:b", "c:d"))
	}
	f := Frame(func(title string, body templ.Component) templ.Component { return frame(body) })
	w := httptest.NewRecorder()
	Respond(w, req("GET", false), text("x"), f.Page("T"))
	if w.Body.String() != "<html>x</html>" {
		t.Fatalf("frame: %s", w.Body.String())
	}
}

func TestRedirect(t *testing.T) {
	w := httptest.NewRecorder()
	Redirect(w, req("POST", true), "/todos")
	if w.Code != 204 || w.Header().Get("HX-Redirect") != "/todos" {
		t.Fatalf("htmx redirect %d %v", w.Code, w.Header())
	}
	w = httptest.NewRecorder()
	Redirect(w, req("POST", false), "/todos")
	if w.Code != 303 || w.Header().Get("Location") != "/todos" {
		t.Fatalf("redirect %d %v", w.Code, w.Header())
	}
}

// The shell's partial navigation (HX-Target: kit-page) follows a plain 303; any other htmx request gets
// HX-Redirect, and so does an external URL (a cross-origin XHR could not follow it).
func TestRedirectPartialNavigation(t *testing.T) {
	r := req("POST", true)
	r.Header.Set("HX-Target", "kit-page")
	w := httptest.NewRecorder()
	Redirect(w, r, "/todos")
	if w.Code != 303 || w.Header().Get("Location") != "/todos" || w.Header().Get("HX-Redirect") != "" {
		t.Fatalf("navigation redirect %d %v", w.Code, w.Header())
	}
	r = req("POST", true)
	r.Header.Set("HX-Target", "other")
	w = httptest.NewRecorder()
	Redirect(w, r, "/todos")
	if w.Code != 204 || w.Header().Get("HX-Redirect") != "/todos" {
		t.Fatalf("other target %d %v", w.Code, w.Header())
	}
	r = req("POST", true)
	r.Header.Set("HX-Target", "kit-page")
	w = httptest.NewRecorder()
	RedirectExternal(w, r, "https://example.com/x")
	if w.Code != 204 || w.Header().Get("HX-Redirect") != "https://example.com/x" {
		t.Fatalf("external %d %v", w.Code, w.Header())
	}
}

func TestSetup(t *testing.T) {
	var b strings.Builder
	if err := Setup().Render(templ.WithNonce(context.Background(), "n"), &b); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	for _, want := range []string{`data-toasts="htmx-toasts"`, "window.kitHtmxSetup", `id="htmx-toasts"`, `id="htmx-dialog"`, `id="htmx-dialog-content"`, `nonce="n"`,
		"responseHandling", "data-offline=\"No connection to the server.\"", "kit:close-dialog", "tablerCharts.destroy", "cfg.historyCacheSize = 0", "cfg.refreshOnHistoryMiss = true", "serverResponse", "Content-Security-Policy"} {
		if !strings.Contains(out, want) {
			t.Errorf("Setup lacks %q", want)
		}
	}
	if strings.Contains(out, "inlineScriptNonce") && !strings.Contains(out, "not used") {
		t.Error("Setup must not use inlineScriptNonce")
	}
	if strings.Count(out, "data-allow-eval") != 1 { // only the script's own check
		t.Error("eval must be off by default")
	}
	b.Reset()
	Setup(SetupProps{AllowEval: true}).Render(context.Background(), &b)
	if strings.Count(b.String(), "data-allow-eval") != 2 {
		t.Error("AllowEval must set the attribute")
	}
}

// hx-confirm and hx-prompt are asked in the kit's <dialog>, with texts from kit.Messages.
func TestSetupConfirmDialog(t *testing.T) {
	var b strings.Builder
	if err := Setup().Render(templ.WithNonce(context.Background(), "n"), &b); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	for _, want := range []string{
		`<dialog class="kit-confirm" id="htmx-confirm" aria-labelledby="htmx-confirm-title" aria-describedby="htmx-confirm-text">`,
		`data-confirm="htmx-confirm"`, `data-confirm-title="Please confirm"`, `data-confirm-ok="Confirm"`, `data-type-hint="To confirm, type “%s”"`,
		`<button type="button" class="btn me-auto" data-kit-cancel>Cancel</button>`, `data-kit-ok>Confirm</button>`,
		`id="htmx-confirm-input"`, "htmx:confirm", "issueRequest(true)", "data-kit-confirm-match", "data-kit-confirm-variant", "d.showModal()",
		"'cancel'", // Esc
	} {
		if !strings.Contains(out, want) {
			t.Errorf("Setup lacks %q", want)
		}
	}
	if strings.Contains(out, " onclick=") || strings.Contains(out, "window.confirm(") {
		t.Error("no inline handler and no native confirm")
	}

	b.Reset()
	ctx := kit.WithMessages(context.Background(), kit.German)
	if err := Setup(SetupProps{}).Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	out = b.String()
	for _, want := range []string{`data-confirm-title="Bitte bestätigen"`, `data-confirm-ok="Bestätigen"`, `data-kit-cancel>Abbrechen</button>`, `data-kit-ok>Bestätigen</button>`, `Zur Bestätigung „%s“ tippen`} {
		if !strings.Contains(out, want) {
			t.Errorf("German Setup lacks %q", want)
		}
	}

	b.Reset()
	Setup(SetupProps{ConfirmText: "Delete"}).Render(context.Background(), &b)
	if !strings.Contains(b.String(), `data-kit-ok>Delete</button>`) || !strings.Contains(b.String(), `data-confirm-ok="Delete"`) {
		t.Error("ConfirmText")
	}
}
