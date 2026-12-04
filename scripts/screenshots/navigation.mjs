// Partial navigation (shell.Boost) in the reference app, switched on in the sidebar's foot (cookie
// reference-navigation=teil) and, as the unchanged baseline, off. Every page through the sidebar, the dialogs and
// the error dialog (422), the rowedit list, the upload zone by drop and by picker after navigating there, the side
// panel across pages, Back and Forward across five pages, the theme toggle, a 404 link, a POST 500 with the input
// kept, and the offcanvas sidebar and a popover on a phone, all under the strict nonce policy: zero CSP violations
// and zero console errors. Also takes the screenshots of the switch (docs/screenshots/reference/navigation-*.png)
// when a directory is given. Usage: node navigation.mjs http://localhost:8080 [out-dir]
// scripts/reference.sh starts the demo and runs it.
import { chromium } from "playwright";
import { mkdirSync } from "node:fs";

const base = process.argv[2] || "http://localhost:8080";
const out = process.argv[3];
const R = base + "/reference";
const browser = await chromium.launch(process.env.CHROMIUM ? { executablePath: process.env.CHROMIUM } : {});
const problems = [];
const fail = (mode, m) => { problems.push(`[${mode}] ${m}`); if (process.env.DEBUG) console.log(`[${mode}] ${m}`); };

// What the browser logs for a status the test provokes itself is not an error of the app.
const expected = /status of (404|422|500)|Response Status Error Code 500/;

async function open(mode, viewport = { width: 1400, height: 900 }) {
  const context = await browser.newContext({ viewport });
  const page = await context.newPage();
  const s = { page, context, mode, documents: [], htmx: [], statuses: [], violations: [] };
  await page.exposeFunction("kitViolation", (d) => s.violations.push(d));
  await page.addInitScript(() => document.addEventListener("securitypolicyviolation", (e) => window.kitViolation(`${e.violatedDirective} ${e.sample || e.blockedURI || ""}`.trim())));
  page.on("console", (m) => { if (m.type() === "error" && !expected.test(m.text())) fail(mode, `console: ${m.text()}`); });
  page.on("pageerror", (e) => fail(mode, `pageerror: ${e.message}`));
  page.on("request", (r) => {
    const path = new URL(r.url()).pathname;
    if (r.resourceType() === "document") s.documents.push(path);
    if (r.headers()["hx-request"]) s.htmx.push({ path, target: r.headers()["hx-target"] || "", method: r.method() });
  });
  page.on("response", (r) => { if (r.request().resourceType() === "document" || r.request().headers()["hx-request"]) s.statuses.push({ path: new URL(r.url()).pathname, status: r.status() }); });
  await page.goto(`${R}?navigation=${mode}`);
  await settle(page);
  await page.evaluate(() => { window.__marker = 1; });
  return s;
}
const settle = async (page, ms = 300) => { await page.waitForLoadState("networkidle"); await page.waitForTimeout(ms); };
const is = (s, got, want, what) => { if (JSON.stringify(got) !== JSON.stringify(want)) fail(s.mode, `${what}: ${JSON.stringify(got)} != ${JSON.stringify(want)}`); };
const ok = (s, cond, what) => { if (!cond) fail(s.mode, what); };
const heading = (s) => s.page.evaluate(() => document.querySelector(".page-title")?.textContent.trim());
const where = (s) => s.page.evaluate(() => location.pathname + location.search);
const marker = (s) => s.page.evaluate(() => window.__marker === 1);
const noViolations = (s, what) => { ok(s, s.violations.length === 0, `CSP violations ${what}: ${s.violations.join(" | ")}`); s.violations.length = 0; };

