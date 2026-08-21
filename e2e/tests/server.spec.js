// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('@playwright/test');

test('the fixture server is running', async ({ request }) => {
  const resp = await request.get('/assets/phoenix.min.js');
  expect(resp.status()).toBe(200);
  expect(await resp.text()).toContain('Phoenix');
});
