#!/usr/bin/env node
// Accessibility checks of the built site in public/, run by check.sh (check-offline.sh in pock8s and poctos). The same
// file in every repository that has such a site.
//
// 1. Pages: every page loads, has text, and asks for nothing that the site does not have.
// 2. Contrast: every visible text of every page, in light and dark, at 1280 and at 360 px, against its composited
//    background: text nodes, the text of ::before and ::after, and placeholders. Once more with the search open.
//    WCAG 2.x: 4.5:1, or 3:1 for large text (24 px, or 18.66 px bold). Text over a background image is not measured.
// 3. Focus: Tab through the home page and a guide page with real key events, forwards and then backwards with
//    Shift+Tab, in light and dark, at desktop and at phone width, and forwards in forced colours. Every stop must be
//    on the screen, outside anything hidden or aria-hidden, not covered by something else (the sticky navbar), and
//    show a solid outline of at least 2 px with 3:1 against what is around it. A forced-colours walk first proves
//    that the browser really forces colours. Every other page once, forwards, light at phone width.
// 4. Drawer: at phone width with the navigation drawer open, no stop lies in the page behind it, and Escape brings
//    the page back.
// 5. Without JavaScript, at phone width, the same walk: the closed drawer adds no stop.
// 6. Reflow: no page scrolls sideways at 320 px, also with the version picker open, and scrolling regions with a tab
//    stop have a name.
// 7. Requests: everything the pages ask for while the above runs, as the browser reports it over the DevTools protocol,
//    and while every page of the older versions loads once. Nothing may go to another host.
//
// It serves public/ on 127.0.0.1 and drives a headless Chromium over the DevTools protocol. The browser gets a fresh
// profile in a temporary directory of this script, which is removed after the browser has exited, no background
// networking, and a resolver that knows 127.0.0.1 only. Nothing leaves the machine.
//
// Usage: node a11y-check.mjs [--walk] [directory]
//        Needs Node 22 or newer and Chromium (CHROME=/path/to/chromium overrides).
//        --walk prints every tab stop of the home page; directory is the built site, public/ beside this file if left out
//        BASE_PATH=/kasapi/ in the environment for a site that is not at the root of its host.
//        BASE_URL=https://… in the environment is the site's address, so that a full address of its own counts as its own.
//        A11Y=require in the environment makes a missing Node feature or Chromium a failure instead of a skip.
// Exit:  0 passed, 1 a check failed, 77 skipped because Chromium or a new enough Node is missing

import { spawn, spawnSync } from "node:child_process";
import { createServer } from "node:http";
import { existsSync, mkdtempSync, readFileSync, readdirSync, rmSync, statSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, extname, join, normalize, relative, sep } from "node:path";
import { fileURLToPath } from "node:url";

const SKIP = 77;
const required = process.env.A11Y === "require";
const walk = process.argv.includes("--walk");
// The path the site is published under, "/" or for example "/kasapi/". Links in the pages start with it.
const base = process.env.BASE_PATH ?? "/";
const root = process.argv.slice(2).find((argument) => !argument.startsWith("--")) ?? join(dirname(fileURLToPath(import.meta.url)), "..", "public");
const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

// Without a browser there is nothing to check: a skip, or a failure where the caller asked for the checks.
const missing = (why) => {
  console.log(required ? `   FAIL: ${why} (A11Y=require)` : `   SKIPPED: ${why}`);
  return required ? 1 : SKIP;
};

if (typeof WebSocket === "undefined") {
  process.exit(missing(`Node ${process.versions.node} has no WebSocket; the checks need Node 22 or newer`));
}
// A browser named in CHROME is the only one tried: falling back to another one would hide a wrong path.
const candidates = process.env.CHROME ? [process.env.CHROME] : ["chromium-browser", "chromium", "google-chrome", "google-chrome-stable"];
const chrome = candidates.find((name) => spawnSync(name, ["--version"], { stdio: "ignore" }).status === 0);
if (!chrome) {
  process.exit(missing(process.env.CHROME
    ? `CHROME=${process.env.CHROME} does not run`
    : "no Chromium found (chromium-browser, chromium, google-chrome; or set CHROME)"));
}
if (!existsSync(join(root, "index.html"))) {
  console.log(`   FAIL: ${join(root, "index.html")} is missing; build the site first`);
  process.exit(1);
}

