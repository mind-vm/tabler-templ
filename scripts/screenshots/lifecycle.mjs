// The script lifecycle under the reference app's strict nonce policy: the page's own content (dialogs, a rowedit
// list, an upload zone, the side panel, the sidebar, and the scripts that belong to them) is swapped by htmx twice,
// as partial navigation does. Each block must still work exactly once: no listener on document or window is
// added again, the confirm asks once, a drop is handled once, the panel and sidebar toggle once, the dialog is
// set up once, and there is no CSP violation. Usage: node lifecycle.mjs http://localhost:8080
// scripts/reference.sh starts the demo and runs it.
import { chromium } from "playwright";

const base = process.argv[2] || "http://localhost:8080";
const browser = await chromium.launch(process.env.CHROMIUM ? { executablePath: process.env.CHROMIUM } : {});
const problems = [];
const fail = (m) => problems.push(m);

// Everything on the page but its src scripts (the libraries stay), the way a partial navigation renders it again.
const SELECT = ".page, #kit-sidepanel, style:not(.page style):not(#kit-sidepanel style), script:not([src]):not(.page script)";
const swapAgain = (page) => page.evaluate(async (SELECT) => {
  const done = new Promise((r) => document.body.addEventListener("htmx:afterSettle", () => r(), { once: true }));
  htmx.ajax("GET", location.pathname + location.search, { target: "body", swap: "innerHTML", select: SELECT });
  await done;
}, SELECT);

// Listeners added to document and window, recorded by their code and type (a test hook set before the page loads).
const hook = () => {
  window.__kitListeners = [];
  for (const t of [document, window]) {
    const add = t.addEventListener.bind(t);
    t.addEventListener = (type, fn, ...rest) => {
      window.__kitListeners.push({ on: t === document ? "document" : "window", type, src: String(fn).replace(/\s+/g, " ").slice(0, 400) });
      return add(type, fn, ...rest);
    };
  }
};
// The listeners of the converted blocks: what they bind is in their code.
const ours = /kit-sidepanel|data-kit-confirm|data-kit-drop|kit-sidebar|data-kit-dialog|data-kit-typed|data-kit-values|input\[type=file\]|kit-rowedit|kitDialog/;

async function open(path) {
  const context = await browser.newContext({ viewport: { width: 1400, height: 950 } });
  const page = await context.newPage();
  const violations = [];
  await page.exposeFunction("kitViolation", (d) => violations.push(d));
  await page.addInitScript(() => document.addEventListener("securitypolicyviolation", (e) => window.kitViolation(`${e.violatedDirective} ${e.sample || e.blockedURI || ""}`.trim())));
  await page.addInitScript(hook);
  page.on("console", (m) => { if (m.type() === "error" && !/Content Security Policy|Content-Security-Policy|status of 422/.test(m.text())) fail(`${path} console: ${m.text()}`); });
  page.on("pageerror", (e) => fail(`${path} pageerror: ${e.message}`));
  await page.goto(base + path);
  await page.waitForLoadState("networkidle");
  return { page, violations };
}

const mine = (l) => l.filter((x) => ours.test(x.src));
// every: all listeners count (the pages of the other scripts below), else only those of the blocks above.
const swapTwice = async (page, violations, path, every = false) => {
  const before = await page.evaluate(() => window.__kitListeners.slice());
  await swapAgain(page);
  await swapAgain(page);
  await page.waitForTimeout(300);
  const after = await page.evaluate(() => window.__kitListeners.slice());
  const keep = every ? (l) => l : mine;
  const added = keep(after.slice(before.length));
  if (added.length) fail(`${path}: listeners added again by the swaps: ${added.map((x) => `${x.on}.${x.type}`).join(", ")}`);
  if (keep(before).length === 0) fail(`${path}: the test hook saw none of the blocks' listeners (the hook is broken)`);
  if (violations.length) fail(`${path}: CSP violations: ${violations.join(" | ")}`);
};

