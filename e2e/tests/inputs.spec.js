// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('Bennu-e2e/test-fixtures');
const { syncLV } = require('Bennu-e2e/utils');

const note = '#note input[name=body]';
const title = '#title input[name=body]';

// Feature: Input events inside a form

test.beforeEach(async ({ page }) => {
  // Given the input events page is open
  const resp = await page.goto('/input-events');
  expect(resp.status()).toBe(200);
  await syncLV(page);
});

test('input events: a blur runs its handler without a decode', async ({ page }) => {
  // When the user types "hello" into the note input
  await page.fill(note, 'hello');
  // And the note input loses the focus
  await page.locator(note).blur();
  await syncLV(page);
  // Then the blur handler ran once
  await expect(page.locator('#blurs')).toHaveText('1');
  // And the note's field stays empty
  await expect(page.locator('#note-body')).toHaveText('');
});

test('input events: phx-debounce="blur" sends one change event per blur', async ({ page }) => {
  // When the user types "abc" into the title input, one key at a time
  await page.locator(title).pressSequentially('abc');
  // And the title input loses the focus
  await page.locator(title).blur();
  await syncLV(page);
  // Then the title form sent one change event, with the whole text
  await expect(page.locator('#changes')).toHaveText('1');
  await expect(page.locator('#title-body')).toHaveText('abc');
});
