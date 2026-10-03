// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('livetempl-e2e/test-fixtures');
const { syncLV } = require('livetempl-e2e/utils');

// syncLV after the click waits for the ack, and the observer catches
// the phx-error class a crash recovery would set in between.
test('counter: a click increments the count', async ({ page }) => {
  await page.addInitScript(() => {
    window.__phxError = false;
    document.addEventListener('DOMContentLoaded', () => {
      const container = document.querySelector('[data-phx-main]');
      new MutationObserver(() => {
        if (container.classList.contains('phx-error')) window.__phxError = true;
      }).observe(container, { attributes: true, attributeFilter: ['class'] });
    });
  });

  const resp = await page.goto('/counter');
  expect(resp.status()).toBe(200);
  await syncLV(page);

  await page.click('#counter button[phx-click="counter:Inc"]');
  await syncLV(page);
  await expect(page.locator('#counter .count')).toHaveText('1');

  // Back to zero: the second diff exists only if the first render
  // became the baseline, so a stale baseline leaves the DOM at 1.
  await page.click('#counter button[phx-click="counter:Dec"]');
  await syncLV(page);
  await expect(page.locator('#counter .count')).toHaveText('0');

  expect(await page.evaluate(() => window.__phxError)).toBe(false);
});
