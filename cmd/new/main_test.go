package main

import (
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestCreate writes the app and checks that its Go files parse and carry the module path.
func TestCreate(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "my-app")
	if err := create(dir, data{Module: "example.com/my-app", Name: "My app", Binary: "my-app", Theme: "Rose"}); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"main.go", "auth.go", "main_test.go", "internal/projects/projects.go"} {
		if _, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, f), nil, 0); err != nil {
			t.Error(err)
		}
	}
	main, _ := os.ReadFile(filepath.Join(dir, "main.go"))
	if !strings.Contains(string(main), `"example.com/my-app/views"`) {
		t.Error("main.go does not import the app's views")
	}
	if _, err := os.Stat(filepath.Join(dir, ".gitignore")); err != nil {
		t.Error(err)
	}
	if err := create(dir, data{}); err == nil {
		t.Error("create into a directory with files: no error")
	}
}

// TestNewApp creates the app against this checkout, generates it and runs its tests. It needs the Go
// toolchain and the module cache (network on first use); set TABLER_NEW_E2E=1 to run it.
func TestNewApp(t *testing.T) {
	if os.Getenv("TABLER_NEW_E2E") == "" {
		t.Skip("set TABLER_NEW_E2E=1")
	}
	dir := filepath.Join(t.TempDir(), "acme")
	d := data{Module: "example.com/acme", Name: "Acme", Binary: "acme", Theme: "Violet", SelfHost: true, VendorGroups: "tabler chart theme:violet"}
	if err := create(dir, d); err != nil {
		t.Fatal(err)
	}
	root, _ := filepath.Abs("../..")
	if err := setup(dir, d, "", root); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "test", "./...")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

// TestCreateSelfHost checks that -self-host serves Tabler with package static (go tool static), not with
// cmd/vendor and a plain file server, and that the other mode does not mention static.
func TestCreateSelfHost(t *testing.T) {
	read := func(d data, f string) string {
		dir := filepath.Join(t.TempDir(), "app")
		if err := create(dir, d); err != nil {
			t.Fatal(err)
		}
		if strings.HasSuffix(f, ".go") {
			if _, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, f), nil, 0); err != nil {
				t.Error(err)
			}
		}
		b, err := os.ReadFile(filepath.Join(dir, f))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	d := data{Module: "example.com/app", Name: "App", Binary: "app", Theme: "Rose", VendorGroups: "chart"}
	plain := read(d, "main.go")
	if strings.Contains(plain, "static.New") || strings.Contains(plain, "embed") {
		t.Error("main.go without -self-host mentions static or embed")
	}
	if !strings.Contains(read(d, "views/layout.templ"), "assets.Head(") {
		t.Error("views/layout.templ without -self-host does not use assets.Head")
	}
	d.SelfHost = true
	main := read(d, "main.go")
	for _, want := range []string{"static.New(", "files.Dir(\"npm/\")", "views.Files = files", "go:embed all:static", "go tool static"} {
		if !strings.Contains(main, want) {
			t.Errorf("main.go with -self-host lacks %q", want)
		}
	}
	if strings.Contains(main, "FileServerFS") || strings.Contains(main, `cdn.Base = "/static/npm/"`) {
		t.Error("main.go with -self-host still uses cmd/vendor's layout and a plain file server")
	}
	if strings.Contains(main, "tabler-vendors") {
		t.Error("main.go with -self-host bundles tabler-vendors, which the app does not use")
	}
	layout := read(d, "views/layout.templ")
	if !strings.Contains(layout, "static.Head(Files") || strings.Contains(layout, "assets.Head(") {
		t.Error("views/layout.templ with -self-host does not use static.Head")
	}
}

// TestCreateAssetsPerPage checks what the scaffold loads: ECharts only on the page that has a chart, and
// only the fonts of the app's own theme (the fonts of all themes would not be in the app's copy).
func TestCreateAssetsPerPage(t *testing.T) {
	for _, selfHost := range []bool{false, true} {
		dir := filepath.Join(t.TempDir(), "app")
		d := data{Module: "example.com/app", Name: "App", Binary: "app", Theme: "Rose", VendorGroups: "chart theme:rose", SelfHost: selfHost}
		if err := create(dir, d); err != nil {
			t.Fatal(err)
		}
		read := func(f string) string {
			b, err := os.ReadFile(filepath.Join(dir, f))
			if err != nil {
				t.Fatal(err)
			}
			return string(b)
		}
		layout, dash := read("views/layout.templ"), read("views/dashboard.templ")
		if strings.Contains(layout, "Charts: true") || !strings.Contains(layout, "Charts: p.Charts") {
			t.Errorf("selfHost=%v: views/layout.templ loads ECharts on every page", selfHost)
		}
		if !strings.Contains(dash, "p.Charts = true") {
			t.Errorf("selfHost=%v: the dashboard does not ask for ECharts", selfHost)
		}
		if !strings.Contains(layout, "themes.Rose.Fixed()") || strings.Contains(layout, "themes.Section()") {
			t.Errorf("selfHost=%v: views/layout.templ links the fonts of all themes", selfHost)
		}
	}
}