// Opens a page by its sidebar entry and checks what a navigation of this kind has to show; full: the frame around the
// region changed (a new theme brings its fonts into the head), so the page loads whole this once.
async function via(s, href, want, full = false) {
  const partial = s.mode === "teil" && !full;
  const docs = s.documents.length;
  await s.page.click(`.kit-sidebar-content a[href="${href}"]`);
  await s.page.waitForFunction((h) => location.pathname === h, href);
  await settle(s.page);
  is(s, await where(s), href, `URL after ${href}`);
  if (want) is(s, await heading(s), want, `heading of ${href}`);
  ok(s, (await s.page.title()).endsWith("Musterdienst"), `title of ${href}: ${await s.page.title()}`);
  if (partial) {
    is(s, s.documents.length, docs, `${href}: no document request`);
    ok(s, await marker(s), `${href}: the document was replaced`);
    is(s, await s.page.evaluate(() => document.activeElement && document.activeElement.id), "kit-content", `${href}: focus`);
    ok(s, (await s.page.evaluate(() => document.getElementById("kit-announcer").textContent)).includes(await heading(s)) || (await s.page.evaluate(() => document.getElementById("kit-announcer").textContent)).length > 0, `${href}: nothing announced`);
  } else {
    is(s, s.documents.length, docs + 1, `${href}: one document request`);
    ok(s, !(await marker(s)), `${href}: the old document stayed`);
  }
  ok(s, (await s.page.locator("#kit-sidepanel").count()) === (href === "/reference/extern" ? 0 : 1), `${href}: not exactly one side panel`);
  ok(s, (await s.page.locator(".modal-backdrop, .offcanvas-backdrop").count()) === 0, `${href}: a backdrop is left`);
  await s.page.evaluate(() => { window.__marker = 1; });
}

