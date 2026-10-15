// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('Bennu-e2e/test-fixtures');
const { syncLV } = require('Bennu-e2e/utils');

// Feature: A form field's handler with a value
//   A form's submit calls a method of the form's own field with a value from the template.

test.beforeEach(async ({ page }) => {
  // Given the form value page is open
  const resp = await page.goto('/form-value');
  expect(resp.status()).toBe(200);
  await syncLV(page);
});

test('form value: a form field\'s method gets the form and the value', async ({ page }) => {
  // When the user types "Ada" and submits the form
  await page.fill('#top input[name=name]', 'Ada');
  await page.press('#top input[name=name]', 'Enter');
  await syncLV(page);
  // Then the page reads "Ada 5"
  await expect(page.locator('#top-saved')).toHaveText('Ada 5');
});
