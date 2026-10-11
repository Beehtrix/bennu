// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('Bennu-e2e/test-fixtures');
const { syncLV } = require('Bennu-e2e/utils');

const box = (value) => `#groups input[type=checkbox][value=${value}]`;
const radio = (value) => `#groups input[type=radio][value=${value}]`;
const message = '#groups .error[data-for=colors]';
const submit = '#groups button[type=submit]';

// Feature: Checkbox and radio groups
//   The groups form reads its checked colors as a list and its shade as one value.

test.beforeEach(async ({ page }) => {
  // Given the groups form is open
  const resp = await page.goto('/groups');
  expect(resp.status()).toBe(200);
  await syncLV(page);
});

test('groups: a shade alone leaves the untouched colors without a message', async ({ page }) => {
  // Then the light shade is chosen and no color is checked
  await expect(page.locator(radio('light'))).toBeChecked();
  await expect(page.locator(box('red'))).not.toBeChecked();
  // When the user chooses the dark shade
  await page.check(radio('dark'));
  await syncLV(page);
  // Then the colors message is empty
  await expect(page.locator(message)).toHaveText('');
  // And the dark shade is chosen
  await expect(page.locator(radio('dark'))).toBeChecked();
});

test('groups: the checked colors and the chosen shade reach Save', async ({ page }) => {
  // When the user checks red and blue
  await page.check(box('red'));
  await syncLV(page);
  await page.check(box('blue'));
  await syncLV(page);
  // And the user chooses the dark shade
  await page.check(radio('dark'));
  await syncLV(page);
  // And the user clicks "Save"
  await page.click(submit);
  await syncLV(page);
  // Then the saved choice is "red,blue/dark"
  await expect(page.locator('#saved')).toHaveText('red,blue/dark');
  // And both colors stay checked
  await expect(page.locator(box('red'))).toBeChecked();
  await expect(page.locator(box('blue'))).toBeChecked();
});

test('groups: a bool per value reaches Save', async ({ page }) => {
  // When the user checks red and gloss
  await page.check(box('red'));
  await syncLV(page);
  await page.check(box('gloss'));
  await syncLV(page);
  // And the user clicks "Save"
  await page.click(submit);
  await syncLV(page);
  // Then the saved choice is "red/light+gloss"
  await expect(page.locator('#saved')).toHaveText('red/light+gloss');
  // And gloss stays checked, and matte unchecked
  await expect(page.locator(box('gloss'))).toBeChecked();
  await expect(page.locator(box('matte'))).not.toBeChecked();
});

test('groups: unchecking the last color empties the list', async ({ page }) => {
  // When the user checks red and then unchecks it
  await page.check(box('red'));
  await syncLV(page);
  await page.uncheck(box('red'));
  await syncLV(page);
  // Then the colors message is "pick at least one color"
  await expect(page.locator(message)).toHaveText('pick at least one color');
  // When the user clicks "Save"
  await page.click(submit);
  await syncLV(page);
  // Then nothing is saved
  await expect(page.locator('#saved')).toHaveText('');
});
test('groups: a list from the mount or a handler renders its boxes checked', async ({ page }) => {
  // Given the page opens with the mount's list, red
  await page.goto('/groups-preset');
  await syncLV(page);
  // Then the red box is checked, and the blue box is not
  await expect(page.locator(box('red'))).toBeChecked();
  await expect(page.locator(box('blue'))).not.toBeChecked();
  // When the user clicks "Pick blue", whose handler sets the list to blue
  await page.click('#pick');
  await syncLV(page);
  // Then the blue box is checked, and the red box is not
  await expect(page.locator(box('blue'))).toBeChecked();
  await expect(page.locator(box('red'))).not.toBeChecked();
});
