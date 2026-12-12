// package flowit in a browser, against the demo's /flowit page: the editors build themselves from their start
// documents (nodes, plugins, blueprint pins), a node dragged and saved comes back from the server at its new
// place (the round trip through flowit.ParseForm), the blueprint mode refuses a connection of the wrong type and
// takes a right one, the read-only viewer cannot be changed, an editor swapped in by htmx twice builds once and
// shows no error, 360 px wide the page does not scroll sideways, the dark theme and the Control Room pack apply,
// and nothing violates the Content-Security-Policy: the page is served with a strict one (script-src and
// style-src 'self' and 'nonce-…', no 'unsafe-inline'; the script adds the nonce to each script and style).
// The page loads only Flowit's core script; each editor fetches the plugin files it names from the folder next to the
// core (plugins/<name>.iife.js, same nonce and SRI), the layout button arranges scattered nodes in one undo step, and
// the status plugin shows a run set by a nonced script. Not the bundle, not a plugin no editor asks for. A selected
// edge moves to another handle by its grips or is deleted when dropped on empty canvas; a fixed edge has no grips.
// Routed edges (default-edge-type orthogonal) bend around nodes, export saves SVG, and the blueprint palette opens
// when an edge end is dropped on empty canvas. A flow with a subflow node runs with the runner's resolve: true: the
// subflow comes from el.subflowResolver (fetched from the demo), the engine runs it as a level of its own, the total
// is right, the start level shows its status and only its outputs, and the subflow, opened by a double-click, shows
// the status of its own nodes.
// Nothing is loaded from the network: Tabler and htmx come from examples/reference/static, Flowit from the demo (what
// the demo's own frame fetches from outside is answered empty).
// Usage: node flowit.mjs http://localhost:8080 [screenshot-dir]
// scripts/reference.sh starts the demo and runs it (set CHROMIUM=/path/to/chrome to use an installed Chromium).
import { chromium } from "playwright";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const base = process.argv[2] || "http://localhost:8080";
const shots = process.argv[3];
const here = path.dirname(fileURLToPath(import.meta.url));
const root = path.resolve(here, "../../examples/reference/static");
const browser = await chromium.launch(process.env.CHROMIUM ? { executablePath: process.env.CHROMIUM } : {});
const problems = [];
const check = (ok, m) => { if (!ok) problems.push(m); console.log(`${ok ? "ok  " : "FAIL"} ${m}`); };

const NONCE = "Zmxvd2l0";
const POLICY = `default-src 'self'; script-src 'self' 'nonce-${NONCE}' https://cdn.jsdelivr.net; style-src 'self' 'nonce-${NONCE}' https://cdn.jsdelivr.net; font-src https://cdn.jsdelivr.net data:; img-src * data:; connect-src 'self'`;
const FILES = [
  [/@tabler\/core@[^/]+\/dist\/css\/([^/]+)$/, (m) => `core/css/${m[1]}`],
  [/@tabler\/core@[^/]+\/dist\/js\/([^/]+)$/, (m) => `core/js/${m[1]}`],
  [/@tabler\/icons-webfont@[^/]+\/dist\/fonts\/([^/]+)$/, (m) => `icons/fonts/${m[1]}`],
  [/@tabler\/icons-webfont@[^/]+\/dist\/tabler-icons\.min\.css$/, () => "icons/tabler-icons.min.css"],
  [/htmx\.org@[^/]+\/dist\/htmx\.min\.js$/, () => "npm/htmx.org@2.0.11/dist/htmx.min.js"],
];
const TYPES = { css: "text/css", js: "text/javascript", woff2: "font/woff2" };
const outside = [];