// ---- a static server for public/ ------------------------------------------------------------------------------------
const types = {
  ".html": "text/html; charset=utf-8", ".css": "text/css", ".js": "text/javascript", ".json": "application/json",
  ".svg": "image/svg+xml", ".png": "image/png", ".ico": "image/x-icon", ".ttf": "font/ttf", ".txt": "text/plain",
  ".xml": "application/xml", ".webmanifest": "application/manifest+json",
};
const notFound = new Set();
const remote = new Map(); // what a page asked another host for, and the first page that did
let asked = 0, showing = "";
// The file behind a path of the site, or null.
const fileOf = (path) => {
  let file = normalize(join(root, path.slice(base.length - 1)));
  if (file !== root && !file.startsWith(root + sep)) file = root;
  if (existsSync(file) && statSync(file).isDirectory()) file = join(file, "index.html");
  return existsSync(file) ? file : null;
};
const server = createServer((request, response) => {
  const path = decodeURIComponent(new URL(request.url, "http://x").pathname);
  if (!path.startsWith(base)) { response.writeHead(204).end(); return; } // another part of the host
  const file = fileOf(path);
  if (!file) { notFound.add(path); response.writeHead(404).end(); return; }
  response.writeHead(200, { "content-type": types[extname(file)] ?? "application/octet-stream" }).end(readFileSync(file));
});
await new Promise((resolve) => server.listen(0, "127.0.0.1", resolve));
const origin = `http://127.0.0.1:${server.address().port}`;

// ---- the browser ----------------------------------------------------------------------------------------------------
// Everything the browser writes goes below `work`: its profile, and through TMPDIR the directory of its singleton
// socket, which a browser that is stopped by a signal leaves behind. `work` is removed only after the browser has
// exited: a browser that still runs writes its profile again.
// The socket's path may be about 100 characters long, so a deep temporary directory gives way to /tmp.
const work = mkdtempSync(join(tmpdir().length <= 36 || !existsSync("/tmp") ? tmpdir() : "/tmp", "a11y-check-"));
const flags = [
  "--headless=new", "--remote-debugging-port=0", `--user-data-dir=${join(work, "profile")}`, "--no-first-run", "--disable-gpu",
  "--no-default-browser-check", "--disable-background-networking", "--disable-component-update", "--disable-sync",
  "--disable-default-apps", "--disable-extensions", "--hide-scrollbars",
  "--host-resolver-rules=MAP * ~NOTFOUND, EXCLUDE 127.0.0.1",
];
// Chromium refuses its sandbox as root, which is what CI containers run as. It only ever loads our own pages here.
if (process.getuid?.() === 0) flags.push("--no-sandbox");
const browser = spawn(chrome, [...flags, "about:blank"], { stdio: ["ignore", "ignore", "pipe"], env: { ...process.env, TMPDIR: work } });
const exited = new Promise((resolve) => browser.once("exit", resolve));
let socket;
let closing;
const running = () => browser.exitCode === null && browser.signalCode === null;
const shutdown = () => closing ??= (async () => {
  // Ask the browser to close, so that it tidies up after itself; stop it if it does not.
  if (running() && socket?.readyState === 1) {
    try { socket.send(JSON.stringify({ id: 0, method: "Browser.close" })); } catch {}
    await Promise.race([exited, sleep(3000)]);
  }
  try { socket?.close(); } catch {}
  server.close();
  server.closeAllConnections?.();
  if (running()) {
    browser.kill("SIGTERM");
    const hard = setTimeout(() => browser.kill("SIGKILL"), 5000);
    await exited;
    clearTimeout(hard);
  }
  // A helper process of the browser may write one more file after the main process is gone: remove, look again.
  for (let attempt = 0; attempt < 20; attempt++) {
    try { rmSync(work, { recursive: true, force: true }); } catch {}
    await sleep(150);
    if (!existsSync(work)) return;
  }
  console.log(`   note: could not remove ${work}`);
})();
const finish = async (code) => { await shutdown(); process.exit(code); };
for (const signal of ["SIGINT", "SIGTERM", "SIGHUP"]) process.on(signal, () => finish(1));

