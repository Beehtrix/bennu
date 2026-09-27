// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('../test-fixtures');
const { syncLV, markNode, isMarked } = require('../utils');

// waits marks a spec as fixme until the stage of the loops plan lands.
const waits = (stage) => test.fixme(true, `waits for stage ${stage}`);

// counts reads every cell's count in page order.
const counts = (page) => page.locator('#grid .n').allTextContents();

// A loop in a loop renders a grid.
test('grid: a nested loop renders rows by columns', async ({ page }) => {
  waits(1);
  const resp = await page.goto('/grid');
  expect(resp.status()).toBe(200);
  await expect(page.locator('#grid tr')).toHaveCount(2);
  await expect(page.locator('#grid td')).toHaveCount(4);
  expect(await counts(page)).toEqual(['0', '0', '0', '0']);
});

// A change to one cell sends that cell, and the other cells keep their nodes.
test('grid: a change to one cell keeps the other cells\' nodes', async ({ page }) => {
  waits(2);
  await page.goto('/grid');
  await syncLV(page);
  await markNode(page.locator('#grid td').first());
  await page.click('#bump');
  await syncLV(page);
  expect(await counts(page)).toEqual(['0', '1', '0', '0']);
  expect(await isMarked(page.locator('#grid td').first())).toBe(true);
});

// The outer loop and the inner loops grow on their own.
test('grid: adding a row and a column', async ({ page }) => {
  waits(1);
  await page.goto('/grid');
  await syncLV(page);
  await page.click('#add-row');
  await syncLV(page);
  await expect(page.locator('#grid tr')).toHaveCount(3);
  await page.click('#add-col');
  await syncLV(page);
  await expect(page.locator('#grid td')).toHaveCount(9);
});

// Reversing the outer rows moves each inner list whole, with its node.
test('grid: reversing the rows moves the inner lists intact', async ({ page }) => {
  waits(3);
  await page.goto('/grid');
  await syncLV(page);
  await page.click('#bump');
  await syncLV(page);
  await markNode(page.locator('#grid tr').first());
  await page.click('#reverse-rows');
  await syncLV(page);
  expect(await counts(page)).toEqual(['0', '0', '0', '1']);
  expect(await isMarked(page.locator('#grid tr').last())).toBe(true);
});

// A cell's component keeps its id through an outer reorder.
test('grid: a click reaches a cell before and after a reorder', async ({ page }) => {
  waits(4);
  await page.goto('/grid');
  await syncLV(page);
  await page.locator('#grid td').nth(1).locator('.inc').click();
  await syncLV(page);
  expect(await counts(page)).toEqual(['0', '1', '0', '0']);
  await page.click('#reverse-rows');
  await syncLV(page);
  await page.locator('#grid td').nth(3).locator('.inc').click();
  await syncLV(page);
  expect(await counts(page)).toEqual(['0', '0', '0', '2']);
});
