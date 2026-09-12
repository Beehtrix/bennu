// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('../test-fixtures');
const { syncLV } = require('../utils');

// The example serves on its own port, so these go to absolute URLs
// rather than through baseURL.
const thermostat = 'http://127.0.0.1:4000';

test('thermostat: the welcome example goes live and counts up', async ({ page }) => {
  const resp = await page.goto(`${thermostat}/thermostat`);
  expect(resp.status()).toBe(200);
  await expect(page.locator('body')).toContainText('Current temperature: 70');

  await syncLV(page);
  await page.click('button[phx-click="Thermostat:IncTemperature"]');
  await syncLV(page);

  await expect(page.locator('body')).toContainText('Current temperature: 71');
});

test('thermostat: a preset button sets the temperature', async ({ page }) => {
  await page.goto(`${thermostat}/thermostat`);
  await syncLV(page);
  await page.click('button[phx-value-degrees="68"]');
  await syncLV(page);

  await expect(page.locator('body')).toContainText('Current temperature: 68');
});

test('thermostat: a path value reaches the mount', async ({ page }) => {
  const resp = await page.goto(`${thermostat}/houses/mine/thermostat`);
  expect(resp.status()).toBe(200);
  await syncLV(page);

  await expect(page.locator('body')).toContainText('Current temperature: 21');
});