async function context(opts = {}) {
  const ctx = await browser.newContext({ viewport: { width: 1280, height: 900 }, ...opts });
  await ctx.route(/^https?:\/\/(?!127\.0\.0\.1|localhost)/, (route) => {
    const url = route.request().url();
    for (const [re, to] of FILES) {
      const m = url.match(re);
      if (!m) continue;
      const file = path.join(root, to(m));
      if (fs.existsSync(file)) return route.fulfill({ status: 200, contentType: TYPES[file.split(".").pop()] || "application/octet-stream", body: fs.readFileSync(file) });
    }
    outside.push(url);
    return route.fulfill({ status: 200, contentType: url.endsWith(".css") ? "text/css" : url.endsWith(".js") ? "text/javascript" : "image/svg+xml", body: "" });
  });
  // The demo sends no policy: add one, and the nonce to every script and style of the page and of its fragment.
  await ctx.route(/\/flowit(\/swap)?(\?.*)?$/, async (route) => {
    const res = await route.fetch();
    const body = (await res.text()).replace(/<(script|style)\b(?![^>]*\bnonce=)/g, `<$1 nonce="${NONCE}"`);
    return route.fulfill({ response: res, body, headers: { ...res.headers(), "content-security-policy": POLICY, "content-length": String(Buffer.byteLength(body)), "content-encoding": "identity" } });
  });
  return ctx;
}

async function open(ctx, query = "") {
  const page = await ctx.newPage();
  const errors = [];
  const violations = [];
  const loaded = [];
  page.on("response", (r) => loaded.push({ url: r.url(), status: r.status() }));
  await page.exposeFunction("kitViolation", (d) => violations.push(d));
  await page.addInitScript(() => document.addEventListener("securitypolicyviolation", (e) => window.kitViolation(`${e.violatedDirective} ${e.blockedURI} ${e.sample || ""}`.trim())));
  page.on("pageerror", (e) => errors.push(e.message));
  page.on("console", (m) => { if (["error", "warning"].includes(m.type()) && !/Failed to load resource|Content Security Policy|Content-Security-Policy/.test(m.text())) errors.push(`${m.type()}: ${m.text()}`); });
  await page.goto(`${base}/flowit${query}`);
  await page.waitForLoadState("load");
  await page.waitForSelector("#flowit-viewer .flowit-node");
  return { page, errors, violations, loaded };
}

const count = (page, sel) => page.locator(sel).count();
const centre = async (page, sel) => { const b = await page.locator(sel).first().boundingBox(); return { x: b.x + b.width / 2, y: b.y + b.height / 2 }; };
async function drag(page, from, to) {
  const a = await centre(page, from);
  const b = typeof to === "string" ? await centre(page, to) : to;
  await page.mouse.move(a.x, a.y);
  await page.mouse.down();
  await page.mouse.move((a.x + b.x) / 2, (a.y + b.y) / 2, { steps: 6 });
  await page.mouse.move(b.x, b.y, { steps: 6 });
  await page.mouse.up();
}
// The document in an editor (its value property; with a name it is the hidden field a form posts).
const doc = (page, id) => page.evaluate((id) => { const v = document.querySelector(id).value; return typeof v === "string" ? JSON.parse(v) : v; }, id);
const nodeBy = (d, id) => d.nodes.find((n) => n.id === id);
const flowit = (violations) => violations.filter((v) => /script-src|style-src-elem|flowit/i.test(v));

