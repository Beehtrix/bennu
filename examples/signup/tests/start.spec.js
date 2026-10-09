// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('Bennu-e2e/test-fixtures');
const { syncLV } = require('Bennu-e2e/utils');

test('a name changes the greeting only when submitted', async ({ page }) => {
  await page.goto('/start');
  await syncLV(page);
  await expect(page.getByLabel('Name', { exact: true })).toHaveValue('');
  await expect(page.getByRole('status')).toBeEmpty();
  await page.getByLabel('Name', { exact: true }).fill('Ada');
  await expect(page.getByRole('status')).toBeEmpty();
  await page.getByRole('button', { name: 'Save', exact: true }).click();
  await expect(page.getByRole('status')).toHaveText('Hello, Ada');
  await expect(page.getByLabel('Name', { exact: true })).toHaveValue('Ada');
  await page.getByLabel('Name', { exact: true }).fill('Grace');
  await expect(page.getByRole('status')).toHaveText('Hello, Ada');
  await page.getByRole('button', { name: 'Save', exact: true }).click();
  await expect(page.getByRole('status')).toHaveText('Hello, Grace');
});
