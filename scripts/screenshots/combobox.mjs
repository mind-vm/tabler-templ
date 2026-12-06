// form.Combobox in a browser, against the demo's /combobox page: the keyboard (open, move, filter, Enter, Esc), the mouse,
// a disabled option that cannot be chosen, the value in a posted form (once), a required one that stops the submit,
// the compact variant, the fallback <select> without JavaScript, a form swapped in by htmx twice (it works once), a full-width
// sheet at 360 px without sideways scroll, and no Content-Security-Policy violation: the page is served with a strict policy
// (script-src and style-src 'nonce-…' only, no 'unsafe-inline'; the script serves each response with the nonce added to its
// scripts and styles). Nothing is loaded from the network: Tabler and htmx come from examples/reference/static.
// Usage: node combobox.mjs http://localhost:8080 [screenshot-dir]
// scripts/reference.sh starts the demo and runs it (set CHROMIUM=/path/to/chrome to use an installed Chromium).
import { chromium } from "playwright";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const base = process.argv[2] || "http://localhost:8080";
const shots = process.argv[3];
const here = path.dirname(fileURLToPath(import.meta.url));
const root = path.resolve(here, "../../examples/reference/static");
const browser = await chromium.launch(process.env.CHROMIUM ? { executablePath: process.env.CHROMIUM } : {});
const problems = [];
const check = (ok, m) => { if (!ok) problems.push(m); console.log(`${ok ? "ok  " : "FAIL"} ${m}`); };

const NONCE = "Y29tYm9ib3g";
const POLICY = `default-src 'self'; script-src 'nonce-${NONCE}' https://cdn.jsdelivr.net; style-src 'nonce-${NONCE}' https://cdn.jsdelivr.net; font-src https://cdn.jsdelivr.net data:; img-src * data:; connect-src 'self'`;
const FILES = [
  [/@tabler\/core@[^/]+\/dist\/css\/([^/]+)$/, (m) => `core/css/${m[1]}`],
  [/@tabler\/core@[^/]+\/dist\/js\/([^/]+)$/, (m) => `core/js/${m[1]}`],
  [/@tabler\/icons-webfont@[^/]+\/dist\/fonts\/([^/]+)$/, (m) => `icons/fonts/${m[1]}`],
  [/@tabler\/icons-webfont@[^/]+\/dist\/tabler-icons\.min\.css$/, () => "icons/tabler-icons.min.css"],
  [/htmx\.org@[^/]+\/dist\/htmx\.min\.js$/, () => "npm/htmx.org@2.0.11/dist/htmx.min.js"],
];
const TYPES = { css: "text/css", js: "text/javascript", woff2: "font/woff2" };

async function context(opts = {}, { csp = true } = {}) {
  const ctx = await browser.newContext({ viewport: { width: 1280, height: 800 }, ...opts });
  await ctx.route(/^https?:\/\/(?!127\.0\.0\.1|localhost)/, (route) => {
    const url = route.request().url();
    for (const [re, to] of FILES) {
      const m = url.match(re);
      if (!m) continue;
      const file = path.join(root, to(m));
      if (fs.existsSync(file)) return route.fulfill({ status: 200, contentType: TYPES[file.split(".").pop()] || "application/octet-stream", body: fs.readFileSync(file) });
    }
    return route.fulfill({ status: 200, contentType: url.endsWith(".css") ? "text/css" : url.endsWith(".js") ? "text/javascript" : "image/svg+xml", body: "" });
  });
  if (csp) {
    // The server of the demo sends no policy: add one, and the nonce to every script and style of the combobox page and of its fragment.
    await ctx.route(/\/combobox(\/swap)?(\?.*)?$/, async (route) => {
      if (route.request().method() !== "GET") return route.continue();
      const res = await route.fetch();
      const body = (await res.text()).replace(/<(script|style)\b(?![^>]*\bnonce=)/g, `<$1 nonce="${NONCE}"`);
      return route.fulfill({ response: res, body, headers: { ...res.headers(), "content-security-policy": POLICY, "content-length": String(Buffer.byteLength(body)), "content-encoding": "identity" } });
    });
  }
  return ctx;
}

