// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('../test-fixtures');
const { syncLV } = require('../utils');

// The style's media and the script's data-count follow the state through a click.
test('raw: attributes of style and script elements follow the state', async ({ page }) => {
  const resp = await page.goto('/raw');
  expect(resp.status()).toBe(200);
  await syncLV(page);

  const styled = page.locator('#raw .styled');
  await expect(styled).toHaveCSS('color', 'rgb(255, 0, 0)');
  await expect(page.locator('#raw script')).toHaveAttribute('data-count', '0');
  await page.click('#raw button');
  await syncLV(page);
  await expect(page.locator('#raw style')).toHaveAttribute('media', 'not all');
  await expect(styled).toHaveCSS('color', 'rgb(0, 0, 0)');
  await expect(page.locator('#raw script')).toHaveAttribute('data-count', '1');
});
