// The color mode shared between apps through a cookie (theme.Script, in assets.Theme), in a browser: the
// ThemeToggle writes the cookie, a second app on another port of the same host (cookies know no ports)
// starts in that mode, ?theme= wins over the cookie and is written to it, a mode only in localStorage
// seeds the cookie, and a link with data-kit-theme-carry appends the current mode to its target.
// Usage: node theme-cookie.mjs http://localhost:8080 http://localhost:8081 (two instances of the demo,
// e.g. go run ./cmd/demo -addr localhost:8080 and -addr localhost:8081).
import { chromium } from "playwright";

const [a, b] = [process.argv[2] || "http://localhost:8080", process.argv[3] || "http://localhost:8081"];
const browser = await chromium.launch(process.env.CHROMIUM ? { executablePath: process.env.CHROMIUM } : {});
const problems = [];
const is = (got, want, what) => { if (JSON.stringify(got) !== JSON.stringify(want)) problems.push(`${what}: ${JSON.stringify(got)} != ${JSON.stringify(want)}`); };
const mode = (p) => p.evaluate(() => document.documentElement.getAttribute("data-bs-theme"));
const cookie = async (ctx) => (await ctx.cookies()).find((c) => c.name === "tabler-theme")?.value ?? null;

const ctx = await browser.newContext();
const p1 = await ctx.newPage();
p1.on("pageerror", (e) => problems.push(`pageerror: ${e.message}`));
await p1.goto(a + "/", { waitUntil: "networkidle" });
is(await cookie(ctx), null, "no cookie without a choice");

// 1. A click on the toggle writes the cookie.
await p1.locator('a[data-kit-theme="dark"]').first().click({ force: true });
is(await mode(p1), "dark", "toggle applies dark");
is(await cookie(ctx), "dark", "toggle writes the cookie");

// 2. Another origin (port) of the same host starts in dark, with nothing in its localStorage.
const p2 = await ctx.newPage();
await p2.goto(b + "/", { waitUntil: "networkidle" });
is(await mode(p2), "dark", "second app takes the cookie");
is(await p2.evaluate(() => localStorage.getItem("tabler-theme")), "dark", "cookie goes to localStorage");

// 3. ?theme= wins over the cookie and is written to it.
await p2.goto(b + "/?theme=light", { waitUntil: "networkidle" });
is(await mode(p2), "light", "?theme= wins");
is(await cookie(ctx), "light", "?theme= is written to the cookie");
await p1.reload({ waitUntil: "networkidle" });
is(await mode(p1), "light", "first app follows after reload");

// 4. auto is kept and follows the browser's preference.
await p1.emulateMedia({ colorScheme: "dark" });
await p1.goto(a + "/?theme=auto", { waitUntil: "networkidle" });
is(await cookie(ctx), "auto", "auto in the cookie");
is(await mode(p1), "dark", "auto follows prefers-color-scheme");

// 5. A mode only in localStorage seeds the cookie.
const ctx2 = await browser.newContext();
const p3 = await ctx2.newPage();
await p3.addInitScript(() => { if (!sessionStorage.getItem("seeded")) { localStorage.setItem("tabler-theme", "dark"); sessionStorage.setItem("seeded", "1"); } });
await p3.goto(a + "/", { waitUntil: "networkidle" });
is(await cookie(ctx2), "dark", "localStorage seeds the cookie");

// 6. A carry link gets the current mode, keeping its query.
await p3.evaluate(() => {
  const l = document.createElement("a");
  l.id = "carry"; l.href = "http://127.0.0.1:9/x?y=1"; l.setAttribute("data-kit-theme-carry", ""); l.textContent = "carry";
  document.body.append(l);
  document.addEventListener("click", (e) => { if (e.target === l) e.preventDefault(); }); // stay on the page
});
await p3.locator("#carry").dispatchEvent("click");
const href = new URL(await p3.locator("#carry").getAttribute("href"));
is([href.searchParams.get("theme"), href.searchParams.get("y")], ["dark", "1"], "carry link");

await browser.close();
if (problems.length) { console.error(problems.join("\n")); process.exit(1); }
console.log("theme-cookie: ok");