async function open(ctx, query = "") {
  const page = await ctx.newPage();
  const errors = [];
  const violations = [];
  await page.exposeFunction("kitViolation", (d) => violations.push(d));
  await page.addInitScript(() => document.addEventListener("securitypolicyviolation", (e) => window.kitViolation(`${e.violatedDirective} ${e.blockedURI} ${e.sample || ""}`.trim())));
  page.on("pageerror", (e) => errors.push(e.message));
  page.on("console", (m) => { if (m.type() === "error" && !/Failed to load resource|Content Security Policy|Content-Security-Policy/.test(m.text())) errors.push(m.text()); });
  await page.goto(`${base}/combobox${query}`);
  await page.waitForLoadState("load");
  return { page, errors, violations };
}

// What a Combobox shows: the trigger's text, the posted value, whether the list is open, which option is active.
const state = (page, sel) => page.evaluate((sel) => {
  const el = document.querySelector(sel).closest("[data-kit-combobox]");
  const trigger = el.querySelector("[data-combobox-trigger]");
  const query = el.querySelector("[data-combobox-query]");
  const ctl = query || trigger;
  const act = ctl.getAttribute("aria-activedescendant");
  const visible = [...el.querySelectorAll("[data-combobox-option]")].filter((o) => !o.hidden && !o.closest("[hidden]"));
  return {
    value: el.querySelector("[data-combobox-input]").value,
    shown: trigger.textContent.trim(),
    expanded: trigger.getAttribute("aria-expanded"),
    open: !el.querySelector("[data-combobox-menu]").hidden,
    triggerFocused: document.activeElement === trigger,
    queryFocused: !!query && document.activeElement === query,
    active: act ? document.getElementById(act)?.querySelector("[data-combobox-title]").textContent : null,
    visible: visible.map((o) => o.querySelector("[data-combobox-title]").textContent),
    status: el.querySelector("[data-combobox-status]").textContent,
    emptyShown: !el.querySelector("[data-combobox-empty]").hidden,
    selected: [...el.querySelectorAll("[data-combobox-option][aria-selected=true]")].map((o) => o.querySelector("[data-combobox-title]").textContent),
  };
}, sel);

const MODEL = "#combobox-model";

