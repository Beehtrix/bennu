// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test, expect } = require('@playwright/test');

const helloHTML = '<h1>Hello, world!</h1>';

test('dead render: the hello page inside a live container', async ({ request }) => {
  const resp = await request.get('/hello');
  expect(resp.status()).toBe(200);
  const body = await resp.text();

  const container = body.match(/<div[^>]*\bid="phx-[^"]+"[^>]*>/);
  expect(container, 'no live container in the response').toBeTruthy();
  expect(container[0]).toContain('data-phx-main');
  expect(container[0]).toContain('data-phx-session="');
  expect(container[0]).toContain('data-phx-static="');

  expect(body).toContain(helloHTML);
});
