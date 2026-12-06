// The command palette (package command) in a browser, against the demo's /command page: Ctrl+K opens it, the
// static entries are filtered at once, the Source is asked once, 150 ms after the last key, the keyboard moves
// aria-activedescendant, the count of results is announced, recent items come back, it works without htmx, in the
// dark theme and as a full-screen sheet at 360 px. Nothing is loaded from the network: the files of Tabler and htmx
// come from examples/reference/static. Usage: node command.mjs http://localhost:8080 [screenshot-dir]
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

async function context(opts = {}, { htmx = true } = {}) {
  const ctx = await browser.newContext({ viewport: { width: 1280, height: 800 }, ...opts });
  await ctx.route(/^https?:\/\/(?!127\.0\.0\.1|localhost)/, (route) => {
    const url = route.request().url();
    if (!htmx && /htmx/.test(url)) return route.fulfill({ status: 200, contentType: "text/javascript", body: "" });
    for (const [re, to] of FILES) {
      const m = url.match(re);
      if (!m) continue;
      const file = path.join(root, to(m));
      if (fs.existsSync(file)) return route.fulfill({ status: 200, contentType: TYPES[file.split(".").pop()] || "application/octet-stream", body: fs.readFileSync(file) });
    }
    // Everything else from outside (ECharts, fonts, the preview's photos) is not needed here.
    return route.fulfill({ status: 200, contentType: url.endsWith(".css") ? "text/css" : url.endsWith(".js") ? "text/javascript" : "image/svg+xml", body: "" });
  });
  return ctx;
}

async function open(ctx, query = "") {
  const page = await ctx.newPage();
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));
  page.on("console", (m) => { if (m.type() === "error" && !/Failed to load resource/.test(m.text())) errors.push(m.text()); });
  await page.goto(`${base}/command${query}`);
  await page.waitForLoadState("load");
  return { page, errors };
}

const state = (page) => page.evaluate(() => {
  const d = document.getElementById("command-palette");
  const input = d.querySelector("[role=combobox]");
  const visible = [...d.querySelectorAll("[role=option]")].filter((o) => !o.closest("[hidden]"));
  const act = input.getAttribute("aria-activedescendant");
  return {
    open: d.open, focused: document.activeElement === input, value: input.value, texts: visible.map((o) => o.querySelector(".kit-command-text").textContent),
    active: act ? document.getElementById(act)?.querySelector(".kit-command-text").textContent : null,
    selected: d.querySelectorAll("[role=option][aria-selected=true]").length,
    status: d.querySelector("[data-command-status]").textContent, emptyShown: !d.querySelector("[data-command-empty]").hidden,
  };
});