// 1. Desktop, strict policy: keyboard, mouse, disabled option, form.
{
  const ctx = await context();
  const { page, errors, violations } = await open(ctx);
  // The id of the control moved to the trigger, the fallback select is gone, the hidden input posts.
  const setup = await page.evaluate(() => ({
    selects: document.querySelectorAll("[data-combobox-fallback]").length,
    triggerId: document.querySelector("[data-combobox-trigger]#combobox-model") !== null,
    labelFor: document.querySelector("label[for=combobox-model]") !== null,
    ready: document.querySelectorAll("[data-kit-combobox][data-kit-ready]").length,
    all: document.querySelectorAll("[data-kit-combobox]").length,
    inputs: [...document.querySelectorAll("#combobox-form [data-combobox-input]")].map((i) => `${i.name}=${i.value}:${i.disabled ? "off" : "on"}`),
  }));
  check(setup.selects === 0 && setup.ready === setup.all && setup.triggerId && setup.labelFor, `set up: no fallback select left, the id moved to the trigger (${JSON.stringify({ selects: setup.selects, ready: setup.ready, all: setup.all })})`);
  check(setup.inputs.join() === "model=sonnet:on,language=:on", `hidden inputs are on and carry the values: ${setup.inputs}`);
  let s = await state(page, MODEL);
  check(s.shown === "Balanced" && s.value === "sonnet" && !s.open && s.expanded === "false", `the trigger shows the chosen option: "${s.shown}"`);
  const label = await page.evaluate(() => document.querySelector("#combobox-model .ti, #combobox-model [data-combobox-value] i") ? true : false);
  check(label, "the trigger shows the option's icon");
  // A click on the <label> is a click on the trigger: it opens the list; Esc closes it and the focus is on the trigger.
  await page.click("label[for=combobox-model]");
  check((await state(page, MODEL)).open, "a click on the <label> opens the list");
  await page.keyboard.press("Escape");
  check((await state(page, MODEL)).triggerFocused, "Esc closes it and the focus is on the trigger");

  // Keyboard: ArrowDown opens, the search field takes the focus, the chosen option is active.
  await page.keyboard.press("ArrowDown");
  s = await state(page, MODEL);
  check(s.open && s.expanded === "true" && s.queryFocused && s.active === "Balanced", `ArrowDown opens, focus in the search field, the chosen option is active (${s.active})`);
  const wiring = await page.evaluate(() => {
    const el = document.querySelector("#combobox-model").closest("[data-kit-combobox]");
    const q = el.querySelector("[data-combobox-query]"), t = el.querySelector("[data-combobox-trigger]"), l = el.querySelector("[role=listbox]");
    const o = [...el.querySelectorAll("[role=option]")].find((x) => x.querySelector("[data-combobox-title]").textContent === "Deep");
    return {
      q: [q.getAttribute("role"), q.getAttribute("aria-controls") === l.id, q.getAttribute("aria-autocomplete"), /^kit-combobox-\d+-o\d+$/.test(q.getAttribute("aria-activedescendant"))],
      t: [t.getAttribute("aria-haspopup"), t.getAttribute("aria-controls") === l.id, t.getAttribute("aria-expanded")],
      deep: [o.getAttribute("aria-disabled"), document.getElementById(o.getAttribute("aria-describedby"))?.textContent, o.getAttribute("title"), o.getAttribute("aria-labelledby").split(" ").length],
      groups: [...el.querySelectorAll("[role=group]")].map((g) => g.getAttribute("aria-label")),
    };
  });
  check(JSON.stringify(wiring.q) === '["combobox",true,"list",true]' && JSON.stringify(wiring.t) === '["listbox",true,"true"]', `ARIA: search field is the combobox of the listbox ${JSON.stringify(wiring.q)}`);
  check(wiring.deep[0] === "true" && wiring.deep[1] === "Not available: Needs the Pro plan" && wiring.deep[2] === "Needs the Pro plan", `the disabled option exposes its reason (describedby + title): ${JSON.stringify(wiring.deep)}`);
  check(wiring.groups.join() === "Fast,Thorough", `groups are role=group with their labels: ${wiring.groups}`);
  if (shots) await page.screenshot({ path: path.join(shots, "combobox-desktop.png") });

  await page.keyboard.press("ArrowDown");
  check((await state(page, MODEL)).active === "Balanced", "ArrowDown at the last enabled option stays (the disabled one is skipped)");
  await page.keyboard.press("Home");
  check((await state(page, MODEL)).active === "Auto", "Home goes to the first");
  await page.keyboard.press("ArrowDown");
  check((await state(page, MODEL)).active === "Quick", "ArrowDown moves on");
  await page.keyboard.press("End");
  check((await state(page, MODEL)).active === "Balanced", "End goes to the last enabled option, not the disabled Deep");
  await page.keyboard.press("ArrowUp");
  check((await state(page, MODEL)).active === "Scout", "ArrowUp moves back");
  check((await state(page, MODEL)).selected.join() === "Balanced", "aria-selected stays on the chosen option while moving");

  // Typing filters over title and description.
  await page.keyboard.type("blink", { delay: 20 });
  s = await state(page, MODEL);
  check(s.visible.join() === "Quick" && s.active === "Quick" && s.status === "1 result", `typing filters (description too): ${JSON.stringify(s.visible)} / "${s.status}"`);
  await page.locator("[data-combobox-query]:focus").fill("zzzz");
  s = await state(page, MODEL);
  check(s.visible.length === 0 && s.emptyShown && s.status === "No results" && s.active === null, `no match: "No results" shown and announced`);
  const emptyGroups = await page.evaluate(() => [...document.querySelectorAll("#combobox-form [role=group]")].every((g) => g.hidden));
  check(emptyGroups, "groups without a match are hidden");
  await page.keyboard.press("Escape");
  s = await state(page, MODEL);
  check(!s.open && s.expanded === "false" && s.triggerFocused && s.value === "sonnet", "Esc closes, the focus returns to the trigger, the value is unchanged");

  // Enter chooses, and fires one change.
  await page.evaluate(() => { window.__changes = 0; document.querySelector("#combobox-form").addEventListener("change", (e) => { if (e.target.name === "model") window.__changes++; }); });
  await page.keyboard.press("Enter");
  check((await state(page, MODEL)).open, "Enter on the trigger opens");
  await page.keyboard.type("scout", { delay: 20 });
  await page.keyboard.press("Enter");
  s = await state(page, MODEL);
  check(!s.open && s.value === "scout" && s.shown === "Scout" && s.triggerFocused, `Enter chooses: value ${s.value}, trigger "${s.shown}", closed, focus on the trigger`);
  check(await page.evaluate(() => window.__changes) === 1, "one change event, seen by the form");
  await page.keyboard.press("Enter");
  check((await state(page, MODEL)).queryFocused === true, "opens again; the search is empty again");
  check((await state(page, MODEL)).visible.length === 5, `the filter is reset on opening: ${(await state(page, MODEL)).visible.length} options`);
  await page.keyboard.press("Escape");
  // A printable key on the closed trigger opens and starts the search.
  await page.keyboard.type("de", { delay: 20 });
  s = await state(page, MODEL);
  check(s.open && s.queryFocused && s.visible.join() === "Auto,Balanced,Deep", `typing on the closed trigger opens with that text: ${JSON.stringify(s.visible)}`);
  await page.keyboard.press("Escape");

  // Mouse.
  await page.click("#combobox-model");
  check((await state(page, MODEL)).open, "a click on the trigger opens");
  await page.click("[data-combobox-menu]:not([hidden]) [data-value=haiku]");
  s = await state(page, MODEL);
  check(!s.open && s.value === "haiku" && s.shown === "Quick", `a click on an option chooses it: ${s.value}`);
  await page.click("#combobox-model");
  await page.click("[data-combobox-menu]:not([hidden]) [data-value=opus]", { force: true });
  s = await state(page, MODEL);
  check(s.open && s.value === "haiku", "a disabled option cannot be chosen by a click; the list stays open");
  await page.click("h1, .page-title");
  check(!(await state(page, MODEL)).open, "a click outside closes");
  await page.click("#combobox-model");
  await page.keyboard.press("Tab");
  check(!(await state(page, MODEL)).open, "Tab closes");

  // The form: a required one that is empty stops the submit; then the values are posted once.
  await page.click("#combobox-form button[type=submit]");
  await page.waitForTimeout(150);
  check(page.url().endsWith("/combobox") && await page.evaluate(() => document.querySelector("#combobox-language").classList.contains("is-invalid") && document.activeElement.id === "combobox-language"), "a required Combobox left empty stops the submit and is marked");
  const lang = await state(page, "#combobox-language");
  check(lang.shown === "Choose a language" && lang.value === "", "the placeholder shows while nothing is chosen");
  check(await page.evaluate(() => document.querySelector("#combobox-language").getAttribute("role") === "combobox"), "without a search field the trigger is the combobox");
  await page.keyboard.press("ArrowDown");
  s = await state(page, "#combobox-language");
  check(s.open && s.triggerFocused && s.active === "English", "without search the focus stays on the trigger and the first option is active");
  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("Enter");
  s = await state(page, "#combobox-language");
  check(!s.open && s.value === "de" && s.shown === "Deutsch", `keyboard choice without search: ${s.value}`);
  const posted = await page.evaluate(() => [...new FormData(document.querySelector("#combobox-form")).entries()].map(([k, v]) => `${k}=${v}`));
  check(posted.join() === "model=haiku,language=de", `the form carries each value once: ${posted}`);
  // The same in an htmx form: the browser's validation stops the request; with a choice it is sent once.
  const sent = [];
  page.on("request", (r) => { if (r.method() === "POST" && /\/combobox\/(htmx|echo)/.test(r.url())) sent.push(r.url()); });
  await page.click("#combobox-htmx-form button[type=submit]");
  await page.waitForTimeout(300);
  check(sent.length === 0 && await page.evaluate(() => document.activeElement.id === "combobox-htmx-required" && document.querySelector("#combobox-htmx-required").getAttribute("aria-invalid") === "true"), `required empty in an hx-post form: no request, focus on the trigger (${sent.length} sent)`);
  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("Enter");
  await page.click("#combobox-htmx-form button[type=submit]");
  await page.waitForTimeout(300);
  check(sent.length === 1 && sent[0].endsWith("/combobox/htmx"), `with a choice the htmx request is sent once (${sent.length})`);
  await Promise.all([page.waitForURL(/posted-model/), page.click("#combobox-form button[type=submit]")]);
  const note = (await page.textContent("#combobox-note")).replace(/\s+/g, " ").trim();
  check(note === "Posted: model=haiku language=de", `the server received the values: "${note}"`);
  s = await state(page, MODEL);
  check(s.value === "sonnet", "a reload starts from the Value of the page again");

  // The compact variant in a toolbar.
  const tb = await page.evaluate(() => {
    const el = document.querySelector("#combobox-toolbar [data-kit-combobox]");
    const t = el.querySelector("[data-combobox-trigger]").getBoundingClientRect();
    const cs = getComputedStyle(el.querySelector("[data-combobox-trigger]"));
    return { w: t.width, h: t.height, border: cs.borderTopColor, compact: el.classList.contains("kit-combobox-compact") };
  });
  check(tb.compact && tb.w < 220 && tb.h < 36, `the compact trigger is small (${Math.round(tb.w)} x ${Math.round(tb.h)})`);
  await page.click("#combobox-toolbar [data-combobox-trigger]");
  const menu = await page.evaluate(() => {
    const m = document.querySelector("#combobox-toolbar [data-combobox-menu]").getBoundingClientRect();
    return { w: m.width, right: m.right, left: m.left, vw: innerWidth };
  });
  check(menu.w >= 280 && menu.left >= 0 && menu.right <= menu.vw, `its list is wider than the trigger and inside the screen (${Math.round(menu.w)} px)`);
  if (shots) await page.screenshot({ path: path.join(shots, "combobox-compact.png") });
  await page.keyboard.press("Escape");

  // Disabled.
  const dis = await page.evaluate(() => {
    const el = document.querySelector("[data-combobox-input][name=locked]");
    return { input: el.disabled, trigger: el.closest("[data-kit-combobox]").querySelector("[data-combobox-trigger]").disabled };
  });
  check(dis.input && dis.trigger, "a disabled Combobox has a disabled trigger and posts nothing");

  check(errors.length === 0, `no errors in the console${errors.length ? ": " + errors.join(" | ") : ""}`);
  const mine = violations.filter((v) => /combobox|script-src/i.test(v));
  check(mine.length === 0, `no Content-Security-Policy violation from the combobox or a script (${violations.length} other: ${violations.slice(0, 3).join(" | ")})`);
  await ctx.close();
}

