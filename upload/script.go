package upload

import (
	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/internal/plugin"
)

// Script shows the chosen file's name, sends forms with Submit, and handles drop areas. Put it after
// Tabler's script. The listener on document is added once per page; drop areas are set up when the page
// is ready and in content swapped in later by htmx, each once (data-kit-ready), so Script may be rendered
// again in swapped content.
func Script() templ.Component {
	return templ.Join(plugin.Once("upload", change), plugin.Start("upload", drop))
}

const change = `document.addEventListener("change", function (e) {
	var f = e.target;
	if (!f.matches || !f.matches("input[type=file]")) return;
	var w = f.closest("[data-kit-upload]"), n = w && w.querySelector("[data-kit-upload-name]");
	if (n) n.textContent = f.files.length ? Array.from(f.files).map(function (x) { return x.name; }).join(", ") : n.dataset.none;
	if (f.hasAttribute("data-kit-upload-submit") && f.files.length && f.form) f.form.requestSubmit ? f.form.requestSubmit() : f.form.submit();
});`

const drop = `function () {
	var zones = document.querySelectorAll("[data-kit-drop]");
	zones.forEach(function (zone) {
		if (zone.hasAttribute("data-kit-ready")) return;
		var form = document.getElementById(zone.dataset.kitDrop), field = form && form.querySelector("input[type=file]");
		if (!field) return;
		zone.setAttribute("data-kit-ready", "");
		var on = function (ev) { if (ev.dataTransfer && Array.from(ev.dataTransfer.types).indexOf("Files") >= 0) { ev.preventDefault(); zone.classList.add("kit-upload-over"); } };
		zone.addEventListener("dragenter", on);
		zone.addEventListener("dragover", on);
		zone.addEventListener("dragleave", function (ev) { if (!zone.contains(ev.relatedTarget)) zone.classList.remove("kit-upload-over"); });
		zone.addEventListener("drop", function (ev) {
			zone.classList.remove("kit-upload-over");
			if (!ev.dataTransfer || !ev.dataTransfer.files.length) return;
			ev.preventDefault();
			field.files = ev.dataTransfer.files;
			field.dispatchEvent(new Event("change", { bubbles: true }));
			var modal = form.closest(".modal"), bs = window.tabler && window.tabler.Modal ? window.tabler : window.bootstrap;
			if (zone.hasAttribute("data-kit-drop-open") && modal && bs) bs.Modal.getOrCreateInstance(modal).show();
			else if (!field.hasAttribute("data-kit-upload-submit")) form.requestSubmit ? form.requestSubmit() : form.submit();
		});
	});
}`