let log = "";
const endpoint = await new Promise((resolve) => {
  const timer = setTimeout(() => resolve(null), 20000);
  browser.stderr.on("data", (chunk) => {
    log += chunk;
    const found = log.match(/DevTools listening on (ws:\/\/\S+)/);
    if (found) { clearTimeout(timer); resolve(found[1]); }
  });
  exited.then(() => { clearTimeout(timer); resolve(null); });
});
if (!endpoint) {
  const said = log.trim().split("\n").pop().slice(0, 200);
  await finish(missing(`${chrome} did not start in headless mode${said ? `: ${said}` : ""}`));
}

socket = new WebSocket(endpoint);
await new Promise((resolve, reject) => { socket.onopen = resolve; socket.onerror = reject; });
let lastId = 0;
const pending = new Map();
const waiters = [];
socket.onmessage = (event) => {
  const message = JSON.parse(event.data);
  if (message.id && pending.has(message.id)) {
    const { resolve, reject } = pending.get(message.id);
    pending.delete(message.id);
    message.error ? reject(new Error(JSON.stringify(message.error))) : resolve(message.result);
  } else if (message.method) {
    if (message.method === "Network.requestWillBeSent") requested(message.params.request.url);
    if (message.method === "Network.webSocketCreated") requested(message.params.url);
    // A frame or a worker has a session of its own. It waits until its requests are recorded too.
    if (message.method === "Target.attachedToTarget" && session) watch(message.params.sessionId).catch(() => {});
    for (const waiter of [...waiters]) if (waiter.method === message.method) { waiters.splice(waiters.indexOf(waiter), 1); waiter.resolve(); }
  }
};
let session;
const send = (method, params = {}, toBrowser = false, sessionId = session) => new Promise((resolve, reject) => {
  const id = ++lastId;
  pending.set(id, { resolve, reject });
  socket.send(JSON.stringify({ id, method, params, ...(toBrowser ? {} : { sessionId }) }));
});
const requested = (address) => {
  const url = URL.canParse(address) ? new URL(address) : null;
  if (!url || !/^(https?|wss?|ftp):$/.test(url.protocol)) return; // data:, blob:
  asked++;
  if (url.origin === origin) return;
  if (process.env.BASE_URL && address.startsWith(process.env.BASE_URL)) { // the site's own full address: is the file there?
    if (!fileOf(url.pathname)) notFound.add(url.pathname);
  } else if (!remote.has(address)) remote.set(address, showing);
};
const watch = async (sessionId) => {
  await send("Network.enable", {}, false, sessionId).catch(() => {});
  await send("Target.setAutoAttach", { autoAttach: true, waitForDebuggerOnStart: true, flatten: true }, false, sessionId).catch(() => {});
  await send("Runtime.runIfWaitingForDebugger", {}, false, sessionId).catch(() => {});
};
const { targetId } = await send("Target.createTarget", { url: "about:blank" }, true);
session = (await send("Target.attachToTarget", { targetId, flatten: true }, true)).sessionId;
await send("Page.enable");
await send("Runtime.enable");
await watch(session);
// Colours and places are read right after a key press, so nothing may be half-way through a transition or a scroll.
// Added from here after the load, so that it is also there when the page's own scripts are off.
const STILL = `(() => { const style = document.createElement("style");
  style.textContent = "*, ::before, ::after { transition: none !important; scroll-behavior: auto !important; }"; document.head.append(style); })()`;

