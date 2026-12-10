package tablertempl_test

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/accordion"
	"github.com/mind-vm/tabler-templ/alert"
	"github.com/mind-vm/tabler-templ/avatar"
	"github.com/mind-vm/tabler-templ/badge"
	"github.com/mind-vm/tabler-templ/breadcrumb"
	"github.com/mind-vm/tabler-templ/button"
	"github.com/mind-vm/tabler-templ/calendar"
	"github.com/mind-vm/tabler-templ/card"
	"github.com/mind-vm/tabler-templ/carousel"
	"github.com/mind-vm/tabler-templ/chart"
	"github.com/mind-vm/tabler-templ/chat"
	"github.com/mind-vm/tabler-templ/clipboard"
	"github.com/mind-vm/tabler-templ/colorpicker"
	"github.com/mind-vm/tabler-templ/colorswatch"
	"github.com/mind-vm/tabler-templ/command"
	"github.com/mind-vm/tabler-templ/datagrid"
	"github.com/mind-vm/tabler-templ/datatable"
	"github.com/mind-vm/tabler-templ/datepicker"
	"github.com/mind-vm/tabler-templ/deadline"
	"github.com/mind-vm/tabler-templ/divider"
	"github.com/mind-vm/tabler-templ/dropdown"
	"github.com/mind-vm/tabler-templ/dropzone"
	"github.com/mind-vm/tabler-templ/empty"
	"github.com/mind-vm/tabler-templ/flag"
	"github.com/mind-vm/tabler-templ/flowit"
	"github.com/mind-vm/tabler-templ/form"
	"github.com/mind-vm/tabler-templ/hovergallery"
	"github.com/mind-vm/tabler-templ/htmx"
	"github.com/mind-vm/tabler-templ/icon"
	"github.com/mind-vm/tabler-templ/iconlist"
	"github.com/mind-vm/tabler-templ/inputmask"
	"github.com/mind-vm/tabler-templ/legend"
	"github.com/mind-vm/tabler-templ/lightbox"
	"github.com/mind-vm/tabler-templ/listgroup"
	"github.com/mind-vm/tabler-templ/mapview"
	"github.com/mind-vm/tabler-templ/mark"
	"github.com/mind-vm/tabler-templ/mention"
	"github.com/mind-vm/tabler-templ/mockup"
	"github.com/mind-vm/tabler-templ/modal"
	"github.com/mind-vm/tabler-templ/nav"
	"github.com/mind-vm/tabler-templ/offcanvas"
	"github.com/mind-vm/tabler-templ/pagination"
	"github.com/mind-vm/tabler-templ/pattern"
	"github.com/mind-vm/tabler-templ/payment"
	"github.com/mind-vm/tabler-templ/player"
	"github.com/mind-vm/tabler-templ/progress"
	"github.com/mind-vm/tabler-templ/prose"
	"github.com/mind-vm/tabler-templ/rangeslider"
	"github.com/mind-vm/tabler-templ/rating"
	"github.com/mind-vm/tabler-templ/ribbon"
	"github.com/mind-vm/tabler-templ/selectbox"
	"github.com/mind-vm/tabler-templ/shape"
	"github.com/mind-vm/tabler-templ/shimmer"
	"github.com/mind-vm/tabler-templ/sidebar"
	"github.com/mind-vm/tabler-templ/signal"
	"github.com/mind-vm/tabler-templ/signature"
	"github.com/mind-vm/tabler-templ/social"
	"github.com/mind-vm/tabler-templ/sparkline"
	"github.com/mind-vm/tabler-templ/spinner"
	"github.com/mind-vm/tabler-templ/status"
	"github.com/mind-vm/tabler-templ/steps"
	"github.com/mind-vm/tabler-templ/switchicon"
	"github.com/mind-vm/tabler-templ/table"
	"github.com/mind-vm/tabler-templ/tag"
	"github.com/mind-vm/tabler-templ/timeline"
	"github.com/mind-vm/tabler-templ/toast"
	"github.com/mind-vm/tabler-templ/tracking"
	"github.com/mind-vm/tabler-templ/upload"
	"github.com/mind-vm/tabler-templ/vectormap"
	"github.com/mind-vm/tabler-templ/wysiwyg"
)

