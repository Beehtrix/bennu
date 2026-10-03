// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('livetempl-e2e/test-fixtures');
const { syncLV } = require('livetempl-e2e/utils');

// Two components of one type on a page: a click on the right
// one reaches the right one and nothing else.
test('board: a click reaches the component it names', async ({ page }) => {
  const resp = await page.goto('/board');
  expect(resp.status()).toBe(200);
  await syncLV(page);

  await expect(page.locator('#right button')).toHaveAttribute('phx-click', 'Right/cell:Inc');
  await page.click('#right button');
  await syncLV(page);
  await expect(page.locator('#right .count')).toHaveText('1');
  await expect(page.locator('#left .count')).toHaveText('0');
});
