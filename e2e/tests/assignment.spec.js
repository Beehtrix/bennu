// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('Bennu-e2e/test-fixtures');
const { syncLV } = require('Bennu-e2e/utils');

const input = (name) => `#assignment input[name=${name}]`;

// Feature: A form field set outside the form's events

test.beforeEach(async ({ page }) => {
  // Given the assignment form is open
  const resp = await page.goto('/assignment');
  expect(resp.status()).toBe(200);
  await syncLV(page);
});

test('assignment: a click handler sets a form field, and its input shows it', async ({ page }) => {
  // Then the name input shows "Ada"
  await expect(page.locator(input('name'))).toHaveValue('Ada');
  // When the user clicks "Fill"
  await page.click('#fill');
  await syncLV(page);
  // Then the name input shows "Grace"
  await expect(page.locator(input('name'))).toHaveValue('Grace');
  // When the user types "hello" into the note input
  await page.fill(input('note'), 'hello');
  await syncLV(page);
  // Then the name field holds "Grace"
  await expect(page.locator('#name')).toHaveText('Grace');
  // And the name input shows "Grace"
  await expect(page.locator(input('name'))).toHaveValue('Grace');
});
