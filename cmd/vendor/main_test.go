package main

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/mind-vm/tabler-templ/cdn"
	"github.com/mind-vm/tabler-templ/htmx"
)

// TestHTMXGroup checks that the group htmx writes the file htmx.Library loads.
func TestHTMXGroup(t *testing.T) {
	if !slices.Contains(cdn.Groups(), "htmx") {
		t.Fatalf("no group htmx in %v", cdn.Groups())
	}
	cdn.Base = "/static/npm/"
	defer func() { cdn.Base = cdn.JSDelivr }()
	var urls []string
	for _, f := range cdn.Registered() {
		if f.Group == "htmx" {
			for _, p := range f.Paths {
				urls = append(urls, cdn.URL(f.Package, f.Version, p))
			}
		}
	}
	if want := "/static/npm/htmx.org@" + htmx.Version + "/dist/htmx.min.js"; !slices.Equal(urls, []string{want}) || htmx.LibraryURL() != want {
		t.Errorf("group htmx writes %v, Library loads %s, want %s", urls, htmx.LibraryURL(), want)
	}
}

// TestImportsEveryRegistrar checks that every package registering files with cdn.Register is imported
// here, so its group exists in vendor.
func TestImportsEveryRegistrar(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "main.go", nil, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	imported := map[string]bool{}
	for _, im := range f.Imports {
		p, _ := strconv.Unquote(im.Path.Value)
		imported[p] = true
	}
	root := filepath.Join("..", "..")
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if n := d.Name(); p != root && (strings.HasPrefix(n, ".") || n == "examples" || n == "cmd" || n == "testdata") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		src, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if !strings.Contains(string(src), "cdn.Register(") {
			return nil
		}
		rel, err := filepath.Rel(root, filepath.Dir(p))
		if err != nil {
			return err
		}
		if pkg := "github.com/mind-vm/tabler-templ/" + filepath.ToSlash(rel); !imported[pkg] {
			t.Errorf("%s registers files but cmd/vendor does not import it", pkg)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
