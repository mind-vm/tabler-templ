package form

// repeaterCSS is the sheet of the Repeater: a column of rows, each a body (the fields) and a column of
// buttons. Below 576 px the buttons sit above the fields, so the fields keep the width.
const repeaterCSS = `.kit-repeater [hidden]{display:none!important}
.kit-repeater-rows{display:flex;flex-direction:column;gap:.75rem}
.kit-repeater-row{display:flex;align-items:flex-start;gap:.5rem}
.kit-repeater-body{flex:1 1 auto;min-width:0}
.kit-repeater-actions{display:flex;flex:none;gap:.25rem}
.kit-repeater-handle{cursor:grab}
.kit-repeater-row.sortable-ghost{opacity:.5}
.kit-repeater-footer{display:flex;flex-wrap:wrap;align-items:center;gap:.75rem;margin-top:.75rem}
@media (max-width:576px){
.kit-repeater-row{flex-wrap:wrap}
.kit-repeater-actions{order:-1;margin-inline-start:auto}
.kit-repeater-body{flex-basis:100%}
}
`

// repeaterSetup sets up the Repeaters below a root (plugin.Start: on the page, then on content swapped in by
// htmx; a Repeater is set up once, data-kit-ready). The server rendered the rows and a <template> of one
// empty row; the script
//   - clones the template for "Add row" (the tokens __INDEX__ and __KEY__ become the next index and a key
//     no row has had), moves the focus to the new row's first field and starts the kit's other scripts and
//     htmx on it,
//   - removes rows and moves them (buttons, and a drag handle when SortableJS is loaded: the order of the
//     rows is then read from the DOM),
//   - renumbers the field names to 0, 1, 2 … in the order of the rows after each change, so the server reads
//     the rows in the order shown; ids keep the row's key and stay valid,
//   - keeps the buttons right (remove disabled at Min, add disabled at Max) and says what happened in the
//     live region,
//   - turns the add and remove buttons, which submit the form without JavaScript, into plain buttons.
//
// It fires the bubbling events repeater:add, repeater:remove and repeater:move on the row's former place
// (detail.row, detail.index). Everything is classes and attributes: no inline handler, no inline style.
const repeaterSetup = `function (root) {
	var SEL = '[data-kit-repeater]';
	var each = function (list, fn) { Array.prototype.forEach.call(list, fn); };
	var fmt = function (s) { var a = arguments, i = 1; return String(s || '').replace(/%d/g, function () { return a[i++]; }); };
	var found = root.matches && root.matches(SEL) ? [root] : [];
	each(root.querySelectorAll(SEL), function (el) { found.push(el); });
	found.forEach(function (el) {
		if (el.hasAttribute('data-kit-ready')) return;
		el.setAttribute('data-kit-ready', '');
		var name = el.getAttribute('data-repeater-name') || '';
		var min = parseInt(el.getAttribute('data-repeater-min'), 10) || 0;
		var max = parseInt(el.getAttribute('data-repeater-max'), 10) || 0;
		var sortable = el.hasAttribute('data-repeater-sortable');
		var cfg = {};
		try { cfg = JSON.parse(el.getAttribute('data-repeater-config') || '{}'); } catch (e) {}
		var list = el.querySelector('[data-repeater-rows]'), tpl = el.querySelector('template[data-repeater-template]');
		var addBtn = el.querySelector('[data-repeater-add]'), full = el.querySelector('[data-repeater-full]');
		var status = el.querySelector('[data-repeater-status]');
		if (!list || !tpl) return;
		var stand = el.querySelector('[data-repeater-default]');
		if (stand) stand.remove();
		var own = function (n) { return n && n.closest('[data-kit-repeater]') === el; };
		var rows = function () { return Array.prototype.filter.call(list.children, function (c) { return c.hasAttribute('data-repeater-row'); }); };
		var nextKey = 0;
		rows().forEach(function (r) { nextKey = Math.max(nextKey, (parseInt(r.getAttribute('data-repeater-key'), 10) || 0) + 1); });
		var say = function (msg) {
			if (!status) return;
			status.textContent = '';
			window.setTimeout(function () { status.textContent = msg; }, 30);
		};
		var firstField = function (row) {
			var fields = row.querySelectorAll('input:not([type=hidden]):not([disabled]), select:not([disabled]), textarea:not([disabled]), [data-kit-combobox] button:not([disabled]), [tabindex]:not([tabindex="-1"])');
			for (var i = 0; i < fields.length; i++) {
				var f = fields[i];
				if (!f.closest('[data-repeater-handle]') && !f.closest('.kit-repeater-actions') && !f.hidden && f.offsetParent !== null) return f;
			}
			return null;
		};
		var refresh = function () {
			var rs = rows(), n = rs.length;
			rs.forEach(function (r, i) {
				r.setAttribute('data-repeater-index', i);
				each(r.querySelectorAll('[name]'), function (f) {
					var nm = f.getAttribute('name');
					if (nm.indexOf(name + '[') !== 0) return;
					var close = nm.indexOf(']', name.length + 1);
					if (close > 0) f.setAttribute('name', name + '[' + i + ']' + nm.slice(close + 1));
				});
				each(r.querySelectorAll('[data-repeater-number]'), function (s) { s.textContent = i + 1; });
				var set = function (sel, text) {
					var b = r.querySelector(sel);
					if (b && own(b)) { b.setAttribute('aria-label', text); b.setAttribute('title', text); }
					return b;
				};
				var rm = set('[data-repeater-remove]', fmt(cfg.remove, i + 1));
				if (rm) { rm.type = 'button'; rm.setAttribute('value', name + ':' + i); rm.disabled = n <= min; }
				var up = set('[data-repeater-up]', fmt(cfg.moveUp, i + 1)), down = set('[data-repeater-down]', fmt(cfg.moveDown, i + 1));
				if (up) { up.hidden = !sortable; up.disabled = i === 0; }
				if (down) { down.hidden = !sortable; down.disabled = i === n - 1; }
				var h = set('[data-repeater-handle]', fmt(cfg.drag, i + 1));
				if (h) h.hidden = !(sortable && window.Sortable);
			});
			if (addBtn) { addBtn.type = 'button'; addBtn.disabled = max > 0 && n >= max; }
			if (full) full.hidden = !(max > 0 && n >= max);
		};
		var fire = function (type, row, index) {
			el.dispatchEvent(new CustomEvent('repeater:' + type, { bubbles: true, detail: { row: row, index: index } }));
		};
		var add = function () {
			var n = rows().length;
			if (max > 0 && n >= max) return;
			list.insertAdjacentHTML('beforeend', tpl.innerHTML.split('__INDEX__').join(n).split('__KEY__').join(nextKey++));
			var rs = rows(), row = rs[rs.length - 1];
			refresh();
			if (window.htmx && window.htmx.process) window.htmx.process(row);
			// The kit's other scripts (combobox, time, …) set up what htmx swaps in; this is the same signal.
			row.dispatchEvent(new CustomEvent('htmx:afterSettle', { bubbles: true, detail: { elt: row } }));
			var f = firstField(row);
			if (f) f.focus();
			say(fmt(cfg.added, rs.length));
			fire('add', row, rs.length - 1);
		};
		var remove = function (row) {
			var rs = rows(), i = rs.indexOf(row);
			if (i < 0 || rs.length <= min) return;
			row.remove();
			refresh();
			var rest = rows(), target = rest[i] || rest[i - 1], f = target ? firstField(target) : null;
			if (f) f.focus(); else if (addBtn && !addBtn.disabled) addBtn.focus();
			say(fmt(cfg.removed, i + 1));
			fire('remove', row, i);
		};
		var move = function (row, dir, focusSel) {
			var from = rows().indexOf(row), other = dir < 0 ? row.previousElementSibling : row.nextElementSibling;
			if (!other || !other.hasAttribute('data-repeater-row')) return;
			if (dir < 0) list.insertBefore(row, other); else list.insertBefore(other, row);
			refresh();
			var b = row.querySelector(focusSel);
			if (!b || b.disabled) b = row.querySelector(dir < 0 ? '[data-repeater-down]' : '[data-repeater-up]');
			if (b) b.focus();
			var to = rows().indexOf(row);
			say(fmt(cfg.moved, from + 1, to + 1));
			fire('move', row, to);
		};
		el.addEventListener('click', function (e) {
			var t = e.target.closest ? e.target.closest('button') : null;
			if (!t || !own(t)) return;
			var row = t.closest('[data-repeater-row]');
			if (t.hasAttribute('data-repeater-add')) { e.preventDefault(); add(); }
			else if (row && t.hasAttribute('data-repeater-remove')) { e.preventDefault(); remove(row); }
			else if (row && t.hasAttribute('data-repeater-up')) { e.preventDefault(); move(row, -1, '[data-repeater-up]'); }
			else if (row && t.hasAttribute('data-repeater-down')) { e.preventDefault(); move(row, 1, '[data-repeater-down]'); }
		});
		// A row dragged by SortableJS moves in the DOM: the names follow.
		if (sortable && window.MutationObserver) new MutationObserver(refresh).observe(list, { childList: true });
		refresh();
	});
}`
