// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { test: testBase, expect } = require("@playwright/test");

const pageChecks = async (page, ignoreJSErrors) => {
  const unhandledErrors = [];
  page.on("pageerror", (exception) => {
    unhandledErrors.push(exception);
  });

  const cleanup = async () => {
    if (!ignoreJSErrors) {
      testBase
        .expect(unhandledErrors, "Detected an unhandled JavaScript Error!")
        .toEqual([]);
    }

    await expect(page.locator("[data-phx-skip]")).toHaveCount(0);
  };

  return { cleanup };
};

const test = testBase.extend({
  ignoreJSErrors: [false, { option: true }],

  page: async ({ page, ignoreJSErrors }, use) => {
    const { cleanup } = await pageChecks(page, ignoreJSErrors);
    await use(page);
    await cleanup();
  },
});

module.exports = { test, expect };