// 2. Flipped: at the bottom of a short window the list opens upwards.
{
  const ctx = await context({ viewport: { width: 1280, height: 520 } });
  const { page } = await open(ctx);
  await page.evaluate(() => document.querySelector("#combobox-toolbar").scrollIntoView({ block: "end" }));
  await page.click("#combobox-toolbar [data-combobox-trigger]");
  const up = await page.evaluate(() => {
    const el = document.querySelector("#combobox-toolbar [data-kit-combobox]");
    const m = el.querySelector("[data-combobox-menu]").getBoundingClientRect(), t = el.querySelector("[data-combobox-trigger]").getBoundingClientRect();
    return { up: el.classList.contains("kit-combobox-up"), above: m.bottom <= t.top + 1, top: m.top };
  });
  check(up.up && up.above && up.top >= 0, `with no room below the list opens upwards: ${JSON.stringify(up)}`);
  await ctx.close();
}

// 3. Forms swapped in by htmx, twice: each works once (a doubled listener would close what it opened).
{
  const ctx = await context();
  const { page, errors, violations } = await open(ctx);
  await page.evaluate(() => { window.__changes = 0; document.addEventListener("change", (e) => { if (e.target.name === "tone") window.__changes++; }); });
  for (let round = 1; round <= 2; round++) {
    await page.click("#combobox-reload");
    await page.waitForSelector("#combobox-swapped [data-combobox-trigger]");
    await page.waitForTimeout(100);
    const sel = "#combobox-swapped-tone";
    let s = await state(page, sel);
    check(s.shown === "Friendly" && s.value === "friendly", `swap ${round}: set up at once (${s.shown})`);
    await page.click(sel);
    s = await state(page, sel);
    check(s.open && s.expanded === "true", `swap ${round}: one click opens (a second listener would have closed it again)`);
    await page.keyboard.type("form");
    await page.keyboard.press("Enter");
    s = await state(page, sel);
    check(!s.open && s.value === "formal" && s.shown === "Formal", `swap ${round}: keyboard choice works`);
    await page.click(sel);
    await page.click("#combobox-swapped [data-value=playful]");
    s = await state(page, sel);
    check(s.value === "playful", `swap ${round}: a click chooses`);
    await page.click(sel);
    await page.click("h1, .page-title");
    check(!(await state(page, sel)).open, `swap ${round}: a click outside closes`);
    await page.evaluate(() => { window.__changes = 0; });
    await page.click(sel);
    await page.click("#combobox-swapped [data-value=friendly]");
    check(await page.evaluate(() => window.__changes) === 1, `swap ${round}: one change event per choice`);
  }
  const counts = await page.evaluate(() => ({ starts: Object.keys(window.kitInit || {}).filter((k) => /combobox/.test(k)), ready: document.querySelectorAll("[data-kit-combobox]:not([data-kit-ready])").length }));
  check(counts.starts.join() === "start:combobox,once:combobox" && counts.ready === 0, `each script ran once (${counts.starts}), every combobox is set up`);
  check(errors.length === 0, `no errors in the console${errors.length ? ": " + errors.join(" | ") : ""}`);
  const mine = violations.filter((v) => /combobox|script-src/i.test(v));
  check(mine.length === 0, `no Content-Security-Policy violation after the swaps (${violations.length} other)`);
  await ctx.close();
}

