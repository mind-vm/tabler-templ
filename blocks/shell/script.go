package shell

import (
	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/htmx"
	"github.com/mind-vm/tabler-templ/internal/csp"
	"github.com/mind-vm/tabler-templ/internal/plugin"
)

// AnnouncerID is the id of the visually hidden live region (outside #kit-page) in which the client announces the
// new page's title after a partial navigation (the text is Messages.PageLoaded).
const AnnouncerID = "kit-announcer"

// boostStyles are the CSS of partial navigation: the live region and the progress bar at the top while a
// navigation request runs (#kit-page.kit-navigating). Rendered in the head with Boost on, once per page.
var boostStyles = csp.Sheet("blocks/shell-boost", `.kit-announcer{position:absolute;width:1px;height:1px;margin:-1px;padding:0;overflow:hidden;clip:rect(0 0 0 0);white-space:nowrap;border:0}
#kit-page.kit-navigating::before{content:"";position:fixed;top:0;left:0;right:0;height:3px;z-index:1090;background:var(--tblr-primary);transform-origin:0 50%;animation:kit-nav-progress 8s cubic-bezier(.1,.6,.2,1) .12s both}
@keyframes kit-nav-progress{from{transform:scaleX(0)}to{transform:scaleX(.92)}}
@keyframes kit-nav-show{from{opacity:0}to{opacity:1}}
@media (prefers-reduced-motion:reduce){#kit-page.kit-navigating::before{transform:scaleX(.4);animation:kit-nav-show .01s linear .15s both}}
@media print{#kit-page.kit-navigating::before{display:none}}`)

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
//
// Navigation details:
//   - Before the swap: open Tabler modals, tooltips, popovers and offcanvas of the old region are disposed,
//     backdrops, body.modal-open and the body's inline overflow/padding-right are removed, and the shared
//     dialog (htmx.DialogID) is closed.
//   - After settle (a page swap only, not listpage or an app's own fragments): scroll to the top or to the
//     URL's #anchor; focus #kit-content without scrolling, unless a dialog was reopened (detail's restore
//     after a 422); announce the new title in the live region AnnouncerID; the progress bar
//     (#kit-page.kit-navigating) runs from the request to its answer.
//   - A boosted GET answered with 4xx/5xx is loaded as a whole page, so the app's error page shows with its
//     real status. A boosted POST with 422 is swapped like a page (not pushed, see Boost); another error
//     status on a POST stays Setup's error toast.
func boostScript() templ.Component { return plugin.Once("shell-boost", boostJS) }

