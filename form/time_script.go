package form

// timeSetup sets up the time fields below a root (plugin.Start: on the page, then on content swapped in by
// htmx; a field is set up once, data-kit-ready). Without it a TimeInput is the browser's own
// <input type="time">. With it:
//   - a field marked data-time-24 (a 24-hour locale, or Clock24) becomes a text field "HH:MM" on desktop
//     browsers, because the native field follows the browser's language and cannot be told to show 24
//     hours. Typing is forgiving ("930" is 09:30), the arrow keys move by the step, and Min, Max and Step
//     are checked (setCustomValidity), so the browser's own validation blocks the submit. On a touch device
//     the native field stays: its wheel is the better control there. The value that is posted is "HH:MM"
//     in both cases.
//   - in a range (data-kit-time-range) the end must not be before the start; the end's lower bound follows
//     the start.
//
// Everything is classes and attributes: no inline handler, no inline style.
const timeSetup = `function (root) {
	var SEL = '[data-kit-time]';
	var each = function (list, fn) { Array.prototype.forEach.call(list, fn); };
	var coarse = function () { return window.matchMedia && window.matchMedia('(pointer: coarse)').matches; };
	var pad = function (n) { return (n < 10 ? '0' : '') + n; };
	// parse reads "9", "930", "9:30", "09:30:15" and "093015" as seconds since midnight, or null.
	var parse = function (s) {
		s = String(s || '').replace(/\s+/g, '');
		var m = /^(\d{1,2}):(\d{1,2})(?::(\d{1,2}))?$/.exec(s), h, mi, se = 0;
		if (m) { h = +m[1]; mi = +m[2]; se = m[3] ? +m[3] : 0; }
		else if ((m = /^(\d{1,2})$/.exec(s))) { h = +m[1]; mi = 0; }
		else if ((m = /^(\d{1,2})(\d{2})$/.exec(s))) { h = +m[1]; mi = +m[2]; }
		else if ((m = /^(\d{2})(\d{2})(\d{2})$/.exec(s))) { h = +m[1]; mi = +m[2]; se = +m[3]; }
		else return null;
		return h < 24 && mi < 60 && se < 60 ? h * 3600 + mi * 60 + se : null;
	};
	var fmt = function (sec, withSeconds) {
		var s = pad(Math.floor(sec / 3600) % 24) + ':' + pad(Math.floor(sec / 60) % 60);
		return withSeconds ? s + ':' + pad(sec % 60) : s;
	};
	var fill = function (msg, arg) { return String(msg || '').replace('%s', arg); };
	var found = root.matches && root.matches(SEL) ? [root] : [];
	each(root.querySelectorAll(SEL), function (el) { found.push(el); });
	found.forEach(function (el) {
		if (el.hasAttribute('data-kit-ready')) return;
		el.setAttribute('data-kit-ready', '');
		var cfg = {};
		try { cfg = JSON.parse(el.getAttribute('data-time-config') || '{}'); } catch (e) {}
		var seconds = el.hasAttribute('data-time-seconds');
		var step = +el.getAttribute('data-time-step') || (seconds ? 1 : 60);
		var min = parse(el.getAttribute('data-time-min')), max = parse(el.getAttribute('data-time-max'));
		var range = el.closest('[data-kit-time-range]');
		var isTo = el.hasAttribute('data-time-to');
		var partner = range ? range.querySelector(isTo ? '[data-time-from]' : '[data-time-to]') : null;
		var text = el.hasAttribute('data-time-24') && !coarse() && el.type === 'time';
		if (text) {
			el.type = 'text';
			el.inputMode = 'numeric';
			el.autocomplete = 'off';
			el.placeholder = seconds ? 'HH:MM:SS' : 'HH:MM';
			el.maxLength = seconds ? 8 : 5;
			['min', 'max', 'step'].forEach(function (n) { el.removeAttribute(n); });
		}
		var lower = function () {
			var from = isTo && partner ? parse(partner.value) : null;
			return from !== null && (min === null || from > min) ? from : min;
		};
		// validate sets the browser's validity message for the field; it returns the parsed seconds.
		var validate = function () {
			var v = parse(el.value), lo = lower(), msg = '';
			if (el.value === '') v = null;
			else if (v === null) { msg = text ? cfg.invalid : ''; }
			else if (lo !== null && v < lo) {
				msg = lo !== min ? cfg.endBeforeStart : fill(cfg.outOfRange, fmt(min, seconds) + (max !== null ? ' – ' + fmt(max, seconds) : ' …'));
			} else if (max !== null && v > max) {
				msg = fill(cfg.outOfRange, (min !== null ? fmt(min, seconds) : '00:00') + ' – ' + fmt(max, seconds));
			} else if (text && (v - (min || 0)) % step !== 0) {
				msg = fill(cfg.offStep, step % 3600 === 0 ? (step / 3600) + ' h' : step % 60 === 0 ? (step / 60) + ' min' : step + ' s');
			}
			el.setCustomValidity(msg);
			return v;
		};
		var emit = function (n) { el.dispatchEvent(new Event(n, { bubbles: true })); };
		var normalize = function () {
			var v = parse(el.value);
			if (text && v !== null) el.value = fmt(v, seconds);
			validate();
		};
		var move = function (dir) {
			var v = parse(el.value), base = min || 0, lo = lower(), n;
			if (v === null) n = dir > 0 ? (lo !== null ? lo : base) : (max !== null ? max : 86400 - step);
			else n = dir > 0 ? Math.floor((v - base) / step + 1) * step + base : Math.ceil((v - base) / step - 1) * step + base;
			if (lo !== null && n < lo) n = lo;
			if (max !== null && n > max) n = max;
			n = Math.max(0, Math.min(86399, n));
			el.value = fmt(n, seconds);
			validate();
			emit('input');
			emit('change');
		};
		if (text) {
			el.addEventListener('input', function () {
				var c = el.value.replace(/[^\d:]/g, '');
				if (c !== el.value) el.value = c;
				validate();
			});
			el.addEventListener('keydown', function (e) {
				if (e.key === 'ArrowUp' || e.key === 'ArrowDown') { e.preventDefault(); move(e.key === 'ArrowUp' ? 1 : -1); }
				else if (e.key === 'Enter') normalize();
			});
			el.addEventListener('blur', normalize);
		} else {
			el.addEventListener('input', validate);
		}
		el.addEventListener('change', normalize);
		if (isTo && partner) {
			var follow = function () {
				if (!text && parse(partner.value) !== null) el.min = partner.value;
				validate();
			};
			partner.addEventListener('input', follow);
			partner.addEventListener('change', follow);
			follow();
		}
		validate();
	});
}`