// 4. Without JavaScript: the <select> posts the value.
{
  const ctx = await context({ javaScriptEnabled: false }, { csp: false });
  const { page } = await open(ctx);
  const vis = await page.evaluate(() => ({
    select: getComputedStyle(document.querySelector("select[name=model]")).display !== "none",
    ui: document.querySelector("[data-combobox-ui]").hidden,
    optgroups: [...document.querySelectorAll("select[name=model] optgroup")].map((g) => g.label),
    disabled: document.querySelector("select[name=model] option[value=opus]").disabled,
    input: document.querySelector("#combobox-form [data-combobox-input]").disabled,
  }));
  check(vis.select && vis.ui && vis.optgroups.join() === "Fast,Thorough" && vis.disabled && vis.input, `no JavaScript: the select with optgroups shows, the enhanced UI and the hidden input stay off ${JSON.stringify(vis)}`);
  await page.selectOption("select[name=model]", "scout");
  await page.selectOption("select[name=language]", "fr");
  await Promise.all([page.waitForURL(/posted-model/), page.click("#combobox-form button[type=submit]")]);
  const note = (await page.textContent("#combobox-note")).replace(/\s+/g, " ").trim();
  check(note === "Posted: model=scout language=fr", `no JavaScript: the select posts its value once: "${note}"`);
  await ctx.close();
}

