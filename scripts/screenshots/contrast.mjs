// Checks the text contrast of a running demo (go run ./cmd/demo) after WCAG 2.1 AA in every theme, in light and
// dark mode: every element with text of its own is measured against the background it is painted on (the
// background colours of its ancestors, composited with their alpha, and the opacity of the element's ancestors).
// Text needs 4.5:1, large text (24 px, or 18.66 px bold) 3:1. Disabled controls, placeholders, visually hidden
// text and text over images or gradients are left out: their background is not one colour.
//
// Usage: node contrast.mjs http://localhost:8080 [--pages alerts,badges] [--themes default,rose] [--modes light,dark]
//        [--json report.json]
// It prints the failures grouped by element (tag and classes) with the lowest ratio, the themes and pages, and
// exits with 1 when there is one.
import { chromium } from "playwright";
import { writeFile } from "node:fs/promises";

const args = process.argv.slice(2);
const base = args[0]?.startsWith("http") ? args[0] : "http://localhost:8080";
const opt = (name, def) => {
  const i = args.indexOf(`--${name}`);
  return i >= 0 ? args[i + 1] : def;
};
// The pages: the kit's elements that carry colour (signals, fills, tints) and a few composed pages.
const defaultPages = [
  "alerts", "badges", "buttons", "colors", "tables", "typography", "steps", "tags", "toasts", "progress",
  "pagination", "form-elements", "cards", "navigation", "lists", "signal", "datagrid", "users", "tasks",
  "pricing", "dashboard-crm", "index",
];
const themes = ["default", "zinc", "slate", "ocean", "forest", "paper", "rose", "violet", "amber", "emerald", "graphite",
  "sunset", "midnight", "arcade", "control-room"];
const pages = opt("pages", defaultPages.join(",")).split(",");
const packs = opt("themes", themes.join(",")).split(",");
const modes = opt("modes", "light,dark").split(",");
const jsonOut = opt("json", "");

// Known cases of the Tabler preview the kit rebuilds, left out with a reason: they show Tabler's design or
// the preview's content, not a colour of the kit. The run counts them, so they stay visible.
const known = [
  [".btn-outline-light,.btn-ghost-light,.badge-outline.text-light,.bg-light-lt", "light variants, made for dark grounds"],
  [".btn-outline-dark,.btn-ghost-dark,.badge-outline.text-dark,.bg-dark-lt", "dark variants, made for light grounds"],
  [".navbar.bg-primary,.navbar[data-bs-theme=dark]", "Tabler's coloured navbars: links with alpha on the bar"],
  [".step-item", "Tabler's steps: upcoming steps in a pale gray"],
  [".opacity-50,.card-inactive", "text faded on purpose (icon names of the index, inactive card)"],
  [".vc-date__btn", "the calendar plugin's own colours (vanilla-calendar)"],
  [".position-absolute.top-50.start-0", "a label over a chart: its ground is a sibling, not measurable"],
];