// 1. Desktop, strict policy: set up, plugins, drag, save, round trip.
{
  const ctx = await context();
  const { page, errors, violations } = await open(ctx);
  check((await count(page, "#flowit-flow .flowit-node")) === 4, "the workflow editor is built from its start document: 4 nodes");
  check((await count(page, "#flowit-flow .flowit-edge")) === 3, "... and 3 edges");
  check((await count(page, "#flowit-flow .flowit-controls")) === 1 && (await count(page, "#flowit-blueprint .flowit-minimap")) === 1, "the plugins of the plugins attribute are there (controls, minimap)");
  check((await count(page, "#flowit-blueprint .flowit-bp-pin")) > 8, "the blueprint editor has its pins: the blueprint plugin loaded");
  const heights = await page.evaluate(() => ["#flowit-flow", "#flowit-blueprint", "#flowit-viewer"].map((s) => Math.round(document.querySelector(s).getBoundingClientRect().height)));
  check(heights.join() === "360,420,220", `the height attribute sets the height without a style attribute: ${heights}`);
  check(await page.evaluate(() => document.querySelector("#flowit-flow .flowit").getAttribute("aria-label")) === "Flow editor", "the default aria-label is English on an English page");
  const before = nodeBy(await doc(page, "#flowit-flow"), "received").position;
  await page.evaluate(() => { window.__changes = 0; document.querySelector("#flowit-flow").addEventListener("change", () => window.__changes++); });
  await drag(page, "#flowit-flow .flowit-node[data-id=received] .flowit-node-title", { x: (await centre(page, "#flowit-flow .flowit-node[data-id=received]")).x + 100, y: (await centre(page, "#flowit-flow .flowit-node[data-id=received]")).y + 60 });
  const after = nodeBy(await doc(page, "#flowit-flow"), "received").position;
  check(after.x !== before.x || after.y !== before.y, `dragging a node changes the document in the form field: ${JSON.stringify(before)} -> ${JSON.stringify(after)}`);
  check((await page.evaluate(() => window.__changes)) >= 1, "the editor fires a native change event after the drag");
  await Promise.all([page.waitForURL(/\/flowit/), page.locator("#flowit-form button[type=submit]").click()]);
  await page.waitForSelector("#flowit-flow .flowit-node");
  const note = await page.locator("#flow-notice").textContent();
  check(/4 nodes, 3 edges/.test(note || ""), `the server parsed the document and says so: ${note?.trim()}`);
  const back = nodeBy(await doc(page, "#flowit-flow"), "received").position;
  check(back.x === after.x && back.y === after.y, `the saved position comes back as the start document: ${JSON.stringify(back)}`);
  check((await count(page, "#flowit-blueprint .flowit-node")) === 4, "the other editor is back at its start document");
  const bad = flowit(violations);
  check(bad.length === 0, `no Content-Security-Policy violation by Flowit (${bad.join("; ")})`);
  check(errors.length === 0, `no error or warning in the console (${errors.join("; ")})`);
  await ctx.close();
}