const page = {
  async size(width, height) {
    await send("Emulation.setDeviceMetricsOverride", { width, height, deviceScaleFactor: 1, mobile: width < 600 });
  },
  async media(scheme, forced = false) {
    await send("Emulation.setEmulatedMedia", {
      features: [{ name: "prefers-color-scheme", value: scheme }, { name: "forced-colors", value: forced ? "active" : "none" }],
    });
  },
  async scripts(on) {
    await send("Emulation.setScriptExecutionDisabled", { value: !on });
  },
  // Throws when the page does not load: a navigation error, a timeout, or a file the site does not have.
  async open(path) {
    const loaded = new Promise((resolve, reject) => {
      const timer = setTimeout(() => reject(new Error(`${path} did not load within 20 s`)), 20000);
      waiters.push({ method: "Page.loadEventFired", resolve: () => { clearTimeout(timer); resolve(); } });
    });
    loaded.catch(() => {});
    notFound.delete(path);
    showing = path;
    const navigation = await send("Page.navigate", { url: origin + path });
    if (navigation.errorText) throw new Error(`${path} did not load: ${navigation.errorText}`);
    await loaded;
    if (notFound.has(path)) throw new Error(`${path} did not load: the site has no such file`);
    await this.run(STILL);
    await this.run(`document.fonts.ready.then(() => 1)`);
    await sleep(120);
  },
  async run(expression) {
    const result = await send("Runtime.evaluate", { expression, returnByValue: true, awaitPromise: true });
    if (result.exceptionDetails) throw new Error(result.exceptionDetails.exception?.description ?? "evaluation failed");
    return result.result.value;
  },
  async key(key, code, shift = false) {
    const event = { key, code: key, windowsVirtualKeyCode: code, nativeVirtualKeyCode: code, modifiers: shift ? 8 : 0 };
    await send("Input.dispatchKeyEvent", { type: "rawKeyDown", ...event });
    await send("Input.dispatchKeyEvent", { type: "keyUp", ...event });
    await sleep(30);
  },
};

// ---- what runs inside the page --------------------------------------------------------------------------------------
// Colours go through a canvas, so every notation the browser knows (oklch, color-mix, hsl) becomes sRGB.
const COLOUR = String.raw`
  const canvas = document.createElement("canvas"); canvas.width = canvas.height = 1;
  const context = canvas.getContext("2d", { willReadFrequently: true });
  const parse = (colour) => { context.clearRect(0, 0, 1, 1); context.fillStyle = "rgba(0,0,0,0)"; context.fillStyle = colour; context.fillRect(0, 0, 1, 1);
    const d = context.getImageData(0, 0, 1, 1).data; return [d[0], d[1], d[2], d[3] / 255]; };
  const over = (top, bottom) => [0, 1, 2].map((i) => top[i] * top[3] + bottom[i] * (1 - top[3])).concat([1]);
  const luminance = (c) => { const f = (v) => { v /= 255; return v <= 0.04045 ? v / 12.92 : Math.pow((v + 0.055) / 1.055, 2.4); };
    return 0.2126 * f(c[0]) + 0.7152 * f(c[1]) + 0.0722 * f(c[2]); };
  const ratio = (a, b) => { const l1 = luminance(a), l2 = luminance(b); return (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05); };
  const hex = (c) => "#" + [0, 1, 2].map((i) => Math.round(c[i]).toString(16).padStart(2, "0")).join("");
  const pageColour = () => { let c = parse(getComputedStyle(document.documentElement).backgroundColor);
    if (c[3] === 0) c = parse(getComputedStyle(document.body).backgroundColor); if (c[3] === 0) c = [255, 255, 255, 1];
    return over(c, [255, 255, 255, 1]); };
  const behind = (element) => { const stack = [];
    for (let n = element; n && n.nodeType === 1; n = n.parentElement) { const c = parse(getComputedStyle(n).backgroundColor); if (c[3] > 0) { stack.push(c); if (c[3] === 1) break; } }
    let base = pageColour(); for (let i = stack.length - 1; i >= 0; i--) base = over(stack[i], base); return base; };
  const name = (element) => { let s = element.tagName.toLowerCase(); if (element.id) s += "#" + element.id;
    const classes = typeof element.className === "string" ? element.className.trim().split(/\s+/).filter((x) => x && !x.startsWith("hx:")).slice(0, 2) : [];
    return classes.length ? s + "." + classes.join(".") : s; };
`;

