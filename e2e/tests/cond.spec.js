// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('../test-fixtures');
const { syncLV, markNode, isMarked } = require('../utils');

// waits marks a spec as fixme until its conditionals stage is implemented.
const waits = (stage) => test.fixme(true, `waits for stage ${stage}`);

// The dead render selects the first true branch. An if without an else
// renders nothing when its condition is false.
test('cond: the dead render picks the first true branch', async ({ page }) => {
  waits(1);
  const resp = await page.goto('/cond');
  expect(resp.status()).toBe(200);
  await expect(page.locator('#a')).toHaveText('A 0');
  await expect(page.locator('#b')).toHaveCount(0);
  await expect(page.locator('#none')).toHaveCount(0);
  await expect(page.locator('#on')).toHaveCount(0);
});

// Rendering the tree on join preserves the branches from the dead render.
test('cond: the join changes nothing', async ({ page }) => {
  waits(1);
  await page.goto('/cond');
  const before = await page.locator('#cond').innerHTML();
  await syncLV(page);
  expect(await page.locator('#cond').innerHTML()).toBe(before);
});

// Switching branches replaces the visible markup with the new branch.
test('cond: another branch replaces the one shown', async ({ page }) => {
  waits(1);
  await page.goto('/cond');
  await syncLV(page);
  await page.click('#mode-b');
  await expect(page.locator('#b')).toHaveText('B b 1');
  await expect(page.locator('#a')).toHaveCount(0);
  await page.click('#mode-none');
  await expect(page.locator('#none')).toHaveText('none');
  await expect(page.locator('#b')).toHaveCount(0);
  await page.click('#mode-a');
  await expect(page.locator('#a')).toHaveText('A 0');
});

// Updating the visible branch preserves its DOM node.
test('cond: a change inside a branch keeps its nodes', async ({ page }) => {
  waits(1);
  await page.goto('/cond');
  await syncLV(page);
  await markNode(page.locator('#a'));
  await page.click('#inc');
  await expect(page.locator('#a-count')).toHaveText('1');
  expect(await isMarked(page.locator('#a'))).toBe(true);
});

// An if without an else renders its markup when the condition is true
// and removes it when the condition is false.
test('cond: an if without an else adds and removes its markup', async ({ page }) => {
  waits(1);
  await page.goto('/cond');
  await syncLV(page);
  await page.click('#toggle');
  await expect(page.locator('#on')).toHaveText('on');
  await page.click('#toggle');
  await expect(page.locator('#on')).toHaveCount(0);
});

// A loop renders its rows inside the branch and renders them again
// when the branch reappears.
test('cond: a loop inside a branch renders its rows', async ({ page }) => {
  waits(2);
  await page.goto('/cond');
  await syncLV(page);
  await expect(page.locator('#items li')).toHaveText(['x', 'y']);
  await page.click('#add');
  await expect(page.locator('#items li')).toHaveText(['x', 'y', 'z']);
  await page.click('#toggle-items');
  await expect(page.locator('#items')).toHaveCount(0);
  await page.click('#toggle-items');
  await expect(page.locator('#items li')).toHaveText(['x', 'y', 'z']);
});

// Each loop row selects its branch using that row's condition.
test('cond: a branch inside a row follows its row', async ({ page }) => {
  waits(2);
  await page.goto('/cond');
  await syncLV(page);
  await page.locator('#picks li', { hasText: 'y' }).locator('button.pick').click();
  await expect(page.locator('#picks .picked')).toHaveText(['y']);
  await expect(page.locator('#picks .plain')).toHaveText(['x']);
});

// The page's field retains the component's state while its branch is absent.
// When the branch returns, the component shows the same count.
test('cond: a component inside a branch keeps its state', async ({ page }) => {
  waits(2);
  await page.goto('/cond');
  await syncLV(page);
  await page.click('#counter-box .inc');
  await expect(page.locator('#counter-box .count')).toHaveText('1');
  await page.click('#toggle-counter');
  await expect(page.locator('#counter-box .count')).toHaveCount(0);
  await page.click('#toggle-counter');
  await expect(page.locator('#counter-box .count')).toHaveText('1');
});

// A switch renders the matching case or the default.
test('cond: a switch picks its case', async ({ page }) => {
  waits(3);
  await page.goto('/cond');
  await syncLV(page);
  await expect(page.locator('#sw-a')).toHaveText('sw a');
  await page.click('#mode-b');
  await expect(page.locator('#sw-b')).toHaveText('sw b');
  await page.click('#mode-none');
  await expect(page.locator('#sw-other')).toHaveText('sw other');
});
