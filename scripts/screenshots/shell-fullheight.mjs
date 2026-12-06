// shell.Props.FullHeight keeps the page within the viewport (#200): on a page with long content in an inner scroll
// container the document does not scroll, the inner container does, at the desktop and on a phone, also compact.
// Usage: node shell-fullheight.mjs http://localhost:8399 [screenshot-dir]
// scripts/reference.sh starts the test app (route /fullheight) and runs it.
import { chromium } from "playwright";

const base = process.argv[2] || "http://localhost:8399";
const shot = process.argv[3];
const browser = await chromium.launch(process.env.CHROMIUM ? { executablePath: process.env.CHROMIUM } : {});
const problems = [];
const fail = (m) => problems.push(m);

for (const [name, width, height] of [["desktop", 1280, 800], ["phone", 390, 844]]) {
  const page = await browser.newPage({ viewport: { width, height } });
  page.on("pageerror", (e) => fail(`${name}: pageerror ${e.message}`));
  await page.goto(base + "/fullheight");
  await page.waitForLoadState("networkidle");
  const check = async (what) => {
    const tag = `${name} ${what}`.trim();
    const d = await page.evaluate(() => ({
      doc: document.scrollingElement.scrollHeight, inner: innerHeight,
      h: document.getElementById("history").scrollHeight, c: document.getElementById("history").clientHeight,
      bottom: document.getElementById("composer").getBoundingClientRect().bottom,
    }));
    if (d.doc > d.inner) fail(`${tag}: document scrolls (${d.doc} > ${d.inner})`);
    if (!(d.h > d.c)) fail(`${tag}: history does not overflow (${d.h} <= ${d.c})`);
    if (d.bottom > d.inner + 1) fail(`${tag}: composer below the viewport (${d.bottom} > ${d.inner})`);
    await page.evaluate(() => { document.getElementById("history").scrollTop = 0; });
    await page.evaluate(() => document.getElementById("history").scrollBy(0, 200));
    if (!((await page.evaluate(() => document.getElementById("history").scrollTop)) > 0)) fail(`${tag}: history does not scroll`);
    await page.mouse.move(width / 2, height / 3);
    await page.mouse.wheel(0, 300);
    if ((await page.evaluate(() => scrollY)) !== 0) fail(`${tag}: window scrolled`);
  };
  await check("");
  if (shot) await page.screenshot({ path: `${shot}/fullheight-${name}.png` });
  if (width > 800) {
    await page.evaluate(() => document.body.classList.add("kit-compact"));
    await check("compact");
    await page.goto(base + "/fullheight?collapsed=1");
    await page.waitForLoadState("networkidle");
    await check("collapsed");
    await page.click("[data-kit-sidebar-toggle]");
    await check("toggled");
  } else {
    await page.click("button[data-bs-target='#sidebar']");
    await page.waitForTimeout(500);
    if (!(await page.evaluate(() => document.getElementById("sidebar").classList.contains("show")))) fail(`${name}: offcanvas did not open`);
    await check("offcanvas open");
    await page.click("#sidebar .btn-close");
    await page.waitForTimeout(500);
    await check("offcanvas closed");
  }
  await page.close();
}
await browser.close();
if (problems.length) { console.error(problems.join("\n")); process.exit(1); }
console.log("shell-fullheight: ok");
