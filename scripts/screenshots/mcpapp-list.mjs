// The order list of the MCP App demo (/mcpapp, the host simulation) with listpage in MCP mode: sorting, paging,
// search, the page size, the filter, a row's button and the bulk bar all go through tools/call (the host's
// protocol log and the demo's /mcpapp/call), never through navigation or htmx, and the German host gets
// German texts. Usage: node mcpapp-list.mjs http://localhost:8080   (set CHROMIUM for an installed Chromium)
import { chromium } from "playwright";

const base = process.argv[2] || "http://localhost:8080";
const browser = await chromium.launch(process.env.CHROMIUM ? { executablePath: process.env.CHROMIUM } : {});
const problems = [];
const fail = (m) => problems.push(m);
const page = await browser.newPage({ viewport: { width: 1900, height: 1200 } });
page.on("pageerror", (e) => fail(`pageerror: ${e.message}`));
page.on("console", (m) => { if (m.type() === "error") fail(`console: ${m.text()}`); });

// What the host sends to the server: every tools/call of the view arrives here.
const calls = [];
page.on("request", (r) => { if (r.method() === "POST" && r.url().endsWith("/mcpapp/call")) calls.push(JSON.parse(r.postData())); });
const frame = page.frameLocator("#view");
const navigations = [];
page.on("framenavigated", (f) => { if (f !== page.mainFrame()) navigations.push(f.url()); });

const ids = () => frame.locator("#orders tbody tr").evaluateAll((trs) => trs.map((tr) => tr.id.replace("order-", "")));
const next = async (what, act) => {
  const before = calls.length;
  await act();
  for (let i = 0; i < 50 && calls.length === before; i++) await page.waitForTimeout(100);
  await page.waitForTimeout(400);
  if (calls.length === before) { fail(`${what}: no tools/call`); return null; }
  if (calls.length > before + 1) fail(`${what}: ${calls.length - before} calls`);
  return calls[calls.length - 1];
};
const is = (what, got, want) => { if (JSON.stringify(got) !== JSON.stringify(want)) fail(`${what}: ${JSON.stringify(got)} != ${JSON.stringify(want)}`); };

await page.goto(base + "/mcpapp");
await frame.locator("#orders tbody tr").first().waitFor();
await page.waitForTimeout(800);
is("first page by due", await ids(), ["A-1001", "A-1002", "A-1003", "A-1004", "A-1005"]);
// The first result carries no host language: the view asks again once it has it (RefreshOnLocale).
calls.length = 0;

// Sorting: the amount column starts descending.
let c = await next("sort", () => frame.locator("#orders thead a", { hasText: "Amount" }).click());
is("sort call", c && [c.name, c.arguments.sort], ["list_orders", "-amount"]);
is("sorted rows", await ids(), ["A-1008", "A-1005", "A-1009", "A-1001", "A-1006"]);
is("aria-sort", await frame.locator("#orders thead th[aria-sort]").getAttribute("aria-sort"), "descending");

// Paging keeps the sort.
c = await next("page", () => frame.locator("#orders .pagination a", { hasText: /^2$/ }).click());
is("page call", c && [c.name, c.arguments.sort, c.arguments.page], ["list_orders", "-amount", 2]);
is("page 2 rows", await ids(), ["A-1010", "A-1004", "A-1012", "A-1002", "A-1003"]);

// Search starts over on page 1 and keeps the sort.
await frame.locator("#orders input[type=search]").fill("banner");
c = await next("search", () => frame.locator("#orders input[type=search]").press("Enter"));
is("search call", c && [c.arguments.query, c.arguments.sort, c.arguments.page], ["banner", "-amount", undefined]);
is("search rows", await ids(), ["A-1006", "A-1012", "A-1002"]);

// The filter submits on change (the script lives in the resource's page); Reset takes search and filter away.
c = await next("filter", () => frame.locator("#orders select[name=status]").selectOption("overdue"));
is("filter call", c && [c.arguments.query, c.arguments.status], ["banner", "overdue"]);
is("filter rows", await ids(), ["A-1002"]);
c = await next("reset", () => frame.locator("#orders form[role=search] >> text=Reset").click());
is("reset call", c && [c.arguments.query, c.arguments.status, c.arguments.sort], [undefined, undefined, "-amount"]);

// The page size.
c = await next("size", () => frame.locator("#orders select[name=size]").selectOption("10"));
is("size call", c && [c.arguments.size, c.arguments.sort], ["10", "-amount"]);
is("size rows", (await ids()).length, 10);
await next("size back", () => frame.locator("#orders select[name=size]").selectOption("5"));

