// form.TimeInput, form.TimeRange and form.Repeater in a browser, against the demo's /time-input and /repeater pages:
// the 24-hour text field (arrow keys by the step, forgiving input, limits, step and range checks), the native field for
// English and without JavaScript, a row added (names, focus, live region), removed (renumbered, focus), moved, the limits
// Min and Max, a row moved in the DOM as SortableJS does, a posted form read back by the server, an htmx form that works
// after its swap, and the buttons without JavaScript. Tabler and htmx come from examples/reference/static; SortableJS and
// the images are loaded from the network when the machine is online (the drag handle test is skipped otherwise).
// Usage: node formrows.mjs http://localhost:8080 [screenshot-dir]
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

const FILES = [
  [/@tabler\/core@[^/]+\/dist\/css\/([^/]+)$/, (m) => `core/css/${m[1]}`],
  [/@tabler\/core@[^/]+\/dist\/js\/([^/]+)$/, (m) => `core/js/${m[1]}`],
  [/@tabler\/icons-webfont@[^/]+\/dist\/fonts\/([^/]+)$/, (m) => `icons/fonts/${m[1]}`],
  [/@tabler\/icons-webfont@[^/]+\/dist\/tabler-icons\.min\.css$/, () => "icons/tabler-icons.min.css"],
  [/htmx\.org@[^/]+\/dist\/htmx\.min\.js$/, () => "npm/htmx.org@2.0.11/dist/htmx.min.js"],
];
const TYPES = { css: "text/css", js: "text/javascript", woff2: "font/woff2" };

async function context(opts = {}) {
  const ctx = await browser.newContext({ viewport: { width: 1280, height: 800 }, ...opts });
  await ctx.route(/^https?:\/\/(?!127\.0\.0\.1|localhost)/, (route) => {
    const url = route.request().url();
    for (const [re, to] of FILES) {
      const m = url.match(re);
      if (!m) continue;
      const file = path.join(root, to(m));
      if (fs.existsSync(file)) return route.fulfill({ status: 200, contentType: TYPES[file.split(".").pop()] || "application/octet-stream", body: fs.readFileSync(file) });
    }
    // Everything else (SortableJS, avatars, fonts we do not ship) comes from the network.
    return route.continue();
  });
  return ctx;
}

async function open(ctx, url) {
  const page = await ctx.newPage();
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));
  page.on("console", (m) => { if (m.type() === "error" && !/Failed to load resource/.test(m.text())) errors.push(m.text()); });
  await page.goto(`${base}${url}`);
  await page.waitForLoadState("load");
  return { page, errors };
}

const names = (page, sel) => page.$$eval(`${sel} [data-repeater-row] input`, (els) => els.map((e) => e.name));
const rowCount = (page, sel) => page.$$eval(`${sel} [data-repeater-rows] > [data-repeater-row]`, (r) => r.length);
const focused = (page) => page.evaluate(() => document.activeElement && (document.activeElement.name || document.activeElement.id || document.activeElement.tagName));
const sidewaysScroll = (page) => page.evaluate(() => document.documentElement.scrollWidth > document.documentElement.clientWidth);
// shot waits for the fonts and the images, so the icons and avatars are there.
const shot = async (page, name) => {
  if (!shots) return;
  await page.evaluate(async () => {
    await document.fonts.ready;
    await Promise.all([...document.images].map((i) => i.complete ? null : new Promise((r) => { i.onload = i.onerror = r; })));
  });
  await page.waitForTimeout(300);
  await page.screenshot({ path: path.join(shots, name), fullPage: true });
};

