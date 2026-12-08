// Package static serves an app's own static files fast: with a version in the path and a year of cache,
// with an ETag for revalidation, and sent precompressed (brotli, gzip files written by cmd/static). It is the alternative to
// loading Tabler from jsDelivr (package assets) for apps that serve Tabler themselves: Tabler's CSS and JS,
// a subset of the icon webfont with only the icons the app uses (cmd/static), and the app's own files.
//
//	//go:embed all:web
//	var web embed.FS
//
//	files := static.New("/static/", must(fs.Sub(web, "web")))
//	mux.Handle("/static/", files)
//	… <link rel="stylesheet" href={ files.URL("app.css") }/>
//	… @layout.Page(layout.PageProps{Head: static.Head(files), Scripts: static.Scripts(files)})
//
// Addresses:
//
//   - <prefix>v<version>/<name>, from [Files.URL]: the version is a hash over all files of the bundle; when
//     one changes, all addresses change. Relative references in stylesheets (fonts) stay in the same
//     version. With [WithKitCSS], kit.css's address adds the hash of its content (?v=), so the bundle's
//     version can be asked for early; kit.css is built on first need of itself. Sent with [CacheVersioned]: the browser keeps the file for a year without asking again.
//   - <prefix>v<other>/<name>: another version (an old page after a deploy, the other instance during a
//     rolling deploy). The current file is sent, but with [CacheOtherVersion], so the browser does not keep
//     it for a year under the wrong address.
//   - <prefix><name>: an address without version (bookmarks, service workers, hand-written links): ETag
//     and a short cache ([CacheUnversioned]). With ?v=<hash of the file> (at least 12 hex digits of the
//     SHA-256 of its content) it is immutable like a versioned address.
//
// Compression: "go tool static" writes a .br and a .gz file next to each compressible file (CSS, JS, SVG,
// JSON, text) of the bundle at build time; they are embedded with the bundle, never served under their own
// address, and sent to clients that accept them (brotli first, then gzip) with Content-Encoding and Vary.
// The program links no brotli encoder, and the first response after the start is already brotli. A text
// file without siblings is compressed with gzip from the standard library on first use (brotli is not
// available then); kit.css (WithKitCSS) is generated at run time and always compressed that way, once.
// Fonts (woff2) and images are compressed already and are sent as they are. Responses already compressed
// here pass through compress.Handler unchanged. "go tool static -check" fails when a sibling is missing
// or does not match its file: a stale sibling would be sent as the file.
//
// Measured in an app with Tabler, the icon subset and one font (phone at 4 Mbit/s, 100 ms RTT): the
// first visit of a page went from 1.9 MB in 4.3 s (served uncompressed, without cache headers, the whole
// icon webfont) to 185 KB in 0.7 s, a repeat visit to 12–17 KB (only the HTML) in 0.2 s.
package static

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mind-vm/tabler-templ/icon"
	"github.com/mind-vm/tabler-templ/internal/csp"
)

// Cache-Control for the three kinds of address.
const (
	CacheVersioned    = "public, max-age=31536000, immutable"
	CacheOtherVersion = "no-cache"
	CacheUnversioned  = "public, max-age=300"
)

// compressible are the extensions sent compressed.
var compressible = map[string]bool{".css": true, ".js": true, ".mjs": true, ".json": true, ".svg": true,
	".html": true, ".txt": true, ".map": true, ".xml": true, ".webmanifest": true}

// types that mime.TypeByExtension does not know everywhere (Alpine without /etc/mime.types).
var types = map[string]string{
	".css": "text/css; charset=utf-8", ".js": "text/javascript; charset=utf-8", ".mjs": "text/javascript; charset=utf-8",
	".json": "application/json", ".svg": "image/svg+xml", ".woff2": "font/woff2", ".woff": "font/woff",
	".webmanifest": "application/manifest+json", ".png": "image/png", ".txt": "text/plain; charset=utf-8",
	".html": "text/html; charset=utf-8",
}

// Files is a bundle of static files under one prefix, e.g. "/static/". It is an http.Handler.
type Files struct {
	prefix string
	fsys   fs.FS
	kit    bool // the kit's own CSS is in the bundle as KitCSS
	filled bool // WithFilledIcons: set icon.FilledFontURL once all options are known

	once    sync.Once
	version string // over the files of fsys, without kit.css
	files   map[string]*file

	// kit.css is built on first need of kit.css itself (loadKit), not by load: Dir, Version and the other
	// URLs are often asked for in an init(), before the packages initialised later have registered their
	// CSS (issue #166).
	kitOnce sync.Once
	kitFile *file
}

type file struct {
	raw  []byte
	gz   []byte // nil: not sent compressed with gzip
	br   []byte // nil: no brotli sibling
	typ  string
	etag string // without quotes: hash of the content
}

