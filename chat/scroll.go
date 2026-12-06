package chat

import (
	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/internal/csp"
	"github.com/mind-vm/tabler-templ/internal/plugin"
)

// ScrollAnchorProps are the properties of ScrollAnchor.
type ScrollAnchorProps struct {
	// Window makes the page itself the scroll container. Without it the scroll container is the nearest
	// ancestor that scrolls (overflow-y auto, scroll or overlay, e.g. the shell's "kit-shell-scroll" or a
	// card body with "scrollable"), and the window when there is none. An ancestor only counts while it
	// really scrolls: one that grows with its content leaves the scrolling to the window, and the anchor
	// follows the window then.
	Window bool
	// Inset is a CSS selector of a bar that sticks to the bottom of the same scroll container (a composer):
	// the button floats above it. The nearest match around the anchor counts.
	Inset string
	// KeepPosition leaves the scroll position alone at load (the default is to start at the end): the
	// anchor follows once the reader is at the end, or the app dispatches ScrollLatestEvent. For a
	// conversation in a page that has other content above it.
	KeepPosition bool
	Class        string
	Attributes   templ.Attributes
}

// ScrollLatestEvent scrolls an anchor to its end: dispatch it on the anchor or on an element inside it (it
// bubbles), with detail {smooth: true} for a smooth scroll. The anchor follows again afterwards.
const ScrollLatestEvent = "kit:scroll-latest"

var scrollStyles = csp.Sheet("chat/scroll", scrollCSS)

// scrollCSS is the anchor's sheet. The button sits in a zero-height sticky row at the end of the content,
// so it floats at the bottom of the scroll container without script positioning (above Inset's bar).
// overflow-anchor is off while the anchor follows: the script keeps the end in view itself, and the
// browser's own anchoring would move the content a second time. While the reader is away it is on, so
// content inserted above the reading position does not push it away. When the window scrolls past an
// ancestor that has overflow set but no height (data-viewport), a sticky row would stick to that ancestor, so
// the row is fixed to the viewport instead.
const scrollCSS = `.kit-scroll-anchor[data-following]{overflow-anchor:none}
.kit-scroll-anchor[data-viewport] .kit-scroll-anchor-end{position:fixed;left:0;right:0}
.kit-scroll-anchor-end{position:sticky;bottom:var(--kit-scroll-anchor-inset,0px);z-index:5;height:0;pointer-events:none}
.kit-scroll-anchor-button{position:absolute;bottom:.75rem;left:50%;transform:translateX(-50%);display:inline-flex;align-items:center;gap:.375rem;white-space:nowrap;border-radius:2rem;box-shadow:0 .25rem 1rem rgba(0,0,0,.2);pointer-events:auto}
.kit-scroll-anchor-button[hidden],.kit-scroll-anchor-dot[hidden]{display:none}
.kit-scroll-anchor-dot{position:absolute;top:-.25rem;right:-.125rem;width:.75rem;height:.75rem;border:2px solid var(--tblr-bg-surface,#fff);border-radius:50%;background:var(--tblr-red,#d63939)}`

// ScrollScript starts the anchors (once per page; ScrollAnchor renders it).
func ScrollScript() templ.Component { return plugin.Start("chat-scroll", scrollJS) }

