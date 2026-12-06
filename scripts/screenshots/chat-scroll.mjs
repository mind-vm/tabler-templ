// chat.ScrollAnchor (#190): a history follows appended and growing content only while the reader is at its end; scrolled
// up it stays where it is and shows the labelled "Scroll to latest" button with a dot; Tab reaches the button, Enter
// scrolls to the end and the history follows again. In a scroll area ("/chat") and in the window ("/chatwindow"), and in a scrollable card body that has no height of its own, where the window scrolls ("/chatcard"), at the
// desktop and on a phone, without a CSP violation and without a second listener after another htmx settle.
// Usage: node chat-scroll.mjs http://localhost:8399 [screenshot-dir]
// scripts/reference.sh starts the test app (blocks/shell/testapp) and runs it.
import { chromium } from "playwright";

const base = process.argv[2] || "http://localhost:8399";
const shot = process.argv[3];
const browser = await chromium.launch(process.env.CHROMIUM ? { executablePath: process.env.CHROMIUM } : {});
const problems = [];
const fail = (m) => problems.push(m);
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

const run = async (variant, path, win, name, width, height, reducedMotion) => {
  const tag = `${variant} ${name}${reducedMotion ? " reduced-motion" : ""}`;
  if (process.env.ONLY && !tag.includes(process.env.ONLY)) return;
  const ctx = await browser.newContext({ viewport: { width, height }, reducedMotion: reducedMotion ? "reduce" : "no-preference" });
  const page = await ctx.newPage();
  const violations = [];
  await page.exposeFunction("kitViolation", (m) => violations.push(m));
  await page.addInitScript(() => {
    document.addEventListener("securitypolicyviolation", (e) => window.kitViolation(`${e.violatedDirective} ${e.sample || e.blockedURI || ""}`.trim()));
    // The smooth scrolls the anchor starts: a doubled listener would start two.
    window.__smooth = 0;
    for (const o of [Element.prototype, window]) {
      const f = o.scrollTo;
      o.scrollTo = function (a) { if (a && a.behavior === "smooth") window.__smooth++; return f.apply(this, arguments); };
    }
  });
  page.on("pageerror", (e) => fail(`${tag}: pageerror ${e.message}`));
  await page.goto(base + path);
  await page.waitForLoadState("networkidle");

  const pos = () => page.evaluate((win) => {
    const s = win ? document.scrollingElement : document.getElementById("history");
    return { top: s.scrollTop, dist: s.scrollHeight - s.clientHeight - s.scrollTop, h: s.scrollHeight, client: s.clientHeight };
  }, win);
  const until = async (what, test, ms = 3000) => {
    for (const t = Date.now(); Date.now() - t < ms; await sleep(50)) if (test(await pos())) return true;
    fail(`${tag}: ${what} (${JSON.stringify(await pos())})`);
    return false;
  };
  const button = page.locator(".kit-scroll-anchor-button");
  const dot = page.locator(".kit-scroll-anchor-dot");
  const click = (id) => page.evaluate((id) => document.getElementById(id).click(), id);

  // 1. Starts at the bottom, no button.
  if (variant === "card") {
    const c = await page.evaluate(() => { const h = document.getElementById("history"); return { own: h.scrollHeight - h.clientHeight, win: document.scrollingElement.scrollHeight - innerHeight }; });
    if (c.own > 1 || c.win < 200) fail(`${tag}: the card body is not unconstrained (${JSON.stringify(c)})`);
  }
  const p0 = await pos();
  if (!(p0.h > p0.client + 200)) fail(`${tag}: the history does not overflow (${JSON.stringify(p0)})`);
  if (p0.dist > 1) fail(`${tag}: does not start at the bottom (${JSON.stringify(p0)})`);
  if (await button.isVisible()) fail(`${tag}: button visible at the bottom`);

  // 2. At the bottom it follows an append and a growing last message.
  await click("append");
  await until("does not follow an appended message", (p) => p.h > p0.h && p.dist <= 1);
  for (let i = 0; i < 6; i++) {
    await click("grow");
    await sleep(60);
  }
  await until("does not follow a growing last message", (p) => p.dist <= 1);
  if (await button.isVisible()) fail(`${tag}: button visible while following`);

  // 3. Scrolled up it stays; the button shows, with the dot once content arrived.
  await page.mouse.move(width / 2, height / 3);
  await page.mouse.wheel(0, -1500);
  await until("did not scroll up", (p) => p.dist > 400);
  await button.waitFor({ state: "visible", timeout: 3000 }).catch(() => fail(`${tag}: no button when scrolled up`));
  if (await dot.isVisible()) fail(`${tag}: dot before new content`);
  const away = await pos();
  await click("append");
  await click("grow");
  await sleep(300);
  const after = await pos();
  if (Math.abs(after.top - away.top) > 1) fail(`${tag}: moved while scrolled up (${away.top} -> ${after.top})`);
  if (!(after.h > away.h)) fail(`${tag}: nothing arrived`);
  if (!(await dot.isVisible())) fail(`${tag}: no dot for new content`);
  const label = ((await button.textContent()) || "").trim();
  if (label !== "Scroll to latest") fail(`${tag}: button text ${JSON.stringify(label)}`);
  const box = await button.boundingBox();
  const scrollBox = await page.evaluate((win) => {
    const r = win ? { top: 0, bottom: innerHeight } : document.getElementById("history").getBoundingClientRect();
    const c = document.getElementById("composer").getBoundingClientRect();
    return { top: Math.max(0, r.top), bottom: Math.min(innerHeight, r.bottom), composerTop: c.top, win };
  }, win);
  if (!box || box.y < scrollBox.top || box.y + box.height > scrollBox.bottom + 1 || box.x < 0 || box.x + box.width > width) fail(`${tag}: button outside the scroll area ${JSON.stringify({ box, scrollBox })}`);
  if (box && win && box.y + box.height > scrollBox.composerTop + 1) fail(`${tag}: button covers the composer ${JSON.stringify({ box, scrollBox })}`);
  if (shot && !reducedMotion) await page.screenshot({ path: `${shot}/chat-scroll-${variant}-${name}.png` });

  // Another htmx settle must not add a second set of listeners.
  await page.evaluate(() => document.body.dispatchEvent(new CustomEvent("htmx:afterSettle", { bubbles: true, detail: { elt: document.body } })));

  // 4. Tab reaches the button; Enter scrolls to the end smoothly (instantly when motion is reduced) and it follows again.
  await page.focus("#append");
  await page.keyboard.press("Shift+Tab");
  const focused = await page.evaluate(() => document.activeElement.className);
  if (!focused.includes("kit-scroll-anchor-button")) fail(`${tag}: Shift+Tab from the composer does not reach the button (${focused})`);
  const still = await pos();
  if (Math.abs(still.top - after.top) > 1) fail(`${tag}: focusing the button scrolled (${after.top} -> ${still.top})`);
  await page.evaluate(() => (window.__smooth = 0));
  await page.keyboard.press("Enter");
  if (reducedMotion) {
    if ((await pos()).dist > 1) fail(`${tag}: reduced motion: not at the end at once`);
  }
  await until("Enter does not scroll to the end", (p) => p.dist <= 1, 5000);
  const smooth = await page.evaluate(() => window.__smooth);
  if (smooth !== (reducedMotion ? 0 : 1)) fail(`${tag}: ${smooth} smooth scrolls for one Enter, want ${reducedMotion ? 0 : 1}`);
  await button.waitFor({ state: "hidden", timeout: 3000 }).catch(() => fail(`${tag}: button stays after scrolling to the end`));
  const h1 = (await pos()).h;
  await click("append");
  await click("grow");
  await until("does not follow again after the button", (p) => p.h > h1 && p.dist <= 1);

  if (violations.length) fail(`${tag}: CSP violations: ${violations.join(" | ")}`);
  await ctx.close();
};

for (const [variant, path, win] of [["element", "/chat", false], ["window", "/chatwindow", true], ["card", "/chatcard", true]]) {
  for (const [name, w, h] of [["desktop", 1280, 800], ["phone", 390, 844]]) await run(variant, path, win, name, w, h, false);
  await run(variant, path, win, "desktop", 1280, 800, true);
}
await browser.close();
if (problems.length) { console.error(problems.join("\n")); process.exit(1); }
console.log("chat-scroll: ok");
