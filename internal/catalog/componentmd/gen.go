package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/doc"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/mind-vm/tabler-templ/internal/catalog"
)

// Dir is where the pages live, below the module root.
const Dir = "docs/components"

const (
	tablerDocs   = "https://docs.tabler.io/"
	tablerShared = "https://github.com/tabler/tabler/blob/dev/shared/"
	maxScreens   = 4
)

// skip lists top-level directories that hold no package of the module's API (same as the llms generator).
var skip = map[string]bool{"cmd": true, "examples": true, "internal": true, "docs": true, "scripts": true, "vendor": true}

// PageName is the file name of a package's page: "button" -> "button.md", "blocks/shell" -> "blocks-shell.md".
func PageName(path string) string { return strings.ReplaceAll(path, "/", "-") + ".md" }

type page struct {
	Path string
	Pkg  *doc.Package
	Fset *token.FileSet
}

// load reads the Go packages below root, without tests, sorted by path.
func load(root string) ([]page, error) {
	var out []page
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		if rel == "." {
			return nil
		}
		name := d.Name()
		if strings.HasPrefix(name, ".") || name == "testdata" || (skip[name] && !strings.Contains(rel, string(filepath.Separator))) {
			return filepath.SkipDir
		}
		fset := token.NewFileSet()
		pkgs, err := parser.ParseDir(fset, path, func(fi fs.FileInfo) bool { return !strings.HasSuffix(fi.Name(), "_test.go") }, parser.ParseComments)
		if err != nil || len(pkgs) == 0 {
			return nil
		}
		for _, ap := range pkgs {
			if strings.HasSuffix(ap.Name, "_test") || ap.Name == "main" {
				continue
			}
			rp := filepath.ToSlash(rel)
			dp := doc.New(ap, "github.com/mind-vm/tabler-templ/"+rp, 0)
			if strings.TrimSpace(dp.Doc) == "" {
				dp.Doc = templDoc(path)
			}
			if len(dp.Funcs) == 0 && len(dp.Types) == 0 && len(dp.Consts) == 0 && len(dp.Vars) == 0 {
				continue
			}
			out = append(out, page{Path: rp, Pkg: dp, Fset: fset})
		}
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, err
}

// templDoc reads the package comment from the .templ files: templ's generated Go code separates it from the
// package clause by a blank line, so go/parser does not see it as the package's doc.
func templDoc(dir string) string {
	files, _ := filepath.Glob(filepath.Join(dir, "*.templ"))
	sort.Strings(files)
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var cm []string
		for _, l := range strings.Split(string(src), "\n") {
			switch {
			case strings.HasPrefix(l, "//"):
				cm = append(cm, strings.TrimPrefix(strings.TrimPrefix(l, "//"), " "))
			case strings.HasPrefix(l, "package "):
				if len(cm) > 0 && strings.HasPrefix(cm[0], "Package ") {
					return strings.Join(cm, "\n") + "\n"
				}
				cm = nil
			default:
				cm = nil
			}
		}
	}
	return ""
}

func expr(fset *token.FileSet, e ast.Expr) string {
	var b bytes.Buffer
	_ = format.Node(&b, fset, e)
	return strings.Join(strings.Fields(b.String()), " ")
}

func signature(fset *token.FileSet, fn *doc.Func) string {
	d := *fn.Decl
	d.Body, d.Doc = nil, nil
	var b bytes.Buffer
	_ = format.Node(&b, fset, &d)
	return strings.Join(strings.Fields(b.String()), " ")
}

func returnsComponent(fn *doc.Func) bool {
	r := fn.Decl.Type.Results
	if r == nil || len(r.List) != 1 {
		return false
	}
	sel, ok := r.List[0].Type.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	x, ok := sel.X.(*ast.Ident)
	return ok && x.Name == "templ" && sel.Sel.Name == "Component"
}

// firstSentence of a doc comment, on one line.
func firstSentence(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if i := strings.Index(s, ". "); i >= 0 {
		return s[:i+1]
	}
	return s
}

func cell(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	return strings.NewReplacer("|", `\|`).Replace(s)
}

func summary(p page) string {
	s := firstSentence(p.Pkg.Doc)
	s = strings.TrimPrefix(s, "Package ")
	return strings.TrimSuffix(s, ".")
}

type fieldInfo struct{ Name, Type, Doc string }

// fields returns the exported fields of a struct type (embedded ones by type name).
func fields(fset *token.FileSet, t *doc.Type) (out []fieldInfo, ok bool) {
	for _, spec := range t.Decl.Specs {
		ts, isType := spec.(*ast.TypeSpec)
		if !isType || ts.Name.Name != t.Name {
			continue
		}
		st, isStruct := ts.Type.(*ast.StructType)
		if !isStruct {
			return nil, false
		}
		for _, f := range st.Fields.List {
			d := f.Doc.Text()
			if d == "" {
				d = f.Comment.Text()
			}
			ty := expr(fset, f.Type)
			if len(f.Names) == 0 {
				id := strings.TrimLeft(ty, "*")
				if ast.IsExported(id[strings.LastIndex(id, ".")+1:]) {
					out = append(out, fieldInfo{"(embedded)", ty, d})
				}
				continue
			}
			for _, n := range f.Names {
				if n.IsExported() {
					out = append(out, fieldInfo{n.Name, ty, d})
				}
			}
		}
		return out, true
	}
	return nil, false
}

