// Command static fetches Tabler for an app that serves it itself (package static): Tabler's CSS and JS
// and the icon webfont, in the versions this module is built against, cut down to the icons the app uses.
// The whole webfont is 500 KB of woff2 and 210 KB of CSS for 5,000 icons; an app with 50 icons needs about
// 10 KB.
//
//	go get -tool github.com/mind-vm/tabler-templ/cmd/static  # at the app's tabler-templ version
//	go tool static [-out static] [-css tabler,tabler-vendors] [packages]
//	go tool static -check [-out static] [packages]
//
// It writes the layout package static expects (static.CoreDir, static.IconsCSS):
//
//	<out>/core/css/tabler.min.css …, core/js/tabler.min.js, core/js/tabler-theme.min.js
//	<out>/icons/tabler-icons.min.css, icons/fonts/tabler-icons.woff2, icons/LICENSE
//	<out>/icons/fonts/tabler-icons-filled.woff2 (the used icons that have a filled variant; static.WithFilledIcons)
//
// The icons are the ti-… classes named in the packages (default ./...) and everything they import,
// tabler-templ's components included: their .go files (without generated ones), .templ files and
// embedded .html and .js files. -dir adds directories whose text files are read too (templates, scripts,
// configuration such as JSON, YAML or HCL that names icons), -keep icons that are only put together at
// run time ("ti-" + name). Run it again after using a new icon; -check
// fails when a used icon is missing from the subset or a font is broken, e.g. in CI or a test; it needs no
// network. -icons=all keeps the whole webfonts. Downloads come from jsDelivr.
//
// It also writes a .br and a .gz file next to every compressible file in <out> (CSS, JS, SVG, JSON, text,
// source maps; the app's own files and cmd/vendor's too, not woff2 or images) where compression pays.
// Package static sends them as they are, so the program needs no brotli encoder and the first response
// after the start is already brotli. -check fails when one is missing or does not decompress to its file
// (stale); -compress only writes them, after cmd/vendor or an edit of the app's own CSS.
package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/mind-vm/tabler-templ/static"
	"github.com/mind-vm/tabler-templ/versions"
)

var (
	coreURL  = "https://cdn.jsdelivr.net/npm/@tabler/core@" + versions.Tabler + "/"
	iconsURL = "https://cdn.jsdelivr.net/npm/@tabler/icons-webfont@" + versions.Icons + "/"
)

// iconsFont is the icon font next to static.IconsCSS.
const iconsFont = "icons/fonts/tabler-icons.woff2"

// stylesheets are the names -css takes: Tabler's stylesheets that assets.Props switches on.
var stylesheets = []string{"tabler", "tabler-flags", "tabler-payments", "tabler-socials", "tabler-marketing",
	"tabler-themes", "tabler-vendors"}

func main() {
	out := flag.String("out", "static", "directory to write to: the root of the bundle (static.New), which may hold the app's own files too")
	cssList := flag.String("css", "tabler", "Tabler stylesheets to fetch, comma-separated: "+strings.Join(stylesheets, ", "))
	rtl := flag.Bool("rtl", false, "also fetch the right-to-left stylesheets")
	icons := flag.String("icons", "used", `"used": only the icons the packages use; "all": the whole webfont`)
	dirs := flag.String("dir", "", "more directories to scan for ti-… classes, comma-separated: every text file in them (templates, scripts, configuration)")
	keep := flag.String("keep", "", "icons to keep in any case, comma-separated, e.g. ti-user,ti-star")
	check := flag.Bool("check", false, "fetch nothing; fail when a used icon is missing from <out>, a font there is broken, or a .br/.gz file is missing or stale")
	compress := flag.Bool("compress", false, "fetch nothing; only write the .br and .gz files of everything in <out> (after cmd/vendor, or for the app's own files)")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: static [flags] [packages]")
		flag.PrintDefaults()
	}
	flag.Parse()
	pkgs := flag.Args()
	if len(pkgs) == 0 {
		pkgs = []string{"./..."}
	}
	if *compress {
		n, err := compressTree(*out)
		if err != nil {
			fmt.Fprintln(os.Stderr, "static:", err)
			os.Exit(1)
		}
		fmt.Printf("%d files compressed (.br, .gz) in %s\n", n, *out)
		return
	}
	if err := run(*out, split(*cssList), *rtl, *icons, pkgs, split(*dirs), split(*keep), *check); err != nil {
		fmt.Fprintln(os.Stderr, "static:", err)
		os.Exit(1)
	}
}

func split(s string) []string {
	var r []string
	for _, x := range strings.Split(s, ",") {
		if x = strings.TrimSpace(x); x != "" {
			r = append(r, x)
		}
	}
	return r
}

// run fetches (or, with check, only checks) and then writes (or checks) the .br and .gz files next to the
// compressible files of out, those of the app and of cmd/vendor included.
func run(out string, css []string, rtl bool, icons string, pkgs, dirs, keep []string, check bool) error {
	if err := runIcons(out, css, rtl, icons, pkgs, dirs, keep, check); err != nil {
		return err
	}
	if check {
		return checkCompressed(out)
	}
	n, err := compressTree(out)
	if err == nil {
		fmt.Printf("%d files compressed (.br, .gz) in %s\n", n, out)
	}
	return err
}

