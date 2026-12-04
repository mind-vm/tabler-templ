// Partial navigation of the shell (shell.Boost) in a browser, on the small test app blocks/shell/testapp with a
// strict nonce policy: a boosted link swaps only #kit-page and pushes the URL, the body attributes, title and side
// panel follow, the sidebar keeps its scroll, an app's own hx-get without hx-target still targets itself, a
// changed frame or data-kit-full-load loads the page whole, a boosted POST with PRG pushes the final URL, and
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
page.on("console", (m) => { if (m.type() === "error" && !/Content Security Policy|status of 422/.test(m.text())) fail(`console: ${m.text()}`); });
page.on("pageerror", (e) => fail(`pageerror: ${e.message}`));
const documents = [];
const htmxRequests = [];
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

if (violations.length) fail(`CSP violations: ${violations.join(" | ")}`);
await browser.close();
if (problems.length) {
  console.error(problems.join("\n"));
  process.exit(1);
}
console.log("shell-boost: ok");
