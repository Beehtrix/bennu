// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('livetempl-e2e/test-fixtures');
const { syncLV, markNode, isMarked } = require('livetempl-e2e/utils');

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

// run submits the run form with a script of operations for one render.
const run = async (page, ops) => {
  await page.fill('#run input[name=ops]', ops);
  await page.click('#run button');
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

// An insert of a known id patches that row in place, and the other rows
// keep their nodes.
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
// restores a row's node when the same payload inserts the row again, so a
// row that stays keeps its node.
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
  await page.goto(url());
  await syncLV(page);
  for (const name of ['dan', 'eve', 'fay']) {
    await add(page, name);
  }
  expect(await names(page)).toEqual(['grace', 'linus', 'dan', 'eve', 'fay']);
  await expect(page.locator('#count')).toHaveText('6 users');
});

// A reset inserts every row of the directory, the trimmed ones too.
test('users: reload brings back the trimmed rows', async ({ page }) => {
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
  await page.goto(url());
  await syncLV(page);
  await page.click('#add-first');
  await syncLV(page);
  expect(await names(page)).toEqual(['zed', 'ada', 'grace', 'linus']);
});

// The client applies a render's deletes before its inserts, so the row
// moves to the insert's position and keeps its node.
test('users: a delete and an insert in one render move the row', async ({ page }) => {
  await page.goto(url());
  await syncLV(page);
  await markNode(row(page, 'grace'));
  await run(page, 'd2 i2@0');
  expect(await names(page)).toEqual(['grace', 'ada', 'linus']);
  expect(await isMarked(row(page, 'grace'))).toBe(true);
});

// The order of the two calls makes no difference to the client.
test('users: an insert and then a delete in one render move the row too', async ({ page }) => {
  await page.goto(url());
  await syncLV(page);
  await run(page, 'i2@0 d2');
  expect(await names(page)).toEqual(['grace', 'ada', 'linus']);
});

// Of two inserts of an id the latest gives the item and the first the position.
test('users: two inserts of an id show the latest item at the first position', async ({ page }) => {
  await page.goto(url());
  await syncLV(page);
  await run(page, 'd1');
  expect(await names(page)).toEqual(['grace', 'linus']);
  await run(page, 'i1@0 t1 i1');
  expect(await names(page)).toEqual(['ada', 'grace', 'linus']);
  await expect(row(page, 'ada').locator('.status')).toHaveText('inactive');
});

// Among the new rows of a render, an id stands at the place of its latest insert.
test('users: a new row stands at the place of its latest insert', async ({ page }) => {
  await page.goto(url());
  await syncLV(page);
  await run(page, 'd1 d2');
  expect(await names(page)).toEqual(['linus']);
  await run(page, 'i1 i2 i1');
  expect(await names(page)).toEqual(['linus', 'grace', 'ada']);
});

// An update-only insert adds no row, except a row deleted by the same render.
test('users: an update-only insert brings back a row deleted in the same render', async ({ page }) => {
  await page.goto(url());
  await syncLV(page);
  await run(page, 'd2 u2@0');
  expect(await names(page)).toEqual(['grace', 'ada', 'linus']);
  await run(page, 'd2');
  await run(page, 'u2@0');
  expect(await names(page)).toEqual(['ada', 'linus']);
});

// The first insert of an id places the row, also when a reset follows.
test('users: an insert before a reset places its row', async ({ page }) => {
  await page.goto(url());
  await syncLV(page);
  await run(page, 'i2@0 r');
  expect(await names(page)).toEqual(['grace', 'ada', 'linus']);
});

// The client adds no row for a position below -1, and still updates an
// existing row.
test('users: a position below -1 adds no row', async ({ page }) => {
  await page.goto(url());
  await syncLV(page);
  await run(page, 'd1');
  await run(page, 'i1@-2');
  expect(await names(page)).toEqual(['grace', 'linus']);
  await run(page, 't2 i2@-2');
  expect(await names(page)).toEqual(['grace', 'linus']);
  await expect(row(page, 'grace').locator('.status')).toHaveText('inactive');
});

// A reset's limit trims the rows as they arrive, from the far end.
test('users: a reset with a limit keeps the rows on its side', async ({ page }) => {
  await page.goto(url());
  await syncLV(page);
  await run(page, 'r-2');
  expect(await names(page)).toEqual(['grace', 'linus']);
  await run(page, 'r2');
  expect(await names(page)).toEqual(['ada', 'grace']);
});

// The first insert of an id decides update-only, also when a reset follows.
test('users: an update-only insert before a reset hides a missing row', async ({ page }) => {
  await page.goto(url());
  await syncLV(page);
  await run(page, 'd1');
  await run(page, 'u1 r');
  expect(await names(page)).toEqual(['grace', 'linus']);
});
