// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { expect } = require("@playwright/test");

const syncLV = async (page) => {
  const promises = [
    expect(page.locator(".phx-connected").first()).toBeVisible(),
    expect(page.locator(".phx-change-loading")).toHaveCount(0),
    expect(page.locator(".phx-click-loading")).toHaveCount(0),
    expect(page.locator(".phx-submit-loading")).toHaveCount(0),
  ];
  return Promise.all(promises);
};


// markNode tags a DOM node, so isMarked can tell whether a patch kept it.
const markNode = (locator) => locator.evaluate((el) => { el.__kept = true; });
const isMarked = (locator) => locator.evaluate((el) => el.__kept === true);

module.exports = { syncLV, markNode, isMarked };
