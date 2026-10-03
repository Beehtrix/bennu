// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('livetempl-e2e/test-fixtures');
const { syncLV } = require('livetempl-e2e/utils');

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

// The HTML comment stays through the join and a patch, and the Go comment stays out.
test('raw: an HTML comment stays in the page and a Go comment stays out', async ({ page }) => {
  await page.goto('/raw');
  await syncLV(page);
  const raw = page.locator('#raw');
  expect(await raw.innerHTML()).toContain('<!-- data for scripts -->');
  await page.click('#raw button');
  await syncLV(page);
  await expect(page.locator('#raw script')).toHaveAttribute('data-count', '1');
  expect(await raw.innerHTML()).toContain('<!-- data for scripts -->');
  expect(await raw.innerHTML()).not.toContain('The style follows');
});

// A variable of a Go code block renders, and follows the state through a click.
test('raw: a Go code block computes a value that follows the state', async ({ page }) => {
  await page.goto('/raw');
  await syncLV(page);
  await expect(page.locator('#raw .doubled')).toHaveText('0');
  await page.click('#raw button');
  await syncLV(page);
  await expect(page.locator('#raw .doubled')).toHaveText('2');
});
