// Browser check and screenshots of Kontor (examples/admin) at the desktop (1280 px) and on a phone (390 px),
// in German and English, into the folder given (examples/admin/docs/screenshots). It fails when a page scrolls
// sideways, logs an error in the browser, breaks the Content-Security-Policy or loads anything from outside.
// Usage: node admin.mjs http://127.0.0.1:8390 ../../examples/admin/docs/screenshots
// scripts/admin.sh starts the app on a throwaway database with a fixed -today and runs it.
// The list of pages grows with the pull requests of the plan (#214): add each new page to `pages` (they are
// visited signed in as the admin).
//
// The walk per language and size, one fresh browser context each:
//   signed out -> /orders goes to /signin?next=%2Forders -> wrong password (422, linked error) -> right password
//   (lands on /orders, flash) -> the language menu switches the language and it stays after a reload -> the pages
//   -> sign out (flash on the sign-in page, the old session is dead) -> the read-only account sees the notice.
import { chromium } from "playwright";
import { mkdir } from "node:fs/promises";
import { join } from "node:path";

const [base = "http://127.0.0.1:8390", out = "../../examples/admin/docs/screenshots"] = process.argv.slice(2);

const password = "kontor-demo-2026"; // examples/admin/internal/store DemoPassword
// name, path, expected status, whether to keep a picture (only German is kept).
const pages = [
  ["frame", "/orders", 200],
  ["dashboard", "/", 200],
  // A-6: customers by revenue, one customer with the history of their orders, an unknown customer
  ["customers", "/customers?sort=-spent", 200],
  ["customer", "/customers/1", 200],
  ["customer-missing", "/customers/99999", 404],
  ["error-404", "/gibt-es-nicht", 404],
  ["products-low", "/products?stock=low", 200], // A-5
];
let created = 0; // A-5: the SKUs of the products the walk creates; the database lives for the whole run

const sizes = [
  ["desktop", { viewport: { width: 1280, height: 800 }, deviceScaleFactor: 2 }],
  ["phone", { viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, isMobile: true, hasTouch: true }],
];

await mkdir(out, { recursive: true });
const browser = await chromium.launch(process.env.CHROMIUM ? { executablePath: process.env.CHROMIUM } : {});
const origin = new URL(base).origin;
const problems = [];

