// The charts view of the MCP App demo (/mcpapp?tool=order_insights, the host simulation): ECharts inlined into
// the resource draws the bar chart (a canvas) in the sandboxed iframe, the donut is inline SVG, numbers follow
// the host's language (German host: 12.400), the chart is started again after every swap without a second
// instance, the view loads nothing from outside, and the buttons speak the right bridge messages: a tool
// call (complete_overdue), a prompt (ui/message) and the model context (ui/update-model-context).
// Start the demo with a bundle that has ECharts:
//   go run ./cmd/static -out $B ./... && go run ./cmd/vendor -out $B chart && go run ./cmd/demo -static $B -addr 0.0.0.0:<port>
// Usage: node mcpapp-charts.mjs http://localhost:<port> [screenshot.png]   (CHROMIUM=<executable> to pick a browser)
import { chromium } from "playwright";

const [base = "http://localhost:8080", shot] = process.argv.slice(2);
const browser = await chromium.launch(process.env.CHROMIUM ? { executablePath: process.env.CHROMIUM } : {});
let failed = false;
const check = (ok, what) => {
  console.log(`${ok ? "ok  " : "FAIL"} ${what}`);
  if (!ok) failed = true;
};
const is = (what, got, want) => check(JSON.stringify(got) === JSON.stringify(want), `${what}${JSON.stringify(got) === JSON.stringify(want) ? "" : `: ${JSON.stringify(got)} != ${JSON.stringify(want)}`}`);
const until = async (fn, what) => {
  for (let i = 0; i < 150; i++) {
    if (await fn().catch(() => false)) return true;
    await new Promise((r) => setTimeout(r, 50));
  }
  check(false, what);
  return false;
};

const page = await browser.newPage({ viewport: { width: 1280, height: 1100 } });
const errors = [];
page.on("pageerror", (e) => errors.push(`pageerror: ${e.message}`));
page.on("console", (m) => { if (m.type() === "error") errors.push(`console: ${m.text()}`); });
// What the sandboxed view fetches itself: nothing (data: and about: are no requests to the network).
const outside = [];
page.on("request", (r) => {
  if (r.frame() !== page.mainFrame() && !/^(data|about|blob):/.test(r.url())) outside.push(r.url());
});
const calls = [];
page.on("request", (r) => { if (r.method() === "POST" && r.url().endsWith("/mcpapp/call")) calls.push(JSON.parse(r.postData())); });

await page.goto(`${base}/mcpapp?tool=order_insights&lang=de`);
const view = page.frameLocator("#view");
const log = (method) => page.locator(`#log li[data-method="${method}"]`);

// The first result is in the server's language; RefreshOnLocale asks again in the host's, German.
await until(async () => (await view.locator("#insights").textContent()).includes("Offene Bestellungen"), "German insights");
await until(() => view.locator("[data-tabler-chart] canvas").count().then((n) => n === 1), "the chart is drawn on a canvas");
is("tool calls so far", calls.map((c) => c.name), ["order_insights", "refresh_insights"]);
is("block types", await view.locator(".assistant-block").evaluateAll((e) => e.map((x) => x.dataset.block)), ["stats", "chart", "table"]);
check((await view.locator("[data-tabler-chart] canvas").evaluate((c) => c.width * c.height)) > 10000, "the canvas has a size");
is("one ECharts instance per chart", await view.locator("[data-tabler-chart]").evaluateAll((els) => els.map((e) => !!e.tablerChart)), [true]);
is("ECharts is inline", await view.locator("body").evaluate(() => typeof window.echarts + typeof window.tablerCharts), "objectobject");

// German numbers: the figures (HTML), the chart's axis, the table and the SVG donut.
check((await view.locator("#insight-stats").textContent()).includes("21.520 €"), "German figure 21.520 €");
const axis = await view.locator("[data-tabler-chart]").evaluate((el) => {
  const o = el.tablerChart.getOption();
  const f = o.yAxis[0].axisLabel.formatter;
  return typeof f === "function" ? f(12400) : String(f).replace("{value}", "12400");
});
check(/12\.400/.test(axis), `the axis writes German numbers (${axis})`);
check((await view.locator(".chart-svg-wrap, [id=chart-insight-status]").first().textContent()).length > 0 && (await view.locator("#chart-insight-status svg").count()) > 0, "the SVG donut is in the view");
check((await view.locator("#insight-table").textContent()).includes("Überfällig"), "German status in the table");
if (shot) await page.screenshot({ path: shot, fullPage: true });

// The prompt button: ui/message, shown in the conversation.
const msgs = await log("ui/message").count();
await view.locator("button", { hasText: "Überfällige erklären" }).click();
await until(async () => (await log("ui/message").count()) === msgs + 1, "ui/message");
check((await page.locator("#chat").textContent()).includes("Erkläre, warum diese Bestellungen überfällig sind"), "the prompt is in the conversation");

// The context button: ui/update-model-context.
await view.locator("button", { hasText: "Dem Assistenten mitteilen" }).click();
await until(async () => (await page.locator("#model-context").textContent()).includes("Der Nutzer sieht die Auswertung"), "model context");
check((await log("ui/update-model-context").count()) >= 1, "ui/update-model-context was sent");

// The tool button: complete_overdue, its result swaps in, the chart starts in the new content once.
const before = calls.length;
const old = await view.locator("[data-tabler-chart]").elementHandle();
await view.locator("button", { hasText: "Überfällige abschließen" }).click();
await until(async () => calls.length === before + 1, "tools/call complete_overdue");
is("the call", calls.at(-1).name, "complete_overdue");
is("the call carries the host's locale", calls.at(-1)._meta?.["io.github.mind-vm/tabler-templ/host"]?.locale, "de-DE");
await until(async () => (await view.locator("#insight-stats").textContent()).includes("0"), "swapped stats");
await until(async () => (await view.locator("[data-tabler-chart] canvas").count()) === 1 && !(await old.evaluate((e) => e.isConnected)), "the chart in the swapped content is drawn");
is("exactly one chart instance after the swap", await view.locator("[data-tabler-chart]").evaluateAll((els) => els.map((e) => !!e.tablerChart)), [true]);
is("overdue is 0", (await view.locator("#insight-stats .col-sm-6").nth(1).textContent()).includes("0"), true);

// The host switches to English: the view asks again, the chart is drawn again with English numbers.
await page.click('[data-lang="en"]');
await until(async () => (await view.locator("#insights").textContent()).includes("Open orders"), "English insights");
await until(() => view.locator("[data-tabler-chart] canvas").count().then((n) => n === 1), "the chart after the language change");
const axisEn = await view.locator("[data-tabler-chart]").evaluate((el) => el.tablerChart.getOption().yAxis[0].axisLabel.formatter(12400));
check(/12,?400/.test(axisEn) && !/12\.400/.test(axisEn), `English numbers after the switch (${axisEn})`);
is("still one instance", await view.locator("[data-tabler-chart]").evaluateAll((els) => els.map((e) => !!e.tablerChart)), [true]);

// Dark theme: the chart is drawn again with the theme's colors (Tabler's own mechanism).
await page.click('[data-theme="dark"]');
await page.waitForTimeout(400);
is("chart survives the theme", await view.locator("[data-tabler-chart] canvas").count(), 1);

is("the view loaded nothing from outside", outside, []);
is("no console errors", errors, []);
await browser.close();
process.exit(failed ? 1 : 0);