// TestNoDuplicateAttributes is a generic sweep: every exported component whose Props carry Attributes is
// rendered with a zero Props plus the attributes id, type, title and role, and no element may then carry
// an attribute name twice (a passed attribute replaces the component's own default).
// When you add a component with Attributes, add it here.
func TestNoDuplicateAttributes(t *testing.T) {
	ctx := templ.WithChildren(context.Background(), templ.Raw("child"))
	passed := func() templ.Attributes {
		return templ.Attributes{"id": "x-id", "type": "x-type", "title": "x-title", "role": "x-role"}
	}
	cases := []struct {
		name string
		make func(a templ.Attributes) templ.Component
	}{
		// Components with more than one argument.
		{"accordion.Accordion", func(a templ.Attributes) templ.Component {
			return accordion.Accordion(accordion.Props{Attributes: a}, []accordion.Item{{Key: "a", Title: "A"}})
		}},
		{"breadcrumb.Breadcrumb", func(a templ.Attributes) templ.Component {
			return breadcrumb.Breadcrumb(breadcrumb.Props{Attributes: a}, []breadcrumb.Crumb{{}})
		}},
		{"carousel.Carousel", func(a templ.Attributes) templ.Component {
			return carousel.Carousel(carousel.Props{Attributes: a}, []carousel.Slide{{}})
		}},
		{"hovergallery.Gallery", func(a templ.Attributes) templ.Component {
			return hovergallery.Gallery(hovergallery.Props{Attributes: a}, []hovergallery.Image{{}})
		}},
		{"mark.Text", func(a templ.Attributes) templ.Component {
			return mark.Text(mark.Kind("x"), "t", mark.TextProps{Attributes: a})
		}},
		{"shape.Shape", func(a templ.Attributes) templ.Component { return shape.Shape("circle", shape.Props{Attributes: a}) }},
		{"steps.Steps", func(a templ.Attributes) templ.Component {
			return steps.Steps(steps.Props{Attributes: a}, []steps.Step{{}})
		}},
		{"tracking.Tracking", func(a templ.Attributes) templ.Component {
			return tracking.Tracking(tracking.Props{Attributes: a}, []tracking.Block{{}})
		}},
		{"form.Select/option", func(a templ.Attributes) templ.Component {
			return form.Select(form.SelectProps{Attributes: a, Options: []form.Option{{Value: "v", Label: "L", Attributes: a}}})
		}},
		{"icon.Icon", func(a templ.Attributes) templ.Component { return icon.Icon("ti-star", icon.Props{Attributes: a}) }},
		{"icon.Icon/label", func(a templ.Attributes) templ.Component {
			return icon.Icon("ti-star", icon.Props{Label: "L", Attributes: a})
		}},
		{"icon.Icon/filled", func(a templ.Attributes) templ.Component {
			return icon.Icon("ti-star-filled", icon.Props{Label: "L", Attributes: a})
		}},
		{"icon.Icon/filled-decorative", func(a templ.Attributes) templ.Component {
			return icon.Icon("ti-star-filled", icon.Props{Attributes: a})
		}},
		{"social.Social", func(a templ.Attributes) templ.Component {
			return social.Social("github", social.Props{Label: "L", Attributes: a})
		}},
		{"flag.Flag", func(a templ.Attributes) templ.Component {
			return flag.Flag("de", flag.Props{Label: "L", Attributes: a})
		}},
		{"payment.Payment", func(a templ.Attributes) templ.Component {
			return payment.Payment("visa", payment.Props{Label: "L", Attributes: a})
		}},
		{"alert.Alert", func(a templ.Attributes) templ.Component { return alert.Alert(alert.Props{Attributes: a}) }},
		{"avatar.Avatar", func(a templ.Attributes) templ.Component { return avatar.Avatar(avatar.Props{Attributes: a}) }},
		{"avatar.List", func(a templ.Attributes) templ.Component { return avatar.List(avatar.ListProps{Attributes: a}) }},
		{"avatar.Upload", func(a templ.Attributes) templ.Component { return avatar.Upload(avatar.UploadProps{Attributes: a}) }},
		{"badge.Badge", func(a templ.Attributes) templ.Component { return badge.Badge(badge.Props{Attributes: a}) }},
		{"badge.List", func(a templ.Attributes) templ.Component { return badge.List(badge.ListProps{Attributes: a}) }},
		{"button.Actions", func(a templ.Attributes) templ.Component { return button.Actions(button.ListProps{Attributes: a}) }},
		{"button.Button", func(a templ.Attributes) templ.Component { return button.Button(button.Props{Attributes: a}) }},
		{"button.Check", func(a templ.Attributes) templ.Component { return button.Check(button.CheckProps{Attributes: a}) }},
		{"button.Group", func(a templ.Attributes) templ.Component { return button.Group(button.GroupProps{Attributes: a}) }},
		{"button.List", func(a templ.Attributes) templ.Component { return button.List(button.ListProps{Attributes: a}) }},
		{"calendar.Calendar", func(a templ.Attributes) templ.Component { return calendar.Calendar(calendar.Props{Attributes: a}) }},
		{"card.Actions", func(a templ.Attributes) templ.Component { return card.Actions(card.Props{Attributes: a}) }},
		{"card.Body", func(a templ.Attributes) templ.Component { return card.Body(card.Props{Attributes: a}) }},
		{"card.Card", func(a templ.Attributes) templ.Component { return card.Card(card.Props{Attributes: a}) }},
		{"card.Footer", func(a templ.Attributes) templ.Component { return card.Footer(card.Props{Attributes: a}) }},
		{"card.Header", func(a templ.Attributes) templ.Component { return card.Header(card.Props{Attributes: a}) }},
		{"card.Subtitle", func(a templ.Attributes) templ.Component { return card.Subtitle(card.Props{Attributes: a}) }},
		{"card.Title", func(a templ.Attributes) templ.Component { return card.Title(card.Props{Attributes: a}) }},
		{"chat.ScrollAnchor", func(a templ.Attributes) templ.Component {
			return chat.ScrollAnchor(chat.ScrollAnchorProps{Attributes: a})
		}},
		{"chart.Chart", func(a templ.Attributes) templ.Component { return chart.Chart(chart.Props{Attributes: a}) }},
		{"clipboard.Button", func(a templ.Attributes) templ.Component { return clipboard.Button(clipboard.Props{Attributes: a}) }},
		{"colorpicker.Input", func(a templ.Attributes) templ.Component { return colorpicker.Input(colorpicker.Props{Attributes: a}) }},
		{"colorswatch.Gradient", func(a templ.Attributes) templ.Component {
			return colorswatch.Gradient(colorswatch.GradientProps{Attributes: a})
		}},
		{"datagrid.Grid", func(a templ.Attributes) templ.Component { return datagrid.Grid(datagrid.Props{Attributes: a}) }},
		{"datatable.Table", func(a templ.Attributes) templ.Component { return datatable.Table(datatable.Props{Attributes: a}) }},
		{"datepicker.Input", func(a templ.Attributes) templ.Component { return datepicker.Input(datepicker.Props{Attributes: a}) }},
		{"deadline.Deadline", func(a templ.Attributes) templ.Component { return deadline.Deadline(deadline.Props{Attributes: a}) }},
		{"divider.Text", func(a templ.Attributes) templ.Component { return divider.Text(divider.Props{Attributes: a}) }},
		{"dropdown.Check", func(a templ.Attributes) templ.Component { return dropdown.Check(dropdown.CheckProps{Attributes: a}) }},
		{"dropdown.Dropdown", func(a templ.Attributes) templ.Component { return dropdown.Dropdown(dropdown.Props{Attributes: a}) }},
		{"dropdown.Item", func(a templ.Attributes) templ.Component { return dropdown.Item(dropdown.ItemProps{Attributes: a}) }},
		{"dropdown.Menu", func(a templ.Attributes) templ.Component { return dropdown.Menu(dropdown.MenuProps{Attributes: a}) }},
		{"dropdown.Text", func(a templ.Attributes) templ.Component { return dropdown.Text(dropdown.ItemProps{Attributes: a}) }},
		{"dropzone.Dropzone", func(a templ.Attributes) templ.Component { return dropzone.Dropzone(dropzone.Props{Attributes: a}) }},
		{"empty.Empty", func(a templ.Attributes) templ.Component { return empty.Empty(empty.Props{Attributes: a}) }},
		{"form.AddonButton", func(a templ.Attributes) templ.Component {
			return form.AddonButton(form.AddonButtonProps{Attributes: a})
		}},
		{"form.Check", func(a templ.Attributes) templ.Component { return form.Check(form.CheckProps{Attributes: a}) }},
		{"form.CheckInput", func(a templ.Attributes) templ.Component { return form.CheckInput(form.CheckProps{Attributes: a}) }},
		{"form.ColorCheck", func(a templ.Attributes) templ.Component { return form.ColorCheck(form.ColorCheckProps{Attributes: a}) }},
		{"form.TimeInput", func(a templ.Attributes) templ.Component {
			return form.TimeInput(form.TimeInputProps{Attributes: a, ID: "t", Name: "n", Value: "09:00", Min: "08:00", Max: "18:00", Step: 15 * time.Minute})
		}},
		{"form.TimeRange", func(a templ.Attributes) templ.Component {
			return form.TimeRange(form.TimeRangeProps{Attributes: a, ID: "t", Name: "n", From: "09:00", To: "10:00"})
		}},
		{"form.Repeater", func(a templ.Attributes) templ.Component {
			return form.Repeater(form.RepeaterProps{Attributes: a, Name: "items", Min: 1, Max: 3, Sortable: true, Label: "L", Row: itemRow})
		}},
		{"form.Combobox", func(a templ.Attributes) templ.Component {
			return form.Combobox(form.ComboboxProps{Attributes: a, ID: "c", Name: "n", Label: "L", Placeholder: "P"})
		}},
		{"form.ComboboxGroup", func(a templ.Attributes) templ.Component {
			return form.ComboboxGroup(form.ComboboxGroupProps{Attributes: a, Label: "G"})
		}},
		{"form.ComboboxOption", func(a templ.Attributes) templ.Component {
			return form.ComboboxOption(form.ComboboxOptionProps{Attributes: a, Value: "v", Title: "T", Icon: "ti-star", Disabled: true, DisabledReason: "R"})
		}},
		{"form.Field", func(a templ.Attributes) templ.Component { return form.Field(form.FieldProps{Attributes: a}) }},
		{"form.Fieldset", func(a templ.Attributes) templ.Component { return form.Fieldset(form.FieldsetProps{Attributes: a}) }},
		{"form.Group", func(a templ.Attributes) templ.Component { return form.Group(form.GroupProps{Attributes: a}) }},
		{"form.ImageCheck", func(a templ.Attributes) templ.Component { return form.ImageCheck(form.ImageCheckProps{Attributes: a}) }},
		{"form.Input", func(a templ.Attributes) templ.Component { return form.Input(form.InputProps{Attributes: a}) }},
		{"form.NumberInput", func(a templ.Attributes) templ.Component {
			return form.NumberInput(form.NumberInputProps{Attributes: a})
		}},
		{"form.OTP", func(a templ.Attributes) templ.Component { return form.OTP(form.OTPProps{Attributes: a}) }},
		{"form.Range", func(a templ.Attributes) templ.Component { return form.Range(form.RangeProps{Attributes: a}) }},
		{"form.Select", func(a templ.Attributes) templ.Component { return form.Select(form.SelectProps{Attributes: a}) }},
		{"form.SelectGroup", func(a templ.Attributes) templ.Component {
			return form.SelectGroup(form.SelectGroupProps{Attributes: a})
		}},
		{"form.SelectItem", func(a templ.Attributes) templ.Component { return form.SelectItem(form.SelectItemProps{Attributes: a}) }},
		{"form.Strength", func(a templ.Attributes) templ.Component { return form.Strength(form.StrengthProps{Attributes: a}) }},
		{"form.Textarea", func(a templ.Attributes) templ.Component { return form.Textarea(form.TextareaProps{Attributes: a}) }},
		{"htmx.DialogBody", func(a templ.Attributes) templ.Component { return htmx.DialogBody(htmx.DialogBodyProps{Attributes: a}) }},
		{"htmx.DialogFooter", func(a templ.Attributes) templ.Component {
			return htmx.DialogFooter(htmx.DialogFooterProps{Attributes: a})
		}},
		{"htmx.DialogHeader", func(a templ.Attributes) templ.Component {
			return htmx.DialogHeader(htmx.DialogHeaderProps{Attributes: a})
		}},
		{"iconlist.List", func(a templ.Attributes) templ.Component { return iconlist.List(iconlist.Props{Attributes: a}) }},
		{"inputmask.Input", func(a templ.Attributes) templ.Component { return inputmask.Input(inputmask.Props{Attributes: a}) }},
		{"legend.Legend", func(a templ.Attributes) templ.Component { return legend.Legend(legend.Props{Attributes: a}) }},
		{"legend.List", func(a templ.Attributes) templ.Component { return legend.List(legend.ListProps{Attributes: a}) }},
		{"lightbox.Link", func(a templ.Attributes) templ.Component { return lightbox.Link(lightbox.Props{Attributes: a}) }},
		{"listgroup.Item", func(a templ.Attributes) templ.Component { return listgroup.Item(listgroup.ItemProps{Attributes: a}) }},
		{"listgroup.List", func(a templ.Attributes) templ.Component { return listgroup.List(listgroup.Props{Attributes: a}) }},
		{"command.Palette", func(a templ.Attributes) templ.Component { return command.Palette(command.Props{Attributes: a}) }},
		{"command.Item", func(a templ.Attributes) templ.Component {
			return command.Results(command.Group{Items: []command.Item{{Href: "/", Attributes: a}, {Action: "/a", Attributes: a}, {Attributes: a}}})
		}},
		{"command.Trigger", func(a templ.Attributes) templ.Component { return command.Trigger(command.TriggerProps{Attributes: a}) }},
		{"command.Shortcuts", func(a templ.Attributes) templ.Component {
			return command.Shortcuts(command.ShortcutsProps{Attributes: a})
		}},
		{"flowit.Editor", func(a templ.Attributes) templ.Component { return flowit.Editor(flowit.Props{Attributes: a}) }},
		{"mapview.Map", func(a templ.Attributes) templ.Component { return mapview.Map(mapview.Props{Attributes: a}) }},
		{"mapview.Marker", func(a templ.Attributes) templ.Component { return mapview.Marker(mapview.MarkerProps{Attributes: a}) }},
		{"mention.Mention", func(a templ.Attributes) templ.Component { return mention.Mention(mention.Props{Attributes: a}) }},
		{"mockup.Browser", func(a templ.Attributes) templ.Component { return mockup.Browser(mockup.Props{Attributes: a}) }},
		{"modal.Modal", func(a templ.Attributes) templ.Component { return modal.Modal(modal.Props{Attributes: a}) }},
		{"nav.Content", func(a templ.Attributes) templ.Component { return nav.Content(nav.Props{Attributes: a}) }},
		{"nav.Item", func(a templ.Attributes) templ.Component { return nav.Item(nav.ItemProps{Attributes: a}) }},
		{"nav.Link", func(a templ.Attributes) templ.Component { return nav.Link(nav.ItemProps{Attributes: a}) }},
		{"nav.Nav", func(a templ.Attributes) templ.Component { return nav.Nav(nav.Props{Attributes: a}) }},
		{"nav.Pane", func(a templ.Attributes) templ.Component { return nav.Pane(nav.PaneProps{Attributes: a}) }},
		{"nav.Segmented", func(a templ.Attributes) templ.Component { return nav.Segmented(nav.SegmentedProps{Attributes: a}) }},
		{"offcanvas.Offcanvas", func(a templ.Attributes) templ.Component { return offcanvas.Offcanvas(offcanvas.Props{Attributes: a}) }},
		{"pagination.Pagination", func(a templ.Attributes) templ.Component {
			return pagination.Pagination(pagination.Props{Attributes: a})
		}},
		{"pattern.Pattern", func(a templ.Attributes) templ.Component { return pattern.Pattern(pattern.Props{Attributes: a}) }},
		{"player.Player", func(a templ.Attributes) templ.Component { return player.Player(player.Props{Attributes: a}) }},
		{"progress.Progress", func(a templ.Attributes) templ.Component { return progress.Progress(progress.Props{Attributes: a}) }},
		{"prose.Prose", func(a templ.Attributes) templ.Component { return prose.Prose(prose.Props{Attributes: a}) }},
		{"rangeslider.Slider", func(a templ.Attributes) templ.Component { return rangeslider.Slider(rangeslider.Props{Attributes: a}) }},
		{"rating.Rating", func(a templ.Attributes) templ.Component { return rating.Rating(rating.Props{Attributes: a}) }},
		{"ribbon.Ribbon", func(a templ.Attributes) templ.Component { return ribbon.Ribbon(ribbon.Props{Attributes: a}) }},
		{"selectbox.Select", func(a templ.Attributes) templ.Component { return selectbox.Select(selectbox.Props{Attributes: a}) }},
		{"shimmer.Shimmer", func(a templ.Attributes) templ.Component { return shimmer.Shimmer(shimmer.Props{Attributes: a}) }},
		{"sidebar.Content", func(a templ.Attributes) templ.Component { return sidebar.Content(sidebar.SectionProps{Attributes: a}) }},
		{"sidebar.Footer", func(a templ.Attributes) templ.Component { return sidebar.Footer(sidebar.SectionProps{Attributes: a}) }},
		{"sidebar.Group", func(a templ.Attributes) templ.Component { return sidebar.Group(sidebar.GroupProps{Attributes: a}) }},
		{"sidebar.Header", func(a templ.Attributes) templ.Component { return sidebar.Header(sidebar.SectionProps{Attributes: a}) }},
		{"sidebar.Item", func(a templ.Attributes) templ.Component { return sidebar.Item(sidebar.ItemProps{Attributes: a}) }},
		{"sidebar.Sidebar", func(a templ.Attributes) templ.Component { return sidebar.Sidebar(sidebar.Props{Attributes: a}) }},
		{"signal.Signal", func(a templ.Attributes) templ.Component { return signal.Signal(signal.Props{Attributes: a}) }},
		{"signature.Pad", func(a templ.Attributes) templ.Component { return signature.Pad(signature.Props{Attributes: a}) }},
		{"sparkline.Sparkline", func(a templ.Attributes) templ.Component { return sparkline.Sparkline(sparkline.Props{Attributes: a}) }},
		{"spinner.Spinner", func(a templ.Attributes) templ.Component { return spinner.Spinner(spinner.Props{Attributes: a}) }},
		{"status.Dot", func(a templ.Attributes) templ.Component { return status.Dot(status.DotProps{Attributes: a}) }},
		{"status.Indicator", func(a templ.Attributes) templ.Component { return status.Indicator(status.DotProps{Attributes: a}) }},
		{"status.Status", func(a templ.Attributes) templ.Component { return status.Status(status.Props{Attributes: a}) }},
		{"switchicon.SwitchIcon", func(a templ.Attributes) templ.Component {
			return switchicon.SwitchIcon(switchicon.Props{Attributes: a})
		}},
		{"table.SortLink", func(a templ.Attributes) templ.Component { return table.SortLink(table.SortLinkProps{Attributes: a}) }},
		{"table.Table", func(a templ.Attributes) templ.Component { return table.Table(table.Props{Attributes: a}) }},
		{"tag.Tag", func(a templ.Attributes) templ.Component { return tag.Tag(tag.Props{Attributes: a}) }},
		{"timeline.Timeline", func(a templ.Attributes) templ.Component { return timeline.Timeline(timeline.Props{Attributes: a}) }},
		{"toast.Container", func(a templ.Attributes) templ.Component { return toast.Container(toast.ContainerProps{Attributes: a}) }},
		{"toast.Toast", func(a templ.Attributes) templ.Component { return toast.Toast(toast.Props{Attributes: a}) }},
		{"upload.Drop", func(a templ.Attributes) templ.Component { return upload.Drop(upload.DropProps{Attributes: a}) }},
		{"vectormap.Map", func(a templ.Attributes) templ.Component { return vectormap.Map(vectormap.Props{Attributes: a}) }},
		{"wysiwyg.Editor", func(a templ.Attributes) templ.Component { return wysiwyg.Editor(wysiwyg.Props{Attributes: a}) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var h string
			assert.NotPanics(t, func() { h = render(t, ctx, tc.make(passed())) })
			assert.Empty(t, duplicateAttrs(h), h)
		})
	}
}

