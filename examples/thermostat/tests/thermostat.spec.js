// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('livetempl-e2e/test-fixtures');
const { syncLV } = require('livetempl-e2e/utils');

test('thermostat: the welcome example goes live and counts up', async ({ page }) => {
  const resp = await page.goto('/thermostat');
  expect(resp.status()).toBe(200);
  await expect(page.locator('body')).toContainText('Current temperature: 70');

  await syncLV(page);
  await page.click('button[phx-click="Thermostat:IncTemperature"]');
  await syncLV(page);

  await expect(page.locator('body')).toContainText('Current temperature: 71');
});

test('thermostat: a preset button sets the temperature', async ({ page }) => {
  await page.goto('/thermostat');
  await syncLV(page);
  await page.click('button[phx-value-degrees="68"]');
  await syncLV(page);

  await expect(page.locator('body')).toContainText('Current temperature: 68');
});

test('thermostat: a path value reaches the mount', async ({ page }) => {
  const resp = await page.goto('/houses/mine/thermostat');
  expect(resp.status()).toBe(200);
  await syncLV(page);

  await expect(page.locator('body')).toContainText('Current temperature: 21');
});