// scrollJS sets up each [data-kit-scroll-anchor] once (data-kit-ready): after the page loaded and after each
// htmx swap. The anchor follows content growth (a ResizeObserver on the content, the scroll container and
// the viewport) while the reader is within THRESHOLD px of the end; a scroll event is the only thing that
// changes that, so growth never drops it. Away from the end it shows the button, with a dot once more
// content came.
const scrollJS = `function () {
	'use strict';
	var THRESHOLD = 80; // px from the end that still counts as "at the end"
	// The window's listeners are shared by all anchors and added once per page, so swapped content that
	// brings anchors of its own adds none (an anchor leaves the list when it is no longer in the page).
	// (onScroll cleans up an anchor that is gone.)
	var reg = window.kitChatScroll;
	if (!reg) {
		reg = window.kitChatScroll = [];
		var fan = function (m) {
			return function () { reg.slice().forEach(function (a) { a[m === 'unlock' && !a.el.isConnected ? 'onScroll' : m](); }); };
		};
		window.addEventListener('scroll', fan('onScroll'), { passive: true });
		['wheel', 'touchstart', 'keydown'].forEach(function (n) { window.addEventListener(n, fan('unlock'), { passive: true }); });
	}
	Array.prototype.forEach.call(document.querySelectorAll('[data-kit-scroll-anchor]:not([data-kit-ready])'), function (el) {
		el.setAttribute('data-kit-ready', '');
		var cand = null; // the nearest scrolling ancestor; null: the window
		if (!el.hasAttribute('data-window')) {
			for (var p = el.parentElement; p && p !== document.body && p !== document.documentElement; p = p.parentElement) {
				var oy = getComputedStyle(p).overflowY;
				if (oy === 'auto' || oy === 'scroll' || oy === 'overlay') { cand = p; break; }
			}
		}
		var root = document.scrollingElement || document.documentElement;
		// The ancestor only counts while it really scrolls; one that grows with its content (no fixed height)
		// leaves the scrolling to the window, so the anchor falls back to it, re-checked on every change.
		var useWin = function () {
			if (!cand) return true;
			if (cand.scrollHeight > cand.clientHeight + 1) return false;
			return root.scrollHeight > root.clientHeight + 1;
		};
		var se = function () { return useWin() ? root : cand; };

		var dist = function () { var s = se(); return s.scrollHeight - s.clientHeight - s.scrollTop; };
		var btn = el.querySelector(':scope > .kit-scroll-anchor-end > .kit-scroll-anchor-button');
		var dot = btn && btn.querySelector('.kit-scroll-anchor-dot');
		var following = true, unseen = false, lock = false, lockTimer = 0, last = se().scrollHeight, ro = null;
		if (el.hasAttribute('data-keep')) following = dist() <= THRESHOLD;
		var reduced = function () { return !!(window.matchMedia && matchMedia('(prefers-reduced-motion: reduce)').matches); };
		var to = function (behavior) {
			var s = se();
			(useWin() ? window : cand).scrollTo({ top: s.scrollHeight - s.clientHeight, behavior: behavior });
		};
		var render = function () {
			var vp = !!cand && useWin();
			el.toggleAttribute('data-viewport', vp);
			el.toggleAttribute('data-following', following);
			if (btn) {
				var r = vp ? el.getBoundingClientRect() : null;
				btn.hidden = following || (vp && (r.bottom < 0 || r.top > window.innerHeight));
			}
			if (dot) dot.hidden = !unseen;
		};
		var bar = null;
		var sel = el.getAttribute('data-inset');
		if (sel) {
			for (var q = el.parentElement; q && !bar; q = q.parentElement) {
				var f = q.querySelector(sel);
				if (f && !el.contains(f)) bar = f;
			}
		}
		var tick = function () {
			if (!el.isConnected) return cleanup();
			if (bar) el.style.setProperty('--kit-scroll-anchor-inset', bar.offsetHeight + 'px');
			var h = se().scrollHeight;
			if (following) { if (!lock && dist() > 0) to('instant'); }
			else if (h > last) unseen = true;
			last = h;
			render();
		};
		var latest = function (smooth) {
			following = true;
			unseen = false;
			clearTimeout(lockTimer);
			if (smooth && !reduced() && dist() > 0) {
				lock = true;
				lockTimer = setTimeout(function () { lock = false; tick(); }, 1500);
				to('smooth');
			} else {
				lock = false;
				to('instant');
			}
			render();
		};
		var onScroll = function () {
			if (!el.isConnected) return cleanup();
			// Judged against the height tick last saw: a scroll event can run in the frame after content
			// arrived and before the ResizeObserver, when the reader has not moved but the end has.
			var near = last - se().clientHeight - se().scrollTop <= THRESHOLD;
			if (lock) {
				if (!near) return;
				lock = false;
				clearTimeout(lockTimer);
			}
			following = near;
			if (near) unseen = false;
			tick();
		};
		// The reader takes over: a smooth scroll to the end stops holding the content.
		var unlock = function () { lock = false; clearTimeout(lockTimer); };
		var intents = ['wheel', 'touchstart', 'keydown'];
		var me = { el: el, onScroll: function () { onScroll(); }, unlock: function () { unlock(); } };
		var cleanup = function () {
			if (ro) ro.disconnect();
			clearTimeout(lockTimer);
			if (cand) {
				cand.removeEventListener('scroll', onScroll);
				intents.forEach(function (n) { cand.removeEventListener(n, unlock); });
			}
			var i = reg.indexOf(me);
			if (i >= 0) reg.splice(i, 1);
		};
		if (cand) {
			cand.addEventListener('scroll', onScroll, { passive: true });
			intents.forEach(function (n) { cand.addEventListener(n, unlock, { passive: true }); });
		}
		reg.push(me);
		if (btn) btn.addEventListener('click', function () { latest(true); });
		el.addEventListener('` + ScrollLatestEvent + `', function (e) { latest(!!(e.detail && e.detail.smooth)); });
		if (window.ResizeObserver) {
			ro = new ResizeObserver(tick);
			ro.observe(el);
			ro.observe(document.documentElement);
			if (cand) ro.observe(cand);
			if (bar) ro.observe(bar);
		}
		if (bar) el.style.setProperty('--kit-scroll-anchor-inset', bar.offsetHeight + 'px');
		if (!el.hasAttribute('data-keep')) to('instant');
		render();
	});
}`
