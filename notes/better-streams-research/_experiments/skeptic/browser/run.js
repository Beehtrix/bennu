const { chromium } = require('/Users/bilus/dev/bilus/live-templ2/e2e/node_modules/playwright');
const base = process.argv[2];

const sync = async (page) => {
  await page.waitForSelector('.phx-connected', { timeout: 5000 });
  await page.waitForFunction(() => document.querySelectorAll('.phx-click-loading, .phx-submit-loading, .phx-change-loading').length === 0, null, { timeout: 5000 });
  await page.waitForTimeout(150);
};

const open = async (browser, path) => {
  const page = await browser.newPage();
  const errors = [];
  page.on('pageerror', (e) => errors.push('pageerror: ' + e.message));
  page.on('console', (m) => { if (m.type() === 'error') errors.push('console: ' + m.text()); });
  await page.goto(base + path);
  await sync(page);
  return { page, errors };
};

(async () => {
  const browser = await chromium.launch();
  const out = {};

  // JS commands in a stream row
  {
    const { page, errors } = await open(browser, '/js');
    const r = {};
    r.attrConst = await page.locator('#users-1 .viaconst').getAttribute('phx-click');
    r.attrPlain = await page.locator('#users-2 .viaplain').getAttribute('phx-click');
    await page.locator('#users-1 .viaconst').click();
    await page.waitForTimeout(200);
    r.row1ClassAfterConst = await page.locator('#users-1').getAttribute('class');
    await page.locator('#users-2 .viaplain').click();
    await page.waitForTimeout(200);
    r.row2ClassAfterPlain = await page.locator('#users-2').getAttribute('class');
    await page.locator('#users-1 .touch').click();
    await sync(page);
    r.row1NameAfterTouch = await page.locator('#users-1 .name').textContent();
    r.row1ClassAfterTouch = await page.locator('#users-1').getAttribute('class');
    r.errors = errors;
    out.js = r;
    await page.close();
  }

  // a keyed loop nested in a stream row
  {
    const { page, errors } = await open(browser, '/nested');
    const r = {};
    const tags = (id) => page.locator(`#${id} .tag`).allTextContents();
    r.joined = { 'users-1': await tags('users-1'), 'users-2': await tags('users-2') };
    r.rowOrder = await page.locator('#users tr').evaluateAll((els) => els.map((e) => e.id));
    await page.locator('#users-2 .addtag').click();
    await sync(page);
    r.afterFirstAdd = { 'users-1': await tags('users-1'), 'users-2': await tags('users-2') };
    await page.locator('#users-2 .addtag').click();
    await sync(page);
    r.afterSecondAdd = { 'users-1': await tags('users-1'), 'users-2': await tags('users-2') };
    await page.locator('#users-1 .addtag').click();
    await sync(page);
    r.afterAddOnRow1 = { 'users-1': await tags('users-1'), 'users-2': await tags('users-2') };
    r.html = await page.locator('#users').innerHTML();
    r.errors = errors;
    out.nested = r;
    await page.close();
  }

  // a form in every stream row, one form struct
  {
    const { page, errors } = await open(browser, '/form');
    const r = {};
    await page.locator('#users-2 input[name=name]').fill('hopper');
    await page.locator('#users-2 button[type=submit]').click();
    await sync(page);
    r.names = await page.locator('#users .name').allTextContents();
    r.last = await page.locator('#last').textContent();
    r.row1Input = await page.locator('#users-1 input[name=name]').inputValue();
    r.row2Input = await page.locator('#users-2 input[name=name]').inputValue();
    await page.locator('#users-1 input[name=name]').fill('lovelace');
    await page.locator('#users-1 button[type=submit]').click();
    await sync(page);
    r.namesAfterSecond = await page.locator('#users .name').allTextContents();
    r.lastAfterSecond = await page.locator('#last').textContent();
    r.errors = errors;
    out.form = r;
    await page.close();
  }

  // a nested live component holding a stream, called twice
  for (const path of ['/panels', '/panels-dup']) {
    const { page, errors } = await open(browser, path);
    const r = {};
    const rows = (list) => page.locator(`#${list} li`).evaluateAll((els) => els.map((e) => e.id + ':' + e.querySelector('.name').textContent + ':' + e.querySelector('.status').textContent));
    r.joinedLeft = await rows('users-Left');
    r.joinedRight = await rows('users-Right');
    await page.locator('#users-Left li').nth(1).locator('.toggle').click();
    await sync(page);
    r.afterLeftToggle = { left: await rows('users-Left'), right: await rows('users-Right') };
    await page.locator('#users-Right li').nth(0).locator('.toggle').click();
    await sync(page);
    r.afterRightToggle = { left: await rows('users-Left'), right: await rows('users-Right') };
    r.errors = errors;
    out[path] = r;
    await page.close();
  }

  // a plain component's button bound to the page's handler
  {
    const { page, errors } = await open(browser, '/plain');
    const r = {};
    await page.locator('#users-2 .toggle').click();
    await sync(page);
    r.status = await page.locator('#users .status').allTextContents();
    r.errors = errors;
    out.plain = r;
    await page.close();
  }

  console.log(JSON.stringify(out, null, 2));
  await browser.close();
})().catch((e) => { console.error('FAILED', e); process.exit(1); });
