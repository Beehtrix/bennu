// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('livetempl-e2e/test-fixtures');
const { syncLV } = require('livetempl-e2e/utils');

// A click changes barWidth's argument, and the element takes the new style.
test('bar: a css argument that changes restyles the element', async ({ page }) => {
  const resp = await page.goto('/bar');
  expect(resp.status()).toBe(200);
  await syncLV(page);

  const fill = page.locator('#bar .fill');
  await expect(fill).toHaveCSS('width', '100px');
  await expect(page.locator('#bar .label')).toHaveCSS('font-weight', '400');
  await page.click('#bar button');
  await syncLV(page);
  await expect(fill).toHaveText('150');
  await expect(fill).toHaveCSS('width', '150px');
  await expect(page.locator('#bar .label')).toHaveCSS('font-weight', '700');
  await expect(page.locator('#bar style')).toHaveCount(1);
});
