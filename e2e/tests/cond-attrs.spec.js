// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('../test-fixtures');
const { syncLV } = require('../utils');

// waits marks a spec as fixme until its stage of conditional attributes lands.
const waits = (stage) => test.fixme(true, `waits for stage ${stage}`);

// The dead render picks each conditional attribute's branch for the mounted state.
test('cond attrs: the dead render picks each branch', async ({ page }) => {
  waits(1);
  const resp = await page.goto('/cond-attrs');
  expect(resp.status()).toBe(200);
  await expect(page.locator('#attr-box')).toHaveAttribute('class', 'off');
  await expect(page.locator('#attr-box')).not.toHaveAttribute('title');
  await expect(page.locator('#attr-disabled')).toHaveAttribute('disabled', '');
  await expect(page.locator('#attr-link')).not.toHaveAttribute('href');
  await expect(page.locator('#attr-init')).not.toHaveAttribute('data-len');
});

// Rendering the tree on join keeps the attributes of the dead render.
test('cond attrs: the join changes nothing', async ({ page }) => {
  waits(1);
  await page.goto('/cond-attrs');
  const before = await page.locator('#cond-attrs').innerHTML();
  await syncLV(page);
  expect(await page.locator('#cond-attrs').innerHTML()).toBe(before);
});

// A toggle switches every conditional attribute, and an expression in a branch follows its state.
test('cond attrs: a toggle switches the attributes', async ({ page }) => {
  waits(1);
  await page.goto('/cond-attrs');
  await syncLV(page);
  await page.click('#toggle');
  await expect(page.locator('#attr-box')).toHaveAttribute('class', 'on');
  await expect(page.locator('#attr-box')).toHaveAttribute('title', 'a');
  await expect(page.locator('#attr-disabled')).not.toHaveAttribute('disabled');
  await expect(page.locator('#attr-link')).toHaveAttribute('href', '/cond-attrs?mode=a');
  await expect(page.locator('#attr-init')).toHaveAttribute('data-len', '1');
  await page.click('#mode-b');
  await expect(page.locator('#attr-box')).toHaveAttribute('title', 'b');
  await expect(page.locator('#attr-link')).toHaveAttribute('href', '/cond-attrs?mode=b');
  await page.click('#toggle');
  await expect(page.locator('#attr-box')).toHaveAttribute('class', 'off');
  await expect(page.locator('#attr-box')).not.toHaveAttribute('title');
  await expect(page.locator('#attr-disabled')).toHaveAttribute('disabled', '');
  await expect(page.locator('#attr-link')).not.toHaveAttribute('href');
  await expect(page.locator('#attr-init')).not.toHaveAttribute('data-len');
});

// A conditional attribute on a row's element follows the row's own item.
test('cond attrs: an attribute in a row follows its item', async ({ page }) => {
  waits(1);
  await page.goto('/cond-attrs');
  await syncLV(page);
  const rows = page.locator('#attr-rows li');
  await expect(rows.nth(0)).not.toHaveAttribute('class');
  await rows.nth(1).locator('.pick').click();
  await expect(rows.nth(1)).toHaveAttribute('class', 'sel');
  await expect(rows.nth(0)).not.toHaveAttribute('class');
  await rows.nth(0).locator('.pick').click();
  await expect(rows.nth(0)).toHaveAttribute('class', 'sel');
  await expect(rows.nth(1)).not.toHaveAttribute('class');
});

// A handler inside a conditional attribute works only while its branch renders.
test('cond attrs: a handler inside a branch', async ({ page }) => {
  waits(2);
  await page.goto('/cond-attrs');
  await syncLV(page);
  await page.click('#attr-inc');
  await page.click('#toggle');
  await expect(page.locator('#attr-box')).toHaveAttribute('class', 'on');
  await expect(page.locator('#count')).toHaveText('0');
  await page.click('#attr-inc');
  await expect(page.locator('#count')).toHaveText('1');
  await page.click('#attr-add');
  await expect(page.locator('#count')).toHaveText('6');
});