// Selection: the count and the buttons follow the ticks, also after a swap; the bulk bar calls its tool.
const bar = frame.locator("#bulk");
is("bulk buttons disabled", await bar.locator("button[type=submit]").first().isDisabled(), true);
await frame.locator("#orders tbody input[data-kit-select-row]").nth(0).check();
await frame.locator("#orders tbody input[data-kit-select-row]").nth(1).check();
is("selected count", (await bar.locator("[data-kit-bulk-count]").textContent()).trim(), "2 of 5 selected");
is("bulk buttons enabled", await bar.locator("button[type=submit]").first().isDisabled(), false);
const picked = await frame.locator("#orders tbody input[data-kit-select-row]:checked").evaluateAll((e) => e.map((x) => x.value));
c = await next("bulk", () => bar.locator("button[name=action][value=done]").click());
is("bulk call", c && [c.name, c.arguments.action, c.arguments.id, c.arguments.sort], ["bulk_orders", "done", picked, "-amount"]);
is("bulk rows done", await frame.locator("#orders tbody tr").evaluateAll((trs, p) => trs.filter((tr) => p.includes(tr.id.replace("order-", ""))).map((tr) => /done/.test(tr.textContent)), picked), [true, true]);
is("selection cleared", (await bar.locator("[data-kit-bulk-count]").textContent()).trim(), "None of 5 selected");
is("bulk buttons disabled again", await bar.locator("button[type=submit]").first().isDisabled(), true);

// A row's button.
const open = frame.locator("#orders tbody button", { hasText: "Done" }).first();
const row = await open.evaluate((b) => b.closest("tr").id.replace("order-", ""));
c = await next("row button", () => open.click());
is("row call", c && [c.name, c.arguments.id, c.arguments.sort], ["complete_order", row, "-amount"]);

await page.screenshot({ path: process.env.SHOT || "/dev/null" }).catch(() => {});

// German host: the list is asked again in German and every control keeps working.
c = await next("language", () => page.click('[data-lang="de"]'));
is("refresh call", c && c.name, "refresh_orders");
const heads = (await frame.locator("#orders thead th").allTextContents()).join("|");
for (const w of ["Bestellung", "Kunde", "Betrag", "Fällig"]) if (!heads.includes(w)) fail(`German header ${w} missing in ${heads}`);
c = await next("German sort", () => frame.locator("#orders thead a", { hasText: "Kunde" }).click());
is("German call carries the host's locale", c && c._meta && c._meta["io.github.mind-vm/tabler-templ/host"].locale, "de-DE");
is("German footer", /von 12/.test(await frame.locator("#orders .kit-list-footer").textContent()), true);
is("German search", await frame.locator("#orders input[type=search]").getAttribute("placeholder"), "Suchen …");

// A destructive bulk action asks first, inline (the sandbox has no dialogs): the first click calls no tool,
// Cancel and Escape put the actions back, and only "Ja" calls the tool, once.
const victim = await frame.locator("#orders tbody input[data-kit-select-row]").first().evaluate((e) => e.value);
await frame.locator("#orders tbody input[data-kit-select-row]").first().check();
const del = bar.locator("button[name=action][value=delete]");
const before = calls.length;
await del.click();
await page.waitForTimeout(500);
is("first click calls no tool", calls.length, before);
const ask = frame.locator("[data-kit-mcp-ask]");
is("question shown", (await ask.textContent()).includes("Die ausgewählten Bestellungen löschen?"), true);
is("Yes and Cancel in German", (await ask.locator("button").allTextContents()), ["Ja", "Abbrechen"]);
is("actions hidden while asking", await del.isHidden(), true);
await ask.locator("[data-kit-mcp-no]").click();
is("Cancel restores", [await ask.count(), await del.isVisible()], [0, true]);
await del.click();
await page.keyboard.press("Escape");
is("Escape restores", [await ask.count(), await del.isVisible()], [0, true]);
await del.click();
c = await next("confirmed delete", () => ask.locator("[data-kit-mcp-yes]").click());
is("delete call", c && [c.name, c.arguments.action, c.arguments.id], ["bulk_orders", "delete", victim]);
is("exactly one call after the questions", calls.length, before + 1);
is("order deleted", (await ids()).includes(victim), false);

// Not once did the view navigate, load htmx or leave a page's worth of hx attributes behind.
is("no navigations", navigations.filter((u) => u !== "about:srcdoc" && u !== "about:blank"), []);
is("no htmx", await frame.locator("[hx-get],[hx-post],[hx-boost]").count(), 0);
const log = await page.locator("#log li").evaluateAll((l) => l.map((x) => x.dataset.method));
if (log.filter((m) => m === "tools/call").length < 10) fail(`protocol log shows ${log.filter((m) => m === "tools/call").length} tools/call`);

await browser.close();
if (problems.length) { console.error(problems.map((p) => "FAIL " + p).join("\n")); process.exit(1); }
console.log(`mcpapp list ok: ${calls.length} tools/call, no navigation`);
