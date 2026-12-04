package shell

import (
	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/internal/plugin"
)

// boostScript is the client of partial navigation, rendered by Page when Boost is on, once per document
// (plugin.Once). It does nothing without window.htmx: the links stay plain links.
//
//   - htmx:configRequest: a boosted request from inside #kit-page whose element names no hx-target of its own
//     (own or inherited) is marked with HX-Target: kit-page, which is what the server answers with the partial.
//     An app's own hx-get without hx-target is not boosted and keeps its own target.
//   - htmx:beforeSwap: such a request, when no HX-Retarget came, swaps #kit-page (outerHTML, select #kit-page).
//     A response whose frame signature differs from the page's (or without one), or whose region says
//     data-kit-full-load, is loaded as a whole page instead.
//   - htmx:afterSwap: the body's attributes follow the page (data-kit-body); the sidebar keeps its scroll.
func boostScript() templ.Component { return plugin.Once("shell-boost", boostJS) }

const boostJS = `	var ID = 'kit-page', SCROLL = '.kit-sidebar-content';
	function ours(d) {
		var c = d.requestConfig;
		return !!(c && c.boosted && c.headers && c.headers['HX-Target'] === ID);
	}
	function fullLoad(d) {
		var p = d.pathInfo || {};
		window.location.assign(p.responsePath || p.finalRequestPath || p.requestPath || window.location.href);
	}
	var scrolls = [];
	document.addEventListener('htmx:configRequest', function (e) {
		var d = e.detail, el = d.elt;
		if (!d.boosted || !el || !el.closest || !el.closest('#' + ID)) return;
		if (el.closest('[hx-target],[data-hx-target]')) return;
		d.headers['HX-Target'] = ID;
	});
	document.addEventListener('htmx:beforeSwap', function (e) {
		var d = e.detail;
		if (!ours(d) || !d.shouldSwap || (d.xhr && d.xhr.getResponseHeader('HX-Retarget'))) return;
		var region = document.getElementById(ID);
		if (!region) return;
		var verb = (d.requestConfig.verb || 'get').toLowerCase();
		var doc = new DOMParser().parseFromString(d.serverResponse || '', 'text/html');
		var next = doc.getElementById(ID);
		if (!next) {
			if (verb === 'get' && (d.serverResponse || '').trim() !== '') { d.shouldSwap = false; fullLoad(d); }
			return;
		}
		var sig = next.getAttribute('data-kit-frame') || doc.body.getAttribute('data-kit-frame');
		if (next.hasAttribute('data-kit-full-load') || (sig && sig !== document.body.getAttribute('data-kit-frame'))) {
			d.shouldSwap = false;
			fullLoad(d);
			return;
		}
		scrolls = [];
		region.querySelectorAll(SCROLL).forEach(function (el) { scrolls.push(el.scrollTop); });
		d.target = region;
		d.swapOverride = 'outerHTML';
		d.selectOverride = '#' + ID;
	});
	function apply(next) {
		var body = document.body, now;
		try { now = JSON.parse(next); } catch (x) { return; }
		var was = {};
		try { was = JSON.parse(body.getAttribute('data-kit-body') || '{}'); } catch (x) {}
		Object.keys(was).forEach(function (k) {
			if (k in now) return;
			if (k === 'class') String(was[k]).split(/\s+/).forEach(function (c) { if (c) body.classList.remove(c); });
			else body.removeAttribute(k);
		});
		Object.keys(now).forEach(function (k) {
			var v = now[k];
			if (k === 'class') {
				String(was[k] || '').split(/\s+/).forEach(function (c) { if (c) body.classList.remove(c); });
				String(v).split(/\s+/).forEach(function (c) { if (c) body.classList.add(c); });
			} else if (v === false || v === null) body.removeAttribute(k);
			else body.setAttribute(k, v === true ? '' : String(v));
		});
		body.setAttribute('data-kit-body', next);
	}
	document.addEventListener('htmx:afterSwap', function (e) {
		var d = e.detail;
		if (!ours(d)) return;
		var region = document.getElementById(ID);
		if (!region) return;
		var b = region.getAttribute('data-kit-body');
		if (b) apply(b);
		region.querySelectorAll(SCROLL).forEach(function (el, i) { if (scrolls[i] != null) el.scrollTop = scrolls[i]; });
	});`
