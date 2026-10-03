// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('livetempl-e2e/test-fixtures');
const { syncLV } = require('livetempl-e2e/utils');

// The same observer as the hello spec: it attaches on
// DOMContentLoaded and records everything the join changes beyond
// the container's own attributes.
test('counter: the dynamic slots join quietly', async ({ page }) => {
  await page.addInitScript(() => {
    window.__mutations = [];
    document.addEventListener('DOMContentLoaded', () => {
      const container = document.querySelector('[data-phx-main]');
      new MutationObserver((muts) => {
        for (const m of muts) {
          if (m.target === container && m.type === 'attributes') continue;
          window.__mutations.push({type: m.type, target: m.target.nodeName});
        }
      }).observe(container, {subtree: true, childList: true, attributes: true, characterData: true});
    });
  });

  const resp = await page.goto('/counter');
  expect(resp.status()).toBe(200);

  await syncLV(page);

  expect(await page.evaluate(() => window.__mutations)).toEqual([]);
  await expect(page.locator('#counter .count')).toHaveText('0');
  await expect(page.locator('#counter button[phx-click="counter:Dec"]')).toHaveText('-');
  await expect(page.locator('#counter button[phx-click="counter:Inc"]')).toHaveText('+');
});
