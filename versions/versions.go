// Package versions pins what this module is built against: the Tabler release, its icons and the
// libraries of Tabler's plugins, all loaded from jsDelivr in these versions. The packages read them from
// here (chart.Version is versions.ECharts …), so a Tabler update changes this file only.
//
// `go run ./internal/tools/versions <tabler checkout>` compares them with the versions Tabler's lockfile
// pins (the npm package after each "npm:"); with -write it updates them. scripts/tabler-update.sh runs it.
package versions

const (
	Tabler = "1.8.1" // npm: @tabler/core
	// TablerCommit is the commit of the Tabler release; the demo reads Tabler's images and data at it.
	TablerCommit = "e3df4e1aaa73a5a6225308802504e10a144fb2d0"
	Icons        = "3.55.0" // npm: @tabler/icons

	MapLibre        = "6.18.0" // npm: maplibre-gl
	VanillaCalendar = "3.4.0"  // npm: vanilla-calendar-pro
	TomSelect       = "2.7.0"  // npm: tom-select
	IMask           = "7.6.1"  // npm: imask
	NoUiSlider      = "15.8.1" // npm: nouislider
	HugeRTE         = "1.0.15" // npm: hugerte
	Dropzone        = "6.3.5"  // npm: dropzone
	Coloris         = "0.25.1" // npm: @melloware/coloris
	SignaturePad    = "5.1.4"  // npm: signature_pad
	StarRating      = "4.3.1"  // npm: star-rating.js
	FullCalendar    = "6.1.22" // npm: fullcalendar
	ListJS          = "2.3.1"  // npm: list.js
	SortableJS      = "1.15.7" // npm: sortablejs
	Driver          = "1.14.0" // npm: driver.js
	Fslightbox      = "3.8.0"  // npm: fslightbox
	Plyr            = "3.8.5"  // npm: plyr
	Typed           = "3.0.0"  // npm: typed.js
	HTMX            = "2.0.11" // npm: htmx.org (not a Tabler plugin: the interactive blocks use it)
)

// Libraries the kit adds itself, not from Tabler's lockfile (the versions tool leaves them alone).
const (
	HTMXSSE = "2.2.4"  // npm: htmx-ext-sse (its 2.x goes with htmx 2.x)
	Motion  ="14.6.0" // npm: motion (motion.dev, formerly Framer Motion), its vanilla build
	Flowit  = "0.6.0"  // npm: @mind-vm/flowit (not on npm yet: github.com/mind-vm/flowit; the release files are embedded, package flowit)
	ECharts = "6.1.0"  // npm: echarts (Apache-2.0; replaces ApexCharts, whose license is not free above USD 2M revenue)
)
