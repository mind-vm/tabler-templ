// Partial navigation of the shell (shell.Boost) in a browser, on the small test app blocks/shell/testapp with a
// strict nonce policy: a boosted link swaps only #kit-page and pushes the URL, the body attributes, title and side
// panel follow, the sidebar keeps its scroll, an app's own hx-get without hx-target still targets itself, a
// changed frame or data-kit-full-load loads the page whole, a boosted POST with PRG pushes the final URL, an open dialog
// is cleaned up on navigation (no backdrop, no modal-open), focus goes to #kit-content, the title is announced, anchors
// are scrolled to, a 404 link loads the error page whole, a 422 in a dialog reopens it, a POST 500 shows the toast, and
// there is no CSP violation. Usage: node shell-boost.mjs http://localhost:8399
// scripts/reference.sh starts the test app and runs it.
import { chromium } from "playwright";

const base = process.argv[2] || "http://localhost:8399";
const browser = await chromium.launch(process.env.CHROMIUM ? { executablePath: process.env.CHROMIUM } : {});
const problems = [];
const fail = (m) => problems.push(m);
const page = await browser.newPage({ viewport: { width: 1400, height: 900 } });
const violations = [];
await page.exposeFunction("kitViolation", (d) => violations.push(d));
await page.addInitScript(() => document.addEventListener("securitypolicyviolation", (e) => window.kitViolation(`${e.violatedDirective} ${e.sample || e.blockedURI || ""}`.trim())));
page.on("console", (m) => { if (m.type() === "error" && !/Content Security Policy|status of (404|422|500)|Response Status Error Code 500/.test(m.text())) fail(`console: ${m.text()}`); });
page.on("pageerror", (e) => fail(`pageerror: ${e.message}`));
const documents = [];
const htmxRequests = [];
const statuses = {};
page.on("response", (r) => { if (r.request().resourceType() === "document") statuses[new URL(r.url()).pathname] = r.status(); });
page.on("request", (r) => {
  if (r.resourceType() === "document") documents.push(new URL(r.url()).pathname);
  if (r.headers()["hx-request"]) htmxRequests.push({ path: new URL(r.url()).pathname, target: r.headers()["hx-target"] || "", method: r.method() });
});
const bodies = {};
page.on("response", async (r) => { if (r.request().headers()["hx-request"]) bodies[new URL(r.url()).pathname] = { text: await r.text().catch(() => ""), headers: r.headers() }; });

const settle = async () => { await page.waitForLoadState("networkidle"); await page.waitForTimeout(250); };
const is = (got, want, what) => { if (JSON.stringify(got) !== JSON.stringify(want)) fail(`${what}: ${JSON.stringify(got)} != ${JSON.stringify(want)}`); };
const info = () => page.evaluate(() => ({
  path: location.pathname + location.search,
  title: document.title,
  heading: document.querySelector(".page-title")?.textContent,
  body: document.getElementById("body")?.textContent,
  page: document.body.dataset.page ?? null,
  compact: document.body.classList.contains("kit-compact"),
  notes: document.getElementById("notes")?.textContent ?? null,
  marker: window.__marker ?? null,
}));

await page.goto(base + "/a");
await settle();
await page.evaluate(() => { window.__marker = 1; window.__page = document.getElementById("kit-page"); window.__sidebar = document.querySelector("#sidebar"); });
is(await page.evaluate(() => document.querySelector(".page").getAttribute("hx-boost")), "true", "hx-boost on .page");
is((await info()).title, "A · Test", "title A");

// 1. A boosted link: only #kit-page is swapped, the URL is pushed, the document stays.
await page.click("#to-b");
await settle();
let s = await info();
is(s, { path: "/b", title: "B · Test", heading: "B", body: "Page B", page: "b", compact: true, notes: "Notes of B", marker: 1 }, "navigation A to B");
if (await page.evaluate(() => window.__page === document.getElementById("kit-page"))) fail("#kit-page was not replaced");
if (!(await page.evaluate(() => document.contains(window.__page)) === false)) fail("old region still in the document");
is(documents, ["/a"], "no document request but the first");
is(bodies["/b"]?.text.startsWith("<title>B · Test</title><div class=\"page\""), true, "the response is title + region");
is(htmxRequests.find((r) => r.path === "/b")?.target, "kit-page", "HX-Target: kit-page on the boosted link");
is(bodies["/b"]?.headers.vary, "HX-Request, HX-Target, HX-History-Restore-Request", "Vary on the response");

// 2. Body attributes are replaced, not accumulated.
await page.click("#to-a");
await settle();
s = await info();
is(s, { path: "/a", title: "A · Test", heading: "A", body: "Page A", page: "a", compact: false, notes: null, marker: 1 }, "navigation B to A");