async function scenario(mode) {
  const partial = mode === "teil";
  const s = await open(mode);
  const { page } = s;

  if (process.env.DEBUG) console.log(`${mode}: the switch itself and what the mode turns on`);
  is(s, await page.locator("[data-ref-navigation]").inputValue(), mode, "the switch shows the mode");
  is(s, await page.evaluate(() => document.getElementById("kit-page").getAttribute("hx-boost")), partial ? "true" : null, "hx-boost on the region");
  is(s, await page.evaluate(() => !!document.getElementById("kit-page").querySelector("#kit-sidepanel")), partial, "the side panel sits in the region only with partial navigation");
  is(s, await page.evaluate(() => typeof window.htmx !== "undefined" && !!document.getElementById("htmx-dialog")), partial, "htmx and its client on the overview");
  noViolations(s, "on the first page");

  if (process.env.DEBUG) console.log(`${mode}: every page through the sidebar`);
  const pages = [
    ["/reference/start", "Start"], ["/reference/kunden", "Kunden"], ["/reference/angebote", "Angebote"], ["/reference/anfragen", "Anfragen"],
    ["/reference", "Referenz der Gestaltung"], ["/reference/rahmen", "Rahmen"], ["/reference/zustaende", "Zustände"], ["/reference/marke", "Marke und Form"],
    ["/reference/assistent", "KI-Assistent"], ["/reference/konzept", "Konzept Gestaltung"],
  ];
  for (const [href, h] of pages) await via(s, href, h);
  // the area for externals has a sidebar of its own
  await via(s, "/reference/extern", "Kundenbereich");
  await page.click(".kit-sidebar-content a[href='/reference/start']").catch(() => {});
  await page.goto(R + "/start");
  await settle(page);
  await page.evaluate(() => { window.__marker = 1; });
  noViolations(s, "through the sidebar");

  if (process.env.DEBUG) console.log(`${mode}: the dialogs of the customer page: open, close, the error dialog (422)`);
  await via(s, "/reference/kunden", "Kunden");
  await page.click("#kunden tbody a[href='/reference/kunden/K-1001']");
  await page.waitForURL("**/kunden/K-1001");
  await settle(page);
  await page.click('[data-bs-target="#dialog-stammdaten"]');
  await page.waitForSelector("#dialog-stammdaten.show");
  await page.waitForTimeout(400);
  ok(s, await page.evaluate(() => document.activeElement && document.activeElement.closest("#dialog-stammdaten") && document.activeElement.tagName === "INPUT"), "no field focused in the opened dialog");
  await page.click("#dialog-stammdaten .kit-dialog-footer [data-bs-dismiss]");
  await page.waitForSelector("#dialog-stammdaten:not(.show)");
  await page.waitForSelector(".modal-backdrop", { state: "detached" });
  await page.click('[data-bs-target="#dialog-stammdaten"]');
  await page.waitForSelector("#dialog-stammdaten.show");
  await page.waitForTimeout(400);
  await page.fill("#dialog-stammdaten input[name=name]", "");
  const at = await where(s);
  await page.click("#dialog-stammdaten .kit-dialog-footer .btn-primary");
  await page.waitForSelector("#dialog-stammdaten.show .kit-dialog-error", { timeout: 5000 }).catch(() => fail(mode, "the failed save did not leave the dialog open with its message"));
  await settle(page);
  // without partial navigation the form is a plain POST, whose answer stands at the URL of the POST
  is(s, await where(s), partial ? at : at + "/stammdaten", "the URL after a 422 in the dialog");
  ok(s, (await page.locator("#dialog-stammdaten.show").count()) === 1, "the dialog is not open after the 422");
  ok(s, await marker(s) === partial, "the document after the 422 in the dialog");
  await page.click("#dialog-stammdaten .kit-dialog-footer [data-bs-dismiss]");
  await page.waitForSelector("#dialog-stammdaten:not(.show)");
  await settle(page);

  // A dialog open while the page changes is cleaned up: no backdrop, no modal-open, focus in the content.
  await page.click('[data-bs-target="#dialog-vermerk"]');
  await page.waitForSelector("#dialog-vermerk.show");
  await page.waitForTimeout(400);
  const docs = s.documents.length;
  await page.evaluate(() => document.querySelector(".kit-sidebar-content a[href='/reference/angebote']").click());
  await page.waitForFunction(() => location.pathname === "/reference/angebote");
  await settle(page);
  is(s, await page.evaluate(() => [document.querySelectorAll(".modal-backdrop").length, document.body.classList.contains("modal-open"), document.querySelectorAll(".modal.show").length]), [0, false, 0], "dialog cleanup on navigation");
  ok(s, s.documents.length === docs + (partial ? 0 : 1), "document requests while a dialog was open");
  noViolations(s, "in the dialogs");

  if (process.env.DEBUG) console.log(`${mode}: rowedit: change and confirm, on a page reached by navigation`);
  await page.click("#kit-page a[href='/reference/angebote/A-2026-001']");
  await page.waitForURL("**/angebote/A-2026-001");
  await settle(page);
  let confirms = 0;
  const onDialog = (d) => { confirms++; d.dismiss(); };
  page.on("dialog", onDialog);
  await page.click('[data-bs-target="#dialog-positionen"]');
  await page.waitForSelector("#dialog-positionen.show");
  await page.waitForTimeout(400);
  const row = page.locator("#dialog-positionen form.kit-rowedit-row").first();
  await row.locator("input:not([type=hidden])").first().fill("x");
  ok(s, await row.evaluate((e) => e.classList.contains("kit-rowedit-changed")), "the changed row is not marked");
  const del = page.locator("#dialog-positionen form.kit-rowedit-row .kit-rowedit-delete, #dialog-positionen [data-kit-confirm]").first();
  await del.click();
  await page.waitForTimeout(400);
  is(s, confirms, 1, "the delete asked for confirmation once");
  page.off("dialog", onDialog);
  await page.keyboard.press("Escape");
  await page.waitForSelector("#dialog-positionen:not(.show)");
  noViolations(s, "in the rowedit list");

  if (process.env.DEBUG) console.log(`${mode}: upload by drop and by picker after navigating to the customer page`);
  await via(s, "/reference/kunden", "Kunden");
  await page.click("#kunden tbody a[href='/reference/kunden/K-1001']");
  await page.waitForURL("**/kunden/K-1001");
  await settle(page);
  const drop = await page.evaluate(() => {
    const zone = document.querySelector("[data-kit-drop]");
    const dt = new DataTransfer();
    dt.items.add(new File(["x"], "drop.txt", { type: "text/plain" }));
    zone.dispatchEvent(new DragEvent("drop", { dataTransfer: dt, bubbles: true, cancelable: true }));
    return zone.hasAttribute("data-kit-ready");
  });
  ok(s, drop, "the drop zone is not set up");
  await page.waitForSelector(".modal.show", { timeout: 3000 }).catch(() => fail(mode, "a drop did not open the upload dialog"));
  await page.waitForTimeout(500);
  ok(s, (await page.locator(".modal.show").innerText()).includes("drop.txt"), "the dropped file is not shown in the dialog");
  await page.keyboard.press("Escape");
  await page.waitForFunction(() => !document.querySelector(".modal.show"));
  await settle(page);
  // the picker sits in the dialog: open it, choose a file, its name shows
  await page.click('[data-bs-target="#dialog-unterlage"]');
  await page.waitForSelector("#dialog-unterlage.show");
  await page.waitForTimeout(400);
  await page.setInputFiles("#unterlage-datei", { name: "picked.pdf", mimeType: "application/pdf", buffer: Buffer.from("%PDF-1.4") });
  await page.waitForTimeout(300);
  is(s, await page.locator("#dialog-unterlage [data-kit-upload-name]").first().textContent(), "picked.pdf", "the picked file's name");
  await page.keyboard.press("Escape");
  await page.waitForFunction(() => !document.querySelector(".modal.show"));
  noViolations(s, "in the upload zone");

  if (process.env.DEBUG) console.log(`${mode}: the side panel stays open across pages`);
  await page.locator('[data-kit-sidepanel-tab="assistent"]:visible').first().click();
  await page.waitForTimeout(400);
  ok(s, await page.evaluate(() => window.kitSidepanel.isOpen()), "the panel did not open");
  for (const [href, h] of [["/reference/start", "Start"], ["/reference/angebote", "Angebote"], ["/reference/marke", "Marke und Form"]]) {
    await via(s, href, h);
    ok(s, await page.evaluate(() => window.kitSidepanel.isOpen() && document.body.classList.contains("kit-sidepanel-open")), `the panel is closed on ${href}`);
    is(s, await page.evaluate(() => document.getElementById("kit-sidepanel").dataset.active), "assistent", `the panel's tab on ${href}`);
  }
  await page.click("#kit-sidepanel-close");
  await page.waitForTimeout(500);
  await via(s, "/reference/kunden", "Kunden");
  ok(s, !(await page.evaluate(() => window.kitSidepanel.isOpen())), "the panel opened by itself after it was closed");
  noViolations(s, "with the side panel");

  if (process.env.DEBUG) console.log(`${mode}: Back and Forward across five pages`);
  const five = [["/reference/start", "Start"], ["/reference/kunden", "Kunden"], ["/reference/angebote", "Angebote"], ["/reference/anfragen", "Anfragen"], ["/reference/zustaende", "Zustände"]];
  for (const [href, h] of five) await via(s, href, h);
  for (let i = five.length - 2; i >= 0; i--) {
    await page.goBack();
    await settle(page, 400);
    is(s, [await where(s), await heading(s)], [five[i][0], five[i][1]], `Back to ${five[i][0]}`);
  }
  for (let i = 1; i < five.length; i++) {
    await page.goForward();
    await settle(page, 400);
    is(s, [await where(s), await heading(s)], [five[i][0], five[i][1]], `Forward to ${five[i][0]}`);
  }
  await page.evaluate(() => { window.__marker = 1; });
  ok(s, !(await page.evaluate(() => Object.keys(sessionStorage).some((k) => k.startsWith("htmx-history-cache") && sessionStorage.getItem(k) !== "[]"))), "htmx kept a history cache in sessionStorage");
  ok(s, (await page.locator("#kit-sidepanel").count()) === 1, "not exactly one side panel after Back and Forward");
  noViolations(s, "with Back and Forward");

  if (process.env.DEBUG) console.log(`${mode}: the theme toggle: works after navigating, survives the next page`);
  await via(s, "/reference/start", "Start");
  const themes = await page.locator("[data-ref-theme] option").evaluateAll((o) => o.map((e) => e.value));
  const other = themes.find((t) => t !== "graphite") || themes[0];
  const attrs = () => page.evaluate(() => JSON.stringify([...document.documentElement.attributes].map((a) => [a.name, a.value]).sort()));
  const before = await attrs();
  await page.selectOption("[data-ref-theme]", other);
  await page.waitForTimeout(300);
  ok(s, (await attrs()) !== before, "the theme toggle did not change <html>");
  const themed = await attrs();
  await via(s, "/reference/kunden", "Kunden", true);
  is(s, await page.locator("[data-ref-theme]").inputValue(), other, "the theme picker after navigating");
  await via(s, "/reference/angebote", "Angebote");
  is(s, await attrs(), themed, "the theme after navigating");
  await page.selectOption("[data-ref-theme]", "graphite");
  await page.waitForTimeout(300);
  await via(s, "/reference/start", "Start", true);
  noViolations(s, "with the theme");

  if (process.env.DEBUG) console.log(`${mode}: a 404 link: the error page with its status`);
  await page.evaluate(() => {
    const a = document.createElement("a");
    a.id = "to-404";
    a.href = "/reference/gibt-es-nicht";
    a.textContent = "gibt es nicht";
    document.querySelector(".page-body .container-xl").prepend(a);
    if (window.htmx) htmx.process(a);
  });
  await page.click("#to-404");
  await page.waitForFunction(() => document.querySelector(".page-title")?.textContent.includes("Seite nicht gefunden"));
  await settle(page);
  ok(s, s.statuses.some((r) => r.path === "/reference/gibt-es-nicht" && r.status === 404), "the 404 link was not answered with 404");
  is(s, await where(s), "/reference/gibt-es-nicht", "the URL of the 404 page");
  await page.evaluate(() => { window.__marker = 1; }); // an error page loads whole, by design
  await via(s, "/reference/start", "Start");

  if (process.env.DEBUG) console.log(`${mode}: a POST that fails with 500: a toast and the input stays`);
  if (partial) {
    await via(s, "/reference/kunden", "Kunden");
    await page.click("#kunden tbody a[href='/reference/kunden/K-1001']");
    await page.waitForURL("**/kunden/K-1001");
    await settle(page);
    await page.route("**/stammdaten", (route) => route.fulfill({ status: 500, contentType: "text/plain", body: "boom" }));
    await page.click('[data-bs-target="#dialog-stammdaten"]');
    await page.waitForSelector("#dialog-stammdaten.show");
    await page.waitForTimeout(400);
    await page.fill("#dialog-stammdaten input[name=name]", "Eingabe bleibt");
    const at500 = await where(s);
    await page.click("#dialog-stammdaten .kit-dialog-footer .btn-primary");
    await page.waitForSelector("#htmx-toasts .toast", { timeout: 5000 }).catch(() => fail(mode, "no toast after a POST 500"));
    is(s, await where(s), at500, "the URL after a POST 500");
    is(s, await page.inputValue("#dialog-stammdaten input[name=name]"), "Eingabe bleibt", "the input after a POST 500");
    ok(s, await marker(s), "the document after a POST 500");
    await page.unroute("**/stammdaten");
    await page.click("#dialog-stammdaten .kit-dialog-footer [data-bs-dismiss]");
    await page.waitForSelector("#dialog-stammdaten:not(.show)");
    noViolations(s, "after the POST 500");
  }
  await s.context.close();
}

