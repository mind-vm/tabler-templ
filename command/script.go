package command

// js is the script of the palettes (plugin.Once: once per page, however often it is rendered). Everything
// is delegated from the document, so a dialog swapped in by htmx or partial navigation works without being
// set up. Texts come from the dialog's data-command-config, the list from its markup.
const js = `(function () {
	var Q = 'dialog[data-kit-command]';
	var isMac = /mac|iphone|ipad|ipod/i.test((navigator.userAgentData && navigator.userAgentData.platform) || navigator.platform || '');
	var GLYPH = { mod: '⌘', meta: '⌘', ctrl: '⌃', shift: '⇧', alt: '⌥' };
	var norm = function (s) { return String(s).normalize('NFD').replace(/[̀-ͯ]/g, '').toLowerCase(); };
	var each = function (list, fn) { Array.prototype.forEach.call(list, fn); };
	var cfgOf = function (d) {
		if (!d.__cfg) { try { d.__cfg = JSON.parse(d.getAttribute('data-command-config') || '{}'); } catch (e) { d.__cfg = {}; } }
		return d.__cfg;
	};
	var parse = function (s) {
		var k = { ctrl: false, meta: false, shift: false, alt: false, key: '' };
		String(s).toLowerCase().split('+').forEach(function (p) {
			if (p === 'mod') { if (isMac) k.meta = true; else k.ctrl = true; }
			else if (p === 'ctrl' || p === 'meta' || p === 'shift' || p === 'alt') k[p] = true;
			else if (p) k.key = p;
		});
		return k;
	};
	// A combination matches by the letter typed; where the layout types another character (Alt on a Mac,
	// a non-Latin layout) by the key's position.
	var matches = function (e, k) {
		if (!k.key || !(k.ctrl || k.meta || k.alt)) return false;
		if (e.ctrlKey !== k.ctrl || e.metaKey !== k.meta || e.altKey !== k.alt) return false;
		var plain = /^[a-z0-9]$/.test(k.key);
		if ((plain || k.shift) && e.shiftKey !== k.shift) return false;
		var typed = String(e.key).toLowerCase();
		if (typed === k.key) return true;
		if (plain && !/^[a-z0-9]$/.test(typed)) return e.code === (/^[0-9]$/.test(k.key) ? 'Digit' : 'Key') + (/^[0-9]$/.test(k.key) ? k.key : k.key.toUpperCase());
		return false;
	};
	var fixKeys = function (root) {
		if (!isMac || !root.querySelectorAll) return;
		each(root.querySelectorAll('[data-command-kbd]:not([data-kit-ready])'), function (g) {
			g.setAttribute('data-kit-ready', '');
			g.textContent = '';
			g.getAttribute('data-command-kbd').toLowerCase().split('+').forEach(function (p) {
				var k = document.createElement('kbd');
				k.textContent = GLYPH[p] || (p.length === 1 ? p.toUpperCase() : p.charAt(0).toUpperCase() + p.slice(1));
				g.appendChild(k);
			});
		});
	};
	var input = function (d) { return d.querySelector('[role=combobox]'); };
	var dialogOf = function (el) { return el && el.closest ? el.closest(Q) : null; };
	var options = function (d) {
		return Array.prototype.filter.call(d.querySelectorAll('[role=option]'), function (o) { return !o.closest('[hidden]'); });
	};
	var active = function (d) { return d.querySelector('[role=option][aria-selected=true]'); };
	var setActive = function (d, o, scroll) {
		var cur = active(d), inp = input(d);
		if (cur && cur !== o) cur.setAttribute('aria-selected', 'false');
		if (!o) { if (inp) inp.removeAttribute('aria-activedescendant'); return; }
		o.setAttribute('aria-selected', 'true');
		if (inp) inp.setAttribute('aria-activedescendant', o.id);
		if (scroll !== false) o.scrollIntoView({ block: 'nearest' });
	};
	var say = function (d, text, now) {
		var s = d.querySelector('[data-command-status]');
		if (!s) return;
		clearTimeout(d.__say);
		var run = function () { s.textContent = text; };
		if (now) run(); else d.__say = setTimeout(run, 400);
	};
	var count = function (d, n) {
		var f = (cfgOf(d).texts || {}).results || {};
		var form = n === 0 && f.zero ? f.zero : f[new Intl.PluralRules(document.documentElement.lang || undefined).select(n)] || f.other || '';
		return form.replace('%d', n);
	};
	var recentKey = function (d) { return 'kit-command:' + (cfgOf(d).recentKey || d.id); };
	var recentList = function (d) {
		try { var v = JSON.parse(localStorage.getItem(recentKey(d)) || '[]'); return Array.isArray(v) ? v : []; } catch (e) { return []; }
	};
	var safeURL = function (u) {
		try { var p = new URL(u, location.href).protocol; return p === 'http:' || p === 'https:'; } catch (e) { return false; }
	};
	var remember = function (d, a) {
		var max = cfgOf(d).recent, u = a.getAttribute('href');
		if (!max || !u || a.hasAttribute('data-command-norecent')) return;
		var t = a.querySelector('.kit-command-text'), h = a.querySelector('.kit-command-hint'), i = a.querySelector('i.ti');
		var ic = '';
		if (i) each(i.classList, function (c) { if (/^ti-[a-z0-9-]+$/.test(c) && !ic) ic = c; });
		var list = recentList(d).filter(function (x) { return x.u !== u; });
		list.unshift({ u: u, t: t ? t.textContent : a.textContent.trim(), h: h ? h.textContent : '', i: ic });
		try { localStorage.setItem(recentKey(d), JSON.stringify(list.slice(0, max))); } catch (e) {}
	};
	var drawRecent = function (d, show) {
		var box = d.querySelector('[data-command-recent]');
		if (!box) return;
		box.textContent = '';
		var cfg = cfgOf(d), list = show && cfg.recent ? recentList(d).filter(function (x) { return x && x.u && safeURL(x.u); }).slice(0, cfg.recent) : [];
		if (!list.length) return;
		var g = document.createElement('div'), l = document.createElement('div');
		g.setAttribute('role', 'group');
		g.setAttribute('aria-label', cfg.texts.recent);
		g.className = 'kit-command-group';
		l.className = 'kit-command-label';
		l.setAttribute('aria-hidden', 'true');
		l.textContent = cfg.texts.recent;
		g.appendChild(l);
		list.forEach(function (x) {
			var a = document.createElement('a');
			a.setAttribute('role', 'option');
			a.setAttribute('aria-selected', 'false');
			a.setAttribute('tabindex', '-1');
			a.className = 'kit-command-item';
			a.href = x.u;
			if (/^ti-[a-z0-9-]+$/.test(x.i || '')) { var i = document.createElement('i'); i.className = 'ti ' + x.i + ' icon kit-command-icon'; i.setAttribute('aria-hidden', 'true'); a.appendChild(i); }
			var t = document.createElement('span');
			t.className = 'kit-command-text';
			t.textContent = x.t || x.u;
			a.appendChild(t);
			if (x.h) { var h = document.createElement('span'); h.className = 'kit-command-hint'; h.textContent = x.h; a.appendChild(h); }
			g.appendChild(a);
		});
		box.appendChild(g);
	};
	// refresh filters the static items by the query, shows the recent ones for an empty field, numbers the
	// options and picks the first as the active one (the one already active stays, if it is still shown).
	var refresh = function (d, now) {
		var inp = input(d);
		if (!inp) return;
		var q = norm(inp.value).split(/\s+/).filter(Boolean);
		each(d.querySelectorAll('[data-command-static] [role=option]'), function (o) {
			if (o.__h === undefined) o.__h = norm(o.textContent + ' ' + (o.getAttribute('data-command-keywords') || ''));
			var row = o.parentNode.tagName === 'FORM' ? o.parentNode : o;
			row.hidden = !q.every(function (w) { return o.__h.indexOf(w) >= 0; });
		});
		each(d.querySelectorAll('[data-command-static] [role=group]'), function (g) {
			g.hidden = !g.querySelector('[role=option]:not([hidden]), form:not([hidden])');
		});
		if (!d.__recentDrawn || !q.length !== d.__recentShown) { drawRecent(d, !q.length); d.__recentDrawn = true; d.__recentShown = !q.length; }
		var list = options(d), prev = active(d);
		list.forEach(function (o, i) { o.id = d.id + '-o' + i; });
		var next = prev && list.indexOf(prev) >= 0 ? prev : list[0];
		if (prev && prev !== next) prev.setAttribute('aria-selected', 'false');
		setActive(d, next, false);
		var busy = d.querySelector('[role=listbox]').getAttribute('aria-busy') === 'true';
		var empty = d.querySelector('[data-command-empty]');
		if (empty) empty.hidden = list.length > 0 || busy;
		if (!busy) say(d, count(d, list.length), now);
	};
	var move = function (d, to) {
		var list = options(d);
		if (!list.length) return;
		var i = list.indexOf(active(d));
		if (to === 'first') i = 0;
		else if (to === 'last') i = list.length - 1;
		else i = (i + to + list.length) % list.length;
		setActive(d, list[i]);
	};
	var open = function (d) {
		if (d.open) return;
		d.showModal();
		var inp = input(d);
		if (!inp) return;
		var cfg = cfgOf(d), remote = d.querySelector('[data-command-remote]');
		inp.value = '';
		if (remote && !cfg.suggest) remote.textContent = '';
		d.__recentDrawn = false;
		refresh(d, true);
		inp.focus();
		if (cfg.source && cfg.suggest && window.htmx) window.htmx.trigger(inp, 'kit-command-open');
	};
	var click = function (el, e) {
		el.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true, ctrlKey: e.ctrlKey, metaKey: e.metaKey, shiftKey: e.shiftKey }));
	};

	var down = null;
	document.addEventListener('mousedown', function (e) { down = e.target; });
	document.addEventListener('click', function (e) {
		var t = e.target;
		if (!t || !t.closest) return;
		var opener = t.closest('[data-command-open]');
		if (opener) {
			var od = document.getElementById(opener.getAttribute('data-command-open'));
			if (od && od.matches(Q)) { e.preventDefault(); var from = dialogOf(opener); if (from && from !== od) from.close(); open(od); }
			return;
		}
		var closer = t.closest('[data-command-close]');
		if (closer) { var cd = dialogOf(closer); if (cd) cd.close(); return; }
		if (t.matches(Q) && down === t) { t.close(); return; }
		var o = t.closest(Q + ' [role=option]');
		if (!o) return;
		var d = dialogOf(o);
		remember(d, o);
		if (!(e.ctrlKey || e.metaKey || e.shiftKey || e.button)) d.close();
	});
	document.addEventListener('mousemove', function (e) {
		var o = e.target && e.target.closest ? e.target.closest(Q + ' [role=option]') : null;
		if (o && o.getAttribute('aria-selected') !== 'true') setActive(dialogOf(o), o, false);
	});
	document.addEventListener('input', function (e) {
		var d = dialogOf(e.target);
		if (!d || e.target !== input(d)) return;
		var remote = d.querySelector('[data-command-remote]');
		if (remote && !cfgOf(d).suggest && !e.target.value.trim()) remote.textContent = '';
		refresh(d, false);
	});
	document.addEventListener('keydown', function (e) {
		if (e.isComposing || e.defaultPrevented) return;
		var d = dialogOf(e.target);
		if (d && d.open && e.target === input(d)) {
			var k = e.key;
			if (k === 'ArrowDown') { e.preventDefault(); move(d, 1); return; }
			if (k === 'ArrowUp') { e.preventDefault(); move(d, -1); return; }
			if (k === 'Home') { e.preventDefault(); move(d, 'first'); return; }
			if (k === 'End') { e.preventDefault(); move(d, 'last'); return; }
			if (k === 'Enter') { var a = active(d); if (a) { e.preventDefault(); click(a, e); } return; }
		}
		if (e.repeat) return;
		var hit = Array.prototype.some.call(document.querySelectorAll(Q + '[data-command-hotkey]'), function (dlg) {
			if (!matches(e, parse(dlg.getAttribute('data-command-hotkey')))) return false;
			e.preventDefault();
			if (dlg.open) dlg.close(); else open(dlg);
			return true;
		});
		if (hit) return;
		Array.prototype.some.call(document.querySelectorAll(Q + ' [data-command-keys]'), function (el) {
			if (!matches(e, parse(el.getAttribute('data-command-keys')))) return false;
			e.preventDefault();
			click(el, {});
			return true;
		});
	});

	// htmx: the Source's answer.
	var remoteOf = function (e) {
		var el = (e.detail && (e.detail.target || e.detail.elt)) || e.target;
		var d = dialogOf(el);
		return d && d.querySelector('[data-command-remote]') ? d : null;
	};
	var busy = function (d, on) { d.querySelector('[role=listbox]').setAttribute('aria-busy', String(on)); };
	document.addEventListener('htmx:beforeRequest', function (e) {
		var d = dialogOf(e.detail && e.detail.elt);
		if (!d || e.detail.elt !== input(d)) return;
		busy(d, true);
		var empty = d.querySelector('[data-command-empty]');
		if (empty) empty.hidden = true;
		say(d, cfgOf(d).texts.searching, true);
	});
	document.addEventListener('htmx:afterSwap', function (e) {
		var d = remoteOf(e);
		if (!d || !(e.detail.target && e.detail.target.hasAttribute('data-command-remote'))) return;
		busy(d, false);
		refresh(d, true);
	});
	document.addEventListener('htmx:afterRequest', function (e) {
		var d = dialogOf(e.detail && e.detail.elt);
		if (!d || e.detail.elt !== input(d)) return;
		var x = e.detail.xhr;
		if (e.detail.successful && x && x.status === 204) {
			d.querySelector('[data-command-remote]').textContent = '';
		}
		busy(d, false);
		if (e.detail.failed || (x && x.status === 204)) refresh(d, true);
		if (e.detail.failed && !(x && x.status === 204)) say(d, cfgOf(d).texts.error, true);
	});

	fixKeys(document);
	document.addEventListener('DOMContentLoaded', function () { fixKeys(document); });
	document.addEventListener('htmx:afterSettle', function (e) { fixKeys(e.target); });
})();`