// New serves the files of fsys under prefix, which starts and ends with "/". The files are read and
// compressed on first use and kept in memory; fsys is meant to be an embed.FS (or a part of one).
func New(prefix string, fsys fs.FS, opts ...Option) *Files {
	if !strings.HasPrefix(prefix, "/") || !strings.HasSuffix(prefix, "/") {
		panic("static: the prefix needs / at start and end: " + prefix)
	}
	d := &Files{prefix: prefix, fsys: fsys}
	for _, o := range opts {
		o(d)
	}
	// Work that reads the bundle comes after all options, so their order does not matter: the bundle's
	// version includes kit.css only once WithKitCSS has run (found by Vergabe).
	if d.filled && icon.FilledFontURL == "" {
		if _, err := fs.Stat(d.fsys, FilledIcons); err == nil {
			icon.FilledFontURL = d.filledFontURL()
		}
	}
	return d
}

// filledFontURL is the address of the bundle's filled font for icon.FilledFontURL. With WithKitCSS the
// font's @font-face is in kit.css, and kit.css is part of the bundle's version: the versioned address
// needs the version, the version needs kit.css, so asking for it here built kit.css while FilledFontURL
// was still empty and kept the CDN address in it (issue #105). An address relative to kit.css needs no
// version and resolves within kit.css's own version. Without WithKitCSS the CSS is inline in each page,
// where only the full versioned address works.
func (d *Files) filledFontURL() string {
	if d.kit {
		return strings.Repeat("../", strings.Count(KitCSS, "/")) + FilledIcons
	}
	return d.URL(FilledIcons)
}

// Options only record what they ask for; New acts on them once all are set.

// An Option configures New.
type Option func(*Files)

// KitCSS is the bundle's name of the kit's own CSS with WithKitCSS.
const KitCSS = "kit/kit.css"

// WithKitCSS puts the kit's own CSS (sidebar, shell, blocks, icon sizing …) into the bundle as one file,
// KitCSS, instead of inline in every page: the browser caches it like Tabler's CSS, and a
// Content-Security-Policy needs no nonce for it. The file holds the CSS of the packages linked into the
// program, and only those. Head links it; a page that does not use Head links Kit.
//
// It switches the inline CSS off for the whole program: pages without the link then lack the kit's CSS.
func WithKitCSS() Option {
	return func(d *Files) {
		d.kit = true
		csp.SetExternal(true)
	}
}

// FilledIcons is the bundle's name of the filled icons' webfont, as cmd/static writes it.
const FilledIcons = "icons/fonts/tabler-icons-filled.woff2"

// WithFilledIcons loads the filled icons' webfont (icon.Props.Filled) from the bundle instead of cdn.Base,
// when the bundle has it (cmd/static writes it): it sets icon.FilledFontURL for the whole program, unless
// the app set it already. With WithKitCSS the address is relative to kit.css. The browser fetches the font only on a page with a filled icon.
func WithFilledIcons() Option {
	return func(d *Files) { d.filled = true }
}

func (d *Files) load() {
	d.once.Do(func() {
		d.files = map[string]*file{}
		var names []string
		err := fs.WalkDir(d.fsys, ".", func(p string, e fs.DirEntry, err error) error {
			if err != nil || e.IsDir() {
				return err
			}
			if isSibling(d.fsys, p) {
				return nil // read with its file below
			}
			b, err := fs.ReadFile(d.fsys, p)
			if err != nil {
				return err
			}
			h := sha256.Sum256(b)
			f := &file{raw: b, typ: contentType(p), etag: hex.EncodeToString(h[:8])}
			if compressible[path.Ext(p)] {
				f.br, _ = fs.ReadFile(d.fsys, p+".br")
				f.gz, _ = fs.ReadFile(d.fsys, p+".gz")
				if f.br == nil && f.gz == nil { // no siblings (the tool was not run): gzip once
					if gz := gzipped(b); len(gz) < len(b)*9/10 {
						f.gz = gz
					}
				}
			}
			d.files[p] = f
			names = append(names, p)
			return nil
		})
		if err != nil {
			panic("static: " + err.Error())
		}
		if d.kit { // kit.css is built lazily (loadKit); a file of fsys with its name is replaced there
			delete(d.files, KitCSS)
			names = without(names, KitCSS)
		}
		sort.Strings(names)
		h := sha256.New()
		for _, n := range names {
			h.Write([]byte(n + "\x00" + d.files[n].etag + "\x00"))
		}
		d.version = hex.EncodeToString(h.Sum(nil))[:12]
	})
}

// isSibling reports whether p is the .br or .gz file of a compressible file of the bundle.
func isSibling(fsys fs.FS, p string) bool {
	base, ok := strings.CutSuffix(p, ".br")
	if !ok {
		base, ok = strings.CutSuffix(p, ".gz")
	}
	if !ok || !compressible[path.Ext(base)] {
		return false
	}
	_, err := fs.Stat(fsys, base)
	return err == nil
}

func without(names []string, n string) []string {
	out := names[:0]
	for _, x := range names {
		if x != n {
			out = append(out, x)
		}
	}
	return out
}

// loadKit builds kit.css from the CSS registered so far, once. CSS registered later is missing from it,
// which csp reports once.
func (d *Files) loadKit() {
	d.load()
	d.kitOnce.Do(func() {
		csp.Freeze(true)
		b := []byte(csp.All())
		h := sha256.Sum256(b)
		// Generated at run time: gzip from the standard library, once (about 54 KB). The brotli encoder
		// would add 0.8 MB to every program that links this package.
		d.kitFile = &file{raw: b, gz: gzipped(b), typ: contentType(KitCSS), etag: hex.EncodeToString(h[:8])}
	})
}