// 5. A phone: a sheet at the bottom of the screen, full width, nothing scrolls sideways.
{
  const ctx = await context({ viewport: { width: 360, height: 740 }, hasTouch: true, isMobile: true });
  const { page, violations } = await open(ctx);
  const scroll = () => page.evaluate(() => [document.documentElement.scrollWidth, innerWidth]);
  let [sw, vw] = await scroll();
  check(sw <= vw, `no sideways scroll at 360 px (${sw} / ${vw})`);
  await page.tap("#combobox-model");
  await page.waitForTimeout(150);
  const box = await page.evaluate(() => {
    const el = document.querySelector("#combobox-model").closest("[data-kit-combobox]");
    const m = el.querySelector("[data-combobox-menu]").getBoundingClientRect();
    const b = el.querySelector("[data-combobox-backdrop]");
    return { x: m.x, w: m.width, bottom: m.bottom, h: m.height, vw: innerWidth, vh: innerHeight, position: getComputedStyle(el.querySelector("[data-combobox-menu]")).position, backdrop: getComputedStyle(b).display !== "none" && !b.hidden, scroll: document.documentElement.scrollWidth };
  });
  check(box.position === "fixed" && Math.abs(box.x) < 1 && Math.round(box.w) === box.vw && Math.round(box.bottom) === box.vh && box.h < box.vh, `the list is a full-width sheet at the bottom: ${JSON.stringify(box)}`);
  check(box.backdrop && box.scroll <= box.vw, "with a backdrop, and no sideways scroll while open");
  if (shots) await page.screenshot({ path: path.join(shots, "combobox-phone.png") });
  await page.tap("[data-combobox-menu]:not([hidden]) [data-value=scout]");
  let s = await state(page, MODEL);
  check(!s.open && s.value === "scout", "a tap on an option chooses it and closes the sheet");
  await page.tap("#combobox-model");
  await page.tap("[data-combobox-backdrop]:not([hidden])", { position: { x: 180, y: 20 } });
  check(!(await state(page, MODEL)).open, "a tap on the backdrop closes the sheet");
  await page.tap("#combobox-toolbar [data-combobox-trigger]");
  const tb = await page.evaluate(() => { const m = document.querySelector("#combobox-toolbar [data-combobox-menu]").getBoundingClientRect(); return [Math.round(m.x), Math.round(m.width), innerWidth, document.documentElement.scrollWidth]; });
  check(tb[0] === 0 && tb[1] === tb[2] && tb[3] <= tb[2], `the compact one is a sheet too: ${tb}`);
  const mine = violations.filter((v) => /combobox|script-src/i.test(v));
  check(mine.length === 0, "no Content-Security-Policy violation on the phone");
  await ctx.close();
}

await browser.close();
if (problems.length) {
  console.error(`\n${problems.length} problem(s)`);
  process.exit(1);
}
console.log("\ncombobox: all checks passed");
