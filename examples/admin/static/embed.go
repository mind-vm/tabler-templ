// Package static embeds the files Kontor serves itself: Tabler's CSS and JS, the icon subset (written by
// go tool static, see the README) and the app's own stylesheet. Nothing is loaded from a CDN (AD-15).
package static

import (
	"embed"
	"io/fs"
)

//go:embed all:core all:icons all:npm kontor.css
var embedded embed.FS

// FS is the bundle, rooted at the files themselves (core/, icons/, kontor.css), for static.New.
func FS() fs.FS { return embedded }
