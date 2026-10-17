// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('Bennu-e2e/test-fixtures');
const { syncLV } = require('Bennu-e2e/utils');

// Feature: Component ids that need escaping
//   A row of a slice and a component under an id from data take clicks.

test.beforeEach(async ({ page }) => {
  // Given the escaped ids page is open
  const resp = await page.goto('/escaped-ids');
  expect(resp.status()).toBe(200);
  await syncLV(page);
});

test('escaped ids: a row of a slice takes a click', async ({ page }) => {
  // When the user clicks the first row's button
  await page.click('#rows li:first-child button');
  await syncLV(page);
  // Then the first row reads 1, and the second 0
  await expect(page.locator('#rows button')).toHaveText(['1', '0']);
});

test('escaped ids: a component under an id with a slash takes a click', async ({ page }) => {
  // Then the panel's id is its field qualified by the escaped section
  await expect(page.locator('#panel button')).toHaveAttribute('phx-click', 'Panel#world%2Feurope:Add');
  // When the user clicks the panel's button
  await page.click('#panel button');
  await syncLV(page);
  // Then the panel reads 1
  await expect(page.locator('#panel button')).toHaveText('1');
});

test('escaped ids: rows keyed by control characters and invalid bytes stay apart', async ({ page }) => {
  // When the user clicks the first row of each pair of labels
  for (const i of [0, 2, 4]) {
    await page.locator('#labels button').nth(i).click();
    await syncLV(page);
  }
  // Then only those rows count a click
  await expect(page.locator('#labels button')).toHaveText(['1', '0', '1', '0', '1', '0']);
});

test('escaped ids: sibling inner loops keep their rows apart', async ({ page }) => {
  // When the user clicks the tick in the row's Cells
  await page.click('#grid i button');
  await syncLV(page);
  // Then that tick reads 1, and the tick with the same key in Others reads 0
  await expect(page.locator('#grid i button')).toHaveText('1');
  await expect(page.locator('#grid u button')).toHaveText('0');
});