// The sidebar is an offcanvas on a phone, and a popover floats in <body>: neither may outlive the page it belonged to.
async function phone(mode) {
  const s = await open(mode, { width: 390, height: 800 });
  const { page } = s;
  await page.click('[data-bs-target="#sidebar"]');
  await page.waitForSelector("#sidebar.show");
  await page.waitForTimeout(500);
  ok(s, (await page.locator(".offcanvas-backdrop").count()) === 1, "no offcanvas backdrop while the menu is open");
  await page.click(".kit-sidebar-content a[href='/reference/kunden']");
  await page.waitForFunction(() => location.pathname === "/reference/kunden");
  await settle(page, 600);
  is(s, await page.evaluate(() => [document.querySelectorAll(".offcanvas-backdrop").length, document.querySelectorAll(".offcanvas.show").length, document.body.style.overflow, document.body.style.paddingRight, document.body.hasAttribute("data-bs-overflow")]), [0, 0, "", "", false], "the offcanvas after navigating");
  // reopen it: the menu on the new page works
  await page.click('[data-bs-target="#sidebar"]');
  await page.waitForSelector("#sidebar.show");
  await page.waitForTimeout(500);
  await page.keyboard.press("Escape");
  await page.waitForSelector("#sidebar:not(.show)", { state: "attached" });
  await page.waitForTimeout(400);
  is(s, await page.evaluate(() => document.querySelectorAll(".offcanvas-backdrop").length), 0, "the offcanvas backdrop after Escape");

  await page.evaluate(() => {
    const b = document.createElement("button");
    b.id = "pop";
    b.type = "button";
    b.className = "btn";
    b.textContent = "Hinweis";
    b.setAttribute("data-bs-toggle", "popover");
    b.setAttribute("data-bs-content", "Ein Popover");
    document.querySelector(".page-body .container-xl").prepend(b);
    new window.tabler.Popover(b);
  });
  await page.click("#pop");
  await page.waitForSelector(".popover.show");
  await page.evaluate(() => document.querySelector("#kit-page a[href='/reference/start'], .kit-sidebar-content a[href='/reference/start']").click());
  await page.waitForFunction(() => location.pathname === "/reference/start");
  await settle(page, 600);
  is(s, await page.evaluate(() => document.querySelectorAll(".popover").length), 0, "a popover is left behind after navigating");
  if (out && mode === "teil") {
    await page.goto(R + "/start");
    await settle(page);
    await page.click('[data-bs-target="#sidebar"]');
    await page.waitForSelector("#sidebar.show");
    await page.waitForTimeout(500);
    await page.evaluate(() => document.querySelector(".kit-sidebar-footer")?.scrollIntoView());
    await page.screenshot({ path: `${out}/navigation-switch-phone.png` });
  }
  noViolations(s, "on the phone");
  await s.context.close();
}

