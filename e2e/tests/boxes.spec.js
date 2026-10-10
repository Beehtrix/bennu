// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('Bennu-e2e/test-fixtures');
const { syncLV } = require('Bennu-e2e/utils');

// Feature: Checkboxes the page locks or puts outside their form

test.beforeEach(async ({ page }) => {
  // Given the checkbox places form is open
  const resp = await page.goto('/checkbox-places');
  expect(resp.status()).toBe(200);
  await syncLV(page);
});

test('checkbox places: a change keeps the field of a locked box', async ({ page }) => {
  // When the user types "x" into the note input
  await page.fill('#prefs input[name=note]', 'x');
  await syncLV(page);
  // Then the agree field holds true
  await expect(page.locator('#agree')).toHaveText('true');
});

test('checkbox places: unchecking a box outside its form clears its field', async ({ page }) => {
  // When the user clicks the checked news box
  await page.click('input[type=checkbox][name=news]');
  await syncLV(page);
  // Then the news field holds false
  await expect(page.locator('#news')).toHaveText('false');
});
