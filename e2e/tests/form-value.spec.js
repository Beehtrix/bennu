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

test('form value: a form in a component calls its field\'s method with the value', async ({ page }) => {
  // When the user types "Grace" in the box's inner form and submits it
  await page.fill('#inner input[name=name]', 'Grace');
  await page.press('#inner input[name=name]', 'Enter');
  await syncLV(page);
  // Then the box reads "Grace 7"
  await expect(page.locator('#inner-saved')).toHaveText('Grace 7');
});

test('form value: a form in a component calls the component\'s method', async ({ page }) => {
  // When the user types "Lin" in the box's note form and submits it
  await page.fill('#note input[name=name]', 'Lin');
  await page.press('#note input[name=name]', 'Enter');
  await syncLV(page);
  // Then the box keeps "Lin"
  await expect(page.locator('#kept')).toHaveText('Lin');
});
