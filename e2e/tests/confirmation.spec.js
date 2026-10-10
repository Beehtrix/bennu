// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('Bennu-e2e/test-fixtures');
const { syncLV } = require('Bennu-e2e/utils');

const input = (name) => `#confirmation input[name=${name}]`;
const message = (name) => `#confirmation .error[data-for=${name}]`;
const submit = '#confirmation button[type=submit]';

// Feature: A save that changes the fields and validates them again

test.beforeEach(async ({ page }) => {
  // Given the confirmation form is open
  const resp = await page.goto('/confirmation');
  expect(resp.status()).toBe(200);
  await syncLV(page);
});

test('confirmation: a save validates the lowercased emails', async ({ page }) => {
  // When the user types "ada@example.com" into the email input
  await page.fill(input('email'), 'ada@example.com');
  // And the user types "bob@example.com" into the confirm input
  await page.fill(input('confirm'), 'bob@example.com');
  // And the user clicks "Save"
  await page.click(submit);
  await syncLV(page);
  // Then the confirm message is "must match"
  await expect(page.locator(message('confirm'))).toHaveText('must match');
  // And the saved email is empty
  await expect(page.locator('#saved')).toHaveText('');
  // When the user types "Ada@example.com" into the email input
  await page.fill(input('email'), 'Ada@example.com');
  // And the user types "ada@example.com" into the confirm input
  await page.fill(input('confirm'), 'ada@example.com');
  // And the user clicks "Save"
  await page.click(submit);
  await syncLV(page);
  // Then the confirm message is empty
  await expect(page.locator(message('confirm'))).toHaveText('');
  // And the saved email is "ada@example.com"
  await expect(page.locator('#saved')).toHaveText('ada@example.com');
  // And the email input shows "ada@example.com"
  await expect(page.locator(input('email'))).toHaveValue('ada@example.com');
});
