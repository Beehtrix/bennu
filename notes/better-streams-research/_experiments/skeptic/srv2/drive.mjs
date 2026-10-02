import { createRequire } from 'module';
const E2E = '/Users/bilus/dev/bilus/live-templ2/e2e';
const require = createRequire(E2E + '/package.json');
const { chromium } = require('playwright');
const show = (title, v) => console.log(`\n=== ${title}\n` + (typeof v === 'string' ? v : JSON.stringify(v, null, 2)));
const rows = (page) => page.evaluate(() => ({
  left: [...document.querySelectorAll('#left li')].map((li) => [li.id, li.querySelector('.name').textContent, li.querySelector('.status').textContent]),
  right: [...document.querySelectorAll('#right li')].map((li) => [li.id, li.querySelector('.name').textContent, li.querySelector('.status').textContent]),
}));
const browser = await chromium.launch();
for (const path of ['/same', '/distinct']) {
  const page = await browser.newPage();
  const errors = [];
  page.on('pageerror', (e) => errors.push(String(e && e.message || e)));
  await page.goto('http://127.0.0.1:4118' + path);
  await page.waitForSelector('[data-phx-main].phx-connected', { timeout: 5000 });
  await page.waitForTimeout(300);
  console.log('\n########## ' + path);
  show('rows after the join', await rows(page));
  await page.click('#right li button.remove');
  await page.waitForTimeout(400);
  show('rows after a click on remove in the right panel', await rows(page));
  show('page errors', errors);
  await page.close();
}
await browser.close();
