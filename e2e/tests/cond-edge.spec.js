// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('livetempl-e2e/test-fixtures');
const { syncLV } = require('livetempl-e2e/utils');

// Each pair of the three modes, with and without items, shows its branches.
test('cond edge: all branch transitions with empty and populated loops', async ({ page }) => {
  test.slow(); // 54 transitions, each with two events
  await page.goto('/cond-edge');
  await syncLV(page);
  let count = 0;
  for (const populated of [true, false, true]) {
    await page.click(populated ? '#refill' : '#clear');
    const titles = populated ? ['ONE', 'TWO'] : [];
    for (const from of [0, 1, 2]) {
      for (const to of [0, 1, 2]) {
        for (const mode of [from, to]) {
          await page.click(['#zero', '#one', '#two'][mode]);
          await page.click('#inc');
          count++;
          await expect(page.locator('#state')).toHaveText(`${mode}:${count}`);
          for (const section of ['#plain-if', '#plain-switch']) {
            await expect(page.locator(section)).toHaveText(mode === 2 ? '' : String(count));
            await expect(page.locator(`${section} b`)).toHaveCount(mode === 1 ? 1 : 0);
          }
          for (const section of ['#if-loop', '#switch-loop']) {
            await expect(page.locator(`${section} p`)).toHaveText(mode === 2 ? [] : titles);
            await expect(page.locator(`${section} b`)).toHaveCount(mode === 1 ? titles.length : 0);
          }
          if (mode === 1) {
            await expect(page.locator('#slot-kinds p')).toHaveText(titles);
          } else {
            await expect(page.locator('#slot-kinds')).toHaveText(mode === 0 ? String(count) : count % 2 ? 'odd' : 'even');
          }
        }
      }
    }
  }
});

// Components in a row's branches keep their state through moves and a hidden branch.
test('cond edge: mixed row branches survive moves and disappearance', async ({ page }) => {
  await page.goto('/cond-edge');
  await syncLV(page);
  const first = page.locator('[data-row="1"]');
  const second = page.locator('[data-row="2"]');
  await first.locator('.inc').click();
  await expect(first.locator('.mixed b')).toHaveText('one');
  await expect(first.locator('.mixed i')).toHaveText('1');
  await expect(second.locator('.mixed')).toHaveText('even two');
  await page.click('#reverse');
  await expect(page.locator('#loop-branches h2')).toHaveText(['two', 'one']);
  await expect(first.locator('.mixed > div')).toHaveText(['1', 'one']);
  await page.click('#one');
  await second.locator('.inc').click();
  await expect(second.locator('.mixed > div')).toHaveText(['two', '1']);
  await page.click('#two');
  await expect(page.locator('#loop-branches .inc')).toHaveCount(0);
  await page.click('#zero');
  await first.locator('.inc').click();
  await expect(first.locator('.count')).toHaveText('2');
  await expect(first.locator('.mixed')).toHaveText('even one');
  await expect(second.locator('.count')).toHaveText('1');
});

// A handler's argument takes its value from the header of its branch.
test('cond edge: handler arguments retain conditional header scope', async ({ page }) => {
  await page.goto('/cond-edge');
  await syncLV(page);
  for (const [button, value] of [['#zero', 10], ['#one', 20], ['#two', 20]]) {
    await page.click(button);
    await expect(page.locator('#scoped button')).toHaveText(String(value));
    await page.locator('#scoped button').click();
    await expect(page.locator('#state')).toHaveText(`${value}:0`);
  }
});

// A stream's rows go with their branch, and a reset brings them back.
test('cond edge: a stream in a branch comes back empty until a reset', async ({ page }) => {
  await page.goto('/cond-edge');
  await syncLV(page);
  await expect(page.locator('#edge-rows li')).toHaveText(['first', 'second']);
  await page.click('#hide-rows');
  await expect(page.locator('#edge-rows')).toHaveCount(0);
  await page.click('#show-rows');
  await expect(page.locator('#edge-rows')).toHaveCount(1);
  await expect(page.locator('#edge-rows li')).toHaveCount(0);
  await page.click('#hide-rows');
  await page.click('#show-rows-reset');
  await expect(page.locator('#edge-rows li')).toHaveText(['first', 'second']);
});
