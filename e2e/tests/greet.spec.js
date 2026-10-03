// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('livetempl-e2e/test-fixtures');
const { syncLV } = require('livetempl-e2e/utils');

// The onclick call follows the state, and the dead render's function runs it.
test('greet: a script attribute calls with the current argument', async ({ page }) => {
  const resp = await page.goto('/greet');
  expect(resp.status()).toBe(200);
  await syncLV(page);

  await page.click('#hello');
  await expect(page.locator('#out')).toHaveText('hi alice');
  await page.click('#rename');
  await syncLV(page);
  await page.click('#hello');
  await expect(page.locator('#out')).toHaveText('hi bob');
});
