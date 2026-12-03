// htmx under the reference app's strict nonce policy: a list with htmx on (sort, page, Back, Forward) causes no
// CSP violation and shows the right page every time; a swapped response runs the scripts the server nonced for
// it and not those without. Usage: node htmx-nav.mjs http://localhost:8080
// scripts/reference.sh starts the demo and runs it.
import { chromium } from "playwright";

const base = process.argv[2] || "http://localhost:8080";
const browser = await chromium.launch(process.env.CHROMIUM ? { executablePath: process.env.CHROMIUM } : {});
const problems = [];
const fail = (m) => problems.push(m);
const page = await browser.newPage();
const violations = [];
await page.exposeFunction("kitViolation", (d) => violations.push(d));
await page.addInitScript(() => document.addEventListener("securitypolicyviolation", (e) => window.kitViolation(`${e.violatedDirective} ${e.sample || e.blockedURI || ""}`.trim())));
page.on("console", (m) => { if (m.type() === "error" && !/Content Security Policy|Content-Security-Policy/.test(m.text())) fail(`console: ${m.text()}`); });
page.on("pageerror", (e) => fail(`pageerror: ${e.message}`));

const state = () => page.evaluate(() => ({
  url: location.pathname + location.search,
  first: document.querySelector("#kunden tbody tr")?.textContent.replace(/\s+/g, " ").trim().slice(0, 60) ?? "",
  rows: document.querySelectorAll("#kunden tbody tr").length,
  footer: document.querySelector("#kunden .card-footer")?.textContent.replace(/\s+/g, " ").trim() ?? "",
}));
const settle = async (ms = 500, tag = "") => { await page.waitForLoadState("networkidle"); await page.waitForTimeout(ms); };
const same = (a, b, what) => { if (JSON.stringify(a) !== JSON.stringify(b)) fail(`${what}: ${JSON.stringify(a)} != ${JSON.stringify(b)}`); };

await page.goto(base + "/reference/kunden");
await settle();
const s0 = await state();
await page.click('#kunden thead a[href*="sort="] >> nth=0');
await settle();
const s1 = await state();
if (s1.url === s0.url) fail("sort did not change the URL");
await page.click('#kunden .pagination a[href*="page=2"] >> nth=0');
await settle();
const s2 = await state();
if (!s2.url.includes("page=2")) fail(`page 2: ${s2.url}`);
await page.goBack(); await settle();
same(await state(), s1, "Back to the sorted page");
await page.goBack(); await settle();
same(await state(), s0, "Back to the first page");
await page.goForward(); await settle();
same(await state(), s1, "Forward to the sorted page");
await page.goForward(); await settle();
same(await state(), s2, "Forward to page 2");
// Back must not have left a snapshot behind.
if (await page.evaluate(() => Object.keys(sessionStorage).some((k) => k.startsWith("htmx-history-cache")) && sessionStorage.getItem("htmx-history-cache") !== "[]")) fail("htmx kept a history cache in sessionStorage");
if (violations.length) fail(`CSP violations in the list run: ${violations.join(" | ")}`);
violations.length = 0;

// Swapped responses: a script with the response's nonce runs, one without a nonce or with a foreign nonce does not.
await page.route("**/__swap", (route) => {
  const nonce = "resp" + Math.random().toString(36).slice(2, 12);
  route.fulfill({
    status: 200, contentType: "text/html",
    headers: { "Content-Security-Policy": `default-src 'self'; script-src 'nonce-${nonce}'` },
    body: `<p id="swapped">x</p><script nonce="${nonce}">window.kitRanNonced = 1</script><script>window.kitRanPlain = 1</script><script nonce="foreign">window.kitRanForeign = 1</script>`,
  });
});
await page.evaluate(() => { const d = document.createElement("div"); d.id = "swap-target"; document.body.append(d); });
await page.evaluate(() => htmx.ajax("GET", "/__swap", { target: "#swap-target" }));
await page.waitForSelector("#swapped");
await page.waitForTimeout(300);
const ran = await page.evaluate(() => ({ nonced: !!window.kitRanNonced, plain: !!window.kitRanPlain, foreign: !!window.kitRanForeign }));
if (!ran.nonced) fail("the script nonced for the response did not run");
if (ran.plain) fail("a script without a nonce ran");
if (ran.foreign) fail("a script with a foreign nonce ran");
if (violations.length !== 2) fail(`want 2 blocked scripts (no nonce, foreign nonce), got ${violations.length}: ${violations.join(" | ")}`);

await browser.close();
if (problems.length) { console.error(problems.join("\n")); process.exit(1); }
console.log("htmx navigation: ok");