// 1. Desktop, light.
{
  const ctx = await context();
  const { page, errors } = await open(ctx);
  const requests = [];
  page.on("request", (r) => { if (r.url().includes("/command/search")) requests.push({ url: r.url(), at: Date.now() }); });
  check((await state(page)).open === false, "closed on load");
  await page.keyboard.press("Control+k");
  let s = await state(page);
  check(s.open && s.focused, "Ctrl+K opens the palette and focuses the field");
  check(s.texts.length === 7 && s.active === "Dashboard" && s.selected === 1, `all 7 static entries, the first one active (${s.texts.length}, ${s.active})`);
  await page.waitForTimeout(600);
  s = await state(page);
  check(s.status === "7 results", `the count is announced: "${s.status}"`);
  check(requests.length === 0, "an empty field asks nothing of the server");
  const roles = await page.evaluate(() => {
    const i = document.querySelector("#command-palette [role=combobox]");
    return [i.getAttribute("aria-controls"), document.getElementById(i.getAttribute("aria-controls"))?.getAttribute("role"), i.getAttribute("aria-expanded"), i.getAttribute("aria-autocomplete"), i.getAttribute("aria-activedescendant")];
  });
  check(roles[0] === "command-palette-list" && roles[1] === "listbox" && roles[2] === "true" && roles[3] === "list" && /^command-palette-o\d+$/.test(roles[4]), `combobox / listbox wiring ${JSON.stringify(roles)}`);

  // Keyboard: arrows wrap, Home and End.
  await page.keyboard.press("ArrowDown");
  check((await state(page)).active === "Sound demo", "ArrowDown moves on");
  await page.keyboard.press("End");
  check((await state(page)).active === "Show keyboard shortcuts", "End goes to the last");
  await page.keyboard.press("ArrowDown");
  check((await state(page)).active === "Dashboard", "ArrowDown wraps to the first");
  await page.keyboard.press("ArrowUp");
  check((await state(page)).active === "Show keyboard shortcuts", "ArrowUp wraps to the last");
  await page.keyboard.press("Home");
  check((await state(page)).active === "Dashboard" && (await state(page)).selected === 1, "Home goes to the first, one option selected");

  // Typing: static entries at once, the Source once after 150 ms.
  await page.keyboard.type("new", { delay: 40 });
  const typedAt = Date.now();
  s = await state(page);
  check(s.texts.length === 1 && s.texts[0] === "New chat", `the static entries are filtered at once: ${JSON.stringify(s.texts)}`);
  await page.waitForSelector("#command-palette-remote [role=option]");
  const waited = requests[0].at - typedAt;
  check(requests.length === 1 && requests[0].url.endsWith("/command/search?q=new"), `one request for the whole word: ${requests.map((r) => r.url.split("/command")[1]).join(", ")}`);
  check(requests[0].at - typedAt >= 90, `the request waited for the debounce (${requests[0].at - typedAt} ms after the last key and its 40 ms pause)`);
  await page.waitForTimeout(500);
  s = await state(page);
  check(s.texts.join() === "New chat,Ideas for the newsletter" && s.status === "2 results", `chats follow the static entry: ${JSON.stringify(s.texts)} / "${s.status}"`);
  await page.fill("#command-palette [role=combobox]", "zzzzqq");
  await page.waitForTimeout(700);
  s = await state(page);
  check(s.texts.length === 0 && s.emptyShown && s.status === "No results" && s.active === null, `no match: empty text and "No results" announced ("${s.status}")`);
  await page.keyboard.press("Escape");
  check((await state(page)).open === false, "Esc closes");

  // Pick a chat with Enter, then it is listed under Recent.
  await page.keyboard.press("Control+k");
  await page.keyboard.type("lisbon");
  await page.waitForSelector("#command-palette-remote [role=option]");
  await page.waitForTimeout(100);
  await page.keyboard.press("Enter");
  await page.waitForURL(/chat=trip-to-lisbon/);
  await page.waitForLoadState("load");
  await page.keyboard.press("Control+k");
  const recent = await page.evaluate(() => [...document.querySelectorAll("#command-palette [data-command-recent] [role=option] .kit-command-text")].map((e) => e.textContent));
  check(recent.join() === "Trip to Lisbon", `the chosen chat is under Recent: ${recent}`);
  await page.keyboard.press("Escape");

  // Trigger and the shortcut help.
  await page.click(".kit-command-trigger");
  check((await state(page)).open, "the Trigger opens the palette");
  await page.keyboard.press("Control+/");
  check(await page.evaluate(() => document.getElementById("command-shortcuts").open), "Ctrl+/ opens the shortcut help");
  const rows = await page.evaluate(() => [...document.querySelectorAll("#command-shortcuts .kit-command-shortcut")].map((r) => r.textContent.replace(/\s+/g, " ").trim()));
  check(rows.length === 3 && /Open the command palette/.test(rows[0]) && /New chat/.test(rows[2]), `the help lists the shortcuts: ${JSON.stringify(rows)}`);
  await page.keyboard.press("Escape");
  // An item's shortcut works on the page.
  await page.keyboard.press("Control+Shift+o");
  await page.waitForURL(/done=new-chat/);
  check(true, "Ctrl+Shift+O runs the item's shortcut");
  check(errors.length === 0, `no errors in the console ${errors}`);
  await ctx.close();
}

// 2. The action form (a POST), and a click on an option.
{
  const ctx = await context();
  const { page } = await open(ctx);
  await page.keyboard.press("Control+k");
  await page.keyboard.type("sign out");
  await page.keyboard.press("Enter");
  await page.waitForURL(/done=sign-out/);
  check(true, "an Action item sends its form (POST, then redirect)");
  await page.keyboard.press("Control+k");
  await page.click("#command-palette [role=option]:has-text('Settings')");
  await page.waitForURL(/\/settings/).catch(() => {});
  check(/\/settings/.test(page.url()), "a click on an option follows it");
  await ctx.close();
}

// 3. Without htmx the static entries work and nothing is asked.
{
  const ctx = await context({}, { htmx: false });
  const { page, errors } = await open(ctx);
  const requests = [];
  page.on("request", (r) => { if (r.url().includes("/command/search")) requests.push(r.url()); });
  await page.keyboard.press("Control+k");
  await page.keyboard.type("dash");
  await page.waitForTimeout(500);
  const s = await state(page);
  check(s.texts.join() === "Dashboard" && requests.length === 0, `without htmx the static entries are filtered and nothing is asked: ${s.texts}`);
  await page.keyboard.press("Enter");
  await page.waitForURL(/\/dashboard/).catch(() => {});
  check(/\/dashboard/.test(page.url()), "Enter follows the active entry without htmx");
  check(errors.length === 0, `no errors without htmx ${errors}`);
  await ctx.close();
}

