// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('../test-fixtures');
const { syncLV, markNode, isMarked } = require('../utils');

// waits marks a spec as fixme until the stage of the loops plan lands.
const waits = (stage) => test.fixme(true, `waits for stage ${stage}`);

// titles reads the rows' titles in page order.
const titles = (page) => page.locator('#items .title').allTextContents();

// A reverse moves the rows, and each row keeps its DOM node.
test('keyed: a reverse keeps each row\'s node', async ({ page }) => {
  await page.goto('/list');
  await syncLV(page);
  const first = page.locator('#items li').first();
  await markNode(first);
  await page.click('#reverse');
  await syncLV(page);
  expect(await titles(page)).toEqual(['c', 'b', 'a']);
  expect(await isMarked(page.locator('#items li').last())).toBe(true);
});

// A keyup in a row's note churns the list: a reverse, an insert at the
// front and a rename. The typed text stays with its item.
test('keyed: typed text stays with its item through a churn', async ({ page }) => {
  await page.goto('/list');
  await syncLV(page);
  const note = page.locator('#items li').nth(1).locator('.note');
  await note.fill('hi');
  await note.press('End');
  await syncLV(page);
  expect(await titles(page)).toEqual(['d!', 'c!', 'b!', 'a!']);
  await expect(page.locator('#items li', { hasText: 'b!' }).locator('.note')).toHaveValue('hi');
});

// The same churn keeps the focus in the input that triggered it.
test('keyed: focus stays in the input through a churn', async ({ page }) => {
  await page.goto('/list');
  await syncLV(page);
  const note = page.locator('#items li').nth(1).locator('.note');
  await note.fill('hi');
  await note.press('End');
  await syncLV(page);
  await expect(page.locator('#items li', { hasText: 'b!' }).locator('.note')).toBeFocused();
});

// A move with a change at once puts the right text in the right place and
// keeps the nodes.
test('keyed: a move with a change keeps the nodes', async ({ page }) => {
  await page.goto('/list');
  await syncLV(page);
  await markNode(page.locator('#items li').first());
  await page.click('#rotate-rename');
  await syncLV(page);
  expect(await titles(page)).toEqual(['b!', 'c!', 'a!']);
  expect(await isMarked(page.locator('#items li').last())).toBe(true);
});

// Removing the row that holds the focus leaves the page working.
test('keyed: removing the focused row leaves the page working', async ({ page }) => {
  await page.goto('/list');
  await syncLV(page);
  await page.locator('#items li').nth(1).locator('.remove').click();
  await syncLV(page);
  await page.click('#add');
  await syncLV(page);
  expect(await titles(page)).toEqual(['a', 'c', 'd']);
});

// A row of two top-level elements, a dt and a dd, moves as one.
test('keyed: multi-root rows move together', async ({ page }) => {
  await page.goto('/list');
  await syncLV(page);
  await page.click('#reverse');
  await syncLV(page);
  expect(await page.locator('#pairs dt').allTextContents()).toEqual(['c', 'b', 'a']);
  const tags = await page.locator('#pairs > *').evaluateAll((els) => els.map((el) => el.tagName));
  expect(tags).toEqual(['DT', 'DD', 'DT', 'DD', 'DT', 'DD']);
});

// In a multi-root row, an input with an id keeps its text and focus through a
// reverse triggered by its own keyup.
test('keyed: an input with an id in a multi-root row keeps its text', async ({ page }) => {
  await page.goto('/list');
  await syncLV(page);
  const note = page.locator('#pair-2');
  await note.fill('yo');
  await note.press('End');
  await syncLV(page);
  expect(await page.locator('#pairs dt').allTextContents()).toEqual(['c', 'b', 'a']);
  await expect(note).toHaveValue('yo');
  await expect(note).toBeFocused();
});

// A key may hold the id separators, since the segment escapes them.
test('keyed: keys with special characters survive a reorder', async ({ page }) => {
  await page.goto('/list');
  await syncLV(page);
  expect(await page.locator('#tags li').allTextContents()).toEqual(['plain', 'a/b:c%', 'x y']);
  await page.click('#reverse');
  await syncLV(page);
  expect(await page.locator('#tags li').allTextContents()).toEqual(['x y', 'a/b:c%', 'plain']);
});

// Two rows with one key fail the tree render, which the join runs, so the
// dead render arrives and the client shows the join's error state.
test('keyed: a duplicate key fails the join', async ({ page }) => {
  const resp = await page.goto('/list-dup');
  expect(resp.status()).toBe(200);
  await expect(page.locator('.phx-error').first()).toBeVisible();
  await expect(page.locator('.phx-connected')).toHaveCount(0);
});
