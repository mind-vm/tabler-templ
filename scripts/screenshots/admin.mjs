// Browser check and screenshots of Kontor (examples/admin) at the desktop (1280 px) and on a phone (390 px),
// in German and English, into the folder given (examples/admin/docs/screenshots). It fails when a page scrolls
// sideways, logs an error in the browser, breaks the Content-Security-Policy or loads anything from outside.
// Usage: node admin.mjs http://127.0.0.1:8390 ../../examples/admin/docs/screenshots
// scripts/admin.sh starts the app on a throwaway database with a fixed -today and runs it.
// The list of pages grows with the pull requests of the plan (#214): add each new page here.
import { chromium } from "playwright";
import { mkdir } from "node:fs/promises";
import { join } from "node:path";

const [base = "http://127.0.0.1:8390", out = "../../examples/admin/docs/screenshots"] = process.argv.slice(2);

// name, path, expected status, whether to keep a picture (only German is kept).
const pages = [
  ["frame", "/orders", 200],
  ["dashboard", "/", 200],
  ["error-404", "/gibt-es-nicht", 404],
];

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
  for (const [size, options] of sizes) {
    const context = await browser.newContext({ ...options, locale: lang });
    for (const [name, path, status] of pages) {
      const label = `${short} ${size} ${name}`;
      const page = await context.newPage();
      page.on("console", (m) => { if (m.type() === "error" && !/status of (404|403|422)/.test(m.text())) problems.push(`${label}: console: ${m.text()}`); });
      page.on("pageerror", (e) => problems.push(`${label}: ${e.message}`));
      page.on("request", (r) => { if (!r.url().startsWith(origin) && !r.url().startsWith("data:")) problems.push(`${label}: loads from outside: ${r.url()}`); });
      await page.exposeFunction("kontorCSPViolation", (d) => problems.push(`${label}: CSP violation: ${d}`));
      await page.addInitScript(() => document.addEventListener("securitypolicyviolation", (e) => window.kontorCSPViolation(`${e.violatedDirective} blocked ${e.blockedURI || "inline"} ${e.sample || ""}`.trim())));
      const res = await page.goto(base + path, { waitUntil: "networkidle" });
      if (res.status() !== status) problems.push(`${label}: status ${res.status()}, want ${status}`);
      await page.evaluate(() => document.fonts.ready);
      const lang_ = await page.evaluate(() => document.documentElement.lang);
      if (!lang_.startsWith(short)) problems.push(`${label}: <html lang="${lang_}">`);
      const wide = await page.evaluate(() => {
        const d = document.documentElement;
        return d.scrollWidth > d.clientWidth + 1 ? `${d.scrollWidth} > ${d.clientWidth}` : "";
      });
      if (wide) problems.push(`${label}: scrolls sideways (${wide})`);
      if (short === "de") await page.screenshot({ path: join(out, `${name}-${size}.png`), fullPage: false });
      console.log(label + (wide ? " WIDE" : ""));
      await page.close();
    }
    await context.close();
  }
}
await browser.close();
if (problems.length) {
  console.error("\n" + problems.join("\n"));
  process.exit(1);
}
