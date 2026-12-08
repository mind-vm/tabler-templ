package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/andybalholm/brotli"
)

// compressible are the extensions that get a .br and a .gz file next to them (package static sends
// them). Fonts (woff2) and images are compressed already. Package static does not link a brotli encoder,
// this tool does.
var compressible = map[string]bool{".css": true, ".js": true, ".mjs": true, ".json": true, ".svg": true,
	".txt": true, ".map": true}

// siblingOf returns the file a .br or .gz file belongs to, when that file is compressible.
func siblingOf(name string) (string, bool) {
	base, ok := strings.CutSuffix(name, ".br")
	if !ok {
		base, ok = strings.CutSuffix(name, ".gz")
	}
	return base, ok && compressible[filepath.Ext(base)]
}

func gzipBytes(b []byte) []byte {
	var buf bytes.Buffer
	w, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	_, _ = w.Write(b)
	_ = w.Close()
	return buf.Bytes()
}

func brotliBytes(b []byte) []byte {
	var buf bytes.Buffer
	w := brotli.NewWriterLevel(&buf, brotli.BestCompression)
	_, _ = w.Write(b)
	_ = w.Close()
	return buf.Bytes()
}

// worthIt reports whether compressing pays, like package static: gzip under 90 % of the size.
func worthIt(raw, gz []byte) bool { return len(gz) < len(raw)*9/10 }

// compressFiles are the compressible files of the bundle directory, sorted, and the orphans: siblings
// without their file.
func compressFiles(out string) (files, orphans []string, err error) {
	err = filepath.WalkDir(out, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) && p == out {
				return fs.SkipAll
			}
			return err
		}
		if e.IsDir() {
			return nil
		}
		if base, ok := siblingOf(p); ok {
			if _, err := os.Stat(base); err != nil {
				orphans = append(orphans, p)
			}
			return nil
		}
		if compressible[filepath.Ext(p)] {
			files = append(files, p)
		}
		return nil
	})
	sort.Strings(files)
	return files, orphans, err
}

// compressTree writes <file>.br and <file>.gz next to every compressible file of out where compression
// pays, and removes siblings that are not wanted (the file does not compress, or is gone). A pair that
// already decompresses to its file is left alone, so running it again changes nothing.
func compressTree(out string) (n int, err error) {
	files, orphans, err := compressFiles(out)
	if err != nil {
		return 0, err
	}
	for _, o := range orphans {
		if err := os.Remove(o); err != nil {
			return n, err
		}
	}
	for _, p := range files {
		raw, err := os.ReadFile(p)
		if err != nil {
			return n, err
		}
		gz := gzipBytes(raw)
		if !worthIt(raw, gz) {
			for _, s := range []string{".br", ".gz"} {
				if err := os.Remove(p + s); err != nil && !os.IsNotExist(err) {
					return n, err
				}
			}
			continue
		}
		if siblingMatches(p+".gz", raw, unGzip) == nil && siblingMatches(p+".br", raw, unBrotli) == nil {
			continue
		}
		if err := os.WriteFile(p+".gz", gz, 0o644); err != nil {
			return n, err
		}
		if err := os.WriteFile(p+".br", brotliBytes(raw), 0o644); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

func unGzip(b []byte) ([]byte, error) {
	r, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	return io.ReadAll(r)
}

func unBrotli(b []byte) ([]byte, error) { return io.ReadAll(brotli.NewReader(bytes.NewReader(b))) }

// siblingMatches reads the sibling and checks that it decompresses to raw.
func siblingMatches(name string, raw []byte, decode func([]byte) ([]byte, error)) error {
	b, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	got, err := decode(b)
	if err != nil {
		return err
	}
	if !bytes.Equal(got, raw) {
		return fmt.Errorf("does not match the file")
	}
	return nil
}

// checkCompressed fails when a compressible file of out lacks its .br or .gz file, when one does not
// decompress to its file (stale), or when a sibling is not wanted (orphan, or the file does not
// compress). A missing out is fine.
func checkCompressed(out string) error {
	files, orphans, err := compressFiles(out)
	if err != nil {
		return err
	}
	var problems []string
	for _, o := range orphans {
		problems = append(problems, o+": no file for it")
	}
	for _, p := range files {
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		want := worthIt(raw, gzipBytes(raw))
		for _, s := range []struct {
			ext    string
			decode func([]byte) ([]byte, error)
		}{{".br", unBrotli}, {".gz", unGzip}} {
			_, statErr := os.Stat(p + s.ext)
			switch {
			case want && statErr != nil:
				problems = append(problems, p+s.ext+": missing")
			case want:
				if err := siblingMatches(p+s.ext, raw, s.decode); err != nil {
					problems = append(problems, p+s.ext+": stale ("+err.Error()+")")
				}
			case statErr == nil:
				problems = append(problems, p+s.ext+": not wanted (the file does not compress)")
			}
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("compressed files of %s are not up to date, run cmd/static again (or with -compress):\n  %s",
			out, strings.Join(problems, "\n  "))
	}
	return nil
}
