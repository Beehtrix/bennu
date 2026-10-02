// Experiment harness: runs the unmodified Phoenix LiveView 1.2.8 client in
// headless Chromium against a scripted fake server. Nothing in the repository
// is written; the client bundles are only read from e2e/node_modules.
import { createRequire } from 'module';
import fs from 'fs';

const E2E = '/Users/bilus/dev/bilus/live-templ2/e2e';
const require = createRequire(E2E + '/package.json');
const { chromium } = require('playwright');

const phoenixJs = fs.readFileSync(E2E + '/node_modules/phoenix/priv/static/phoenix.mjs', 'utf8');
const lvJs = fs.readFileSync(
  E2E + '/node_modules/phoenix_live_view/priv/static/phoenix_live_view.esm.js', 'utf8');

export const VIEW_ID = 'phx-F1';
export const TOPIC = 'lv:' + VIEW_ID;

function pageHtml(deadBody) {
  return `<!doctype html>
<html><head><meta charset="utf-8"><title>exp</title></head>
<body>
<div id="${VIEW_ID}" data-phx-main data-phx-session="sess" data-phx-static="stat">${deadBody}</div>
<script type="module">
import {Socket} from "/phoenix.mjs";
import {LiveSocket} from "/phoenix_live_view.esm.js";
const liveSocket = new LiveSocket("/live", Socket, {params: {_csrf_token: "x"}});
window.liveSocket = liveSocket;
window.diagnostics = [];
window.addEventListener("phx:live-view:diagnostic", (e) => {
  try { window.diagnostics.push({code: e.detail.code, level: e.detail.level, message: e.detail.message}); } catch (_) {}
});
liveSocket.connect();
</script>
</body></html>`;
}

// scenario: {name, dead, rendered, onEvent(event, payload, api), steps: async (api) => {}}
export async function runScenario(scenario) {
  const browser = await chromium.launch();
  const context = await browser.newContext();
  const page = await context.newPage();
  const frames = [];    // everything the client sent
  const consoleLog = [];
  const pageErrors = [];
  let socketRoute = null;
  let joinRef = null;
  let joins = 0;
  let navigations = 0;

  page.on('console', (m) => consoleLog.push(`[${m.type()}] ${m.text()}`));
  page.on('pageerror', (e) => pageErrors.push(String(e && e.message || e)));
  page.on('framenavigated', (f) => { if (f === page.mainFrame()) navigations++; });

  await page.route('http://lv.test/**', (route) => {
    const url = new URL(route.request().url());
    if (url.pathname === '/phoenix.mjs') {
      return route.fulfill({ contentType: 'text/javascript', body: phoenixJs });
    }
    if (url.pathname === '/phoenix_live_view.esm.js') {
      return route.fulfill({ contentType: 'text/javascript', body: lvJs });
    }
    if (url.pathname === '/page') {
      return route.fulfill({ contentType: 'text/html', body: pageHtml(scenario.dead || '') });
    }
    return route.fulfill({ status: 404, body: 'not found' });
  });

  const api = {
    page,
    frames,
    consoleLog,
    pageErrors,
    push(diff) {
      socketRoute.send(JSON.stringify([null, null, TOPIC, 'diff', diff]));
    },
    sendRaw(frame) {
      socketRoute.send(JSON.stringify(frame));
    },
    joinRef: () => joinRef,
    joins: () => joins,
    navigations: () => navigations,
    async settle(ms = 150) { await page.waitForTimeout(ms); },
    async html(selector) {
      return page.evaluate((s) => {
        const el = document.querySelector(s);
        return el ? el.outerHTML : null;
      }, selector);
    },
    async diagnostics() { return page.evaluate(() => window.diagnostics); },
    clientFrames(filter) {
      return frames.filter((f) => f.topic !== 'phoenix' && (!filter || filter(f)));
    },
  };

  await page.routeWebSocket(/\/live\/websocket/, (ws) => {
    socketRoute = ws;
    ws.onMessage((message) => {
      const [jr, ref, topic, event, payload] = JSON.parse(message);
      frames.push({ joinRef: jr, ref, topic, event, payload });
      const reply = (response, status = 'ok') =>
        ws.send(JSON.stringify([jr, ref, topic, 'phx_reply', { status, response }]));
      if (topic === 'phoenix') return reply({});
      if (event === 'phx_join') {
        joinRef = jr;
        joins++;
        const rendered = typeof scenario.rendered === 'function' ? scenario.rendered(joins) : scenario.rendered;
        return reply({ rendered: JSON.parse(JSON.stringify(rendered)), liveview_version: '1.2.8' });
      }
      if (event === 'phx_leave') return reply({});
      const r = scenario.onEvent ? scenario.onEvent(event, payload, { reply, ws, jr, ref, topic }) : undefined;
      if (r && r.noReply) return;
      if (r && r.handled) return;
      return reply(r === undefined ? {} : r);
    });
  });

  await page.goto('http://lv.test/page');
  await page.waitForSelector(`#${VIEW_ID}.phx-connected`, { timeout: 5000 });
  let result;
  try {
    result = await scenario.steps(api);
  } finally {
    await browser.close();
  }
  return result;
}

export function show(title, value) {
  console.log(`\n=== ${title}`);
  console.log(typeof value === 'string' ? value : JSON.stringify(value, null, 2));
}
