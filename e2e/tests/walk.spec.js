// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('livetempl-e2e/test-fixtures');
const { syncLV } = require('livetempl-e2e/utils');

// Another package's component is not inlined, so its click uses the lookup.
test('walk: a click reaches a component of another package', async ({ page }) => {
  const resp = await page.goto('/walk');
  expect(resp.status()).toBe(200);
  await syncLV(page);

  await expect(page.locator('#walk button')).toHaveAttribute('phx-click', 'Hand/Hand:Inc');
  await page.click('#walk button');
  await syncLV(page);
  await expect(page.locator('#walk .count')).toHaveText('1');
});
