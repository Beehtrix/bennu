// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('../test-fixtures');
const { syncLV } = require('../utils');

// Two instances of one component type on a page: a click on the right
// one reaches the right one and nothing else.
test('board: a click reaches the instance it names', async ({ page }) => {
  const resp = await page.goto('/board');
  expect(resp.status()).toBe(200);
  await syncLV(page);

  await expect(page.locator('#right button')).toHaveAttribute('phx-click', 'Right/cell:Inc');
  await page.click('#right button');
  await syncLV(page);
  await expect(page.locator('#right .count')).toHaveText('1');
  await expect(page.locator('#left .count')).toHaveText('0');
});
