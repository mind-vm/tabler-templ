package theme

import (
	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/internal/plugin"
)

// Script keeps the color mode in step with the cookie (Cookie) in the browser. It belongs in <head>
// before Tabler's theme script; assets.Theme and static.Theme render it. At load, ?theme= (written to
// the cookie) wins over the cookie, which wins over localStorage tabler-theme; the winner goes to
// localStorage, where Tabler's theme script reads it, and a mode only in localStorage seeds the cookie.
// window.kitTheme.save(mode) and clear() write both (layout.ThemeToggle and layout.ThemeSettings call
// them). A click on a link with data-kit-theme-carry appends the current mode as ?theme= to its target.
// The cookie's name and domain come from data-kit-theme-cookie and data-kit-theme-domain on <html>
// (Cookie.Attrs).
func Script() templ.Component { return plugin.Once("theme-cookie", scriptJS) }

const scriptJS = `	var root = document.documentElement;
	var name = root.getAttribute("data-kit-theme-cookie") || "tabler-theme";
	var domain = root.getAttribute("data-kit-theme-domain") || "";
	var modes = ["light", "dark", "auto"];
	function valid(m) { return modes.indexOf(m) >= 0; }
	function attrs(age) {
		return "; Path=/; Max-Age=" + age + "; SameSite=Lax" + (domain ? "; Domain=" + domain : "") + (location.protocol === "https:" ? "; Secure" : "");
	}
	function readCookie() {
		var parts = document.cookie ? document.cookie.split("; ") : [];
		for (var i = 0; i < parts.length; i++) {
			var eq = parts[i].indexOf("=");
			if (parts[i].slice(0, eq) === name) return decodeURIComponent(parts[i].slice(eq + 1));
		}
		return null;
	}
	function readStore() { try { return localStorage.getItem("tabler-theme"); } catch (e) { return null; } }
	function writeStore(m) { try { localStorage.setItem("tabler-theme", m); } catch (e) {} }
	function writeCookie(m) { document.cookie = name + "=" + m + attrs(31536000); }
	window.kitTheme = {
		save: function (m) { if (valid(m)) { writeStore(m); writeCookie(m); } },
		clear: function () { document.cookie = name + "=" + attrs(0); },
		mode: function () { var m = readStore() || readCookie(); return valid(m) ? m : "auto"; }
	};
	var asked = new URLSearchParams(location.search).get("theme");
	var cookie = readCookie();
	if (valid(asked)) { writeStore(asked); writeCookie(asked); }
	else if (valid(cookie)) writeStore(cookie);
	else if (valid(readStore())) writeCookie(readStore());
	function carry(e) {
		var a = e.target.closest ? e.target.closest("a[data-kit-theme-carry]") : null;
		if (!a || !a.getAttribute("href")) return;
		var u;
		try { u = new URL(a.href, location.href); } catch (err) { return; }
		if (u.protocol !== "http:" && u.protocol !== "https:") return;
		u.searchParams.set("theme", window.kitTheme.mode());
		a.href = u.href;
	}
	document.addEventListener("click", carry, true);
	document.addEventListener("auxclick", carry, true);
	document.addEventListener("contextmenu", carry, true);`
