// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('../test-fixtures');
const { syncLV } = require('../utils');

// The component's package prevents inlining into the page's table.
// The click reaches Hand through the page's generated DispatchTarget.
test('walk: a click reaches a nested component through the walk', async ({ page }) => {
  const resp = await page.goto('/walk');
  expect(resp.status()).toBe(200);
  await syncLV(page);

  await expect(page.locator('#walk button')).toHaveAttribute('phx-click', 'Hand/Hand:Inc');
  await page.click('#walk button');
  await syncLV(page);
  await expect(page.locator('#walk .count')).toHaveText('1');
});