// --- customer page: detail dialogs, upload zone, side panel, sidebar -------------------------------------------------
{
  const path = "/reference/kunden/K-1001";
  const { page, violations } = await open(path);
  await swapTwice(page, violations, path);

  // Dialog: set up once (one footer, one hidden dialog field per form), opens and closes, the first field gets focus.
  const info = await page.evaluate(() => {
    const d = document.querySelector("#dialog-stammdaten");
    return { footers: d.querySelectorAll(".kit-dialog-footer").length, hidden: d.querySelectorAll('input[name="_dialog"]').length, ready: d.hasAttribute("data-kit-ready") };
  });
  if (info.footers !== 1) fail(`${path}: dialog footers ${info.footers}, want 1`);
  if (info.hidden !== 1) fail(`${path}: hidden _dialog fields ${info.hidden}, want 1`);
  if (!info.ready) fail(`${path}: the dialog has no data-kit-ready`);
  await page.click('[data-bs-target="#dialog-stammdaten"]');
  await page.waitForSelector("#dialog-stammdaten.show");
  await page.waitForTimeout(400);
  if (!(await page.evaluate(() => document.activeElement && document.activeElement.closest("#dialog-stammdaten") && document.activeElement.tagName === "INPUT"))) fail(`${path}: no field focused in the opened dialog`);
  await page.click("#dialog-stammdaten .kit-dialog-footer [data-bs-dismiss]");
  await page.waitForSelector("#dialog-stammdaten:not(.show)");

  // A failed save swapped in (422, htmx.Setup swaps it): the state is JSON data and reopens the dialog with the message.
  await page.evaluate((SELECT) => htmx.ajax("POST", "/reference/kunden/K-1001/stammdaten", { target: "body", swap: "innerHTML", select: SELECT, values: { name: "", street: "Hafenstraße 12", zip: "12345", city: "Musterstadt" } }), SELECT);
  await page.waitForSelector("#dialog-stammdaten.show .kit-dialog-error", { timeout: 5000 }).catch(() => fail(`${path}: the failed save did not reopen the dialog with its message`));
  if (await page.locator("#dialog-stammdaten.show form.kit-dialog-invalid").count() !== 1) fail(`${path}: the failed form is not marked once`);
  if (await page.locator("script[data-kit-dialog-state]").count() !== 1) fail(`${path}: want one JSON state element`);
  if (await page.evaluate(() => typeof window.kitDialogState !== "undefined")) fail(`${path}: the state went into a global`);
  await page.click("#dialog-stammdaten .kit-dialog-footer [data-bs-dismiss]");
  await page.waitForSelector("#dialog-stammdaten:not(.show)");
  await swapAgain(page);
  await page.waitForTimeout(300);
  if (await page.locator(".modal.show").count() !== 0) fail(`${path}: a dialog opened again from an old state after a plain swap`);

  // Drop zone: one drop is handled once (one change on the field), and it opens the dialog.
  const drops = await page.evaluate(() => {
    const zone = document.querySelector("[data-kit-drop]");
    const field = document.getElementById(zone.dataset.kitDrop).querySelector("input[type=file]");
    let changes = 0;
    field.addEventListener("change", () => changes++);
    const dt = new DataTransfer();
    dt.items.add(new File(["x"], "a.txt", { type: "text/plain" }));
    zone.dispatchEvent(new DragEvent("drop", { dataTransfer: dt, bubbles: true, cancelable: true }));
    return { changes, ready: zone.hasAttribute("data-kit-ready") };
  });
  if (drops.changes !== 1) fail(`${path}: a drop caused ${drops.changes} changes, want 1`);
  if (!drops.ready) fail(`${path}: the drop zone has no data-kit-ready`);
  await page.waitForSelector(".modal.show", { timeout: 3000 }).catch(() => fail(`${path}: the drop did not open the dialog`));
  await page.waitForTimeout(600);
  await page.evaluate(() => window.kitDialog.bs().Modal.getInstance(document.querySelector(".modal.show")).hide());
  await page.waitForFunction(() => !document.querySelector(".modal.show"));
  await page.waitForTimeout(400);

  // Side panel: a click on the header button opens it, a second click closes it (a doubled listener would undo the first).
  const tab = page.locator('[data-kit-sidepanel-tab="assistent"]:visible').first();
  const panelOpen = () => page.evaluate(() => window.kitSidepanel.isOpen());
  const was = await panelOpen();
  await tab.click();
  await page.waitForTimeout(400);
  if ((await panelOpen()) === was) fail(`${path}: the panel did not change on one click`);
  await tab.click();
  await page.waitForTimeout(400);
  if ((await panelOpen()) !== was) fail(`${path}: the panel did not return on the second click`);
  // Tabs inside the panel.
  await page.evaluate(() => window.kitSidepanel.open("notizen"));
  await page.waitForTimeout(300);
  await page.click('#kit-sidepanel [data-kit-sidepanel-show="assistent"]');
  if ((await page.evaluate(() => document.getElementById("kit-sidepanel").dataset.active)) !== "assistent") fail(`${path}: the panel tab did not switch`);
  await page.click("#kit-sidepanel-close");
  await page.waitForTimeout(500);
  if (await panelOpen()) fail(`${path}: the panel did not close`);

  // Sidebar: the toggle flips the state once.
  const collapsed = () => page.evaluate(() => document.querySelector(".kit-sidebar").hasAttribute("data-collapsed"));
  const c0 = await collapsed();
  await page.click("[data-kit-sidebar-toggle]:visible");
  if ((await collapsed()) === c0) fail(`${path}: the sidebar toggle did nothing (or twice)`);
  await page.click("[data-kit-sidebar-toggle]:visible");
  if ((await collapsed()) !== c0) fail(`${path}: the sidebar toggle did not return`);
  if (violations.length) fail(`${path}: CSP violations after use: ${violations.join(" | ")}`);
  await page.context().close();
}