// 1b. Core plus plugins on demand, under the strict policy (nonce, no 'unsafe-inline').
{
  const ctx = await context();
  const { page, errors, violations, loaded } = await open(ctx);
  await page.waitForSelector("#flowit-layout .flowit-node");
  const fl = loaded.filter((r) => /flowit/i.test(r.url) && !/\.(css|woff2?)$/.test(r.url));
  const names = fl.map((r) => r.url.replace(/^.*\/static\/flowit\/v[0-9a-f]+\//, ""));
  check(names.includes("flowit.core.iife.js") && !names.includes("flowit.iife.js"), `the core is loaded, not the bundle (${names.join(", ")})`);
  for (const p of ["controls", "minimap", "history", "layout", "status", "blueprint", "routing", "export", "subflows", "runner", "engine"])
    check(names.includes(`plugins/${p}.iife.js`), `the editors fetched plugins/${p}.iife.js themselves`);
  check(!names.includes("plugins/lod.iife.js") && !names.includes("plugins/format.iife.js"), "a plugin no editor names is not fetched");
  check(fl.every((r) => r.status === 200), "every Flowit file answered 200");
  const urls = fl.map((r) => r.url);
  const core = urls.find((u) => u.endsWith("flowit.core.iife.js"));
  const dir = core.slice(0, core.lastIndexOf("/") + 1);
  check(urls.filter((u) => u.includes("/plugins/")).every((u) => u.startsWith(dir + "plugins/")), `the plugin files come from the versioned folder next to the core (${dir})`);
  const nonced = await page.evaluate(() => { const s = [...document.querySelectorAll("script[src*='/plugins/']")]; return { n: s.length, ok: s.every((e) => e.nonce && e.integrity.startsWith("sha384-")) }; });
  check(nonced.n >= 6 && nonced.ok, `the loaded plugin scripts carry the core's nonce and an integrity hash (${nonced.n} scripts)`);
  check(await page.evaluate(() => [...document.querySelectorAll("flowit-editor")].every((e) => e.getAttribute("aria-busy") !== "true")), "no editor is left busy");
  const bad = flowit(violations);
  check(bad.length === 0, `plugins loaded under the strict policy without a violation (${bad.join("; ")})`);
  check(errors.length === 0, `no error or warning while the plugins loaded (${errors.join("; ")})`);
  await ctx.close();
}

// 1c. Auto layout and status.
{
  const ctx = await context();
  const { page, errors, violations } = await open(ctx);
  await page.waitForSelector("#flowit-layout .flowit-controls");
  const pos = async () => Object.fromEntries((await doc(page, "#flowit-layout")).nodes.map((n) => [n.id, n.position]));
  const before = await pos();
  const btn = page.locator("#flowit-layout .flowit-controls-btn[data-action=layout], #flowit-layout .flowit-controls-btn[aria-label*=rrange], #flowit-layout .flowit-controls-btn[aria-label*=ayout]").first();
  check((await btn.count()) === 1, "the controls show the layout button (PluginOptions showLayout)");
  await btn.click();
  await page.waitForTimeout(600);
  const after = await pos();
  const x = (id) => after[id].x;
  check(JSON.stringify(before) !== JSON.stringify(after), "the layout button moved the nodes");
  check(x("start") < x("check") && x("check") < x("approve") && x("check") < x("reject") && x("approve") < x("done") && x("reject") < x("done"), `the nodes follow their edges from left to right (${Object.entries(after).map(([k, v]) => `${k}:${Math.round(v.x)}`).join(" ")})`);
  check(Math.abs(x("notify") - x("check")) < 1 && after.notify.y > after.check.y, "the layout hint place=below puts Notify right below its parent");
  await page.locator("#flowit-layout .flowit").focus();
  await page.keyboard.press("Control+z");
  await page.waitForTimeout(100);
  check(JSON.stringify(await pos()) === JSON.stringify(before), "one undo step restores all positions");

  await page.locator("#flowit-run").scrollIntoViewIfNeeded();
  await page.locator("#flowit-run").click();
  await page.waitForSelector("#flowit-status [data-flowit-status=running]");
  check(true, "the run script sets a running state through the element's methods");
  await page.waitForSelector("#flowit-status .flowit-node[data-id=ship][data-flowit-status=error]", { timeout: 6000 });
  const st = await page.evaluate(() => ["received", "payment", "ship"].map((id) => document.querySelector(`#flowit-status .flowit-node[data-id=${id}]`).getAttribute("data-flowit-status")));
  check(st.join() === "done,done,error", `the run ends with done, done, error (${st})`);
  if (shots) {
    await page.locator("#flowit-layout").scrollIntoViewIfNeeded();
    await page.screenshot({ path: path.join(shots, "flowit-layout-status-desktop.png") });
  }
  const bad = flowit(violations);
  check(bad.length === 0, `the inline run script and the plugins violate no policy (${bad.join("; ")})`);
  check(errors.length === 0, `no error or warning (${errors.join("; ")})`);
  await ctx.close();
}

// 1d. Reconnect (Flowit 0.3.0): a selected edge has grips at its ends; dragging one to another handle moves the
// edge, dropping it on empty canvas deletes it (ReconnectToEmpty delete), an edge with reconnectable false has
// none, and the document with the moved edge and the flag comes back from the server.
{
  const ctx = await context();
  const { page, errors, violations } = await open(ctx);
  const select = (id) => page.evaluate((id) => document.querySelector("#flowit-flow").flow.setSelection({ edges: [id] }), id);
  const grip = (end) => `#flowit-flow .flowit-reconnect-grip[data-end=${end}] .flowit-reconnect-dot`;
  await select("e1");
  await page.waitForTimeout(100);
  // The overlay keeps its two grips in the DOM and hides them when the selected edge has none.
  const shown = () => page.locator("#flowit-flow .flowit-reconnect-grip .flowit-reconnect-dot").evaluateAll((ds) => ds.filter((d) => d.getBoundingClientRect().width > 0).length);
  check((await shown()) === 0, "an edge with reconnectable false has no grips");
  await select("e2");
  await page.waitForSelector(grip("source"), { state: "visible" });
  check((await shown()) === 2, "a selected edge has a grip at each end");
  await drag(page, grip("source"), "#flowit-flow .flowit-node[data-id=received] .flowit-handle[data-handle=out]");
  let d = await doc(page, "#flowit-flow");
  const e2 = d.edges.find((e) => e.id === "e2");
  check(e2 && e2.source === "received" && e2.target === "ship", `dragging the source grip to another output moves the edge, same id (${e2 && `${e2.source}>${e2.target}`})`);
  await select("e3");
  await page.waitForSelector(grip("target"), { state: "visible" });
  const box = await page.locator("#flowit-flow").boundingBox();
  await drag(page, grip("target"), { x: box.x + 24, y: box.y + 24 });
  d = await doc(page, "#flowit-flow");
  check(!d.edges.some((e) => e.id === "e3") && d.edges.length === 2, `dropping a grip on empty canvas deletes the edge (reconnect-to-empty="delete"): ${d.edges.map((e) => e.id)}`);
  await Promise.all([page.waitForURL(/\/flowit/), page.locator("#flowit-form button[type=submit]").click()]);
  await page.waitForSelector("#flowit-flow .flowit-node");
  const note = await page.locator("#flow-notice").textContent();
  check(/4 nodes, 2 edges/.test(note || ""), `the server parsed the changed edges: ${note?.trim()}`);
  d = await doc(page, "#flowit-flow");
  check(d.edges.find((e) => e.id === "e2")?.source === "received", "the moved edge comes back as the start document");
  check(d.edges.find((e) => e.id === "e1")?.reconnectable === false, "reconnectable false survives the round trip through flowit.ParseForm");
  const bad = flowit(violations);
  check(bad.length === 0, `no Content-Security-Policy violation by Flowit (${bad.join("; ")})`);
  check(errors.length === 0, `no error or warning in the console (${errors.join("; ")})`);
  await ctx.close();
}

// 1e. Routing and export (Flowit 0.4.0 tokens): default-edge-type="orthogonal" draws the edges at right angles,
// the long edge bends around the nodes in between; the export plugin gives the element toSVGString and download,
// and the SVG button saves flow.svg.
{
  const ctx = await context({ acceptDownloads: true });
  const { page, errors, violations } = await open(ctx);
  await page.waitForSelector("#flowit-routing .flowit-node");
  await page.locator("#flowit-routing").scrollIntoViewIfNeeded();
  await page.waitForTimeout(500);
  const paths = await page.evaluate(() => Object.fromEntries([...document.querySelectorAll("#flowit-routing .flowit-edge")].map((e) => [e.dataset.id, e.querySelector(".flowit-edge-path").getAttribute("d")])));
  check(Object.keys(paths).length === 6 && Object.values(paths).every((d) => !/C/.test(d)), `every edge is orthogonal, no bezier curve (${Object.keys(paths).length} edges)`);
  check((paths.r4.match(/L/g) || []).length >= 3, `the edge from Load to Report bends around the nodes between them (${paths.r4})`);
  if (shots) await page.screenshot({ path: path.join(shots, "flowit-routing-desktop.png") });
  const svg = await page.evaluate(() => document.querySelector("#flowit-routing").toSVGString());
  check(typeof svg === "string" && svg.startsWith("<svg") && svg.includes("Report"), "the export plugin draws the graph as SVG with the node titles");
  const [file] = await Promise.all([page.waitForEvent("download"), page.locator("#flowit-export-svg").click()]);
  check(file.suggestedFilename() === "flow.svg", `the SVG button downloads flow.svg (${file.suggestedFilename()})`);
  const bad = flowit(violations);
  check(bad.length === 0, `routing and export violate no policy (${bad.join("; ")})`);
  check(errors.length === 0, `no error or warning (${errors.join("; ")})`);
  await ctx.close();
}

// 1f. The blueprint palette (Props.Palette) with reconnect-to-empty="palette": an edge end dropped on empty canvas
// opens the node search, the picked template becomes a node and takes the dragged end in one step.
{
  const ctx = await context();
  const { page, errors, violations } = await open(ctx);
  await page.locator("#flowit-blueprint").scrollIntoViewIfNeeded();
  await page.evaluate(() => document.querySelector("#flowit-blueprint").flow.setSelection({ edges: ["b4"] }));
  const grip = "#flowit-blueprint .flowit-reconnect-grip[data-end=target] .flowit-reconnect-dot";
  await page.waitForSelector(grip, { state: "visible" });
  const box = await page.locator("#flowit-blueprint").boundingBox();
  await drag(page, grip, { x: box.x + box.width / 2, y: box.y + box.height - 60 });
  const menu = page.locator("#flowit-blueprint .flowit-palette");
  await menu.waitFor({ state: "visible" });
  const titles = await menu.locator(".flowit-palette-title").allTextContents();
  check(titles.includes("Send answer") && titles.includes("Branch"), `the node search shows the palette's templates that take a flow input (${titles.join(", ")})`);
  if (shots) await page.locator("#flowit-blueprint").screenshot({ path: path.join(shots, "flowit-palette-desktop.png") });
  await page.keyboard.type("send");
  await page.keyboard.press("Enter");
  await page.waitForTimeout(200);
  const d = await doc(page, "#flowit-blueprint");
  const b4 = d.edges.find((e) => e.id === "b4");
  const added = d.nodes.find((n) => n.id === b4?.target);
  check(d.nodes.length === 5 && b4 && b4.target !== "send" && added?.data?.title === "Send answer", `the picked template is a new node and the edge now ends there (${b4?.target})`);
  check(b4?.source === "branch" && b4?.targetHandle === "exec", "the edge keeps its fixed end and lands on the matching pin");
  const bad = flowit(violations);
  check(bad.length === 0, `the palette violates no policy (${bad.join("; ")})`);
  check(errors.length === 0, `no error or warning (${errors.join("; ")})`);
  await ctx.close();
}

// 1g. Subflows and the runner with resolve: true (Flowit 0.6.0, RunnerOptions.Resolve): the subflow node's document
// comes from el.subflowResolver (a nonced page script that fetches /flowit/flows/{id}), the browser engine runs it
// as a level of its own. The start level ends done with the right total and holds only its own outputs; opened by a
// double-click, the subflow shows the status and badges of its nodes; the breadcrumb leads back to the start level
// and its status.
{
  const ctx = await context();
  const { page, errors, violations, loaded } = await open(ctx);
  const ed = "#flowit-subflows";
  const node = (id) => `${ed} .flowit-node[data-id=${id}]`;
  const statusOf = (ids) => page.evaluate(({ ed, ids }) => ids.map((id) => document.querySelector(`${ed} .flowit-node[data-id="${id}"]`)?.getAttribute("data-flowit-status") ?? "none"), { ed, ids });
  const badges = (ids) => page.evaluate(({ ed, ids }) => ids.map((id) => document.querySelector(`${ed} .flowit-node[data-id="${id}"] .flowit-status-badge`)?.textContent.trim() ?? ""), { ed, ids });
  await page.locator(ed).scrollIntoViewIfNeeded();
  await page.waitForSelector(`${ed} .flowit-node`);
  check((await count(page, `${ed} .flowit-node`)) === 3 && (await count(page, `${ed} .flowit-edge`)) === 2, "the subflow editor shows its start level: 3 nodes, 2 edges on the subflow node's pins");
  check((await count(page, `${node("vat")}.flowit-subflow, ${node("vat")} .flowit-subflow`)) === 1, "Gross price is drawn as a subflow node (plugin subflows)");
  await page.waitForSelector("#flowit-subflows-run:not([disabled])");
  await page.locator("#flowit-subflows-run").click();
  await page.waitForSelector(`${node("vat")}[data-flowit-status=running]`);
  check(true, "while the inner level runs, the subflow node is running");
  await page.waitForFunction(() => /Total:/.test(document.querySelector("#flowit-subflows-result").textContent), null, { timeout: 6000 });
  const total = (await page.locator("#flowit-subflows-result").textContent()).trim();
  check(total === "Total: 48", `the run returns the total of the subflow: 40 net, 19% tax, rounded (${total})`);
  check((await statusOf(["price", "vat", "total"])).join() === "done,done,done", `the start level ends done on every node (${await statusOf(["price", "vat", "total"])})`);
  check((await statusOf(["price", "vat", "total"])).length === 3 && (await count(page, `${ed} .flowit-node[data-id=tax]`)) === 0, "no node of the inner level shows on the start level");
  const rb = await badges(["price", "total"]);
  check(rb.join() === "40,48", `the output badges of the start level (${rb})`);
  check((await page.evaluate(() => document.querySelector("#flowit-subflows").runState)) === "idle", "the runner is idle after the run");
  const fetched = loaded.filter((r) => r.url.includes("/flowit/flows/"));
  check(fetched.length >= 1 && fetched.every((r) => r.status === 200 && r.url.endsWith("/flowit/flows/gross")), `the runner took the subflow from the page's resolver, which fetched it (${fetched.map((r) => `${r.url.replace(/^.*\/flowit\//, "")} ${r.status}`)})`);
  // Run again and look at the result: the outputs hold only the start level since Flowit 0.6.0.
  const keys = await page.evaluate(() => document.querySelector("#flowit-subflows").run().then((r) => Object.keys(r.outputs).sort()));
  check(keys.join() === "price,total,vat", `el.run()'s outputs hold only the start level (${keys})`);
  // Double-click into the subflow: its nodes show the status of the inner level of the last run.
  await page.locator(`${node("vat")} .flowit-bp-header`).dblclick();
  await page.waitForSelector(`${ed} .flowit-node[data-id=tax]`);
  await page.waitForTimeout(200);
  const levels = await page.evaluate(() => document.querySelector("#flowit-subflows").subflowPath());
  check(levels.join() === "root,gross", `the double-click opens the subflow in the same editor (${levels})`);
  const crumbs = await page.locator(`${ed} .flowit-subflows .breadcrumb-item`).allTextContents();
  check(crumbs.length === 2 && crumbs[1].includes("Gross price"), `the breadcrumb shows the path (${crumbs.map((c) => c.trim()).join(" > ")})`);
  const inner = await statusOf(["net", "tax", "round", "gross"]);
  check(inner.join() === "done,done,done,done", `inside the subflow every node shows done from the run (${inner})`);
  const ib = await badges(["tax", "round"]);
  check(ib.join() === "47.6,48", `... with the badges of the inner level (${ib})`);
  if (shots) await page.locator(ed).screenshot({ path: path.join(shots, "flowit-subflows-desktop.png") });
  await page.locator(`${ed} .flowit-subflows-link`).first().click();
  await page.waitForSelector(node("price"));
  await page.waitForTimeout(200);
  check((await page.evaluate(() => document.querySelector("#flowit-subflows").subflowPath())).join() === "root", "the breadcrumb leads back to the start level");
  check((await statusOf(["price", "vat", "total"])).join() === "done,done,done", "back on the start level, its status is shown again");
  const bad = flowit(violations);
  check(bad.length === 0, `subflows and the runner violate no policy (${bad.join("; ")})`);
  check(errors.length === 0, `no error or warning (${errors.join("; ")})`);
  await ctx.close();
}

// 2. Blueprint: a connection of the wrong type is refused, a right one is made; the viewer is read-only.
{
  const ctx = await context();
  const { page, errors } = await open(ctx);
  const edges = () => count(page, "#flowit-blueprint .flowit-edge");
  const n0 = await edges();
  await page.locator("#flowit-blueprint").scrollIntoViewIfNeeded();
  const pin = (node, handle) => `#flowit-blueprint .flowit-node[data-id=${node}] .flowit-handle[data-handle=${handle}]`;
  await drag(page, pin("start", "message"), pin("branch", "condition"));
  check((await edges()) === n0, `text into a boolean input is refused (${n0} edges)`);
  await drag(page, pin("start", "then"), pin("branch", "condition"));
  check((await edges()) === n0, "flow into a data input is refused");
  await drag(page, pin("branch", "false"), pin("send", "exec"));
  check((await edges()) === n0 + 1, "flow into a flow input is made");
  const d = await doc(page, "#flowit-blueprint");
  check(d.edges.some((e) => e.source === "branch" && e.sourceHandle === "false" && e.target === "send"), "the new edge is in the document");
  // replace-on-max: the text input of "Send answer" is taken by LLM.answer; a new connection from "On request" replaces it.
  await drag(page, pin("start", "message"), pin("send", "text"));
  const d2 = await doc(page, "#flowit-blueprint");
  const into = d2.edges.filter((e) => e.target === "send" && e.targetHandle === "text");
  check(into.length === 1 && into[0].source === "start", "a taken input is replaced by the new connection (replace-on-max)");
  // The viewer: dragging a node moves nothing.
  const v0 = JSON.stringify((await doc(page, "#flowit-viewer")).nodes.map((n) => n.position));
  await drag(page, "#flowit-viewer .flowit-node[data-id=ship] .flowit-node-title", { x: 300, y: 600 });
  const v1 = JSON.stringify((await doc(page, "#flowit-viewer")).nodes.map((n) => n.position));
  check(v0 === v1, "the read-only viewer does not move");
  check(errors.length === 0, `no error or warning in the console (${errors.join("; ")})`);
  await ctx.close();
}

// 3. htmx swaps an editor in twice: one editor each time, built, no error.
{
  const ctx = await context();
  const { page, errors, violations } = await open(ctx);
  for (const round of [1, 2]) {
    await page.locator("#flowit-swap-button").click();
    await page.waitForSelector("#flowit-swap .flowit-node");
    const c = await page.evaluate(() => ({ editors: document.querySelectorAll("#flowit-swap flowit-editor").length, built: document.querySelectorAll("#flowit-swap .flowit").length, nodes: document.querySelectorAll("#flowit-swap .flowit-node").length }));
    check(c.editors === 1 && c.built === 1 && c.nodes === 4, `swap ${round}: one editor, built once, 4 nodes (${JSON.stringify(c)})`);
  }
  check(errors.length === 0, `no error or warning after the swaps (${errors.join("; ")})`);
  check(flowit(violations).length === 0, "no policy violation by the swapped-in editor");
  await ctx.close();
}

// 4. Phone, German, dark, Control Room: layout and looks.
{
  const ctx = await context({ viewport: { width: 360, height: 800 }, hasTouch: true, isMobile: true });
  const { page, errors } = await open(ctx, "?lang=de");
  const m = await page.evaluate(() => ({ sw: document.documentElement.scrollWidth, vw: innerWidth, lang: document.documentElement.lang, label: document.querySelector("#flowit-flow .flowit").getAttribute("aria-label"), w: Math.round(document.querySelector("#flowit-flow").getBoundingClientRect().width) }));
  check(m.sw <= m.vw, `360 px: no sideways scroll (${m.sw} <= ${m.vw}), the editor is ${m.w} px wide`);
  check(m.lang.startsWith("de") && m.label !== "Flow editor", `German page: the editor's label is German too (lang=${m.lang}, "${m.label}")`);
  const controls = await page.evaluate(() => document.querySelector("#flowit-flow .flowit-controls-btn").getAttribute("aria-label"));
  check(!/^Zoom in$/.test(controls), `... and so are Flowit's own texts ("${controls}")`);
  if (shots) {
    await page.locator("#flowit-form").scrollIntoViewIfNeeded();
    await page.screenshot({ path: path.join(shots, "flowit-phone.png") });
  }
  check(errors.length === 0, `no error or warning on the phone (${errors.join("; ")})`);
  await ctx.close();
}
for (const [name, query, file, full] of [["light", "", "flowit-desktop.png", false], ["dark", "?theme=dark", "flowit-dark-desktop.png", false], ["Control Room", "?theme-pack=control-room&theme=dark", "flowit-control-room-desktop.png", false]]) {
  const ctx = await context();
  const { page, errors } = await open(ctx, query);
  const t = await page.evaluate(() => ({ theme: document.documentElement.getAttribute("data-bs-theme"), pack: document.documentElement.getAttribute("data-bs-theme-pack"), bg: getComputedStyle(document.querySelector("#flowit-flow .flowit")).backgroundColor, node: getComputedStyle(document.querySelector("#flowit-flow .flowit-node")).backgroundColor }));
  if (name === "dark") check(t.theme === "dark" && t.bg !== "rgb(246, 248, 251)", `dark: the editor follows the theme (${t.theme}, canvas ${t.bg})`);
  if (name === "Control Room") check(t.pack === "control-room", `Control Room: the pack is set (${t.pack}), canvas ${t.bg}, node ${t.node}`);
  if (name === "light") check(t.theme !== "dark", `light: ${t.theme}, canvas ${t.bg}`);
  if (shots) await page.screenshot({ path: path.join(shots, file), fullPage: full });
  check(errors.length === 0, `${name}: no error or warning (${errors.join("; ")})`);
  await ctx.close();
}
{
  const ctx = await context();
  const { page } = await open(ctx);
  if (shots) {
    await page.locator("#flowit-blueprint").scrollIntoViewIfNeeded();
    await page.locator("#flowit-blueprint").screenshot({ path: path.join(shots, "flowit-blueprint-desktop.png") });
  }
  await ctx.close();
}

// The demo's own frame (brands, charts, fonts) is fetched from outside and answered empty; Flowit never is.
check(!outside.some((u) => /flowit/i.test(u)), "Flowit's files come from the app, nothing of Flowit from outside");
await browser.close();
if (problems.length) {
  console.error(`\n${problems.length} problem(s)`);
  process.exit(1);
}
console.log("\nflowit: all checks passed");