for (const lang of ["de-DE", "en-US"]) {
  const short = lang.slice(0, 2);
  const other = short === "de" ? "en" : "de";
  for (const [size, options] of sizes) {
    const context = await browser.newContext({ ...options, locale: lang });
    let label = "";
    const fail = (msg) => problems.push(`${label}: ${msg}`);
    const open = async () => {
      const page = await context.newPage();
      page.on("console", (m) => { if (m.type() === "error" && !/status of (404|403|409|422)/.test(m.text())) fail(`console: ${m.text()}`); });
      page.on("pageerror", (e) => fail(e.message));
      page.on("request", (r) => { if (!r.url().startsWith(origin) && !r.url().startsWith("data:")) fail(`loads from outside: ${r.url()}`); });
      await page.exposeFunction("kontorCSPViolation", (d) => fail(`CSP violation: ${d}`));
      await page.addInitScript(() => document.addEventListener("securitypolicyviolation", (e) => window.kontorCSPViolation(`${e.violatedDirective} blocked ${e.blockedURI || "inline"} ${e.sample || ""}`.trim())));
      return page;
    };
    const settle = async (page, want) => {
      await page.evaluate(() => document.fonts.ready);
      const l = await page.evaluate(() => document.documentElement.lang);
      if (!l.startsWith(want)) fail(`<html lang="${l}">, want ${want}`);
      const wide = await page.evaluate(() => {
        const d = document.documentElement;
        return d.scrollWidth > d.clientWidth + 1 ? `${d.scrollWidth} > ${d.clientWidth}` : "";
      });
      if (wide) fail(`scrolls sideways (${wide})`);
    };
    const shot = async (page, name) => {
      if (short === "de") await page.screenshot({ path: join(out, `${name}-${size}.png`), fullPage: false });
    };
    const expect = (cond, msg) => { if (!cond) fail(msg); };
    const submit = async (page, status) => {
      const [res] = await Promise.all([
        page.waitForResponse((r) => r.url().endsWith("/signin") && r.request().method() === "POST"),
        page.click('form[action="/signin"] button[type=submit]'),
      ]);
      expect(res.status() === status, `sign-in answered ${res.status()}, want ${status}`);
      await page.waitForLoadState("networkidle");
    };
    const signInAs = async (page, email, pw, status) => {
      await page.fill("#signin-email", email);
      await page.fill("#signin-password", pw);
      await submit(page, status);
    };
    const openSidebar = async (page) => { // on a phone the sidebar is a sheet behind the menu button
      if (size === "phone") {
        await page.click("button[aria-controls=sidebar].d-lg-none");
        await page.waitForSelector("#sidebar.show");
      }
    };
    const signOut = async (page) => {
      await openSidebar(page);
      await page.click(".kit-sidebar-user");
      await Promise.all([page.waitForURL("**/signin"), page.click('form[action="/signout"] button')]);
      await page.waitForLoadState("networkidle");
    };

    // Signed out: the page asked for is kept in ?next=, the sign-in page shows the demo accounts.
    label = `${short} ${size} signed out`;
    let page = await open();
    await page.goto(base + "/orders", { waitUntil: "networkidle" });
    expect(new URL(page.url()).pathname === "/signin" && new URL(page.url()).searchParams.get("next") === "/orders", `/orders led to ${page.url()}`);
    expect(await page.locator("[data-demo-accounts]").count() === 1, "no demo accounts on the sign-in page");
    await settle(page, short);
    console.log(label);

    // A wrong password: 422, the error under the address field and linked to it, the address kept.
    label = `${short} ${size} signin-error`;
    await signInAs(page, "ada@kontor.test", "not the password", 422);
    const described = await page.getAttribute("#signin-email", "aria-describedby");
    expect(described && (await page.locator("#" + described).innerText()).trim() !== "", "the error is not linked to the address field");
    expect(await page.inputValue("#signin-email") === "ada@kontor.test", "the address was not kept");
    expect(await page.inputValue("#signin-password") === "", "the password was kept");
    await settle(page, short);
    await shot(page, "signin-error");
    console.log(label);

    // The right one: on to the page asked for, with the flash; the language menu open for the picture.
    label = `${short} ${size} signed in`;
    await signInAs(page, "ada@kontor.test", password, 303);
    expect(new URL(page.url()).pathname === "/orders", `signed in led to ${page.url()}`);
    expect(await page.locator(".alert-success").count() === 1, "no flash after signing in");
    expect(await page.locator('[data-notice="read-only"]').count() === 0, "the admin got the read-only notice");
    await page.click("#language-menu button");
    await page.waitForSelector("#language-menu .dropdown-menu.show");
    await settle(page, short);
    await shot(page, "signed-in");
    console.log(label);
    await page.keyboard.press("Escape");

    // The menu switches the language, and it stays after a reload.
    label = `${short} ${size} language`;
    await page.click("#language-menu button");
    await Promise.all([page.waitForLoadState("networkidle"), page.click(`#language-menu .dropdown-item[lang^=${other}]`)]);
    await settle(page, other);
    await page.reload({ waitUntil: "networkidle" });
    await settle(page, other);
    await page.click("#language-menu button");
    await Promise.all([page.waitForLoadState("networkidle"), page.click(`#language-menu .dropdown-item[lang^=${short}]`)]);
    await settle(page, short);
    console.log(label);
    await page.close();

    // The pages, signed in.
    for (const [name, path, status] of pages) {
      label = `${short} ${size} ${name}`;
      page = await open();
      const res = await page.goto(base + path, { waitUntil: "networkidle" });
      expect(res.status() === status, `status ${res.status()}, want ${status}`);
      await settle(page, short);
      await shot(page, name);
      console.log(label);
      await page.close();
    }

    // A-5, products: the form posts with htmx. Errors: 422, swapped in place (the address stays), every wrong
    // field linked to its message, the typed text kept. Then a valid one: sent on to the list with the flash.
    label = `${short} ${size} products form`;
    page = await open();
    await page.goto(base + "/products/new", { waitUntil: "networkidle" });
    await page.fill("#product-name", "Teekanne");
    await page.fill("#product-sku", "kanne");
    await page.fill("#product-price", "zwölf");
    await page.fill("#product-stock", "-3");
    const [bad] = await Promise.all([
      page.waitForResponse((r) => r.url().endsWith("/products") && r.request().method() === "POST"),
      page.click(".kit-create-footer button"),
    ]);
    expect(bad.status() === 422, `invalid product answered ${bad.status()}, want 422`);
    await page.waitForSelector("#product-form .alert-danger");
    expect(new URL(page.url()).pathname === "/products/new", `the form was replaced by a page: ${page.url()}`);
    expect(await page.inputValue("#product-price") === "zwölf", "the typed price was not kept");
    for (const id of ["sku", "price", "stock"]) {
      const d = await page.getAttribute(`#product-${id}`, "aria-describedby");
      expect(d && await page.getAttribute(`#product-${id}`, "aria-invalid") === "true" && (await page.locator("#" + d.split(" ")[0]).innerText()).trim() !== "", `product ${id}: the error is not linked`);
    }
    expect(await page.getAttribute("#product-name", "aria-invalid") === null, "the name was fine but is marked");
    await settle(page, short);
    await shot(page, "products-errors");
    await page.fill("#product-sku", `WLK-${100 + created++}`);
    await page.fill("#product-price", short === "de" ? "12,50" : "12.50");
    await page.fill("#product-stock", "50");
    await Promise.all([page.waitForURL("**/products"), page.click(".kit-create-footer button")]);
    await page.waitForLoadState("networkidle");
    expect(await page.locator(".alert-success").count() === 1, "no flash after saving a product");
    console.log(label);
    await page.close();

    // The dashboard (A-7): four figures, two charts drawn as inline SVG, the two tables linked to their pages; it asks
    // for fresh figures every 30 s (once per run, on the first walk) and the answer replaces the region in place; then
    // the dark theme for a picture.
    label = `${short} ${size} dashboard`;
    page = await open();
    await page.goto(base + "/", { waitUntil: "networkidle" });
    expect(await page.locator("[data-dashboard] [data-metric]").count() === 4, "the dashboard has not four figures");
    expect(await page.locator("[data-chart=revenue] svg").count() > 0 && await page.locator("[data-chart=status] svg").count() > 0, "a chart is missing");
    expect(await page.locator("[data-card=waiting] a[href^='/orders/']").count() > 0, "no waiting order is linked");
    expect(await page.locator("[data-card=stock] a[href^='/products/']").count() > 0, "no low product is linked");
    const box = await page.locator("[data-chart=revenue] svg").first().boundingBox();
    expect(box && box.width > 100 && box.height > 40, `the revenue chart has no size: ${JSON.stringify(box)}`);
    if (lang === "de-DE" && size === "desktop") {
      await page.evaluate(() => { window.kontorMarker = 1; document.querySelector("#dashboard-live").dataset.before = "1"; });
      const refresh = await page.waitForResponse((r) => new URL(r.url()).pathname === "/" && r.request().headers()["hx-request"] === "true", { timeout: 40000 });
      expect(refresh.status() === 200 && /HX-Request/i.test(refresh.headers()["vary"] || ""), `the refresh answered ${refresh.status()} vary ${refresh.headers()["vary"]}`);
      await page.waitForLoadState("networkidle");
      expect(await page.evaluate(() => window.kontorMarker) === 1 && await page.locator("#dashboard-live[data-before]").count() === 0, "the refresh did not replace the region in place");
      expect(await page.locator("[data-chart=revenue] svg").count() > 0, "the chart is gone after the refresh");
    }
    await settle(page, short);
    await page.emulateMedia({ colorScheme: "dark" });
    await page.evaluate(() => document.documentElement.setAttribute("data-bs-theme", "dark"));
    await shot(page, "dashboard-dark");
    console.log(label);
    await page.close();

    // The order list (A-3): filters in the URL, htmx swaps of the card without a page load, no-results state, bulk
    // selection and a bulk change that ends in a flash on the same list.
    label = `${short} ${size} orders`;
    page = await open();
    await page.goto(base + "/orders?status=paid&period=30&sort=-total", { waitUntil: "networkidle" });
    expect(await page.locator("#orders tbody tr").count() > 0, "the filtered order list has no rows");
    expect(await page.locator("#orders tbody [data-status=paid]").count() === await page.locator("#orders tbody tr").count(), "a row is not paid");
    expect(await page.locator('form[data-kit-bulk] button[name=action][value=refunded]').count() === 1, "the admin has no refund action");
    await settle(page, short);
    await shot(page, "orders-filtered");
    // Typing into the search swaps the card (no page load: the marker survives) and pushes the address.
    await page.evaluate(() => { window.kontorMarker = 1; });
    await page.fill("#orders input[type=search]", "mueller");
    await page.waitForURL((u) => u.searchParams.get("q") === "mueller" && u.searchParams.get("status") === "paid", { timeout: 5000 });
    await page.waitForLoadState("networkidle");
    expect(await page.evaluate(() => window.kontorMarker) === 1, "the search reloaded the whole page");
    expect(await page.locator("#orders tbody [data-status=paid]").count() > 0, "the search shows no paid orders of a Mueller");
    // A sort header is a link that keeps everything else.
    if (size === "desktop") {
      await page.click("#orders thead a[href*='sort=customer']");
      await page.waitForURL((u) => u.searchParams.get("sort") === "customer" && u.searchParams.get("q") === "mueller", { timeout: 5000 });
      await page.waitForLoadState("networkidle");
      expect(await page.evaluate(() => window.kontorMarker) === 1, "sorting reloaded the whole page");
    }
    await settle(page, short);
    // Nothing found: the state says so and offers the way back.
    await page.goto(base + "/orders?q=zzzzqx", { waitUntil: "networkidle" });
    expect(await page.locator('#orders [data-empty=search]').count() === 1, "no 'no results' state");
    await settle(page, short);
    await shot(page, "orders-empty");
    // Select two open orders: the bar shows the count and enables the actions; then apply one.
    await page.goto(base + "/orders?status=open", { waitUntil: "networkidle" });
    const boxes = page.locator("#orders tbody input[data-kit-select-row]");
    expect(await boxes.count() >= 2, "fewer than two open orders to select");
    expect(await page.locator("form[data-kit-bulk] button[type=submit]").first().isDisabled(), "bulk actions are enabled without a selection");
    await boxes.nth(0).check();
    await boxes.nth(1).check();
    expect(!(await page.locator("form[data-kit-bulk] button[type=submit]").first().isDisabled()), "bulk actions stay disabled with a selection");
    await settle(page, short);
    await page.evaluate(() => window.scrollTo(0, 0));
    await shot(page, "orders-bulk");
    await page.click("form[data-kit-bulk] button[name=action][value=paid]");
    await page.waitForSelector(".alert-success", { timeout: 5000 }); // htmx redirects (HX-Redirect): a new page with the flash
    await page.waitForLoadState("networkidle");
    expect(await page.locator(".alert-success").count() === 1, "no flash after the bulk change");
    await settle(page, short);
    console.log(label);
    await page.close();

    // The order page (A-4): header, lines, history and the buttons of the admin; somebody else moves the order first,
    // so the move the admin presses is refused with 409 and the page shows the order as it is now.
    label = `${short} ${size} order detail`;
    page = await open();
    await page.goto(base + "/orders?status=paid&sort=-date", { waitUntil: "networkidle" });
    const orderHref = await page.getAttribute("#orders tbody a[href^='/orders/']", "href");
    expect(/^\/orders\/\d+$/.test(orderHref || ""), `no order link in the list: ${orderHref}`);
    await page.goto(base + orderHref, { waitUntil: "networkidle" });
    expect(await page.locator("[data-items] tbody tr").count() > 0, "the order has no lines");
    expect(await page.locator("[data-history] li").count() >= 2, "the history has fewer than two entries");
    expect(await page.locator("[data-moves] [data-move]").count() === 2, "a paid order should offer ship and refund to the admin");
    expect(await page.locator("a[data-customer]").getAttribute("href") !== null, "the customer is not a link");
    await settle(page, short);
    await shot(page, "order-detail");
    // Somebody else ships it first (same session, outside the page).
    const moved = await context.request.post(base + orderHref + "/status", { form: { from: "paid", to: "shipped" }, maxRedirects: 0 });
    expect(moved.status() === 303, `the other move answered ${moved.status()}`);
    // The admin presses "refund" on the stale page and confirms the question.
    let asked = "";
    page.once("dialog", (d) => { asked = d.message(); d.accept(); });
    const [conflict] = await Promise.all([
      page.waitForResponse((r) => r.url().endsWith("/status") && r.request().method() === "POST"),
      page.click('[data-moves] [data-move="refunded"]'),
    ]);
    expect(asked !== "", "refunding did not ask first");
    expect(conflict.status() === 409, `the stale move answered ${conflict.status()}, want 409`);
    await page.waitForLoadState("networkidle");
    expect(await page.locator(".alert-warning").count() === 1, "no conflict message");
    expect(await page.locator("h1 [data-status=shipped], .page-header [data-status=shipped]").count() > 0, "the page does not show the current status");
    expect(await page.locator('[data-moves] [data-move="delivered"]').count() === 1, "the buttons do not fit the current status");
    await settle(page, short);
    await shot(page, "order-conflict");
    // The next step goes through and ends in a flash on the page.
    await Promise.all([page.waitForURL("**" + orderHref), page.click('[data-moves] [data-move="delivered"]')]);
    await page.waitForLoadState("networkidle");
    expect(await page.locator(".alert-success").count() === 1, "no flash after the move");
    expect(await page.locator("[data-moves]").count() === 0 && await page.locator("[data-final]").count() === 1, "a delivered order still offers moves");
    await settle(page, short);
    // Unknown number: the 404 page.
    const missing = await page.goto(base + "/orders/9999999", { waitUntil: "networkidle" });
    expect(missing.status() === 404, `/orders/9999999 answered ${missing.status()}`);
    console.log(label);
    await page.close();

    // Signing out ends the session for good: the page is a sign-in again, with a message.
    label = `${short} ${size} signed out again`;
    page = await open();
    await page.goto(base + "/", { waitUntil: "networkidle" });
    await signOut(page);
    expect(await page.locator(".alert-success").count() === 1, "no flash after signing out");
    await page.goto(base + "/orders", { waitUntil: "networkidle" });
    expect(new URL(page.url()).pathname === "/signin", `after signing out /orders led to ${page.url()}`);
    console.log(label);

    // The read-only account sees the notice above every page.
    label = `${short} ${size} read-only`;
    await signInAs(page, "alan@kontor.test", password, 303);
    expect(await page.locator('[data-notice="read-only"]').count() === 1, "no read-only notice for the viewer");
    await settle(page, short);
    await shot(page, "read-only");
    await page.goto(base + "/orders", { waitUntil: "networkidle" });
    expect(await page.locator("form[data-kit-bulk]").count() === 0 && await page.locator("input[data-kit-select-row]").count() === 0, "the viewer has a selection column or bulk actions");
    await page.goto(base + "/orders?status=shipped", { waitUntil: "networkidle" });
    await page.goto(base + (await page.getAttribute("#orders tbody a[href^='/orders/']", "href")), { waitUntil: "networkidle" });
    expect(await page.locator("[data-moves]").count() === 0 && await page.locator('[data-notice="read-only"]').count() === 1, "the viewer's order page offers moves");
    await settle(page, short);
    await shot(page, "order-read-only");
    console.log(label);
    await page.close();
    await context.close();
  }
}
await browser.close();
if (problems.length) {
  console.error("\n" + problems.join("\n"));
  process.exit(1);
}