func constsOf(t *doc.Type) []string {
	var ns []string
	for _, c := range t.Consts {
		for _, n := range c.Names {
			if ast.IsExported(n) {
				ns = append(ns, n)
			}
		}
	}
	sort.Strings(ns)
	return ns
}

func screenshots(root, path string) []string {
	base := path[strings.LastIndex(path, "/")+1:]
	dir := filepath.Join(root, "docs", "screenshots")
	m, _ := filepath.Glob(filepath.Join(dir, base+"-*.png"))
	if one := filepath.Join(dir, base+".png"); fileExists(one) {
		m = append(m, one)
	}
	sort.Strings(m)
	if len(m) > maxScreens {
		m = m[:maxScreens]
	}
	var out []string
	for _, f := range m {
		out = append(out, filepath.Base(f))
	}
	return out
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

// links are the Tabler references the catalog knows for a package.
func links(path string) []string {
	var out []string
	for _, c := range catalog.Components {
		if c.Package != path {
			continue
		}
		switch {
		case c.Doc != "":
			out = append(out, fmt.Sprintf("Tabler docs, %s: <%s%s>", c.Name, tablerDocs, c.Doc))
		case len(c.Astro) > 0:
			out = append(out, fmt.Sprintf("Tabler source, %s: <%sui/%s.astro>", c.Name, tablerShared, c.Astro[0]))
		}
	}
	for _, b := range catalog.Blocks {
		if b.Package == path {
			out = append(out, fmt.Sprintf("Tabler source, %s: <%scomponents/%s.astro>", b.Source, tablerShared, b.Source))
		}
	}
	return out
}

// demote turns Markdown headings of the package comment into lower-level headings below "Package documentation".
func demote(s string) string {
	lines := strings.Split(s, "\n")
	inCode := false
	for i, l := range lines {
		if strings.HasPrefix(l, "```") {
			inCode = !inCode
		}
		if !inCode && strings.HasPrefix(l, "#") {
			lines[i] = "##" + l
		}
	}
	return strings.Join(lines, "\n")
}

// render writes the Markdown page of one package and returns what has no doc comment.
func render(root string, p page) (string, []string) {
	var b strings.Builder
	var missing []string
	w := func(format string, a ...any) { fmt.Fprintf(&b, format+"\n", a...) }
	pk := p.Pkg
	w("<!-- Generated by `go run ./internal/catalog/componentmd`; do not edit. -->")
	w("")
	w("# %s", p.Path)
	w("")
	w("Import: `github.com/mind-vm/tabler-templ/%s` (package `%s`)", p.Path, pk.Name)
	if s := summary(p); s != "" {
		w("")
		w("%s.", s)
	} else {
		missing = append(missing, "package comment")
	}
	if full := strings.Join(strings.Fields(pk.Doc), " "); full != "" && full != firstSentence(pk.Doc) {
		w("")
		w("## Package documentation")
		w("")
		w("%s", strings.TrimSpace(demote(string(pk.Markdown(pk.Doc)))))
	}

	var comps, others []*doc.Func
	add := func(f *doc.Func) {
		if returnsComponent(f) {
			comps = append(comps, f)
		} else {
			others = append(others, f)
		}
	}
	for _, f := range pk.Funcs {
		add(f)
	}
	for _, t := range pk.Types {
		for _, f := range t.Funcs {
			add(f)
		}
	}
	sort.Slice(comps, func(i, j int) bool { return comps[i].Name < comps[j].Name })
	sort.Slice(others, func(i, j int) bool { return others[i].Name < others[j].Name })
	if len(comps) > 0 {
		w("")
		w("## Components")
		w("")
		w("Use as `@%s.Name(...)`; children go in `{ children... }` where the component takes them.", pk.Name)
		for _, f := range comps {
			w("")
			w("### %s", f.Name)
			w("")
			w("```go")
			w("%s", signature(p.Fset, f))
			w("```")
			if d := strings.TrimSpace(f.Doc); d != "" {
				w("")
				w("%s", strings.Join(strings.Fields(d), " "))
			} else {
				missing = append(missing, f.Name)
			}
		}
	}

	var typeBlocks []string
	for _, t := range pk.Types {
		fl, isStruct := fields(p.Fset, t)
		cs := constsOf(t)
		var ms []string
		for _, m := range t.Methods {
			if m.Decl.Name.IsExported() {
				ms = append(ms, m.Name)
			}
		}
		sort.Strings(ms)
		if !isStruct && len(cs) == 0 && len(ms) == 0 {
			continue
		}
		var tb strings.Builder
		fmt.Fprintf(&tb, "\n### %s\n", t.Name)
		if d := strings.TrimSpace(t.Doc); d != "" {
			fmt.Fprintf(&tb, "\n%s\n", strings.Join(strings.Fields(d), " "))
		} else {
			missing = append(missing, t.Name)
		}
		if isStruct && len(fl) > 0 {
			fmt.Fprintf(&tb, "\n| Field | Type | Description |\n| --- | --- | --- |\n")
			for _, f := range fl {
				if f.Doc == "" {
					missing = append(missing, t.Name+"."+f.Name)
				}
				fmt.Fprintf(&tb, "| `%s` | `%s` | %s |\n", f.Name, cell(f.Type), cell(f.Doc))
			}
		}
		if len(cs) > 0 {
			fmt.Fprintf(&tb, "\nConstants: `%s`.\n", strings.Join(cs, "`, `"))
		}
		if len(ms) > 0 {
			fmt.Fprintf(&tb, "\nMethods: `%s`.\n", strings.Join(ms, "`, `"))
		}
		typeBlocks = append(typeBlocks, strings.TrimRight(tb.String(), "\n"))
	}
	if len(typeBlocks) > 0 {
		w("")
		w("## Types")
		for _, t := range typeBlocks {
			w("%s", t)
		}
	}
	if len(others) > 0 {
		w("")
		w("## Functions")
		w("")
		for _, f := range others {
			line := fmt.Sprintf("- `%s`", signature(p.Fset, f))
			if d := firstSentence(f.Doc); d != "" {
				line += ": " + d
			} else {
				missing = append(missing, f.Name)
			}
			w("%s", line)
		}
	}
	if ls := links(p.Path); len(ls) > 0 {
		w("")
		w("## Links")
		w("")
		for _, l := range ls {
			w("- %s", l)
		}
	}
	if ss := screenshots(root, p.Path); len(ss) > 0 {
		w("")
		w("## Screenshots")
		w("")
		for _, s := range ss {
			w("- [%s](../screenshots/%s)", s, s)
		}
	}
	w("")
	w("Source: [`%s`](../../%s)", p.Path, p.Path)
	return b.String(), missing
}

// Generate returns the files below Dir ("docs/components/<name>", slash-separated) with their content.
func Generate(root string) (map[string]string, error) {
	pages, err := load(root)
	if err != nil {
		return nil, err
	}
	files := map[string]string{}
	var idx strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&idx, format+"\n", a...) }
	w("<!-- Generated by `go run ./internal/catalog/componentmd`; do not edit. -->")
	w("")
	w("# Component pages")
	w("")
	w("One Markdown page per package, read from the Go sources: import path, description, exported components,")
	w("props with types and doc comments, constants, links. Load the page of the package you use instead of the")
	w("whole [llms.txt](../../llms.txt). Regenerate with `go run ./internal/catalog/componentmd` (`TestComponentPagesUpToDate`).")
	var comps, blocks, other []page
	missingPkgs := map[string][]string{}
	for _, p := range pages {
		text, missing := render(root, p)
		files[Dir+"/"+PageName(p.Path)] = text
		if len(missing) > 0 {
			missingPkgs[p.Path] = missing
		}
		switch {
		case strings.HasPrefix(p.Path, "blocks/"):
			blocks = append(blocks, p)
		case strings.Contains(p.Path, "/"):
			other = append(other, p)
		default:
			comps = append(comps, p)
		}
	}
	section := func(title string, ps []page) {
		if len(ps) == 0 {
			return
		}
		w("")
		w("## %s (%d)", title, len(ps))
		w("")
		w("| Package | Purpose |")
		w("| --- | --- |")
		for _, p := range ps {
			w("| [`%s`](%s) | %s |", p.Path, PageName(p.Path), cell(summary(p)))
		}
	}
	section("Component and support packages", comps)
	section("Blocks", blocks)
	section("Nested packages", other)
	var nodoc, gaps []string
	n := 0
	for _, p := range pages {
		m := missingPkgs[p.Path]
		if len(m) == 0 {
			continue
		}
		if m[0] == "package comment" {
			nodoc = append(nodoc, "`"+p.Path+"`")
		}
		n += len(m)
		gaps = append(gaps, fmt.Sprintf("`%s` (%d)", p.Path, len(m)))
	}
	if len(nodoc) > 0 {
		w("")
		w("## Without package comment (%d)", len(nodoc))
		w("")
		w("%s", strings.Join(nodoc, ", "))
	}
	if n > 0 {
		w("")
		w("## Missing doc comments")
		w("")
		w("%d exported components, types, fields and functions have no doc comment (their description cell is empty); per package (count): %s.", n, strings.Join(gaps, ", "))
	}
	files[Dir+"/index.md"] = idx.String()
	return files, nil
}

// Write replaces the generated files (and removes pages of packages that are gone).
func Write(root string, files map[string]string) error {
	dir := filepath.Join(root, Dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	old, _ := filepath.Glob(filepath.Join(dir, "*.md"))
	for _, f := range old {
		if _, ok := files[Dir+"/"+filepath.Base(f)]; !ok {
			if err := os.Remove(f); err != nil {
				return err
			}
		}
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(name)), []byte(strings.TrimRight(text, "\n")+"\n"), 0o644); err != nil {
			return err
		}
	}
	return nil
}
