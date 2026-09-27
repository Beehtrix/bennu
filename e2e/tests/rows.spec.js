// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('../test-fixtures');
const { syncLV, markNode, isMarked } = require('../utils');

// waits marks a spec as fixme until the stage of the loops plan lands.
const waits = (stage) => test.fixme(true, `waits for stage ${stage}`);

// row finds the li of the item with the title, in the list.
const row = (page, list, title) => page.locator(`${list} li`, { hasText: title });

// A component per row: a click counts on its own row only.
test('rows: each row\'s counter counts its own clicks', async ({ page }) => {
  waits(4);
  await page.goto('/rows');
  await syncLV(page);
  await page.locator('#first li').nth(0).locator('.inc').click();
  await syncLV(page);
  expect(await page.locator('#first .count').allTextContents()).toEqual(['1', '0', '0']);
});

// The row's id comes from its key, so a click after a reverse still reaches
// the same item.
test('rows: a click after a reverse reaches the same item', async ({ page }) => {
  waits(4);
  await page.goto('/rows');
  await syncLV(page);
  await page.click('#reverse');
  await syncLV(page);
  await row(page, '#first', 'c').locator('.inc').click();
  await syncLV(page);
  await expect(row(page, '#first', 'c').locator('.count')).toHaveText('1');
  await expect(row(page, '#first', 'a').locator('.count')).toHaveText('0');
});

// An event naming a row that is gone is a no-op, and the session lives on.
test('rows: a stale event is a no-op', async ({ page }) => {
  waits(4);
  await page.goto('/rows');
  await syncLV(page);
  await page.click('#stale');
  await syncLV(page);
  await page.locator('#first li').nth(0).locator('.inc').click();
  await syncLV(page);
  await expect(page.locator('#first li').nth(0).locator('.count')).toHaveText('1');
});

// A guard hides rows, and the visible rows keep routing.
test('rows: a guard hides rows and the rest keep routing', async ({ page }) => {
  waits(4);
  await page.goto('/rows');
  await syncLV(page);
  await page.click('#filter');
  await syncLV(page);
  await expect(page.locator('#first li')).toHaveCount(2);
  await row(page, '#first', 'c').locator('.inc').click();
  await syncLV(page);
  await expect(row(page, '#first', 'c').locator('.count')).toHaveText('1');
});

// A guard hides the item whose key would panic, and the other rows route.
test('rows: a panicking key behind a guard does not break routing', async ({ page }) => {
  waits(4);
  await page.goto('/rows');
  await syncLV(page);
  await expect(page.locator('#owned li')).toHaveCount(2);
  await page.locator('#owned li').nth(1).locator('.inc').click();
  await syncLV(page);
  expect(await page.locator('#owned .count').allTextContents()).toEqual(['0', '1']);
});

// Two loops over one collection give their rows distinct ids, and a click in
// one loop changes the shared item in both.
test('rows: two loops over one collection route separately', async ({ page }) => {
  waits(4);
  await page.goto('/rows');
  await syncLV(page);
  const first = page.locator('#first li').nth(0).locator('.inc');
  const second = page.locator('#second li').nth(0).locator('.inc');
  expect(await first.getAttribute('phx-click')).not.toBe(await second.getAttribute('phx-click'));
  await second.click();
  await syncLV(page);
  await expect(page.locator('#first li').nth(0).locator('.count')).toHaveText('1');
  await expect(page.locator('#second li').nth(0).locator('.count')).toHaveText('1');
});

// A loop inside a nested component prefixes its rows with the component's id.
test('rows: a loop inside a nested component routes', async ({ page }) => {
  waits(4);
  await page.goto('/rows');
  await syncLV(page);
  const inc = page.locator('#panel li').nth(0).locator('.inc');
  expect(await inc.getAttribute('phx-click')).toMatch(/^Panel\//);
  await inc.click();
  await syncLV(page);
  await expect(page.locator('#panel li').nth(0).locator('.count')).toHaveText('1');
});

// A loop over a method's result, a collection computed from the state, routes.
test('rows: a loop over a computed collection routes', async ({ page }) => {
  waits(4);
  await page.goto('/rows');
  await syncLV(page);
  await expect(page.locator('#visible li')).toHaveCount(2);
  await page.locator('#visible li').nth(0).locator('.inc').click();
  await syncLV(page);
  await expect(page.locator('#visible li').nth(0).locator('.count')).toHaveText('1');
});

// A plain templ call renders beside a live component in the same row.
test('rows: a plain call renders beside a component', async ({ page }) => {
  waits(4);
  await page.goto('/rows');
  await syncLV(page);
  expect(await page.locator('#first .badge').allTextContents()).toEqual(['1', '2', '3']);
});

// A break before the row's first markup ends the list early.
test('rows: a break before the markup limits the rows', async ({ page }) => {
  waits(1);
  await page.goto('/rows');
  await syncLV(page);
  await expect(page.locator('#first-n li')).toHaveCount(1);
  await page.click('#limit');
  await syncLV(page);
  await expect(page.locator('#first-n li')).toHaveCount(2);
});