const boostJS = `	var ID = 'kit-page', SCROLL = '.kit-sidebar-content', NAV = 'kit-navigating', DIALOG = '` + htmx.DialogID + `', ANNOUNCER = '` + AnnouncerID + `';
	function ours(d) {
		var c = d.requestConfig;
		return !!(c && c.boosted && c.headers && c.headers['HX-Target'] === ID);
	}
	function fullLoad(d) {
		var p = d.pathInfo || {};
		window.location.assign(p.responsePath || p.finalRequestPath || p.requestPath || window.location.href);
	}
	var scrolls = [], pending = false;
	function bs() { return window.tabler && window.tabler.Modal ? window.tabler : window.bootstrap; }
	function dispose(Kind, el) {
		var i = Kind && Kind.getInstance && Kind.getInstance(el);
		if (i) { try { i.dispose(); } catch (x) {} }
	}
	// Modals, tooltips, popovers and offcanvas of the old page must not outlive it: their backdrops and the
	// body's scroll lock would stay. The shared dialog (htmx.Setup) is outside the region and closed at once.
	function cleanup(region) {
		var b = bs(), body = document.body;
		if (b) {
			region.querySelectorAll('.modal').forEach(function (m) { dispose(b.Modal, m); });
			region.querySelectorAll('.offcanvas').forEach(function (o) { dispose(b.Offcanvas, o); });
			region.querySelectorAll('[data-bs-toggle="tooltip"],[data-bs-toggle="popover"],[title]').forEach(function (t) {
				dispose(b.Tooltip, t);
				dispose(b.Popover, t);
			});
		}
		var d = document.getElementById(DIALOG);
		if (d && (d.classList.contains('show') || d.style.display)) {
			if (b) dispose(b.Modal, d);
			d.classList.remove('show');
			d.style.display = 'none';
			d.setAttribute('aria-hidden', 'true');
			d.removeAttribute('aria-modal');
			d.removeAttribute('role');
			var c = d.querySelector('.modal-content');
			if (c) c.replaceChildren();
		}
		document.querySelectorAll('.modal-backdrop,.offcanvas-backdrop,body > .tooltip,body > .popover').forEach(function (x) { x.remove(); });
		body.classList.remove('modal-open');
		body.style.removeProperty('overflow');
		body.style.removeProperty('padding-right');
		body.removeAttribute('data-bs-padding-right');
		body.removeAttribute('data-bs-overflow');
		document.querySelectorAll('[data-bs-padding-right]').forEach(function (x) {
			var v = x.getAttribute('data-bs-padding-right');
			if (v) x.style.paddingRight = v; else x.style.removeProperty('padding-right');
			x.removeAttribute('data-bs-padding-right');
		});
	}
	function hashOf(d) {
		var p = d.pathInfo || {}, l = [p.responsePath, p.finalRequestPath, p.requestPath, window.location.hash];
		for (var i = 0; i < l.length; i++) {
			var k = String(l[i] || '').indexOf('#');
			if (k >= 0) return String(l[i]).slice(k + 1);
		}
		return '';
	}
	document.addEventListener('htmx:configRequest', function (e) {
		var d = e.detail, el = d.elt;
		if (!d.boosted || !el || !el.closest || !el.closest('#' + ID)) return;
		if (el.closest('[hx-target],[data-hx-target]')) return;
		d.headers['HX-Target'] = ID;
		var r = document.getElementById(ID);
		if (r) r.classList.add(NAV);
	});
	document.addEventListener('htmx:afterRequest', function (e) {
		if (!ours(e.detail)) return;
		var r = document.getElementById(ID);
		if (r) r.classList.remove(NAV);
	});
	document.addEventListener('htmx:beforeSwap', function (e) {
		var d = e.detail;
		if (!ours(d) || (d.xhr && d.xhr.getResponseHeader('HX-Retarget'))) return;
		var verb = (d.requestConfig.verb || 'get').toLowerCase();
		// A navigation answered with an error is loaded again as a whole page: the app's error page, its real status.
		if (verb === 'get' && d.xhr && d.xhr.status >= 400) {
			d.shouldSwap = false;
			d.isError = false;
			fullLoad(d);
			return;
		}
		if (!d.shouldSwap) return;
		var region = document.getElementById(ID);
		if (!region) return;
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
		cleanup(region);
		pending = true;
		d.target = region;
		d.swapOverride = 'outerHTML';
		d.selectOverride = '#' + ID;
	});
	document.addEventListener('htmx:afterSettle', function (e) {
		if (!pending) return;
		pending = false;
		var d = e.detail, region = document.getElementById(ID);
		if (!region) return;
		region.classList.remove(NAV);
		var h = hashOf(d), anchor = null;
		if (h) { try { anchor = document.getElementById(decodeURIComponent(h)); } catch (x) {} }
		if (anchor) anchor.scrollIntoView({ behavior: 'instant' }); else window.scrollTo({ top: 0, left: 0, behavior: 'instant' });
		// A dialog reopened by the page (detail's state after a 422) keeps the focus it took.
		if (!document.body.classList.contains('modal-open') && !region.querySelector('script[data-kit-dialog-state]')) {
			var c = document.getElementById('kit-content');
			if (c) c.focus({ preventScroll: true });
		}
		var a = document.getElementById(ANNOUNCER);
		if (a) {
			var msg = (a.getAttribute('data-text') || '%s').replace('%s', document.title);
			a.textContent = '';
			setTimeout(function () { a.textContent = msg; }, 60);
		}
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
