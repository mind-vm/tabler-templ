// examples/flowrun in a browser: Flowit's editor runs its flow in Flowit's Go engine on the server (runner, SSE with
// startUrl, the back channel POST /runs/{runId}/{cmd}). Under the app's own Content-Security-Policy (nonce, no
// 'unsafe-inline' for scripts): a run shows every node done and the result, Stop ends a run while "Wait" works,
// Step runs one node at a time and Run continues, a divisor of 0 fails the run with Divide in error and Result
// skipped, a saved flow comes back from the server, 390 px wide nothing scrolls sideways. The subflow "Times seven"
// runs on the server too: the runner (resolve) sends its document along as flow.flows, the engine runs it as a
// level of its own, and opened by a double-click it shows the status of its nodes; a subflow edited in the page
// runs as edited. No browser error, no policy violation, nothing from outside.
// Usage: node flowrun.mjs http://127.0.0.1:8396 [screenshot-dir]   (scripts/flowrun.sh starts the app and runs it)
import { chromium } from "playwright";
import fs from "node:fs";
import path from "node:path";

const base = process.argv[2] || "http://127.0.0.1:8396";
const shots = process.argv[3];
if (shots) fs.mkdirSync(shots, { recursive: true });
const browser = await chromium.launch(process.env.CHROMIUM ? { executablePath: process.env.CHROMIUM } : {});
const problems = [];
const check = (ok, m) => { if (!ok) problems.push(m); console.log(`${ok ? "ok  " : "FAIL"} ${m}`); };
const outside = [];

async function open(viewport = { width: 1280, height: 900 }) {
  const ctx = await browser.newContext({ viewport, deviceScaleFactor: shots ? 2 : 1 });
  await ctx.route(/^https?:\/\/(?!127\.0\.0\.1|localhost)/, (route) => { outside.push(route.request().url()); return route.abort(); });
  const page = await ctx.newPage();
  const errors = [];
  const violations = [];
  await page.exposeFunction("kitViolation", (d) => violations.push(d));
  await page.addInitScript(() => document.addEventListener("securitypolicyviolation", (e) => window.kitViolation(`${e.violatedDirective} ${e.blockedURI}`)));
  page.on("pageerror", (e) => errors.push(e.message));
  page.on("console", (m) => { if (["error", "warning"].includes(m.type())) errors.push(`${m.type()}: ${m.text()}`); });
  await page.goto(base + "/");
  await page.waitForSelector("#flow .flowit-node[data-id=result]");
  await page.waitForFunction(() => !document.querySelector("#flow").hasAttribute("aria-busy"));
  return { ctx, page, errors, violations };
}

const statuses = (page) => page.evaluate(() => Object.fromEntries([...document.querySelectorAll("#flow .flowit-node")].map((n) => [n.dataset.id, n.getAttribute("data-flowit-status") || ""])));
const text = (page, sel) => page.locator(sel).textContent().then((t) => (t || "").trim());
const idle = (page) => page.waitForFunction(() => document.querySelector("#run-state").textContent === "idle" && !!document.querySelector("#run-result").textContent, null, { timeout: 15000 });

// Start flow: the reset form puts it back, so the checks do not depend on an earlier run of this script.
{
  const { ctx, page } = await open();
  await Promise.all([page.waitForNavigation(), page.locator("#reset-form").evaluate((f) => f.requestSubmit())]);
  await ctx.close();
}

// 1. Run: every node done, the result, the state back to idle.
{
  const { ctx, page, errors, violations } = await open();
  check((await page.locator("#flow .flowit-node").count()) === 7, "the editor shows the start flow: 7 nodes");
  await page.locator("#run-run").click();
  await page.waitForSelector("#flow .flowit-node[data-id=wait][data-flowit-status=running]");
  check((await text(page, "#run-state")) === "running", "while it runs the badge says running");
  await idle(page);
  const st = await statuses(page);
  check(Object.values(st).every((s) => s === "done"), `every node ends done (${JSON.stringify(st)})`);
  check((await text(page, "#run-result")) === "Result: 35", `the result comes from the server's engine: ${await text(page, "#run-result")}`);
  if (shots) await page.screenshot({ path: path.join(shots, "flowrun-desktop.png") });
  check(violations.length === 0, `no Content-Security-Policy violation (${violations.join("; ")})`);
  check(errors.length === 0, `no error or warning in the console (${errors.join("; ")})`);
  await ctx.close();
}

