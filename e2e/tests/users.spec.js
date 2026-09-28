// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('../test-fixtures');
const { syncLV, markNode, isMarked } = require('../utils');

// waits marks a spec as fixme until the stage of the streams plan lands.
const waits = (stage) => test.fixme(true, `waits for stage ${stage}`);

// names reads the rows' names in page order.
const names = (page) => page.locator('#users .name').allTextContents();

// url gives the spec a users page over a directory of its own.
const url = () => '/users/' + Math.random().toString(36).slice(2);

// row finds the tr of the user with the name.
const row = (page, name) => page.locator('#users tr', { hasText: name });

// add submits the add form with the name.
const add = async (page, name) => {
  await page.fill('#add input[name=name]', name);
  await page.click('#add button');
  await syncLV(page);
};

// The dead render lists the rows the mount inserted.
test('users: the dead render lists the rows', async ({ page }) => {
  const resp = await page.goto(url());
  expect(resp.status()).toBe(200);
  expect(await names(page)).toEqual(['ada', 'grace', 'linus']);
});

// The join inserts the same rows by id, and the client marks them as the stream's.
test('users: the join keeps the rows and marks them', async ({ page }) => {
  await page.goto(url());
  await syncLV(page);
  expect(await names(page)).toEqual(['ada', 'grace', 'linus']);
  await expect(page.locator('#users tr[data-phx-stream]')).toHaveCount(3);
});

// An insert of a new id appends a row, and the cached count follows.
test('users: add appends a row', async ({ page }) => {
  await page.goto(url());
  await syncLV(page);
  await add(page, 'dan');
  expect(await names(page)).toEqual(['ada', 'grace', 'linus', 'dan']);
  await expect(page.locator('#count')).toHaveText('4 users');
});

// An insert of an id the client holds patches that row where it is, and
// the other rows keep their nodes.
test('users: toggle patches a row in place', async ({ page }) => {
  await page.goto(url());
  await syncLV(page);
  await markNode(row(page, 'ada'));
  await row(page, 'grace').locator('.toggle').click();
  await syncLV(page);
  await expect(row(page, 'grace').locator('.status')).toHaveText('inactive');
  expect(await names(page)).toEqual(['ada', 'grace', 'linus']);
  expect(await isMarked(row(page, 'ada'))).toBe(true);
});

// A delete removes the row by id.
test('users: remove deletes a row', async ({ page }) => {
  await page.goto(url());
  await syncLV(page);
  await row(page, 'linus').locator('.remove').click();
  await syncLV(page);
  expect(await names(page)).toEqual(['ada', 'grace']);
  await expect(page.locator('#count')).toHaveText('2 users');
});

// A reset drops the client's rows and inserts the directory's. The client
// restores the node of a row the same payload inserts again, so a row that
// stays keeps its node.
test('users: reload shows the directory\'s rows', async ({ page }) => {
  await page.goto(url());
  await syncLV(page);
  await add(page, 'dan');
  await row(page, 'ada').locator('.remove').click();
  await syncLV(page);
  await markNode(row(page, 'grace'));
  await page.click('#reload');
  await syncLV(page);
  expect(await names(page)).toEqual(['grace', 'linus', 'dan']);
  await expect(page.locator('#users tr[data-phx-stream]')).toHaveCount(3);
  expect(await isMarked(row(page, 'grace'))).toBe(true);
});

// A reconnect reruns the mount, whose reset replaces the rows with the
// directory's, without a duplicate.
test('users: a reconnect shows the same rows', async ({ page }) => {
  await page.goto(url());
  await syncLV(page);
  await add(page, 'dan');
  await page.evaluate(() => {
    window.liveSocket.disconnect();
    window.liveSocket.connect();
  });
  await syncLV(page);
  expect(await names(page)).toEqual(['ada', 'grace', 'linus', 'dan']);
});

// The limit trims the client's rows from the front, while the server's count climbs.
test('users: the client keeps the last five rows', async ({ page }) => {
  waits(3);
  await page.goto(url());
  await syncLV(page);
  for (const name of ['dan', 'eve', 'fay']) {
    await add(page, name);
  }
  expect(await names(page)).toEqual(['grace', 'linus', 'dan', 'eve', 'fay']);
  await expect(page.locator('#count')).toHaveText('6 users');
});

// A reset inserts every row of the directory, the ones the limit trimmed too.
test('users: reload brings back the rows the limit trimmed', async ({ page }) => {
  waits(3);
  await page.goto(url());
  await syncLV(page);
  for (const name of ['dan', 'eve', 'fay']) {
    await add(page, name);
  }
  await page.click('#reload');
  await syncLV(page);
  expect(await names(page)).toEqual(['ada', 'grace', 'linus', 'dan', 'eve', 'fay']);
});

// An insert at position zero puts the row first.
test('users: add first prepends a row', async ({ page }) => {
  waits(3);
  await page.goto(url());
  await syncLV(page);
  await page.click('#add-first');
  await syncLV(page);
  expect(await names(page)).toEqual(['zed', 'ada', 'grace', 'linus']);
});
