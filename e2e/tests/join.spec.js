// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('livetempl-e2e/test-fixtures');
const { syncLV } = require('livetempl-e2e/utils');

// The observer is planted from outside the page. It attaches on
// DOMContentLoaded, after the boot script runs and at least one round
// trip before any patch could arrive.
test('join: the page goes live and nothing changes', async ({ page }) => {
  await page.addInitScript(() => {
    window.__mutations = [];
    document.addEventListener('DOMContentLoaded', () => {
      const container = document.querySelector('[data-phx-main]');
      new MutationObserver((muts) => {
        for (const m of muts) {
          if (m.target === container && m.type === 'attributes') continue;
          window.__mutations.push({ type: m.type, target: m.target.nodeName });
        }
      }).observe(container, { subtree: true, childList: true, attributes: true, characterData: true });
    });
  });

  const resp = await page.goto('/hello');
  expect(resp.status()).toBe(200);

  await syncLV(page);

  expect(await page.evaluate(() => window.__mutations)).toEqual([]);
  await expect(page.locator('[data-phx-main]')).toHaveText('Hello, world!');
});

// POST /restart ends the fixture process on port 4006. Its wrapper starts
// a new process whose signing secret cannot verify the open page's tokens.
test('join: an open page reloads after the server restarts', async ({ page, request }) => {
  await page.goto('http://127.0.0.1:4006/hello');
  await syncLV(page);
  const reloaded = page.waitForEvent('load', { timeout: 10000 });
  await request.post('http://127.0.0.1:4006/restart');
  await reloaded;
  await syncLV(page);
  await expect(page.locator('[data-phx-main]')).toHaveText('Hello, world!');
});