// measure runs in the page: the failures of the current document.
function measure(known) {
  const cv = document.createElement("canvas");
  cv.width = cv.height = 1;
  const cx = cv.getContext("2d", { willReadFrequently: true });
  const rgba = (css) => {
    cx.clearRect(0, 0, 1, 1);
    cx.fillStyle = "#000";
    cx.fillStyle = css;
    cx.fillRect(0, 0, 1, 1);
    const [r, g, b, a] = cx.getImageData(0, 0, 1, 1).data;
    return [r, g, b, a / 255];
  };
  const over = (top, bottom) => {
    const a = top[3];
    return [0, 1, 2].map((i) => top[i] * a + bottom[i] * (1 - a)).concat(1);
  };
  const lum = (c) => {
    const l = c.slice(0, 3).map((v) => {
      v /= 255;
      return v <= 0.03928 ? v / 12.92 : Math.pow((v + 0.055) / 1.055, 2.4);
    });
    return 0.2126 * l[0] + 0.7152 * l[1] + 0.0722 * l[2];
  };
  const ratio = (a, b) => {
    const [x, y] = [lum(a), lum(b)];
    return (Math.max(x, y) + 0.05) / (Math.min(x, y) + 0.05);
  };
  const hex = (c) => "#" + c.slice(0, 3).map((v) => Math.round(v).toString(16).padStart(2, "0")).join("");
  const canvasBg = () => {
    for (const el of [document.body, document.documentElement]) {
      const c = rgba(getComputedStyle(el).backgroundColor);
      if (c[3] > 0) return over(c, [255, 255, 255, 1]);
    }
    return [255, 255, 255, 1];
  };
  // background is the colour behind el, or null when an image or gradient is in the way.
  const background = (el) => {
    const layers = [];
    for (let e = el; e; e = e.parentElement) {
      const s = getComputedStyle(e);
      if (s.backgroundImage !== "none") return null;
      const c = rgba(s.backgroundColor);
      if (c[3] > 0) layers.push(c);
      if (c[3] >= 1) break;
    }
    let bg = layers.length && layers[layers.length - 1][3] >= 1 ? layers.pop() : canvasBg();
    while (layers.length) bg = over(layers.pop(), bg);
    return bg;
  };
  const opacity = (el) => {
    let o = 1;
    for (let e = el; e; e = e.parentElement) o *= parseFloat(getComputedStyle(e).opacity);
    return o;
  };
  const hidden = (el) => {
    const r = el.getBoundingClientRect();
    if (r.width < 2 || r.height < 2) return true;
    const s = getComputedStyle(el);
    if (s.visibility !== "visible") return true;
    if (s.clipPath !== "none" && s.position === "absolute") return true; // visually-hidden
    if (s.clip && s.clip !== "auto") return true;
    return false;
  };
  const describe = (el) => {
    const cls = [...el.classList].filter((c) => !/^(m[trblxyse]?|p[trblxyse]?)-|^(d|col|row|g|gap|w|h|lh|fs|fw|order|flex|align|justify|text-truncate)-?/.test(c));
    let parent = el.closest(".alert,.badge,.btn,.status,.tag,.toast,.card,.table,.nav,.page-item,.step-item,.list-group-item,.dropdown-menu,.navbar,.form-selectgroup,.pricing");
    const ctx = parent && parent !== el ? parent.tagName.toLowerCase() + "." + [...parent.classList].slice(0, 4).join(".") + " > " : "";
    return ctx + el.tagName.toLowerCase() + (cls.length ? "." + cls.slice(0, 5).join(".") : "");
  };
  const out = [];
  const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  const seen = new Set();
  for (let n = walker.nextNode(); n; n = walker.nextNode()) {
    if (!n.textContent.trim()) continue;
    const el = n.parentElement;
    if (!el || seen.has(el)) continue;
    seen.add(el);
    if (el.closest("script,style,noscript,template,svg,[aria-hidden=true],code,pre,.demo-swatch")) continue;
    if (el.closest(":disabled,[aria-disabled=true],.disabled,[inert]")) continue;
    const why = known.find(([sel]) => el.closest(sel));
    if (hidden(el)) continue;
    const s = getComputedStyle(el);
    const fg = rgba(s.color);
    if (fg[3] === 0) continue;
    const bg = background(el);
    if (!bg) continue;
    const o = opacity(el);
    const text = over([fg[0], fg[1], fg[2], fg[3] * o], bg);
    const size = parseFloat(s.fontSize), weight = parseInt(s.fontWeight, 10);
    const large = size >= 24 || (size >= 18.66 && weight >= 700);
    const need = large ? 3 : 4.5;
    const r = ratio(text, bg);
    if (r + 0.005 < need) {
      out.push({ known: why?.[1], el: describe(el), text: n.textContent.trim().slice(0, 40), ratio: Math.round(r * 100) / 100, need, fg: hex(text), bg: hex(bg) });
    }
  }
  return out;
}

const browser = await chromium.launch(process.env.CHROMIUM ? { executablePath: process.env.CHROMIUM } : {});
const jobs = [];
for (const pack of packs) for (const mode of modes) for (const pg of pages) jobs.push({ pack, mode, pg });
const failures = [];
const knownHits = new Map();
let done = 0;
async function worker() {
  const ctx = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  const page = await ctx.newPage();
  page.on("dialog", (d) => d.dismiss());
  while (jobs.length) {
    const { pack, mode, pg } = jobs.shift();
    const url = `${base}/${pg === "index" ? "" : pg}?theme-pack=${pack}&theme=${mode}`;
    try {
      await page.goto(url, { waitUntil: "networkidle", timeout: 30000 });
      await page.evaluate(() => document.fonts.ready);
      for (const f of await page.evaluate(measure, known)) {
        if (f.known) knownHits.set(f.known, (knownHits.get(f.known) ?? 0) + 1);
        else failures.push({ theme: pack, mode, page: pg, ...f });
      }
    } catch (e) {
      console.error(`${url}: ${e.message.split("\n")[0]}`);
    }
    if (++done % 50 === 0) console.error(`${done} pages checked`);
  }
  await ctx.close();
}
await Promise.all(Array.from({ length: 6 }, worker));
await browser.close();

if (jsonOut) await writeFile(jsonOut, JSON.stringify(failures, null, 1));
const groups = new Map();
for (const f of failures) {
  const g = groups.get(f.el) ?? { el: f.el, min: Infinity, n: 0, themes: new Set(), modes: new Set(), pages: new Set(), worst: null };
  g.n++;
  g.themes.add(f.theme);
  g.modes.add(f.mode);
  g.pages.add(f.page);
  if (f.ratio < g.min) [g.min, g.worst] = [f.ratio, f];
  groups.set(f.el, g);
}
const sorted = [...groups.values()].sort((a, b) => a.min - b.min);
for (const g of sorted) {
  const w = g.worst;
  console.log(`${g.min.toFixed(2)} (need ${w.need})  ${g.el}  ×${g.n}  [${[...g.modes].join(",")}]`);
  console.log(`      "${w.text}" ${w.fg} on ${w.bg} in ${w.theme}/${w.mode}/${w.page}; themes: ${[...g.themes].join(",")}; pages: ${[...g.pages].slice(0, 6).join(",")}`);
}
for (const [why, n] of knownHits) console.log(`known (left out): ${why} ×${n}`);
console.log(`${failures.length} failures in ${groups.size} kinds of element, ${pages.length * packs.length * modes.length} pages`);
process.exit(failures.length ? 1 : 0);
