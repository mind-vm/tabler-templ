package locale_test

import (
	"bufio"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The ratchet counts the English fallbacks written into components, kit.Or(p.X, "English"), per file
// and compares them with testdata/kit_or_literals.txt. A fallback in a new place fails the test; one
// that was moved to kit.Messages makes the list shrink (the test says so: lower the number or delete
// the line). Each migration PR shrinks it, the last one empties it for everything but the demo and the
// Tabler-preview sample blocks, whose fallbacks are content the caller replaces.
var literalOr = regexp.MustCompile(`kit\.Or\([^\n]*?,\s*"[^"]*"\)`)

func TestEnglishFallbackRatchet(t *testing.T) {
	allowed := map[string]int{}
	f, err := os.Open("testdata/kit_or_literals.txt")
	require.NoError(t, err)
	defer f.Close()
	for sc := bufio.NewScanner(f); sc.Scan(); {
		if line := strings.TrimSpace(sc.Text()); line != "" {
			name, n, ok := strings.Cut(line, " ")
			require.True(t, ok, line)
			allowed[name], err = strconv.Atoi(n)
			require.NoError(t, err, line)
		}
	}

	skip := map[string]bool{".git": true, "cmd": true, "examples": true, "docs": true, "node_modules": true,
		".claude": true, "scripts": true, "testdata": true, "locale": true}
	found := map[string]int{}
	require.NoError(t, filepath.WalkDir("..", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if skip[d.Name()] && path != ".." {
				return filepath.SkipDir
			}
			return nil
		}
		n := d.Name()
		if strings.HasSuffix(n, "_templ.go") || strings.HasSuffix(n, "_test.go") ||
			(!strings.HasSuffix(n, ".go") && !strings.HasSuffix(n, ".templ")) {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if c := len(literalOr.FindAll(b, -1)); c > 0 {
			rel, _ := filepath.Rel("..", path)
			found[filepath.ToSlash(rel)] = c
		}
		return nil
	}))

	var files []string
	for name := range found {
		files = append(files, name)
	}
	for name := range allowed {
		if _, ok := found[name]; !ok {
			files = append(files, name)
		}
	}
	sort.Strings(files)
	for _, name := range files {
		switch got, want := found[name], allowed[name]; {
		case got > want:
			t.Errorf("%s: %d English fallbacks kit.Or(…, \"…\"), %d allowed: take the text from kit.T(ctx) (see package locale)", name, got, want)
		case got < want:
			t.Errorf("%s: only %d English fallbacks left, %d listed: lower the number in locale/testdata/kit_or_literals.txt", name, got, want)
		}
	}
	assert.NotEmpty(t, found, "the scan found nothing: wrong directory?")
}
