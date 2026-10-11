// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('Bennu-e2e/test-fixtures');
const { syncLV } = require('Bennu-e2e/utils');

const input = (name) => `#signup input[name=${name}]`;
const checkbox = (name) => `#signup input[type=checkbox][name=${name}]`;
const message = (name) => `#signup .error[data-for=${name}]`;
const submit = '#signup button[type=submit]';

// Feature: Signup messages during typing
//   The signup form binds phx-change to Validate and phx-submit to Save.

test.beforeEach(async ({ page }) => {
  // Given the signup form with phx-change is open
  const resp = await page.goto('/signup');
  expect(resp.status()).toBe(200);
  await syncLV(page);
});

test('signup: each input shows its own message during typing', async ({ page }) => {
  // When the user types "ada" into the email input
  await page.fill(input('email'), 'ada');
  await syncLV(page);
  // Then the email message is "must contain @"
  await expect(page.locator(message('email'))).toHaveText('must contain @');
  // And the age message is empty
  await expect(page.locator(message('age'))).toHaveText('');
  // And the agree message is empty
  await expect(page.locator(message('agree'))).toHaveText('');
  // When the user types "forty" into the age input
  await page.fill(input('age'), 'forty');
  await syncLV(page);
  // Then the age message is "must be a whole number"
  await expect(page.locator(message('age'))).toHaveText('must be a whole number');
  // And the email message is "must contain @"
  await expect(page.locator(message('email'))).toHaveText('must contain @');
  // When the user types "ada@example.com" into the email input
  await page.fill(input('email'), 'ada@example.com');
  await syncLV(page);
  // Then the email message is empty
  await expect(page.locator(message('email'))).toHaveText('');
  // And the age input shows "forty"
  await expect(page.locator(input('age'))).toHaveValue('forty');
  // And the age message is "must be a whole number"
  await expect(page.locator(message('age'))).toHaveText('must be a whole number');
  // When the user types "3" into the age input
  await page.fill(input('age'), '3');
  await syncLV(page);
  // Then the age message is "must be 18 or older"
  await expect(page.locator(message('age'))).toHaveText('must be 18 or older');
  // When the user clears the age input
  await page.fill(input('age'), '');
  await syncLV(page);
  // Then the age message is "is required"
  await expect(page.locator(message('age'))).toHaveText('is required');
});

test('signup: a failed submit shows every message, and each correction clears its own message', async ({ page }) => {
  // When the user clicks "Sign up"
  await page.click(submit);
  await syncLV(page);
  // Then the email message is "must contain @"
  await expect(page.locator(message('email'))).toHaveText('must contain @');
  // And the age message is "is required"
  await expect(page.locator(message('age'))).toHaveText('is required');
  // And the agree message is "must be accepted"
  await expect(page.locator(message('agree'))).toHaveText('must be accepted');
  // And the saved email is empty
  await expect(page.locator('#saved')).toHaveText('');
  // When the user types "ada@example.com" into the email input
  await page.fill(input('email'), 'ada@example.com');
  await syncLV(page);
  // Then the email message is empty
  await expect(page.locator(message('email'))).toHaveText('');
  // And the age message is "is required"
  await expect(page.locator(message('age'))).toHaveText('is required');
  // And the agree message is "must be accepted"
  await expect(page.locator(message('agree'))).toHaveText('must be accepted');
  // When the user types "30" into the age input
  await page.fill(input('age'), '30');
  await syncLV(page);
  // Then the age message is empty
  await expect(page.locator(message('age'))).toHaveText('');
  // And the agree message is "must be accepted"
  await expect(page.locator(message('agree'))).toHaveText('must be accepted');
  // When the user checks the agree box
  await page.check(checkbox('agree'));
  await syncLV(page);
  // And the user clicks "Sign up"
  await page.click(submit);
  await syncLV(page);
  // Then the saved email is "ada@example.com"
  await expect(page.locator('#saved')).toHaveText('ada@example.com');
  // And the email and age inputs are empty
  await expect(page.locator(input('email'))).toHaveValue('');
  await expect(page.locator(input('age'))).toHaveValue('');
  // And the agree box is unchecked
  await expect(page.locator(checkbox('agree'))).not.toBeChecked();
  // And every message is empty
  for (const name of ['email', 'age', 'agree']) {
    await expect(page.locator(message(name))).toHaveText('');
  }
});

test('signup: a submit runs Save for a malformed age and for an unchecked box', async ({ page }) => {
  // When the user types "ada@example.com" into the email input
  await page.fill(input('email'), 'ada@example.com');
  await syncLV(page);
  // And the user types "forty" into the age input
  await page.fill(input('age'), 'forty');
  await syncLV(page);
  // And the user clicks "Sign up"
  await page.click(submit);
  await syncLV(page);
  // Then the agree message is "must be accepted"
  await expect(page.locator(message('agree'))).toHaveText('must be accepted');
  // And the age message is "must be a whole number"
  await expect(page.locator(message('age'))).toHaveText('must be a whole number');
  // And the saved email is empty
  await expect(page.locator('#saved')).toHaveText('');
  // And Save ran once
  await expect(page.locator('#submits')).toHaveText('1');
  // When the user types "30" into the age input
  await page.fill(input('age'), '30');
  await syncLV(page);
  // And the user checks the agree box
  await page.check(checkbox('agree'));
  await syncLV(page);
  // And the user unchecks the agree box
  await page.uncheck(checkbox('agree'));
  await syncLV(page);
  // And the user clicks "Sign up"
  await page.click(submit);
  await syncLV(page);
  // Then the agree message is "must be accepted"
  await expect(page.locator(message('agree'))).toHaveText('must be accepted');
  // And the age message is empty
  await expect(page.locator(message('age'))).toHaveText('');
  // And the saved email is empty
  await expect(page.locator('#saved')).toHaveText('');
  // And Save ran twice
  await expect(page.locator('#submits')).toHaveText('2');
});
