package reference

import "io/fs"

// StaticFS is the embedded bundle of the reference app (Tabler, htmx, the icons, the fonts), rooted at its
// static folder, for tools and test apps in this repository that need the same files without a CDN.
func StaticFS() fs.FS {
	sub, err := fs.Sub(embedded, "static")
	if err != nil {
		panic(err)
	}
	return sub
}