// --- offer page: rowedit list -----------------------------------------------------------------------------------------
{
  const path = "/reference/angebote/A-2026-001";
  const { page, violations } = await open(path);
  await swapTwice(page, violations, path);

  // Nothing is sent: the delete is answered by the test.
  let posts = 0;
  // The submit is stopped in the page after the kit's confirm (capture phase) let it through, so the page stays: a
  // route answering 204 leaves the browser's navigation pending and Playwright waits for it for ever.
  await page.route("**/loeschen", (route) => route.abort());
  await page.exposeFunction("kitPost", () => { posts++; });
  await page.evaluate(() => document.addEventListener("submit", (e) => { e.preventDefault(); window.kitPost(); }));
  let confirms = 0;
  page.on("dialog", (d) => { confirms++; d.accept(); });
  await page.click('[data-bs-target="#dialog-positionen"]');
  await page.waitForSelector("#dialog-positionen.show");
  await page.waitForTimeout(400);
  const del = page.locator("#dialog-positionen form.kit-rowedit-row .kit-rowedit-delete, #dialog-positionen [data-kit-confirm]").first();
  if (await del.count() === 0) fail(`${path}: no delete button with a confirm in the rowedit list`);
  else {
    await del.click();
    await page.waitForTimeout(500);
    if (confirms !== 1) fail(`${path}: the confirm was asked ${confirms} times, want 1`);
    if (posts !== 1) fail(`${path}: the delete was submitted ${posts} times after the confirm, want 1`);
  }
  // Typing marks the row once as changed.
  const row = page.locator("#dialog-positionen form.kit-rowedit-row").first();
  await row.locator("input:not([type=hidden])").first().fill("x");
  if (!(await row.evaluate((e) => e.classList.contains("kit-rowedit-changed")))) fail(`${path}: the changed row is not marked`);
  if (await page.locator("#dialog-positionen .kit-dialog-footer").count() > 1) fail(`${path}: more than one dialog footer`);
  if (violations.length) fail(`${path}: CSP violations after use: ${violations.join(" | ")}`);
  await page.context().close();
}

// --- the other scripts of the kit: dialog opener, password toggle, print, action bar, check box and password match of
// the modals, the split's aside toggle. The page is swapped twice; no listener may be added again, each still works
// once (a doubled one would undo itself or print twice), and there is no CSP violation.
{
  const path = "/reference/skripte";
  const { page, violations } = await open(path);
  await swapTwice(page, violations, path, true);
  const click = (sel) => page.evaluate((s) => document.querySelector(s).click(), sel);

  await click("#lc-open");
  if (!(await page.evaluate(() => document.getElementById("lc-dialog").open))) fail(`${path}: the dialog did not open`);
  await page.evaluate(() => document.getElementById("lc-dialog").close());

  await click("[data-password-toggle]");
  if ((await page.evaluate(() => document.getElementById("lc-pass").type)) !== "text") fail(`${path}: the password toggle did not show the password (once)`);

  await page.evaluate(() => { window.__prints = 0; window.print = () => { window.__prints++; }; });
  await click("[data-kit-print]");
  const prints = await page.evaluate(() => window.__prints);
  if (prints !== 1) fail(`${path}: print was called ${prints} times, want 1`);

  await page.evaluate(() => { const f = document.getElementById("lc-field"); f.value = "x"; f.dispatchEvent(new Event("input", { bubbles: true })); });
  if (!(await page.evaluate(() => document.querySelector("[data-kit-actionbar]").hasAttribute("data-dirty")))) fail(`${path}: the action bar did not mark the change`);

  await click("#lc-del-checkbox");
  if (await page.evaluate(() => document.getElementById(document.getElementById("lc-del-checkbox").dataset.enables).disabled)) fail(`${path}: the check box did not enable its button`);

  await page.evaluate(() => {
    document.getElementById("lc-pw-new").value = "a";
    const b = document.getElementById("lc-pw-confirm");
    b.value = "b";
    b.dispatchEvent(new Event("input", { bubbles: true }));
  });
  if (await page.evaluate(() => document.getElementById("lc-pw-mismatch").classList.contains("d-none"))) fail(`${path}: no mismatch shown for different passwords`);

  const closed = () => page.evaluate(() => document.getElementById("lc-split").hasAttribute("data-aside-closed"));
  const c0 = await closed();
  await click("[data-kit-split-toggle]");
  if ((await closed()) === c0) fail(`${path}: the aside toggle did nothing (or twice)`);
  if (violations.length) fail(`${path}: CSP violations after use: ${violations.join(" | ")}`);
  await page.context().close();
}

// --- a list with htmx on (sort, search, page): the list's scripts, once per page ------------------------------------
{
  const path = "/reference/kunden";
  const { page, violations } = await open(path);
  await swapTwice(page, violations, path, true);
  if (violations.length) fail(`${path}: CSP violations: ${violations.join(" | ")}`);
  await page.context().close();
}

await browser.close();
if (problems.length) { console.error(problems.join("\n")); process.exit(1); }
console.log("script lifecycle: ok");
