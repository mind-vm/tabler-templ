(function () {
	'use strict';
	// A minimal MCP Apps host for the demo: it plays what Claude or ChatGPT do around a view.
	var base = location.pathname.replace(/\/$/, '');
	var frame = document.getElementById('view');
	var logList = document.getElementById('log');
	var chat = document.getElementById('chat');
	var query = new URLSearchParams(location.search);
	var theme = query.get('theme') === 'dark' ? 'dark' : 'light', lang = query.get('lang') === 'de' ? 'de-DE' : 'en-US';
	var hostStyles = false, initialized = false, args = {}, mode = 'inline', maxHeight = Number(query.get('maxHeight')) || 4000, appModes = [];
	var box = document.getElementById('frame-box');
	// ?tool=order_insights plays the conversation that asked for the charts view; default the list.
	var toolName = query.get('tool') === 'order_insights' ? 'order_insights' : 'list_orders';

	var log = function (dir, m) {
		var li = document.createElement('li');
		li.className = 'list-group-item py-2';
		var what = m.method || (m.error ? 'error' : 'result') + ' #' + m.id;
		var body = JSON.stringify(m.params || m.result || m.error || {});
		if (body.length > 160) body = body.slice(0, 160) + '…';
		li.innerHTML = '<span class="badge ' + (dir === 'in' ? 'bg-blue-lt' : 'bg-green-lt') + ' me-1"></span><strong></strong> <span class="text-secondary"></span>';
		li.children[0].textContent = dir === 'in' ? 'view → host' : 'host → view';
		li.children[1].textContent = what;
		li.children[2].textContent = body;
		li.dataset.method = what;
		logList.appendChild(li);
		logList.scrollTop = logList.scrollHeight;
	};
	var post = function (m) { m.jsonrpc = '2.0'; log('out', m); frame.contentWindow.postMessage(m, '*'); };
	var reply = function (id, result) { post({ id: id, result: result }); };
	var fail = function (id, message) { post({ id: id, error: { code: -32000, message: message } }); };
	var notify = function (method, params) { if (initialized) post({ method: method, params: params }); };

	// The view's calls carry its _meta (the host's locale, theme and time zone, from the bridge); the
	// model's own call (list_orders at the start) carries none.
	var callTool = function (name, a, meta) {
		var body = { name: name, arguments: a || {} };
		if (meta) body._meta = meta;
		return fetch(base + '/call', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) })
			.then(function (r) { if (!r.ok) throw new Error(r.statusText); return r.json(); });
	};

	var variables = function () {
		return hostStyles ? {
			'--color-background-primary': 'light-dark(#faf9f5, #262624)',
			'--color-background-secondary': 'light-dark(#f0eee6, #1f1e1d)',
			'--color-text-primary': 'light-dark(#141413, #faf9f5)',
			'--color-text-secondary': 'light-dark(#5e5d59, #c2c0b6)',
			'--color-border-primary': 'light-dark(#e3dfd2, #3e3e38)',
			'--font-sans': 'Georgia, serif',
			'--border-radius-md': '10px'
		} : {};
	};
	// Fullscreen fills the window (a fixed height); inline is flexible up to maxHeight.
	var dimensions = function () { return mode === 'fullscreen' ? { height: window.innerHeight } : { maxHeight: maxHeight }; };
	var setMode = function (m) {
		mode = m;
		box.classList.toggle('position-fixed', m === 'fullscreen');
		box.classList.toggle('top-0', m === 'fullscreen');
		box.classList.toggle('start-0', m === 'fullscreen');
		box.style.cssText = m === 'fullscreen' ? 'width:100vw;height:100vh;z-index:1050;margin:0' : '';
		frame.style.height = m === 'fullscreen' ? '100%' : frame.style.height;
		notify('ui/notifications/host-context-changed', { displayMode: m, containerDimensions: dimensions() });
	};
	var hostContext = function () {
		return { theme: theme, styles: { variables: variables() }, displayMode: mode, availableDisplayModes: ['inline', 'fullscreen'],
			containerDimensions: dimensions(), locale: lang, timeZone: 'Europe/Berlin', platform: 'web' };
	};

	// The host builds the sandbox's CSP from the resource's _meta.ui.csp (default: nothing outside; data: for fonts, which a self-contained view inlines).
	var policy = function (meta) {
		var c = (meta && meta.ui && meta.ui.csp) || {};
		var res = (c.resourceDomains || []).join(' ');
		var conn = (c.connectDomains || []).join(' ') || "'none'";
		return "default-src 'none'; script-src 'self' 'unsafe-inline' " + res + "; style-src 'self' 'unsafe-inline' " + res +
			"; img-src 'self' data: " + res + "; font-src 'self' data: " + res + "; media-src 'self' data: " + res +
			'; connect-src ' + conn + "; frame-src 'none'; object-src 'none'; base-uri 'self'";
	};

	var open = function (toolArgs) {
		args = toolArgs || {};
		initialized = false;
		fetch(base + '/tools').then(function (r) { return r.json(); }).then(function (tools) {
			var tool = tools.find(function (t) { return t.name === toolName; });
			var uri = tool._meta.ui.resourceUri;
			return fetch(base + '/resource?uri=' + encodeURIComponent(uri)).then(function (r) { return r.json(); });
		}).then(function (res) {
			var csp = '<meta http-equiv="Content-Security-Policy" content="' + policy(res._meta) + '">';
			// The host grants what the resource asks for, as the iframe's allow attribute.
			var perms = (res._meta && res._meta.ui && res._meta.ui.permissions) || {};
			var allow = Object.keys(perms).map(function (k) { return k === 'clipboardWrite' ? 'clipboard-write' : k; }).join(' ');
			if (allow) frame.setAttribute('allow', allow); else frame.removeAttribute('allow');
			document.getElementById('permissions').textContent = allow || 'none';
			frame.srcdoc = res.text.replace(/<head>/i, '<head>' + csp);
			var border = res._meta && res._meta.ui && res._meta.ui.prefersBorder;
			document.getElementById('frame-box').classList.toggle('border', border !== false);
		});
	};

	window.addEventListener('message', function (e) {
		if (e.source !== frame.contentWindow) return;
		var m = e.data;
		if (!m || m.jsonrpc !== '2.0') return;
		log('in', m);
		var p = m.params || {};
		switch (m.method) {
			case 'ui/initialize':
				appModes = (p.appCapabilities && p.appCapabilities.availableDisplayModes) || [];
				reply(m.id, { protocolVersion: '2026-01-26', hostInfo: { name: 'tabler-templ demo host', version: '1.0.0' },
					hostCapabilities: { openLinks: {}, serverTools: {}, logging: {}, updateModelContext: { text: {} } }, hostContext: hostContext() });
				return;
			case 'ui/notifications/initialized':
				initialized = true;
				notify('ui/notifications/tool-input', { arguments: args });
				callTool(toolName, args).then(function (r) { notify('ui/notifications/tool-result', r); });
				return;
			case 'ui/notifications/size-changed':
				if (mode !== 'fullscreen') frame.style.height = Math.min(p.height, maxHeight) + 'px';
				return;
			case 'tools/call':
				callTool(p.name, p.arguments, p._meta).then(function (r) { reply(m.id, r); }, function (err) { fail(m.id, err.message); });
				return;
			case 'ui/message':
				var text = (p.content || []).map(function (c) { return c.text || ''; }).join('\n');
				var b = document.createElement('div');
				b.className = 'chat-bubble chat-bubble-me ms-auto mt-2';
				b.style.maxWidth = '24rem';
				b.textContent = text;
				chat.appendChild(b);
				reply(m.id, {});
				return;
			case 'ui/update-model-context':
				// The latest update replaces the earlier ones; the model reads it at its next turn.
				if (!p.content && !p.structuredContent) { fail(m.id, 'Invalid content format'); return; }
				document.getElementById('model-context').textContent = (p.content || []).map(function (c) { return c.text || ''; }).join(' ') ||
					JSON.stringify(p.structuredContent);
				reply(m.id, {});
				return;
			case 'ui/request-display-mode':
				// Only a mode the host offers and the view declared; otherwise the current one.
				var want = p.mode;
				if (['inline', 'fullscreen'].indexOf(want) >= 0 && appModes.indexOf(want) >= 0 && want !== mode) {
					reply(m.id, { mode: want });
					setMode(want);
				} else reply(m.id, { mode: mode });
				return;
			case 'ui/open-link':
				if (!/^https?:\/\//.test(p.url)) { fail(m.id, 'Invalid URL'); return; }
				window.open(p.url, '_blank', 'noopener');
				reply(m.id, {});
				return;
			case 'notifications/message':
				return;
		}
		if (m.id != null && m.method) post({ id: m.id, error: { code: -32601, message: 'Method not found' } });
	});

	document.querySelectorAll('[data-lang]').forEach(function (b) {
		b.classList.toggle('active', b.dataset.lang === lang.slice(0, 2));
		b.addEventListener('click', function () {
			lang = b.dataset.lang === 'de' ? 'de-DE' : 'en-US';
			document.querySelectorAll('[data-lang]').forEach(function (x) { x.classList.toggle('active', x === b); });
			notify('ui/notifications/host-context-changed', { locale: lang });
		});
	});
	document.querySelectorAll('[data-theme]').forEach(function (b) {
		b.classList.toggle('active', b.dataset.theme === theme);
		b.addEventListener('click', function () {
			theme = b.dataset.theme;
			document.querySelectorAll('[data-theme]').forEach(function (x) { x.classList.toggle('active', x === b); });
			document.documentElement.setAttribute('data-bs-theme', theme);
			notify('ui/notifications/host-context-changed', { theme: theme, styles: { variables: variables() } });
		});
	});
	document.getElementById('host-styles').addEventListener('click', function (e) {
		hostStyles = !hostStyles;
		e.currentTarget.classList.toggle('active', hostStyles);
		e.currentTarget.setAttribute('aria-pressed', String(hostStyles));
		// Views take them with mcpapp.Props.HostStyles, as the demo's does.
		notify('ui/notifications/host-context-changed', { styles: { variables: variables() } });
	});

	document.getElementById('limit-height').addEventListener('click', function (e) {
		var on = maxHeight === 4000;
		maxHeight = on ? 240 : 4000;
		e.currentTarget.classList.toggle('active', on);
		e.currentTarget.setAttribute('aria-pressed', String(on));
		if (mode === 'inline') frame.style.height = Math.min(parseInt(frame.style.height, 10) || 0, maxHeight) + 'px';
		notify('ui/notifications/host-context-changed', { containerDimensions: dimensions() });
	});
	window.addEventListener('resize', function () { if (mode === 'fullscreen') notify('ui/notifications/host-context-changed', { containerDimensions: dimensions() }); });

	document.documentElement.setAttribute('data-bs-theme', theme);
	open({});
})();