// Text nodes, the text of ::before and ::after, and the placeholder of an empty field.
const CONTRAST = String.raw`(() => { ${COLOUR}
  const tiny = (s) => s.position === "absolute" && s.overflow === "hidden" && parseFloat(s.width) <= 1 && parseFloat(s.height) <= 1; // only for screen readers
  const shown = (element) => { for (let n = element; n && n.nodeType === 1; n = n.parentElement) { const s = getComputedStyle(n);
      if (s.display === "none" || s.visibility !== "visible" || tiny(s)) return false; }
    const r = element.getBoundingClientRect(); return r.width >= 1 && r.height >= 1; };
  const opacity = (element) => { let o = 1; for (let n = element; n && n.nodeType === 1; n = n.parentElement) o *= parseFloat(getComputedStyle(n).opacity); return o; };
  const failures = new Map(); let texts = 0;
  const measure = (element, style, text, kind) => {
    const alpha = opacity(element) * (parseFloat(style.opacity) || 1); if (alpha === 0) return; // faded out until needed, such as "Scroll to top"
    const background = behind(element);
    const colour = parse(style.color); const ink = over([colour[0], colour[1], colour[2], colour[3] * alpha], background);
    const size = parseFloat(style.fontSize), weight = parseInt(style.fontWeight, 10) || 400;
    const need = size >= 24 || (size >= 18.66 && weight >= 700) ? 3 : 4.5; const got = ratio(ink, background); texts++;
    if (got < need) { const where = (element.closest("nav,aside,footer,main,dialog") ? name(element.closest("nav,aside,footer,main,dialog")) + " > " : "") + name(element) + kind;
      const key = where + hex(ink) + hex(background);
      if (!failures.has(key)) failures.set(key, got.toFixed(2) + ":1, needs " + need + ": " + hex(ink) + " on " + hex(background) + " in " + where + ' "' + text.slice(0, 40) + '"'); }
  };
  const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  for (let node = walker.nextNode(); node; node = walker.nextNode()) {
    const text = node.nodeValue.replace(/\s+/g, " ").trim(); const element = node.parentElement;
    if (!text || !element || ["SCRIPT", "STYLE", "NOSCRIPT", "TEMPLATE"].includes(element.tagName) || !shown(element)) continue;
    measure(element, getComputedStyle(element), text, "");
  }
  for (const element of document.body.querySelectorAll("*")) {
    if (["SCRIPT", "STYLE", "NOSCRIPT", "TEMPLATE"].includes(element.tagName) || !shown(element)) continue;
    for (const pseudo of ["::before", "::after"]) {
      const style = getComputedStyle(element, pseudo); const content = style.content;
      if (!content || content === "none" || content === "normal" || style.display === "none" || style.visibility !== "visible" || tiny(style)) continue;
      const text = [...content.matchAll(/"((?:[^"\\]|\\.)*)"/g)].map((m) => m[1]).join("").replace(/\s+/g, " ").trim();
      if (text) measure(element, style, text, pseudo);
    }
    if ((element.tagName === "INPUT" || element.tagName === "TEXTAREA") && element.placeholder && !element.value) {
      measure(element, getComputedStyle(element, "::placeholder"), element.placeholder, "::placeholder");
    }
  }
  return { texts, failures: [...failures.values()] };
})()`;

