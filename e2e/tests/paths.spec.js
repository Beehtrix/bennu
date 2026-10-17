// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('Bennu-e2e/test-fixtures');
const { syncLV } = require('Bennu-e2e/utils');

// Feature: One path names one component
//   A component reached directly and through its parent has one id.

test.beforeEach(async ({ page }) => {
  // Given the paths page is open
  const resp = await page.goto('/paths');
  expect(resp.status()).toBe(200);
  await syncLV(page);
});

test('paths: a component reached two ways sends one event name', async ({ page }) => {
  // Then both buttons send the event of the path Box.Inner
  await expect(page.locator('#direct button')).toHaveAttribute('phx-click', 'Box.Inner:Add');
  await expect(page.locator('#nested button')).toHaveAttribute('phx-click', 'Box.Inner:Add');
});

test('paths: both routes reach the same component', async ({ page }) => {
  // When the user clicks the direct button, then the nested one
  await page.click('#direct button');
  await syncLV(page);
  await page.click('#nested button');
  await syncLV(page);
  // Then both buttons read 2
  await expect(page.locator('#direct button')).toHaveText('2');
  await expect(page.locator('#nested button')).toHaveText('2');
});
