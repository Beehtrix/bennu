// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('../test-fixtures');

// HOLE(3): show the badge and the warnings panel
test.skip('dev overlay: a warning shows the badge, and a click opens the panel', async ({ page }) => {
  await page.goto('/dev/probe');
  await page.click('text=warn');
  const badge = page.locator('#live-templ-dev-badge');
  await expect(badge).toHaveText('1');
  await badge.click();
  await expect(page.locator('#live-templ-dev-panel')).toContainText('low stock');
});

// HOLE(3): show the crash panel with a Refresh link
test.skip('dev overlay: a crash opens the crash panel with a Refresh link', async ({ page }) => {
  await page.goto('/dev/probe');
  await page.click('text=boom');
  const crash = page.locator('#live-templ-dev-crash');
  await expect(crash).toContainText('boom');
  await expect(crash.locator('a', { hasText: 'Refresh' })).toBeVisible();
});