// The element that has focus after a key press, or why the walk is over. `mark` tells the walks apart.
const stopOf = (mark) => String.raw`(() => { ${COLOUR}
  const element = document.activeElement; if (!element || element === document.body || element === document.documentElement) return { end: "nothing has focus" };
  if (element.dataset[${JSON.stringify(mark)}]) return { end: "back at a stop of this walk" };
  element.dataset[${JSON.stringify(mark)}] = "1";
  const style = getComputedStyle(element); const r = element.getBoundingClientRect();
  let hidden = ""; for (let n = element; n && n.nodeType === 1; n = n.parentElement) { const s = getComputedStyle(n);
    if (s.visibility === "hidden" || parseFloat(s.opacity) === 0 || n.getAttribute("aria-hidden") === "true" || n.inert) { hidden = name(n); break; } }
  const width = document.documentElement.clientWidth, height = innerHeight;
  const onScreen = r.width > 0 && r.height > 0 && r.bottom > 0 && r.right > 0 && r.top < height && r.left < width;
  // What lies on top of the middle of the part that is on the screen: the element, something inside it, or something else.
  let covered = "";
  if (onScreen) { const x = (Math.max(r.left, 0) + Math.min(r.right, width)) / 2, y = (Math.max(r.top, 0) + Math.min(r.bottom, height)) / 2;
    const top = document.elementFromPoint(x, y);
    if (top && top !== element && !element.contains(top) && !top.contains(element)) covered = name(top.closest("nav,aside,footer,main,dialog,[class*=hextra-nav-container]") || top); }
  const around = element.parentElement ? behind(element.parentElement) : pageColour();
  const outline = over(parse(style.outlineColor), around);
  const label = (element.getAttribute("aria-label") || element.innerText || element.getAttribute("title") || (element.querySelector("img") || {}).alt || "").replace(/\s+/g, " ").trim().slice(0, 48);
  return { what: name(element) + (label ? ' "' + label + '"' : ""), named: !!label, region: element.getAttribute("role") === "region",
    onScreen, hidden, covered, behindDrawer: !!element.closest("main, .hextra-footer"),
    style: style.outlineStyle, width: parseFloat(style.outlineWidth), colour: hex(outline), contrast: +ratio(outline, around).toFixed(2), around: hex(around) };
})()`;

// An author colour that survives means that the browser does not force colours, whatever the media query says.
const FORCED = String.raw`(() => { const probe = document.createElement("p"); probe.style.color = "rgb(1, 2, 3)"; document.body.append(probe);
  const kept = getComputedStyle(probe).color === "rgb(1, 2, 3)"; probe.remove(); return matchMedia("(forced-colors: active)").matches && !kept; })()`;

