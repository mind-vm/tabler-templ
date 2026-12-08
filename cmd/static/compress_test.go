package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

// compressTree writes .br and .gz for compressible files that shrink, none for fonts or tiny files,
// and -check follows: missing and stale siblings are errors, an orphan too.
func TestCompressTree(t *testing.T) {
	dir := t.TempDir()
	css := writeFile(t, dir, "core/css/a.css", strings.Repeat(".a{color:red}\n", 500))
	js := writeFile(t, dir, "app/b.js", strings.Repeat("var b=1;\n", 300))
	woff := writeFile(t, dir, "fonts/f.woff2", "wOF2"+strings.Repeat("\x00", 500))
	tiny := writeFile(t, dir, "tiny.txt", "x")
	writeFile(t, dir, "icons/LICENSE", strings.Repeat("MIT ", 300))

	if err := checkCompressed(dir); err == nil || !strings.Contains(err.Error(), "a.css.br: missing") {
		t.Fatalf("check without siblings: %v", err)
	}
	n, err := compressTree(dir)
	if err != nil || n != 2 {
		t.Fatalf("compressTree: %d %v", n, err)
	}
	for _, p := range []string{css, js} {
		for _, s := range []string{".br", ".gz"} {
			if !exists(p + s) {
				t.Errorf("%s%s not written", p, s)
			}
		}
	}
	for _, p := range []string{woff, tiny, filepath.Join(dir, "icons/LICENSE")} {
		for _, s := range []string{".br", ".gz"} {
			if exists(p + s) {
				t.Errorf("%s%s written", p, s)
			}
		}
	}
	if err := checkCompressed(dir); err != nil {
		t.Fatalf("check after compress: %v", err)
	}
	if n, err := compressTree(dir); err != nil || n != 0 {
		t.Errorf("second run changed %d files: %v", n, err)
	}

	// Stale: the file changed after the siblings were written.
	if err := os.WriteFile(css, []byte(strings.Repeat(".b{color:blue}\n", 500)), 0o644); err != nil {
		t.Fatal(err)
	}
	err = checkCompressed(dir)
	if err == nil || !strings.Contains(err.Error(), "a.css.br: stale") || !strings.Contains(err.Error(), "a.css.gz: stale") {
		t.Fatalf("stale not found: %v", err)
	}
	if n, err := compressTree(dir); err != nil || n != 1 {
		t.Fatalf("compressTree after change: %d %v", n, err)
	}
	if err := checkCompressed(dir); err != nil {
		t.Fatalf("check after refresh: %v", err)
	}

	// One sibling gone; a corrupt one; an orphan; one that is not wanted any more.
	os.Remove(js + ".gz")
	if err := checkCompressed(dir); err == nil || !strings.Contains(err.Error(), "b.js.gz: missing") {
		t.Errorf("missing gz: %v", err)
	}
	compressTree(dir)
	writeFile(t, dir, "app/b.js.br", "not brotli")
	if err := checkCompressed(dir); err == nil || !strings.Contains(err.Error(), "b.js.br: stale") {
		t.Errorf("corrupt br: %v", err)
	}
	compressTree(dir)
	writeFile(t, dir, "gone.css.gz", "x")
	if err := checkCompressed(dir); err == nil || !strings.Contains(err.Error(), "gone.css.gz: no file") {
		t.Errorf("orphan: %v", err)
	}
	compressTree(dir)
	if exists(filepath.Join(dir, "gone.css.gz")) {
		t.Error("orphan not removed")
	}
	if err := os.WriteFile(js, []byte("var x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkCompressed(dir); err == nil || !strings.Contains(err.Error(), "not wanted") {
		t.Errorf("unwanted: %v", err)
	}
	compressTree(dir)
	if exists(js+".br") || exists(js+".gz") || checkCompressed(dir) != nil {
		t.Error("unwanted siblings stay")
	}
}
