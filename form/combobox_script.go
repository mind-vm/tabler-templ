package form

// comboboxSetup sets up the Comboboxes below a root (plugin.Start: on the page, then on content swapped in
// by htmx; an element is set up once, data-kit-ready). The <select> that stands in without JavaScript is
// removed, its id moves to the trigger, and the hidden input is enabled. Everything is classes and
// attributes: no inline handler, no inline style.
const comboboxSetup = `function (root) {
	var SEL = '[data-kit-combobox]';
	var norm = function (s) { return String(s).normalize('NFD').replace(/[̀-ͯ]/g, '').toLowerCase(); };
	var each = function (list, fn) { Array.prototype.forEach.call(list, fn); };
	var coarse = function () { return window.matchMedia && window.matchMedia('(pointer: coarse)').matches; };
	var found = root.matches && root.matches(SEL) ? [root] : [];
	each(root.querySelectorAll(SEL), function (el) { found.push(el); });
	found.forEach(function (el) {
		if (el.hasAttribute('data-kit-ready')) return;
		el.setAttribute('data-kit-ready', '');
		var $ = function (s) { return el.querySelector(s); };
		var cfg = {};
		try { cfg = JSON.parse(el.getAttribute('data-combobox-config') || '{}'); } catch (e) {}
		var sel = $('[data-combobox-fallback]'), input = $('[data-combobox-input]'), ui = $('[data-combobox-ui]');
		var trigger = $('[data-combobox-trigger]'), valueEl = $('[data-combobox-value]'), menu = $('[data-combobox-menu]');
		var backdrop = $('[data-combobox-backdrop]'), list = $('[data-combobox-list]'), query = $('[data-combobox-query]');
		var empty = $('[data-combobox-empty]'), status = $('[data-combobox-status]');
		if (!input || !ui || !trigger || !menu || !list) return;
		var uid = 'kit-combobox-' + (window.kitComboboxCount = (window.kitComboboxCount || 0) + 1);
		var disabled = el.hasAttribute('data-combobox-disabled');
		var placeholder = el.getAttribute('data-combobox-placeholder') || '';
		if (sel) {
			if (sel.id) trigger.id = sel.id;
			['aria-describedby', 'aria-invalid'].forEach(function (n) { if (sel.hasAttribute(n)) trigger.setAttribute(n, sel.getAttribute(n)); });
			sel.remove();
		}
		list.id = uid + '-list';
		trigger.setAttribute('aria-controls', list.id);
		if (query) query.setAttribute('aria-controls', list.id);
		else trigger.setAttribute('role', 'combobox');
		var opts = Array.prototype.slice.call(el.querySelectorAll('[data-combobox-option]'));
		var groups = Array.prototype.slice.call(el.querySelectorAll('[data-combobox-group]'));
		opts.forEach(function (o, i) {
			o.id = uid + '-o' + i;
			var t = o.querySelector('[data-combobox-title]'), d = o.querySelector('[data-combobox-description]'), r = o.querySelector('[data-combobox-reason]');
			var ids = [];
			if (t) { t.id = o.id + '-t'; ids.push(t.id); }
			if (d) { d.id = o.id + '-d'; ids.push(d.id); }
			if (ids.length) o.setAttribute('aria-labelledby', ids.join(' '));
			if (r) { r.id = o.id + '-r'; o.setAttribute('aria-describedby', r.id); }
		});
		var isDisabled = function (o) { return o.getAttribute('aria-disabled') === 'true'; };
		var usable = function (o) { return !o.hidden && !isDisabled(o); };
		var current = null, active = null, isOpen = false;
		// Required: the hidden input cannot be validated, so a visually hidden text input with the same value
		// stands in (no name, so it posts nothing). The browser's own validation then blocks plain and htmx
		// forms alike; the focus goes to the trigger.
		var validity = null;
		if (el.hasAttribute('data-combobox-required') && !disabled) {
			validity = document.createElement('input');
			validity.type = 'text';
			validity.className = 'combobox-native';
			validity.tabIndex = -1;
			validity.required = true;
			validity.autocomplete = 'off';
			validity.setAttribute('aria-hidden', 'true');
			validity.setAttribute('data-combobox-validity', '');
			validity.addEventListener('invalid', function () {
				trigger.classList.add('is-invalid');
				trigger.setAttribute('aria-invalid', 'true');
				setTimeout(function () { trigger.focus(); }, 0);
			});
			ui.appendChild(validity);
		}
		var controller = function () { return query || trigger; };

		var render = function () {
			valueEl.textContent = '';
			if (!current) {
				var ph = document.createElement('span');
				ph.className = 'kit-combobox-placeholder';
				ph.textContent = placeholder || cfg.placeholder || '';
				valueEl.appendChild(ph);
				return;
			}
			var ic = current.querySelector('[data-combobox-icon]');
			if (ic) {
				var c = ic.cloneNode(true);
				c.removeAttribute('data-combobox-icon');
				valueEl.appendChild(c);
			}
			var tt = document.createElement('span');
			tt.className = 'kit-combobox-title';
			tt.textContent = current.querySelector('[data-combobox-title]').textContent;
			valueEl.appendChild(tt);
		};
		var choose = function (o, fire) {
			var before = input.value;
			current = o;
			opts.forEach(function (x) { x.setAttribute('aria-selected', x === o ? 'true' : 'false'); });
			input.value = o ? o.getAttribute('data-value') : '';
			render();
			if (validity) validity.value = input.value;
			trigger.classList.remove('is-invalid');
			trigger.removeAttribute('aria-invalid');
			if (fire && input.value !== before) {
				input.dispatchEvent(new Event('input', { bubbles: true }));
				input.dispatchEvent(new Event('change', { bubbles: true }));
			}
		};
		var setActive = function (o, scroll) {
			if (active) active.classList.remove('focus');
			active = o;
			var c = controller();
			if (!o) { c.removeAttribute('aria-activedescendant'); return; }
			o.classList.add('focus');
			c.setAttribute('aria-activedescendant', o.id);
			if (scroll && o.scrollIntoView) o.scrollIntoView({ block: 'nearest' });
		};
		var move = function (to) {
			var us = opts.filter(usable);
			if (!us.length) return;
			var i = us.indexOf(active), n = us.length;
			var next = to === 'first' ? us[0] : to === 'last' ? us[n - 1] : us[i < 0 ? (to > 0 ? 0 : n - 1) : Math.min(n - 1, Math.max(0, i + to))];
			setActive(next, true);
		};
		var announce = function (n) {
			var f = cfg.results || {};
			var form = n === 0 && f.zero ? f.zero : f[new Intl.PluralRules(document.documentElement.lang || undefined).select(n)] || f.other || '';
			status.textContent = form.replace('%d', n);
		};
		var filter = function (q) {
			var words = norm(q).split(/\s+/).filter(Boolean), n = 0;
			opts.forEach(function (o) {
				var text = norm(o.getAttribute('data-combobox-search-text') || '');
				var hit = words.every(function (w) { return text.indexOf(w) >= 0; });
				o.hidden = !hit;
				if (hit) n++;
			});
			groups.forEach(function (g) { g.hidden = !g.querySelector('[data-combobox-option]:not([hidden])'); });
			if (empty) empty.hidden = n > 0;
			status.textContent = '';
			if (words.length) announce(n);
			setActive(opts.filter(usable)[0] || null, true);
		};
		var place = function () {
			el.classList.remove('kit-combobox-up', 'kit-combobox-end');
			if (window.matchMedia('(max-width: 576px)').matches) return;
			var r = trigger.getBoundingClientRect(), h = menu.offsetHeight;
			var below = window.innerHeight - r.bottom, above = r.top;
			if (h + 8 > below && above > below) el.classList.add('kit-combobox-up');
			var m = menu.getBoundingClientRect();
			if (m.right > window.innerWidth - 4 && m.width <= r.right) el.classList.add('kit-combobox-end');
		};
		var open = function () {
			if (disabled || isOpen) return;
			isOpen = true;
			el.setAttribute('data-open', '');
			menu.hidden = false;
			menu.classList.add('show');
			backdrop.hidden = false;
			trigger.setAttribute('aria-expanded', 'true');
			if (query) { query.value = ''; filter(''); }
			place();
			setActive(current && usable(current) ? current : opts.filter(usable)[0] || null, true);
			if (query && !coarse()) query.focus({ preventScroll: true });
			else if (query) list.focus({ preventScroll: true });
			else trigger.focus({ preventScroll: true });
		};
		var close = function (refocus) {
			if (!isOpen) return;
			isOpen = false;
			el.removeAttribute('data-open');
			menu.hidden = true;
			menu.classList.remove('show');
			backdrop.hidden = true;
			trigger.setAttribute('aria-expanded', 'false');
			setActive(null);
			trigger.removeAttribute('aria-activedescendant');
			el.classList.remove('kit-combobox-up', 'kit-combobox-end');
			if (refocus) trigger.focus({ preventScroll: true });
		};

		var initial = null;
		var wanted = input.value;
		if (wanted) initial = opts.filter(function (o) { return o.getAttribute('data-value') === wanted; })[0] || null;
		if (!initial && !wanted) initial = opts.filter(function (o) { return o.hasAttribute('data-combobox-chosen'); })[0] || null;
		if (!initial && !placeholder) initial = opts.filter(function (o) { return !isDisabled(o); })[0] || null;
		choose(initial, false);
		var initialValue = input.value;
		input.disabled = disabled;
		ui.hidden = false;

		trigger.addEventListener('click', function () { if (isOpen) close(true); else open(); });
		backdrop.addEventListener('click', function () { close(true); });
		list.addEventListener('click', function (e) {
			var o = e.target.closest('[data-combobox-option]');
			if (!o || isDisabled(o)) return;
			choose(o, true);
			close(true);
		});
		list.addEventListener('pointerover', function (e) {
			var o = e.target.closest('[data-combobox-option]');
			if (o && usable(o) && o !== active) setActive(o, false);
		});
		if (query) query.addEventListener('input', function () { filter(query.value); });
		el.addEventListener('keydown', function (e) {
			if (disabled) return;
			var k = e.key;
			if (!isOpen) {
				if (e.target !== trigger) return;
				if (k === 'ArrowDown' || k === 'ArrowUp' || k === 'Enter' || k === ' ') { e.preventDefault(); open(); }
				else if (query && k.length === 1 && !e.ctrlKey && !e.metaKey && !e.altKey) {
					e.preventDefault();
					open();
					query.value = k;
					filter(k);
				}
				return;
			}
			if (k === 'ArrowDown') { e.preventDefault(); move(1); }
			else if (k === 'ArrowUp') { e.preventDefault(); move(-1); }
			else if (k === 'Home') { e.preventDefault(); move('first'); }
			else if (k === 'End') { e.preventDefault(); move('last'); }
			else if (k === 'Enter' || (k === ' ' && e.target !== query)) {
				e.preventDefault();
				if (active) choose(active, true);
				close(true);
			}
			else if (k === 'Escape') { e.preventDefault(); e.stopPropagation(); close(true); }
			else if (k === 'Tab') close(false);
		});
		el.addEventListener('keyup', function (e) { if (e.key === ' ' && e.target === trigger) e.preventDefault(); });
		el.addEventListener('focusout', function (e) {
			if (!isOpen) return;
			if (e.relatedTarget && el.contains(e.relatedTarget)) return;
			if (!e.relatedTarget && document.hasFocus() === false) return;
			close(false);
		});
		el.addEventListener('kit-combobox-close', function () { close(false); });
		el.addEventListener('kit-combobox-reset', function () {
			close(false);
			choose(opts.filter(function (o) { return o.getAttribute('data-value') === initialValue; })[0] || null, false);
		});
	});
}`

// comboboxDocument is the document-level part (plugin.Once): a click outside closes an open list and a
// form that is reset restores its Comboboxes.
const comboboxDocument = `document.addEventListener('pointerdown', function (e) {
	Array.prototype.forEach.call(document.querySelectorAll('[data-kit-combobox][data-open]'), function (el) {
		if (!el.contains(e.target)) el.dispatchEvent(new CustomEvent('kit-combobox-close'));
	});
});
document.addEventListener('reset', function (e) {
	if (!e.target.querySelectorAll) return;
	setTimeout(function () {
		Array.prototype.forEach.call(e.target.querySelectorAll('[data-kit-combobox]'), function (el) { el.dispatchEvent(new CustomEvent('kit-combobox-reset')); });
	}, 0);
});`