// 3. The sidebar keeps its scroll position.
await page.evaluate(() => { document.querySelector(".kit-sidebar-content").scrollTop = 140; });
await page.click(".kit-sidebar-content a[href^='/a?i=c']");
await settle();
is(await page.evaluate(() => [location.search, document.querySelector(".kit-sidebar-content").scrollTop]), ["?i=c", 140], "sidebar scroll kept");

// 4. An app's own hx-get without hx-target targets itself, the region stays.
await page.click("#to-own");
await settle();
await page.evaluate(() => { window.__page = document.getElementById("kit-page"); });
await page.click("#own");
await settle();
is(await page.evaluate(() => [document.querySelector("#own").textContent, location.pathname, window.__page === document.getElementById("kit-page")]), ["loaded", "/own", true], "own hx-get");
is(htmxRequests.filter((r) => r.path === "/fragment").map((r) => r.target), ["own"], "its HX-Target is its own id");

// 5. A boosted POST that redirects (PRG): the final URL is pushed, partial.
await page.click("#post-go");
await settle();
is(await page.evaluate(() => [location.pathname, document.getElementById("body")?.textContent, window.__marker]), ["/b", "Page B", 1], "PRG");

// 6. A 422 answer is swapped in and not pushed.
await page.click("#to-own");
await settle();
await page.click("#bad-go");
await settle();
is(await page.evaluate(() => [location.pathname, document.getElementById("body")?.textContent, window.__marker]), ["/own", "Form with errors", 1], "422 swapped, URL kept");
is(bodies["/invalid"]?.headers["hx-push-url"], "false", "HX-Push-Url: false on the 422");

// 7. data-kit-full-load and a changed frame load the page whole.
await page.click("#to-full");
await page.waitForURL("**/full");
await settle();
is(await page.evaluate(() => [location.pathname, window.__marker ?? null, document.getElementById("body")?.textContent]), ["/full", null, "Full load page"], "FullLoad: whole document");
await page.evaluate(() => { window.__marker = 2; });
await page.click("#to-frame");
await page.waitForURL("**/frame");
await settle();
is(await page.evaluate(() => [location.pathname, window.__marker ?? null, document.getElementById("body")?.textContent]), ["/frame", null, "Other frame"], "changed frame: whole document");
is(documents.includes("/full") && documents.includes("/frame"), true, "both were document requests");

// 8. hx-boost="false" is a plain link.
await page.click("#to-plain");
await page.waitForURL("**/a");
await settle();
is(await page.evaluate(() => document.getElementById("body")?.textContent), "Page A", "plain link");

// 9. Back and Forward after boosted navigation (no history cache: a full load each).
await page.evaluate(() => { window.__marker = 3; });
await page.click("#to-b");
await settle();
await page.goBack();
await settle();
s = await info();
is([s.path, s.title, s.body, s.page], ["/a", "A · Test", "Page A", "a"], "Back");
await page.goForward();
await settle();
s = await info();
is([s.path, s.title, s.body, s.page, s.notes], ["/b", "B · Test", "Page B", "b", "Notes of B"], "Forward");

// 10. Navigation details. A dialog open when the link is followed: no backdrop, no modal-open, no leftover
// inline style on the body; the focus is on #kit-content and the new title is announced.
const lock = () => page.evaluate(() => ({
  backdrops: document.querySelectorAll(".modal-backdrop").length,
  open: document.body.classList.contains("modal-open"),
  style: document.body.getAttribute("style") || "",
  active: document.activeElement?.id || document.activeElement?.tagName,
  announcer: document.getElementById("kit-announcer")?.textContent,
  live: document.getElementById("kit-announcer")?.getAttribute("aria-live"),
  outside: !document.getElementById("kit-page").contains(document.getElementById("kit-announcer")),
  nav: document.querySelectorAll(".kit-navigating").length,
  scrollY: Math.round(window.scrollY),
  hash: location.hash,
  marker: window.__marker ?? null,
  path: location.pathname,
}));
await page.goto(base + "/dialog");
await settle();
await page.evaluate(() => { window.__marker = 10; });
await page.click("#open-m1");
await page.waitForSelector("#m1.show");
s = await lock();
is([s.backdrops, s.open], [1, true], "dialog open before the navigation");
await page.click("#modal-link");
await settle();
s = await lock();
is([s.path, s.backdrops, s.open, s.style, s.marker], ["/b", 0, false, "", 10], "dialog open while navigating: cleaned up, partial");
is([s.active, s.announcer, s.live, s.outside], ["kit-content", "Page loaded: B · Test", "polite", true], "focus on #kit-content, title announced");
is(await page.evaluate(() => document.querySelectorAll(".modal.show").length), 0, "no modal left open");

