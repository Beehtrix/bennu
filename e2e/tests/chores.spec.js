// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('Bennu-e2e/test-fixtures');
const { syncLV } = require('Bennu-e2e/utils');

const row = (id) => `#chore-${id}`;
const title = (id) => `${row(id)} input[name=title]`;
const message = (id) => `${row(id)} .error`;
const newTitle = '#new input[name=title]';

// Feature: A form in each row
//   Each chore row has an edit form of its own, beside a form for a new chore of the same type.

test.beforeEach(async ({ page }) => {
  // Given the chores page is open with milk and eggs
  const resp = await page.goto('/chores');
  expect(resp.status()).toBe(200);
  await syncLV(page);
});

test('chores: typing in one row leaves the other rows alone', async ({ page }) => {
  // When the user empties the milk row's title
  await page.fill(title(1), '');
  await syncLV(page);
  // Then the milk row's message is "is required"
  await expect(page.locator(message(1))).toHaveText('is required');
  // And the eggs row keeps its title and has no message
  await expect(page.locator(title(2))).toHaveValue('eggs');
  await expect(page.locator(message(2))).toHaveText('');
});

test('chores: a row saves its own edit', async ({ page }) => {
  // When the user changes the eggs row's title to "bread" and presses Enter
  await page.fill(title(2), 'bread');
  await syncLV(page);
  await page.press(title(2), 'Enter');
  await syncLV(page);
  // Then the eggs row reads "bread", and the milk row still reads "milk"
  await expect(page.locator(`${row(2)} .title`)).toHaveText('bread');
  await expect(page.locator(`${row(1)} .title`)).toHaveText('milk');
});

test('chores: an append keeps each row\'s draft', async ({ page }) => {
  // Given the milk row's draft is "oat milk"
  await page.fill(title(1), 'oat milk');
  await syncLV(page);
  // When the user adds "tea"
  await page.fill(newTitle, 'tea');
  await syncLV(page);
  await page.press(newTitle, 'Enter');
  await syncLV(page);
  // Then a third row reads "tea"
  await expect(page.locator(`${row(3)} .title`)).toHaveText('tea');
  // And the milk row keeps its draft, and the new chore form is empty
  await expect(page.locator(title(1))).toHaveValue('oat milk');
  await expect(page.locator(newTitle)).toHaveValue('');
});

test('chores: a delete takes the row\'s state with it', async ({ page }) => {
  // Given the milk row shows "is required"
  await page.fill(title(1), '');
  await syncLV(page);
  await expect(page.locator(message(1))).toHaveText('is required');
  // When the user deletes the milk row
  await page.click(`${row(1)} .delete`);
  await syncLV(page);
  // Then the milk row is gone, and the eggs row keeps its title without a message
  await expect(page.locator(row(1))).toHaveCount(0);
  await expect(page.locator(title(2))).toHaveValue('eggs');
  await expect(page.locator(message(2))).toHaveText('');
});

test('chores: a reorder keeps each row\'s draft and its routing', async ({ page }) => {
  // Given the milk row's draft is "oat milk"
  await page.fill(title(1), 'oat milk');
  await syncLV(page);
  // When the user reverses the rows
  await page.click('#reverse');
  await syncLV(page);
  // Then the rows read eggs, then milk
  await expect(page.locator('#chores li .title')).toHaveText(['eggs', 'milk']);
  // And the milk row keeps its draft, and Enter saves it to the milk row
  await expect(page.locator(title(1))).toHaveValue('oat milk');
  await page.press(title(1), 'Enter');
  await syncLV(page);
  await expect(page.locator(`${row(1)} .title`)).toHaveText('oat milk');
  await expect(page.locator(`${row(2)} .title`)).toHaveText('eggs');
});

test('chores: the new chore form and the rows\' forms keep separate state', async ({ page }) => {
  // When the user types "x" into the new chore form and empties it
  await page.fill(newTitle, 'x');
  await syncLV(page);
  await page.fill(newTitle, '');
  await syncLV(page);
  // Then the new chore form's message is "is required", and no row has one
  await expect(page.locator('#new .error')).toHaveText('is required');
  await expect(page.locator(message(1))).toHaveText('');
  // When the user changes the milk row's title
  await page.fill(title(1), 'oat milk');
  await syncLV(page);
  // Then the new chore form keeps its message
  await expect(page.locator('#new .error')).toHaveText('is required');
});

test('chores: a reconnect keeps a row\'s draft', async ({ page }) => {
  // Given the milk row holds the draft "oat milk", in an input without the focus
  await page.fill(title(1), 'oat milk');
  await syncLV(page);
  await page.locator(title(1)).blur();
  // When the connection drops and the page joins again
  await page.evaluate(() => window.liveSocket.disconnect());
  await expect(page.locator('.phx-connected')).toHaveCount(0);
  await page.evaluate(() => window.liveSocket.connect());
  await syncLV(page);
  // Then the milk row keeps its draft
  await expect(page.locator(title(1))).toHaveValue('oat milk');
});