// 1b. The subflow "Times seven" on the server: the run's POST carries its document in flow.flows (the page's
// resolver fetched it from GET /flows/times-seven), the subflow node runs and ends done, and opened by a
// double-click the inner level shows its nodes done with Multiply's badge; the breadcrumb leads back. A subflow
// edited in the page (times 8) runs as edited: the server runs what the runner sends.
{
  const { ctx, page, errors, violations } = await open();
  const node = (id) => `#flow .flowit-node[data-id=${id}]`;
  const posted = [];
  const fetched = [];
  page.on("request", (r) => { if (r.method() === "POST" && /\/runs\/$/.test(r.url())) posted.push(JSON.parse(r.postData() || "{}")); });
  page.on("response", (r) => { if (/\/flows\//.test(r.url())) fetched.push(`${r.url().replace(/^.*\/flows\//, "")} ${r.status()}`); });
  check((await page.locator(`${node("times")}.flowit-subflow, ${node("times")} .flowit-subflow`).count()) === 1, "Times seven is drawn as a subflow node (plugin subflows)");
  check((await page.locator("#flow .flowit-edge").count()) === 6, "the subflow node's pins carry their edges");
  await page.locator("#run-run").click();
  await idle(page);
  check((await text(page, "#run-result")) === "Result: 35", `the run through the subflow ends with the result: ${await text(page, "#run-result")}`);
  const flows = posted[0]?.flow?.flows || {};
  check(Object.keys(flows).join() === "times-seven" && flows["times-seven"].nodes.some((n) => n.id === "multiply"), `the runner sends the subflow along as flow.flows (${Object.keys(flows)})`);
  check(fetched.length >= 1 && fetched.every((f) => f === "times-seven 200"), `the page's resolver fetched the subflow (${fetched})`);
  const st = await statuses(page);
  check(st.times === "done" && !("multiply" in st), `the start level shows the subflow node done, not its inner nodes (${JSON.stringify(st)})`);
  await page.locator(`${node("times")} .flowit-bp-header`).dblclick();
  await page.waitForSelector(node("multiply"));
  await page.waitForTimeout(200);
  const levels = await page.evaluate(() => document.querySelector("#flow").subflowPath());
  check(levels.join() === "root,times-seven", `the double-click opens the subflow in the same editor (${levels})`);
  const crumbs = await page.locator("#flow .flowit-subflows .breadcrumb-item").allTextContents();
  check(crumbs.length === 2 && crumbs[1].includes("Times seven"), `the breadcrumb shows the path (${crumbs.map((c) => c.trim()).join(" > ")})`);
  const inner = await statuses(page);
  check(["value", "multiply", "product"].every((id) => inner[id] === "done"), `inside the subflow every node shows done from the server's run (${JSON.stringify(inner)})`);
  const badge = await page.locator(`${node("multiply")} .flowit-status-badge`).textContent().catch(() => "");
  check((badge || "").trim() === "70", `... with Multiply's badge from the inner level (${badge})`);
  if (shots) await page.screenshot({ path: path.join(shots, "flowrun-subflow-desktop.png") });
  // Edit the subflow in the page: Multiply's B to 8. The runner sends the edited document; the result follows.
  await page.evaluate(() => { const f = document.querySelector("#flow").flow; f.updateNodeData("multiply", { values: { ...f.getNode("multiply").data.values, b: 8 } }); });
  await page.locator("#flow .flowit-subflows-link").first().click();
  await page.waitForSelector(node("result"));
  await page.waitForTimeout(200);
  check((await page.evaluate(() => document.querySelector("#flow").subflowPath())).join() === "root", "the breadcrumb leads back to the start level");
  check((await statuses(page)).result === "done", "back on the start level, its status is shown again");
  await page.locator("#run-run").click();
  await idle(page);
  check((await text(page, "#run-result")) === "Result: 40", `the edited subflow runs on the server: ${await text(page, "#run-result")}`);
  const sent = posted[1]?.flow?.flows?.["times-seven"]?.nodes.find((n) => n.id === "multiply")?.data.values.b;
  check(sent === 8, `the second run sent the edited subflow (b = ${sent})`);
  check(violations.length === 0, `no Content-Security-Policy violation (${violations.join("; ")})`);
  check(errors.length === 0, `no error or warning in the console (${errors.join("; ")})`);
  await ctx.close();
}

// 2. Stop while "Wait" works: the run ends stopped, Wait and everything after it do not finish; the stop goes to
// the server's back channel (controlUrl), not only by closing the stream.
{
  const { ctx, page, errors } = await open();
  const stops = [];
  page.on("request", (r) => { if (r.method() === "POST" && /\/runs\/[^/]+\/stop$/.test(r.url())) stops.push(r.url()); });
  await page.locator("#run-run").click();
  await page.waitForSelector("#flow .flowit-node[data-id=wait][data-flowit-status=running]");
  await page.locator("#run-stop").click();
  await idle(page);
  const st = await statuses(page);
  check(/stopped/.test(await text(page, "#run-result")), `Stop ends the run: ${await text(page, "#run-result")}`);
  check(st.add === "done" && st.wait !== "done" && st.result !== "done", `Wait and what follows did not finish (${JSON.stringify(st)})`);
  check(stops.length === 1, `Stop posts to /runs/{runId}/stop (${stops.length})`);
  check(errors.length === 0, `no error or warning (${errors.join("; ")})`);
  await ctx.close();
}

// 3. Step: one node per step, then Run continues to the end. The runner posts step and resume itself, to its
// option controlUrl (no page script gives it a function).
{
  const { ctx, page, errors } = await open();
  const posted = [];
  page.on("request", (r) => { const m = r.url().match(/\/runs\/[^/]+\/(stop|step|resume)$/); if (m && r.method() === "POST") posted.push(m[1]); });
  const done = async () => Object.values(await statuses(page)).filter((s) => s === "done").length;
  await page.locator("#run-step").click();
  await page.waitForFunction(() => document.querySelector("#run-state").textContent === "paused");
  await page.waitForFunction(() => document.querySelectorAll("#flow .flowit-node[data-flowit-status=done]").length >= 1);
  await page.waitForTimeout(400);
  const one = await done();
  check(one === 1, `the first step runs one node (${one} done)`);
  await page.locator("#run-step").click();
  await page.waitForFunction((n) => document.querySelectorAll("#flow .flowit-node[data-flowit-status=done]").length > n, one);
  await page.waitForTimeout(400);
  const two = await done();
  check(two === 2, `the next step runs one more (${two} done)`);
  check((await text(page, "#run-state")) === "paused", "between steps the run is paused");
  await page.locator("#run-run").click();
  await idle(page);
  check((await done()) === 7 && (await text(page, "#run-result")) === "Result: 35", `Run continues to the end: ${await text(page, "#run-result")}`);
  check(posted.filter((c) => c === "step").length >= 2 && posted.includes("resume"), `step and resume went to /runs/{runId}/{cmd} (${posted.join(", ")})`);
  check(errors.length === 0, `no error or warning (${errors.join("; ")})`);
  await ctx.close();
}

// 4. A divisor of 0: Divide fails, Result is skipped, the run ends failed.
{
  const { ctx, page, errors } = await open();
  await page.evaluate(() => { const f = document.querySelector("#flow").flow; f.updateNodeData("divide", { values: { ...f.getNode("divide").data.values, b: 0 } }); });
  await page.locator("#run-run").click();
  await idle(page);
  const st = await statuses(page);
  check(st.divide === "error" && st.result === "skipped" && st.times === "done", `Divide is in error, Result skipped (${JSON.stringify(st)})`);
  check(/Run ended: failed: divide/.test(await text(page, "#run-result")), `the run ends failed and names the node: ${await text(page, "#run-result")}`);
  const msg = await page.locator("#flow .flowit-node[data-id=divide]").evaluate((n) => n.textContent + " " + (n.getAttribute("title") || "") + " " + [...n.querySelectorAll("[title],[aria-label]")].map((e) => e.getAttribute("title") || e.getAttribute("aria-label")).join(" "));
  check(/division by zero/.test(msg), "the node shows the engine's error message");
  if (shots) await page.screenshot({ path: path.join(shots, "flowrun-error-desktop.png") });
  check(errors.length === 0, `no error or warning (${errors.join("; ")})`);
  await ctx.close();
}

// 5. Save: the changed flow comes back from the server and runs with its new value; reset restores the start flow.
{
  const { ctx, page, errors } = await open();
  await page.evaluate(() => { const f = document.querySelector("#flow").flow; f.updateNodeData("divide", { values: { ...f.getNode("divide").data.values, b: 4 } }); });
  await Promise.all([page.waitForNavigation(), page.locator("#flow-form button[type=submit]").first().click()]);
  await page.waitForSelector("#flow .flowit-node[data-id=result]");
  check(/saved/i.test(await page.locator(".alert").first().textContent()), "the server confirms the save");
  const b = await page.evaluate(() => JSON.parse(document.querySelector("#flow input[name=flow]").value).nodes.find((n) => n.id === "divide").data.values.b);
  check(b === 4, `the saved value is the start document now (b = ${b})`);
  await page.waitForFunction(() => !document.querySelector("#flow").hasAttribute("aria-busy"));
  await page.locator("#run-run").click();
  await idle(page);
  check((await text(page, "#run-result")) === "Result: 17.5", `the saved flow runs: ${await text(page, "#run-result")}`);
  await Promise.all([page.waitForNavigation(), page.locator("#reset-form").evaluate((f) => f.requestSubmit())]);
  await page.waitForSelector("#flow .flowit-node[data-id=result]");
  const b0 = await page.evaluate(() => JSON.parse(document.querySelector("#flow input[name=flow]").value).nodes.find((n) => n.id === "divide").data.values.b);
  check(b0 === 2, "reset puts the start flow back");
  check(errors.length === 0, `no error or warning (${errors.join("; ")})`);
  await ctx.close();
}

// 6. Phone: no sideways scroll.
{
  const { ctx, page, errors } = await open({ width: 390, height: 844 });
  const m = await page.evaluate(() => ({ sw: document.documentElement.scrollWidth, vw: innerWidth }));
  check(m.sw <= m.vw, `390 px: no sideways scroll (${m.sw} <= ${m.vw})`);
  if (shots) await page.screenshot({ path: path.join(shots, "flowrun-phone.png") });
  check(errors.length === 0, `no error or warning on the phone (${errors.join("; ")})`);
  await ctx.close();
}

check(outside.length === 0, `nothing loaded from outside (${outside.join(", ")})`);
await browser.close();
if (problems.length) {
  console.log(`\n${problems.length} problem(s)`);
  process.exit(1);
}
console.log("flowrun: all checks passed");
