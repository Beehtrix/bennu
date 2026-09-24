// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('../test-fixtures');
const { syncLV } = require('../utils');

// The hand's component is written by hand, so livegen inlined nothing and
// the click reaches the hand through the generated DispatchTarget.
test('walk: a click reaches a nested component through the walk', async ({ page }) => {
  const resp = await page.goto('/walk');
  expect(resp.status()).toBe(200);
  await syncLV(page);

  await expect(page.locator('#walk button')).toHaveAttribute('phx-click', 'Hand/hand:Inc');
  await page.click('#walk button');
  await syncLV(page);
  await expect(page.locator('#walk .count')).toHaveText('1');
});