// 4. Dark theme and German.
{
  const ctx = await context({ colorScheme: "dark" });
  const { page } = await open(ctx, "?theme=dark&lang=de");
  await page.keyboard.press("Control+k");
  await page.keyboard.type("new", { delay: 30 });
  await page.waitForSelector("#command-palette-remote [role=option]");
  await page.waitForTimeout(600);
  const look = await page.evaluate(() => {
    const p = document.querySelector("#command-palette .kit-command-panel");
    const c = getComputedStyle(p);
    const sel = document.querySelector("#command-palette [aria-selected=true]");
    return { theme: document.documentElement.getAttribute("data-bs-theme"), bg: c.backgroundColor, color: getComputedStyle(p.querySelector(".kit-command-text")).color,
      selBg: getComputedStyle(sel).backgroundColor, status: document.querySelector("#command-palette [data-command-status]").textContent,
      label: document.getElementById("command-palette").getAttribute("aria-label"), placeholder: document.querySelector("#command-palette input").placeholder };
  });
  // Chromium reports oklch() or rgb(): the lightness as 0..1.
  const lum = (c) => c.startsWith("oklch") ? Number(c.match(/oklch\(([\d.]+)/)[1]) : (([r, g, b]) => (0.2126 * r + 0.7152 * g + 0.0722 * b) / 255)(c.match(/\d+/g).map(Number));
  check(look.theme === "dark" && lum(look.bg) < 0.35 && lum(look.color) > 0.6, `dark: surface ${look.bg}, text ${look.color}`);
  check(look.label === "Befehlspalette" && /Treffer/.test(look.status), `German: "${look.label}", "${look.status}"`);
  if (shots) { fs.mkdirSync(shots, { recursive: true }); await page.screenshot({ path: path.join(shots, "command-dark-de.png") }); }
  await ctx.close();
}
{
  const ctx = await context();
  const { page } = await open(ctx);
  await page.keyboard.press("Control+k");
  await page.keyboard.type("new", { delay: 30 });
  await page.waitForSelector("#command-palette-remote [role=option]");
  await page.waitForTimeout(500);
  if (shots) await page.screenshot({ path: path.join(shots, "command-light.png") });
  await ctx.close();
}

// 5. A phone: a sheet over the whole screen, nothing scrolls sideways.
{
  const ctx = await context({ viewport: { width: 360, height: 740 }, hasTouch: true, isMobile: true });
  const { page } = await open(ctx);
  await page.evaluate(() => document.querySelector(".kit-command-trigger").click());
  await page.waitForTimeout(200);
  const box = await page.evaluate(() => {
    const d = document.getElementById("command-palette").getBoundingClientRect();
    const close = document.querySelector("#command-palette .kit-command-close");
    return { x: d.x, y: d.y, w: d.width, h: d.height, vw: innerWidth, vh: innerHeight, closeShown: getComputedStyle(close).display !== "none", scroll: document.documentElement.scrollWidth, foot: getComputedStyle(document.querySelector("#command-palette .kit-command-foot")).display };
  });
  check(Math.abs(box.x) < 1 && Math.abs(box.y) < 1 && Math.round(box.w) === box.vw && Math.round(box.h) === box.vh, `the sheet fills the screen: ${JSON.stringify(box)}`);
  check(box.closeShown && box.foot === "none" && box.scroll <= box.vw, "a close button, no keyboard hints, no sideways scroll");
  await page.keyboard.type("new", { delay: 30 });
  await page.waitForSelector("#command-palette-remote [role=option]");
  await page.waitForTimeout(300);
  if (shots) await page.screenshot({ path: path.join(shots, "command-360.png") });
  await page.click("#command-palette .kit-command-close");
  check(await page.evaluate(() => !document.getElementById("command-palette").open), "the close button closes the sheet");
  await ctx.close();
}

// 7. Platform detection (#201): Chromium reports userAgentData.platform as "macOS" / "Windows" (any case).
for (const [platform, mac] of [["macOS", true], ["Windows", false]]) {
  const ctx = await context();
  await ctx.addInitScript((p) => Object.defineProperty(navigator, "userAgentData", { configurable: true, get: () => ({ platform: p, mobile: false, brands: [] }) }), platform);
  const { page } = await open(ctx);
  const keys = (await page.evaluate(() => [...document.querySelectorAll(".kit-command-trigger kbd")].map((k) => k.textContent))).join(" ");
  check(mac ? keys.includes("⌘") : /Ctrl|Strg/.test(keys) && !keys.includes("⌘"), `${platform}: the trigger shows "${keys}"`);
  await page.keyboard.press(mac ? "Meta+k" : "Control+k");
  check((await state(page)).open, `${platform}: ${mac ? "Meta+K" : "Ctrl+K"} opens the palette`);
  await page.keyboard.press("Escape");
  await page.keyboard.press(mac ? "Control+k" : "Meta+k");
  check(!(await state(page)).open, `${platform}: ${mac ? "Ctrl+K" : "Meta+K"} does not open it`);
  await ctx.close();
}

await browser.close();
if (problems.length) {
  console.error(`\n${problems.length} problem(s)`);
  process.exit(1);
}
console.log("\ncommand palette: all checks passed");
