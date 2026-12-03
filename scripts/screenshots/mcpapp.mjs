// Checks the MCP Apps host simulation (/mcpapp of the demo) in a browser: model context, display mode,
// container dimensions and permissions. Exits 1 on the first failure.
// Usage: node mcpapp.mjs http://localhost:8080 [screenshot.png]   (CHROMIUM=<executable> to pick a browser)
import { chromium } from "playwright";

const [base = "http://localhost:8080", shot] = process.argv.slice(2);
const browser = await chromium.launch(process.env.CHROMIUM ? { executablePath: process.env.CHROMIUM } : {});
let failed = false;
const check = (ok, what) => {
  console.log(`${ok ? "ok  " : "FAIL"} ${what}`);
  if (!ok) failed = true;
};
const until = async (fn, what) => {
  for (let i = 0; i < 100; i++) {
    if (await fn()) return true;
    await new Promise((r) => setTimeout(r, 50));
  }
  check(false, what);
  return false;
};

const page = await browser.newPage({ viewport: { width: 1280, height: 900 } });
const errors = [];
page.on("pageerror", (e) => errors.push(e.message));
await page.goto(`${base}/mcpapp`);
const view = page.frameLocator("#view");
await view.locator("#orders tr").first().waitFor();
const log = (method) => page.locator(`#log li[data-method="${method}"]`);

// Permissions: the demo view needs none, so the host grants none (no allow attribute). The resource
// _meta.ui.permissions -> allow mapping is covered by the Go tests.
check((await page.locator("#view").getAttribute("allow")) === null, "no iframe allow attribute");
check((await page.locator("#permissions").textContent()) === "none", "host shows no granted permission");
const ui = await page.evaluate(async () => (await (await fetch("mcpapp/resource?uri=ui://orders/list")).json())._meta.ui);
check(ui.permissions === undefined, "resource declares no permissions");

// The view declared its display modes and the host offered fullscreen: the button shows.
const fullscreen = view.locator('[data-mcp-display="fullscreen"]');
check(await fullscreen.isVisible(), "fullscreen button visible when the host offers it");

// ui/update-model-context: the host keeps the latest text.
check((await page.locator("#model-context").textContent()) === "none", "no model context before the click");
await view.locator("[data-mcp-context]").click();
await until(async () => (await page.locator("#model-context").textContent()) !== "none", "model context arrives");
const ctx = await page.locator("#model-context").textContent();
check(/order list: A-1001, A-1002, A-1003, A-1004, A-1005/.test(ctx), `model context = ${ctx}`);
check((await log("ui/update-model-context").count()) === 1, "ui/update-model-context logged once");
// ui/request-display-mode: fullscreen and back.
await fullscreen.click();
await until(async () => (await page.locator("#frame-box").evaluate((e) => e.classList.contains("position-fixed"))), "host goes fullscreen");
check((await log("ui/request-display-mode").count()) === 1, "ui/request-display-mode logged");
const fsHeight = await page.locator("#view").evaluate((e) => e.getBoundingClientRect().height);
check(Math.abs(fsHeight - 900) <= 4, `fullscreen frame fills the window (${fsHeight}px)`);
check((await view.locator("[data-mcp-root]").evaluate((e) => document.documentElement.getAttribute("data-display-mode"))) === "fullscreen", "view knows its display mode");
check((await view.locator("[data-mcp-root]").evaluate((e) => e.hasAttribute("data-mcp-bounded") && e.style.getPropertyValue("--mcp-height") === "900px")), "fixed containerDimensions.height bounds the root");
if (shot) await page.screenshot({ path: shot.replace(/\.png$/, "-fullscreen.png") });
await fullscreen.click();
await until(async () => !(await page.locator("#frame-box").evaluate((e) => e.classList.contains("position-fixed"))), "host returns to inline");
check((await view.locator("[data-mcp-root]").evaluate(() => document.documentElement.getAttribute("data-display-mode"))) === "inline", "view back to inline");

// containerDimensions.maxHeight: the root scrolls instead of growing.
await page.locator("#limit-height").click();
await until(async () => (await view.locator("[data-mcp-root]").evaluate((e) => e.getBoundingClientRect().height)) <= 240, "root capped at maxHeight 240");
const dims = await view.locator("[data-mcp-root]").evaluate((e) => ({ h: e.getBoundingClientRect().height, sh: e.scrollHeight, ov: getComputedStyle(e).overflowY }));
check(dims.h <= 240 && dims.sh > dims.h && dims.ov === "auto", `root scrolls (${dims.h}px of ${dims.sh}px, overflow ${dims.ov})`);
await until(async () => (await page.locator("#view").evaluate((e) => e.getBoundingClientRect().height)) <= 242, "frame follows the capped size");
await page.locator("#limit-height").click();
await until(async () => (await view.locator("[data-mcp-root]").evaluate((e) => !e.hasAttribute("data-mcp-bounded") || e.getBoundingClientRect().height > 240)), "limit lifted");

// A host that offers no fullscreen hides the button: the view declared it, the host did not.
await page.evaluate(() => frames[0].postMessage({ jsonrpc: "2.0", method: "ui/notifications/host-context-changed", params: { availableDisplayModes: ["inline"] } }, "*"));
await until(async () => !(await fullscreen.isVisible()), "button hidden when fullscreen is not offered");

if (shot) await page.screenshot({ path: shot });
check(errors.length === 0, `no page errors ${errors.join("; ")}`);
await browser.close();
process.exit(failed ? 1 : 0);
