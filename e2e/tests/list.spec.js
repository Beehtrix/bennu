// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('../test-fixtures');
const { syncLV, markNode, isMarked } = require('../utils');

// waits marks a spec as fixme until the stage of the loops plan lands.
const waits = (stage) => test.fixme(true, `waits for stage ${stage}`);

// titles reads the rows' titles in page order.
const titles = (page) => page.locator('#items .title').allTextContents();

// The dead render writes the rows in the collection's order.
test('list: the dead render lists the rows in order', async ({ page }) => {
  waits(1);
  const resp = await page.goto('/list');
  expect(resp.status()).toBe(200);
  expect(await titles(page)).toEqual(['a', 'b', 'c']);
});

// The join renders the same rows from the tree, so the list's markup stays.
test('list: the join changes nothing', async ({ page }) => {
  waits(1);
  await page.goto('/list');
  const before = await page.locator('#items').innerHTML();
  await syncLV(page);
  expect(await page.locator('#items').innerHTML()).toBe(before);
});

// An append puts the new row last and keeps the others.
test('list: an append puts the new row last', async ({ page }) => {
  waits(1);
  await page.goto('/list');
  await syncLV(page);
  await page.click('#add');
  await syncLV(page);
  expect(await titles(page)).toEqual(['a', 'b', 'c', 'd']);
});

// An insert at the front shifts the rows, all present, in order.
test('list: an insert at the front shifts the rows', async ({ page }) => {
  waits(1);
  await page.goto('/list');
  await syncLV(page);
  await page.click('#add-first');
  await syncLV(page);
  expect(await titles(page)).toEqual(['d', 'a', 'b', 'c']);
});

// A remove drops one row and keeps the rest.
test('list: a remove drops one row', async ({ page }) => {
  waits(1);
  await page.goto('/list');
  await syncLV(page);
  await page.click('#remove-last');
  await syncLV(page);
  expect(await titles(page)).toEqual(['a', 'b']);
});

// Clearing empties the list, and a later append fills it again.
test('list: clearing empties the list and an append refills it', async ({ page }) => {
  waits(1);
  await page.goto('/list');
  await syncLV(page);
  await page.click('#clear');
  await syncLV(page);
  await expect(page.locator('#items li')).toHaveCount(0);
  await page.click('#add');
  await syncLV(page);
  expect(await titles(page)).toEqual(['d']);
});

// A change to one row sends that row's slots, so the other rows' nodes stay.
test('list: a change to one row keeps the other rows\' nodes', async ({ page }) => {
  waits(2);
  await page.goto('/list');
  await syncLV(page);
  const rows = page.locator('#items li');
  await markNode(rows.nth(0));
  await markNode(rows.nth(2));
  await rows.nth(1).locator('.shout').click();
  await syncLV(page);
  expect(await titles(page)).toEqual(['a', 'B', 'c']);
  expect(await isMarked(rows.nth(0))).toBe(true);
  expect(await isMarked(rows.nth(2))).toBe(true);
});

// An empty collection renders no rows, and rows appear when it fills.
test('list: an empty list renders and then fills', async ({ page }) => {
  waits(1);
  const resp = await page.goto('/list-empty');
  expect(resp.status()).toBe(200);
  await expect(page.locator('#items li')).toHaveCount(0);
  await syncLV(page);
  await page.click('#add');
  await syncLV(page);
  expect(await titles(page)).toEqual(['a']);
});

// A code block in the body runs once per row, and its value follows the state.
test('list: a code block per row renders a computed value', async ({ page }) => {
  waits(1);
  await page.goto('/list');
  await syncLV(page);
  expect(await page.locator('#items .len').allTextContents()).toEqual(['1', '1', '1']);
  await page.click('#rename');
  await syncLV(page);
  expect(await page.locator('#items .len').allTextContents()).toEqual(['2', '2', '2']);
});

// A page handler takes the row's id through phx-value, so a click removes
// the right item, even after a reorder.
test('list: a remove button carries its item\'s id', async ({ page }) => {
  waits(1);
  await page.goto('/list');
  await syncLV(page);
  await page.click('#reverse');
  await syncLV(page);
  await page.locator('#items li', { hasText: 'b' }).locator('.remove').click();
  await syncLV(page);
  expect(await titles(page)).toEqual(['c', 'a']);
});

// A handler's value can come from a code block in the body.
test('list: a handler value from a code block', async ({ page }) => {
  waits(1);
  await page.goto('/list');
  await syncLV(page);
  await page.locator('#items li').nth(1).locator('.tag').click();
  await syncLV(page);
  await expect(page.locator('#tagged')).toHaveText('4');
});
