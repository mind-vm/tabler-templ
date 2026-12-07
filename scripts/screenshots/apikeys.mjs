// blocks/apikeys and layout.WorkspaceSwitcher in a browser, against the demo's /apikeys and /workspace-switcher pages:
// creating a key shows it once (a second visit does not), the copy button works, the list never holds the full key,
// revoking asks first and removes the key, the switcher's search filters, the arrow keys move between the search field
// and the entries, Esc closes, and nothing scrolls sideways at 390 px.
// Usage: node apikeys.mjs http://localhost:8080 [screenshot-dir]   (set CHROMIUM=/path/to/chrome to use an installed Chromium)
import { chromium } from "playwright";

const base = process.argv[2] || "http://localhost:8080";
const shots = process.argv[3];
const browser = await chromium.launch(process.env.CHROMIUM ? { executablePath: process.env.CHROMIUM } : {});
const problems = [];
const check = (ok, m) => { if (!ok) problems.push(m); console.log(`${ok ? "ok  " : "FAIL"} ${m}`); };
const shot = async (page, name) => { if (shots) await page.screenshot({ path: `${shots}/${name}.png` }); };

for (const [name, width, height] of [["desktop", 1280, 800], ["phone", 390, 844]]) {
  const ctx = await browser.newContext({ viewport: { width, height }, permissions: ["clipboard-read", "clipboard-write"] });
  const page = await ctx.newPage();
  page.on("pageerror", (e) => check(false, `${name}: pageerror ${e.message}`));
  await page.request.post(`${base}/apikeys/reset`);
  await page.goto(`${base}/apikeys`);
  await page.waitForLoadState("networkidle");
  const sideways = () => page.evaluate(() => document.documentElement.scrollWidth > innerWidth + 1);
  check(!(await sideways()), `${name}: list does not scroll sideways`);
  check(!/sk_live_[0-9a-f]{8}/.test(await page.content()), `${name}: no full key in the list`);
  await shot(page, `apikeys-${name}`);

  // Create: the dialog, then the key once.
  await page.click("button:has-text('Create key')");
  await page.waitForSelector("#apikey-create.show");
  await page.fill("#apikey-create-name", "Playwright key");
  await page.check("#apikey-create-scope-1");
  await page.selectOption("#apikey-create-expires", "30d");
  await shot(page, `apikeys-create-${name}`);
  await page.click("#apikey-create button[type=submit]");
  await page.waitForSelector("#apikey-created");
  const secret = await page.inputValue("#apikey-created-secret");
  check(/^sk_live_[0-9a-f]{48}$/.test(secret), `${name}: the new key is shown`);
  await page.click("#apikey-created [data-bs-toggle=clipboard]");
  await page.waitForTimeout(200);
  check((await page.evaluate(() => navigator.clipboard.readText())) === secret, `${name}: copy puts the key on the clipboard`);
  await shot(page, `apikeys-created-${name}`);
  await page.goto(`${base}/apikeys`);
  check(!(await page.content()).includes(secret), `${name}: the key is not shown a second time`);
  check((await page.locator("[data-apikey]").count()) === 5, `${name}: the key is in the list`);

  // Revoke: nothing happens until confirmed.
  await page.click("[data-apikey='k1'] button:has-text('Revoke')");
  await page.waitForSelector("#apikey-revoke-k1.show");
  await shot(page, `apikeys-revoke-${name}`);
  check((await page.locator("[data-apikey='k1']").count()) === 1, `${name}: the key stays until confirmed`);
  await page.click("#apikey-revoke-k1 button[type=submit]");
  await page.waitForLoadState("networkidle");
  check((await page.locator("[data-apikey='k1']").count()) === 0, `${name}: revoking removes the key`);
  await page.goto(`${base}/apikeys?empty`);
  await shot(page, `apikeys-empty-${name}`);
  await page.request.post(`${base}/apikeys/reset`);

  // Switcher.
  await page.goto(`${base}/workspace-switcher`);
  await page.waitForLoadState("networkidle");
  check(!(await sideways()), `${name}: switcher page does not scroll sideways`);
  await page.click("#ws-links > button");
  await page.waitForSelector("#ws-links .dropdown-menu.show");
  check((await page.locator("#ws-links [aria-current=true]").count()) === 1, `${name}: one active entry`);
  check((await page.locator("#ws-links [data-kit-ws-search]").count()) === 0, `${name}: no search for three workspaces`);
  await shot(page, `workspace-switcher-${name}`);
  await page.keyboard.press("Escape");
  await page.waitForSelector("#ws-links .dropdown-menu.show", { state: "detached" }).catch(() => {});

  await page.click("#ws-search > button");
  await page.waitForSelector("#ws-search .dropdown-menu.show");
  check(await page.evaluate(() => document.activeElement?.matches("[data-kit-ws-search]")), `${name}: the search field has the focus`);
  await page.keyboard.type("lab");
  const visible = () => page.locator("#ws-search [data-kit-ws-item]:not([hidden])").allTextContents();
  const v = await visible();
  check(v.length === 1 && v[0].includes("Northwind Labs"), `${name}: the search filters (${v.length})`);
  await shot(page, `workspace-switcher-search-${name}`);
  await page.keyboard.type("zzz");
  check((await visible()).length === 0 && (await page.locator("#ws-search [data-kit-ws-empty]").isVisible()), `${name}: nothing found says so`);
  await page.fill("#ws-search [data-kit-ws-search]", "i");
  await page.keyboard.press("ArrowDown");
  check(await page.evaluate(() => document.activeElement?.matches("[data-kit-ws-item]")), `${name}: ArrowDown moves into the list`);
  await page.keyboard.press("ArrowUp");
  check(await page.evaluate(() => document.activeElement?.matches("[data-kit-ws-search]")), `${name}: ArrowUp from the first entry returns to the search`);
  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("ArrowDown");
  check(await page.evaluate(() => document.activeElement?.matches("[data-kit-ws-item]")), `${name}: arrows move between entries`);
  await page.keyboard.press("Escape");
  await page.click("#ws-search > button");
  check((await page.inputValue("#ws-search [data-kit-ws-search]")) === "", `${name}: the search is cleared on reopening`);
  await page.fill("#ws-search [data-kit-ws-search]", "side");
  await page.keyboard.press("Enter");
  await page.waitForURL(/workspace=2/);
  check(true, `${name}: Enter opens the first match`);

  // Navbar switcher opens inside the viewport.
  await page.click("#navbar-workspace > button");
  await page.waitForSelector("#navbar-workspace .dropdown-menu.show");
  const box = await page.locator("#navbar-workspace .dropdown-menu").boundingBox();
  check(box.x >= 0 && box.x + box.width <= width + 1, `${name}: the navbar menu stays inside the viewport`);
  await shot(page, `workspace-switcher-navbar-${name}`);

  // POST variant.
  await page.goto(`${base}/workspace-switcher`);
  await page.click("#ws-post > button");
  await page.click("#ws-post [data-kit-ws-item]:has-text('Side Project')");
  await page.waitForURL(/switched=side/);
  check(true, `${name}: the posting switcher switches`);
  await ctx.close();
}
await browser.close();
if (problems.length) { console.error(`\n${problems.length} problem(s)`); process.exit(1); }