// ---- the checks -----------------------------------------------------------------------------------------------------
const failures = [];
const pages = [];
const older = []; // the other pages of the older versions: they only have to load
(function collect(directory) {
  for (const entry of readdirSync(directory, { withFileTypes: true })) {
    const file = join(directory, entry.name);
    if (entry.isDirectory()) collect(file);
    else if (entry.name === "index.html") {
      if (/http-equiv=["']?refresh/i.test(readFileSync(file, "utf8"))) continue; // a redirect, such as /vX.Y/
      const path = relative(root, directory).split(sep).join("/");
      // Of the older versions, the first page of the docs: the layout is the same, the notice and the picker differ.
      if (/^v\d+\.\d+\//.test(path) && !/^v\d+\.\d+\/docs$/.test(path)) { older.push(`${base}${path}/`); continue; }
      pages.push(base + (path ? `${path}/` : ""));
    } else if (entry.name === "404.html" && directory === root) pages.push(`${base}404.html`);
  }
})(root);
pages.sort();
const guide = pages.includes(`${base}docs/install/`) ? `${base}docs/install/` : pages.find((p) => p.startsWith(`${base}docs/`)) ?? base;

let walks = 0, stops = 0;
// One walk from where the focus is: Tab or Shift+Tab until it is back at a stop it has seen.
async function tabWalk(view, { back = false, print = false, forced = false, drawer = false } = {}) {
  const mark = `a11y${++walks}`; let count = 0, idle = 0;
  if (print) console.log(`   tab order${back ? ", backwards" : ""}, ${view}:`);
  for (let i = 0; i < 300; i++) {
    await page.key("Tab", 9, back);
    const stop = await page.run(stopOf(mark));
    // Between the last and the first stop the focus may rest on the browser's own controls once.
    if (stop.end) { if (stop.end === "nothing has focus" && ++idle < 3) continue; break; }
    count++; stops++;
    const where = `focus${back ? ", backwards" : ""}, ${view}: ${stop.what}`;
    if (print) console.log(`     ${String(count).padStart(2)}. ${stop.what}  [outline ${stop.style} ${stop.width}px ${stop.colour}, ${stop.contrast}:1]`);
    if (!stop.onScreen) failures.push(`${where} takes focus off the screen`);
    else if (stop.covered) failures.push(`${where} takes focus under ${stop.covered}`);
    if (stop.hidden) failures.push(`${where} takes focus inside hidden ${stop.hidden}`);
    if (drawer && stop.behindDrawer) failures.push(`${where} takes focus in the page behind the open drawer`);
    if (stop.style === "none" || stop.width < 2) failures.push(`${where} shows no outline (${stop.style} ${stop.width}px)`);
    else if (stop.contrast < 3) failures.push(`${where}: outline ${stop.colour} has ${stop.contrast}:1 against ${stop.around}, needs 3${forced ? " (forced colours)" : ""}`);
    if (stop.region && !stop.named) failures.push(`${where}: scrolling region has no name`);
  }
  // A theme page has at least 5 stops (navigation, search, theme switch). A standalone page, such as the app link's
  // fallback at /oidc/callback/, may have fewer: then the walk must reach every link and control it has.
  const focusable = await page.run(`document.querySelectorAll("a[href], button, input, select, textarea, [tabindex]:not([tabindex='-1'])").length`);
  if (count < Math.min(5, focusable)) failures.push(`focus${back ? ", backwards" : ""}, ${view}: only ${count} tab stops, the walk did not work`);
}

// A page that does not load fails its view and the checks go on with the next one.
async function view(label, path, check) {
  try {
    await page.open(path);
    await check();
  } catch (error) {
    failures.push(`${label}, ${path}: ${error.message}`);
  }
}

try {
  // 1 and 2. Pages and contrast
  let texts = 0, views = 0;
  const contrast = (label, path) => async () => {
    const result = await page.run(CONTRAST);
    texts += result.texts; views++;
    if (result.texts === 0) failures.push(`${label}, ${path}: no text on the page`);
    for (const failure of result.failures) failures.push(`${label}, ${path}: ${failure}`);
  };
  for (const [scheme, width] of [["light", 1280], ["dark", 1280], ["light", 360], ["dark", 360]]) {
    await page.size(width, 900);
    await page.media(scheme);
    const label = `contrast, ${scheme} at ${width} px`;
    for (const path of pages) await view(label, path, contrast(label, path));
    if (width === 1280) {
      const open = `contrast, ${scheme} at ${width} px, search open`;
      await view(open, base, async () => {
        const opened = await page.run(`(() => { const trigger = document.querySelector(".hextra-search-trigger"); if (!trigger) return "none"; trigger.click();
          const dialog = document.getElementById("hextra-search-dialog"); return dialog && dialog.open ? "open" : "closed"; })()`);
        if (opened === "closed") { failures.push(`${open}: the search did not open`); return; }
        if (opened === "none") return; // a site without search
        await sleep(400);
        await contrast(open, base)();
      });
    }
    // The version picker, open: on the screen at both widths, and readable.
    const picker = `version picker open, ${scheme} at ${width} px`;
    for (const path of [base, guide]) {
      await view(picker, path, async () => {
        const list = await page.run(`(() => { const picker = document.querySelector(".docs-version"); if (!picker) return null; picker.open = true;
          const r = picker.querySelector("ul").getBoundingClientRect(); return { left: r.left, right: r.right, width: document.documentElement.clientWidth }; })()`);
        if (!list) { failures.push(`${picker}, ${path}: the page has no version picker`); return; }
        if (list.left < 0 || list.right > list.width) failures.push(`${picker}, ${path}: the list reaches from ${list.left} to ${list.right} px, the window is ${list.width} px wide`);
        await contrast(picker, path)();
      });
    }
  }
  console.log(`   contrast: ${texts} texts in ${views} views of ${pages.length} pages, light and dark, 1280 and 360 px; pseudo-elements, placeholders, search open`);

  // 3. Focus
  for (const [scheme, forced, width] of [["light", false, 1280], ["dark", false, 1280], ["light", true, 1280], ["dark", true, 1280], ["light", false, 768], ["light", false, 360], ["dark", false, 360]]) {
    await page.size(width, width === 360 ? 740 : 900);
    await page.media(scheme, forced);
    for (const path of [base, guide]) {
      const label = `${scheme}${forced ? ", forced colours" : ""} at ${width} px`;
      await view(`focus, ${label}`, path, async () => {
        if (forced && !(await page.run(FORCED))) { failures.push(`focus, ${label}, ${path}: this browser does not force colours, so the view was not checked`); return; }
        await tabWalk(`${label}, ${path}`, { forced, print: walk && path === base });
        if (!forced) await tabWalk(`${label}, ${path}`, { back: true });
      });
    }
  }

  // Every other page once, light at 360 px, forwards.
  await page.size(360, 740);
  await page.media("light");
  for (const path of pages.filter((path) => path !== base && path !== guide)) {
    await view("focus, light at 360 px", path, () => tabWalk(`light at 360 px, ${path}`));
  }

  // 4. The open drawer
  await page.size(360, 740);
  await page.media("light");
  for (const path of [base, guide]) {
    await view("drawer at 360 px", path, async () => {
      const label = `drawer open at 360 px, ${path}`;
      const state = `(() => { const drawer = document.querySelector(".hextra-sidebar-container"), main = document.querySelector("main");
        return (drawer ? drawer.getAttribute("aria-hidden") : "none") + " " + (main ? getComputedStyle(main).visibility : "none"); })()`;
      const before = await page.run(state);
      if (before.startsWith("none")) return; // a site without drawer
      await page.run(`document.querySelector(".hextra-hamburger-menu").click()`);
      await sleep(100);
      const opened = await page.run(state);
      if (!opened.startsWith("false")) { failures.push(`${label}: the menu button did not open the drawer (${opened})`); return; }
      await tabWalk(label, { drawer: true });
      await page.key("Escape", 27);
      await sleep(100);
      const closed = await page.run(state);
      if (closed !== "true visible") failures.push(`${label}: after Escape the drawer and the page are "${closed}", not closed and visible`);
    });
  }

  // 5. Without JavaScript
  await page.scripts(false);
  for (const path of [base, guide]) {
    await view("focus without JavaScript at 360 px", path, () => tabWalk(`without JavaScript at 360 px, ${path}`));
  }
  await page.scripts(true);
  console.log(`   focus: ${stops} tab stops in ${walks} walks: forwards and backwards, light and dark, forced colours, 1280, 768 and 360 px, drawer open, without JavaScript; every other page at 360 px`);

  // 6. Reflow. With a phone's viewport the layout grows with content that is too wide, so both widths are read.
  await page.size(320, 740);
  for (const path of pages) {
    await view("reflow", path, async () => {
      const width = () => page.run(`Math.max(document.documentElement.scrollWidth, document.documentElement.clientWidth)`);
      const wide = await width();
      if (wide > 320) failures.push(`reflow: ${path} is ${wide} px wide in a 320 px window`);
      if (path !== base && path !== guide) return;
      await page.run(`{ const picker = document.querySelector(".docs-version"); if (picker) picker.open = true; }`);
      const open = await width();
      if (open > 320) failures.push(`reflow: ${path} with the version picker open is ${open} px wide in a 320 px window`);
    });
  }
  console.log(`   reflow: ${pages.length} pages at 320 px, version picker open on two of them`);

  // 7. Requests
  await page.size(1280, 900);
  for (const path of older.sort()) await view("requests", path, () => {});
  for (const [address, path] of remote) failures.push(`requests: ${path} asks another host for ${address}`);
  console.log(`   requests: ${asked} recorded, ${remote.size} addresses on another host; ${older.length} more pages of older versions loaded`);

  for (const path of [...notFound].sort()) failures.push(`pages: something asks for ${path}, which the site does not have`);
} catch (error) {
  failures.push(`the checks did not run to the end: ${error.message}`);
}

for (const failure of failures) console.log(`   FAIL: ${failure}`);
await finish(failures.length ? 1 : 0);
