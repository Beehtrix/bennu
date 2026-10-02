// Drives the scratch fixture page with the unmodified client served by live-templ2.
import { createRequire } from 'module';
const E2E = '/Users/bilus/dev/bilus/live-templ2/e2e';
const require = createRequire(E2E + '/package.json');
const { chromium } = require('playwright');

const show = (title, v) => console.log(`\n=== ${title}\n` + (typeof v === 'string' ? v : JSON.stringify(v, null, 2)));

const browser = await chromium.launch();
const page = await browser.newPage();
const errors = [];
const consoleLog = [];
const sent = [];
const received = [];
page.on('pageerror', (e) => errors.push(String(e && e.message || e)));
page.on('console', (m) => consoleLog.push(`[${m.type()}] ${m.text()}`));
page.on('websocket', (ws) => {
  ws.on('framesent', (f) => { if (!String(f.payload).includes('heartbeat')) sent.push(String(f.payload).slice(0, 300)); });
  ws.on('framereceived', (f) => { if (!String(f.payload).includes('"phoenix"')) received.push(String(f.payload).slice(0, 2500)); });
});
await page.goto('http://127.0.0.1:4117/p');
await page.waitForSelector('[data-phx-main].phx-connected', { timeout: 5000 });
await page.waitForTimeout(200);

show('row 1 after the join', await page.evaluate(() => document.getElementById('items-1').outerHTML));
show('join reply (start)', received[0]);

// mark nodes
await page.evaluate(() => {
  const row = document.getElementById('items-1');
  row.__mark = 'row';
  row.querySelectorAll('li.tag').forEach((li, i) => { li.__mark = 'tag' + i; });
  row.querySelector('ul.tags').__mark = 'ul';
  row.querySelector('input.note').__mark = 'input';
});

// client-side state: a JS command written by hand, a native details element, a typed input
await page.click('#items-1 button.js');
await page.click('#items-1 details.native summary');
await page.fill('#items-1 input.note', 'typed');
await page.evaluate(() => document.activeElement && document.activeElement.blur());
await page.waitForTimeout(100);
show('client-side state before the server inserts the row again', await page.evaluate(() => {
  const row = document.getElementById('items-1');
  return { rowClass: row.className, detailsOpen: row.querySelector('details').open, input: row.querySelector('input.note').value };
}));

// the server inserts the row again
await page.click('#items-1 button.toggle');
await page.waitForFunction(() => document.querySelector('#items-1 td.status').textContent === 'active', null, { timeout: 3000 });
show('after toggle: state and node identity', await page.evaluate(() => {
  const row = document.getElementById('items-1');
  const tags = [...row.querySelectorAll('li.tag')];
  return {
    status: row.querySelector('td.status').textContent,
    rowClass: row.className,
    detailsOpen: row.querySelector('details').open,
    input: row.querySelector('input.note').value,
    sameRowNode: row.__mark === 'row',
    sameUlNode: row.querySelector('ul.tags').__mark === 'ul',
    sameInputNode: row.querySelector('input.note').__mark === 'input',
    tagMarks: tags.map((li) => li.__mark || null),
    tagTexts: tags.map((li) => li.textContent),
  };
}));
show('row 1 after toggle', await page.evaluate(() => document.getElementById('items-1').outerHTML));

// nested keyed loop: swap the tags
await page.evaluate(() => {
  const row = document.getElementById('items-1');
  row.querySelectorAll('li.tag').forEach((li, i) => { li.__mark = 'tag' + i; });
});
await page.click('#items-1 button.swap');
await page.waitForTimeout(300);
show('after swap: nested rows', await page.evaluate(() => {
  const row = document.getElementById('items-1');
  const tags = [...row.querySelectorAll('li.tag')];
  return { tagTexts: tags.map((li) => li.textContent), tagMarks: tags.map((li) => li.__mark || null), rowClass: row.className };
}));
show('other rows untouched', await page.evaluate(() => [...document.querySelectorAll('#items > tr')].map((tr) => [tr.id, tr.querySelector('td.status').textContent, [...tr.querySelectorAll('li.tag')].map((li) => li.textContent).join(',')])));
show('frames the client sent', sent);
show('last reply', received[received.length - 1]);
show('page errors', errors);
show('console', consoleLog);
await browser.close();
