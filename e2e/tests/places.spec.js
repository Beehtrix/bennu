// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('Bennu-e2e/test-fixtures');
const { syncLV } = require('Bennu-e2e/utils');

// Feature: Radio groups the page leaves out or disables

test.beforeEach(async ({ page }) => {
  // Given the radio places form is open
  const resp = await page.goto('/radio-places');
  expect(resp.status()).toBe(200);
  await syncLV(page);
});

test('radio places: a change keeps the choices of left out and disabled groups', async ({ page }) => {
  // When the user types "x" into the note input
  await page.fill('#places input[name=note]', 'x');
  await syncLV(page);
  // Then the shade field holds "dark"
  await expect(page.locator('#shade')).toHaveText('dark');
  // And the size field holds "l"
  await expect(page.locator('#size')).toHaveText('l');
  // And the fit field holds "slim"
  await expect(page.locator('#fit')).toHaveText('slim');
});
