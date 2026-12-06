// The "⋯" menu of a sidebar item (sidebar.ItemProps.Actions, #199) in a browser, against the demo's /enterprise/tickets
// page: an open menu lies above the following items (document.elementFromPoint at the centre of every entry), also in
// the dark theme, at the end of a scrolled list that would clip it, and in the offcanvas sheet at 360 px.
// Usage: node sidebar-actions.mjs http://localhost:8080 [screenshot-dir]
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

const FILES = [
  [/@tabler\/core@[^/]+\/dist\/css\/([^/]+)$/, (m) => `core/css/${m[1]}`],
  [/@tabler\/core@[^/]+\/dist\/js\/([^/]+)$/, (m) => `core/js/${m[1]}`],
  [/@tabler\/icons-webfont@[^/]+\/dist\/fonts\/([^/]+)$/, (m) => `icons/fonts/${m[1]}`],
  [/@tabler\/icons-webfont@[^/]+\/dist\/tabler-icons\.min\.css$/, () => "icons/tabler-icons.min.css"],
  [/htmx\.org@[^/]+\/dist\/htmx\.min\.js$/, () => "npm/htmx.org@2.0.11/dist/htmx.min.js"],
];
const TYPES = { css: "text/css", js: "text/javascript", woff2: "font/woff2" };

async function open(opts, query = "") {
  const ctx = await browser.newContext(opts);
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
  const page = await ctx.newPage();
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));
  await page.goto(`${base}/enterprise/tickets${query}`);
  await page.waitForLoadState("load");
  return { page, errors };
}

const BUTTON = ".kit-sidebar-item .kit-sidebar-actions-button";

// Opens the menu of the n-th item with actions and checks the topmost element at the centre of every entry.
async function menuOnTop(page, n, what) {
  const btn = page.locator(BUTTON).nth(n);
  await btn.scrollIntoViewIfNeeded();
  await btn.click();
  await page.locator(".kit-sidebar-item .dropdown-menu.show").waitFor();
  await page.waitForTimeout(200);
  const r = await page.evaluate(() => {
    const menu = document.querySelector(".kit-sidebar-item .dropdown-menu.show");
    const entries = [...menu.querySelectorAll(".dropdown-item")];
    const box = menu.getBoundingClientRect();
    return {
      n: entries.length,
      inView: box.top >= 0 && box.bottom <= innerHeight,
      bad: entries.map((e) => { const b = e.getBoundingClientRect(), t = document.elementFromPoint(b.left + b.width / 2, b.top + b.height / 2); return menu.contains(t) ? null : (t ? t.className || t.tagName : "nothing"); }).filter((x) => x),
    };
  });
  check(r.n > 0 && r.bad.length === 0, `${what}: the menu (${r.n} entries) is on top of the following items${r.bad.length ? " (covered by " + r.bad.join(", ") + ")" : ""}`);
  check(r.inView, `${what}: the menu lies inside the window`);
}

async function shot(page, name) {
  if (shots) { fs.mkdirSync(shots, { recursive: true }); await page.screenshot({ path: path.join(shots, name) }); }
}

// 1. Desktop, light and dark; the first item with a menu (Favorites).
for (const scheme of ["light", "dark"]) {
  const { page, errors } = await open({ viewport: { width: 1280, height: 800 }, colorScheme: scheme });
  if (scheme === "dark") await page.evaluate(() => document.documentElement.setAttribute("data-bs-theme", "dark"));
  await menuOnTop(page, 0, `desktop ${scheme}`);
  await shot(page, `sidebar-actions-desktop${scheme === "dark" ? "-dark" : ""}.png`);
  await page.keyboard.press("Escape");
  await page.waitForTimeout(150);
  check(await page.locator(".kit-sidebar-item.kit-sidebar-item-open").count() === 0 && await page.locator(".kit-sidebar-item .dropdown-menu.show").count() === 0, `desktop ${scheme}: Esc closes the menu and the lifted item is let go`);
  check(errors.length === 0, `desktop ${scheme}: no script errors ${errors.join("; ")}`);
}

// 2. Desktop, a short window: the list scrolls and the last item with a menu sits at the end of the visible list;
// the menu reaches beyond the scrolling element and must not be clipped by it.
{
  const { page } = await open({ viewport: { width: 1280, height: 520 } });
  await page.evaluate(() => {
    const s = document.querySelector(".kit-sidebar-scroll");
    const b = [...document.querySelectorAll(".kit-sidebar-item .kit-sidebar-actions-button")].pop().closest(".kit-sidebar-item");
    s.scrollTop += b.getBoundingClientRect().bottom - s.getBoundingClientRect().bottom;
  });
  const scrolls = await page.evaluate(() => { const s = document.querySelector(".kit-sidebar-scroll"); return s.scrollHeight > s.clientHeight; });
  check(scrolls, "short window: the list scrolls");
  await page.locator(BUTTON).last().click();
  await page.locator(".kit-sidebar-item .dropdown-menu.show").waitFor();
  await page.waitForTimeout(200);
  const r = await page.evaluate(() => {
    const menu = document.querySelector(".kit-sidebar-item .dropdown-menu.show");
    return [...menu.querySelectorAll(".dropdown-item")].map((e) => { const b = e.getBoundingClientRect(), t = document.elementFromPoint(b.left + b.width / 2, b.top + b.height / 2); return menu.contains(t); });
  });
  check(r.length > 0 && r.every(Boolean), "short window, end of the scrolled list: every entry is reachable (not clipped, not covered)");
  await shot(page, "sidebar-actions-scrolled.png");
}

// 3. Phone: the offcanvas sheet.
{
  const { page, errors } = await open({ viewport: { width: 360, height: 740 }, hasTouch: true, isMobile: true });
  await page.locator("[data-bs-toggle=offcanvas]").first().click();
  await page.locator(".kit-sidebar.show").waitFor();
  await page.waitForTimeout(500);
  await menuOnTop(page, 0, "phone");
  await shot(page, "sidebar-actions-phone.png");
  check(errors.length === 0, `phone: no script errors ${errors.join("; ")}`);
}

await browser.close();
if (problems.length) { console.error(`\n${problems.length} problem(s)`); process.exit(1); }
