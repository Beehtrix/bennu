// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('Bennu-e2e/test-fixtures');
const { syncLV } = require('Bennu-e2e/utils');

// The fixture server on port 4005 runs in development mode, and the one on
// port 4004 without it.
test.use({ baseURL: 'http://127.0.0.1:4005' });

test('devtools: the devtools container joins beside the page', async ({ page }) => {
  await page.goto('/dev/probe');
  await syncLV(page);
  await expect(page.locator('#bennu-devtools')).toHaveCount(1);
  await expect(page.locator('[data-phx-session].phx-connected')).toHaveCount(2);
});

test("devtools: a mount's warning shows the badge with its count", async ({ page }) => {
  await page.goto('/dev/probe');
  await syncLV(page);
  await expect(page.locator('#bennu-devtools-badge')).toHaveText('1');
});

test('devtools: a click on the badge lists the warnings', async ({ page }) => {
  await page.goto('/dev/probe');
  await syncLV(page);
  await page.click('#probe-warn');
  await expect(page.locator('#bennu-devtools-badge')).toHaveText('2');
  await page.click('#bennu-devtools-badge');
  const warnings = page.locator('#bennu-devtools-warnings');
  await expect(warnings).toContainText('mounted');
  await expect(warnings).toContainText('low stock');
  await expect(warnings).toContainText('left=2');
});

// An event for a row that never existed puts its warning in the panel.
test('devtools: an event for a missing component lists a warning', async ({ page }) => {
  await page.goto('/rows');
  await syncLV(page);
  await page.click('#stale');
  await syncLV(page);
  await expect(page.locator('#bennu-devtools-badge')).toHaveText('1');
  await page.click('#bennu-devtools-badge');
  const warnings = page.locator('#bennu-devtools-warnings');
  await expect(warnings).toContainText('did not include');
  await expect(warnings).toContainText('event=Items[999]:Inc');
});

test('devtools: the warnings panel keeps the last 100 warnings', async ({ page }) => {
  await page.goto('/dev/probe');
  await syncLV(page);
  for (let i = 0; i < 100; i++) {
    await page.click('#probe-warn');
  }
  await expect(page.locator('#bennu-devtools-badge')).toHaveText('101');
  const rows = page.locator('#bennu-devtools-warnings > div');
  await expect(rows).toHaveCount(100);
  await expect(rows.first()).toContainText('low stock');
});

test('devtools: a panic opens the crash panel', async ({ page }) => {
  await page.goto('/dev/probe');
  await syncLV(page);
  await page.click('#probe-boom');
  const crash = page.locator('#bennu-devtools-crash');
  await expect(crash).toContainText('boom');
  await expect(crash).toContainText('Boom');
  await expect(crash).toContainText('devprobe.go');
});

test('devtools: a panic leaves the page as it was until Refresh', async ({ page }) => {
  await page.goto('/dev/probe');
  await syncLV(page);
  const left = page.locator('#probe-left');
  await page.click('#probe-take');
  await expect(left).toHaveText('1');
  await page.click('#probe-boom');
  const crash = page.locator('#bennu-devtools-crash');
  await expect(crash).toBeVisible();
  // A page that joined again is connected too, and shows 2.
  await expect(page.locator('[data-phx-main]')).toHaveClass(/phx-connected/);
  await expect(left).toHaveText('1');
  await Promise.all([page.waitForEvent('load'), crash.locator('a', { hasText: 'Refresh' }).click()]);
  await syncLV(page);
  await expect(left).toHaveText('2');
});

test('devtools: Refresh reloads the page and clears the crash panel', async ({ page }) => {
  await page.goto('/dev/probe');
  await syncLV(page);
  await page.click('#probe-boom');
  const crash = page.locator('#bennu-devtools-crash');
  await expect(crash).toBeVisible();
  await Promise.all([page.waitForEvent('load'), crash.locator('a', { hasText: 'Refresh' }).click()]);
  await syncLV(page);
  await expect(crash).toHaveCount(0);
});

test('devtools: a crashed dead render keeps its crash panel after the join', async ({ page }) => {
  const response = await page.goto('/dev/crash');
  expect(response.status()).toBe(500);
  await syncLV(page);
  const crash = page.locator('#bennu-devtools-crash');
  await expect(crash).toContainText('panic: mount boom');
  await expect(crash).toContainText('dead render');
  await expect(crash).toContainText('devprobe.go');
  await expect(page.locator('[data-phx-main]')).toHaveCount(0);
});

test('devtools: a crashed join shows its crash and keeps the page connected', async ({ page }) => {
  await page.goto('/dev/join-crash');
  await syncLV(page);
  const crash = page.locator('#bennu-devtools-crash');
  await expect(crash).toContainText('panic: connected mount boom');
  await expect(crash.locator('.bennu-devtools-crash-body > div').first()).toContainText('join');
  await expect(crash).toContainText('devprobe.go');
  await expect(page.locator('[data-phx-main]')).toHaveClass(/phx-connected/);
});

test('devtools: without development mode the page has no devtools', async ({ page }) => {
  await page.goto('http://127.0.0.1:4004/dev/probe');
  await syncLV(page);
  await expect(page.locator('#bennu-devtools')).toHaveCount(0);
});