// ---- TimeInput
{
  const ctx = await context();
  const { page, errors } = await open(ctx, "/time-input?lang=de");
  const start = page.locator("#start");
  check((await start.getAttribute("type")) === "text", "German: the field is the 24-hour text field");
  check((await start.inputValue()) === "09:00", "the value is kept");
  await start.focus();
  await page.keyboard.press("ArrowUp");
  check((await start.inputValue()) === "09:15", "ArrowUp moves by the step (15 min)");
  for (let i = 0; i < 6; i++) await page.keyboard.press("ArrowDown");
  check((await start.inputValue()) === "08:00", "ArrowDown stops at Min");
  for (let i = 0; i < 50; i++) await page.keyboard.press("ArrowUp");
  check((await start.inputValue()) === "18:00", "ArrowUp stops at Max");
  await start.fill("1730");
  await start.blur();
  check((await start.inputValue()) === "17:30", "'1730' is read as 17:30");
  await start.fill("9");
  await start.blur();
  check((await start.inputValue()) === "09:00", "'9' is read as 09:00");
  await start.fill("0907");
  await start.blur();
  check(await start.evaluate((e) => !e.validity.valid && e.validity.customError), "a time off the step is invalid");
  await start.fill("1830");
  await start.blur();
  check(await start.evaluate((e) => !e.validity.valid && e.validity.customError), "a time past Max is invalid");
  await start.fill("12:3x");
  check(await start.evaluate((e) => e.value === "12:3"), "letters are not typed");
  await start.fill("0930");
  await start.blur();
  check(await start.evaluate((e) => e.validity.valid), "a valid time is valid again");

  const from = page.locator("#open"), to = page.locator("#open-to");
  check((await from.getAttribute("name")) === "open.from" && (await to.getAttribute("name")) === "open.to", "range field names");
  await to.fill("08:00");
  await to.blur();
  check(await to.evaluate((e) => !e.validity.valid), "an end before the start is invalid");
  await to.fill("18:00");
  await to.blur();
  check(await to.evaluate((e) => e.validity.valid), "a later end is valid");
  await from.fill("19:00");
  await from.blur();
  check(await to.evaluate((e) => !e.validity.valid), "moving the start past the end invalidates the end");
  await from.fill("09:00");
  await from.blur();
  await page.fill("#exact", "13:45:10");
  await page.click("#time-form button[type=submit]");
  await page.waitForLoadState("load");
  const note = await page.locator("#time-note").innerText();
  check(/start=09:30/.test(note) && /open=09:00 – 18:00/.test(note) && /exact=13:45:10/.test(note), `the server reads the posted times (${note.replace(/\s+/g, " ")})`);
  check(errors.length === 0, `no browser errors ${errors}`);
  await ctx.close();
}
{
  const ctx = await context();
  const { page } = await open(ctx, "/time-input?lang=en");
  check((await page.locator("#start").getAttribute("type")) === "time", "English: the browser's own field");
  check((await page.locator("#t24").getAttribute("type")) === "text", "Clock24 forces the text field");
  check((await page.locator("#tnative").getAttribute("type")) === "time", "ClockNative keeps the native field");
  await ctx.close();
}
{
  const ctx = await context({ javaScriptEnabled: false });
  const { page } = await open(ctx, "/time-input?lang=de");
  check((await page.locator("#start").getAttribute("type")) === "time", "without JavaScript the field is <input type=time>");
  check((await page.locator("#start").getAttribute("step")) === "900", "with its step");
  await ctx.close();
}
{
  const ctx = await context();
  const { page } = await open(ctx, "/time-input?lang=en");
  await shot(page, "time-input-desktop.png");
  await ctx.close();
  const ph = await context({ viewport: { width: 390, height: 800 }, deviceScaleFactor: 2 });
  const p2 = await open(ph, "/time-input?lang=en");
  check(!(await sidewaysScroll(p2.page)), "time input: no sideways scroll at 390 px");
  await shot(p2.page, "time-input-phone.png");
  await ph.close();
}