func runIcons(out string, css []string, rtl bool, icons string, pkgs, dirs, keep []string, check bool) error {
	if icons != "used" && icons != "all" {
		return fmt.Errorf("-icons is used or all, not %q", icons)
	}
	var used map[string]bool
	if icons == "used" {
		var err error
		if used, err = usedIcons(pkgs, dirs, out); err != nil {
			return err
		}
		for _, k := range keep {
			used[k] = true
		}
	}
	if check {
		if used == nil {
			return nil
		}
		b, err := os.ReadFile(filepath.Join(out, static.IconsCSS))
		if err != nil {
			return err
		}
		if allIcons(string(b)) {
			return nil
		}
		if missing := missingIcons(used, knownIcons(), glyphs(string(b))); len(missing) > 0 {
			return fmt.Errorf("used but not in %s, run cmd/static again: %s", out, strings.Join(missing, " "))
		}
		f, err := os.ReadFile(filepath.Join(out, iconsFont))
		if err != nil {
			return err
		}
		if err := checkFont(f, nil, nil); err != nil {
			return fmt.Errorf("%s: %w, run cmd/static again", iconsFont, err)
		}
		if f, err := os.ReadFile(filepath.Join(out, static.FilledIcons)); err == nil {
			if err := checkFont(f, nil, nil); err != nil {
				return fmt.Errorf("%s: %w, run cmd/static again", static.FilledIcons, err)
			}
			missing, err := missingFilled(used, f)
			if err != nil {
				return err
			}
			if len(missing) > 0 {
				return fmt.Errorf("used but not in %s, run cmd/static again: %s", static.FilledIcons, strings.Join(missing, " "))
			}
		}
		return nil
	}

	var files []string
	for _, name := range css {
		if !contains(stylesheets, name) {
			return fmt.Errorf("unknown stylesheet %q (one of %s)", name, strings.Join(stylesheets, ", "))
		}
		files = append(files, "css/"+name+".min.css")
		if rtl {
			files = append(files, "css/"+name+".rtl.min.css")
		}
	}
	files = append(files, "js/tabler.min.js", "js/tabler-theme.min.js")
	for _, f := range files {
		b, err := fetch(coreURL + "dist/" + f)
		if err != nil {
			return err
		}
		if err := write(filepath.Join(out, static.CoreDir, f), b); err != nil {
			return err
		}
	}
	// Tabler's own files carry their license in a comment; the icon font's is a file next to it.
	license, err := fetch(iconsURL + "LICENSE")
	if err != nil {
		return err
	}
	if err := write(filepath.Join(out, "icons/LICENSE"), license); err != nil {
		return err
	}

	cssB, err := fetch(iconsURL + "dist/tabler-icons.min.css")
	if err != nil {
		return err
	}
	fontB, err := fetch(iconsURL + "dist/fonts/tabler-icons.woff2")
	if err != nil {
		return err
	}
	var n int
	if used == nil {
		cssB, n = []byte(fontOnlyWOFF2(string(cssB))), len(glyphs(string(cssB)))
	} else {
		var s string
		s, fontB, n, err = subset(string(cssB), fontB, used)
		if err != nil {
			return err
		}
		cssB = []byte(s)
	}
	if err := write(filepath.Join(out, static.IconsCSS), cssB); err != nil {
		return err
	}
	if err := write(filepath.Join(out, iconsFont), fontB); err != nil {
		return err
	}
	fmt.Printf("Tabler %s and %d icons (%s font, %s CSS) in %s\n", versions.Tabler, n, kb(len(fontB)), kb(len(cssB)), out)

	// The filled icons (icon.Props.Filled) have a webfont of their own, which static.WithFilledIcons loads.
	// Whether an icon is drawn filled is decided at run time, so the subset has the filled variant of every
	// used icon that has one; without any, the file is left out (and an old one removed).
	filled, err := fetch(iconsURL + "dist/fonts/tabler-icons-filled.woff2")
	if err != nil {
		return err
	}
	name := filepath.Join(out, static.FilledIcons)
	if used != nil {
		var nf int
		if filled, nf, err = filledSubset(filled, used); err != nil {
			return err
		}
		if filled == nil {
			if err := os.Remove(name); err != nil && !os.IsNotExist(err) {
				return err
			}
			fmt.Println("no used icon has a filled variant: no filled font")
			return nil
		}
		fmt.Printf("%d filled icons (%s font)\n", nf, kb(len(filled)))
	}
	return write(name, filled)
}

// missingIcons are the used icons of the webfont (all) that are not in the subset (have), sorted.
func missingIcons(used map[string]bool, all, have map[string]rune) []string {
	var missing []string
	for k := range used {
		_, icon := all[k]
		if _, ok := have[k]; icon && !ok {
			missing = append(missing, k)
		}
	}
	sort.Strings(missing)
	return missing
}

// allIcons reports whether css is the whole webfont (written with -icons=all); -check passes then.
func allIcons(css string) bool { return !strings.Contains(css, subsetMarker) }

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func kb(n int) string { return fmt.Sprintf("%.1f KB", float64(n)/1024) }

var client = &http.Client{Timeout: time.Minute}

func fetch(url string) ([]byte, error) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, resp.Status)
	}
	return io.ReadAll(resp.Body)
}

func write(name string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return err
	}
	return os.WriteFile(name, b, 0o644)
}