// 11. A tooltip shown on the old page is gone with it; the shared dialog is closed.
await page.goto(base + "/dialog");
await settle();
await page.hover("#tip");
await page.waitForSelector(".tooltip.show");
await page.evaluate(() => document.getElementById("to-b").click());
await settle();
is(await page.evaluate(() => [location.pathname, document.querySelectorAll(".tooltip").length]), ["/b", 0], "tooltip disposed");
await page.evaluate(() => {
  document.getElementById("htmx-dialog-content").innerHTML = "<div class='modal-body'>shared</div>";
  window.tabler.Modal.getOrCreateInstance(document.getElementById("htmx-dialog")).show();
});
await page.waitForSelector("#htmx-dialog.show");
await page.evaluate(() => document.getElementById("to-a").click());
await settle();
s = await lock();
is([s.path, s.backdrops, s.open, s.style, await page.evaluate(() => document.getElementById("htmx-dialog").classList.contains("show"))], ["/a", 0, false, "", false], "shared dialog closed on navigation");

// 12. The URL's anchor is scrolled to, otherwise the page starts at the top.
await page.click("#to-long");
await settle();
await page.evaluate(() => { window.__marker = 10; });
await page.click("#to-target");
await settle();
s = await lock();
is([s.path, s.hash, s.marker], ["/anchor", "#target", 10], "anchor link: partial, hash kept");
is(await page.evaluate(() => [window.scrollY > 1000, Math.abs(document.getElementById("target").getBoundingClientRect().top) < 8]), [true, true], "scrolled to the anchor");
await page.evaluate(() => document.getElementById("to-a").click());
await settle();
s = await lock();
is([s.path, s.scrollY], ["/a", 0], "scrolled to the top");

// 13. The progress bar runs while the request runs, and only then.
await page.route("**/b", async (route) => { await new Promise((r) => setTimeout(r, 700)); await route.continue(); });
await page.click("#to-b");
await page.waitForTimeout(300);
is(await page.evaluate(() => [document.querySelectorAll("#kit-page.kit-navigating").length, getComputedStyle(document.getElementById("kit-page"), "::before").content]), [1, '""'], "progress bar while loading");
await settle();
await page.waitForTimeout(500);
is((await lock()).nav, 0, "progress bar gone");
await page.unroute("**/b");

// 14. A boosted GET answered with an error loads the URL as a whole page: the app's error page with its status.
await page.evaluate(() => { window.__marker = 14; });
await page.click("#to-missing");
await page.waitForURL("**/missing");
await settle();
is(await page.evaluate(() => [location.pathname, window.__marker ?? null, document.querySelector(".page-title")?.textContent, document.title]), ["/missing", null, "Not found", "Not found · Test"], "404: whole error page");
is(statuses["/missing"], 404, "the error page's real status");
is(htmxRequests.filter((r) => r.path === "/missing").map((r) => r.target), ["kit-page"], "after the partial request");
is(await page.evaluate(() => document.querySelectorAll("#htmx-toasts .toast").length), 0, "no error toast for a navigation");

// 15. A 422 in a dialog: swapped like a page, the dialog open again with its message, the URL unchanged.
await page.goto(base + "/dlg");
await settle();
await page.evaluate(() => { window.__marker = 15; });
await page.click("#open-dlg");
await page.waitForSelector("#dlg.show");
await page.fill("#dlg-title", "typed");
await page.click("#dlg-save");
await settle();
await page.waitForFunction(() => document.getElementById("dlg").contains(document.activeElement), null, { timeout: 3000 }).catch(() => {});
s = await lock();
is([s.path, s.marker, s.backdrops, s.open], ["/dlg", 15, 1, true], "422 in a dialog: partial, dialog open, one backdrop");
is(await page.evaluate(() => [document.querySelector("#dlg.show") !== null, document.getElementById("dlg-error")?.textContent, document.getElementById("dlg-title").value, document.getElementById("dlg").contains(document.activeElement)]), [true, "Title missing", "typed", true], "dialog reopened with message, value and focus inside");
is(bodies["/dlg"]?.headers["hx-push-url"], "false", "not pushed");
is(await page.evaluate(() => history.length > 0 && location.pathname), "/dlg", "URL unchanged");

// 16. Another error status on a POST: Setup's toast, what was typed stays, no navigation.
await page.goto(base + "/own");
await settle();
await page.evaluate(() => { window.__marker = 16; });
await page.fill("#note", "mine");
await page.click("#boom-go");
await settle();
is(await page.evaluate(() => [location.pathname, document.getElementById("note")?.value, window.__marker, document.querySelectorAll("#htmx-toasts .toast").length]), ["/own", "mine", 16, 1], "POST 500: toast, input kept");

if (violations.length) fail(`CSP violations: ${violations.join(" | ")}`);
await browser.close();
if (problems.length) {
  console.error(problems.join("\n"));
  process.exit(1);
}
console.log("shell-boost: ok");
