// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('../test-fixtures');
const { syncLV } = require('../utils');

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