// ---- Repeater
{
  const ctx = await context();
  const { page, errors } = await open(ctx, "/repeater");
  const main = "#invoice-main";
  check((await rowCount(page, main)) === 2, "two rows to start");
  check((await names(page, main)).join() === "items[0].name,items[0].qty,items[0].price,items[1].name,items[1].qty,items[1].price", "names follow the scheme");
  check(await page.locator(`${main} [data-repeater-add]`).evaluate((b) => b.type === "button"), "the add button is a plain button with JavaScript");

  await page.click(`${main} [data-repeater-add]`);
  check((await rowCount(page, main)) === 3, "add: a third row");
  check((await names(page, main)).slice(-3).join() === "items[2].name,items[2].qty,items[2].price", "add: the new row has the next index");
  check((await focused(page)) === "items[2].name", `add: the focus is in the new row's first field (${await focused(page)})`);
  await page.waitForTimeout(100);
  check(/3/.test(await page.locator(`${main} [data-repeater-status]`).innerText()), "add: the live region says which row");
  const ids = await page.$$eval(`${main} [data-repeater-rows] input`, (els) => els.map((e) => e.id));
  check(new Set(ids).size === ids.length, "ids are unique");
  await page.fill(`${main} input[name="items[2].name"]`, "Travel");
  await page.fill(`${main} input[name="items[2].qty"]`, "3");
  await page.fill(`${main} input[name="items[2].price"]`, "10");

  // remove the middle row: renumbered, focus on the row that took its place
  const label = await page.locator(`${main} [data-repeater-row] >> nth=1 >> [data-repeater-remove]`).getAttribute("aria-label");
  check(/2/.test(label || ""), `each remove button names its row (${label})`);
  await page.click(`${main} [data-repeater-row] >> nth=1 >> [data-repeater-remove]`);
  check((await rowCount(page, main)) === 2, "remove: two rows");
  check((await names(page, main)).join() === "items[0].name,items[0].qty,items[0].price,items[1].name,items[1].qty,items[1].price", "remove: renumbered without a gap");
  check((await page.inputValue(`${main} input[name="items[1].name"]`)) === "Travel", "remove: the right row stayed");
  check((await focused(page)) === "items[1].name", "remove: the focus goes to the row that took its place");

  // move up / down
  await page.click(`${main} [data-repeater-row] >> nth=1 >> [data-repeater-up]`);
  check((await page.inputValue(`${main} input[name="items[0].name"]`)) === "Travel", "up: the row moved and the names follow");
  check(await page.locator(`${main} [data-repeater-row] >> nth=0 >> [data-repeater-up]`).isDisabled(), "up: disabled on the first row");
  // a move in the DOM, as SortableJS does it
  await page.evaluate(() => { const l = document.querySelector("#invoice-main [data-repeater-rows]"); l.appendChild(l.firstElementChild); });
  await page.waitForTimeout(50);
  check((await page.inputValue(`${main} input[name="items[1].name"]`)) === "Travel", "a dragged row: the names follow");

  // limits
  await page.click(`${main} [data-repeater-row] >> nth=1 >> [data-repeater-remove]`);
  check(await page.locator(`${main} [data-repeater-remove]`).first().isDisabled(), "Min: the last row cannot be removed");
  for (let i = 0; i < 10; i++) { if (await page.locator(`${main} [data-repeater-add]`).isEnabled()) await page.click(`${main} [data-repeater-add]`); }
  check((await rowCount(page, main)) === 8, "Max: eight rows, no more");
  check(await page.locator(`${main} [data-repeater-add]`).isDisabled(), "Max: the add button is disabled");
  check(await page.locator(`${main} [data-repeater-full]`).isVisible(), "Max: the reason is shown");
  await page.click(`${main} [data-repeater-row] >> nth=7 >> [data-repeater-remove]`);
  check(await page.locator(`${main} [data-repeater-add]`).isEnabled(), "below Max the add button works again");

  // keyboard: Enter in a field must not remove a row
  const before = await rowCount(page, main);
  await page.focus(`${main} input[name="items[0].name"]`);
  await page.fill(`${main} input[name="items[0].name"]`, "Design");
  await page.keyboard.press("Enter");
  await page.waitForLoadState("load");
  check(/Saved/.test(await page.locator("#invoice-note-main").innerText()) || (await rowCount(page, main)) === before, "Enter submits the form and does not remove a row");
  check(errors.length === 0, `no browser errors ${errors}`);
  await ctx.close();
}
{
  const ctx = await context();
  const { page } = await open(ctx, "/repeater");
  const main = "#invoice-main";
  const handle = await page.locator(`${main} [data-repeater-handle]`).first().isVisible();
  console.log(`info drag handle visible: ${handle} (needs SortableJS from the CDN)`);
  await page.click(`${main} [data-repeater-add]`);
  await page.fill(`${main} input[name="items[2].name"]`, "");
  await page.click(`${main} button[type=submit]:not([data-repeater-remove]):not([data-repeater-add])`);
  await page.waitForLoadState("load");
  check((await rowCount(page, main)) === 2 && /Saved/.test(await page.locator("#invoice-note-main").innerText()), "the server drops the empty row and saves the others");
  await page.click(`${main} [data-repeater-row] >> nth=0 >> [data-repeater-remove]`);
  await page.fill(`${main} input[name="items[0].name"]`, "");
  await page.click(`${main} button[type=submit]:not([data-repeater-remove]):not([data-repeater-add])`);
  await page.waitForLoadState("load");
  check((await page.locator(`${main} .invalid-feedback`).count()) === 1, "validation runs on the server: the line without a description shows its error");
  await ctx.close();
}
{
  // htmx: post, swap, then add again in the swapped form
  const ctx = await context();
  const { page, errors } = await open(ctx, "/repeater");
  const h = "#invoice-htmx";
  await page.click(`${h} [data-repeater-add]`);
  await page.fill(`${h} input[name="items[1].name"]`, "Extra");
  await page.fill(`${h} input[name="items[1].qty"]`, "2");
  await page.fill(`${h} input[name="items[1].price"]`, "5");
  const resp = page.waitForResponse((r) => r.url().endsWith("/repeater/htmx"));
  await page.click(`${h} button[type=submit]:not([data-repeater-remove]):not([data-repeater-add])`);
  const r = await resp;
  check(r.request().postData().includes("items%5B1%5D.name=Extra"), "htmx posts the renumbered names");
  await page.waitForSelector("#invoice-note-htmx");
  check(/total 60.00/.test(await page.locator("#invoice-note-htmx").innerText()), `htmx: the server added up the lines (${await page.locator("#invoice-note-htmx").innerText()})`);
  await page.click(`${h} [data-repeater-add]`);
  check((await rowCount(page, h)) === 3, "htmx: add works in the swapped form");
  check((await focused(page)) === "items[2].name", "htmx: and focuses the new row");
  check(errors.length === 0, `no browser errors ${errors}`);
  await ctx.close();
}
{
  // without JavaScript the buttons submit and the server renders the rows again
  const ctx = await context({ javaScriptEnabled: false });
  const { page } = await open(ctx, "/repeater");
  const main = "#invoice-main";
  await Promise.all([page.waitForNavigation(), page.click(`${main} [data-repeater-add]`)]);
  check((await rowCount(page, main)) === 3, "no JS: add renders a third row");
  await page.fill(`${main} input[name="items[2].name"]`, "Kept");
  await Promise.all([page.waitForNavigation(), page.click(`${main} [data-repeater-row] >> nth=0 >> [data-repeater-remove]`)]);
  check((await rowCount(page, main)) === 2, "no JS: remove renders two rows");
  check((await page.inputValue(`${main} input[name="items[1].name"]`)) === "Kept", "no JS: the typed values survive");
  await page.focus(`${main} input[name="items[0].name"]`);
  await Promise.all([page.waitForNavigation(), page.keyboard.press("Enter")]);
  check((await rowCount(page, main)) === 2, "no JS: Enter saves (a post that is no button press), it does not remove a row");
  await ctx.close();
}
{
  const ctx = await context();
  const { page } = await open(ctx, "/repeater?lang=de");
  check(/hinzuf/.test(await page.locator("#invoice-main [data-repeater-add]").innerText()), "German texts");
  check(/Zeile 1 entfernen/.test((await page.locator("#invoice-main [data-repeater-remove]").first().getAttribute("aria-label")) || ""), "German remove label");
  await page.click("#invoice-main [data-repeater-add]");
  await page.waitForTimeout(100);
  check(/Zeile 3 hinzugef/.test(await page.locator("#invoice-main [data-repeater-status]").innerText()), "German live message");
  await ctx.close();
  const en = await context();
  const p1 = await open(en, "/repeater?lang=en");
  await p1.page.click("#invoice-main [data-repeater-add]");
  await shot(p1.page, "repeater-desktop.png");
  await en.close();
  const ph = await context({ viewport: { width: 390, height: 800 }, deviceScaleFactor: 2 });
  const p2 = await open(ph, "/repeater?lang=en");
  await p2.page.click("#invoice-main [data-repeater-add]");
  check(!(await sidewaysScroll(p2.page)), "repeater: no sideways scroll at 390 px");
  await shot(p2.page, "repeater-phone.png");
  await ph.close();
}

await browser.close();
if (problems.length) { console.log(`\n${problems.length} problem(s)`); process.exit(1); }
console.log("\nall good");