// sweepSkip lists Props types with an Attributes field that the sweep does not render, with the reason.
var sweepSkip = map[string]string{}

// TestSweepIsComplete fails when a package outside blocks/, cmd/, examples/ and internal/ has a type with an
// `Attributes templ.Attributes` field that TestNoDuplicateAttributes does not construct, so a new component
// cannot be forgotten: add a case to the sweep, or an entry with a reason to sweepSkip.
func TestSweepIsComplete(t *testing.T) {
	src, err := os.ReadFile("attrs_sweep_test.go")
	require.NoError(t, err)
	sweep := string(src)
	entries, err := os.ReadDir(".")
	require.NoError(t, err)
	skip := map[string]bool{"blocks": true, "cmd": true, "examples": true, "internal": true}
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") || skip[e.Name()] {
			continue
		}
		fset := token.NewFileSet()
		pkgs, err := parser.ParseDir(fset, e.Name(), func(fi os.FileInfo) bool { return !strings.HasSuffix(fi.Name(), "_test.go") }, 0)
		require.NoError(t, err)
		for pn, pkg := range pkgs {
			for _, f := range pkg.Files {
				for _, decl := range f.Decls {
					gd, ok := decl.(*ast.GenDecl)
					if !ok {
						continue
					}
					for _, s := range gd.Specs {
						ts, ok := s.(*ast.TypeSpec)
						if !ok || !ts.Name.IsExported() {
							continue
						}
						st, ok := ts.Type.(*ast.StructType)
						if !ok || !hasAttributesField(st) {
							continue
						}
						name := pn + "." + ts.Name.Name
						if _, skipped := sweepSkip[name]; skipped {
							continue
						}
						assert.Contains(t, sweep, name+"{", "%s has Attributes but is not in TestNoDuplicateAttributes (add a case, or an entry with a reason to sweepSkip)", name)
					}
				}
			}
		}
	}
}

func hasAttributesField(st *ast.StructType) bool {
	for _, fl := range st.Fields.List {
		for _, n := range fl.Names {
			if n.Name == "Attributes" {
				return true
			}
		}
	}
	return false
}
