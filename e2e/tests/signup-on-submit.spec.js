// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('livetempl-e2e/test-fixtures');
const { syncLV } = require('livetempl-e2e/utils');

const input = (name) => `#signup input[name=${name}]`;
const checkbox = (name) => `#signup input[type=checkbox][name=${name}]`;
const message = (name) => `#signup .error[data-for=${name}]`;
const submit = '#signup button[type=submit]';

// Feature: Signup messages on submit
//   The same form without phx-change. The client does not send an event before a submit.

test.beforeEach(async ({ page }) => {
  // Given the signup form without phx-change is open
  const resp = await page.goto('/signup-on-submit');
  expect(resp.status()).toBe(200);
  await syncLV(page);
});

test('signup on submit: messages change only on a submit', async ({ page }) => {
  // When the user types "ada" into the email input
  await page.fill(input('email'), 'ada');
  await syncLV(page);
  // And the user types "forty" into the age input
  await page.fill(input('age'), 'forty');
  await syncLV(page);
  // Then every message is empty
  for (const name of ['email', 'age', 'agree']) {
    await expect(page.locator(message(name))).toHaveText('');
  }
  // When the user clicks "Sign up"
  await page.click(submit);
  await syncLV(page);
  // Then the email message is "must contain @"
  await expect(page.locator(message('email'))).toHaveText('must contain @');
  // And the age message is "must be a whole number"
  await expect(page.locator(message('age'))).toHaveText('must be a whole number');
  // And the agree message is "must be accepted"
  await expect(page.locator(message('agree'))).toHaveText('must be accepted');
  // And the saved email is empty
  await expect(page.locator('#saved')).toHaveText('');
  // When the user types "ada@example.com" into the email input
  await page.fill(input('email'), 'ada@example.com');
  await syncLV(page);
  // Then the email message is "must contain @"
  await expect(page.locator(message('email'))).toHaveText('must contain @');
  // And the age message is "must be a whole number"
  await expect(page.locator(message('age'))).toHaveText('must be a whole number');
  // And the agree message is "must be accepted"
  await expect(page.locator(message('agree'))).toHaveText('must be accepted');
  // When the user clicks "Sign up"
  await page.click(submit);
  await syncLV(page);
  // Then the email message is empty
  await expect(page.locator(message('email'))).toHaveText('');
  // And the age message is "must be a whole number"
  await expect(page.locator(message('age'))).toHaveText('must be a whole number');
  // And the agree message is "must be accepted"
  await expect(page.locator(message('agree'))).toHaveText('must be accepted');
  // When the user types "30" into the age input
  await page.fill(input('age'), '30');
  await syncLV(page);
  // And the user checks the agree box
  await page.check(checkbox('agree'));
  await syncLV(page);
  // And the user clicks "Sign up"
  await page.click(submit);
  await syncLV(page);
  // Then the saved email is "ada@example.com"
  await expect(page.locator('#saved')).toHaveText('ada@example.com');
  // And every message is empty
  for (const name of ['email', 'age', 'agree']) {
    await expect(page.locator(message(name))).toHaveText('');
  }
});
