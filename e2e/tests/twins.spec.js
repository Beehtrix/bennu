// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('livetempl-e2e/test-fixtures');
const { syncLV } = require('livetempl-e2e/utils');

// letters reads a list's letters in page order.
const letters = (page, list) => page.locator(`#${list} li`).allTextContents();

// resetFirst opens the page under the name and resets its first stream.
const resetFirst = async (page, name) => {
  await page.goto('/twins/' + encodeURIComponent(name));
  await syncLV(page);
  await page.click('#reset-first');
  await syncLV(page);
};

// A reset removes the rows of its own stream alone.
test('twins: a reset of one stream keeps the rows of the other', async ({ page }) => {
  await resetFirst(page, 'items');
  expect(await letters(page, 'first')).toEqual(['a', 'b']);
  expect(await letters(page, 'second')).toEqual(['c', 'd']);
});

// A quote in the stream's name stays out of the client's selector.
test('twins: a reset works under a name with a quote', async ({ page }) => {
  await resetFirst(page, 'it"ems');
  expect(await letters(page, 'first')).toEqual(['a', 'b']);
  expect(await letters(page, 'second')).toEqual(['c', 'd']);
});