// file finds a file of the bundle; kit.css (with WithKitCSS) is built on the first ask for it.
func (d *Files) file(name string) *file {
	d.load()
	if d.kit && name == KitCSS {
		d.loadKit()
		return d.kitFile
	}
	return d.files[name]
}

func contentType(p string) string {
	if t, ok := types[path.Ext(p)]; ok {
		return t
	}
	if t := mime.TypeByExtension(path.Ext(p)); t != "" {
		return t
	}
	return "application/octet-stream"
}

func gzipped(b []byte) []byte {
	var buf bytes.Buffer
	w, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	_, _ = w.Write(b)
	_ = w.Close()
	return buf.Bytes()
}

// Version is the hash over all files of the bundle (12 hex digits). With WithKitCSS it does not include
// kit.css, so asking for it (in an init() too) does not fix kit.css; kit.css's address carries the
// hash of its content (?v=), which changes with the CSS.
func (d *Files) Version() string {
	d.load()
	return d.version
}

// URL is the versioned address of a file, e.g. URL("app.css") = "/static/v3f…/app.css". A file that is not
// in the bundle gets its address without version (and a 404 there); check with [Files.Has] in a test.
func (d *Files) URL(name string) string {
	if d.kit && name == KitCSS {
		// kit.css stays in the bundle's version folder (the font relative to it resolves there); the hash
		// of its content is in the address.
		d.loadKit()
		return d.prefix + "v" + d.version + "/" + name + "?v=" + d.kitFile.etag
	}
	d.load()
	if _, ok := d.files[name]; !ok {
		return d.prefix + name
	}
	return d.prefix + "v" + d.version + "/" + name
}

// Dir is the versioned address of a folder of the bundle, e.g. Dir("npm/") = "/static/v3f…/npm/". Point
// cdn.Base at it when cmd/vendor wrote the plugins and fonts there, so they are cached and compressed like
// the other files.
func (d *Files) Dir(dir string) string {
	d.load()
	dir = strings.Trim(dir, "/")
	if dir != "" {
		dir += "/"
	}
	return d.prefix + "v" + d.version + "/" + dir
}

// Has reports whether the bundle has the file.
func (d *Files) Has(name string) bool {
	d.load()
	if d.kit && name == KitCSS {
		return true
	}
	_, ok := d.files[name]
	return ok
}

// isVersion: "v" and 12 hex digits.
func isVersion(s string) bool {
	if len(s) != 13 || s[0] != 'v' {
		return false
	}
	for _, c := range s[1:] {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

// ServeHTTP sends a file (GET and HEAD); paths without a file (directories too) are 404.
func (d *Files) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	d.load()
	rest, ok := strings.CutPrefix(r.URL.Path, d.prefix)
	if !ok {
		http.NotFound(w, r)
		return
	}
	cache := CacheUnversioned
	if seg, after, ok := strings.Cut(rest, "/"); ok && isVersion(seg) {
		rest, cache = after, CacheOtherVersion
		if seg[1:] == d.version {
			cache = CacheVersioned
		}
	}
	f := d.file(rest)
	if f == nil {
		http.NotFound(w, r)
		return
	}
	if v := r.URL.Query().Get("v"); cache == CacheUnversioned && len(v) >= 12 && strings.HasPrefix(f.etag, v) {
		cache = CacheVersioned
	}
	if d.kit && rest == KitCSS && cache == CacheVersioned {
		// kit.css can change within one bundle version (CSS registered later), so only its address with the
		// current content hash is immutable.
		if v := r.URL.Query().Get("v"); len(v) < 12 || !strings.HasPrefix(f.etag, v) {
			cache = CacheOtherVersion
		}
	}
	h := w.Header()
	h.Set("Cache-Control", cache)
	h.Set("Content-Type", f.typ)
	h.Set("X-Content-Type-Options", "nosniff")
	body, etag := f.raw, f.etag
	if f.gz != nil || f.br != nil {
		h.Add("Vary", "Accept-Encoding")
		switch {
		case f.br != nil && accepts(r, "br"):
			body, etag = f.br, etag+"-br"
			h.Set("Content-Encoding", "br")
		case f.gz != nil && accepts(r, "gzip"):
			body, etag = f.gz, etag+"-gz"
			h.Set("Content-Encoding", "gzip")
		}
	}
	h.Set("ETag", `"`+etag+`"`)
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(body))
}

// accepts: Accept-Encoding names the encoding (or *) without q=0.
func accepts(r *http.Request, encoding string) bool {
	for _, part := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		name, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		name = strings.ToLower(strings.TrimSpace(name))
		if name != encoding && name != "*" {
			continue
		}
		if q, ok := strings.CutPrefix(strings.ReplaceAll(params, " ", ""), "q="); ok {
			if v, err := strconv.ParseFloat(q, 64); err == nil && v == 0 {
				return false
			}
		}
		return true
	}
	return false
}