// The switch itself: off by default, one choice turns the mode on and off for every page.
{
  const context = await browser.newContext({ viewport: { width: 1400, height: 900 } });
  const page = await context.newPage();
  const s = { page, mode: "switch", violations: [] };
  page.on("console", (m) => { if (m.type() === "error" && !expected.test(m.text())) fail("switch", `console: ${m.text()}`); });
  page.on("pageerror", (e) => fail("switch", `pageerror: ${e.message}`));
  await page.goto(R);
  await settle(page);
  is(s, await page.locator("[data-ref-navigation]").inputValue(), "ganz", "off by default");
  is(s, await page.evaluate(() => document.getElementById("kit-page").hasAttribute("hx-boost")), false, "no hx-boost by default");
  await page.selectOption("[data-ref-navigation]", "teil");
  await page.waitForFunction(() => document.getElementById("kit-page").hasAttribute("hx-boost"));
  await settle(page);
  is(s, await page.locator("[data-ref-navigation]").inputValue(), "teil", "the switch after turning it on");
  await page.goto(R + "/kunden");
  is(s, await page.evaluate(() => document.getElementById("kit-page").hasAttribute("hx-boost")), true, "the choice is remembered");
  if (out) {
    mkdirSync(out, { recursive: true });
    await page.goto(R + "/start");
    await settle(page);
    await page.locator(".kit-sidebar-footer").screenshot({ path: `${out}/navigation-switch-desktop.png` });
  }
  await page.selectOption("[data-ref-navigation]", "ganz");
  await page.waitForFunction(() => !document.getElementById("kit-page").hasAttribute("hx-boost"));
  await page.goto(R + "/?navigation=bogus");
  is(s, await page.evaluate(() => document.getElementById("kit-page").hasAttribute("hx-boost")), false, "an unknown value changes nothing");
  await context.close();
}

for (const mode of ["teil", "ganz"]) {
  if (process.env.DEBUG) console.log(`scenario ${mode} ${new Date().toISOString()}`);
  await scenario(mode);
  if (process.env.DEBUG) console.log(`phone ${mode} ${new Date().toISOString()}`);
  await phone(mode);
}

await browser.close();
if (problems.length) { console.error(problems.join("\n")); process.exit(1); }
console.log("navigation: ok");
